package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Key struct {
	ID, Label, Icon, Tone, Kind, Value, Span string
	Hold                                     bool
}
type Page struct {
	ID, Name, Icon, Auto string
	Rows, Cols           int
	Keys                 []Key
}
type Layout struct {
	Pages   []Page
	Input   bool
	Obs     bool
	YouTube bool
}
type Device struct{ Name, Since string }
type Settings struct {
	Deck     Layout
	Devices  map[string]Device
	Password string
}
type Command struct {
	V                          int
	Type, ID, Key, Text, Stamp string
	Value, X, Y                int
	Hold                       bool
	Rev                        int64
}
type State struct {
	Volume, Brightness, CPU, RAM, GPU                              int
	Mute, Mic, MicOK, Playing, Media, OBS, Record, Stream, YouTube bool
	Cover, Title, Artist, App, Source, Scene                       string
	Position, Duration                                             float64
	Mix                                                            []Mix
	Players                                                        []string
}
type Mix struct {
	Name   string
	Volume int
}

func emptyState() State { return State{Volume: -1, Brightness: -1, CPU: -1, RAM: -1, GPU: -1} }
func check(ok bool) error {
	if !ok {
		return errors.New("invalid")
	}
	return nil
}

var code = regexp.MustCompile("^[a-zA-Z0-9._-]{1,60}$")
var mediaSet = words("play next prev stop rewind forward seek mute mic")
var sysSet = words("lock sleep task desktop settings audio network files terminal calculator notes screenshot browser")
var ytSet = words("play rewind forward next captions theater fullscreen faster slower copy seek mute chapterPrev chapterNext")
var obsSet = words("record stream marker pause replay")

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields(s) {
		m[p] = true
	}
	return m
}
func (d Layout) find(id string) (Key, bool) {
	for _, p := range d.Pages {
		for _, k := range p.Keys {
			if k.ID == id {
				return k, true
			}
		}
	}
	return Key{}, false
}
func (d Layout) validate() error {
	if len(d.Pages) < 1 || len(d.Pages) > 36 {
		return errors.New("pages")
	}
	names := map[string]bool{}
	ids := map[string]bool{}
	for _, p := range d.Pages {
		if !code.MatchString(p.ID) || names[p.ID] || len(p.Name) > 96 || p.Name == "" || p.Rows < 3 || p.Rows > 6 || p.Cols < 3 || p.Cols > 8 || len(p.Keys) > p.Rows*p.Cols || len(p.Auto) > 500 || !code.MatchString(p.Icon) {
			return fmt.Errorf("page %q", p.Name)
		}
		names[p.ID] = true
	}
	total := 0
	for _, p := range d.Pages {
		for _, k := range p.Keys {
			total++
			if total > 600 || !code.MatchString(k.ID) || ids[k.ID] || len(k.Label) > 128 || k.Label == "" || !code.MatchString(k.Icon) || !words("mint blue violet amber rose cyan grey")[k.Tone] || !words("1 2 4")[k.Span] || len(k.Value) > 4096 || strings.ContainsRune(k.Value, 0) {
				return fmt.Errorf("key %q", k.Label)
			}
			ids[k.ID] = true
			valid := false
			switch k.Kind {
			case "hotkey":
				_, e := hotkeys(k.Value)
				valid = e == nil
			case "open":
				valid = k.Value != "" && (!words(".cmd .bat .ps1 .vbs .js .sh .wsf .hta")[strings.ToLower(filepath.Ext(k.Value))] || k.Hold)
			case "sound":
				valid = filepath.IsAbs(k.Value) && strings.EqualFold(filepath.Ext(k.Value), ".wav")
			case "text":
				valid = k.Value != ""
			case "link":
				u, e := url.Parse(k.Value)
				valid = e == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
			case "script":
				valid = filepath.IsAbs(k.Value) && k.Hold
			case "folder":
				valid = names[k.Value]
			case "system":
				valid = sysSet[k.Value] && ((k.Value != "lock" && k.Value != "sleep") || k.Hold)
			case "media":
				valid = mediaSet[k.Value] && k.Value != "seek"
			case "macro":
				valid = k.Value != "" && len(strings.Split(k.Value, ";")) <= 20
			case "obs":
				valid = obsSet[k.Value] || strings.HasPrefix(k.Value, "scene/")
			case "youtube":
				valid = ytSet[k.Value] && k.Value != "seek"
			case "timer":
				s, e := strconv.Atoi(k.Value)
				valid = e == nil && s >= 1 && s <= 86400
			case "special":
				valid = words("pad mixer media favorites pick recent search remote cough")[k.Value]
			}
			if !valid {
				return fmt.Errorf("%s / %s", p.Name, k.Label)
			}
		}
	}
	for _, p := range d.Pages {
		for _, k := range p.Keys {
			if k.Kind == "macro" {
				wait := 0
				for _, step := range strings.Split(k.Value, ";") {
					step = strings.TrimSpace(step)
					if strings.HasPrefix(step, "wait/") {
						n, e := strconv.Atoi(step[5:])
						if e != nil || n < 10 || n > 5000 {
							return errors.New("wait 10…5000 ms")
						}
						wait += n
						continue
					}
					if strings.HasPrefix(step, "if/") && len(step) > 3 {
						continue
					}
					a, ok := d.find(step)
					if !ok || a.Kind == "macro" || a.Kind == "special" || a.Kind == "folder" || a.Kind == "timer" || a.Hold && !k.Hold {
						return fmt.Errorf("macro %s → %s", k.Label, step)
					}
				}
				if wait > 15000 {
					return errors.New("wait > 15 s")
				}
			}
		}
	}
	b, _ := json.Marshal(d)
	if len(b) > 800000 {
		return errors.New("layout > 800 KB")
	}
	return nil
}
func (d Layout) public() Layout {
	var out = d
	out.Pages = append([]Page(nil), d.Pages...)
	for i, p := range out.Pages {
		out.Pages[i].Keys = append([]Key{}, p.Keys...)
		for j, k := range p.Keys {
			switch k.Kind {
			case "special", "folder", "timer", "media", "youtube", "system":
			case "obs":
				if strings.HasPrefix(k.Value, "scene/") {
					out.Pages[i].Keys[j].Value = ""
				}
			default:
				out.Pages[i].Keys[j].Value = ""
			}
		}
	}
	return out
}

