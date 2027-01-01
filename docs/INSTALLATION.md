# Installation and usage

## Windows

Close older DevDeck instances and disable their autostart before upgrading. Choose only one installer: `DevDeck-Neon-1.1.0-x64.msi` (per-user, DevDeck Neon) or `DevDeck-Setup-1.1.0-x64.exe` (DevDeck Studio, optional autostart). Both share the desktop profile and ports. The MSI does not automatically remove an older EXE installation. Start the installed application as a normal user. The native Windows window remains German.

Verify the downloaded package against `SHA256SUMS.txt` using PowerShell `Get-FileHash <filename> -Algorithm SHA256`. Neither installer has an Authenticode publisher signature. Do not disable antivirus or bypass organizational policies. For MSI diagnostics use `msiexec.exe /i "DevDeck-Neon-1.1.0-x64.msi" /L*v "%TEMP%\DevDeck-Neon-MSI.log"` in Command Prompt.

## Android and pairing

Install `DevDeck-Neon-Android-1.1.0.apk`. The Neon app has a separate package identity and signing key from the older app. Connect both devices to a trusted LAN. Allow the desktop agent only on the private network (TCP 8765). Select the correct LAN address and display the QR code. Scan it in the app or paste the complete invitation under Computer. The code is single-use and expires after 120 seconds. Grant camera and local network access when needed. Test copy and paste in a normal text editor, then volume. The desktop editor is local-only on 127.0.0.1:8766. Keep its session link private.

## Linux

Extract the x64 archive and run `./install.sh` in a graphical user session, or launch `./devdeck` for portable operation. Optional Debian/Ubuntu packages: `xdg-utils xdotool playerctl pulseaudio-utils brightnessctl pavucontrol`. X11 is recommended; Wayland input is limited. Use `./install.sh --autostart` for optional startup integration and the supplied uninstall script to remove it.

## Profiles and integrations

Use Studio to configure actions and save changes. Drag buttons to reorder them; use the native Windows drop window for local paths. Long-press buttons to edit them. Pin a profile to prevent automatic switching. The optional free-text and mouse permission applies to all paired devices. Use only trusted profiles and scripts. Export JSON backups; these can contain local paths and text. OBS requires the local WebSocket server on port 4455 and matching password. For YouTube background control, use Browser Connect in the desktop window, load the supplied Browser directory as an unpacked Chrome/Edge extension and reload YouTube tabs. Foreground shortcuts require player focus. Media and brightness availability depend on hardware, drivers and applications. Wake-on-LAN requires compatible firmware and network settings.

## Troubleshooting and removal

Check LAN address, firewall scope, QR expiry and Android permissions. Do not forward ports on the router. Revoke lost devices in the desktop editor. Remove the browser extension, close the agent and uninstall the selected desktop package. Windows settings remain in `%APPDATA%\DevDeck`; protect them and delete only intentionally after backup. Linux settings use the XDG configuration directory. See the retained original German manual in `archive/ZUERST-LESEN.md` for detailed UI labels.
