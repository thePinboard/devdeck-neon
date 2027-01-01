# Windows x64, Go 1.27.5, Visual Studio Developer PowerShell, .NET 4.8
# targeting pack and NuGet.exe. Rebuilds the optional .NET component.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$dist = [IO.Path]::GetFullPath("$PSScriptRoot\..\dist")
New-Item -ItemType Directory -Force $dist | Out-Null
$fx = Join-Path ${env:ProgramFiles(x86)} 'Reference Assemblies\Microsoft\Framework\.NETFramework\v4.8'
nuget install Microsoft.Windows.SDK.Contracts -Version 10.0.19041.1 -OutputDirectory "$dist\packages" -NonInteractive
if ($LASTEXITCODE) {throw 'Nuget restore failed'}
$contracts = "$dist\packages\Microsoft.Windows.SDK.Contracts.10.0.19041.1\ref\netstandard2.0"
$references = @('mscorlib','System','System.Core','System.Drawing','System.Management','System.Web.Extensions','System.Windows.Forms','System.Xml','System.Runtime.Serialization','Facades\System.Runtime','Facades\System.Runtime.InteropServices.WindowsRuntime','Facades\System.Collections') | ForEach-Object { "/r:$fx\$_.dll" }
csc /nologo /target:exe /optimize+ /platform:x64 /noconfig /nostdlib+ "/out:$dist\DevDeck.Bridge.exe" @references "/r:$contracts\Windows.Foundation.FoundationContract.winmd" "/r:$contracts\Windows.Foundation.UniversalApiContract.winmd" Audio.cs Bridge.cs
if ($LASTEXITCODE) {throw 'Bridge build failed'}

Copy-Item "$dist\DevDeck.Bridge.exe" "..\agent\payload\DevDeck.Bridge.exe" -Force
Copy-Item "..\browser\*" "..\agent\payload\Browser\" -Exclude "host.template.json" -Force
Push-Location ..\agent
try {
 $env:GOARCH='amd64'
 $env:GOOS='windows'
 $env:CGO_ENABLED='0'
 go build -mod=vendor -buildvcs=false -trimpath -ldflags '-s -w' -o "$dist\DevDeck.Media.exe" ./cmd/media
 if ($LASTEXITCODE) {throw 'Native Messaging build failed'}
 $target = [System.IO.File]::Create("$PWD\payload\DevDeck.Media.exe.gz")
 $gzip = [IO.Compression.GZipStream]::new($target,[IO.Compression.CompressionMode]::Compress)
 try {
   $data = [System.IO.File]::ReadAllBytes("$dist\DevDeck.Media.exe")
   $gzip.Write($data,0,$data.Length)
 } finally { $gzip.Dispose(); $target.Dispose() }
} finally {Pop-Location}
& "$PSScriptRoot\build.cmd"
if ($LASTEXITCODE) {throw 'Installer build failed'}
