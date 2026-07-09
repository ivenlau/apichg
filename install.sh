#!/usr/bin/env bash
# apichg Unix Install Script (macOS/Linux)
# Downloads the latest release and installs to /usr/local/bin or ~/.local/bin
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/ivenlau/apichg/main/install.sh | bash
#   bash install.sh

set -euo pipefail

REPO="ivenlau/apichg"  # Replace with your GitHub repo
VERSION="${1:-latest}"
INSTALL_DIR="${APICHG_INSTALL_DIR:-}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

echo -e "${CYAN}◆ apichg installer${NC}\n"

# Detect OS and arch
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    aarch64) ARCH="arm64" ;;
    arm64)   ARCH="arm64" ;;
esac

echo -e "${YELLOW}Detected: $OS $ARCH${NC}"

# Choose install directory
if [ -z "$INSTALL_DIR" ]; then
    if [ -w "/usr/local/bin" ]; then
        INSTALL_DIR="/usr/local/bin"
    else
        INSTALL_DIR="$HOME/.local/bin"
        mkdir -p "$INSTALL_DIR"
    fi
fi

BIN_PATH="$INSTALL_DIR/apichg"

# Download
if [ "$VERSION" = "latest" ]; then
    URL="https://github.com/$REPO/releases/latest/download/apichg_${OS}_${ARCH}"
else
    URL="https://github.com/$REPO/releases/download/${VERSION}/apichg_${OS}_${ARCH}"
fi

echo -e "${YELLOW}Downloading apichg...${NC}"

if command -v curl &>/dev/null; then
    if curl -fsSL "$URL" -o "$BIN_PATH" 2>/dev/null; then
        chmod +x "$BIN_PATH"
        echo -e "${GREEN}Installed to: $BIN_PATH${NC}"
    else
        echo -e "${RED}Download failed. Building from source...${NC}"
        if [ -f "go.mod" ]; then
            go build -o "$BIN_PATH" .
            echo -e "${GREEN}Built from source.${NC}"
        else
            echo -e "${RED}Error: Not in source directory and download failed.${NC}"
            exit 1
        fi
    fi
elif command -v wget &>/dev/null; then
    if wget -q "$URL" -O "$BIN_PATH" 2>/dev/null; then
        chmod +x "$BIN_PATH"
        echo -e "${GREEN}Installed to: $BIN_PATH${NC}"
    else
        echo -e "${RED}Download failed. Building from source...${NC}"
        if [ -f "go.mod" ]; then
            go build -o "$BIN_PATH" .
            echo -e "${GREEN}Built from source.${NC}"
        else
            echo -e "${RED}Error: Not in source directory and download failed.${NC}"
            exit 1
        fi
    fi
else
    echo -e "${RED}Error: curl or wget required.${NC}"
    exit 1
fi

# Verify installation
if command -v apichg &>/dev/null || [ -x "$BIN_PATH" ]; then
    echo ""
    echo -e "${CYAN}◆ Installation complete!${NC}"
    echo "  Run 'apichg' to launch the TUI"
    echo "  Run 'apichg --help' for CLI commands"
    echo ""
    if [ "$INSTALL_DIR" = "$HOME/.local/bin" ]; then
        echo -e "${YELLOW}  Note: Add ~/.local/bin to your PATH if not already:${NC}"
        echo '  export PATH="$HOME/.local/bin:$PATH"'
    fi
else
    echo -e "${RED}Installation may have failed. Check permissions.${NC}"
    exit 1
fi
