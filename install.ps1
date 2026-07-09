# apichg Windows Install Script
# Downloads the latest release and installs to a directory in PATH.
#
# Usage:
#   powershell -ExecutionPolicy Bypass -File install.ps1
#   powershell -c "irm https://raw.githubusercontent.com/ivenlau/apichg/main/install.ps1 | iex"

param(
    [string]$Version = "latest",
    [string]$InstallDir = "$env:LOCALAPPDATA\apichg"
)

$ErrorActionPreference = "Stop"
$Repo = "ivenlau/apichg"  # Replace with your GitHub repo

Write-Host "◆ apichg installer" -ForegroundColor Cyan
Write-Host ""

# Detect architecture
$Arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "386" }
Write-Host "Detected: Windows $Arch" -ForegroundColor Gray

# Determine download URL
if ($Version -eq "latest") {
    $Url = "https://github.com/$Repo/releases/latest/download/apichg_windows_${Arch}.exe"
} else {
    $Url = "https://github.com/$Repo/releases/download/${Version}/apichg_windows_${Arch}.exe"
}

# Create install directory
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
}

$ExePath = Join-Path $InstallDir "apichg.exe"

# Download
Write-Host "Downloading apichg..." -ForegroundColor Yellow
try {
    Invoke-WebRequest -Uri $Url -OutFile $ExePath -UseBasicParsing
} catch {
    Write-Host "Download failed from GitHub Releases." -ForegroundColor Red
    Write-Host "Building from source in current directory..." -ForegroundColor Yellow
    # Fallback: build from source if in the repo directory
    if (Test-Path "go.mod") {
        go build -o $ExePath .
        Write-Host "Built from source." -ForegroundColor Green
    } else {
        Write-Host "Error: Not in source directory and download failed." -ForegroundColor Red
        Write-Host "Please ensure Go is installed and run from the apichg source directory." -ForegroundColor Red
        exit 1
    }
}
Write-Host "Installed to: $ExePath" -ForegroundColor Green

# Add to PATH (user-level)
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    Write-Host "Adding $InstallDir to PATH..." -ForegroundColor Yellow
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    # Update current session PATH
    $env:Path = "$env:Path;$InstallDir"
    Write-Host "✓ Added to PATH (restart terminal to take effect)" -ForegroundColor Green
}

# Verify
Write-Host ""
Write-Host "◆ Installation complete!" -ForegroundColor Cyan
Write-Host "  Run 'apichg' to launch the TUI" -ForegroundColor White
Write-Host "  Run 'apichg --help' for CLI commands" -ForegroundColor White
Write-Host ""
