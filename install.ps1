# Installs phoenix-installer for Windows and starts it.
#
#   irm https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.ps1 | iex
$ErrorActionPreference = 'Stop'

$base = if ($env:PHOENIX_INSTALLER_BASE) {
    $env:PHOENIX_INSTALLER_BASE
} else {
    'https://github.com/ArthurSimin/phoenix-installer/releases/latest/download'
}

$arch = if ($env:PROCESSOR_ARCHITEW6432 -eq 'ARM64' -or $env:PROCESSOR_ARCHITECTURE -eq 'ARM64') {
    'arm64'
} else {
    'amd64'
}

$asset = "phoenix-installer-windows-$arch.exe"
$tmp = Join-Path $env:TEMP ("phoenix-installer-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
    Write-Host "Downloading $asset..."
    Invoke-WebRequest -UseBasicParsing "$base/$asset" -OutFile (Join-Path $tmp $asset)
    Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt')

    $line = Select-String -Path (Join-Path $tmp 'checksums.txt') -Pattern "  $([regex]::Escape($asset))$"
    if (-not $line) {
        throw "checksum for $asset is missing"
    }
    $expected = $line.Line.Split(' ')[0].ToLower()
    $actual = (Get-FileHash (Join-Path $tmp $asset) -Algorithm SHA256).Hash.ToLower()
    if ($actual -ne $expected) {
        throw "checksum mismatch for $asset"
    }

    $dir = Join-Path $env:LOCALAPPDATA 'phoenix-installer'
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    $bin = Join-Path $dir 'phoenix-installer.exe'
    Copy-Item (Join-Path $tmp $asset) $bin -Force

    & $bin @args
    exit $LASTEXITCODE
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}