#!/bin/sh
set -eu
if [ "$(id -u)" = 0 ];then echo "Bitte als angemeldeter Desktop-Benutzer starten."; exit 1;fi
base="$HOME/.local/share/devdeck"
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
cfg="${XDG_CONFIG_HOME:-$HOME/.config}"
if [ "$(readlink "$HOME/.local/bin/devdeck" 2>/dev/null || true)" = "$base/devdeck" ];then rm -f "$HOME/.local/bin/devdeck";fi
rm -f "$apps/devdeck.desktop" "$cfg/autostart/devdeck.desktop"
for target in google-chrome microsoft-edge chromium; do
 f="$cfg/$target/NativeMessagingHosts/app.devdeck.media.json"
 if [ -f "$f" ] && grep -Fq "$base/devdeck" "$f";then rm -f "$f";fi
done
for name in app.devdeck.media.json manifest.json worker.js player.js icon16.png icon32.png icon48.png icon128.png status.html status.js host.template.json;do rm -f "$base/Browser/$name";done
for name in BedTimer Go Gorilla Lucide ZXing-Apache-2.0 dm-mono dm-sans go-qrcode x-sys ThirdParty;do rm -f "$base/licenses/$name.txt";done
rm -f "$base/devdeck" "$base/README.md" "$base/logo.png" "$base/logo.svg" "$base/uninstall.sh"
rmdir "$base/licenses" "$base/Browser" "$base" 2>/dev/null || true
echo "DevDeck entfernt. Persönliche Konfiguration bleibt erhalten."
