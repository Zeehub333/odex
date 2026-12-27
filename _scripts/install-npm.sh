#!/usr/bin/env sh
set -eu

if command -v node >/dev/null 2>&1 && command -v npm >/dev/null 2>&1; then
  node --version
  npm --version
  echo "Node.js and npm are already installed"
  exit 0
fi

OS=$(uname -s)
case "$OS" in
  Linux)
    if command -v apt-get >/dev/null 2>&1; then
      sudo apt-get update
      sudo apt-get install -y nodejs npm
    elif command -v dnf >/dev/null 2>&1; then
      sudo dnf install -y nodejs npm
    elif command -v yum >/dev/null 2>&1; then
      sudo yum install -y nodejs npm
    elif command -v apk >/dev/null 2>&1; then
      sudo apk add nodejs npm
    elif command -v pacman >/dev/null 2>&1; then
      sudo pacman -Sy --noconfirm nodejs npm
    else
      echo "No supported package manager found."
      exit 1
    fi
    ;;
  Darwin)
    if command -v brew >/dev/null 2>&1; then
      brew install node
    else
      echo "Homebrew is required to install Node.js and npm on macOS."
      exit 1
    fi
    ;;
  *)
    echo "Unsupported operating system: $OS"
    exit 1
    ;;
esac

command -v node >/dev/null 2>&1 || {
  echo "Node.js was installed but is not available in PATH."
  exit 2
}
command -v npm >/dev/null 2>&1 || {
  echo "npm was not found after installing Node.js."
  exit 2
}
node --version
npm --version
