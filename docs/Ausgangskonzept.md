# DevDeck: Konzept für ein Android-Stream-Deck zur Windows-Steuerung

**Version 1.1 · Stand: Januar 2027 · „DevDeck“ ist ein Arbeitstitel**

---

## 1. Zielbild

Ein altes Android-Tablet wird zur frei belegbaren Steuerzentrale für einen Windows-PC: für Entwicklung, IT-Administration, MINT-Tutoring und Podcast-Produktion.

**Leitprinzipien**

1. **Lokal zuerst:** keine Cloud, kein Konto, keine Telemetrie.
2. **Sicher by Design:** Das Tablet darf nur ausführen, was am PC freigegeben wurde.
3. **Schnell:** Reaktion auf einen Tastendruck unter 100 ms (Zielwert).
4. **Rückmeldung:** Buttons zeigen den echten Zustand (Mikro stumm, Aufnahme läuft).
5. **Erweiterbar:** Neue Aktionen kommen als Plugin dazu.

**Nicht-Ziele in Version 1:** Zugriff über das Internet, iOS-App, Plugin-Marktplatz.

---

## 2. Nutzungsprofile

Das Deck wechselt Profile manuell oder automatisch nach aktivem Fenster.

| Profil | Beispiel-Buttons | Auto-Wechsel bei |
|---|---|---|
| **Coding** | Build, Test, Debug, Git Status/Pull, Terminal, Formatieren, Projekt öffnen | VS Code, Visual Studio, JetBrains |
| **Admin** | Dienste neu starten, IP-Info, Ping, SSH-Sitzung, Event-Log, PC sperren | Windows Terminal |
| **Tutor** | Bildschirm teilen, Whiteboard, Timer, Zoom-Lupe, Mikro, Material öffnen | Teams, Zoom |
| **Podcast** | Aufnahme, Kapitelmarke, Mute, „Räuspern“ (Push-to-Mute), Jingles, Pegel | OBS, Audacity, Reaper |
| **System** | Lautstärke-Slider, Medientasten, CPU/RAM/GPU, Standby, Wake-on-LAN | Standardprofil |

---

## 3. Funktionsumfang

### Muss (MVP)
- Button-Raster (3×5 bis 6×8), Seiten und Ordner
- Aktionen: Hotkey, Text einfügen, Programm/Datei/URL öffnen, Medientasten, Skript starten
- Freie Belegung mit Drag-and-drop für Apps, Webseiten, Dateien und Ordner
- Medientasten-Bereich und Schnittpult mit Tastenkürzeln
- Koppeln per QR-Code, automatisches Wiederverbinden
- Editor am PC mit Drag-and-drop
- Profile mit Import/Export als JSON

### Soll
- Live-Zustände und Slider (Lautstärke pro App)
- Makros mit mehreren Schritten, Verzögerungen und Bedingungen
- OBS-Integration über obs-websocket (in OBS ab Version 28 enthalten)
- Automatischer Profilwechsel und Kontextbereich
- YouTube-Erweiterung und Mediensitzungen mit Titel und Zeitleiste
- Touchpad- und Tastaturmodus

### Kann
- Plugin-SDK
- Soundboard mit virtuellem Audiogerät
- Unterrichtsmodus (große Timer, Zufallsauswahl von Aufgaben)
- Fernansicht des PC-Bildschirms

Für die **Fernansicht** empfiehlt sich zunächst eine vorhandene Lösung wie Sunshine (PC) mit Moonlight (Tablet), die das Deck per Button startet. Eigenes Videostreaming wäre ein eigenes Großprojekt.

---

## 4. Freie Belegung, Zeitsparen und Kontextbereiche

### 4.1 Freie Belegung
Jeder Button, jede Seite und jedes Profil ist frei gestaltbar, auch die Vorlagen.

- **Am PC:** Programm, Datei, Ordner oder Link per Drag-and-drop auf ein Feld ziehen. Name und Icon werden vorgeschlagen.
- **Am Tablet:** Feld lange drücken, um zu verschieben, umzubenennen, Farbe oder Icon zu ändern und eine Aktion aus der Bibliothek zuzuweisen.
- **Sicherheit:** Neue Programmpfade und Skripte werden nur am PC angelegt. Das Tablet wählt aus diesen freigegebenen Aktionen.
- Buttongröße wählbar (1×1, 2×1, 2×2), dazu Ordner, Favoritenleiste, Kopieren und Rückgängig.

