@echo off
setlocal
cd /d "%~dp0..\agent" || exit /b 1
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
if not exist "..\dist\msi" mkdir "..\dist\msi"
go build -mod=vendor -buildvcs=false -trimpath -ldflags "-s -w -H=windowsgui -X main.packType=setup" -o "..\dist\DevDeck-Setup-1.1.0-x64.exe" .
if errorlevel 1 exit /b 1
go build -tags managed -mod=vendor -buildvcs=false -trimpath -ldflags "-s -w -H=windowsgui -X main.packType=msi" -o "..\dist\msi\DevDeck.exe" .
if errorlevel 1 exit /b 1
certutil -hashfile "..\dist\DevDeck-Setup-1.1.0-x64.exe" SHA256
endlocal
