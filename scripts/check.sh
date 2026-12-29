#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export PYTHONDONTWRITEBYTECODE=1
mode=""
skip_visual=0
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
    [[ $# == 1 ]] || exit 2
    mode=fast
    ;;
  official)
    if [[ $# == 2 && "$2" == --no-visual ]]; then
      skip_visual=1
    elif [[ $# != 1 ]]; then
      printf 'Unsupported check arguments for official: %s\n' "${*:2}" >&2
      echo 'usage: scripts/check.sh [quick [go test arguments]|pre-push|full|fast|official [--no-visual]]' >&2
      exit 2
    fi
    mode=official
    ;;
  *)
    printf 'Unsupported check mode: %s\n' "$1" >&2
    echo 'usage: scripts/check.sh [quick [go test arguments]|pre-push|full|fast|official [--no-visual]]' >&2
    exit 2
    ;;
esac
if ! python3 scripts/build_job.py --is-active; then
  exec python3 scripts/build_job.py -- bash scripts/check.sh "$@"
fi
export CGO_ENABLED=0
export GOWORK="$PWD/go.work"
unset MILA_VISUAL_UPDATE
if [[ "$mode" == official ]]; then
  export MILA_STRICT_SKILL="${MILA_STRICT_SKILL:-1}"
fi
coverage_flags=()
if [[ "${MILA_COVERAGE:-0}" == 1 ]]; then
  coverpkg=./ui/...
  if [[ -d x && -n "$(find x -path '*/testdata' -prune -o -type f -name '*.go' -print -quit)" ]]; then
    coverpkg+=,./x/...
  fi
  coverage_flags=(-coverpkg="$coverpkg")
fi
count_flags=()
if [[ -n "${CI:-}" || "${MILA_NO_TEST_CACHE:-0}" == 1 || "${MILA_COVERAGE:-0}" == 1 ]]; then
  count_flags=(-count=1)
fi
if [[ "$mode" == official || "${MILA_RUN_SCRIPT_TESTS:-1}" == 1 ]]; then
  python3 -m unittest discover -s scripts -p 'test_*.py'
fi
python3 scripts/check-locales.py
python3 scripts/check-hygiene.py --strict
go_files=()
while IFS= read -r f; do
  [[ -f "$f" ]] && go_files+=("$f")
done < <(git ls-files --cached --others --exclude-standard -- '*.go')
formatting="$(gofmt -l "${go_files[@]}")"
if [[ -n "$formatting" ]]; then
  printf '%s\n' "$formatting" >&2
  exit 1
fi
python3 scripts/check-sdk.py
python3 scripts/generate-agent-guides.py --check
python3 scripts/generate-skill-index.py --check
python3 scripts/generate-overview.py --check
if [[ "$mode" != fast || "${MILA_SKIP_GALLERY_TEST:-0}" != 1 ]]; then
  python3 scripts/generate-gallery-examples.py --check
fi
if [[ "$mode" == official ]]; then
  python3 scripts/check-doc-examples.py official
fi
python3 scripts/size_gate.py --profile probe
check_output="$(mktemp -d "${TMPDIR:-/tmp}/mila-ui-check.XXXXXX")"
trap 'rm -rf -- "$check_output"' EXIT
printf '%s\n' 'Temporary native/Wasm compiler outputs for Mila UI checks; removed on exit.' > "$check_output/README.md"
python3 scripts/private_tests.py > "$check_output/tests.json"
test_sources="-overlay=$check_output/tests.json"
modules=(. ./cmd/gallery ./internal/gallery ./internal/galleryfont ./tests)
packages_to_check=()
for module in "${modules[@]}"; do
  packages_to_check+=("$module/...")
done
go vet "$test_sources" "${packages_to_check[@]}"
uncached_pkgs=()
cached_pkgs=()
has_gallery=0
has_visual=0
packages="$(go list "${packages_to_check[@]}")"
while IFS= read -r pkg; do
  case "$pkg" in
    */internal/gallery) has_gallery=1 ;;
    */tests/architecture|*/cmd/mila-ui-mcp) uncached_pkgs+=("$pkg") ;;
    # Official mode also runs tests/markdown and cmd/gallery uncached; fast mode
    # lets Go's content-addressed test cache skip unchanged packages.
    */tests/markdown|*/cmd/gallery)
      if [[ "$mode" == fast ]]; then
        cached_pkgs+=("$pkg")
      else
        uncached_pkgs+=("$pkg")
      fi
      ;;
    # Visual regression baselines run only in local official mode
    # (skipped in fast/pre-push and explicit official --no-visual).
    */tests/visual)
      has_visual=1
      if [[ "$mode" != fast && "$skip_visual" != 1 ]]; then
        uncached_pkgs+=("$pkg")
      fi
      ;;
    '') ;;
    *) cached_pkgs+=("$pkg") ;;
  esac
done <<< "$packages"
if (( ${#uncached_pkgs[@]} )); then
  MILA_SKIP_SKILL_INDEX_CHECK=1 go test -count=1 -timeout=20m "${coverage_flags[@]}" "${uncached_pkgs[@]}"
fi
if (( ${#cached_pkgs[@]} )); then
  go test "$test_sources" "${count_flags[@]}" -timeout=20m "${coverage_flags[@]}" "${cached_pkgs[@]}"
elif (( !has_gallery && !has_visual && !${#uncached_pkgs[@]} )); then
  go test "$test_sources" -count=1 -timeout=20m "${coverage_flags[@]}" "${packages_to_check[@]}"
fi
if (( has_gallery )) && [[ "$mode" != fast || "${MILA_SKIP_GALLERY_TEST:-0}" != 1 ]]; then
  if [[ "$mode" == fast ]]; then
    go test "${count_flags[@]}" -timeout=20m "${coverage_flags[@]}" -run '^TestCatalog' ./internal/gallery
  else
    go test -count=1 -timeout=20m "${coverage_flags[@]}" -exec "python3 ../../scripts/shard_test_exec.py" ./internal/gallery
  fi
fi
# MyGo checks ./... relative to a single module directory.
for module in "${modules[@]}"; do
  go tool mygo vet "$module"
done
go build -o "$check_output/gallery" ./cmd/gallery
if [[ "$mode" != fast ]]; then
  python3 scripts/wasm_build.py build -o "$check_output/gallery.wasm" ./cmd/gallery
  python3 scripts/size_gate.py --profile gallery --check-wasm "$check_output/gallery.wasm"
  if command -v node >/dev/null; then
    python3 scripts/wasm_build.py test ./cmd/gallery
  fi
fi
