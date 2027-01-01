package main

import (
	"encoding/binary"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"math"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var user = windows.NewLazySystemDLL("user32.dll")
var ole = windows.NewLazySystemDLL("ole32.dll")
var kernel = windows.NewLazySystemDLL("kernel32.dll")
var bridgeStatus atomic.Bool
var dotNet bool

func ptr[T any](p *T) unsafe.Pointer { return unsafe.Pointer(p) }
func txt(s string) unsafe.Pointer    { return ptr(wide(s)) }
func rawArgs(args []any) []uintptr {
	a := make([]uintptr, len(args))
	for i, x := range args {
		switch v := x.(type) {
		case int:
			a[i] = uintptr(v)
		case int32:
			a[i] = uintptr(v)
		case uint32:
			a[i] = uintptr(v)
		case uintptr:
			a[i] = v
		case unsafe.Pointer:
			a[i] = uintptr(v)
		default:
			panic(fmt.Sprintf("Windows argument %T", x))
		}
	}
	return a
}
func call(proc *windows.LazyProc, args ...any) uintptr {
	v := rawArgs(args)
	r, _, _ := proc.Call(v...)
	runtime.KeepAlive(args)
	return r
}
func u(n string, params ...any) uintptr { return call(user.NewProc(n), params...) }
func regString(root registry.Key, path, name string) string {
	k, e := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if e != nil {
		return ""
	}
	defer k.Close()
	s, t, _ := k.GetStringValue(name)
	if t == registry.EXPAND_SZ {
		s, _ = registry.ExpandString(s)
	}
	return s
}
func detectFramework() {
	k, e := registry.OpenKey(registry.LOCAL_MACHINE, "SOFTWARE\\Microsoft\\NET Framework Setup\\NDP\\v4\\Full", registry.QUERY_VALUE)
	if e == nil {
		defer k.Close()
		v, _, _ := k.GetIntegerValue("Release")
		dotNet = v >= 528040
	}
}
func localIPv4(v []string) []string {
	c, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 9})
	if e == nil {
		ip := c.LocalAddr().(*net.UDPAddr).IP
		c.Close()
		if private(ip) && !ip.IsLoopback() {
			v = append([]string{ip.String()}, v...)
		}
	}
	if len(v) == 0 {
		var n uint32
		table := windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetIpAddrTable")
		call(table, 0, ptr(&n), 0)
		if n > 4 && n < 1<<20 {
			buf := make([]byte, n)
			r := call(table, ptr(&buf[0]), ptr(&n), 0)
			if r == 0 {
				for i, count := 4, int(binary.LittleEndian.Uint32(buf)); i+24 <= len(buf) && count > 0; i, count = i+24, count-1 {
					ip := net.IP(buf[i : i+4])
					if private(ip) && !ip.IsLoopback() {
						v = append(v, ip.String())
					}
				}
			}
		}
	}
	result := []string{}
	for _, s := range v {
		if !slices.Contains(result, s) {
			result = append(result, s)
		}
	}
	return append(result, "127.0.0.1")
}
func existing(p string) bool { f, e := os.Stat(p); return e == nil && !f.IsDir() }
func browserExe(base string) string {
	folder := map[string]string{"msedge.exe": "Microsoft\\Edge\\Application", "chrome.exe": "Google\\Chrome\\Application", "firefox.exe": "Mozilla Firefox", "brave.exe": "BraveSoftware\\Brave-Browser\\Application"}[base]
	if folder == "" {
		return ""
	}
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		s := strings.Trim(regString(root, "Software\\Microsoft\\Windows\\CurrentVersion\\App Paths\\"+base, ""), "\" ")
		if filepath.IsAbs(s) && strings.EqualFold(filepath.Base(s), base) && existing(s) {
			return s
		}
	}
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		dir := os.Getenv(v)
		if filepath.IsAbs(dir) {
			p := filepath.Join(dir, folder, base)
			if existing(p) {
				return p
			}
		}
	}
	return ""
}
func spawn(p string, args ...string) error {
	c := exec.Command(p, args...)
	c.Dir = filepath.Dir(p)
	if e := c.Start(); e != nil {
		return e
	}
	go c.Wait()
	return nil
}
func browser(link, preferred string) error {
	z, e := url.Parse(link)
	if e != nil || z.Host == "" || z.User != nil || ((z.Scheme != "http" && z.Scheme != "https") && link != "chrome://extensions/" && link != "edge://extensions/") {
		return fmt.Errorf("Ungültige Browseradresse")
	}
	if preferred != "" {
		p := browserExe(preferred)
		if p == "" {
			return fmt.Errorf("Browser %s wurde nicht gefunden", preferred)
		}
		return spawn(p, link)
	}
	choice := strings.ToLower(regString(registry.CURRENT_USER, "Software\\Microsoft\\Windows\\Shell\\Associations\\UrlAssociations\\"+z.Scheme+"\\UserChoice", "ProgId"))
	order := []string{"msedge.exe", "chrome.exe", "firefox.exe", "brave.exe"}
	for name, bin := range map[string]string{"msedge": "msedge.exe", "chrome": "chrome.exe", "firefox": "firefox.exe", "brave": "brave.exe"} {
		if strings.HasPrefix(choice, name) {
			order = append([]string{bin}, order...)
			break
		}
	}
	for _, exe := range order {
		if p := browserExe(exe); p != "" && spawn(p, link) == nil {
			return nil
		}
	}
	if e := windows.ShellExecute(0, wide("open"), wide(link), nil, nil, 1); e == nil {
		return nil
	}
	return fmt.Errorf("Kein Browser verfügbar. Bitte Edge, Chrome oder Firefox installieren oder den Link manuell öffnen.")
}
func clip(hwnd uintptr, s string) error {
	a, e := windows.UTF16FromString(s)
	if e != nil {
		return e
	}
	if u("OpenClipboard", hwnd) == 0 {
		return fmt.Errorf("Zwischenablage ist belegt")
	}
	defer u("CloseClipboard")
	h, _, _ := kernel.NewProc("GlobalAlloc").Call(0x42, uintptr(2*len(a)))
	if h == 0 {
		return fmt.Errorf("Speicherfehler")
	}
	p, _, _ := kernel.NewProc("GlobalLock").Call(h)
	if p != 0 {
		copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(a)), a)
		kernel.NewProc("GlobalUnlock").Call(h)
		if u("EmptyClipboard") != 0 && u("SetClipboardData", 13, h) != 0 {
			return nil
		}
	}
	kernel.NewProc("GlobalFree").Call(h)
	return fmt.Errorf("Kopieren fehlgeschlagen")
}
func foreground() (string, string) {
	h := u("GetForegroundWindow")
	var pid uint32
	u("GetWindowThreadProcessId", h, ptr(&pid))
	p, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if e != nil {
		return "", ""
	}
	defer windows.CloseHandle(p)
	var b [2048]uint16
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(p, 0, &b[0], &n) != nil {
		return "", ""
	}
	app := filepath.Base(windows.UTF16ToString(b[:n]))
	b[0] = 0
	u("GetWindowTextW", h, ptr(&b[0]), uintptr(len(b)))
	return strings.TrimSuffix(app, filepath.Ext(app)), windows.UTF16ToString(b[:])
}
func youtubeWindow() string {
	app, title := foreground()
	switch strings.ToLower(app) {
	case "chrome", "msedge", "firefox", "opera", "brave", "vivaldi":
	default:
		return ""
	}
	if after, _, ok := strings.Cut(title, " - YouTube"); ok && after != "" {
		return after
	}
	return ""
}
func browserState(s *State) {
	if title := youtubeWindow(); title != "" {
		if s.Source != "YouTube" && !strings.Contains(title, s.Title) {
			s.Duration = 0
			s.Position = 0
			s.Cover = ""
		}
		s.Title = title
		s.Source = "YouTube"
		s.Artist = "YouTube"
		s.YouTube = true
		s.Media = true
	}
}
func fallbackYT(k string, n int) error {
	key := map[string]string{"play": "K", "rewind": "J", "forward": "L", "next": "SHIFT+N", "mute": "M", "fullscreen": "F", "theater": "T", "captions": "C", "faster": "SHIFT+PERIOD", "slower": "SHIFT+COMMA"}[k]
	if key == "" || youtubeWindow() == "" {
		return fmt.Errorf("YouTube")
	}
	return sendKey(key)
}

