#!/bin/sh
#
# Install tele by auto-detecting OS/arch and downloading the matching binary
# from GitHub Releases. Usage:
#   curl -sL https://raw.githubusercontent.com/sorokin-vladimir/tele/main/scripts/install.sh | sh
#   curl -sL .../install.sh | sh -s -- --beta        # latest prerelease
# Options:
#   --beta            install the latest beta (prerelease) as `tele-beta`
#   --version <tag>   install a specific tag, e.g. v1.9.0 (overrides --beta)
# Env (equivalent to the flags):
#   TELE_CHANNEL   stable | beta   (default: stable)
#   TELE_VERSION   tag to install  (overrides the channel)
#   PREFIX         install dir (default: /usr/local/bin, else ~/.local/bin)
#
# The binary is checked against the release's checksums.txt before it is
# installed, and checksums.txt against its Sigstore signature when cosign is
# installed. POSIX sh: it runs under dash, busybox ash and bash alike.
set -eu

# Resolve the library whether run from a checkout or piped from curl. Piped,
# $0 is the shell's own name, so the library beside it would be whatever
# install-lib.sh sits in the current directory: only a $0 that names this
# script may take the library from beside it.
case "$0" in
  install.sh | */install.sh) here="$(dirname "$0")" ;;
  *) here="" ;;
esac
if [ -n "$here" ] && [ -f "$here/install-lib.sh" ]; then
  # shellcheck source=scripts/install-lib.sh
  . "$here/install-lib.sh"
else
  lib="$(curl -fsSL "https://raw.githubusercontent.com/sorokin-vladimir/tele/main/scripts/install-lib.sh")" || {
    echo "cannot download the installer library" >&2
    exit 1
  }
  eval "$lib"
fi

channel="${TELE_CHANNEL:-stable}"
version="${TELE_VERSION:-}"

while [ $# -gt 0 ]; do
  case "$1" in
    --beta) channel=beta ;;
    --version) shift; version="${1:-}" ;;
    --version=*) version="${1#*=}" ;;
    *) echo "unknown option: $1" >&2; exit 1 ;;
  esac
  shift
done

os="$(detect_os)"
arch="$(detect_arch)"

# Resolve the tag to download and the installed binary name. An explicit
# --version always wins; otherwise the channel decides. Beta installs as a
# distinct `tele-beta` binary so it coexists with a stable `tele`. The latest
# stable is resolved to its tag first, so every file comes from one release.
binname=tele
if [ -n "$version" ]; then
  tag="$version"
elif [ "$channel" = "beta" ]; then
  binname=tele-beta
  json="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases?per_page=30")"
  tag="$(latest_prerelease_tag "$json")"
  [ -n "$tag" ] || { echo "no beta (prerelease) available" >&2; exit 1; }
else
  target="$(curl -fsSIL -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest")" || {
    echo "cannot reach GitHub to find the latest release" >&2
    exit 1
  }
  tag="$(tag_from_release_url "$target")"
fi

asset="$(asset_name "$os" "$arch")"

# Choose an install dir: system-wide if writable, else the per-user fallback.
dest="${PREFIX:-/usr/local/bin}"
if [ ! -d "$dest" ] || [ ! -w "$dest" ]; then
  dest="${HOME}/.local/bin"
  mkdir -p "$dest"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "Downloading $binname ($os/$arch, $tag)..." >&2
curl -fsSL "$(release_file_url "$tag" "$asset")" -o "$tmp/$asset" || {
  echo "cannot download $asset of $tag" >&2
  exit 1
}
# A release without checksums.txt is refused by verify_download.
curl -fsSL "$(release_file_url "$tag" checksums.txt)" -o "$tmp/checksums.txt" 2>/dev/null ||
  rm -f "$tmp/checksums.txt"
# The bundle is fetched only when cosign can use it; old releases have none.
if command -v cosign >/dev/null 2>&1; then
  curl -fsSL "$(release_file_url "$tag" checksums.txt.sigstore.json)" \
    -o "$tmp/checksums.txt.sigstore.json" 2>/dev/null ||
    rm -f "$tmp/checksums.txt.sigstore.json"
fi
verify_download "$tmp" "$asset" || { echo "not installed" >&2; exit 1; }

chmod +x "$tmp/$asset"
mv "$tmp/$asset" "$dest/$binname"

echo "Installed $binname to $dest/$binname" >&2
case ":$PATH:" in
  *":$dest:"*) ;;
  *) echo "Note: $dest is not on your PATH; add it to run '$binname' directly." >&2 ;;
esac
