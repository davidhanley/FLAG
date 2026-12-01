#!/usr/bin/env bash
# End-to-end: built FLAG binaries print cwd- or MUSE-relative stacks.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

BIN="$(mktemp -d)"
cleanup() {
  rm -rf "$BIN"
  rm -rf testdata/stacktrace/.flag-build testdata/stacktrace/muse-app/.flag-build
}
trap cleanup EXIT

fail() {
  echo "scripts/test-stacktrace.sh: $*" >&2
  exit 1
}

build() {
  go run ./cmd/flag-lang build "$1" -o "$2"
}

run_panic() {
  local bin="$1"
  local out
  set +e
  out="$("$bin" 2>&1)"
  local st=$?
  set -e
  if [[ "$st" -eq 0 ]]; then
    fail "expected panic from $bin, got success:
$out"
  fi
  printf '%s' "$out"
}

assert_has() {
  local out="$1" needle="$2"
  if [[ "$out" != *"$needle"* ]]; then
    fail "missing [$needle] in:
$out"
  fi
}

assert_not() {
  local out="$1" needle="$2"
  if [[ "$out" == *"$needle"* ]]; then
    fail "unexpected [$needle] in:
$out"
  fi
}

assert_flag_only() {
  local out="$1"
  assert_not "$out" "goroutine "
  assert_not "$out" "math/big"
  if [[ "$out" == *$'\t/'* ]]; then
    fail "absolute path in stack:
$out"
  fi
}

echo "stacktrace: cwd-relative paths"
build testdata/stacktrace/divzero.flag "$BIN/divzero"
out="$(run_panic "$BIN/divzero")"
assert_flag_only "$out"
assert_has "$out" $'foo\ttestdata/stacktrace/divzero.flag:1'
assert_has "$out" $'bar\ttestdata/stacktrace/divzero.flag:2'
assert_has "$out" $'main\ttestdata/stacktrace/divzero.flag:3'

echo "stacktrace: MUSE-dir-relative paths"
build testdata/stacktrace/muse-app/crash.flag "$BIN/crash"
out="$(run_panic "$BIN/crash")"
assert_flag_only "$out"
assert_has "$out" $'boom\tcrash.flag:1'
assert_has "$out" $'main\tcrash.flag:2'
assert_not "$out" "testdata/stacktrace/muse-app"

echo "stacktrace tests ok"
