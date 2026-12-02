#!/usr/bin/env bash
# Tests for scripts/install-lib.sh. Run: bash scripts/test/install_lib_test.sh
set -uo pipefail
cd "$(git rev-parse --show-toplevel)" || exit 1
source scripts/install-lib.sh

fail=0
check() { # check <description> <expected> <actual>
  if [ "$2" = "$3" ]; then
    echo "ok: $1"
  else
    echo "FAIL: $1"
    echo "  expected: [$2]"
    echo "  actual:   [$3]"
    fail=1
  fi
}

# --- normalize_os (pure mapping from uname -s) ---
check "os: Linux"    "linux"   "$(normalize_os Linux)"
check "os: Darwin"   "darwin"  "$(normalize_os Darwin)"
check "os: FreeBSD"  "freebsd" "$(normalize_os FreeBSD)"
check "os: OpenBSD"  "openbsd" "$(normalize_os OpenBSD)"
check "os: NetBSD"   "netbsd"  "$(normalize_os NetBSD)"

# --- normalize_arch (pure mapping from uname -m) ---
check "arch: x86_64"  "amd64" "$(normalize_arch x86_64)"
check "arch: amd64"   "amd64" "$(normalize_arch amd64)"
check "arch: aarch64" "arm64" "$(normalize_arch aarch64)"
check "arch: arm64"   "arm64" "$(normalize_arch arm64)"

# --- asset_name ---
check "asset: freebsd amd64" "tele-freebsd-amd64" "$(asset_name freebsd amd64)"
check "asset: linux arm64"   "tele-linux-arm64"   "$(asset_name linux arm64)"

# --- release_file_url: always a tag, never "latest" ---
check "url: binary of a tag" \
  "https://github.com/sorokin-vladimir/tele/releases/download/v1.9.0/tele-openbsd-amd64" \
  "$(release_file_url v1.9.0 tele-openbsd-amd64)"
check "url: checksums of a tag" \
  "https://github.com/sorokin-vladimir/tele/releases/download/v2.1.5/checksums.txt" \
  "$(release_file_url v2.1.5 checksums.txt)"

# --- tag_from_release_url: where /releases/latest redirects to ---
check "latest: tag from the redirect target" \
  "v2.1.5" \
  "$(tag_from_release_url https://github.com/sorokin-vladimir/tele/releases/tag/v2.1.5)"
check "latest: no redirect to a tag -> fails" \
  "fail" \
  "$(tag_from_release_url https://github.com/sorokin-vladimir/tele/releases 2>/dev/null || echo fail)"
check "latest: empty -> fails" \
  "fail" \
  "$(tag_from_release_url '' 2>/dev/null || echo fail)"

# --- fixtures for the checks below ---
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
printf 'hello\n' > "$work/tele-linux-amd64"
hello_sha=5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03
other_sha=0000000000000000000000000000000000000000000000000000000000000000
printf '%s  %s\n%s  %s\n%s  %s\n' \
  "$other_sha" tele-linux-amd64.sbom.json \
  "$hello_sha" tele-linux-amd64 \
  "$other_sha" tele-linux-arm64 > "$work/checksums.txt"

# --- checksum_for: exact name match only ---
check "checksum: exact name" "$hello_sha" \
  "$(checksum_for "$work/checksums.txt" tele-linux-amd64)"
check "checksum: a prefix of a listed name is not a match" "fail" \
  "$(checksum_for "$work/checksums.txt" tele-linux 2>/dev/null || echo fail)"
check "checksum: missing name fails" "fail" \
  "$(checksum_for "$work/checksums.txt" tele-darwin-arm64 2>/dev/null || echo fail)"

# --- file_sha256: whichever of the four tools the system has ---
# Each tool is checked alone on a PATH that holds only it and awk.
for tool in sha256sum shasum sha256 openssl; do
  real=$(command -v "$tool") || { echo "skip: $tool not installed"; continue; }
  bin="$work/bin-$tool"; mkdir -p "$bin"
  ln -s "$real" "$bin/$tool"
  ln -s "$(command -v awk)" "$bin/awk"
  check "sha256: by $tool alone" "$hello_sha" \
    "$(PATH="$bin" file_sha256 "$work/tele-linux-amd64")"
done
none="$work/bin-none"; mkdir -p "$none"
ln -s "$(command -v awk)" "$none/awk"
check "sha256: no tool at all fails" "fail" \
  "$(PATH="$none" file_sha256 "$work/tele-linux-amd64" 2>/dev/null || echo fail)"

# --- verify_sha256 ---
check "verify sha: match" "ok" \
  "$(verify_sha256 "$work/tele-linux-amd64" "$hello_sha" && echo ok)"
check "verify sha: upper-case expected still matches" "ok" \
  "$(verify_sha256 "$work/tele-linux-amd64" "$(printf %s "$hello_sha" | tr a-f A-F)" && echo ok)"
check "verify sha: mismatch fails" "fail" \
  "$(verify_sha256 "$work/tele-linux-amd64" "$other_sha" 2>/dev/null || echo fail)"

# --- a fake cosign: logs its arguments, exits with $FAKE_COSIGN_EXIT ---
fakebin="$work/fakebin"; mkdir -p "$fakebin"
cat > "$fakebin/cosign" <<'EOF'
#!/bin/sh
printf '%s\n' "$@" > "$FAKE_COSIGN_LOG"
[ "${FAKE_COSIGN_EXIT:-0}" -eq 0 ] || echo "Error: fake cosign says no" >&2
exit "${FAKE_COSIGN_EXIT:-0}"
EOF
chmod +x "$fakebin/cosign"
export FAKE_COSIGN_LOG="$work/cosign.log"

