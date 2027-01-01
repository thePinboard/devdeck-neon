package main

import (
	"fmt"
	"github.com/skip2/go-qrcode"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const studioClass = "DevDeck.Studio.Control.110"
const setupClass = "DevDeck.Studio.Installer.110"

var gdi = windows.NewLazySystemDLL("gdi32.dll")

func g(n string, args ...any) uintptr { return call(gdi.NewProc(n), args...) }

type rect struct{ left, top, right, bottom int32 }
type winClass struct {
	size, style                        uint32
	cb                                 uintptr
	extra, more                        int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	small                              uintptr
}
type message struct {
	hwnd       uintptr
	code       uint32
	w, l       uintptr
	t, x, y, z uint32
}
type paintStruct struct {
	dc              uintptr
	erase           int32
	r               rect
	restore, update int32
	more            [32]byte
}
type window struct {
	app                              *Agent
	h, instance, mark                uintptr
	labels                           map[int]string
	scale, ww, hh                    int
	controls                         map[int]uintptr
	fonts                            [5]uintptr
	ips                              []string
	code, tag                        string
	qr                               [][]bool
	status, network, media, qrstatus string
	busy                             bool
}

func ask(h uintptr, title, text string) bool {
	v, _ := windows.MessageBox(windows.HWND(h), wide(text), wide(title), 0x24)
	return v == 6
}
func notice(h uintptr, title, text string) {
	windows.MessageBox(windows.HWND(h), wide(text), wide(title), 0x40)
}
func warn(h uintptr, e error) {
	diagnose(e.Error())
	windows.MessageBox(windows.HWND(h), wide(e.Error()), wide("DevDeck Studio"), 0x30)
}
func raiseExisting() bool {
	h := u("FindWindowW", txt(studioClass), 0)
	if h == 0 {
		return false
	}
	u("ShowWindow", h, 9)
	u("SetForegroundWindow", h)
	return true
}
func (d *window) px(i int) int { return (i*d.scale + 48) / 96 }
func (d *window) box(x, y, w, h int) rect {
	return rect{int32(d.px(x)), int32(d.px(y)), int32(d.px(x + w)), int32(d.px(y + h))}
}
func rgb(c int) int { return c>>16 | (c & 0xff00) | ((c & 255) << 16) }
func paint(dc uintptr, b rect, col int) {
	brush := g("CreateSolidBrush", rgb(col))
	u("FillRect", dc, ptr(&b), brush)
	g("DeleteObject", brush)
}
func (d *window) line(dc uintptr, x, y, w, font, col int, s string) {
	box := d.box(x, y, w, 42)
	g("SelectObject", dc, d.fonts[font])
	g("SetTextColor", dc, rgb(col))
	u("DrawTextW", dc, txt(s), -1, ptr(&box), 0x8820)
}
func (d *window) add(id int, kind, label string, x, y, w, h, style int) {
	r := d.box(x, y, w, h)
	c := u("CreateWindowExW", 0, txt(kind), txt(label), 0x50010000|style, r.left, r.top, r.right-r.left, r.bottom-r.top, d.h, id, d.instance, 0)
	d.controls[id] = c
	if id == 3 || id == 4 || id == 10 {
		api := windows.NewLazySystemDLL("uxtheme.dll").NewProc("SetWindowTheme")
		if api.Find() == nil {
			call(api, c, txt(""), txt(""))
		}
	}
	u("SendMessageW", c, 0x30, d.fonts[1], 1)
}
func (d *window) button(id int, label string, x, y, w int) {
	d.labels[id] = label
	d.add(id, "BUTTON", label, x, y, w, 37, 11)
}
func (d *window) check(id int, label string, y int, state bool) {
	d.add(id, "BUTTON", label, 34, y, 550, 25, 3)
	if state {
		u("SendMessageW", d.controls[id], 0xf1, 1, 0)
	}
}
func (d *window) checked(id int) bool { return u("SendMessageW", d.controls[id], 0xf0, 0, 0) == 1 }
func (d *window) init() {
	face := "Segoe UI"
	for _, file := range []string{"ui/DMSans_400Regular.ttf", "ui/DMSans_700Bold.ttf"} {
		if b, err := web.ReadFile(file); err == nil {
			var n uint32
			if g("AddFontMemResourceEx", ptr(&b[0]), len(b), 0, ptr(&n)) != 0 && n > 0 {
				face = "DM Sans"
			}
		}
	}
	for i, size := range []int{13, 15, 17, 22, 27} {
		w := 400
		if i == 0 || i > 1 {
			w = 700
		}
		d.fonts[i] = g("CreateFontW", -d.px(size), 0, 0, 0, w, 0, 0, 0, 1, 0, 0, 5, 0, txt(face))
	}
	if d.app == nil {
		ll, _ := links()
		d.check(3, "Verknüpfung auf dem Desktop", 212, true)
		d.check(4, "Beim Anmelden minimiert starten", 243, existing(ll["start"]))
		d.button(1, "Installieren und starten", 34, 346, 208)
		d.button(2, "Ohne Installation starten", 254, 346, 213)
		d.button(5, "Abbrechen", 479, 346, 145)
		u("SetFocus", d.controls[1])
	} else {
		d.add(10, "COMBOBOX", "", 32, 156, 261, 175, 0x00200003)
		d.button(11, "Aktualisieren", 305, 153, 124)
		d.button(12, "QR-Code anzeigen", 32, 203, 191)
		d.button(13, "Code kopieren", 234, 203, 195)
		u("EnableWindow", d.controls[13], 0)
		d.button(14, "Deck bearbeiten", 32, 303, 191)
		d.button(15, "Editor-Link kopieren", 234, 303, 195)
		d.button(16, "YouTube öffnen", 32, 393, 191)
		d.button(17, "Browser verbinden", 234, 393, 195)
		d.button(18, "Hilfe", 472, 466, 112)
		d.button(19, "Beenden", 594, 466, 125)
		d.reload()
		d.tick()
		u("SetTimer", d.h, 1, 1000, 0)
		if (len(os.Args) > 1 && os.Args[1] == "--welcome" || packType == "msi" && len(os.Args) == 1) && len(d.ips) > 1 {
			d.app.Lock()
			fresh := len(d.app.config.Devices) == 0
			d.app.Unlock()
			if fresh {
				d.mint()
			}
		}
	}
}
func (d *window) reload() {
	d.clearCode()
	d.ips = ips()
	c := d.controls[10]
	u("SendMessageW", c, 0x14b, 0, 0)
	for _, ip := range d.ips {
		label := ip + "   ·   LAN"
		if ip == "127.0.0.1" {
			label = ip + "   ·   nur USB / ADB"
		}
		u("SendMessageW", c, 0x143, 0, txt(label))
	}
	u("SendMessageW", c, 0x14e, 0, 0)
	d.refresh()
}
func (d *window) refresh() { u("InvalidateRect", d.h, 0, 0) }
func (d *window) clearCode() {
	if d.tag != "" {
		d.app.Lock()
		if d.app.pair == d.tag {
			d.app.pair = ""
		}
		d.app.Unlock()
	}
	d.qr = nil
	d.code = ""
	d.tag = ""
	d.qrstatus = ""
	u("EnableWindow", d.controls[13], 0)
}
func (d *window) mint() {
	i := int(u("SendMessageW", d.controls[10], 0x147, 0, 0))
	if i < 0 || i >= len(d.ips) || !addressOK(d.ips[i]) {
		d.reload()
		notice(d.h, "Netzwerk", "Die Adresse hat sich geändert. Wähle die IP deines PCs aus.")
		return
	}
	d.app.Lock()
	raw := d.app.invitation(d.ips[i])
	d.tag = d.app.pair
	d.app.Unlock()
	q, e := qrcode.New(raw, qrcode.Medium)
	if e != nil {
		warn(d.h, e)
		return
	}
	d.code = raw
	d.qr = q.Bitmap()
	u("EnableWindow", d.controls[13], 1)
	d.tick()
	d.refresh()
}
func (d *window) tick() {
	if d.app == nil {
		return
	}
	a := d.app
	a.Lock()
	sec := int(time.Until(a.expiry).Seconds() + 0.99)
	valid := a.pair != "" && a.pair == d.tag && sec > 0
	on, n, enabled := len(a.live), len(a.config.Devices), a.config.Deck.YouTube
	a.Unlock()
	prev := d.status + d.network + d.qrstatus + d.media
	if d.tag != "" && !valid {
		d.clearCode()
		d.refresh()
	}
	if valid {
		d.qrstatus = fmt.Sprintf("Einmalcode   ·   noch %d s", sec)
	}
	d.status = fmt.Sprintf("%d online   /   %d gekoppelt", on, n)
	d.network = "Windows-Basissteuerung aktiv"
	if bridgeStatus.Load() {
		d.network = "Windows-Medienmodul aktiv"
	} else if !dotNet {
		d.network = "Basissteuerung   ·   .NET 4.8 fehlt"
	}
	d.media = "YouTube   /   Browser einrichten"
	if enabled {
		d.media = "YouTube   /   Vordergrundmodus"
		if a.yt.connected() {
			d.media = "YouTube   /   Browser verbunden"
		}
	}
	if prev != d.status+d.network+d.qrstatus+d.media {
		d.refresh()
	}
}
func (d *window) draw(dest uintptr) {
	mem := g("CreateCompatibleDC", dest)
	bmp := g("CreateCompatibleBitmap", dest, d.px(d.ww), d.px(d.hh))
	old := g("SelectObject", mem, bmp)
	defer func() {
		g("BitBlt", dest, 0, 0, d.px(d.ww), d.px(d.hh), mem, 0, 0, 0xcc0020)
		g("SelectObject", mem, old)
		g("DeleteObject", bmp)
		g("DeleteDC", mem)
	}()
	const ink = 0xf6f5ff
	const gray = 0xc3b9d1
	const teal = 0x83ff69
	g("SetBkMode", mem, 1)
	paint(mem, d.box(0, 0, d.ww, d.hh), 0x08070c)
	paint(mem, d.box(0, 0, d.ww, 82), 0x161023)
	paint(mem, d.box(0, 81, d.ww, 1), 0x563582)
	paint(mem, d.box(0, 0, 4, 82), 0x9656ff)
	if d.mark > 1 {
		u("DrawIconEx", mem, d.px(25), d.px(16), d.mark, d.px(50), d.px(50), 0, 0, 3)
	}
	d.line(mem, 85, 12, 310, 4, 0xffffff, "DevDeck Studio")
	sub := "WINDOWS   /   1.1.0     +     ANDROID"
	if d.app == nil {
		sub = "SETUP   /   1.1.0   /   WINDOWS 10 + 11   /   x64"
	}
	d.line(mem, 87, 49, 330, 0, 0x83ff69, sub)
	if d.app == nil {
		d.line(mem, 34, 104, 580, 3, ink, "Dein Smartphone als Steuerpult")
		d.line(mem, 34, 143, 580, 1, gray, "Installation für dein Benutzerkonto. Profile und Kopplungen bleiben erhalten.")
		d.line(mem, 34, 169, 580, 1, gray, "Ein laufendes DevDeck wird beim Update geschlossen.")
		d.line(mem, 34, 282, 585, 0, teal, "ZIEL    /    "+installDir)
		d.line(mem, 34, 306, 585, 0, gray, "Direktstart ohne Installation nutzt einen Ordner unter LocalAppData.")
		return
	}
	d.line(mem, 475, 20, 245, 2, 0xffffff, d.status)
	d.line(mem, 475, 46, 245, 0, 0x83ff69, d.app.host)
	d.line(mem, 32, 104, 395, 3, ink, "Android koppeln")
	d.line(mem, 33, 133, 391, 0, gray, "WLAN ODER LAN   /   IP-ADRESSE DIESES PCS")
	d.line(mem, 32, 261, 409, 2, ink, "Deck und Geräte")
	d.line(mem, 32, 283, 415, 0, gray, "Tasten anpassen und Geräte verwalten")
	d.line(mem, 32, 358, 403, 2, teal, d.media)
	paint(mem, d.box(456, 104, 275, 326), 0x181122)
	if len(d.qr) > 0 {
		b := d.box(466, 114, 255, 255)
		paint(mem, b, 0xffffff)
		n := int32(len(d.qr))
		k := (b.right - b.left) / n
		x := b.left + (b.right-b.left-k*n)/2
		y := b.top + (b.bottom-b.top-k*n)/2
		brush := g("CreateSolidBrush", rgb(0x0d1826))
		for row, line := range d.qr {
			for col := 0; col < len(line); {
				if !line[col] {
					col++
					continue
				}
				start := col
				for col < len(line) && line[col] {
					col++
				}
				r := rect{x + int32(start)*k, y + int32(row)*k, x + int32(col)*k, y + int32(row+1)*k}
				u("FillRect", mem, ptr(&r), brush)
			}
		}
		g("DeleteObject", brush)
		d.line(mem, 473, 378, 250, 2, ink, "In DevDeck scannen")
		d.line(mem, 473, 402, 242, 0, teal, d.qrstatus)
	} else {
		d.line(mem, 477, 133, 240, 0, teal, "SCHNELLSTART")
		for i, s := range []string{"1    PC und Android ins gleiche", "      private Netzwerk bringen.", "2    Die WLAN- oder LAN-IP", "      dieses PCs auswählen.", "3    QR-Code anzeigen und", "      in DevDeck scannen."} {
			d.line(mem, 477, 169+i*25+(i/2)*15, 241, 1, ink, s)
		}
		if len(d.ips) == 1 {
			d.line(mem, 477, 384, 244, 0, 0xff92ae, "Keine private LAN-IP gefunden")
		} else {
			d.line(mem, 477, 384, 244, 0, teal, "Gekoppelt? Fenster minimieren.")
		}
	}
	paint(mem, d.box(0, 447, d.ww, 1), 0x43315a)
	d.line(mem, 32, 464, 432, 1, ink, d.network)
	d.line(mem, 32, 488, 432, 0, gray, "PC aktiv lassen   /   TCP 8765 im privaten Netz")
}
func (d *window) enableYT(register bool) error {
	if register {
		if e := mediaRegister(supportDir); e != nil {
			return e
		}
	}
	a := d.app
	a.Lock()
	defer a.Unlock()
	if a.config.Deck.YouTube {
		return nil
	}
	s := a.config
	s.Deck.YouTube = true
	if e := a.save(s); e != nil {
		return e
	}
	a.rev++
	return nil
}
func (d *window) linkBrowser() {
	if e := d.enableYT(true); e != nil {
		warn(d.h, e)
		return
	}
	file := filepath.Join(supportDir, "Browser")
	name, exe, uri := "Edge", "msedge.exe", "edge://extensions/"
	edge, chrome := browserExe("msedge.exe") != "", browserExe("chrome.exe") != ""
	if chrome && (!edge || ask(d.h, "Browser auswählen", "Chrome verwenden?\n\nJa für Chrome, Nein für Microsoft Edge.")) {
		name, exe, uri = "Chrome", "chrome.exe", "chrome://extensions/"
	}
	msg := "Die PC-Verbindung ist aktiviert.\n\n1. In " + name + " die Seite " + uri + " öffnen.\n2. Entwicklermodus einschalten und „Entpackte Erweiterung laden“ wählen.\n3. Diesen Ordner auswählen und YouTube-Tabs neu laden.\n\n" + file + "\n\nEin Video starten. Bei Erfolg steht im Studio „Browser verbunden“.\n\nOrdnerpfad kopieren und Erweiterungsseite öffnen?"
	if !ask(d.h, "YouTube mit DevDeck verbinden", msg) {
		return
	}
	if e := clip(d.h, file); e != nil {
		warn(d.h, e)
	}
	if e := browser(uri, exe); e != nil {
		warn(d.h, e)
	}
}
func (d *window) openURL(s string) {
	if err := browser(s, ""); err != nil {
		if ask(d.h, "Browser öffnen", err.Error()+"\n\nLink in die Zwischenablage kopieren?") {
			if e := clip(d.h, s); e != nil {
				warn(d.h, e)
			}
		}
	}
}
func (d *window) execute(id, action int) {
	if d.busy {
		return
	}
	d.busy = true
	defer func() { d.busy = false }()
	if d.app == nil {
		if id == 5 {
			u("DestroyWindow", d.h)
			return
		}
		if id != 1 && id != 2 {
			return
		}
		u("SetWindowTextW", d.h, txt("DevDeck  ·  Dateien werden geprüft"))
		var e error
		dir := installDir
		var info string
		if id == 1 {
			info, e = install(d.checked(3), d.checked(4))
		} else {
			if raiseExisting() {
				u("DestroyWindow", d.h)
				return
			}
			dir = portableDir
			e = deploy(dir)
		}
		if info != "" {
			notice(d.h, "DevDeck wurde installiert", info+"\n\nDirektstart über "+filepath.Join(dir, "DevDeck.exe"))
		}
		if e == nil {
			e = spawn(filepath.Join(dir, "DevDeck.exe"), "--welcome")
		}
		if e != nil {
			u("SetWindowTextW", d.h, txt("DevDeck Studio – Setup"))
			warn(d.h, e)
			return
		}
		u("DestroyWindow", d.h)
		return
	}
	url := "http://" + office + "/#" + d.app.admin
	switch id {
	case 10:
		if action == 1 {
			d.clearCode()
			d.refresh()
		}
	case 11:
		d.reload()
	case 12:
		d.mint()
	case 13, 15:
		if id == 13 {
			url = d.code
			if url == "" {
				return
			}
		}
		if e := clip(d.h, url); e != nil {
			warn(d.h, e)
		} else {
			notice(d.h, "DevDeck Studio", "Kopiert. Diesen persönlichen Zugang nur auf eigenen Geräten verwenden.")
		}
	case 14:
		d.openURL(url)
	case 16:
		if e := d.enableYT(false); e != nil {
			warn(d.h, e)
			return
		}
		d.openURL("https://www.youtube.com/")
	case 17:
		d.linkBrowser()
	case 18:
		notice(d.h, "DevDeck Studio  ·  Hilfe", "Kopplung im privaten LAN\nWähle die IPv4-Adresse des PCs im selben Netz wie dein Android-Gerät. 127.0.0.1 ist nur für ADB per USB. Erlaube DevDeck in der Windows-Firewall nur im privaten Netz. Keine Router-Portfreigabe einrichten.\n\nYouTube\n„YouTube öffnen“ schaltet die Steuerung des aktiven Videos im Vordergrund ein. Für Hintergrund und Zeitleiste einmal „Browser verbinden“ wählen.\n\nDeck bearbeiten\nBei Problemen den Editor-Link in die Adresszeile eines Browsers auf diesem PC einfügen. Beim Schließen von Studio endet die Verbindung. Für weitere Medienfunktionen wird .NET Framework 4.8 verwendet.\n\nDiagnose unter %LOCALAPPDATA%\\DevDeck\\Setup.log")
	case 19:
		u("DestroyWindow", d.h)
	}
}
func (d *window) proc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x2b:
		if l != 0 && d.drawButton((*drawItem)(unsafe.Pointer(l))) {
			return 1
		}
	case 0x133, 0x134, 0x135, 0x138:
		bg := 0x08070c
		fg := 0xe6e1f3
		if msg == 0x134 || msg == 0x133 || l == d.controls[10] {
			bg = 0x1b112a
			fg = 0x83ff69
		}
		g("SetTextColor", w, rgb(fg))
		g("SetBkColor", w, rgb(bg))
		g("SetDCBrushColor", w, rgb(bg))
		return g("GetStockObject", 18)
	case 0x14:
		return 1
	case 0xf:
		var ps paintStruct
		dc := u("BeginPaint", h, ptr(&ps))
		if d.fonts[0] != 0 {
			d.draw(dc)
		}
		u("EndPaint", h, ptr(&ps))
		return 0
	case 0x111:
		d.execute(int(w&65535), int(w>>16))
		return 0
	case 0x113:
		d.tick()
		return 0
	case 2:
		u("PostQuitMessage", 0)
		return 0
	}
	return u("DefWindowProcW", h, msg, w, l)
}
func desktop(a *Agent) error { return runWindow(a) }
func runWindow(a *Agent) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u("SetProcessDPIAware")
	d := &window{app: a, ww: 756, hh: 525, controls: map[int]uintptr{}, labels: map[int]string{}}
	class, title := studioClass, "DevDeck Studio – PC verbinden"
	if a == nil {
		class = setupClass
		title = "DevDeck Studio – Setup"
		d.ww = 658
		d.hh = 408
	}
	dc := u("GetDC", 0)
	d.scale = int(g("GetDeviceCaps", dc, 88))
	u("ReleaseDC", 0, dc)
	if d.scale < 96 {
		d.scale = 96
	}
	sw, sh := int(u("GetSystemMetrics", 0)), int(u("GetSystemMetrics", 1))
	d.scale = min(d.scale, max(75, (sh-100)*96/d.hh), max(75, (sw-36)*96/d.ww))
	d.instance = call(kernel.NewProc("GetModuleHandleW"), 0)
	icon := call(windows.NewLazySystemDLL("shell32.dll").NewProc("ExtractIconW"), d.instance, txt(executable), 0)
	d.mark = icon
	wc := winClass{cb: syscall.NewCallback(d.proc), instance: d.instance, icon: icon, small: icon, cursor: u("LoadCursorW", 0, 32512), background: 6, name: wide(class)}
	wc.size = uint32(unsafe.Sizeof(wc))
	if u("RegisterClassExW", ptr(&wc)) == 0 {
		return fmt.Errorf("Windows-Fenster konnte nicht registriert werden")
	}
	style := 0x02ca0000
	r := d.box(0, 0, d.ww, d.hh)
	u("AdjustWindowRectEx", ptr(&r), style, 0, 0)
	width, height := int(r.right-r.left), int(r.bottom-r.top)
	d.h = u("CreateWindowExW", 0, txt(class), txt(title), style, (sw-width)/2, (sh-height)/2, width, height, 0, 0, d.instance, 0)
	if d.h == 0 {
		return fmt.Errorf("DevDeck-Fenster konnte nicht geöffnet werden")
	}
	// Best effort on Windows versions supporting dark title bars.
	if p := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute"); p.Find() == nil {
		on := uint32(1)
		if call(p, d.h, 20, ptr(&on), 4) != 0 {
			call(p, d.h, 19, ptr(&on), 4)
		}
	}
	d.init()
	mode := 1
	if len(os.Args) > 1 && os.Args[1] == "--background" {
		mode = 2
	}
	u("ShowWindow", d.h, mode)
	u("UpdateWindow", d.h)
	var m message
	for {
		v := int32(u("GetMessageW", ptr(&m), 0, 0, 0))
		if v <= 0 {
			break
		}
		if m.code == 0x100 && m.w == 27 && a == nil {
			u("DestroyWindow", d.h)
			continue
		}
		if m.code >= 0x100 && m.code <= 0x109 && u("IsDialogMessageW", d.h, ptr(&m)) != 0 {
			continue
		}
		u("TranslateMessage", ptr(&m))
		u("DispatchMessageW", ptr(&m))
	}
	for _, font := range d.fonts {
		g("DeleteObject", font)
	}
	return nil
}

