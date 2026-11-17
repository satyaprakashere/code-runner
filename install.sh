#!/bin/bash

set -e

# Get the directory of this script
SCRIPT_DIR="$( cd -P "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null 2>&1 && pwd )"

# Target directory for symlinks
TARGET_DIR="$HOME/.local/bin"

echo "Installing Universal Code Builder & Runner to $TARGET_DIR..."

# Create target directory if it doesn't exist
mkdir -p "$TARGET_DIR"

# Create symlinks
ln -sf "$SCRIPT_DIR/cbuild.sh" "$TARGET_DIR/cbuild"
ln -sf "$SCRIPT_DIR/crun.sh" "$TARGET_DIR/crun"
ln -sf "$SCRIPT_DIR/cclean.sh" "$TARGET_DIR/cclean"
ln -sf "$SCRIPT_DIR/gclean.sh" "$TARGET_DIR/gclean"

# Build and install Go tools if go is installed
if command -v go >/dev/null 2>&1; then
    echo "Compiling and installing Go binaries..."
    mkdir -p "$SCRIPT_DIR/out"
    go build -o "$TARGET_DIR/gitclean" "$SCRIPT_DIR/cmd/gitclean"
    ln -sf "$TARGET_DIR/gitclean" "$TARGET_DIR/cgitclean"
    go build -o "$SCRIPT_DIR/out/gitclean" "$SCRIPT_DIR/cmd/gitclean"
    go build -o "$SCRIPT_DIR/out/crun" "$SCRIPT_DIR/cmd/crun"
    go build -o "$SCRIPT_DIR/out/cbuild" "$SCRIPT_DIR/cmd/cbuild"
fi

echo "Installation complete! ✓"
echo ""
echo "You can now use 'cbuild', 'crun', 'cclean', 'gclean', and 'gitclean' commands from anywhere."
echo ""
echo "IMPORTANT: Make sure $TARGET_DIR is in your system PATH."
echo "If it's not, add the following line to your ~/.zshrc or ~/.bashrc:"
echo "export PATH=\"\$HOME/.local/bin:\$PATH\""
