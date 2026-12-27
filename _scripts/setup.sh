#!/usr/bin/env sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
NO_PATH=false
DRY_RUN=false

for arg in "$@"; do
  case "$arg" in
    --no-path) NO_PATH=true ;;
    --dry-run) DRY_RUN=true ;;
    *) echo "Unknown setup option: $arg" >&2; exit 1 ;;
  esac
done

if [ "$DRY_RUN" = true ]; then
  BIN_DIR=${OSM_BIN_DIR:-"$HOME/.local/bin"}
  echo "DRY-RUN: OSM would be built at $BIN_DIR/osm"
  echo "DRY-RUN: $BIN_DIR would be added to PATH"
  exit 0
fi

cd "$ROOT_DIR"
./_scripts/install-go.sh
./_scripts/install-npm.sh
mkdir -p "$ROOT_DIR/.rex"
(cd "$ROOT_DIR/core" && go mod tidy)
npm install --prefix "$ROOT_DIR/shell"
npm install --prefix "$ROOT_DIR/packages/uisdk"
npm run build --prefix "$ROOT_DIR/packages/uisdk"

BIN_DIR=${OSM_BIN_DIR:-"$HOME/.local/bin"}
mkdir -p "$BIN_DIR"
if [ "$DRY_RUN" = true ]; then
  echo "DRY-RUN: OSM would be built at $BIN_DIR/osm"
  echo "DRY-RUN: $BIN_DIR would be added to PATH"
else
  (cd "$ROOT_DIR/core" && go build -o "$BIN_DIR/osm" ./osm)
  chmod +x "$BIN_DIR/osm"
fi

if [ "$NO_PATH" = false ] && [ "$DRY_RUN" = false ]; then
  SHELL_NAME=$(basename "${SHELL:-sh}")
  case "$SHELL_NAME" in
    zsh) ENV_FILE="$HOME/.zshrc" ;;
    bash) ENV_FILE="$HOME/.bashrc" ;;
    fish) ENV_FILE="$HOME/.config/fish/config.fish" ;;
    *) ENV_FILE="$HOME/.profile" ;;
  esac
  mkdir -p "$(dirname "$ENV_FILE")"

  if [ "$SHELL_NAME" = fish ]; then
    START="# >>> odex-osm path >>>"
    END="# <<< odex-osm path <<<"
    BLOCK="$START
fish_add_path \"$BIN_DIR\"
$END"
  else
    START="# >>> odex-osm path >>>"
    END="# <<< odex-osm path <<<"
    BLOCK="$START
export PATH=\"$BIN_DIR:\$PATH\"
$END"
  fi

  touch "$ENV_FILE"
  if grep -Fq "$START" "$ENV_FILE" 2>/dev/null; then
    TMP_FILE="${ENV_FILE}.odex.tmp"
    awk -v start="$START" -v end="$END" -v block="$BLOCK" '
      $0 == start { in_block=1; print block; next }
      $0 == end { in_block=0; next }
      !in_block { print }
    ' "$ENV_FILE" > "$TMP_FILE"
    mv "$TMP_FILE" "$ENV_FILE"
  else
    printf '\n%s\n' "$BLOCK" >> "$ENV_FILE"
  fi

  export PATH="$BIN_DIR:$PATH"
fi

if [ "$DRY_RUN" = true ] || [ "$NO_PATH" = true ]; then
  echo "OSM setup prepared: $BIN_DIR/osm"
  exit 0
fi

if command -v osm >/dev/null 2>&1; then
  osm --version
else
  echo "OSM-E022: OSM is in $BIN_DIR but this shell has not loaded the new PATH." >&2
  case "$SHELL_NAME" in
    zsh) echo "Run: source ~/.zshrc" >&2 ;;
    bash) echo "Run: source ~/.bashrc" >&2 ;;
    fish) echo "Run: source ~/.config/fish/config.fish" >&2 ;;
    *) echo "Run: source ~/.profile" >&2 ;;
  esac
  exit 1
fi

echo "REX setup completed"
