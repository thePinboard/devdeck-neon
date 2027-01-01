#!/usr/bin/env bash
# Build a signed APK with JDK 21, API 37 and Android Build Tools 37.0.0.
set -euo pipefail
cd "$(dirname "$0")"
: "${ANDROID_HOME:?Set ANDROID_HOME to the Android SDK path}"
tools="${DEV_TOOLS:-$ANDROID_HOME/build-tools/37.0.0}"; export PATH="$tools:$PATH"
sdk="${DEV_SDK:-$ANDROID_HOME/platforms/android-37.0/android.jar}"
[[ -e "$sdk" ]] || sdk="$ANDROID_HOME/platforms/android-37/android.jar"
[[ -e "$sdk" ]] || { echo "Android SDK platform 37 is required"; exit 1; }
B="$PWD/build"
mkdir -p "$B/deps" ../dist
fetch_dep(){
  local path="$B/deps/$1.jar"
  if [[ ! -s "$path" ]]; then curl -fsSL --retry 3 "https://repo.maven.apache.org/maven2/$2" -o "$path"; fi
  echo "$3  $path" | sha256sum -c -
}
fetch_dep core-3.5.4 com/google/zxing/core/3.5.4/core-3.5.4.jar 71de5d89341b5fcf5dd89da7f44e84d825d0e084cdf3ec77c9abe26b0f0ceb13
fetch_dep kotlin-stdlib-1.9.10 org/jetbrains/kotlin/kotlin-stdlib/1.9.10/kotlin-stdlib-1.9.10.jar 55e989c512b80907799f854309f3bc7782c5b3d13932442d0379d5c472711504
fetch_dep okhttp-4.12.0 com/squareup/okhttp3/okhttp/4.12.0/okhttp-4.12.0.jar b1050081b14bb7a3a7e55a4d3ef01b5dcfabc453b4573a4fc019767191d5f4e0
fetch_dep okio-jvm-3.6.0 com/squareup/okio/okio-jvm/3.6.0/okio-jvm-3.6.0.jar 67543f0736fc422ae927ed0e504b98bc5e269fda0d3500579337cb713da28412
work=$(mktemp -d "$B/job.XXXXXXXX"); trap 'rm -rf "$work"' EXIT
mkdir "$work"/{flat,src,classes,dex}
mkdir -p "$work/assets"
cp ../agent/ui/*.{js,html,css,ttf,png} "$work/assets/"
aapt2 compile --dir res -o "$work/flat"
manifest=AndroidManifest.xml
aapt2 link -A "$work/assets" -o "$work/app.apk" --manifest "$manifest" -I "$sdk" --java "$work/src" --min-sdk-version 26 --target-sdk-version 37 "$work"/flat/*
cpj=$(printf ":%s" "$B"/deps/*.jar)
find src "$work/src" -name '*.java' -print0 | xargs -0 javac -Xlint:-options -source 8 -target 8 -encoding UTF-8 -cp "$sdk$cpj" -d "$work/classes"
jar cf "$work/app.jar" -C "$work/classes" .
d8 --min-api 26 --release --lib "$sdk" --output "$work/dex" "$work/app.jar" "$B"/deps/*.jar
(cd "$work/dex" && zip -q -0 ../app.apk classes*.dex)
zipalign -f -P 16 4 "$work/app.apk" "$work/aligned.apk"
umask 077
export DD_KEYSTORE="${DD_KEYSTORE:-$HOME/.devdeck/devdeck-neon.p12}"
mkdir -p "$(dirname "$DD_KEYSTORE")"
if [[ ! -e "$DD_KEYSTORE" ]]; then
  if [[ -z "${DD_PASSWORD:-}" ]]; then openssl rand -hex 24 > "$DD_KEYSTORE.pass"; export DD_PASSWORD="$(cat "$DD_KEYSTORE.pass")"; fi
  keytool -genkeypair -storetype PKCS12 -keyalg RSA -keysize 3072 -validity 10000 -alias devdeck -dname "CN=DevDeck Neon Local Build" -keystore "$DD_KEYSTORE" -storepass:env DD_PASSWORD
fi
if [[ -z "${DD_PASSWORD:-}" ]]; then export DD_PASSWORD="$(cat "$DD_KEYSTORE.pass")"; fi
apk="../dist/DevDeck.apk"
apksigner sign --ks "$DD_KEYSTORE" --ks-key-alias devdeck --ks-pass env:DD_PASSWORD --v4-signing-enabled false --out "$apk" "$work/aligned.apk"
apksigner verify --verbose --print-certs "$apk"
aapt dump badging "$apk" | head -n 6 || true
