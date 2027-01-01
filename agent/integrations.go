package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type obsBridge struct {
	sync.Mutex
	conn           *websocket.Conn
	scene          string
	record, stream bool
	waits          map[string]chan bool
}

func (o *obsBridge) apply(s *State) {
	o.Lock()
	defer o.Unlock()
	if o.conn != nil {
		s.OBS = true
		s.Scene = o.scene
		s.Record = o.record
		s.Stream = o.stream
	}
}
func b64(s string) string {
	b := sha256.Sum256([]byte(s))
	return base64.StdEncoding.EncodeToString(b[:])
}
func (a *Agent) obsCommand(raw string) error {
	req := map[string]string{"record": "ToggleRecord", "stream": "ToggleStream", "pause": "ToggleRecordPause", "marker": "CreateRecordChapter", "replay": "SaveReplayBuffer"}[raw]
	args := map[string]any{}
	if strings.HasPrefix(raw, "scene/") {
		req = "SetCurrentProgramScene"
		args["sceneName"] = raw[6:]
	}
	if req == "" {
		return fmt.Errorf("obs")
	}
	o := &a.obs
	o.Lock()
	if o.conn == nil {
		o.Unlock()
		return fmt.Errorf("obs")
	}
	id := secret(12)
	ch := make(chan bool, 1)
	o.waits[id] = ch
	o.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	e := writeOBS(o.conn, req, id, args)
	o.Unlock()
	defer func() { o.Lock(); delete(o.waits, id); o.Unlock() }()
	if e != nil {
		return e
	}
	select {
	case v := <-ch:
		return check(v)
	case <-time.After(2300 * time.Millisecond):
		return fmt.Errorf("obs")
	}
}
func writeOBS(ws *websocket.Conn, name, id string, data any) error {
	return ws.WriteJSON(map[string]any{"op": 6, "d": map[string]any{"requestType": name, "requestId": id, "requestData": data}})
}
func (a *Agent) watchOBS() {
	for {
		a.Lock()
		on, pass := a.config.Deck.Obs, a.config.Password
		a.Unlock()
		if on {
			a.sessionOBS(pass)
		}
		time.Sleep(4 * time.Second)
	}
}
func (a *Agent) sessionOBS(pass string) {
	d := websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	ws, _, e := d.Dial("ws://127.0.0.1:4455", nil)
	if e != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(512 << 10)
	ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	var h struct {
		Op int
		D  struct {
			Authentication *struct{ Challenge, Salt string }
		}
	}
	if ws.ReadJSON(&h) != nil || h.Op != 0 {
		return
	}
	hello := map[string]any{"rpcVersion": 1, "eventSubscriptions": 68}
	if auth := h.D.Authentication; auth != nil {
		hello["authentication"] = b64(b64(pass+auth.Salt) + auth.Challenge)
	}
	if ws.WriteJSON(map[string]any{"op": 1, "d": hello}) != nil || ws.ReadJSON(&h) != nil || h.Op != 2 {
		return
	}
	ws.SetReadDeadline(time.Time{})
	for _, key := range []string{"GetRecordStatus", "GetStreamStatus", "GetCurrentProgramScene"} {
		if writeOBS(ws, key, key, map[string]any{}) != nil {
			return
		}
	}
	o := &a.obs
	o.Lock()
	o.conn = ws
	o.waits = map[string]chan bool{}
	o.Unlock()
	defer func() { o.Lock(); o.conn = nil; o.Unlock() }()
	closed := make(chan struct{})
	defer close(closed)
	go func() {
		for {
			select {
			case <-closed:
				return
			case <-time.After(3 * time.Second):
				a.Lock()
				ok := a.config.Deck.Obs && a.config.Password == pass
				a.Unlock()
				if !ok || ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(2*time.Second)) != nil {
					ws.Close()
					return
				}
			}
		}
	}()
	for {
		var r struct {
			Op int
			D  struct {
				RequestId, EventType string
				RequestStatus        struct{ Result bool }
				ResponseData         struct {
					OutputActive            bool
					CurrentProgramSceneName string
				}
				EventData struct {
					OutputActive bool
					SceneName    string
				}
			}
		}
		if ws.ReadJSON(&r) != nil {
			return
		}
		o.Lock()
		x := r.D
		switch x.RequestId {
		case "GetRecordStatus":
			o.record = x.ResponseData.OutputActive
		case "GetStreamStatus":
			o.stream = x.ResponseData.OutputActive
		case "GetCurrentProgramScene":
			o.scene = x.ResponseData.CurrentProgramSceneName
		}
		switch x.EventType {
		case "RecordStateChanged":
			o.record = x.EventData.OutputActive
		case "StreamStateChanged":
			o.stream = x.EventData.OutputActive
		case "CurrentProgramSceneChanged":
			o.scene = x.EventData.SceneName
		}
		if ch := o.waits[x.RequestId]; ch != nil {
			select {
			case ch <- x.RequestStatus.Result:
			default:
			}
		}
		o.Unlock()
	}
}

