#!/bin/sh
# Builds dist/chirper, a standalone executable compiled to machine code with Bun's ahead-of-time
# compiler (experimental). The compiler is only in Bun canary builds (1.4.6-canary.1 or later), so
# this downloads a canary for this machine into a temporary folder and leaves the stable Bun alone.
# The executable needs no Bun at runtime: ./dist/chirper migrate --force, ./dist/chirper serve.
#
# Overrides:
#   BUN_AOT=/path/to/bun     use this Bun instead of downloading one (it must support --aot)
#   BUN_AOT_ZIP_URL=<url>    download this zip instead of the `canary` release. GitHub replaces the
#                            canary's assets in place, so only a copy you host stays the same.
#   BUN_AOT_SHA256=<hex>     the zip's SHA-256; the build fails if the download doesn't match
set -eu

cd "$(dirname "$0")/.."

fail() {
  echo "build-aot: $*" >&2
  exit 1
}

# 1. The workspace install, with the stable Bun, as the regular build does.
bun install --frozen-lockfile --production

# 2. A Bun with the compiler.
work=""
cleanup() {
  if [ -n "$work" ]; then rm -rf "$work"; fi
}
trap cleanup EXIT
trap 'exit 130' INT TERM

if [ -n "${BUN_AOT:-}" ]; then
  aot_bun=$BUN_AOT
else
  case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) fail "unsupported OS $(uname -s)" ;;
  esac

  baseline=""
  case "$(uname -m)" in
    aarch64 | arm64) arch=aarch64 ;;
    x86_64 | amd64)
      arch=x64
      # Bun's x64 builds need AVX2; older CPUs take the baseline build.
      if [ "$os" = linux ] && ! grep -qw avx2 /proc/cpuinfo 2>/dev/null; then
        baseline=-baseline
      fi
      ;;
    *) fail "unsupported architecture $(uname -m)" ;;
  esac

  libc=""
  if [ "$os" = linux ] && { [ -f /etc/alpine-release ] || ldd --version 2>&1 | grep -qi musl; }; then
    libc=-musl
  fi

  # As Bun names its release assets: bun-linux-x64-musl-baseline.zip.
  name="bun-$os-$arch$libc$baseline"
  url=${BUN_AOT_ZIP_URL:-https://github.com/oven-sh/bun/releases/download/canary/$name.zip}

  command -v curl >/dev/null || fail "curl is required"
  command -v unzip >/dev/null || fail "unzip is required"

  # Outside the app folder, so the canary (~140 MB) isn't shipped with the release.
  work=$(mktemp -d "${TMPDIR:-/tmp}/bun-aot.XXXXXX")
  echo "build-aot: downloading $url"
  # Timeouts, so a stalled download fails the build instead of hanging it.
  curl -fsSL --retry 3 --connect-timeout 30 --max-time 600 -o "$work/bun.zip" "$url" ||
    fail "download failed: $url"

  if [ -n "${BUN_AOT_SHA256:-}" ]; then
    if command -v sha256sum >/dev/null; then
      actual=$(sha256sum "$work/bun.zip" | awk '{print $1}')
    elif command -v shasum >/dev/null; then
      actual=$(shasum -a 256 "$work/bun.zip" | awk '{print $1}')
    else
      fail "BUN_AOT_SHA256 is set, but neither sha256sum nor shasum is installed"
    fi
    expected=$(printf '%s' "$BUN_AOT_SHA256" | tr 'A-F' 'a-f')
    [ "$actual" = "$expected" ] || fail "SHA-256 mismatch for $url: expected $expected, got $actual"
    echo "build-aot: SHA-256 verified ($actual)"
  fi
  unzip -q "$work/bun.zip" -d "$work" || fail "could not unzip $url"
  aot_bun=$(find "$work" -type f -name bun -perm -u+x | head -n 1)
  [ -n "$aot_bun" ] || fail "no bun executable in $url"
fi

[ -x "$aot_bun" ] || fail "$aot_bun is not executable"
version=$("$aot_bun" --revision) || fail "$aot_bun does not run on this machine"

# A Bun without the compiler ignores AOT and quietly builds a JIT executable; its help lists
# --aot only when it has the compiler. Colour is off for the check: with FORCE_COLOR (set in some
# CI and build environments) the help wraps each flag in escape codes and the match fails.
NO_COLOR=1 FORCE_COLOR=0 "$aot_bun" build --help 2>/dev/null |
  sed 's/\x1b\[[0-9;]*m//g' | grep -Eq '^[[:space:]]+--aot[[:space:]]' ||
  fail "Bun $version ($aot_bun) has no ahead-of-time compiler (needs 1.4.6-canary.1 or later)"

# 3. Compile. NODE_ENV is fixed at build time in an AOT executable. The error page's CSS is a
# text import, so it is embedded; the app reads no other file at runtime.
echo "build-aot: compiling with Bun $version"
rm -rf dist
mkdir -p dist
NODE_ENV=production "$aot_bun" build src/main.ts \
  --compile --aot --target=bun --format=esm --outfile dist/chirper ||
  fail "compile failed (a type error stops an AOT build)"

[ -x dist/chirper ] || fail "dist/chirper was not written"

# 4. Smoke test: an unknown command exits 2 before touching config or the database.
set +e
./dist/chirper --aot-smoke-test >/dev/null 2>&1
status=$?
set -e
[ "$status" -eq 2 ] || fail "dist/chirper does not run (smoke test exit $status, expected 2)"

echo "$version" >dist/aot-bun-version.txt
echo "build-aot: dist/chirper ($(du -h dist/chirper | awk '{print $1}')), Bun $version"
