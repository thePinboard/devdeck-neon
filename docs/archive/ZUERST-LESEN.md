# DevDeck Neon 1.1.0

Dein Android-Handy oder Tablet steuert den angemeldeten PC über das private Heimnetz. Die Regler rechts ändern die Lautstärke und, bei kompatiblen Displays, die Helligkeit des PCs. Der neue Look **Terminal** kombiniert ein violettes Tastensymbol, neongrüne Beschriftungen und weiße Überschriften auf Schwarz. Über das Zahnrad lassen sich fünf weitere Designs wählen.

## Windows 10 oder 11 mit x64-Prozessor

1. **Vorbereiten.** Im alten DevDeck offene Änderungen speichern und das Programm über den Infobereich beenden. Ist für die alte Version Autostart aktiviert, diesen vor dem Wechsel ausschalten. Browser vor dem Wechsel schließen, wenn die DevDeck-Erweiterung schon eingerichtet war.
2. **Installieren.** Für eine Neuinstallation das Paket `DevDeck-Neon-1.1.0-x64.msi` als normaler Benutzer öffnen. Anschließend auf dem Desktop oder im Startmenü **DevDeck Neon** starten. Im Fenster **DevDeck Studio** ist die Versionsnummer 1.1.0 sichtbar. Das Ziel ist `%LOCALAPPDATA%\Programs\DevDeck Neon`.
3. **Android installieren.** Auf dem Handy oder Tablet `DevDeck-Neon-Android-1.1.0.apk` installieren und **DevDeck Neon** öffnen. Die App hat eine eigene Paketkennung und einen neuen lokalen Signaturschlüssel. Die ältere App kann installiert bleiben. Lokale Einstellungen und Verbindungen sind getrennt. Bestehende PC-Profile bleiben am PC gespeichert. Ein aktuelles Android System WebView wird empfohlen.
4. **Koppeln.** Beide Geräte ins gleiche private Netzwerk bringen. Der PC kann am Netzwerkkabel hängen. Bei einer Firewall-Rückfrage nur das private Netzwerk auswählen. Am PC die passende WLAN- oder LAN-Adresse wählen, bei Bedarf **QR-Code anzeigen** drücken und in der Android-App **QR-Code scannen** wählen. Kamera und gegebenenfalls den Zugriff auf das lokale Netzwerk erlauben. Der Einmalcode gilt 120 Sekunden. Ohne Kamera den vollständigen Code unter **Computer** einfügen. Den QR-Code, die Zwischenablage und den Editor-Link vertraulich behandeln.
5. **Ausprobieren.** In einem normalen Windows-Editor ein Testwort markieren und auf dem Android-Deck **Kopieren** drücken. Den Cursor versetzen und **Einfügen** drücken. Das PC-Fenster während der Nutzung minimieren. Die Vorschau auf Android führt keine PC-Befehle aus.

**Nur eine Windows-Variante installieren.** Für bestehende Installationen mit dem EXE-Setup gibt es alternativ `DevDeck-Setup-1.1.0-x64.exe`. Dort **Installieren und starten** wählen. Diese Variante nutzt `%LOCALAPPDATA%\Programs\DevDeck`, heißt im Startmenü **DevDeck Studio** und bietet optional Autostart. MSI und EXE nutzen dasselbe PC-Profil und dieselben Ports. Ein Wechsel zu MSI entfernt eine frühere EXE-Installation nicht automatisch.

## Windows meldet einen Zugriffsfehler

Erscheint „Auf das angegebene Gerät, den Pfad oder die Datei kann nicht zugegriffen werden“ schon beim Öffnen, lässt sich die Ursache aus der Meldung allein nicht feststellen. Die MSI arbeitet unabhängig von der früheren Setup-EXE. Beide Windows-Varianten haben keine Authenticode-Herausgebersignatur. Auch die neue Installation kann von einer lokalen Richtlinie eingeschränkt werden.

