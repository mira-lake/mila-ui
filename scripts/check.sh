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
  full)
    [[ $# == 1 ]] || exit 2
    exec python3 scripts/verify.py --check-head --full
    ;;
  fast)
    shift
    [[ $# == 0 ]] || exit 2
    mode=fast
    check_go=(go)
    ;;
  enhanced-affected)
    shift
    (( $# >= 1 )) || exit 2
    mode=enhanced-affected
    check_go=(python3 enhancements/mygo-v0.10.0/build.py)
    ;;
  official)
    shift
    [[ $# == 0 ]] || exit 2
    mode=official
    check_go=(go)
    ;;
  enhanced)
    shift
    [[ $# == 0 ]] || exit 2
    mode=enhanced
    check_go=(python3 enhancements/mygo-v0.10.0/build.py)
    ;;
  *) echo 'usage: scripts/check.sh [quick [go test arguments]|pre-push|full|fast|official|enhanced]' >&2; exit 2 ;;
esac
if ! python3 scripts/build_job.py --is-active; then
  exec python3 scripts/build_job.py -- bash scripts/check.sh "$mode" "$@"
fi
export CGO_ENABLED=0
coverage_flags=()
if [[ "${MILA_COVERAGE:-0}" == 1 ]]; then
  coverage_flags=(-coverpkg=./ui/...)
fi
count_flags=()
if [[ -n "${CI:-}" || "${MILA_NO_TEST_CACHE:-0}" == 1 || "${MILA_COVERAGE:-0}" == 1 ]]; then
  count_flags=(-count=1)
fi
if [[ "$mode" == enhanced-affected ]]; then
  "${check_go[@]}" test "${count_flags[@]}" -timeout=20m "${coverage_flags[@]}" "$@"
  check_output="$(mktemp -d "${TMPDIR:-/tmp}/mila-ui-check.XXXXXX")"
  trap 'rm -rf -- "$check_output"' EXIT
  printf '%s\n' 'Temporary native compiler outputs for Mila UI checks; removed on exit.' > "$check_output/README.md"
  "${check_go[@]}" build -o "$check_output/gallery" ./cmd/gallery
  exit 0
fi
if [[ "$mode" == official || "$mode" == fast || "${MILA_SKIP_SHARED_CHECKS:-0}" != 1 ]]; then
  if [[ "$mode" != fast || "${MILA_RUN_SCRIPT_TESTS:-1}" == 1 ]]; then
    python3 -m unittest discover -s scripts -p 'test_*.py'
  fi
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
if [[ "$mode" == official || "$mode" == fast ]]; then
  python3 scripts/generate-agent-guides.py --check
  python3 scripts/generate-skill-index.py --check
  python3 scripts/generate-gallery-examples.py --check
fi
if [[ "$mode" != fast ]]; then
  python3 scripts/check-doc-examples.py "$mode"
fi
"${check_go[@]}" vet ./...
uncached_pkgs=()
cached_pkgs=()
has_gallery=0
packages="$("${check_go[@]}" list ./...)"
while IFS= read -r pkg; do
  case "$pkg" in
    */internal/gallery) has_gallery=1 ;;
    */tests/architecture|*/cmd/mila-ui-mcp) uncached_pkgs+=("$pkg") ;;
    # Full mode also runs tests/markdown and cmd/gallery uncached; fast mode
    # lets Go's content-addressed test cache skip unchanged packages.
    */tests/markdown|*/cmd/gallery)
      if [[ "$mode" == fast ]]; then
        cached_pkgs+=("$pkg")
      else
        uncached_pkgs+=("$pkg")
      fi
      ;;
    '') ;;
    *) cached_pkgs+=("$pkg") ;;
  esac
done <<< "$packages"
if (( ${#uncached_pkgs[@]} )); then
  "${check_go[@]}" test -count=1 -timeout=20m "${coverage_flags[@]}" "${uncached_pkgs[@]}"
fi
if (( ${#cached_pkgs[@]} )); then
  "${check_go[@]}" test "${count_flags[@]}" -timeout=20m "${coverage_flags[@]}" "${cached_pkgs[@]}"
elif (( !has_gallery && !${#uncached_pkgs[@]} )); then
  "${check_go[@]}" test -count=1 -timeout=20m "${coverage_flags[@]}" ./...
fi
if (( has_gallery )) && [[ "$mode" != fast || "${MILA_SKIP_GALLERY_TEST:-0}" != 1 ]]; then
  if [[ "$mode" == fast ]]; then
    "${check_go[@]}" test "${count_flags[@]}" -timeout=20m "${coverage_flags[@]}" -run '^TestCatalog' ./internal/gallery
  else
    "${check_go[@]}" test -count=1 -timeout=20m "${coverage_flags[@]}" -exec "python3 ../../scripts/shard_test_exec.py" ./internal/gallery
  fi
fi
"${check_go[@]}" tool mygo vet .
check_output="$(mktemp -d "${TMPDIR:-/tmp}/mila-ui-check.XXXXXX")"
trap 'rm -rf -- "$check_output"' EXIT
printf '%s\n' 'Temporary native/Wasm compiler outputs for Mila UI checks; removed on exit.' > "$check_output/README.md"
"${check_go[@]}" build -o "$check_output/gallery" ./cmd/gallery
if [[ "$mode" != fast ]]; then
  GOOS=js GOARCH=wasm "${check_go[@]}" build -o "$check_output/gallery.wasm" ./cmd/gallery
  if command -v node >/dev/null; then
    GOMAXPROCS=1 GOOS=js GOARCH=wasm "${check_go[@]}" test -count=1 -exec "$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/gallery
  fi
fi