type winInput struct {
	Kind, Pad uint32
	Data      [32]byte
}

func input(v []winInput) error {
	if len(v) == 0 {
		return nil
	}
	r := u("SendInput", uintptr(len(v)), ptr(&v[0]), unsafe.Sizeof(v[0]))
	runtime.KeepAlive(v)
	return check(int(r) == len(v))
}
func keyInput(vk, scan uint16, flags uint32) winInput {
	var v winInput
	v.Kind = 1
	binary.LittleEndian.PutUint16(v.Data[:], vk)
	binary.LittleEndian.PutUint16(v.Data[2:], scan)
	binary.LittleEndian.PutUint32(v.Data[4:], flags)
	return v
}
func nativeKeys(s []string) error {
	v := make([]winInput, 2*len(s))
	for i, code := range s {
		n, e := strconv.Atoi(code)
		if e != nil || n < 1 || n > 255 {
			return fmt.Errorf("Taste")
		}
		var f uint32
		if n >= 33 && n <= 46 || n >= 91 && n <= 93 || n >= 166 {
			f = 1
		}
		v[i] = keyInput(uint16(n), 0, f)
		v[len(v)-i-1] = keyInput(uint16(n), 0, f|2)
	}
	return input(v)
}
func sendText(s string) error {
	v := []winInput{}
	for _, c := range utf16.Encode([]rune(s)) {
		v = append(v, keyInput(0, c, 4), keyInput(0, c, 6))
	}
	return input(v)
}
func nativeMouse(op string, x, y int) error {
	var m winInput
	b := m.Data[:]
	var flags uint32
	switch op {
	case "mouse.move":
		binary.LittleEndian.PutUint32(b, uint32(x))
		binary.LittleEndian.PutUint32(b[4:], uint32(y))
		flags = 1
	case "mouse.scroll":
		binary.LittleEndian.PutUint32(b[8:], uint32(y*120))
		flags = 0x800
	case "mouse.left", "mouse.right":
		flags = 2
		if op == "mouse.right" {
			flags = 8
		}
		binary.LittleEndian.PutUint32(b[12:], flags)
		up := m
		binary.LittleEndian.PutUint32(up.Data[12:], 2*flags)
		return input([]winInput{m, up})
	}
	binary.LittleEndian.PutUint32(b[12:], flags)
	return input([]winInput{m})
}