- Prüfen, ob die Datei vollständig im persönlichen Downloadordner vorhanden ist. Das Komplettarchiv vor dem Start vollständig entpacken. In PowerShell im entpackten Ordner mit `Get-FileHash .\DevDeck-Neon-1.1.0-x64.msi -Algorithm SHA256` die Prüfsumme mit `SHA256SUMS.txt` vergleichen.
- Unter **Windows-Sicherheit → Viren- & Bedrohungsschutz → Schutzverlauf** auf Meldungen zum gleichen Zeitpunkt achten. Bei einer Sperre die Ursache klären und auf verwalteten PCs die IT einbeziehen. Keine Schutzfunktion abschalten und keine Ausnahmen auf Verdacht setzen. [Microsoft-Hilfe zum Schutzverlauf](https://support.microsoft.com/de-de/windows/security/windows-security/protection-history-in-the-windows-security-app)
- Bei einem reinen Verknüpfungsfehler im jeweiligen Installationsordner prüfen, ob **DevDeck.exe** vorhanden ist. Die Dateien **DevDeck.Media.exe** und **DevDeck.Bridge.exe** sind Hilfsprogramme.
- Für einen vom Windows Installer gemeldeten Installationsfehler lässt sich im Ordner der geprüften MSI in einer Eingabeaufforderung mit `msiexec.exe /i "DevDeck-Neon-1.1.0-x64.msi" /L*v "%TEMP%\DevDeck-Neon-MSI.log"` ein Installationsprotokoll erzeugen. Das Protokoll kann persönliche Pfade enthalten.

## PC-Editor und Verknüpfungen

Der QR-Code erscheint direkt im Windows-Fenster. Für **Deck bearbeiten** und **YouTube öffnen** sucht DevDeck installierte Browser direkt. Falls sich der Editor nicht öffnet, im PC-Fenster **Editor-Link kopieren** wählen und den Link am selben PC in die Adresszeile eines Browsers einfügen. Der Link enthält den persönlichen Editorzugang und wird bei jedem Programmstart erneuert.


## YouTube

**Für das aktive Browserfenster** im PC-Fenster einmal **YouTube öffnen** wählen. Das aktiviert die Steuerung im Profil. Video starten und einmal auf den Player klicken. Bei erkanntem YouTube-Fenster sendet DevDeck Tastenkürzel, etwa für Wiedergabe, Pause und zehn Sekunden vor oder zurück. Der Player muss im Vordergrund sein. Der Fenstertitel muss „ - YouTube“ enthalten. Suchfeld und Kommentarfeld vorher verlassen.

**Für Hintergrundsteuerung, Zeitposition und Videotitel** einmalig die mitgelieferte Erweiterung einrichten.

1. Im PC-Fenster **Browser verbinden** wählen und den Browser auswählen. DevDeck registriert sein lokales Medienmodul im Benutzerkonto. Bestätige das Kopieren des Ordnerpfads.
2. Bei Bedarf `edge://extensions/` oder `chrome://extensions/` in die Adresszeile eingeben. Den **Entwicklermodus** aktivieren und **Entpackte Erweiterung laden** wählen. Bei verwalteten Browsern können Richtlinien dies verhindern.
3. Den kopierten Ordner auswählen. Bei der MSI ist das `%LOCALAPPDATA%\Programs\DevDeck Neon\Browser`, bei der EXE `%LOCALAPPDATA%\Programs\DevDeck\Browser`. Hier muss die Datei `manifest.json` liegen. Bei einer schon geladenen RC1-Erweiterung diese neu laden oder die alte entfernen und den neuen Ordner laden.
4. Geöffnete YouTube-Tabs neu laden und ein Video abspielen. Über das Erweiterungssymbol **DevDeck** lässt sich die Verbindung prüfen. Im Windows-Fenster sollte **Browser verbunden** erscheinen. Auf Android im YouTube-Profil den Vorwärtssprung testen.

Die Erweiterung beschränkt sich auf www.youtube.com. Sie meldet unter anderem Titel, Kanal, Wiedergabeposition und Dauer an den lokalen PC-Dienst. Funktionen wie Vollbild, Zwischenablage, Untertitel und Kapitel hängen zusätzlich von Browser, Player, Fokus und Video ab. Bei Fehlermeldungen nach einem Update den Browser vollständig schließen, DevDeck neu öffnen und die Einrichtung wiederholen.

## Bedienung

- Die Leiste oben erscheint, wenn ein Player eine Sitzung meldet. Tippe auf den Titel für Quelle, Zeitposition, Vor- und Rücksprung. Ohne erkannten Titel stehen die allgemeinen Medientasten im Systemprofil bereit.
- Die Regler rechts steuern den **PC**. Ein Tipp auf den Lautsprecher schaltet stumm. Der zweite Regler verwendet unter Windows zuerst die WMI-Schnittstelle für integrierte Displays, dann DDC/CI am primären externen Monitor. Unter Linux wird brightnessctl eingesetzt. Ein gestreiftes Feld bedeutet, dass kein steuerbarer Wert vorliegt. DDC/CI muss am Monitor unterstützt und eingeschaltet sein. Docks und Adapter können dies verhindern. Das automatische Dimmen des Android-Displays ist davon unabhängig.
- Unten zwischen den Profilen wischen oder links die Profilübersicht öffnen. Die Stecknadel fixiert das aktuelle Profil. Löse sie für den automatischen Wechsel nach Prozessname. Aktive Aufnahme und Stummschaltung werden angezeigt, sofern der PC den Zustand meldet.
- Eine normale Taste gedrückt halten, um Name, Farbe, Icon und die freigegebene Aktion lokal zu ändern oder zwei Tasten zu tauschen. Geschützte Tasten über **Mehr → Taste bearbeiten** ändern. Das Handsymbol kennzeichnet Aktionen, die etwa 0,8 Sekunden gehalten werden müssen. Die Räuspertaste schaltet das Mikrofon während des Haltens stumm. Nach einer Unterbrechung kann es stumm bleiben.
- **Mehr** enthält Suche, Favoriten, zuletzt genutzte Tasten, eine Medienfernbedienung, Timer und Touchpad. Für Maus und freie Texteingabe zuerst am PC unter **Agent** die Eingabe aktivieren und speichern. Die Eingabe ist eine weitreichende Freigabe. Sie gilt für alle gekoppelten Geräte.
- Das Menü bietet sechs Designs, Sprachwahl mit 51 Einträgen, Haptik und Klickton. Deutsch und Englisch decken den größten Teil der Oberfläche ab. Bei weiteren Sprachen sind vor allem die wichtigsten Menüeinträge übersetzt. Das native Windows-Fenster ist deutsch. Die optionale Sperre nutzt die Android-Gerätesperre. Der Timer ist ein Vordergrundwerkzeug ohne garantierten Hintergrundalarm.
- Mehrere Computer unter **Computer** nacheinander koppeln. Das Einschaltzeichen sendet ein Wake-on-LAN-Paket an die beim Koppeln ermittelte MAC-Adresse. Gerät, BIOS, Netzwerk und Treiber müssen es unterstützen. Nach DHCP-Adressänderungen erneut koppeln. Eine DHCP-Reservierung vermeidet das.

## Eigene Belegung im Studio

Klicke auf eine Taste, wähle Aktion und Wert und speichere mit dem Knopf unten. Die Taste ist jetzt auf dem Android-Gerät verfügbar. Der Editor führt beim Anklicken keine Aktion aus. Eine fertige Seite kann als Ordner verlinkt werden. Tasten lassen sich per Drag-and-drop sortieren. Links können direkt aus dem Browser auf das Raster gezogen werden. Für lokale Pfade schützt der Browser den vollständigen Dateinamen. Unter Windows erscheint deshalb ein zusätzliches natives Ablagefenster. Ziehe die Datei, Verknüpfung oder den Ordner dort hinein oder nutze **Datei**. Unter Linux den absoluten Pfad angeben.

| Art | Beispiel oder Wirkung |
|---|---|
| Tastenkürzel | CTRL+SHIFT+B, F5 oder WIN+E. Normales Benutzerfenster im Vordergrund. |
| Programm, Ordner, Datei | Vollständigen Pfad ohne Anführungszeichen angeben. Für Argumente eine fest hinterlegte lokale Verknüpfung verwenden. |
| URL | Nur http oder https. Das Ziel öffnet sich erst nach Tastendruck. |
| Text | Eingabe in das aktive Fenster. Keine Kennwörter oder vertraulichen Inhalte speichern. |
| Skript | Absoluter lokaler Pfad, langer Druck. Unter Windows gelten normale PowerShell-Richtlinien. Unter Linux muss die Datei ausführbar sein und einen passenden Interpreter besitzen. |
| Soundboard | Vorhandene lokale WAV-Datei über die Standardausgabe abspielen. Zum Einspeisen in OBS eine vorhandene Audioquelle konfigurieren. |
| Makro | Die Schritt-Auswahl verwendet die unter der Taste angezeigte ID. Beispiel `mail;wait/600;calendar;wait/400;files`. Ein Schritt `if/code` prüft, ob der zuletzt gemeldete Prozess „code“ enthält. Bei Fehler stoppt der Ablauf. Maximal 20 Schritte und 15 Sekunden Gesamtwartezeit, keine verschachtelten Makros. |
| OBS | record, stream, pause, replay, marker oder scene/Intro. Die Szenennamen müssen genau übereinstimmen. |
| Timer | Sekunden von 1 bis 86400. |

Das System stellt bewusst keine universelle Shell über das Netzwerk bereit. Eigene Programm- und Skriptpfade werden am PC angelegt. Bei administrativen Aktionen die Windows-Rechte beachten. Der Agent kann keine UAC-Dialoge oder höher privilegierte Fenster bedienen. Lege für spezielle Aufgaben wie die Verwaltung eines Dienstes nur individuell geprüfte, eng begrenzte Aktionen an. Kein Start des Agenten mit Administratorrechten.

**Profil → JSON exportieren** speichert alle Seiten ohne gespeicherte Geräte und OBS-Kennwort. Es enthält deine lokalen Pfade und Texte. Nur eigene oder vollständig geprüfte Profile importieren. Der Import ist eine Vorschau, bis du speicherst. Die optionalen Freigaben sind nach dem Import aus. Setze vor größeren Änderungen einen Export als Sicherung ab.

## Vorlagen und Integrationen

Studio, Gaming, Business, Coding, Tutor, Podcast, Resolve, Premiere, Werkzeuge, YouTube, Admin und System sind anpassbare Startpunkte. Die Beispieltasten setzen passende Programme und Tastaturbelegungen voraus. „Git status“, „Git pull“, „Ping“ und „SSH“ tippen Befehle in das fokussierte Terminal. Du entscheidest dort über die Ausführung. Programmstarts wie VS Code setzen typische Installationspfade voraus. Die Vorlagen enthalten Links zu externen Diensten wie Teams, GitHub und Excalidraw. DevDeck selbst benötigt für die Kopplung kein Internet.

- **OBS** im PC-Editor unter Agent aktivieren. In OBS den WebSocket-Server auf Port 4455 mit Kennwort aktivieren. Dasselbe Kennwort im Studio eintragen. Der Agent kontaktiert ausschließlich den lokalen Rechner. Einige Aktionen brauchen bestimmte OBS-Versionen oder einen aktiven Replay-Puffer.
- **Videoschnitt** über feste, editierbare Kürzel für Premiere und Resolve. Der Jog-Streifen bewegt den Abspielkopf mit Pfeiltasten. Am Rand halten für Wiederholung. Keine Projektdateien werden über das Netzwerk übertragen.
- **USB** optional per Android Debug Bridge mit `adb reverse tcp:8765 tcp:8765`. Im Koppeldialog den USB-Eintrag auswählen. Nur eigene PCs autorisieren. Nach dem Test mit `adb reverse --remove tcp:8765` entfernen und USB-Debugging abschalten.

## Linux

Das Linux-Archiv ist für x86-64 gedacht. In einer laufenden grafischen Benutzersitzung entpacken und `./install.sh` ausführen. Für sofortigen portablen Betrieb `./devdeck` starten. Ein aktueller Browser und xdg-open werden benötigt. Für die volle Tastatur- und Maussteuerung X11 verwenden. Unter Wayland kann xdotool höchstens eingeschränkt auf XWayland-Fenster wirken.

Für Debian und Ubuntu sind je nach Desktop folgende optionale Pakete sinnvoll.

```bash
sudo apt install xdg-utils xdotool playerctl pulseaudio-utils brightnessctl pavucontrol
```

Der Mixer nutzt PulseAudio oder pipewire-pulse, die Mediensteuerung MPRIS über playerctl. Für das Display sind vorhandene Benutzerrechte auf die Hintergrundbeleuchtung erforderlich. Desktop-Programme und Systemeinstellungen variieren je nach Distribution. Linux-Konfiguration unter `~/.config/DevDeck` oder im entsprechenden XDG-Konfigurationsordner. Die Deinstallation erfolgt mit dem mitgelieferten Skript. Für eine Desktop-Autostart-Verknüpfung bei der Installation `./install.sh --autostart` verwenden.


Im Browser des PCs **Koppeln** wählen und die LAN-IP anzeigen lassen. Für YouTube die Benutzerinstallation mit `./install.sh --browser` ausführen und den entpackten Ordner `~/.local/share/devdeck/Browser` als Erweiterung laden. Im Editor unter **Agent** die Verbindung aktivieren. Vor dem Entfernen den Linux-Agenten beenden.

## Fehler eingrenzen

| Beobachtung | Prüfung |
|---|---|
| Setup startet nicht | In Windows unter System → Info den 64-Bit-Systemtyp prüfen. SHA-256 mit der beiliegenden Liste vergleichen. Die EXE hat keine Authenticode-Herausgebersignatur. Schutzfunktionen eingeschaltet lassen. |
| Nur 127.0.0.1 vorhanden | LAN bzw. WLAN verbinden und **Aktualisieren** wählen. 127.0.0.1 ist nur für eine separat eingerichtete USB-Verbindung per ADB gedacht. |
| QR wird gelesen, die Verbindung bleibt offline | Die IPv4-Adresse mit `ipconfig` vergleichen. Gastnetz, Geräteisolation und falsche VPN-Adapter ausschließen. TCP 8765 nur im privaten lokalen Netz für die installierte DevDeck.exe erlauben. Nach einem IP-Wechsel neu koppeln. |
| Port belegt | Das alte DevDeck im Infobereich beenden. Im Task-Manager prüfen, ob eine weitere DevDeck.exe läuft. TCP 8766 ist dem Editor auf dem PC vorbehalten. |
| Tasten funktionieren, einzelne Regler bleiben grau | Unter Windows wird für das erweiterte Medienmodul .NET Framework 4.8 benötigt. Die Helligkeitssteuerung braucht WMI oder einen Monitor mit DDC/CI. Der Windows-Mixer und Medientitel hängen von Treiber und Anwendung ab. |
| Das betroffene Programm läuft als Administrator | In einer normalen Benutzersitzung testen. DevDeck umgeht keine Windows-Berechtigungsgrenzen. |
| EXE-Installation wurde abgebrochen | Falls vorhanden `%LOCALAPPDATA%\DevDeck\Setup.log` prüfen. Protokoll und exakten Meldungstext verwenden, keine Schlüssel oder Konfigurationsdateien weitergeben. |

## Daten und Entfernung

Unter **Deck bearbeiten → Koppeln** lassen sich Geräte widerrufen. Den Zugang eines verlorenen Handys sofort am PC widerrufen. Beim Wechsel von einer alten Android-App nach erfolgreicher Neukopplung den alten Eintrag entfernen. Die Steuerung läuft über TCP 8765 im privaten Netz. Keine Router-Portfreigabe einrichten. Der Editor bleibt lokal auf 127.0.0.1 und nutzt TCP 8766.

Zum Entfernen die Erweiterung im Browser löschen, Browser schließen und DevDeck beenden. Unter **Apps und Features** den Eintrag **DevDeck Neon** für MSI oder **DevDeck Studio** für EXE auswählen. Bei einer MSI-Installation kann nach manueller Browsereinrichtung ein Verweis im Browser auf das entfernte Medienmodul zurückbleiben. Gespeicherte Profile, Geräte und das PC-Zertifikat unter `%APPDATA%\DevDeck` bleiben erhalten. Diesen Ordner vertraulich behandeln. Ein zuvor verwendeter Direktstartordner bleibt separat erhalten.

Den genauen Testumfang dokumentiert die Datei `Pruefung.md` im Komplettpaket.
