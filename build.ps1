param(
    [Alias("cangateway")]
    [switch]$j2534proxy,
    [switch]$txlogger,
    [switch]$setup,
    [switch]$release,
    [switch]$wgpu,
    [switch]$usegitsrc
)

if (-not ($j2534proxy -or $txlogger -or $setup -or $release)) {
    Write-Host "Please specify at least one of the following switches: -j2534proxy, -txlogger, -setup, -release"
    exit
}

New-Item -ItemType Directory -Path "dist" -Force | Out-Null

if ($release) {
    $j2534proxy = $true
    $txlogger = $true
    $setup = $true
}

$env:CGO_ENABLED = "1"
$env:GOGC = "100"
$env:CC = "x86_64-w64-mingw32-clang.exe"
$env:CXX = "x86_64-w64-mingw32-clang++.exe"

$current_path = Get-Location

if ($j2534proxy) {
    Write-Output "Building j2534proxy.exe"
    $version = (Select-String -Path FyneApp.toml -Pattern '^Version = "(.+)"').Matches[0].Groups[1].Value
    go run github.com/tc-hib/go-winres@v0.3.3 simply --arch 386 --manifest cli --icon Icon.png --product-name txlogger --file-description "J2534 proxy for txlogger" --original-filename j2534proxy.exe --product-version $version --file-version $version --out j2534proxy\rsrc
    $env:GOOS = "windows"
    $env:GOARCH = "386"
    go build -tags="j2534" -ldflags '-s -w' -o j2534proxy.exe .\j2534proxy
}

if ($txlogger) {
    Write-Output "Building txlogger.exe"
    
    $firmware = "$Env:USERPROFILE\Documents\PlatformIO\Projects\txbridge\.pio\build\esp32dev\firmware.bin"
    if (Test-Path -Path $firmware) {
        Write-Output "Copying firmware.bin to pkg\ota"
        Copy-Item -Path $firmware -Destination ".\pkg\ota\" -Force
    }

    $includes = @(
        "$current_path\vcpkg\packages\libusb_x64-windows\include\libusb-1.0"
        #'C:\Progra~2\Kvaser\Canlib\INC',
        #"$current_path\canusb\include"
    )

    # $libs = @(
    #     'C:\Progra~2\Kvaser\Canlib\Lib\x64',
    #     "$current_path\canusb\lib64"
    # )
    

    $env:PKG_CONFIG_PATH = "$current_path\vcpkg\packages\libusb_x64-windows\lib\pkgconfig"
    $env:CGO_CFLAGS = ($includes | ForEach-Object { '-I' + $_ }) -join ' '
    # $env:CGO_LDFLAGS = ($libs | ForEach-Object { '-L' + $_ }) -join ' '
    $env:GOARCH = "amd64"
    $tags = "canlib,canusb,combi,ftdi,j2534,pcan,rcan"
    if ($wgpu) { $tags += ",wgpu" }
    fyne package -tags="$tags" --release
}

if ($setup) {
    Write-Host "Building txlogger_setup.exe"
    $ifpPath = (Get-Location).Path + "\setup\setup.nsi"
    Start-Process -FilePath "C:\Program Files (x86)\NSIS\makensis.exe" -ArgumentList $ifpPath -WorkingDirectory (Get-Location).Path -NoNewWindow -Wait
}