// Chrome Native Messaging is an outbound control channel. The browser may
// publish playback metadata, never a deck action or a local editor request.
type ytInfo struct {
	Title, Artist      string
	Playing            bool
	Position, Duration float64
	Reply              string
	OK                 bool
}
type ytRequest struct {
	Key, ID string
	Value   int
}
type ytBridge struct {
	sync.Mutex
	at, seen time.Time
	info     ytInfo
	next     ytRequest
	answer   chan bool
}

func (y *ytBridge) apply(s *State) {
	y.Lock()
	defer y.Unlock()
	if time.Since(y.at) > 4*time.Second || y.info.Title == "" {
		return
	}
	i := y.info
	s.Cover = ""
	s.YouTube = true
	s.Media = true
	s.Title = i.Title
	s.Artist = i.Artist
	s.Playing = i.Playing
	s.Position = i.Position
	s.Duration = i.Duration
	s.Source = "YouTube"
}
func (a *Agent) ytCommand(key string, n int) error {
	y := &a.yt
	y.Lock()
	if time.Since(y.at) > 4*time.Second || y.info.Title == "" {
		y.Unlock()
		return fallbackYT(key, n)
	}
	ch := make(chan bool, 1)
	y.answer = ch
	y.next = ytRequest{key, secret(9), n}
	y.Unlock()
	defer func() { y.Lock(); y.next = ytRequest{}; y.answer = nil; y.Unlock() }()
	select {
	case v := <-ch:
		return check(v)
	case <-time.After(2 * time.Second):
		return fmt.Errorf("timeout")
	}
}
func (a *Agent) native(w http.ResponseWriter, r *http.Request) {
	a.Lock()
	enabled := a.config.Deck.YouTube
	a.Unlock()
	if !enabled || r.Method != "POST" || r.Header.Get("Origin") != "" || !same(a.mediaSecret, r.Header.Get("X-Native")) {
		http.Error(w, "disabled", 403)
		return
	}
	var i ytInfo
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&i) != nil || len(i.Title) > 1500 {
		http.Error(w, "bad", 400)
		return
	}
	y := &a.yt
	y.Lock()
	defer y.Unlock()
	y.seen = time.Now()
	if i.Reply == "health" {
		io.WriteString(w, "{\"Status\":\"ready\"}")
		return
	}
	if i.Reply != "" {
		if i.Reply == y.next.ID && y.answer != nil {
			select {
			case y.answer <- i.OK:
			default:
			}
		}
	} else {
		y.at = time.Now()
		y.info = i
	}
	if y.next.Key != "" && i.Reply == "" {
		json.NewEncoder(w).Encode(y.next)
		y.next.Key = ""
	} else {
		io.WriteString(w, "{\"Status\":\"ready\"}")
	}
}
func nativeHost(dir string) error {
	in := bufio.NewReader(os.Stdin)
	client := http.Client{Timeout: 1800 * time.Millisecond, Transport: &http.Transport{}, CheckRedirect: func(r *http.Request, v []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		var n uint32
		if binary.Read(in, binary.LittleEndian, &n) != nil || n == 0 || n > 8192 {
			return nil
		}
		b := make([]byte, n)
		if _, e := io.ReadFull(in, b); e != nil {
			return nil
		}
		reply := []byte("{\"Status\":\"offline\"}")
		token, _ := os.ReadFile(filepath.Join(dir, "media-session"))
		req, _ := http.NewRequest("POST", "http://"+office+"/native", bytes.NewReader(b))
		req.Header.Set("X-Native", string(token))
		if res, e := client.Do(req); e == nil {
			if res.StatusCode == 403 {
				reply = []byte("{\"Status\":\"disabled\"}")
			}
			if res.StatusCode == 200 {
				reply, _ = io.ReadAll(io.LimitReader(res.Body, 4096))
			}
			res.Body.Close()
		}
		if binary.Write(os.Stdout, binary.LittleEndian, uint32(len(reply))) != nil {
			return nil
		}
		if _, e := os.Stdout.Write(reply); e != nil {
			return nil
		}
	}
}

func (y *ytBridge) connected() bool {
	y.Lock()
	defer y.Unlock()
	return time.Since(y.seen) < 6*time.Second
}