### 4.2 Zeit sparen
| Funktion | Beispiel |
|---|---|
| Ein-Klick-Workflow | **Tutorstunde:** Teams, Whiteboard und Material öffnen, Timer starten |
| Workflow Podcast | **Aufnahme vorbereiten:** OBS starten, Szene und Mikrofon wählen, Projektordner anlegen |
| Workflow Coding | **Projektstart:** IDE, Terminal, Repository-Seite und lokalen Server öffnen |
| Textbausteine | E-Mail an Eltern, Code-Gerüst, Shownotes-Vorlage |
| Zuletzt benutzt | Letzte Dateien und Projekte als automatisch gefüllte Seite |
| Suche | App, Datei oder Link am Tablet finden und öffnen (nur freigegebene Ordner) |
| Nutzungsstatistik | Lokal: häufige Aktionen als Favoriten vorschlagen |

### 4.3 Kontextbereich
Ein fester Bereich am Rand passt sich dem aktiven Programm an, das restliche Raster bleibt unverändert. Läuft Musik im Hintergrund, bleibt eine Mini-Leiste (Titel, Pause, Weiter) sichtbar. Per Pin lässt sich ein Bereich festhalten.

### 4.4 YouTube-Bereich
Erscheint, wenn YouTube im aktiven Tab geöffnet ist oder dort ein Video läuft.

- Play/Pause, 10 Sekunden zurück und vor, Zeitleiste zum Springen
- Geschwindigkeit, Untertitel, Lautstärke, Stumm
- Vollbild, Kinomodus, nächstes Video, Kapitelsprung
- Anzeige von Titel und Position
- „Link mit Zeitstempel kopieren“, praktisch für Unterricht und Shownotes

**Technik:** eine eigene Browser-Erweiterung (Manifest V3), die per Native Messaging mit dem Agent spricht. So funktioniert die Steuerung auch, wenn der Browser nicht im Vordergrund ist. Reine Tastenkürzel wären dafür zu unzuverlässig. Vollbild kann der Browser ohne Nutzeraktion am PC blockieren, dann hilft die Taste `F` bei fokussiertem Player.

### 4.5 Medien-Bereich (Musik und Video)
- Cover, Titel, Interpret, Fortschritt
- Play/Pause, Vor/Zurück, Spulen, Lautstärke pro App
- Auswahl der Quelle und des Audioausgangs (Kopfhörer oder Lautsprecher)
- Mediacenter: Navigationskreuz, OK, Zurück, Bibliothek

**Technik:** Die Windows-Mediensitzungen (`GlobalSystemMediaTransportControlsSessionManager`) decken viele Player ab, der Funktionsumfang hängt vom Player ab. Für Kodi gibt es JSON-RPC, für VLC die HTTP-Schnittstelle.

### 4.6 Schnittpult für Videobearbeitung
Eigene Vollbildansicht, sobald das Schnittprogramm aktiv ist.

```
┌──────────────────────────────────────────────────┐
│ IN    │ OUT    │ SCHNITT │ RIPPLE DEL │ UNDO     │
│ ◀ J   │ ⏸ K    │ L ▶     │ MARKER     │ REDO     │
│ TRIM◀ │ TRIM▶  │ BLENDE  │ ZOOM −     │ ZOOM +   │
├──────────────────────────────────────┬───────────┤
│      ◀◀  JOG / SHUTTLE-STREIFEN  ▶▶  │ EXPORT    │
└──────────────────────────────────────┴───────────┘
```

| Aktion | DaVinci Resolve | Premiere Pro |
|---|---|---|
| In / Out | `I` / `O` | `I` / `O` |
| Am Abspielkopf schneiden | `Strg+B` | `Strg+K` |
| Rückwärts, Stopp, Vorwärts | `J` `K` `L` | `J` `K` `L` |
| Marker | `M` | `M` |
| Rückgängig | `Strg+Z` | `Strg+Z` |

Die Tabelle nennt Standardbelegungen. Alle Kürzel sind editierbar, weil eigene Keymaps und das deutsche Tastaturlayout abweichen können.

- **Jog-Streifen:** Wischen bewegt Bild für Bild, Halten am Rand spult.
- **Konfigurieren:** Slider und Tasten für Zoom, Lautstärke oder Farbe nur dort, wo die Schnittstelle des Programms es zulässt.
- **Stufe 1:** Tastenkürzel. **Stufe 2:** Integration über die Scripting- bzw. Plugin-Schnittstellen des Programms.

---