# --- verify_bundle: the README's identity and issuer ---
: > "$work/checksums.txt.sigstore.json"
FAKE_COSIGN_EXIT=0 PATH="$fakebin:$PATH" \
  verify_bundle "$work/checksums.txt" "$work/checksums.txt.sigstore.json" 2>/dev/null
check "bundle: cosign called as the README says" \
  "verify-blob
--bundle
$work/checksums.txt.sigstore.json
--certificate-identity-regexp
^https://github.com/sorokin-vladimir/tele/\.github/workflows/release\.yml@refs/tags/v
--certificate-oidc-issuer
https://token.actions.githubusercontent.com
$work/checksums.txt" \
  "$(cat "$FAKE_COSIGN_LOG")"
check "bundle: cosign refusal fails" "fail" \
  "$(FAKE_COSIGN_EXIT=1 PATH="$fakebin:$PATH" \
    verify_bundle "$work/checksums.txt" "$work/checksums.txt.sigstore.json" 2>/dev/null || echo fail)"
said=$(FAKE_COSIGN_EXIT=1 PATH="$fakebin:$PATH" \
  verify_bundle "$work/checksums.txt" "$work/checksums.txt.sigstore.json" 2>&1)
check "bundle: a refusal shows what cosign said" "yes" \
  "$(printf '%s\n' "$said" | grep -q 'fake cosign says no' && echo yes || echo no)"

# --- verify_download: the whole policy over a downloaded release dir ---
# Prints "ok" on success, "fail" on refusal; the warning goes to stderr.
nocosign="$work/nocosign"; mkdir -p "$nocosign"
for t in awk sha256sum shasum sha256 openssl tr cat; do
  p=$(command -v "$t") && ln -s "$p" "$nocosign/$t"
done
run_vd() { # run_vd <PATH> -> "<ok|fail>|<stderr>"
  local err rc
  err=$( { PATH="$1" verify_download "$work" tele-linux-amd64 >/dev/null; } 2>&1 ); rc=$?
  if [ "$rc" -eq 0 ]; then printf 'ok|%s' "$err"; else printf 'fail|%s' "$err"; fi
}

rm -f "$work/checksums.txt.sigstore.json" "$FAKE_COSIGN_LOG"
r=$(run_vd "$nocosign")
check "download: no cosign -> ok" "ok" "${r%%|*}"
check "download: no cosign -> one warning line" "1" \
  "$(printf '%s\n' "${r#*|}" | grep -c .)"

: > "$work/checksums.txt.sigstore.json"
r=$(FAKE_COSIGN_EXIT=0 run_vd "$fakebin:$nocosign")
check "download: cosign accepts -> ok, silent" "ok|" "$r"

r=$(FAKE_COSIGN_EXIT=1 run_vd "$fakebin:$nocosign")
check "download: cosign refuses -> fail" "fail" "${r%%|*}"

rm -f "$work/checksums.txt.sigstore.json" "$FAKE_COSIGN_LOG"
r=$(FAKE_COSIGN_EXIT=0 run_vd "$fakebin:$nocosign")
check "download: cosign but no bundle -> ok" "ok" "${r%%|*}"
check "download: cosign but no bundle -> one warning line" "1" \
  "$(printf '%s\n' "${r#*|}" | grep -c .)"
check "download: no bundle -> cosign not run" "no" \
  "$([ -e "$FAKE_COSIGN_LOG" ] && echo yes || echo no)"

printf 'tampered\n' > "$work/tele-linux-amd64"
r=$(run_vd "$nocosign")
check "download: tampered binary -> fail" "fail" "${r%%|*}"
printf 'hello\n' > "$work/tele-linux-amd64"

mv "$work/checksums.txt" "$work/checksums.keep"
r=$(run_vd "$nocosign")
check "download: no checksums.txt -> fail" "fail" "${r%%|*}"
mv "$work/checksums.keep" "$work/checksums.txt"

# --- latest_prerelease_tag: picks the newest release with prerelease:true ---
# GitHub returns releases newest-first, tag_name before prerelease per object.
releases_json='[
  {"tag_name": "v1.9.0", "prerelease": false},
  {"tag_name": "v1.9.0-beta.3", "prerelease": true},
  {"tag_name": "v1.9.0-beta.2", "prerelease": true}
]'
check "prerelease: newest beta wins" \
  "v1.9.0-beta.3" "$(latest_prerelease_tag "$releases_json")"

# Newest overall is itself a prerelease.
releases_beta_top='[
  {"tag_name": "v2.0.0-beta.1", "prerelease": true},
  {"tag_name": "v1.9.0", "prerelease": false}
]'
check "prerelease: beta at top" \
  "v2.0.0-beta.1" "$(latest_prerelease_tag "$releases_beta_top")"

# No prereleases at all -> empty string.
releases_stable_only='[
  {"tag_name": "v1.9.0", "prerelease": false},
  {"tag_name": "v1.8.0", "prerelease": false}
]'
check "prerelease: none present" \
  "" "$(latest_prerelease_tag "$releases_stable_only")"

exit "$fail"
