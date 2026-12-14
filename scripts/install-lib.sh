#!/usr/bin/env bash
# Pure, sourceable helpers for scripts/install.sh. No side effects on source.

REPO="sorokin-vladimir/tele"

# normalize_os maps a `uname -s` value to a goreleaser OS token.
normalize_os() { # normalize_os <uname-s>
  case "$1" in
    Linux)   echo linux ;;
    Darwin)  echo darwin ;;
    FreeBSD) echo freebsd ;;
    OpenBSD) echo openbsd ;;
    NetBSD)  echo netbsd ;;
    *) echo "unsupported OS: $1" >&2; return 1 ;;
  esac
}

# normalize_arch maps a `uname -m` value to a goreleaser arch token.
normalize_arch() { # normalize_arch <uname-m>
  case "$1" in
    x86_64|amd64)   echo amd64 ;;
    aarch64|arm64)  echo arm64 ;;
    *) echo "unsupported architecture: $1" >&2; return 1 ;;
  esac
}

# detect_os / detect_arch resolve the running host.
detect_os()   { normalize_os "$(uname -s)"; }
detect_arch() { normalize_arch "$(uname -m)"; }

# asset_name builds the raw-binary asset name published by goreleaser.
asset_name() { # asset_name <os> <arch>
  echo "tele-$1-$2"
}

# release_file_url builds the download URL of one file of a release. The tag
# is always explicit: the binary and its checksums must come from one release,
# and two requests to "latest" can straddle a new release.
release_file_url() { # release_file_url <tag> <file>
  echo "https://github.com/${REPO}/releases/download/$1/$2"
}

# tag_from_release_url takes the URL that /releases/latest redirects to and
# prints its tag. Fails when the URL is not a release page (no release yet).
tag_from_release_url() { # tag_from_release_url <url>
  case "$1" in
    */releases/tag/?*) echo "${1##*/releases/tag/}" ;;
    *) echo "cannot tell the latest release from: ${1:-<empty>}" >&2; return 1 ;;
  esac
}

# checksum_for prints the SHA-256 that checksums.txt lists for a file name.
# The name must match whole: tele-linux is not tele-linux-amd64.
checksum_for() { # checksum_for <checksums.txt> <file>
  awk -v name="$2" '$2 == name { print $1; found = 1; exit } END { exit !found }' "$1" || {
    echo "checksums.txt does not list $2" >&2
    return 1
  }
}

# file_sha256 prints a file's SHA-256 with whichever tool the system has:
# sha256sum (GNU, busybox), shasum (macOS), sha256 (BSD), openssl.
file_sha256() { # file_sha256 <file>
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{ print $1 }'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{ print $1 }'
  elif command -v sha256 >/dev/null 2>&1; then
    sha256 -q "$1"
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 -r "$1" | awk '{ print $1 }'
  else
    echo "no SHA-256 tool found (sha256sum, shasum, sha256 or openssl)" >&2
    return 1
  fi
}

# verify_sha256 fails unless a file's SHA-256 is the expected one.
verify_sha256() { # verify_sha256 <file> <expected>
  local got want
  got="$(file_sha256 "$1")" || return 1
  want="$(printf '%s\n' "$2" | awk '{ print tolower($0) }')"
  if [ -z "$got" ] || [ "$got" != "$want" ]; then
    echo "SHA-256 mismatch for $1: expected $want, got ${got:-nothing}" >&2
    return 1
  fi
}

# verify_bundle checks checksums.txt against its Sigstore bundle: signed by
# the release workflow of this repo on a tag, as the README's command checks.
# On a refusal cosign's own words are shown: a broken cosign and a bad
# signature must not read alike.
verify_bundle() { # verify_bundle <checksums.txt> <bundle>
  local out
  out="$(cosign verify-blob --bundle "$2" \
    --certificate-identity-regexp "^https://github.com/${REPO}/\.github/workflows/release\.yml@refs/tags/v" \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    "$1" 2>&1)" || {
    printf '%s\n' "$out" >&2
    echo "checksums.txt failed its signature check by cosign" >&2
    return 1
  }
}

# verify_download checks a downloaded file in dir against checksums.txt in
# the same dir, and checksums.txt against checksums.txt.sigstore.json when
# cosign is installed. The signature check is skipped with one warning line
# when cosign is missing or the release has no bundle (up to v1.8.1-beta.4);
# a missing checksums.txt or a wrong SHA-256 always fails.
verify_download() { # verify_download <dir> <file>
  local dir="$1" file="$2" sums="$1/checksums.txt" bundle="$1/checksums.txt.sigstore.json" want
  [ -f "$sums" ] || { echo "the release has no checksums.txt; refusing to install" >&2; return 1; }
  if ! command -v cosign >/dev/null 2>&1; then
    echo "warning: cosign not found, checksums.txt is not signature-checked" >&2
  elif [ ! -f "$bundle" ]; then
    echo "warning: the release has no signature bundle, checksums.txt is not signature-checked" >&2
  else
    verify_bundle "$sums" "$bundle" || return 1
  fi
  want="$(checksum_for "$sums" "$file")" || return 1
  verify_sha256 "$dir/$file" "$want"
}

# latest_prerelease_tag extracts the newest prerelease tag from the GitHub
# releases API JSON (passed as an argument or on stdin). The API returns
# releases newest-first and emits "tag_name" before "prerelease" within each
# object, so we remember the last tag seen and print it at the first
# prerelease:true. Prints nothing when there is no prerelease. Avoids a jq/gh
# dependency so the installer stays a self-contained curl | sh.
latest_prerelease_tag() { # latest_prerelease_tag [json]
  local json="${1:-}"
  if [ -z "$json" ]; then json="$(cat)"; fi
  printf '%s\n' "$json" | awk '
    /"tag_name":/ {
      tag = $0
      sub(/.*"tag_name":[[:space:]]*"/, "", tag)
      sub(/".*/, "", tag)
    }
    /"prerelease":[[:space:]]*true/ { print tag; exit }
  '
}
