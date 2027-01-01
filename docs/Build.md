# Build from source

Use Go 1.27.5 as specified in `agent/go.mod`. Vendored Go dependencies are included.

## Windows

Run `windows/build.cmd` on Windows for x64 EXE and managed MSI payload. To rebuild helper binaries first, run `windows/build.ps1` in Visual Studio Developer PowerShell with .NET Framework 4.8 targeting pack and NuGet. The source archive includes prebuilt helper payloads and icon resources. For MSI packaging use Python 3.11+, wixl and msibuild: `python3 windows/build-msi.py` after building the Windows payload.

## Linux

```sh
cd agent
go test -race -mod=vendor ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=vendor -buildvcs=false -trimpath -ldflags="-s -w" -o ../dist/devdeck .
```

See `linux/package.sh` for distribution packaging.

## Android

Install JDK 21, Bash, curl, OpenSSL, zip, Android SDK Platform 37 and Build Tools 37.0.0. Set `ANDROID_HOME` and run `bash android/build.sh` from the repository root. Dependencies are hash-checked. Keep signing keys and passwords private; use the same authorized key for updates. A different signing key cannot update the existing installed APK in place.

## Development and tests

Shared UI: `agent/ui/`. Open `index.html` locally for a non-operational preview. `defaults.py` generates default profiles; `localize.py` generates language resources. Run `python3 tests/robolectric.py` after building Android. Run integration tests only in an isolated disposable environment: `DEVDECK_DISPOSABLE=1 python3 tests/integration.py --network-only`. Full integration testing can send input and alter audio levels. See original build notes in `archive/Build.md` for additional dependencies.
