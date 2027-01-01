# DevDeck Neon 1.1.0 – Prüfbericht

**Stand 1. Januar 2027** · Android 8 bis 17 · Windows 10 und 11 x64 · Linux x86-64

## Ergebnis und Grenzen

Installation, Start, QR-Kopplung, Wiederverbindung, mehrere PC-Aktionen und die neue Bedienfläche bestanden die unten aufgeführten Tests. Die Windows-Läufe nutzten Wine in einer isolierten virtuellen Maschine. Die Tests ersetzen keinen Abnahmelauf auf dem betroffenen Windows-Rechner und einem physischen Android-Gerät.

Der frühere Screenshot zeigt eine Zugriffsverweigerung auf die heruntergeladene Setup-EXE. Der konkrete Auslöser auf diesem PC ist unbekannt. Die neue MSI enthält das Programm und seine Komponenten einzeln. Windows Installer installiert sie für das jeweilige Benutzerkonto und legt Verknüpfungen direkt zur Anwendung an. Es gibt keine Abhängigkeit vom vorherigen EXE-Setup oder einer Browser-Dateizuordnung für die QR-Kopplung. Eine lokale Ausführungsrichtlinie kann weiterhin eingreifen. Beide Windows-Installationsformate sind ohne Authenticode-Signatur.

## Prüfumfang

| Bereich | Geprüftes Verhalten | Ergebnis |
|---|---|---|
| Windows MSI | Installation mit msiexec, Desktop-Verknüpfung, Start des installierten Programms, Anzeige des QR-Codes, Deinstallation unter Erhalt der Konfiguration | Bestanden, beide Aufrufe mit Rückgabecode 0 |
| Windows EXE | Setup-Fenster, Installation, Startmenü und Desktop, Öffnen der Browser-Einrichtung, Neustart über Verknüpfung | Bestanden |
| Kopplung | Den QR-Code aus dem Windows-Fenster per ZXing gelesen. Android-Verbindungslogik mit OkHttp in der JVM gegen die installierte Windows-Version geprüft. Abweichenden Zertifikatsfingerabdruck abgelehnt, mit korrektem Fingerabdruck Layout und Status geladen | Bestanden |
| Aktionen | Unicode-Eingabe im Editor, Kopierbefehl, Weiterleitung der YouTube-Adresse an einen Testbrowser, abgelehnter ungültiger Reglerwert, verbrauchter Kopplungscode, erneute Anmeldung und Widerruf | Bestanden |
| Android-Paket | Signaturverfahren v2 und v3, minimale API 26, Ziel-API 37, Launcher, 13 identische UI-Dateien in APK und Quellordner | Bestanden |
| Android-Lebenszyklus | 20 Robolectric-Tests mit Android 8.0, 10, 14 und 17. Zuordnung der Startaktivität, Laden des adaptiven Icons, Start und Pause des Scannerfensters, WebView-Einstellungen, Pause und Rückkehr, ungültige QR-Codes, Tablet-Dimmung und simulierte Rückgabe des Scanners | Bestanden |
| Oberfläche | Chromium mit 390 × 844, 844 × 390 und 1280 × 800. 15 Starttasten, zwei Regler im sichtbaren Bereich, neongrüne Beschriftung, sechs Designs, Wechsel zwischen Paper und Terminal, PC-Editor | Bestanden |
| Erweiterung | Lokaler stummer Testclip in Chromium auf einer nachgebildeten YouTube-Seite. Videotitel an den PC übertragen, WebSocket-Befehl über die Windows-Medienkomponente und die Erweiterung ausgeführt | Bestanden, Sprung von 31 auf 41 Sekunden |
| Linux | Entpacken, Benutzerinstallation, Icon, Desktop-Eintrag, Browser-Registrierung, QR, WebSocket, Änderungen im Editor, Ablehnung veralteter Änderungen, Neustart, Widerruf, Deinstallation | Bestanden |
| PC-Logik | Sechs Go-Tests für Vorlagen, gleichzeitige Einmalanmeldung, Speicherung, erlaubte Befehle, lokale API, Abbruch und Wertebereiche. Drei Durchläufe mit Race Detector | Bestanden |
| Paketinhalt | 21 Dateien aus der MSI durch Bytevergleich geprüft. Windows-Installationsdateien im Lieferordner sind identisch mit den in der Testumgebung verwendeten Dateien | Bestanden |

