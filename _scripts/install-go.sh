#!/usr/bin/env sh
set -eu

if command -v go >/dev/null 2>&1; then
  go version
  echo "Go is already installed"
  exit 0
fi

OS=$(uname -s)
ARCH=$(uname -m)
case "$ARCH" in
  x86_64|amd64) GOARCH=amd64 ;;
  aarch64|arm64) GOARCH=arm64 ;;
  armv6l) GOARCH=armv6l ;;
  armv7l) GOARCH=armv7l ;;
  *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

case "$OS" in
  Linux)
    if command -v apt-get >/dev/null 2>&1; then
      sudo apt-get update
      sudo apt-get install -y golang-go
    elif command -v dnf >/dev/null 2>&1; then
      sudo dnf install -y golang
    elif command -v yum >/dev/null 2>&1; then
      sudo yum install -y golang
    elif command -v apk >/dev/null 2>&1; then
      sudo apk add go
    elif command -v pacman >/dev/null 2>&1; then
      sudo pacman -Sy --noconfirm go
    else
      echo "No supported package manager found."
      exit 1
    fi
    ;;
  Darwin)
    if command -v brew >/dev/null 2>&1; then
      brew install go
    else
      echo "Homebrew is required to install Go on macOS."
      exit 1
    fi
    ;;
  *)
    echo "Unsupported operating system: $OS"
    exit 1
    ;;
esac

command -v go >/dev/null 2>&1 || {
  echo "Go was installed but is not available in PATH."
  exit 2
}
go version
