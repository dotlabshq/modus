#!/bin/sh
# Install the modus command on macOS or Linux (also in Git Bash on Windows).
#
#   curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | sh
#
# Settings, as environment variables:
#   MODUS_VERSION      version to install, such as 0.1.0 (default: latest release)
#   MODUS_INSTALL_DIR  target directory (default: ~/.local/bin)
#   MODUS_BASE_URL     directory that holds the release files, for a mirror
#
# The script writes one file, modus, into the target directory. It does not
# use sudo and does not edit shell profiles.
set -eu

repo="https://github.com/dotlabshq/modus"
tmp=""

say() { printf '%s\n' "$*"; }
fail() { printf 'modus install: %s\n' "$*" >&2; exit 1; }
has() { command -v "$1" >/dev/null 2>&1; }

cleanup() {
	if [ -n "$tmp" ]; then rm -rf "$tmp"; fi
}

download() { # URL FILE
	if has curl; then
		curl -fsSL -o "$2" "$1"
	elif has wget; then
		wget -q -O "$2" "$1"
	else
		fail "curl or wget is required"
	fi
}

sha256() { # FILE
	if has sha256sum; then
		sha256sum <"$1" | cut -d' ' -f1
	elif has shasum; then
		shasum -a 256 <"$1" | cut -d' ' -f1
	else
		fail "sha256sum or shasum is required to check the download"
	fi
}

main() {
	ext=""
	case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	MINGW* | MSYS* | CYGWIN*) os=windows ext=.exe ;;
	*) fail "no release for $(uname -s); build from source: $repo" ;;
	esac
	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "no release for $(uname -m); build from source: $repo" ;;
	esac
	# A shell under Rosetta reports x86_64 on Apple Silicon.
	if [ "$os" = darwin ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || true)" = 1 ]; then
		arch=arm64
	fi

	version="${MODUS_VERSION:-}"
	if [ -n "${MODUS_BASE_URL:-}" ]; then
		base="${MODUS_BASE_URL%/}"
	elif [ -n "$version" ]; then
		base="$repo/releases/download/v${version#v}"
	else
		base="$repo/releases/latest/download"
	fi
	if [ -n "${MODUS_INSTALL_DIR:-}" ]; then
		dir="$MODUS_INSTALL_DIR"
	else
		[ -n "${HOME:-}" ] || fail "HOME is not set; set MODUS_INSTALL_DIR"
		dir="$HOME/.local/bin"
	fi
	asset="modus_${os}_${arch}${ext}"

	mkdir -p "$dir" || fail "cannot create $dir"
	# Inside the target directory, so that the final move replaces the old
	# file in one step.
	tmp="$(mktemp -d "$dir/.modus-install.XXXXXX")" || fail "cannot write to $dir"
	trap cleanup EXIT
	trap 'exit 1' HUP INT TERM

	say "Downloading $asset"
	download "$base/SHA256SUMS" "$tmp/SHA256SUMS" || fail "cannot download $base/SHA256SUMS"
	download "$base/$asset" "$tmp/$asset" || fail "cannot download $base/$asset"

	want="$(awk -v f="$asset" '$2 == f || $2 == "*" f { print $1; exit }' "$tmp/SHA256SUMS")"
	[ -n "$want" ] || fail "$asset is not listed in SHA256SUMS; nothing was installed"
	got="$(sha256 "$tmp/$asset")"
	[ "$got" = "$want" ] || fail "checksum of $asset does not match; nothing was installed"

	chmod 755 "$tmp/$asset"
	about="$("$tmp/$asset" version)" || fail "the downloaded file does not run on this system; nothing was installed"
	mv -f "$tmp/$asset" "$dir/modus$ext" || fail "cannot write $dir/modus$ext"

	say "Installed $about: $dir/modus$ext"
	case ":${PATH:-}:" in
	*":$dir:"*) ;;
	*) say "$dir is not on your PATH. Add it in your shell profile:" && say "  export PATH=\"$dir:\$PATH\"" ;;
	esac
}

# Last line on purpose: a partly downloaded script does nothing.
main
