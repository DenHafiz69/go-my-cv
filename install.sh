#!/usr/bin/env bash
set -euo pipefail

REPO="${GOMYCV_REPO:-DenHafiz69/go-my-cv}"
BIN_NAME="go-my-cv"
REF="${GOMYCV_REF:-main}"

if [ -n "${INSTALL_DIR:-}" ]; then
  TARGET_DIR="$INSTALL_DIR"
elif [ "${EUID:-$(id -u)}" -eq 0 ]; then
  TARGET_DIR="/usr/local/bin"
else
  TARGET_DIR="${HOME}/.local/bin"
fi

info()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok()    { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
warn()  { printf '\033[1;33m==>\033[0m %s\n' "$*" >&2; }
error() { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }

require_cmd() {
  command -v "$1" >/dev/null 2>&1
}

if ! require_cmd go; then
  error "'go' is required to install ${BIN_NAME}. Install Go from https://go.dev/dl/ and re-run."
fi

TMP_DIR="$(mktemp -d)"
cleanup() { rm -rf "$TMP_DIR"; }
trap cleanup EXIT

mkdir -p "$TARGET_DIR"

SRC_DIR="${TMP_DIR}/src"
info "Fetching ${REPO}@${REF}..."

if require_cmd git; then
  git clone --depth 1 --branch "$REF" "https://github.com/${REPO}.git" "$SRC_DIR"
elif require_cmd curl; then
  mkdir -p "$SRC_DIR"
  curl -fsSL "https://github.com/${REPO}/archive/refs/heads/${REF}.tar.gz" | tar -xz --strip-components=1 -C "$SRC_DIR"
else
  error "Either 'git' or 'curl' is required to fetch source code."
fi

info "Building ${BIN_NAME}..."
(
  cd "$SRC_DIR"
  CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=source-${REF}" -o "${TARGET_DIR}/${BIN_NAME}" ./cmd/go-my-cv
)

chmod +x "${TARGET_DIR}/${BIN_NAME}"
ok "Installed ${BIN_NAME} to ${TARGET_DIR}/${BIN_NAME}"

case ":${PATH}:" in
  *":${TARGET_DIR}:"*) ;;
  *)
    warn "${TARGET_DIR} is not in your PATH."
    printf '\nAdd it to your shell profile (~/.bashrc or ~/.zshrc):\n'
    printf '  export PATH="%s:$PATH"\n\n' "$TARGET_DIR"
    ;;
esac

"${TARGET_DIR}/${BIN_NAME}" version || true
ok "Done! Try running: ${BIN_NAME} --help"
