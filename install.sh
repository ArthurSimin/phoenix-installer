#!/bin/sh
# Installs phoenix-installer to a per-user directory and starts it.
#
#   curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/install.sh | sh -s -- --install
set -eu

base=${PHOENIX_INSTALLER_BASE:-https://github.com/ArthurSimin/phoenix-installer/releases/latest/download}

gui=0
if [ "${1:-}" = "--gui" ]; then
   gui=1
   shift
fi

case "$(uname -s)" in
   Linux) os=linux ;;
   Darwin) os=darwin ;;
   *)
      echo "phoenix-installer: unsupported OS: $(uname -s)" >&2
      exit 1
      ;;
esac

case "$(uname -m)" in
   x86_64 | amd64) arch=amd64 ;;
   arm64 | aarch64) arch=arm64 ;;
   *)
      echo "phoenix-installer: unsupported architecture: $(uname -m)" >&2
      exit 1
      ;;
esac

asset="phoenix-installer-$os-$arch"
if [ "$gui" = 1 ]; then
   asset="phoenix-installer-gui-$os-$arch"
fi
tmp=$(mktemp -d "${TMPDIR:-/tmp}/phoenix-installer.XXXXXX")
trap 'rm -rf "$tmp"' EXIT INT TERM

fetch() {
   if command -v curl >/dev/null 2>&1; then
      curl -fsSL --retry 3 --connect-timeout 20 "$1" -o "$2"
   elif command -v wget >/dev/null 2>&1; then
      wget -qO "$2" "$1"
   else
      echo "phoenix-installer: curl or wget is required" >&2
      exit 1
   fi
}

raw="${PHOENIX_INSTALLER_RAW:-https://raw.githubusercontent.com/ArthurSimin/phoenix-installer/main/bin}"
try_sources() {
   for src in "$base" "$raw"; do
      echo "Downloading $asset..."
      if fetch "$src/$asset" "$tmp/$asset" && fetch "$src/checksums.txt" "$tmp/checksums.txt"; then
         return 0
      fi
      rm -f "$tmp/$asset" "$tmp/checksums.txt"
   done
   return 1
}
if ! try_sources; then
   if [ "$gui" = 1 ]; then
      echo "phoenix-installer: no GUI build available for $os/$arch; using the terminal installer." >&2
      gui=0
      asset="phoenix-installer-$os-$arch"
      try_sources || { echo "phoenix-installer: could not download $asset" >&2; exit 1; }
   else
      echo "phoenix-installer: could not download $asset from $base or $raw" >&2
      exit 1
   fi
fi

expected=$(sed -n "s/^\([a-f0-9]\{64\}\)  $asset$/\1/p" "$tmp/checksums.txt")
if [ -z "$expected" ]; then
   echo "phoenix-installer: checksum for $asset is missing" >&2
   exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
   actual=$(sha256sum "$tmp/$asset" | awk '{print $1}')
else
   actual=$(shasum -a 256 "$tmp/$asset" | awk '{print $1}')
fi
if [ "$actual" != "$expected" ]; then
   echo "phoenix-installer: checksum mismatch for $asset" >&2
   exit 1
fi

dir="${XDG_DATA_HOME:-$HOME/.local/share}/phoenix-installer"
mkdir -p "$dir"
bin="$dir/phoenix-installer"
if [ "$gui" = 1 ]; then
   bin="$dir/phoenix-installer-gui"
fi
cp "$tmp/$asset" "$bin"
chmod 755 "$bin"

if [ "$gui" = 1 ]; then
   exec "$bin" "$@"
fi

case " $* " in
   *" --version "* | *" --help "* | *" --install "* | *" --install-phoenix "* | *" --install-sunbird "* | *" --launch "* | *" --repair "* | *" --uninstall "* | *" --opengl "* | *" --set-opengl "* | *" --unset-opengl "* | *" --no-hw-video "* | *" --disable-hw-video "* | *" --enable-hw-video "* | *" --software-render "* | *" --set-software-render "* | *" --unset-software-render "* | *" --force-x11 "* | *" --set-force-x11 "* | *" --unset-force-x11 "* | *" --faq "* | *" --yes "*)
      exec "$bin" "$@"
      ;;
esac

if [ -t 0 ]; then
   exec "$bin" "$@"
fi
if { exec 3</dev/tty; } 2>/dev/null; then
   exec "$bin" "$@" </dev/tty >/dev/tty 2>&1
fi
echo "phoenix-installer: no terminal available." >&2
echo "Run it directly in a terminal: $bin" >&2
exit 1