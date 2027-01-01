package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var bridge struct {
	sync.Mutex
	host  *Agent
	retry time.Time
	cmd   *exec.Cmd
	in    io.WriteCloser
	ch    chan []byte
}

func wide(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }
func showError(e error) {
	diagnose(e.Error())
	windows.MessageBox(0, wide(e.Error()), wide("DevDeck 1.1.0"), 16)
}
func launch(kind, path string) error {
	if kind == "link" || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://") {
		return browser(path, "")
	}
	if kind == "script" {
		if !filepath.IsAbs(path) {
			return fmt.Errorf("script")
		}
		if strings.EqualFold(filepath.Ext(path), ".ps1") {
			p := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
			return exec.Command(p, "-NoProfile", "-File", path).Start()
		}
	}
	var wd *uint16
	if filepath.IsAbs(path) {
		wd = wide(filepath.Dir(path))
	}
	return windows.ShellExecute(0, wide("open"), wide(path), nil, wd, 1)
}
func openURL(link string) {
	if err := launch("link", link); err != nil {
		showError(err)
	}
}
func startPlatform(a *Agent) { bridge.host = a; detectFramework() }
func startBridge() error {
	if !dotNet || time.Now().Before(bridge.retry) {
		return fmt.Errorf("Windows-Medienmodul nicht verfügbar")
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(path), "DevDeck.Bridge.exe"))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	ch := make(chan []byte, 2)
	bridge.cmd = cmd
	bridge.in = input
	bridge.ch = ch
	go func() {
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 8192), 1<<20)
		for sc.Scan() {
			line := append([]byte(nil), sc.Bytes()...)
			if string(line) == "{\"Exit\":true}" {
				os.Exit(0)
			}
			ch <- line
		}
		close(ch)
		cmd.Wait()
	}()
	return nil
}
func exchange(op string, x, y int, text string) (State, error) {
	bridge.Lock()
	defer bridge.Unlock()
	s := emptyState()
	if bridge.cmd == nil {
		if e := startBridge(); e != nil {
			return s, e
		}
	}
	if json.NewEncoder(bridge.in).Encode(map[string]any{"Op": op, "X": x, "Y": y, "Text": text}) == nil {
		select {
		case b := <-bridge.ch:
			var resp struct {
				OK    bool
				State State
				Drop  string
			}
			if json.Unmarshal(b, &resp) == nil {
				if resp.Drop != "" {
					a := bridge.host
					a.Lock()
					a.lastDrop = resp.Drop
					a.Unlock()
				}
				if resp.OK {
					return resp.State, nil
				}
				return s, fmt.Errorf("unavailable")
			}
		case <-time.After(5 * time.Second):
		}
	}
	bridge.cmd.Process.Kill()
	bridge.cmd = nil
	bridge.retry = time.Now().Add(30 * time.Second)
	return s, fmt.Errorf("bridge")
}
func sample() State {
	s, e := exchange("status", 0, 0, "")
	bridgeStatus.Store(e == nil)
	if e != nil {
		return basicState()
	}
	return s
}
func typeText(s string) error { return sendText(s) }

var virtual = map[string]int{"CTRL": 17, "ALT": 18, "SHIFT": 16, "WIN": 91, "ENTER": 13, "ESC": 27, "SPACE": 32, "TAB": 9, "BACKSPACE": 8, "DELETE": 46, "INSERT": 45, "HOME": 36, "END": 35, "PAGEUP": 33, "PAGEDOWN": 34, "LEFT": 37, "RIGHT": 39, "UP": 38, "DOWN": 40, "PRINT": 44, "MINUS": 189, "PLUS": 187, "COMMA": 188, "PERIOD": 190, "SLASH": 191}

func sendKey(s string) error {
	list, err := hotkeys(s)
	if err != nil {
		return err
	}
	for i, k := range list {
		v := virtual[k]
		if len(k) == 1 {
			v = int(k[0])
		} else if v == 0 && k[0] == 'F' {
			f, _ := strconv.Atoi(k[1:])
			v = 111 + f
		}
		if v <= 0 {
			return fmt.Errorf("key")
		}
		list[i] = strconv.Itoa(v)
	}
	return nativeKeys(list)
}
func platform(op string, x, y int, text string) error {
	if k := map[string]string{"task": "CTRL+SHIFT+ESC", "desktop": "WIN+D", "files": "WIN+E", "screenshot": "WIN+SHIFT+S"}[op]; k != "" {
		return sendKey(k)
	}
	if p := map[string]string{"settings": "ms-settings:", "audio": "ms-settings:sound", "network": "ms-settings:network-status", "terminal": "WindowsPowerShell\\v1.0\\powershell.exe", "calculator": "calc.exe", "notes": "notepad.exe", "browser": "https://www.google.com/"}[op]; p != "" {
		if !strings.Contains(p, ":") {
			p = filepath.Join(os.Getenv("SystemRoot"), "System32", p)
		}
		return launch("open", p)
	}
	switch op {
	case "mouse.move", "mouse.scroll", "mouse.left", "mouse.right":
		return nativeMouse(op, x, y)
	case "lock":
		return check(u("LockWorkStation") != 0)
	}
	if !bridgeStatus.Load() {
		switch op {
		case "play", "prev", "next", "stop", "mute":
			return nativeKeys([]string{map[string]string{"play": "179", "prev": "177", "next": "176", "stop": "178", "mute": "173"}[op]})
		case "volume", "mic", "cough":
			return audioBasic(op, x, nil)
		}
	}
	_, e := exchange(op, x, y, text)
	return e
}
