// QA only. Run inside a disposable offline Wine test desktop.
package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type obj = map[string]any

const local = "http://127.0.0.1:8766"

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func good(ok bool, label string) {
	if !ok {
		panic(label)
	}
	fmt.Println("PASS", label)
}
func hash(s []byte) string { return fmt.Sprintf("%x", sha256.Sum256(s)) }
func api(op string, data obj) obj {
	token, e := os.ReadFile(filepath.Join(os.Args[1], "running"))
	must(e)
	if data == nil {
		data = obj{}
	}
	data["Op"] = op
	b, _ := json.Marshal(data)
	r, _ := http.NewRequest("POST", local+"/api", bytes.NewReader(b))
	r.Header.Set("X-DevDeck", string(token))
	r.Header.Set("Origin", local)
	r.Header.Set("Content-Type", "application/json")
	h, e := http.DefaultClient.Do(r)
	must(e)
	defer h.Body.Close()
	out, e := io.ReadAll(h.Body)
	must(e)
	if h.StatusCode != 200 {
		panic(op + " " + string(out))
	}
	if out[0] != '{' {
		return nil
	}
	var result obj
	must(json.Unmarshal(out, &result))
	return result
}
func recv(c *websocket.Conn, want string) obj {
	for i := 0; i < 8; i++ {
		c.SetReadDeadline(time.Now().Add(10 * time.Second))
		var v obj
		must(c.ReadJSON(&v))
		if v["Type"] == want || want == "" {
			return v
		}
	}
	panic(want)
}
func open(pin string, auth obj) *websocket.Conn {
	d := websocket.Dialer{HandshakeTimeout: 15 * time.Second, TLSClientConfig: &tls.Config{InsecureSkipVerify: true, VerifyConnection: func(s tls.ConnectionState) error {
		if len(s.PeerCertificates) != 1 || hash(s.PeerCertificates[0].Raw) != pin {
			return fmt.Errorf("pin")
		}
		return nil
	}}}
	c, _, e := d.Dial("wss://192.168.58.9:8765/v1", nil)
	must(e)
	auth["V"] = 1
	must(c.WriteJSON(auth))
	return c
}
func main() {
	if len(os.Args) < 3 || !strings.HasPrefix(os.Args[1], "/root/prefix/drive_c/users/root/") || os.Getenv("DEVDECK_VM") != "1" {
		panic("disposable test only")
	}
	http.DefaultClient.Timeout = 10 * time.Second
	info := api("load", nil)
	good(info["Version"] == "1.1.0" && info["Platform"] == "windows", "Windows agent running")
	if len(os.Args) > 3 {
		b, e := os.ReadFile("/tmp/reconnect")
		must(e)
		p := strings.Split(string(b), "|")
		c := open(p[0], obj{"Token": p[1]})
		good(recv(c, "")["Type"] == "hello", "reconnected after restart")
		api("revoke", obj{"ID": hash([]byte(p[1]))})
		c.Close()
		c = open(p[0], obj{"Token": p[1]})
		good(recv(c, "")["Type"] == "revoked", "revocation")
		c.Close()
		api("exit", nil)
		return
	}
	for _, path := range []string{"/", "/editor.js", "/style.css"} {
		h, e := http.Get(local + path)
		must(e)
		good(h.StatusCode == 200 && strings.Contains(h.Header.Get("Content-Type"), map[string]string{"/": "html", "/editor.js": "javascript", "/style.css": "css"}[path]), "editor asset "+path)
		h.Body.Close()
	}
	deck := info["Deck"].(obj)
	good(deck["YouTube"] == true, "YouTube enabled via GUI")
	k := deck["Pages"].([]any)[0].(obj)["Keys"].([]any)[0].(obj)
	k["Kind"] = "text"
	k["Value"] = "DevDeck-Test-123"
	api("save", obj{"Rev": info["Rev"], "Deck": deck})
	q := api("qr", obj{"IP": "192.168.58.9"})
	parts := strings.Split(q["Code"].(string), "|")
	c := open(parts[3], obj{"Pair": parts[4], "Name": "Test-LAN"})
	defer c.Close()
	tok := recv(c, "hello")["Token"].(string)
	l := recv(c, "layout")
	rev := l["Rev"]
	good(len(tok) == 43 && len(l["Data"].(obj)["Pages"].([]any)) == 12, "WSS pair and 12 profiles")
	must(os.WriteFile("/tmp/reconnect", []byte(parts[3]+"|"+tok), 0600))
	d := open(parts[3], obj{"Pair": parts[4], "Name": "second"})
	good(recv(d, "")["Type"] == "expired", "single-use QR")
	d.Close()
	cmd := func(msg obj) {
		msg["V"] = 1
		msg["Rev"] = rev
		msg["Stamp"] = recv(c, "state")["Stamp"]
		must(c.WriteJSON(msg))
	}
	cmd(obj{"Type": "trigger", "ID": k["ID"]})
	good(recv(c, "result")["OK"] == true, "SendInput Unicode")
	cmd(obj{"Type": "trigger", "ID": "copy"})
	good(recv(c, "result")["OK"] == true, "Ctrl+C")
	cmd(obj{"Type": "trigger", "ID": "ytopen"})
	good(recv(c, "result")["OK"] == true, "YouTube URL dispatch")
	cmd(obj{"Type": "slider", "Key": "volume", "Value": 174})
	good(recv(c, "result")["OK"] == false, "invalid slider rejected")
	host := exec.Command("wine64", filepath.Join(os.Args[2], "DevDeck.Media.exe"), "chrome-extension://phcffaalepldcdjoedeopehfnkiilmec/")
	host.Stderr = os.Stderr
	in, e := host.StdinPipe()
	must(e)
	out, e := host.StdoutPipe()
	must(e)
	must(host.Start())
	request := func(msg obj) obj {
		b, _ := json.Marshal(msg)
		must(binary.Write(in, binary.LittleEndian, uint32(len(b))))
		_, e = in.Write(b)
		must(e)
		var n uint32
		must(binary.Read(out, binary.LittleEndian, &n))
		if n > 4096 {
			panic("frame")
		}
		b = make([]byte, n)
		_, e := io.ReadFull(out, b)
		must(e)
		var response obj
		must(json.Unmarshal(b, &response))
		return response
	}
	good(request(obj{"Reply": "health"})["Status"] == "ready", "real Windows Native Messaging binary")
	video := obj{"Title": "QA Video", "Playing": true, "Position": 34, "Duration": 240}
	request(video)
	st := api("status", nil)
	good(st["State"].(obj)["Title"] == "QA Video" && st["BrowserLinked"] == true, "video status from native pipe")
	cmd(obj{"Type": "youtube", "Key": "forward"})
	var action obj
	for i := 0; i < 12; i++ {
		time.Sleep(70 * time.Millisecond)
		action = request(video)
		if action["ID"] != nil {
			break
		}
	}
	good(action["Key"] == "forward", "YouTube forward via WSS and native pipe")
	request(obj{"Reply": action["ID"], "OK": true})
	good(recv(c, "result")["OK"] == true, "video response received")
	in.Close()
	host.Wait()
	c.Close()
	api("exit", nil)
}