var simple = regexp.MustCompile("^(?:[A-Z0-9]|F(?:[1-9]|1[0-9]|2[0-4]))$")
var keys = words("CTRL ALT SHIFT WIN ENTER ESC SPACE TAB BACKSPACE DELETE INSERT HOME END PAGEUP PAGEDOWN LEFT RIGHT UP DOWN PRINT MINUS PLUS COMMA PERIOD SLASH")

func hotkeys(s string) ([]string, error) {
	ks := strings.Split(strings.ToUpper(s), "+")
	if len(ks) > 6 {
		return nil, errors.New("keys")
	}
	for i, x := range ks {
		ks[i] = strings.TrimSpace(x)
		if !simple.MatchString(ks[i]) && !keys[ks[i]] {
			return nil, errors.New("key")
		}
	}
	return ks, nil
}
func (a *Agent) action(ctx context.Context, d Layout, k Key) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	switch k.Kind {
	case "macro":
		for _, step := range strings.Split(k.Value, ";") {
			step = strings.TrimSpace(step)
			if strings.HasPrefix(step, "wait/") {
				n, _ := strconv.Atoi(step[5:])
				select {
				case <-time.After(time.Duration(n) * time.Millisecond):
				case <-ctx.Done():
					return ctx.Err()
				}
				continue
			}
			if strings.HasPrefix(step, "if/") {
				if !strings.Contains(strings.ToLower(a.snapshot().App), strings.ToLower(step[3:])) {
					return errors.New("context")
				}
				continue
			}
			x, ok := d.find(step)
			if !ok || x.Kind == "macro" {
				return errors.New("step")
			}
			if err := a.action(ctx, d, x); err != nil {
				return err
			}
		}
		return nil
	case "sound":
		return platform("sound", 0, 0, k.Value)
	case "link":
		return launch("link", k.Value)
	case "open", "script":
		path := k.Value
		if strings.HasPrefix(path, "$") {
			path = os.ExpandEnv(path)
		}
		return launch(k.Kind, path)
	case "hotkey":
		return sendKey(k.Value)
	case "text":
		return typeText(k.Value)
	case "obs":
		if d.Obs {
			return a.obsCommand(k.Value)
		}
	case "youtube":
		if d.YouTube {
			return a.ytCommand(k.Value, 0)
		}
	case "media", "system":
		return platform(k.Value, 0, 0, "")
	}
	return errors.New("unsupported")
}
func (a *Agent) dispatch(ctx context.Context, d Layout, c Command) error {
	limit := func(x, n int) bool { return x >= 0 && x <= n }
	switch c.Type {
	case "trigger":
		k, ok := d.find(c.ID)
		if ok && (!k.Hold || c.Hold) {
			return a.action(ctx, d, k)
		}
	case "slider":
		if (c.Key == "volume" || c.Key == "brightness") && limit(c.Value, 100) {
			return platform(c.Key, c.Value, 0, "")
		}
	case "mix":
		s := a.snapshot()
		if limit(c.X, len(s.Mix)-1) && limit(c.Value, 100) {
			return platform("mix", c.Value, c.X, s.Mix[c.X].Name)
		}
	case "source":
		s := a.snapshot()
		if limit(c.X, len(s.Players)-1) {
			return platform("source", c.X, 0, s.Players[c.X])
		}
	case "media":
		if mediaSet[c.Key] && limit(c.Value, 86400*7) {
			return platform(c.Key, c.Value, 0, "")
		}
	case "youtube":
		if d.YouTube && ytSet[c.Key] && limit(c.Value, 86400*7) {
			return a.ytCommand(c.Key, c.Value)
		}
	case "remote":
		if words("LEFT RIGHT UP DOWN ENTER ESC SPACE BACKSPACE")[c.Key] {
			return sendKey(c.Key)
		}
	case "jog":
		if c.Key == "left" || c.Key == "right" {
			return sendKey(c.Key)
		}
	case "input":
		if !d.Input {
			return errors.New("disabled")
		}
		switch c.Key {
		case "move", "scroll", "left", "right":
			if limit(c.X+800, 1600) && limit(c.Y+800, 1600) {
				return platform("mouse."+c.Key, c.X, c.Y, "")
			}
		case "type":
			if len(c.Text) <= 1024 && !strings.ContainsAny(c.Text, "\x00\r\n") {
				return typeText(c.Text)
			}
		case "key":
			if words("ENTER BACKSPACE TAB ESC UP DOWN LEFT RIGHT")[c.Text] {
				return sendKey(c.Text)
			}
		}
	}
	return errors.New("denied")
}