## 5. Architektur

```mermaid
flowchart LR
  subgraph Tablet[Android-Tablet]
    UI[Deck-UI] --> Client[Verbindungs-Client]
  end
  subgraph PC[Windows-PC]
    Agent[DevDeck Agent] --> Dispatcher[Action Dispatcher]
    Editor[Konfigurations-Editor] --> Agent
    Dispatcher --> Input[Tastatur und Maus]
    Dispatcher --> Audio[Core Audio]
    Dispatcher --> Proc[Prozesse und Skripte]
    Dispatcher --> OBS[OBS WebSocket]
    Browser[Browser-Erweiterung] <-->|Native Messaging| Agent
  end
  Client <-->|WSS über WLAN oder USB| Agent
```

| Komponente | Technologie | Begründung |
|---|---|---|
| Android-App | Kotlin, Jetpack Compose, Coroutines | Moderner Standard, reaktive UI |
| Netzwerk (App) | OkHttp WebSocket, kotlinx.serialization | Stabil und schlank |
| Speicher (App) | DataStore, Android Keystore | Layout-Cache und geschützte Schlüssel |
| PC-Agent | C# / .NET 10 (LTS), ASP.NET Core Kestrel | Guter Zugriff auf Windows-APIs |
| Editor | WPF oder WinUI 3 | Native Windows-Oberfläche |
| Windows-APIs | `SendInput`, Core Audio (z. B. über NAudio) | Eingaben und Audio |

Der Agent läuft als **Tray-App in der Benutzersitzung**, nicht als Windows-Dienst, weil ein Dienst keine Eingaben an den Desktop des Benutzers senden kann.

### Verbindungsarten
- **WLAN:** Erkennung per mDNS, alternativ IP aus dem QR-Code.
- **USB:** `adb reverse tcp:8765 tcp:8765`. Niedrige Latenz und Laden zugleich, benötigt aber aktiviertes USB-Debugging.

---

## 6. Kommunikationsprotokoll

JSON über WebSocket, versioniert. Das Tablet sendet **nur IDs**, niemals Befehle.

```json
{ "v": 1, "type": "action.trigger", "id": "7f3a", "buttonId": "coding.build", "event": "press" }
```

```json
{ "v": 1, "type": "action.result", "id": "7f3a", "ok": true }
```

```json
{ "v": 1, "type": "state.update", "key": "mic.muted", "value": true }
```

Weitere Nachrichten: `hello` (Version, Fähigkeiten), `profile.sync`, `slider.change`, `context.changed`, `media.state`, `media.seek`, `jog.move`, `ping`/`pong`.

### Datenmodell (am PC gespeichert)

```json
{
  "profileId": "coding",
  "grid": { "rows": 4, "cols": 6 },
  "autoSwitch": ["Code.exe", "devenv.exe"],
  "buttons": [
    {
      "id": "coding.build",
      "pos": [0, 0],
      "label": "Build",
      "icon": "hammer",
      "confirm": false,
      "action": { "type": "hotkey", "keys": ["CTRL", "SHIFT", "B"] }
    }
  ]
}
```

---

## 7. Sicherheit

Eine App, die „alles steuern“ kann, ist faktisch eine Fernsteuerung. Deshalb gilt:

| Risiko | Maßnahme |
|---|---|
| Fremdes Gerät im WLAN | Kopplung nur am PC, QR-Code mit kurzlebigem Einmal-Token |
| Mitlesen oder Manipulation | TLS mit Zertifikat-Pinning (Fingerabdruck im QR-Code) |
| Gestohlenes Tablet | Gerät am PC widerrufen, optionale App-PIN |
| Beliebige Codeausführung | Nur vordefinierte Aktionen, Skripte per Allowlist |
| Gefährliche Aktionen | Bestätigung durch langes Drücken (Shutdown, Dienste, Deploy) |
| Angriffe von außen | Firewall nur im privaten Netzwerkprofil, keine Portfreigabe im Router |
| Nachvollziehbarkeit | Lokales Audit-Log ohne eingegebene Texte oder Passwörter |

**Grenzen unter Windows:** Ein normal gestarteter Agent kann keine Eingaben an Programme mit Administratorrechten senden. UAC-Dialoge und Anmeldebildschirm bleiben außen vor. Den Agent nicht dauerhaft als Administrator ausführen; für einzelne Admin-Aufgaben besser fest definierte geplante Aufgaben anlegen.

---

## 8. UI/UX

