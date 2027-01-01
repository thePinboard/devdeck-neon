package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/skip2/go-qrcode"
	"io"
	"io/fs"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var web embed.FS

//go:embed defaults-*.json
var seeds embed.FS

const office = "127.0.0.1:8766"
const version = "1.1.0"

type Agent struct {
	sync.Mutex
	dir, admin, mediaSecret, fp, pair, addr, host, lastDrop string
	expiry                                                  time.Time
	config                                                  Settings
	rev                                                     int64
	live                                                    map[*websocket.Conn]string
	sensors                                                 State
	active                                                  sync.Mutex
	log                                                     *log.Logger
	yt                                                      ytBridge
	obs                                                     obsBridge
}

func secret(n int) string {
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func hash(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func same(x, y string) bool {
	return len(x) > 0 && subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1
}
func put(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	c := f.Close()
	if e != nil {
		return e
	}
	if c != nil {
		return c
	}
	return os.Rename(f.Name(), path)
}
func (a *Agent) save(s Settings) error {
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	if e = put(filepath.Join(a.dir, "settings.json"), b); e == nil {
		a.config = s
	}
	return e
}
func (a *Agent) cert() (tls.Certificate, error) {
	path := filepath.Join(a.dir, "server.pem")
	raw, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return tls.Certificate{}, e
		}
		sn, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 124))
		tmpl := &x509.Certificate{SerialNumber: sn, Subject: pkix.Name{CommonName: "DevDeck LAN"}, DNSNames: []string{"devdeck.invalid"}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(8, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
		der, e := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
		if e != nil {
			return tls.Certificate{}, e
		}
		k, _ := x509.MarshalECPrivateKey(key)
		raw = append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: k})...)
		if e := put(path, raw); e != nil {
			return tls.Certificate{}, e
		}
	} else if e != nil {
		return tls.Certificate{}, e
	}
	cert, e := tls.X509KeyPair(raw, raw)
	if e == nil {
		a.fp = hash(cert.Certificate[0])
	}
	return cert, e
}
func private(ip net.IP) bool { return ip.To4() != nil && (ip.IsPrivate() || ip.IsLoopback()) }
func ips() []string {
	var v []string
	addrs, _ := net.InterfaceAddrs()
	for _, i := range addrs {
		ip, _, _ := net.ParseCIDR(i.String())
		if private(ip) && !ip.IsLoopback() {
			v = append(v, ip.String())
		}
	}
	return localIPv4(v)
}
func addressOK(s string) bool {
	for _, ip := range ips() {
		if ip == s {
			return true
		}
	}
	return false
}
func macFor(ip string) string {
	ns, _ := net.Interfaces()
	for _, n := range ns {
		if len(n.HardwareAddr) != 6 {
			continue
		}
		as, _ := n.Addrs()
		for _, v := range as {
			if strings.Split(v.String(), "/")[0] == ip {
				return n.HardwareAddr.String()
			}
		}
	}
	return ""
}
func (a *Agent) defaults() Layout {
	var d Layout
	b, e := seeds.ReadFile("defaults-" + runtime.GOOS + ".json")
	if e != nil {
		panic(e)
	}
	if e = json.Unmarshal(b, &d); e != nil {
		panic(e)
	}
	return d
}
func (a *Agent) init() error {
	if err := os.MkdirAll(a.dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(a.dir, "audit.log")
	if st, e := os.Stat(path); e == nil && st.Size() > 2<<20 {
		os.Rename(path, path+".old")
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	a.log = log.New(f, "", log.LstdFlags)
	a.host, _ = os.Hostname()
	a.live = map[*websocket.Conn]string{}
	a.rev = time.Now().UnixMilli()
	a.admin = secret(32)
	a.mediaSecret = secret(32)
	a.sensors = emptyState()
	b, e := os.ReadFile(filepath.Join(a.dir, "settings.json"))
	if os.IsNotExist(e) {
		a.config = Settings{Deck: a.defaults(), Devices: map[string]Device{}}
		if e = a.save(a.config); e != nil {
			return e
		}
	} else if e != nil {
		return e
	} else if e = json.Unmarshal(b, &a.config); e != nil {
		return e
	}
	if a.config.Devices == nil {
		a.config.Devices = map[string]Device{}
	}
	return a.config.Deck.validate()
}
func (a *Agent) snapshot() State {
	a.Lock()
	s := a.sensors
	d := a.config.Deck
	a.Unlock()
	if d.YouTube {
		a.yt.apply(&s)
		if !s.YouTube {
			browserState(&s)
		}
	}
	if d.Obs {
		a.obs.apply(&s)
	}
	return s
}
func (a *Agent) monitor() {
	for {
		s := sample()
		a.Lock()
		a.sensors = s
		a.Unlock()
		time.Sleep(1350 * time.Millisecond)
	}
}
func (a *Agent) enroll(name, token string) (string, string, bool) {
	a.Lock()
	defer a.Unlock()
	if !same(a.pair, token) || !time.Now().Before(a.expiry) || len(name) > 100 || len(a.config.Devices) >= 50 {
		return "", "", false
	}
	a.pair = ""
	t := secret(32)
	id := hash([]byte(t))
	s := a.config
	s.Devices[id] = Device{Name: name, Since: time.Now().Format("2006-01-02 15:04")}
	if a.save(s) != nil {
		delete(s.Devices, id)
		return "", "", false
	}
	a.log.Printf("pair %s", id[:8])
	return id, t, true
}
func (a *Agent) mobile(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if r.TLS == nil || !private(net.ParseIP(host)) || r.URL.Path != "/v1" || r.Header.Get("Origin") != "" {
		http.Error(w, "local", 403)
		return
	}
	up := websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
	ws, e := up.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(8192)
	ws.SetReadDeadline(time.Now().Add(6 * time.Second))
	var hello struct {
		V                 int
		Pair, Token, Name string
	}
	if ws.ReadJSON(&hello) != nil || hello.V != 1 {
		return
	}
	id := hash([]byte(hello.Token))
	issued := ""
	if hello.Pair != "" {
		var ok bool
		id, issued, ok = a.enroll(hello.Name, hello.Pair)
		if !ok {
			ws.WriteJSON(map[string]string{"Type": "expired"})
			return
		}
	}
	a.Lock()
	_, known := a.config.Devices[id]
	if known {
		a.live[ws] = id
	}
	a.Unlock()
	if !known {
		ws.WriteJSON(map[string]string{"Type": "revoked"})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer func() { a.Lock(); delete(a.live, ws); a.Unlock() }()
	var sendMu sync.Mutex
	send := func(o any) bool {
		sendMu.Lock()
		defer sendMu.Unlock()
		ws.SetWriteDeadline(time.Now().Add(3 * time.Second))
		if ws.WriteJSON(o) != nil {
			ws.Close()
			return false
		}
		return true
	}
	if !send(map[string]any{"Type": "hello", "V": 1, "Token": issued, "Host": a.host, "MAC": macFor(strings.Split(r.Context().Value(http.LocalAddrContextKey).(net.Addr).String(), ":")[0]), "OS": runtime.GOOS}) {
		return
	}
	var clock sync.Mutex
	stamp, prev := "", ""
	var before time.Time
	var sent int64
	tick := func() bool {
		a.Lock()
		deck, rev := a.config.Deck, a.rev
		_, ok := a.config.Devices[id]
		a.Unlock()
		if !ok {
			return false
		}
		if sent != rev {
			if !send(map[string]any{"Type": "layout", "Data": deck.public(), "Rev": rev}) {
				return false
			}
			sent = rev
		}
		clock.Lock()
		prev = stamp
		stamp = secret(12)
		x := stamp
		before = time.Now()
		clock.Unlock()
		return send(map[string]any{"Type": "state", "Data": a.snapshot(), "Stamp": x})
	}
	if !tick() {
		return
	}
	go func() {
		t := time.NewTicker(1200 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if !tick() {
					ws.Close()
					return
				}
			}
		}
	}()
	ws.SetPongHandler(func(string) error { return ws.SetReadDeadline(time.Now().Add(15 * time.Second)) })
	ws.SetPingHandler(func(s string) error {
		ws.SetReadDeadline(time.Now().Add(15 * time.Second))
		return ws.WriteControl(websocket.PongMessage, []byte(s), time.Now().Add(time.Second))
	})
	var armed string
	var armedAt time.Time
	var armedRevision int64
	var cough bool
	budget := 0
	start := time.Now()
	for {
		ws.SetReadDeadline(time.Now().Add(19 * time.Second))
		var c Command
		if ws.ReadJSON(&c) != nil {
			return
		}
		if time.Since(start) > time.Second {
			budget = 0
			start = time.Now()
		}
		budget++
		if budget > 100 {
			return
		}
		clock.Lock()
		fresh := (same(stamp, c.Stamp) || same(prev, c.Stamp)) && time.Since(before) < 2500*time.Millisecond
		clock.Unlock()
		a.Lock()
		_, allowed := a.config.Devices[id]
		d, rev := a.config.Deck, a.rev
		a.Unlock()
		if !allowed {
			return
		}
		if !fresh || c.V != 1 || c.Rev != rev {
			send(map[string]any{"Type": "result", "OK": false, "Error": "stale"})
			continue
		}
		if c.Type == "arm" {
			if k, ok := d.find(c.ID); ok && k.Hold {
				armed = k.ID
				armedAt = time.Now()
				armedRevision = rev
			}
			continue
		}
		if k, ok := d.find(c.ID); c.Type == "trigger" && ok && k.Hold {
			dt := time.Since(armedAt)
			if !c.Hold || c.ID != armed || armedRevision != rev || dt < 600*time.Millisecond || dt > 3*time.Second {
				send(map[string]any{"Type": "result", "OK": false, "Error": "denied"})
				continue
			}
			armed = ""
		}
		if c.Type == "cough" {
			if k, ok := d.find(c.ID); ok && k.Kind == "special" && k.Value == "cough" {
				if c.Key == "down" && !cough {
					s := a.snapshot()
					if s.MicOK && !s.Mic {
						cough = platform("cough", 1, 0, "") == nil
					}
				} else if c.Key == "up" && cough {
					platform("cough", 0, 0, "")
					cough = false
				}
			}
			continue
		}
		if !a.active.TryLock() {
			send(map[string]any{"Type": "result", "OK": false, "Error": "busy"})
			continue
		}
		run := func(c Command) {
			defer a.active.Unlock()
			err := a.dispatch(ctx, d, c)
			why := ""
			if err != nil {
				why = "unsupported"
				if err.Error() == "disabled" || err.Error() == "denied" {
					why = err.Error()
				}
			}
			if c.Type == "trigger" && code.MatchString(c.ID) {
				a.log.Printf("action %s %s ok=%t", id[:8], c.ID, err == nil)
			}
			if c.Type != "input" || err != nil {
				send(map[string]any{"Type": "result", "ID": c.ID, "OK": err == nil, "Error": why})
			}
		}
		if k, _ := d.find(c.ID); c.Type == "trigger" && k.Kind == "macro" {
			go run(c)
		} else {
			run(c)
		}
	}
}
func (a *Agent) api(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+office || !same(a.admin, r.Header.Get("X-DevDeck")) {
		http.Error(w, "local", 403)
		return
	}
	var q struct {
		Op, ID, IP, Password string
		Deck                 Layout
		ChangePassword       bool
		Rev                  int64
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&q) != nil {
		http.Error(w, "request", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	reply := func(d any) { json.NewEncoder(w).Encode(d) }
	state := a.snapshot()
	a.Lock()
	defer a.Unlock()
	switch q.Op {
	case "status", "load":
		devices := map[string]any{}
		for id, d := range a.config.Devices {
			on := false
			for _, k := range a.live {
				on = on || id == k
			}
			devices[id] = map[string]any{"Name": d.Name, "Since": d.Since, "Online": on}
		}
		data := map[string]any{"Host": a.host, "Version": version, "BrowserLinked": a.yt.connected(), "Platform": runtime.GOOS, "Devices": devices, "IPs": ips(), "State": state, "Drop": a.lastDrop, "Rev": a.rev, "HasPassword": a.config.Password != ""}
		if q.Op == "load" {
			data["Deck"] = a.config.Deck
		}
		reply(data)
	case "qr":
		if !addressOK(q.IP) {
			http.Error(w, "IP", 400)
			return
		}
		raw := a.invitation(q.IP)
		img, e := qrcode.Encode(raw, qrcode.Medium, 420)
		if e != nil {
			http.Error(w, "QR", 500)
			return
		}
		reply(map[string]any{"QR": base64.StdEncoding.EncodeToString(img), "Code": raw, "Seconds": 120})
	case "cancel":
		a.pair = ""
		reply(true)
	case "revoke":
		if _, ok := a.config.Devices[q.ID]; !ok {
			http.Error(w, "ID", 400)
			return
		}
		old := a.config.Devices[q.ID]
		delete(a.config.Devices, q.ID)
		if a.save(a.config) != nil {
			a.config.Devices[q.ID] = old
			http.Error(w, "save", 500)
			return
		}
		for ws, id := range a.live {
			if id == q.ID {
				ws.Close()
			}
		}
		a.log.Printf("revoke %.8s", q.ID)
		reply(true)
	case "save":
		if q.Rev != a.rev {
			http.Error(w, "revision", 409)
			return
		}
		if err := q.Deck.validate(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		s := a.config
		s.Deck = q.Deck
		if q.ChangePassword {
			s.Password = q.Password
		}
		if a.save(s) != nil {
			http.Error(w, "save", 500)
			return
		}
		a.rev++
		a.log.Print("layout updated")
		reply(a.rev)
	case "defaults":
		reply(a.defaults())
	case "pick", "drop":
		go platform(q.Op, 0, 0, "")
		reply(true)
	case "exit":
		reply(true)
		go func() { time.Sleep(220 * time.Millisecond); os.Exit(0) }()
	default:
		http.Error(w, "request", 400)
	}
}
func (a *Agent) editor() http.Handler {
	root, _ := fs.Sub(web, "ui")
	files := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != office {
			http.Error(w, "host", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		if r.URL.Path == "/api" {
			a.api(w, r)
			return
		}
		if r.URL.Path == "/native" {
			a.native(w, r)
			return
		}
		switch strings.ToLower(filepath.Ext(r.URL.Path)) {
		case ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case "", ".html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		files.ServeHTTP(w, r)
	})
}
func serve() error {
	if done, err := bootstrap(); done || err != nil {
		return err
	}
	if len(os.Args) == 2 && os.Args[1] == "--browser-manifest" {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		name := filepath.Join(filepath.Dir(exe), "Browser", "app.devdeck.media.json")
		b, _ := json.Marshal(map[string]any{"name": "app.devdeck.media", "description": "DevDeck Media", "path": exe, "type": "stdio", "allowed_origins": []string{"chrome-extension://phcffaalepldcdjoedeopehfnkiilmec/"}})
		return put(name, b)
	}

	dir, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	dir = filepath.Join(dir, "DevDeck")
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "chrome-extension://") {
		return nativeHost(dir)
	}
	local, e := net.Listen("tcp4", office)
	if e != nil {
		if runtime.GOOS == "windows" {
			if raiseExisting() {
				return nil
			}
			return fmt.Errorf("Port 8766 ist belegt. Bitte die alte DevDeck-Version im Infobereich beenden.\n%w", e)
		}
		if b, err := os.ReadFile(filepath.Join(dir, "running")); err == nil && len(b) == 43 {
			openURL("http://" + office + "/#" + string(b))
			return nil
		}
		return e
	}
	a := &Agent{dir: dir}
	if e = a.init(); e != nil {
		return fmt.Errorf("Profil in %s konnte nicht geladen werden. Die Daten bleiben erhalten.\n%w", dir, e)
	}
	cert, e := a.cert()
	if e != nil {
		return e
	}
	ln, e := net.Listen("tcp4", ":8765")
	if e != nil {
		return e
	}
	if e = put(filepath.Join(dir, "media-session"), []byte(a.mediaSecret)); e != nil {
		return e
	}
	if e = put(filepath.Join(dir, "running"), []byte(a.admin)); e != nil {
		return e
	}
	remote := &http.Server{Handler: http.HandlerFunc(a.mobile), ReadHeaderTimeout: 6 * time.Second, MaxHeaderBytes: 8192, TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
	go remote.ServeTLS(ln, "", "")
	editor := &http.Server{Handler: a.editor(), ReadHeaderTimeout: 5 * time.Second}
	go editor.Serve(local)
	startPlatform(a)
	go a.monitor()
	go a.watchOBS()
	if runtime.GOOS == "windows" {
		return desktop(a)
	}
	link := "http://" + office + "/#" + a.admin
	if len(os.Args) == 1 || os.Args[1] != "--background" {
		openURL(link)
	}
	fmt.Println("DevDeck", version, "·", office, "· LAN 8765")
	select {}
}
func main() {
	if e := serve(); e != nil && !errors.Is(e, io.EOF) {
		showError(e)
		os.Exit(1)
	}
}

// Requires the Agent lock. Both UIs share the same single-use invitation.
func (a *Agent) invitation(ip string) string {
	a.addr = ip
	a.pair = secret(24)
	a.expiry = time.Now().Add(120 * time.Second)
	return "DD1|" + ip + "|8765|" + a.fp + "|" + a.pair
}
