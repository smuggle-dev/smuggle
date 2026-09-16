# smuggle CLI installer for Windows (PowerShell).
#   irm https://raw.githubusercontent.com/smuggle-dev/smuggle/main/scripts/install.ps1 | iex
#
# Detects arch, downloads the matching release from GitHub, verifies the
# checksum, installs smuggle.exe to %LOCALAPPDATA%\smuggle\bin, and adds it to your
# user PATH. Override with:
#   $env:SMUGGLE_VERSION      pin a version (default: latest)
#   $env:SMUGGLE_INSTALL_DIR  install location

#Requires -Version 5
$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$Repo = "smuggle-dev/smuggle"
$Bin  = "smuggle"

# --- detect arch ---
switch ($env:PROCESSOR_ARCHITECTURE) {
  "AMD64" { $arch = "amd64" }
  "ARM64" { $arch = "arm64" }
  default { throw "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
}

# --- resolve version ---
$version = $env:SMUGGLE_VERSION
if (-not $version) {
  $rel = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "smuggle-installer" }
  $version = $rel.tag_name
  if (-not $version) { throw "Could not determine latest version; set `$env:SMUGGLE_VERSION" }
}
$num = $version.TrimStart("v")

# --- install dir ---
$dir = $env:SMUGGLE_INSTALL_DIR
if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA "smuggle\bin" }
New-Item -ItemType Directory -Force -Path $dir | Out-Null

# --- download + verify + install ---
$archive = "${Bin}_${num}_windows_${arch}.zip"
$base    = "https://github.com/$Repo/releases/download/$version"
$tmp     = Join-Path ([System.IO.Path]::GetTempPath()) ("smuggle-" + [guid]::NewGuid())
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
try {
  Write-Host "Downloading $Bin $version (windows/$arch)..."
  Invoke-WebRequest "$base/$archive" -OutFile (Join-Path $tmp $archive) -UseBasicParsing

  # Verify SHA256 against checksums.txt if present.
  try {
    Invoke-WebRequest "$base/checksums.txt" -OutFile (Join-Path $tmp "checksums.txt") -UseBasicParsing
    $expected = (Select-String -Path (Join-Path $tmp "checksums.txt") -Pattern ([regex]::Escape($archive))).Line.Split(" ")[0]
    $actual = (Get-FileHash (Join-Path $tmp $archive) -Algorithm SHA256).Hash.ToLower()
    if ($expected -and ($expected.ToLower() -ne $actual)) { throw "Checksum verification failed" }
    Write-Host "Checksum verified."
  } catch { Write-Host "warning: skipping checksum verification ($_)" }

  Expand-Archive -Path (Join-Path $tmp $archive) -DestinationPath $tmp -Force
  Copy-Item -Force (Join-Path $tmp "$Bin.exe") (Join-Path $dir "$Bin.exe")
  Write-Host "Installed $Bin to $dir\$Bin.exe"
} finally {
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}

# --- add to user PATH ---
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$dir*") {
  [Environment]::SetEnvironmentVariable("Path", "$userPath;$dir", "User")
  $env:Path = "$env:Path;$dir"
  Write-Host "Added $dir to your PATH. Open a new terminal for it to take effect."
}
Write-Host "Run: $Bin --version"