- Querformat, Vollbild, Dark Mode als Standard
- Große Touchflächen, klare Icons plus Text
- Zustände durch Farbe **und** Symbol (auch bei Farbschwäche erkennbar)
- Sichtbare Verbindungsanzeige; offline sind Buttons ausgegraut
- Keine nachträgliche Ausführung alter Tastendrücke nach Verbindungsabbruch
- Haptik, falls das Tablet sie unterstützt
- Stummschaltbare Klickgeräusche, damit nichts in der Podcast-Aufnahme landet

```
┌──────────────────────────────────────────────┐
│ ● Verbunden     PODCAST           CPU 23 %   │
├────────┬────────┬────────┬────────┬──────────┤
│ ● REC  │ Marker │ Mikro  │ Intro  │ Lautst.  │
├────────┼────────┼────────┼────────┤    ▲     │
│ Szene1 │ Szene2 │ Jingle │ Outro  │    █     │
├────────┼────────┼────────┼────────┤    █     │
│ Coding │ Admin  │ Tutor  │ System │    ▼     │
└────────┴────────┴────────┴────────┴──────────┘
```

---

## 9. Hinweise zum alten Tablet

- **Android-Version prüfen:** Vorschlag `minSdk 26` (Android 8). Ältere Geräte gehen ggf. mit `minSdk 23`, sofern alle Bibliotheken das unterstützen.
- **Akku:** Dauerladen kann alte Akkus aufblähen. Regelmäßig prüfen, wenn möglich Ladelimit oder schaltbare Steckdose nutzen. Ein geblähtes Tablet nicht weiter verwenden.
- **Sicherheit:** Ohne aktuelle Updates das Gerät nur für das Deck nutzen, ohne wichtige Konten, idealerweise in einem getrennten Netz mit Freigabe nur zum PC.
- **Display:** Bildschirm wach halten, bei Inaktivität dimmen, Positionen leicht verschieben gegen Einbrennen (OLED).
- **Kiosk:** App-Pinning verhindert versehentliches Verlassen.

---

## 10. Projektstruktur

```
devdeck/
├── android/          # Kotlin-App: ui, data, network
├── windows/
│   ├── Agent/        # Server, Dispatcher, Tray
│   ├── Editor/       # Konfigurationsoberfläche
│   └── Plugins/      # OBS, Audio, System
├── protocol/         # JSON-Schemas und Beispiele
└── docs/             # Architektur, Security, Setup
```

---

## 11. Roadmap

Grobe Schätzung für eine Person in Teilzeit (ca. 8 Stunden pro Woche):

| Phase | Inhalt | Dauer | Fertig, wenn |
|---|---|---|---|
| 0 | Prototyp: ein Button löst einen Hotkey aus | 1 Woche | Tastendruck kommt am PC an |
| 1 | Kopplung, TLS, Raster, Apps/Links/Dateien, Medientasten | 5 Wochen | Sicher im Alltag nutzbar |
| 2 | Editor, freie Belegung, Profile, Schnittpult mit Kürzeln | 6 Wochen | Ein Video damit geschnitten |
| 3 | Workflows, Live-Status, Audio, OBS, Kontextbereich | 6 Wochen | Eine Podcast-Folge damit produziert |
| 4 | YouTube-Erweiterung, Mediensitzungen | 4 Wochen | Video im Hintergrund steuerbar |
| 5 | Schnitt-Integration, Plugin-SDK, Feinschliff | offen | Erstes externes Plugin läuft |

### Tests
- Unit-Tests für Dispatcher und Protokoll
- Sicherheitstests: ungekoppeltes Gerät, widerrufenes Token, ungültige Nachrichten
- Verbindungstests: WLAN-Abbruch, PC-Standby, Agent-Neustart
- Dauertest über mehrere Stunden auf dem echten Tablet

---

## 12. Selbst bauen oder vorhandene Lösung nutzen?

| Lösung | Einordnung |
|---|---|
| **Macro Deck** | Kostenlos und Open Source, guter Startpunkt |
| **Touch Portal** | Proprietär, Freemium, ausgereifte Oberfläche |
| **Bitfocus Companion** | Open Source, stark bei Broadcast- und AV-Technik |
| **DevDeck (Eigenbau)** | Volle Kontrolle, Lernprojekt, Stoff für Unterricht und Podcast |

**Empfehlung:** Macro Deck einige Tage testen und notieren, was fehlt. Danach Phase 0 bauen. So entsteht DevDeck aus echtem Bedarf.