## Technische Hinweise

Die statische Prüfung mit `go vet` für Linux lief ohne Befund. Für Windows meldete sie zwei mögliche problematische Zeigerumwandlungen in `native_windows.go` und `window_windows.go`. Beide Stellen verarbeiten von Win32 bereitgestellten Speicher. Die eine kopiert Text in den gesperrten Speicher der Zwischenablage, die andere liest beim Zeichnen einer Schaltfläche die Windows-Nachricht WM_DRAWITEM. Die Ausführung in Wine zeigte dabei keinen Absturz. Die Hinweise bleiben für die Prüfung auf einem echten Windows-System dokumentiert.

Robolectric protokollierte beim Aufbau der Oberfläche Hinweise auf die Ressourcen-ID 0. Die Tests für die tatsächliche Icon-Ressource, den Launcher, die Scanneransicht und den Lebenszyklus waren erfolgreich. Zurückkehren vom QR-Scanner wurde mit einem simulierten Scanergebnis geprüft. Die Lesbarkeit des erzeugten Codes wurde separat mit dem Decoder der App geprüft.

## Einordnung

- Windows und Android wurden auf Software-Testsystemen geprüft. Die Android-Versionen zwischen den vier genannten API-Ständen sind über das Manifest abgedeckt und wurden nicht einzeln gestartet. Der echte Kamerasensor, Hersteller-WebViews, WLAN-Isolation, Firewall-Dialoge und das konkrete Windows-Benutzerkonto waren nicht verfügbar.
- Weder das .NET-4.8-Medienmodul auf echter Windows-Hardware noch DDC/CI, WMI, Audiotreiber, Wake-on-LAN, OBS, alle anwendungsspezifischen Kürzel und ein Live-YouTube-Konto wurden vollständig getestet. Die Verfügbarkeit der Helligkeitssteuerung hängt vom jeweiligen Bildschirm ab. Linux wurde ohne physische Audio- und Displaygeräte getestet.
- Für den Browser-Test lief Chromium in der isolierten Linux-Umgebung. Ein Testadapter startete das echte Windows-Medienprogramm unter Wine. Eine Live-Seite oder ein unter Windows installiertes Chrome- oder Edge-Profil wurde dafür nicht verwendet.
- 51 Sprachen sind im Menü auswählbar. Außerhalb von Deutsch und Englisch ist die Übersetzung teilweise auf die Kernbedienung begrenzt. Das native Windows-Fenster ist deutsch.

## Kurzer Test am eigenen PC

1. Alte Instanz schließen und genau eine Windows-Variante installieren. **DevDeck Neon** bei MSI oder **DevDeck Studio** bei EXE starten.
2. **DevDeck Neon** auf Android öffnen, im privaten lokalen Netz koppeln und **Kopieren** sowie **Einfügen** an einem Testwort prüfen.
3. Die Verbindung nach einem App-Wechsel prüfen. Bei einem zweiten Start mit derselben PC-Adresse soll das gespeicherte Gerät wieder erreichbar sein.
4. Die Lautstärke um wenige Prozent ändern und den Ausgangswert wiederherstellen. Nur bei unterstütztem Display die Helligkeit prüfen.
5. Für Hintergrundsteuerung die Erweiterung wie in **ZUERST-LESEN.md** beschrieben einrichten und den geöffneten Videotab neu laden.

Die interaktive Designvorschau lässt sich nach dem Entpacken über `Projekt/agent/ui/index.html` aufrufen. Sie löst keine Aktionen auf dem Rechner aus. Für die echte Steuerung den Android-Client und den PC-Agenten starten.