type drawItem struct {
	Kind, ID, Index, Action, State uint32
	Window, DC                     uintptr
	Box                            rect
	Data                           uintptr
}

func (d *window) drawButton(it *drawItem) bool {
	id := int(it.ID)
	title, ok := d.labels[id]
	if !ok || it.Kind != 4 {
		return false
	}
	bg, fg, stroke := 0x1b132c, 0xeee7ff, 0x583988
	if id == 1 || id == 12 {
		bg, fg, stroke = 0x83ff69, 0x091008, 0xa4ff94
	}
	if id == 14 || id == 17 {
		bg, fg, stroke = 0x512397, 0xfdfbff, 0x9a61ff
	}
	if id == 19 || id == 5 || id == 18 {
		bg, fg, stroke = 0x121019, 0xddd5ed, 0x3e334f
	}
	if it.State&1 != 0 {
		bg, fg, stroke = 0x7f39ef, 0xffffff, 0xca9aff
	}
	if it.State&4 != 0 {
		bg, fg, stroke = 0x15121b, 0x968ca9, 0x30293c
	}
	if it.State&16 != 0 && it.State&0x200 == 0 {
		stroke = 0xfafff7
	}
	dc, r := it.DC, it.Box
	paint(dc, r, 0x08070c)
	pen := g("CreatePen", 0, 1, rgb(stroke))
	br := g("CreateSolidBrush", rgb(bg))
	op := g("SelectObject", dc, pen)
	ob := g("SelectObject", dc, br)
	g("RoundRect", dc, r.left, r.top, r.right, r.bottom, d.px(16), d.px(16))
	g("SelectObject", dc, op)
	g("SelectObject", dc, ob)
	g("DeleteObject", pen)
	g("DeleteObject", br)
	of := g("SelectObject", dc, d.fonts[1])
	g("SetBkMode", dc, 1)
	g("SetTextColor", dc, rgb(fg))
	u("DrawTextW", dc, txt(title), -1, ptr(&r), 0x825)
	g("SelectObject", dc, of)
	return true
}
