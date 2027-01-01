package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

func showError(e error) {
	fmt.Fprintln(os.Stderr, e)
	exec.Command("notify-send", "DevDeck", e.Error()).Run()
}
func startPlatform(a *Agent) {}
func call(ctx context.Context, p string, args ...string) (string, error) {
	b, e := exec.CommandContext(ctx, p, args...).Output()
	return strings.TrimSpace(string(b)), e
}
func run(p string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, e := call(ctx, p, args...)
	return e
}
func out(p string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	s, _ := call(ctx, p, args...)
	return s
}
func start(p string, args ...string) error {
	c := exec.Command(p, args...)
	if e := c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
func openURL(link string) {
	if e := start("xdg-open", link); e != nil {
		showError(e)
	}
}
func launch(kind, path string) error {
	if kind == "script" {
		if !filepath.IsAbs(path) {
			return fmt.Errorf("script")
		}
		return start(path)
	}
	if kind == "open" {
		if !strings.Contains(path, "/") {
			return start(path)
		}
		if st, e := os.Stat(path); e == nil && st.Mode().IsRegular() && st.Mode()&0111 != 0 {
			return start(path)
		}
	}
	return start("xdg-open", path)
}
func typeText(s string) error {
	return run("xdotool", "type", "--clearmodifiers", "--delay", "1", "--", s)
}
func sendKey(s string) error {
	keys, e := hotkeys(s)
	if e != nil {
		return e
	}
	alias := map[string]string{"WIN": "Super_L", "CTRL": "Control_L", "ALT": "Alt_L", "SHIFT": "Shift_L", "ENTER": "Return", "ESC": "Escape", "TAB": "Tab", "BACKSPACE": "BackSpace", "DELETE": "Delete", "INSERT": "Insert", "HOME": "Home", "END": "End", "PAGEUP": "Prior", "PAGEDOWN": "Next", "LEFT": "Left", "RIGHT": "Right", "UP": "Up", "DOWN": "Down", "PRINT": "Print"}
	for i, k := range keys {
		if v, ok := alias[k]; ok {
			keys[i] = v
		} else if len(k) == 1 || !strings.HasPrefix(k, "F") {
			keys[i] = strings.ToLower(k)
		}
	}
	return run("xdotool", "key", "--clearmodifiers", strings.Join(keys, "+"))
}

var player struct {
	sync.Mutex
	name string
}

func source() string { player.Lock(); defer player.Unlock(); return player.name }
func args(p string, l ...string) []string {
	if p != "" {
		return append([]string{"-p", p}, l...)
	}
	return l
}
func number(s string) int {
	n, e := strconv.Atoi(strings.TrimSpace(s))
	if e != nil {
		return -1
	}
	return n
}
func read(path string) string { b, _ := os.ReadFile(path); return string(b) }

var oldTotal, oldIdle int

func mixers() []Mix {
	var src []struct {
		Index      int
		Properties map[string]string
		Volume     map[string]struct {
			Percent string `json:"value_percent"`
		}
	}
	if json.Unmarshal([]byte(out("pactl", "--format=json", "list", "sink-inputs")), &src) != nil {
		return nil
	}
	var list []Mix
	for _, item := range src {
		for _, ch := range item.Volume {
			list = append(list, Mix{fmt.Sprint(item.Index) + " · " + item.Properties["application.name"], number(strings.TrimSuffix(ch.Percent, "%"))})
			break
		}
	}
	return list
}
func sample() State {
	s := emptyState()
	l := strings.Fields(strings.Split(read("/proc/stat"), "\n")[0])
	if len(l) > 5 {
		t, i := 0, number(l[4])+number(l[5])
		for _, f := range l[1:] {
			t += number(f)
		}
		if t > oldTotal {
			s.CPU = 100 - 100*(i-oldIdle)/(t-oldTotal)
		}
		oldTotal, oldIdle = t, i
	}
	mem := strings.Fields(read("/proc/meminfo"))
	if len(mem) > 8 && number(mem[1]) > 0 {
		s.RAM = 100 - number(mem[7])*100/number(mem[1])
	}
	g, _ := filepath.Glob("/sys/class/drm/card*/device/gpu_busy_percent")
	if len(g) > 0 {
		s.GPU = number(read(g[0]))
	}
	if pid := out("xdotool", "getactivewindow", "getwindowpid"); number(pid) > 0 {
		s.App = strings.TrimSpace(read("/proc/" + pid + "/comm"))
	}
	vol := strings.Fields(out("pactl", "get-sink-volume", "@DEFAULT_SINK@"))
	for _, v := range vol {
		if strings.HasSuffix(v, "%") {
			s.Volume = number(strings.TrimSuffix(v, "%"))
			break
		}
	}
	s.Mute = strings.HasSuffix(out("pactl", "get-sink-mute", "@DEFAULT_SINK@"), "yes")
	mic := out("pactl", "get-source-mute", "@DEFAULT_SOURCE@")
	s.MicOK = mic != ""
	s.Mic = strings.HasSuffix(mic, "yes")
	s.Mix = mixers()
	max := number(out("brightnessctl", "max"))
	if max > 0 {
		v := number(out("brightnessctl", "get"))
		if v >= 0 {
			s.Brightness = v * 100 / max
		}
	}
	s.Players = strings.Fields(out("playerctl", "-l"))
	p := source()
	valid := false
	for _, name := range s.Players {
		if name == p {
			valid = true
		}
	}
	if !valid && len(s.Players) > 0 {
		p = s.Players[0]
		player.Lock()
		player.name = p
		player.Unlock()
	}
	if len(s.Players) > 0 {
		st := out("playerctl", args(p, "status")...)
		s.Media = st == "Playing" || st == "Paused"
		s.Playing = st == "Playing"
		s.Source = p
		info := strings.Split(out("playerctl", args(p, "metadata", "--format", "{{title}}\t{{artist}}\t{{position}}\t{{mpris:length}}")...), "\t")
		if len(info) > 0 {
			s.Title = info[0]
		}
		if len(info) > 1 {
			s.Artist = info[1]
		}
		if len(info) > 2 {
			s.Position = float64(number(info[2])) / 1e6
		}
		if len(info) > 3 {
			s.Duration = float64(number(info[3])) / 1e6
		}
	}
	return s
}
func platform(op string, x, y int, text string) error {
	n := strconv.Itoa(x)
	switch op {
	case "sound":
		return start("paplay", text)
	case "cough":
		return run("pactl", "set-source-mute", "@DEFAULT_SOURCE@", n)
	case "volume":
		return run("pactl", "set-sink-volume", "@DEFAULT_SINK@", n+"%")
	case "mix":
		for _, m := range mixers() {
			if m.Name == text {
				return run("pactl", "set-sink-input-volume", strings.Fields(m.Name)[0], n+"%")
			}
		}
	case "mute":
		return run("pactl", "set-sink-mute", "@DEFAULT_SINK@", "toggle")
	case "mic":
		return run("pactl", "set-source-mute", "@DEFAULT_SOURCE@", "toggle")
	case "brightness":
		return run("brightnessctl", "set", n+"%")
	case "source":
		player.Lock()
		player.name = text
		player.Unlock()
		return nil
	case "play", "prev", "stop", "next", "forward", "rewind", "seek":
		cmd := map[string][]string{"play": {"play-pause"}, "prev": {"previous"}, "next": {"next"}, "stop": {"stop"}, "forward": {"position", "10+"}, "rewind": {"position", "10-"}, "seek": {"position", n}}[op]
		return run("playerctl", args(source(), cmd...)...)
	case "mouse.move":
		return run("xdotool", "mousemove_relative", "--", n, strconv.Itoa(y))
	case "mouse.left", "mouse.right", "mouse.scroll":
		button := "1"
		if op == "mouse.right" {
			button = "3"
		} else if op == "mouse.scroll" {
			button = "4"
			if y < 0 {
				button = "5"
			}
		}
		return run("xdotool", "click", button)
	case "desktop":
		return sendKey("WIN+D")
	case "lock":
		return run("loginctl", "lock-session")
	case "sleep":
		return start("systemctl", "suspend")
	case "files":
		home, _ := os.UserHomeDir()
		return start("xdg-open", home)
	case "screenshot":
		return sendKey("PRINT")
	case "browser":
		return start("xdg-open", "https://www.google.com/")
	case "network":
		return start("gnome-control-center", "network")
	case "audio":
		return start("pavucontrol")
	case "settings", "task", "terminal", "calculator", "notes":
		options := map[string][]string{"settings": {"gnome-control-center", "systemsettings"}, "task": {"gnome-system-monitor", "plasma-systemmonitor", "xfce4-taskmanager"}, "terminal": {"x-terminal-emulator", "gnome-terminal", "konsole", "xterm"}, "calculator": {"gnome-calculator", "kcalc", "galculator"}, "notes": {"gnome-text-editor", "gedit", "kate", "mousepad"}}
		for _, name := range options[op] {
			if _, e := exec.LookPath(name); e == nil {
				return start(name)
			}
		}
	}
	return fmt.Errorf("unsupported")
}

func bootstrap() (bool, error)         { return false, nil }
func desktop(a *Agent) error           { return nil }
func raiseExisting() bool              { return false }
func browserState(s *State)            {}
func localIPv4(v []string) []string    { return append(v, "127.0.0.1") }
func fallbackYT(k string, n int) error { return fmt.Errorf("YouTube") }
