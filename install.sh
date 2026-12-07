#!/usr/bin/env bash
set -euo pipefail

REPO="${GOMYCV_REPO:-DenHafiz69/go-my-cv}"
BIN_NAME="go-my-cv"
VERSION="${VERSION:-latest}"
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

detect_os() {
  case "$(uname -s)" in
    Linux*)  echo "linux" ;;
    Darwin*) echo "darwin" ;;
    *)       error "Unsupported OS: $(uname -s)" ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    *)             error "Unsupported architecture: $(uname -m)" ;;
  esac
}

require_cmd() {
  command -v "$1" >/dev/null 2>&1
}

OS="$(detect_os)"
ARCH="$(detect_arch)"

TMP_DIR="$(mktemp -d)"
cleanup() { rm -rf "$TMP_DIR"; }
trap cleanup EXIT

mkdir -p "$TARGET_DIR"

install_from_release() {
  if ! require_cmd curl && ! require_cmd wget; then
    return 1
  fi

  local tag="$VERSION"
  if [ "$tag" = "latest" ]; then
    local api_url="https://api.github.com/repos/${REPO}/releases/latest"
    if require_cmd curl; then
      tag="$(curl -fsSL "$api_url" 2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1 || true)"
    else
      tag="$(wget -qO- "$api_url" 2>/dev/null | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1 || true)"
    fi
  fi

  if [ -z "$tag" ]; then
    return 1
  fi

  local archive="${BIN_NAME}_${OS}_${ARCH}.tar.gz"
  local url="https://github.com/${REPO}/releases/download/${tag}/${archive}"
  info "Downloading ${BIN_NAME} ${tag} (${OS}/${ARCH})..."

  if require_cmd curl; then
    curl -fsSL "$url" -o "${TMP_DIR}/${archive}" 2>/dev/null || return 1
  else
    wget -qO "${TMP_DIR}/${archive}" "$url" 2>/dev/null || return 1
  fi

  tar -xzf "${TMP_DIR}/${archive}" -C "$TMP_DIR"
  if [ ! -f "${TMP_DIR}/${BIN_NAME}" ]; then
    return 1
  fi

  install -m 0755 "${TMP_DIR}/${BIN_NAME}" "${TARGET_DIR}/${BIN_NAME}"
  return 0
}

install_from_source() {
  if ! require_cmd go; then
    error "No prebuilt release found for ${OS}/${ARCH}, and 'go' is not installed to build from source.
Install Go (https://go.dev/dl/) or publish a GitHub Release tag first."
  fi

  info "No prebuilt release asset found; building ${BIN_NAME} from source (${REPO}@${REF})..."

  local src_dir="${TMP_DIR}/src"
  if require_cmd git; then
    git clone --depth 1 --branch "$REF" "https://github.com/${REPO}.git" "$src_dir"
  elif require_cmd curl; then
    mkdir -p "$src_dir"
    curl -fsSL "https://github.com/${REPO}/archive/refs/heads/${REF}.tar.gz" | tar -xz --strip-components=1 -C "$src_dir"
  else
    error "Either 'git' or 'curl' is required to fetch source code."
  fi

  (
    cd "$src_dir"
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=source-${REF}" -o "${TARGET_DIR}/${BIN_NAME}" ./cmd/go-my-cv
  )
}

if ! install_from_release; then
  install_from_source
fi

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
