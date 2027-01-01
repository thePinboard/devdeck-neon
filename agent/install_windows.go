package main

import (
	"bytes"
	"compress/gzip"

	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var packType = "setup"
var supportDir, installDir, portableDir, executable string

const appKey = "Software\\DevDeck"
const removeKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\DevDeck"
const mediaName = "app.devdeck.media"

var mediaKeys = []string{"Software\\Google\\Chrome\\NativeMessagingHosts\\" + mediaName, "Software\\Microsoft\\Edge\\NativeMessagingHosts\\" + mediaName}

func diagnose(msg string) {
	root := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(root) {
		return
	}
	d := filepath.Join(root, "DevDeck")
	if os.MkdirAll(d, 0700) != nil {
		return
	}
	f, e := os.OpenFile(filepath.Join(d, "Setup.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		defer f.Close()
		fmt.Fprintln(f, time.Now().Format(time.RFC3339), msg)
	}
}
func regWrite(path string, values map[string]string) error {
	k, _, e := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE|registry.QUERY_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	for n, v := range values {
		if e = k.SetStringValue(n, v); e != nil {
			return e
		}
		s, _, err := k.GetStringValue(n)
		if err != nil || s != v {
			return fmt.Errorf("Registrierung fehlgeschlagen: %s", path)
		}
	}
	return nil
}
func links() (map[string]string, error) {
	m := map[string]string{}
	for k, id := range map[string]*windows.KNOWNFOLDERID{"desk": windows.FOLDERID_Desktop, "menu": windows.FOLDERID_Programs, "start": windows.FOLDERID_Startup} {
		d, e := windows.KnownFolderPath(id, 0)
		if e != nil || !filepath.IsAbs(d) {
			if k == "menu" {
				return nil, fmt.Errorf("Startmenü nicht verfügbar")
			}
			continue
		}
		if k == "menu" {
			d = filepath.Join(d, "DevDeck")
		}
		m[k] = filepath.Join(d, "DevDeck Studio.lnk")
	}
	return m, nil
}
func shortcut(lnk, exe, args string) error {
	if !filepath.IsAbs(lnk) {
		return fmt.Errorf("Verknüpfungsordner ist nicht verfügbar")
	}
	if e := os.MkdirAll(filepath.Dir(lnk), 0700); e != nil {
		return e
	}
	if e := apartment(); e != nil {
		return e
	}
	defer endApartment()
	l, e := createObject("00021401-0000-0000-C000-000000000046", "000214F9-0000-0000-C000-000000000046")
	if e != nil {
		return e
	}
	defer l.do(2)
	if e = l.do(20, txt(exe)); e != nil {
		return e
	}
	if e = l.do(9, txt(filepath.Dir(exe))); e != nil {
		return e
	}
	if e = l.do(11, txt(args)); e != nil {
		return e
	}
	var pf *comObject
	if e = l.do(0, ptr(guid("0000010B-0000-0000-C000-000000000046")), ptr(&pf)); e != nil {
		return e
	}
	defer pf.do(2)
	if e = pf.do(6, txt(lnk), 1); e != nil {
		return e
	}
	if !existing(lnk) {
		return fmt.Errorf("Verknüpfung wurde nicht erstellt: %s", lnk)
	}
	return nil
}
func mediaRegister(dir string) error {
	p := filepath.Join(dir, mediaName+".json")
	b, _ := json.MarshalIndent(map[string]any{"name": mediaName, "description": "DevDeck Media", "path": filepath.Join(dir, "DevDeck.Media.exe"), "type": "stdio", "allowed_origins": []string{"chrome-extension://phcffaalepldcdjoedeopehfnkiilmec/"}}, "", "  ")
	if e := writeChecked(p, b); e != nil {
		return e
	}
	for _, k := range mediaKeys {
		if e := regWrite(k, map[string]string{"": p}); e != nil {
			return e
		}
	}
	return nil
}
func walkPayload(fn func(string, string) error) error {
	return fs.WalkDir(payload, "payload", func(name string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		return fn(name, filepath.FromSlash(strings.TrimSuffix(strings.TrimPrefix(name, "payload/"), ".gz")))
	})
}
func writeChecked(name string, b []byte) error {
	if old, e := os.ReadFile(name); e == nil && bytes.Equal(old, b) {
		return nil
	}
	if e := os.MkdirAll(filepath.Dir(name), 0700); e != nil {
		return e
	}
	if e := put(name, b); e != nil {
		return fmt.Errorf("Schreiben von %s fehlgeschlagen. Falls die Datei belegt ist, DevDeck und die Browser schließen.\n%w", name, e)
	}
	t, e := os.ReadFile(name)
	if e != nil || !bytes.Equal(t, b) {
		return fmt.Errorf("Dateiprüfung fehlgeschlagen: %s", name)
	}
	return nil
}
func deploy(dir string) error {
	e := walkPayload(func(name, rel string) error {
		b, e := payload.ReadFile(name)
		if e != nil {
			return e
		}
		if strings.HasSuffix(name, ".gz") {
			gz, e := gzip.NewReader(bytes.NewReader(b))
			if e != nil {
				return e
			}
			defer gz.Close()
			b, e = io.ReadAll(gz)
			if e != nil {
				return e
			}
		}
		return writeChecked(filepath.Join(dir, rel), b)
	})
	if e != nil {
		return e
	}
	dest := filepath.Join(dir, "DevDeck.exe")
	if !strings.EqualFold(dest, executable) {
		b, e := os.ReadFile(executable)
		if e != nil {
			return e
		}
		if e = writeChecked(dest, b); e != nil {
			return e
		}
	}
	return nil
}
func occupied() bool {
	l, e := net.Listen("tcp4", office)
	if e != nil {
		return true
	}
	l.Close()
	return false
}
func closeActive() error {
	if !occupied() {
		return nil
	}
	root, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	if t, e := os.ReadFile(filepath.Join(root, "DevDeck", "running")); e == nil && len(t) == 43 {
		client := &http.Client{Timeout: 1800 * time.Millisecond, Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		defer client.CloseIdleConnections()
		r, _ := http.NewRequest("POST", "http://"+office+"/api", strings.NewReader("{\"Op\":\"exit\"}"))
		r.Header.Set("Origin", "http://"+office)
		r.Header.Set("X-DevDeck", string(t))
		if res, e := client.Do(r); e == nil {
			res.Body.Close()
			if res.StatusCode == 200 {
				for i := 0; i < 40; i++ {
					time.Sleep(125 * time.Millisecond)
					if !occupied() {
						time.Sleep(500 * time.Millisecond)
						return nil
					}
				}
			}
		}
	}
	return fmt.Errorf("Port 8766 ist belegt. Bitte die alte DevDeck-Version im Infobereich oder im Task-Manager beenden und erneut versuchen.")
}
func install(addDesktop, auto bool) (string, error) {
	dir := installDir
	exe := filepath.Join(dir, "DevDeck.exe")
	diagnose("Setup " + version + " gestartet in " + dir)
	ll, e := links()
	if e != nil {
		return "", e
	}
	if e = closeActive(); e != nil {
		return "", e
	}
	if e = deploy(dir); e != nil {
		return "", e
	}
	if e = regWrite(appKey, map[string]string{"Path": dir, "Version": version}); e != nil {
		return "", e
	}
	if e = regWrite(removeKey, map[string]string{"DisplayName": "DevDeck Studio", "DisplayVersion": version, "DisplayIcon": exe, "InstallLocation": dir, "UninstallString": "\"" + exe + "\" --remove"}); e != nil {
		return "", e
	}
	var warnings []string
	for _, k := range []string{"menu", "desk", "start"} {
		if k == "desk" && !addDesktop || k == "start" && !auto {
			if ll[k] != "" {
				os.Remove(ll[k])
			}
			continue
		}
		arg := ""
		if k == "start" {
			arg = "--background"
		}
		if err := shortcut(ll[k], exe, arg); err != nil {
			warnings = append(warnings, "Verknüpfung ("+k+"): "+err.Error())
		}
	}
	for _, k := range mediaKeys {
		if regString(registry.CURRENT_USER, k, "") != "" {
			if e = mediaRegister(dir); e != nil {
				warnings = append(warnings, e.Error())
			}
			break
		}
	}
	if ll["menu"] != "" {
		os.Remove(filepath.Join(filepath.Dir(ll["menu"]), "Deinstallieren.lnk"))
	}
	if existing(filepath.Join(dir, "Uninstall.exe")) && existing(filepath.Join(dir, "README.md")) {
		os.Remove(filepath.Join(dir, "Uninstall.exe"))
	}
	diagnose("Installierte Dateien geprüft. " + strings.Join(warnings, "\n"))
	return strings.Join(warnings, "\n"), nil
}
func remove() error {
	if !strings.EqualFold(regString(registry.CURRENT_USER, appKey, "Path"), installDir) {
		return fmt.Errorf("Keine passende Installation gefunden")
	}
	if !ask(0, "DevDeck deinstallieren", "DevDeck Studio und die Verknüpfungen entfernen? Ein laufendes DevDeck wird beendet. Profile und Kopplungen bleiben erhalten.\n\nBitte zuerst die DevDeck-Erweiterung im Browser entfernen.") {
		return nil
	}
	if e := closeActive(); e != nil {
		return e
	}
	exe := filepath.Join(installDir, "DevDeck.exe")
	for i := 0; i < 25 && existing(exe); i++ {
		if e := os.Remove(exe); e != nil {
			if i == 24 {
				return e
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	var failures []string
	walkPayload(func(_ string, rel string) error {
		p := filepath.Join(installDir, rel)
		if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
			failures = append(failures, e.Error())
		}
		return nil
	})
	for _, k := range mediaKeys {
		if strings.EqualFold(regString(registry.CURRENT_USER, k, ""), filepath.Join(installDir, mediaName+".json")) {
			registry.DeleteKey(registry.CURRENT_USER, k)
		}
	}
	for _, rel := range []string{mediaName + ".json", "Browser\\app.devdeck.media.json", "Browser", "Lizenzen", "README.md"} {
		os.Remove(filepath.Join(installDir, rel))
	}
	ll, _ := links()
	for _, lnk := range ll {
		os.Remove(lnk)
	}
	if ll["menu"] != "" {
		os.Remove(filepath.Dir(ll["menu"]))
	}
	os.Remove(installDir)
	registry.DeleteKey(registry.CURRENT_USER, removeKey)
	registry.DeleteKey(registry.CURRENT_USER, appKey)
	if len(failures) > 0 {
		return fmt.Errorf("Verbliebene Dateien nach dem Schließen des Browsers entfernen:\n%s", strings.Join(failures, "\n"))
	}
	diagnose("Deinstallation abgeschlossen")
	notice(0, "DevDeck Studio", "DevDeck Studio wurde entfernt. Deine persönlichen Einstellungen bleiben gespeichert.")
	return nil
}
func bootstrap() (bool, error) {
	var e error
	executable, e = os.Executable()
	if e != nil {
		return true, e
	}
	root, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if e != nil || !filepath.IsAbs(root) {
		root = os.Getenv("LOCALAPPDATA")
	}
	if !filepath.IsAbs(root) {
		return true, fmt.Errorf("Lokaler Benutzerordner ist nicht verfügbar")
	}
	installDir = filepath.Join(root, "Programs", "DevDeck")
	portableDir = filepath.Join(root, "DevDeck", "Portable-"+version)
	supportDir = filepath.Dir(executable)
	if packType == "msi" {
		return false, nil
	}
	opt := ""
	if len(os.Args) > 1 {
		opt = os.Args[1]
	}
	if opt == "--cleanup" {
		return true, remove()
	}
	if opt == "--remove" && strings.EqualFold(supportDir, installDir) {
		helper := filepath.Join(os.TempDir(), "DevDeck-Remove-"+version+".exe")
		b, e := os.ReadFile(executable)
		if e != nil {
			return true, e
		}
		if e = writeChecked(helper, b); e != nil {
			return true, e
		}
		return true, spawn(helper, "--cleanup")
	}
	if strings.EqualFold(executable, filepath.Join(installDir, "DevDeck.exe")) || strings.EqualFold(executable, filepath.Join(portableDir, "DevDeck.exe")) {
		return false, nil
	}
	if packType == "setup" {
		return true, runWindow(nil)
	}
	if raiseExisting() {
		return true, nil
	}
	if e := deploy(portableDir); e != nil {
		return true, e
	}
	return true, spawn(filepath.Join(portableDir, "DevDeck.exe"))
}
