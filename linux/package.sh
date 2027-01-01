#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
dest=dist/DevDeck-Linux-x64-1.1.0
mkdir -p "$dest/Browser"
cp dist/devdeck README.md agent/ui/logo.png linux/install.sh linux/uninstall.sh "$dest/"
cp -R licenses "$dest/"
cp browser/*.js browser/*.json browser/*.png browser/*.html "$dest/Browser/"
chmod +x "$dest/devdeck" "$dest/install.sh" "$dest/uninstall.sh"
tar -czf "$dest.tar.gz" -C dist DevDeck-Linux-x64-1.1.0