type comObject struct{ vt *[32]uintptr }

func comOK(r uintptr) error {
	if int32(r) < 0 {
		return fmt.Errorf("Windows COM 0x%08X", uint32(r))
	}
	return nil
}
func apartment() error { r, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2); return comOK(r) }
func endApartment()    { ole.NewProc("CoUninitialize").Call() }
func guid(s string) *windows.GUID {
	g, e := windows.GUIDFromString("{" + s + "}")
	if e != nil {
		panic(e)
	}
	return &g
}
func createObject(class, iid string) (*comObject, error) {
	var o *comObject
	r := call(ole.NewProc("CoCreateInstance"), ptr(guid(class)), 0, 1, ptr(guid(iid)), ptr(&o))
	return o, comOK(r)
}
func (o *comObject) do(i int, p ...any) error {
	if o == nil {
		return fmt.Errorf("Windows-Objekt nicht verfügbar")
	}
	args := append([]any{ptr(o)}, p...)
	v := rawArgs(args)
	r, _, _ := syscall.SyscallN(o.vt[i], v...)
	runtime.KeepAlive(args)
	return comOK(r)
}
func audioBasic(op string, x int, s *State) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if e := apartment(); e != nil {
		return e
	}
	defer endApartment()
	all, e := createObject("BCDE0395-E52F-467C-8E3D-C4579291692E", "A95664D2-9614-4F35-A746-DE8DB63617E6")
	if e != nil {
		return e
	}
	defer all.do(2)
	var dev, ep *comObject
	var flow uintptr
	if op == "mic" || op == "cough" {
		flow = 1
	}
	if e = all.do(4, flow, 1, ptr(&dev)); e != nil {
		return e
	}
	defer dev.do(2)
	if e = dev.do(3, ptr(guid("5CDF2C82-841E-4546-9722-0CF74078229A")), 23, 0, ptr(&ep)); e != nil {
		return e
	}
	defer ep.do(2)
	var muted int32
	if e = ep.do(15, ptr(&muted)); e != nil {
		return e
	}
	if s != nil {
		if flow == 1 {
			s.Mic = muted != 0
			s.MicOK = true
			return nil
		}
		var v float32
		if e = ep.do(9, ptr(&v)); e == nil {
			s.Volume = int(math.Round(float64(v) * 100))
			s.Mute = muted != 0
		}
		return e
	}
	if op == "volume" {
		if x < 0 || x > 100 {
			return fmt.Errorf("Lautstärke")
		}
		if e = ep.do(7, uintptr(math.Float32bits(float32(x)/100)), 0); e == nil && muted != 0 && x > 0 {
			return ep.do(14, 0, 0)
		}
		return e
	}
	if op == "cough" {
		return ep.do(14, uintptr(x), 0)
	}
	return ep.do(14, uintptr(1-muted), 0)
}
func basicState() State {
	s := emptyState()
	s.App, _ = foreground()
	audioBasic("volume", 0, &s)
	audioBasic("mic", 0, &s)
	return s
}
