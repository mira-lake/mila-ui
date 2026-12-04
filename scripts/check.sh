#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export PYTHONDONTWRITEBYTECODE=1
case "${1:-quick}" in
  quick)
    if (( $# )); then shift; fi
    exec python3 scripts/verify.py --quick "$@"
    ;;
  pre-push)
    [[ $# == 1 ]] || exit 2
    exec python3 scripts/verify.py --check-head
    ;;
  official) check_go=(go) ;;
  enhanced) check_go=(python3 enhancements/mygo-v0.10.0/build.py) ;;
  *) echo 'usage: scripts/check.sh [quick [go test arguments]|pre-push|official|enhanced]' >&2; exit 2 ;;
esac
if ! python3 scripts/build_job.py --is-active; then
  exec python3 scripts/build_job.py -- bash scripts/check.sh "${1:-official}"
fi
export CGO_ENABLED=0
if [[ "$1" == official || "${MILA_SKIP_SHARED_CHECKS:-0}" != 1 ]]; then
  python3 -m unittest discover -s scripts -p 'test_*.py'
  python3 scripts/check-locales.py
  go_files=()
  while IFS= read -r f; do
    [[ -f "$f" ]] && go_files+=("$f")
  done < <(git ls-files --cached --others --exclude-standard -- '*.go' ':!:enhancements/**')
  formatting="$(gofmt -l "${go_files[@]}")"
  if [[ -n "$formatting" ]]; then
    printf '%s\n' "$formatting" >&2
    exit 1
  fi
  python3 scripts/check-sdk.py
fi
if [[ "${1:-official}" == official ]]; then
  python3 scripts/generate-gallery-examples.py --check
fi
python3 scripts/check-doc-examples.py "${1:-official}"
"${check_go[@]}" vet ./...
coverage_flags=()
if [[ "${MILA_COVERAGE:-0}" == 1 ]]; then
  coverage_flags=(-coverpkg=./ui/...)
fi
uncached_pkgs=()
cached_pkgs=()
has_gallery=0
packages="$("${check_go[@]}" list ./...)"
while IFS= read -r pkg; do
  case "$pkg" in
    */internal/gallery) has_gallery=1 ;;
    # The Markdown tests also compile a repository fixture in a child Go process.
    */tests/markdown|*/tests/architecture|*/cmd/mila-ui-mcp|*/cmd/gallery) uncached_pkgs+=("$pkg") ;;
    '') ;;
    *) cached_pkgs+=("$pkg") ;;
  esac
done <<< "$packages"
if (( ${#uncached_pkgs[@]} )); then
  "${check_go[@]}" test -count=1 -timeout=20m "${coverage_flags[@]}" "${uncached_pkgs[@]}"
fi
if (( ${#cached_pkgs[@]} )); then
  count_flags=()
  if [[ -n "${CI:-}" || "${MILA_NO_TEST_CACHE:-0}" == 1 || "${MILA_COVERAGE:-0}" == 1 ]]; then
    count_flags=(-count=1)
  fi
  "${check_go[@]}" test "${count_flags[@]}" -timeout=20m "${coverage_flags[@]}" "${cached_pkgs[@]}"
elif (( !has_gallery && !${#uncached_pkgs[@]} )); then
  "${check_go[@]}" test -count=1 -timeout=20m "${coverage_flags[@]}" ./...
fi
if (( has_gallery )); then
  "${check_go[@]}" test -count=1 -timeout=20m "${coverage_flags[@]}" -exec "python3 ../../scripts/shard_test_exec.py" ./internal/gallery
fi
"${check_go[@]}" tool mygo vet .
check_output="$(mktemp -d "${TMPDIR:-/tmp}/mila-ui-check.XXXXXX")"
trap 'rm -rf -- "$check_output"' EXIT
printf '%s\n' 'Temporary native/Wasm compiler outputs for Mila UI checks; removed on exit.' > "$check_output/README.md"
"${check_go[@]}" build -o "$check_output/gallery" ./cmd/gallery
GOOS=js GOARCH=wasm "${check_go[@]}" build -o "$check_output/gallery.wasm" ./cmd/gallery
if command -v node >/dev/null; then
  GOMAXPROCS=1 GOOS=js GOARCH=wasm "${check_go[@]}" test -count=1 -exec "$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/gallery
fi
