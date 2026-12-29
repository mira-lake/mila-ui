# Contributing to Mila UI

Mila UI is an open-source visual and interaction component library for [MyGo](https://github.com/egoist/mygo), released under the [MIT License](LICENSE).

## Pull request workflow

1. Fork the repository and create a branch from `main`.
2. Use Go 1.27.3 or later (see [go.mod](go.mod)). Keep workspace mode enabled (`go.work` links the root library module to `./cmd/gallery`, `./internal/gallery`, `./internal/galleryfont`, and `./tests`). Consumers only need the root module; the MCP server remains in that module and reads a local checkout.
3. Locate the component and its tests under `ui/`, `x/`, and `tests/` (see [Finding the implementation](#finding-the-implementation) and [File Placement Rules for New or Refactored Components](#file-placement-rules-for-new-or-refactored-components)).
4. Update documentation, locale catalogs, and generated assets if your change affects public APIs, Gallery examples, or copy.
5. Run verification for your platform ([Verification before opening a PR](#verification-before-opening-a-pr)).
6. Open a pull request. GitHub Actions automatically runs the fast check suite (`scripts/check.sh fast`) on pull requests and pushes to `main`, and runs the full suite without local visual baselines (`scripts/check.sh official --no-visual`) on version tags (`v*`) and manual dispatches.

## Reporting a bug or proposing a design change

Use the [issue tracker](https://github.com/mira-lake/mila-ui/issues) for bugs
and design proposals. For a bug, include the Gallery form code (for example
`Button-01`) or Go package, the Mila UI revision, the steps you took, and the
expected and observed result. For a rendering or input problem, include the
platform, SDK version, appearance, and window size. A small consumer example or
a screenshot can make the difference visible.

For a design proposal, describe what someone is trying to do and where the
current control gets in the way. Link the closest Gallery form so others can
try the same interaction. Sensitive findings have a
[private reporting procedure](.github/SECURITY.md).

## Finding the implementation

[Public packages](ui) own the Go API. Read the package GoDoc and its matching
[external tests](tests) for behavior. [Gallery registrations](internal/gallery/catalog_entries.go)
identify the forms built from those packages. The [architecture tests](tests/architecture)
define responsibility layers, allowed peer dependencies, public naming, and example placement.

## File Placement Rules for New or Refactored Components

- **Public implementation**: Responsibility-named files in `ui/<component>/` with `doc.go` (`package <component>`, lowercase single word or compound noun, no underscores, no Go keywords, no stuttering filename prefixes). Use names such as `button.go`, `editor.go`, or `reader.go` according to the implementation's responsibility. Give every exported symbol an English GoDoc comment starting with its name.
- **Mirrored black-box tests**: `tests/<component>/<component>_test.go` (`package <component>_test`; zero `*_test.go` inside `ui/`; import the real public component in each mirrored file, never its internal implementation). Pure algorithm regressions belong to their owning internal package.
- **Implementation ownership**: Native rendering and public state/options belong to the component package. Internal numeric kernels have zero UI dependencies; do not put an entire component behind a thin alias facade. Public methods must not return private mutable models, and public aliases must not publish internal state or inherited methods.
- **Gallery consumer**: `internal/gallery/<component>.go`, registered once in `internal/gallery/catalog_entries.go` with an explicit static `Guide` slug, matching preview, and single copyable usage snippet.
- **Engineering docs & consumer Skill guides**: `docs/components/<name>.md` (repository engineering reference docs) and `.agents/skills/mila-ui/references/components/<slug>.md` (portable English consumer Skill guides) serve distinct purposes and coexist permanently. Write both strictly from the current implementation under the [public documentation rules](#public-documentation). Automated agents must never modify `licenses/`; hand any third-party license question to maintainers for manual editing.
- **Generated indexes & embeds**: Synchronize `README.md` and `.agents/skills/mila-ui/SKILL.md`, then run `python3 scripts/generate-agent-guides.py` (embeds component guides into Gallery), `python3 scripts/generate-skill-index.py` (updates `.agents/skills/mila-ui/references/catalog-index.md`), and `python3 scripts/generate-gallery-examples.py` (updates `cmd/mila-ui-mcp/gallery-examples.json`).

## Architecture and Quality Gates

The [architecture test suite](tests/architecture) enforces long-term repository invariants alongside downward-only count ratchets in [ratchet_baseline.json](tests/architecture/ratchet_baseline.json) (packages omitted from a baseline default to a ceiling of `0`):

- **Theme, reactive, and paint boundaries**: Only `ui/theme` reads system contrast/transparency preferences; components consume semantic tokens instead of branching on appearance traits, high-contrast flags, or `AppearanceMode` comparisons, and avoid static-weight color mixing outside `ui/theme` (dynamic variable interpolation is allowed). Draw callbacks (and direct draw helpers called from them) must avoid uncached `ShapeText`/`ShapeRichText*`, `fmt.Sprint*`, and `sort.*` calls. Prefer unified snapshot watchers over manual revision-counter diffing loops, and avoid ad-hoc `ui.Flush`, `DisabledNow` probes, and package-global `atomic` identity counters.
- **Public package triad, snippet checks & GoDoc**: Every standalone public package (`ui/*`, `x/*`) must maintain a mapped docs guide (`docs/components/`), Skill L2 guide (`.agents/skills/mila-ui/references/components/`), and compilable `examples/` package importing it. Non-`package` Go snippets in `docs/components/` and Gallery are validated against live public package types. Exported types, functions, methods, constants, variables, and named exported struct fields require identifier-prefixed GoDoc comments (anonymous embedded types inherit their type-level GoDoc).
- **Internal package hygiene**: Exported symbols in `internal/uikernel/*` and `internal/uishared/*` must be reachable from non-test production code. Test-only helpers under `internal/internaltest` (when present) may only be imported by `*_test.go` files.
- **Test quality**: Reuse shared helpers from `tests/internal/testkit` instead of cloning pixel, contrast, focus-ring, or motion helpers; avoid `time.Sleep`, `time.Since`, `time.Now().Sub`, and wall-clock polling loops; derive `ClickAt` coordinates from layout or accessibility bounds instead of all-literal coordinates; and cover every rendering public package with reachable `tests/internal/testkit` zero-idle-repaints and clean-unmount assertions.

## Localization & UI Terminology

`scripts/locale_glossary.json` is the single source of truth for UI terminology across `zh-Hans` and `en`. It defines:

- **`approved_terms`**: intentionally kept Chinese UI terms (such as `会话`, `额度`, `筛选`, `徽标`, `组件`, `工作台`) so consistent wording is preserved across refactors.
- **`forbidden_zh_patterns`** and **`conditional_zh_rules`**: disallowed over-translations, colloquialisms, and verbose unit expansions, each paired with concrete `bad` / `good` examples that `scripts/test_check_locales.py` self-verifies.
- **`preserved_format_tokens`** and **`required_verbatim_keys`**: exact tokens and labels kept verbatim in both languages.

Before adding or revising UI copy, check `scripts/locale_glossary.json` and run `python3 scripts/check-locales.py`. The checker validates both locale catalogs (`internal/uishared/i18n/locales` and `internal/gallery/locales`) and hardcoded Chinese string literals in non-test Go files under `ui/`, `x/`, `internal/gallery/`, and `internal/uishared/`. Whenever a new awkward translation is corrected, add a rule and its `bad` / `good` example to `scripts/locale_glossary.json` and re-run `python3 scripts/check-locales.py` to sweep the repository.

<a id="writing-documentation-and-examples"></a>

## Public documentation

Write public guides, GoDoc, comments, and examples from the current implementation. Describe the API, state ownership, observable behavior, constraints, and the commands that exercise them. When reviewing a change, open the source or test that establishes each new claim. Link to it where it helps the reader. Use runnable examples with fictional data and repository-relative paths. Check relative links through their heading or explicit anchor.

Keep this repository strictly limited to `mila-ui` code, tests, and documentation grounded directly in the current implementation. Never write any information outside `mila-ui` code itself into the repository — keep discussions, requests, visual or interaction references, inspiration notes, competitor comparisons, research links, review history, and material recalled from earlier sessions strictly in private notes outside the repository. If you link those notes into a checkout, exclude the link in the clone's `info/exclude` file before creating it. The public guides in `docs/` must work in a fresh clone. An external technical reference belongs in a guide only when it documents an API the implementation uses.

**Automated agents must never create, modify, or delete any `licenses/` directory or any license/notice file anywhere in the repository.** All additions or edits to [the third-party inventory](licenses/README.md) and `licenses/` are performed manually by maintainers: identify the upstream, link the file that imports, embeds, or adapts its material, and cite the applicable license. Keep links consulted only for appearance or interaction outside the repository.

<a id="pre-merge--stage-review-verification"></a>

## Verification before opening a PR

At the repository root, `go test ./...` covers the root module. To include
the nested workspace modules (note that `./tests/...` includes the Linux-only
visual pixel baselines under `tests/visual`), run:

```sh
CGO_ENABLED=0 go test ./... ./cmd/gallery/... ./internal/gallery/... ./internal/galleryfont/... ./tests/...
```

### Linux

`scripts/check.sh`, `scripts/verify.py`, and `scripts/build_job.py` are written
for Linux hosts (using POSIX locks and `/proc` job tracking; see
[build-cache.md](docs/contributing/build-cache.md)). Headless text and CJK/emoji
rendering tests on Linux require Pango, Cairo, Fontconfig, CJK fonts, and color
emoji fonts (for example `libpango-1.0-0`, `libpangocairo-1.0-0`, `libcairo2`,
`libfontconfig1`, `fonts-noto-cjk`, and `fonts-noto-color-emoji` on Ubuntu 24.04).

Run `scripts/check.sh` for a fast native Gallery build. For a changed behavior,
pass the relevant Go tests, for example `scripts/check.sh quick ./tests/button`.
The quick path checks the diff for whitespace errors, builds and vets only the
affected root-module package(s) with `GOWORK=off` when specific packages are
given (or `./...` when invoked without arguments), then runs the requested
checks using per-worktree build scratch with the shared Go build cache.

- `scripts/check.sh fast`: runs the same fast suite as pull request CI (script
  tests, locale and strict hygiene checks, `gofmt`, SDK checksum verification,
  generated-file drift checks, Wasm probe size gate, `go vet`, package and
  architecture tests, Gallery catalog tests, `go tool mygo vet`, and a native
  Gallery build).
- `scripts/check.sh official`: runs the full local suite, including doc example
  compilation, local visual regression baselines (`tests/visual`), sharded
  Gallery tests, Gallery Wasm build, and (when `node` is on `PATH`) Node Wasm
  tests. Node is optional locally and required in full GitHub Actions runs.
  Visual baselines in `tests/visual/testdata/` are captured against the Linux
  Ubuntu 24.04 Pango, Cairo, and FreeType stack and are run locally rather than
  on CI (`scripts/check.sh official --no-visual`).

### macOS and Windows

The shell wrappers (`scripts/check.sh`, `scripts/verify.py`, and
`scripts/build_job.py`) target Linux hosts and rely on POSIX/Linux primitives
(`fcntl`, process groups, and `/proc`). MyGo native UI builds in pure Go with
`CGO_ENABLED=0`, so macOS and Windows contributors can run standard Go commands
and pure-Python checks directly from the repository root (note that CI verifies
the full Linux fast suite automatically on pull requests).

On **macOS** (zsh/bash; replace `./tests/button` with the package you changed):

```sh
CGO_ENABLED=0 go test -count=1 ./tests/button ./tests/architecture
CGO_ENABLED=0 go vet ./... ./cmd/gallery/... ./internal/gallery/... ./internal/galleryfont/... ./tests/...
CGO_ENABLED=0 go tool mygo vet .
CGO_ENABLED=0 go build ./cmd/gallery
```

On **Windows** (PowerShell; replace `./tests/button` with the package you changed).
Clone with LF line endings (for example `git clone -c core.autocrlf=false ...` or
`git config --global core.autocrlf input`) so `tests/architecture` can compare
`tests/architecture/testdata/api_snapshot.txt` without CRLF drift:

```powershell
$env:CGO_ENABLED = "0"
go test -count=1 ./tests/button ./tests/architecture
go vet ./... ./cmd/gallery/... ./internal/gallery/... ./internal/galleryfont/... ./tests/...
go tool mygo vet .
go build ./cmd/gallery
```

If Python 3 is installed, the following checks use only the Python standard
library and Git (without `scripts/build_job.py`):

```sh
python3 scripts/check-hygiene.py --strict
python3 scripts/generate-agent-guides.py --check
```

`python3 scripts/check-sdk.py` also runs cross-platform once Go is installed
and the repository's modules have been downloaded (`go mod download`).

Use `CGO_ENABLED=0 go run ./cmd/gallery` (or `go run ./cmd/gallery` after
setting `$env:CGO_ENABLED = "0"` in PowerShell) to inspect interactive changes
in the native Gallery. Plain `go test` skips package-private overlay tests under
`tests/<package>/testdata/private`; GitHub Actions runs those automatically on
Linux when you open a pull request.

## Choosing and updating a revision

The [Quick Start](README.md#run-the-example) shows how to use a local checkout
or a Git revision. Keep `go.mod` and `go.sum` in your application. When
updating, compare the package GoDoc with the previous revision and run your
application's interaction tests with its chosen SDK. For a renamed or updated
API, explain the replacement and state ownership in GoDoc. Use a `Deprecated:`
paragraph while the old entry point remains available.

The [example compiler](scripts/check-doc-examples.py) builds the README program,
complete programs in the component guides, and standalone apps in `examples/apps` against the checkout.

<a id="before-a-github-push"></a>

## Maintainer workflows

Maintainer procedures for linked task worktrees, local pre-commit and pre-push
hook installation, cached verification receipts, and Web preview publishing live
in [docs/contributing/maintaining.md](docs/contributing/maintaining.md).
