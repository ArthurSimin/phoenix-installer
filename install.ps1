# Installs phoenix-installer for Windows and starts it.
#
#   irm https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.ps1 | iex
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

# GitHub's release host needs TLS 1.2. Windows PowerShell 5.1 may default lower.
try {
    [Net.ServicePointManager]::SecurityProtocol = `
        [Net.SecurityProtocolType]::Tls12 -bor `
        [Net.SecurityProtocolType]::Tls11 -bor `
        [Net.SecurityProtocolType]::Tls
} catch {
    # Older .NET lacks some enum values; TLS 1.2 above is the one that matters.
}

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

# Set PHOENIX_INSTALLER_GUI=1 (or pass --gui) for the windowed installer.
# The GUI is published for x64 only; Windows on ARM runs it under emulation.
$gui = ($env:PHOENIX_INSTALLER_GUI -eq '1') -or ($args -contains '--gui')
$asset = if ($gui) {
    'phoenix-installer-gui-windows-amd64.exe'
} else {
    "phoenix-installer-windows-$arch.exe"
}
$tmp = Join-Path $env:TEMP ("phoenix-installer-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tmp | Out-Null

# GitHub redirects release downloads to a second host. Invoke-WebRequest on
# PowerShell 5.1 sometimes drops that connection, so prefer curl.exe, which
# ships with Windows 10 1803 and later.
function Get-File([string]$Url, [string]$Out) {
    $curl = Get-Command curl.exe -ErrorAction SilentlyContinue
    if ($curl) {
        & $curl.Source --fail --location --retry 3 --retry-delay 2 --silent --show-error --output $Out $Url
        if ($LASTEXITCODE -eq 0 -and (Test-Path $Out) -and (Get-Item $Out).Length -gt 0) {
            return
        }
        Remove-Item $Out -ErrorAction SilentlyContinue
    }

    try {
        Invoke-WebRequest -UseBasicParsing -Uri $Url -OutFile $Out `
            -Headers @{ 'User-Agent' = 'phoenix-installer'; 'Accept' = 'application/octet-stream' } `
            -MaximumRedirection 10
        if ((Test-Path $Out) -and (Get-Item $Out).Length -gt 0) {
            return
        }
    } catch {
        Write-Warning "Invoke-WebRequest failed: $($_.Exception.Message)"
    }

    $wc = New-Object System.Net.WebClient
    $wc.Headers.Add('User-Agent', 'phoenix-installer')
    $wc.DownloadFile($Url, $Out)
    if (-not (Test-Path $Out) -or (Get-Item $Out).Length -eq 0) {
        throw "Could not download $Url. Download it in a browser and run it manually."
    }
}

function Try-Asset([string]$Name) {
    # If the release host is blocked (common on some networks), the same
    # binaries and checksums are committed under bin/ and served by raw.
    $rawBase = 'https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/bin'
    foreach ($src in @($base, $rawBase)) {
        try {
            Write-Host "Downloading $Name..."
            Get-File "$src/$Name" (Join-Path $tmp $Name)
            Get-File "$src/checksums.txt" (Join-Path $tmp 'checksums.txt')
            return $true
        } catch {
            Write-Warning "Download from $src failed: $($_.Exception.Message)"
            Remove-Item (Join-Path $tmp $Name) -ErrorAction SilentlyContinue
            Remove-Item (Join-Path $tmp 'checksums.txt') -ErrorAction SilentlyContinue
        }
    }
    return $false
}

try {
    if (-not (Try-Asset $asset)) {
        if ($gui) {
            Write-Warning 'No GUI build available; using the terminal installer.'
            $gui = $false
            $asset = "phoenix-installer-windows-$arch.exe"
            if (-not (Try-Asset $asset)) {
                throw "Could not download $asset. Open $base/$asset in a browser and run it manually."
            }
        } else {
            throw "Could not download $asset. Open $base/$asset in a browser and run it manually."
        }
    }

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
    $binName = if ($gui) { 'phoenix-installer-gui.exe' } else { 'phoenix-installer.exe' }
    $bin = Join-Path $dir $binName
    Copy-Item (Join-Path $tmp $asset) $bin -Force

    if ($gui) {
        $guiArgs = @($args | Where-Object { $_ -ne '--gui' })
        if ($guiArgs.Count -gt 0) {
            Start-Process -FilePath $bin -ArgumentList $guiArgs | Out-Null
        } else {
            Start-Process -FilePath $bin | Out-Null
        }
        exit 0
    }

    & $bin @args
    exit $LASTEXITCODE
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}