package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fresh(t *testing.T) *Agent {
	t.Helper()
	a := &Agent{dir: t.TempDir()}
	if err := a.init(); err != nil {
		t.Fatal(err)
	}
	if _, e := a.cert(); e != nil {
		t.Fatal(e)
	}
	return a
}
func TestPresetsAndPrivacy(t *testing.T) {
	for _, os := range []string{"windows", "linux"} {
		b, _ := seeds.ReadFile("defaults-" + os + ".json")
		var d Layout
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatal(err)
		}
		if err := d.validate(); err != nil {
			t.Fatal(err)
		}
		sanitized, _ := json.Marshal(d.public())
		for _, s := range []string{"https://", "$LOCALAPPDATA", "CTRL+", "git pull", "Daniel Kiebler", "steps;", "wait/"} {
			if strings.Contains(string(sanitized), s) {
				t.Error("private data in client document", s)
			}
		}
		if len(d.Pages) < 11 || d.Input || d.Obs || d.YouTube {
			t.Error("defaults")
		}
	}
}
func TestOneUseAndDisk(t *testing.T) {
	a := fresh(t)
	a.pair = "one"
	a.expiry = time.Now().Add(time.Second)
	var okCount int32
	var wg sync.WaitGroup
	var token string
	for n := 0; n < 12; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, s, ok := a.enroll("Android", "one")
			if ok {
				atomic.AddInt32(&okCount, 1)
				token = s
			}
		}()
	}
	wg.Wait()
	if okCount != 1 {
		t.Fatal(okCount)
	}
	b, _ := os.ReadFile(filepath.Join(a.dir, "settings.json"))
	if strings.Contains(string(b), token) {
		t.Fatal("plaintext mobile token")
	}
	a.pair = "two"
	a.expiry = time.Now().Add(-1 * time.Second)
	if _, _, ok := a.enroll("x", "two"); ok {
		t.Fatal("expired")
	}
	old := a.fp
	other := &Agent{dir: a.dir}
	if e := other.init(); e != nil {
		t.Fatal(e)
	}
	other.cert()
	if _, ok := other.config.Devices[hash([]byte(token))]; !ok || old != other.fp {
		t.Fatal("restart")
	}
}
func TestNoFreeCommands(t *testing.T) {
	a := fresh(t)
	d := a.defaults()
	ctx := context.Background()
	for _, v := range []Command{{Type: "trigger", ID: "not-on-deck"}, {Type: "trigger", ID: "sys14"}, {Type: "slider", Key: "volume", Value: 101}, {Type: "slider", Key: "brightness", Value: -1}, {Type: "input", Key: "type", Text: "test"}, {Type: "input", Key: "move"}, {Type: "media", Key: "lock"}, {Type: "youtube", Key: "play"}, {Type: "mix", X: -1}, {Type: "source", X: 100}, {Type: "hotkey", Key: "CTRL+S"}, {Type: "open", Text: "file:///demo"}} {
		if a.dispatch(ctx, d, v) == nil {
			t.Fatal(v)
		}
	}
	for _, k := range []Key{{Kind: "hotkey", Value: "CTRL+bad"}, {Kind: "macro", Value: "office"}, {Kind: "macro", Value: "sys14"}, {Kind: "macro", Value: "wait/60000"}, {Kind: "script", Value: "/bin/true"}, {Kind: "link", Value: "file:///path"}, {Kind: "system", Value: "lock"}, {Kind: "folder", Value: "notthere"}} {
		d = a.defaults()
		d.Pages[0].Keys[0].Kind = k.Kind
		d.Pages[0].Keys[0].Value = k.Value
		if d.validate() == nil {
			t.Fatal(k)
		}
	}
}
func TestLocalOnly(t *testing.T) {
	a := fresh(t)
	for _, v := range []string{"8.8.8.8", "0.0.0.0", "fc00::1", "224.0.0.1"} {
		if addressOK(v) {
			t.Fatal(v)
		}
	}
	for _, x := range []struct {
		host, origin, token string
		want                int
	}{{office, "https://outside.invalid", a.admin, 403}, {office, "http://" + office, "", 403}, {"localhost", "http://" + office, a.admin, 403}, {office, "http://" + office, a.admin, 200}} {
		r := httptest.NewRequest(http.MethodPost, "http://"+x.host+"/api", strings.NewReader("{\"Op\":\"load\"}"))
		r.Header.Set("Origin", x.origin)
		r.Header.Set("X-DevDeck", x.token)
		w := httptest.NewRecorder()
		a.editor().ServeHTTP(w, r)
		if w.Code != x.want {
			t.Fatal(w.Code)
		}
	}
}
func TestCancellation(t *testing.T) {
	a := fresh(t)
	d := a.defaults()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	k, _ := d.find("office")
	if e := a.action(ctx, d, k); e != context.Canceled {
		t.Fatal(e)
	}
}
func TestAudioAndSettingsValidation(t *testing.T) {
	a := fresh(t)
	d := a.defaults()
	d.Pages[0].Keys[1].ID = d.Pages[0].Keys[0].ID
	if d.validate() == nil {
		t.Error("duplicate key")
	}
	d = a.defaults()
	d.Pages[0].Cols = 10
	if d.validate() == nil {
		t.Error("bad grid")
	}
	d = a.defaults()
	d.Pages[0].Keys[1].Kind = "macro"
	d.Pages[0].Keys[1].Value = "if/code;wait/500;copy"
	if e := d.validate(); e != nil {
		t.Fatal(e)
	}
}
