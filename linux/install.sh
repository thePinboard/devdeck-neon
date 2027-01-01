#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ "$(id -u)" = 0 ]; then echo "Bitte als angemeldeter Desktop-Benutzer starten."; exit 1;fi
base="$HOME/.local/share/devdeck"
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
cfg="${XDG_CONFIG_HOME:-$HOME/.config}"
mkdir -p "$base" "$apps" "$HOME/.local/bin"
install -m 755 devdeck "$base/devdeck"
install -m 755 uninstall.sh "$base/uninstall.sh"
install -m 644 logo.png README.md "$base/"
cp -R licenses Browser "$base/"
ln -sfn "$base/devdeck" "$HOME/.local/bin/devdeck"
cat > "$apps/devdeck.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=DevDeck Studio
Exec="$base/devdeck"
Icon=$base/logo.png
Terminal=false
Categories=Utility;AudioVideo;
DESKTOP
for opt in "$@"; do
 case "$opt" in
  --autostart)
    mkdir -p "$cfg/autostart"
    sed '/^Exec=/s/$/ --background/' "$apps/devdeck.desktop" > "$cfg/autostart/devdeck.desktop";;
  --browser)
    "$base/devdeck" --browser-manifest
    for target in google-chrome microsoft-edge chromium; do
      mkdir -p "$cfg/$target/NativeMessagingHosts"
      cp "$base/Browser/app.devdeck.media.json" "$cfg/$target/NativeMessagingHosts/"
    done;;
 esac
done
for tool in xdg-open xdotool pactl playerctl brightnessctl;do
 command -v "$tool" >/dev/null 2>&1 || echo "Optionales Werkzeug fehlt: $tool"
done
printf 'DevDeck Studio installiert in %s\n' "$base"
echo "Start über das Anwendungsmenü oder $base/devdeck"
