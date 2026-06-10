#!/bin/sh
# claudecrate installer for Linux, macOS, and WSL2.
#
#   curl -fsSL https://raw.githubusercontent.com/ramonoliveiraxyz/claudecrate/main/install.sh | sh
#
# Downloads the latest prebuilt binary from GitHub Releases, installs it to
# ~/.local/bin (override with CLAUDECRATE_INSTALL_DIR), and adds that directory
# to your PATH if it isn't already there. No Go toolchain required.
#
# Env overrides:
#   CLAUDECRATE_VERSION      tag to install (default: latest), e.g. v0.1.0
#   CLAUDECRATE_INSTALL_DIR  install directory (default: $HOME/.local/bin)
set -eu

REPO="ramonoliveiraxyz/claudecrate"
BINARY="claudecrate"
VERSION="${CLAUDECRATE_VERSION:-latest}"
INSTALL_DIR="${CLAUDECRATE_INSTALL_DIR:-$HOME/.local/bin}"

info() { printf '%s\n' "$*"; }
err()  { printf 'error: %s\n' "$*" >&2; exit 1; }

# --- detect platform --------------------------------------------------------
os="$(uname -s)"
case "$os" in
	Linux)  OS="Linux" ;;
	Darwin) OS="Darwin" ;;
	*) err "unsupported OS '$os'. On Windows use install.ps1 (PowerShell) or run this inside WSL2." ;;
esac

arch="$(uname -m)"
case "$arch" in
	x86_64|amd64)  ARCH="x86_64" ;;
	arm64|aarch64) ARCH="arm64" ;;
	*) err "unsupported architecture '$arch'." ;;
esac

ARCHIVE="${BINARY}_${OS}_${ARCH}.tar.gz"
if [ "$VERSION" = "latest" ]; then
	BASE="https://github.com/$REPO/releases/latest/download"
else
	BASE="https://github.com/$REPO/releases/download/$VERSION"
fi
URL="$BASE/$ARCHIVE"

# --- download ---------------------------------------------------------------
if command -v curl >/dev/null 2>&1; then
	dl() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
	dl() { wget -qO "$2" "$1"; }
else
	err "need curl or wget to download."
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

info "Downloading $ARCHIVE ..."
dl "$URL" "$tmp/$ARCHIVE" || err "download failed: $URL (does that release/asset exist?)"

# --- verify checksum (best effort) ------------------------------------------
if dl "$BASE/checksums.txt" "$tmp/checksums.txt" 2>/dev/null; then
	if command -v sha256sum >/dev/null 2>&1; then
		sumcmd="sha256sum"
	elif command -v shasum >/dev/null 2>&1; then
		sumcmd="shasum -a 256"
	else
		sumcmd=""
	fi
	if [ -n "$sumcmd" ]; then
		want="$(grep " $ARCHIVE\$" "$tmp/checksums.txt" | awk '{print $1}')"
		got="$( ( cd "$tmp" && $sumcmd "$ARCHIVE" ) | awk '{print $1}')"
		if [ -n "$want" ] && [ "$want" != "$got" ]; then
			err "checksum mismatch for $ARCHIVE (expected $want, got $got)"
		fi
		[ -n "$want" ] && info "Checksum OK."
	fi
fi

# --- extract & install ------------------------------------------------------
tar -xzf "$tmp/$ARCHIVE" -C "$tmp" "$BINARY" || tar -xzf "$tmp/$ARCHIVE" -C "$tmp"
[ -f "$tmp/$BINARY" ] || err "archive did not contain '$BINARY'."

mkdir -p "$INSTALL_DIR"
if install -m 0755 "$tmp/$BINARY" "$INSTALL_DIR/$BINARY" 2>/dev/null; then
	:
else
	cp "$tmp/$BINARY" "$INSTALL_DIR/$BINARY" && chmod 0755 "$INSTALL_DIR/$BINARY"
fi
info "Installed $BINARY to $INSTALL_DIR/$BINARY"

# --- ensure on PATH ---------------------------------------------------------
case ":$PATH:" in
	*":$INSTALL_DIR:"*)
		info "Done. '$INSTALL_DIR' is already on your PATH — run: $BINARY doctor"
		exit 0
		;;
esac

line="export PATH=\"$INSTALL_DIR:\$PATH\""
shell_name="$(basename "${SHELL:-sh}")"
case "$shell_name" in
	zsh)  profile="$HOME/.zshrc" ;;
	bash) profile="$HOME/.bashrc" ;;
	fish)
		mkdir -p "$HOME/.config/fish"
		profile="$HOME/.config/fish/config.fish"
		line="fish_add_path $INSTALL_DIR"
		;;
	*) profile="$HOME/.profile" ;;
esac

if [ -f "$profile" ] && grep -Fq "$INSTALL_DIR" "$profile" 2>/dev/null; then
	info "'$INSTALL_DIR' is referenced in $profile but not in this shell's PATH."
else
	printf '\n# Added by claudecrate installer\n%s\n' "$line" >> "$profile"
	info "Added '$INSTALL_DIR' to your PATH in $profile"
fi
info ""
info "Open a new terminal (or run: . \"$profile\") then run: $BINARY doctor"
