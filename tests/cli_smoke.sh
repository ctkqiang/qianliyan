#!/bin/bash
# CLI smoke test: exercises the binary end to end without network access.
# Usage: ./tests/cli_smoke.sh [binary]
# Default: ./build/qianliyan (run `make build` first).

set +e

BIN="${1:-./build/qianliyan}"
export QIANLIYAN_HOME="${QIANLIYAN_HOME:-$(mktemp -d)/qianliyan-home}"
export NO_COLOR=1

if [ ! -x "$BIN" ]; then
  echo "binary not found or not executable: $BIN (run make build)"
  exit 1
fi

failures=0

check() {
  local name="$1"
  local expected="$2"
  shift 2

  local output
  output="$("$@" 2>&1)"

  if printf '%s' "$output" | grep -Fq -e "$expected"; then
    printf '  \033[32m✓\033[0m %s\n' "$name"
  else
    failures=$((failures + 1))
    printf '  \033[31m✗\033[0m %s\n     expected: %s\n     output: %s\n' "$name" "$expected" "$output"
  fi
}

check_fails() {
  local name="$1"
  shift

  local output
  output="$("$@" 2>&1)"
  local status=$?

  if [ "$status" -ne 0 ] && printf '%s' "$output" | grep -Fq -e "error" -e "unknown" -e "needs" -e "unexpected" -e "must"; then
    printf '  \033[32m✓\033[0m %s\n' "$name"
  else
    failures=$((failures + 1))
    printf '  \033[31m✗\033[0m %s (exit %d)\n     output: %s\n' "$name" "$status" "$output"
  fi
}

echo "binary: $BIN"
echo "home:   $QIANLIYAN_HOME"

echo "help and version"
check "bare run prints usage" "Usage" "$BIN"
check "help lists console" "CONSOLE" "$BIN" help
check "help globe prints options" "--once" "$BIN" help globe
check "help install mentions go install" "go install" "$BIN" help install
check "version prints platform" "Platform" "$BIN" version
check "version json is valid shape" '"platform"' "$BIN" version --json
check "global --version works" "Version" "$BIN" --version
check "man lists pages" "MANUAL" "$BIN" man
check "man globe renders" "qianliyan globe" "$BIN" man globe
check "man keys documents abort" "Ctrl-C" "$BIN" man keys
check_fails "unknown help topic fails" "$BIN" help nosuch

echo "console rendering (offline demo)"
check "demo once renders the wordmark" "QIANLIYAN" "$BIN" demo --once --width 100 --height 30 --plain
check "demo once labels synthetic data" "DEMO" "$BIN" demo --once --width 80 --height 24 --plain
check "demo once chooses a shader" "NVG" "$BIN" demo --once --mode nvg --width 100 --height 30 --plain
check "demo once enables all layers" "AIRPORTS" "$BIN" demo --once --all --width 120 --height 40 --plain
check "demo once writes svg" "svg:" "$BIN" demo --once --width 80 --height 24 --svg "$QIANLIYAN_HOME/frame.svg"
check "svg contains background rects" 'height="16.0"' cat "$QIANLIYAN_HOME/frame.svg"
check "globe once works offline" "GLOBE" "$BIN" globe --once --offline --width 80 --height 24 --plain
check_fails "invalid shader rejected" "$BIN" globe --mode bogus
check_fails "invalid layer rejected" "$BIN" globe --layers bogus
check_fails "invalid zoom rejected" "$BIN" globe --zoom 99

echo "data commands (offline/demo)"
check "layers demo lists aircraft" "AIRCRAFT" "$BIN" layers --demo --all
check "layers json includes status" '"status"' "$BIN" layers --demo --json
check "layers offline uses cache or static" "SENSOR CATALOGUE" "$BIN" layers --offline
check "feeds demo reports active" "ACTIVE" "$BIN" feeds --demo
check "feeds json includes latency" '"latency_ms"' "$BIN" feeds --demo --json
check "feeds offline runs" "FEED HEALTH" "$BIN" feeds --offline
check "news demo renders the wire" "WORLD NEWS WIRE" "$BIN" news --demo
check "news demo filters category" "CONFLICT" "$BIN" news --demo --category CONFLICT
check "news json contains items" '"items"' "$BIN" news --demo --json
check "help news renders manual" "RSS/Atom" "$BIN" help news
check "brief demo renders markdown" "# QIANLIYAN" "$BIN" brief --demo
check "brief demo json includes signals" '"signals"' "$BIN" brief --demo --json
check "brief writes to a file" "Brief written" "$BIN" brief --demo --out "$QIANLIYAN_HOME/sitrep.md"
check "watch demo emits signals" "CNF" "$BIN" watch --demo --once --min-severity 3
check "watch json emits jsonl" '"severity"' "$BIN" watch --demo --once --json
check "theme lists shaders" "nvg" "$BIN" theme
check "theme preview renders" "GLOBE" "$BIN" theme nvg --width 80 --height 24 --plain
check_fails "unknown theme rejected" "$BIN" theme bogus

echo "cache"
check "cache status reports entries" "Entries" "$BIN" cache status
check "cache path is absolute" ".qianliyan" "$BIN" cache path
check "cache list is empty or structured" "CACHED LAYERS" "$BIN" cache list
check "cache clear is idempotent" "empty" "$BIN" cache clear
check_fails "unknown cache action rejected" "$BIN" cache explode

echo "argument validation"
check_fails "unknown command rejected" "$BIN" nosuch
check_fails "globe rejects positional args" "$BIN" globe --once extra
check_fails "layers rejects unknown option" "$BIN" layers --bogus
check_fails "brief --out without value rejected" "$BIN" brief --out
check_fails "watch invalid severity rejected" "$BIN" watch --min-severity 9
check_fails "news invalid limit rejected" "$BIN" news --limit 0
check_fails "news invalid source usage rejected" "$BIN" news --limit 5 --source

echo
if [ "$failures" -eq 0 ]; then
  printf '\033[32mALL CHECKS PASSED\033[0m\n'
  exit 0
fi
printf '\033[31m%d CHECK(S) FAILED\033[0m\n' "$failures"
exit 1
