# claudecrate installer for native Windows (PowerShell).
#
#   irm https://raw.githubusercontent.com/ramonoliveiraxyz/claudecrate/main/install.ps1 | iex
#
# Downloads the latest prebuilt binary from GitHub Releases, installs it to
# %LOCALAPPDATA%\Programs\claudecrate (override with $env:CLAUDECRATE_INSTALL_DIR),
# and adds that directory to your user PATH if it isn't already there.
# No Go toolchain required.
#
# Tip: claudecrate bind-mounts into Linux containers, so WSL2 + the Linux
# binary (install.sh) is the smoother setup. This native build also works.
$ErrorActionPreference = 'Stop'

$repo    = 'ramonoliveiraxyz/claudecrate'
$binary  = 'claudecrate'
$version = if ($env:CLAUDECRATE_VERSION) { $env:CLAUDECRATE_VERSION } else { 'latest' }
$dir     = if ($env:CLAUDECRATE_INSTALL_DIR) { $env:CLAUDECRATE_INSTALL_DIR } else { "$env:LOCALAPPDATA\Programs\claudecrate" }

if (-not [Environment]::Is64BitOperatingSystem) { throw '32-bit Windows is not supported.' }
$archive = "${binary}_Windows_x86_64.zip"
$base = if ($version -eq 'latest') {
    "https://github.com/$repo/releases/latest/download"
} else {
    "https://github.com/$repo/releases/download/$version"
}
$url = "$base/$archive"

# --- download & extract -----------------------------------------------------
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) "claudecrate-$([System.IO.Path]::GetRandomFileName()).zip"
Write-Host "Downloading $archive ..."
try {
    Invoke-WebRequest -Uri $url -OutFile $tmp -UseBasicParsing
} catch {
    throw "download failed: $url (does that release/asset exist?)"
}

New-Item -ItemType Directory -Force -Path $dir | Out-Null
Expand-Archive -Path $tmp -DestinationPath $dir -Force
Remove-Item $tmp -ErrorAction SilentlyContinue
Write-Host "Installed $binary to $dir\$binary.exe"

# --- ensure on user PATH ----------------------------------------------------
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
$parts = @()
if ($userPath) { $parts = $userPath -split ';' }
if ($parts -notcontains $dir) {
    $newPath = if ($userPath) { "$userPath;$dir" } else { $dir }
    [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
    $env:Path = "$env:Path;$dir"   # make it work in this session too
    Write-Host "Added '$dir' to your user PATH."
    Write-Host ""
    Write-Host "Open a NEW terminal, then run: $binary doctor"
} else {
    Write-Host "'$dir' is already on your PATH — run: $binary doctor"
}
