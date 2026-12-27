# Contributing to Mila UI

Mila UI is an open-source visual and interaction component library for [MyGo](https://github.com/egoist/mygo), released under the [MIT License](LICENSE).

<a id="writing-documentation-and-examples"></a>

## Public documentation

Write public guides, GoDoc, comments and examples from the current implementation. Describe the API, state ownership, observable behavior, constraints and the commands that exercise them. When reviewing a change, open the source or test that establishes each new claim. Link to it where it helps the reader. Use runnable examples with fictional data and repository-relative paths. Check relative links through their heading or explicit anchor.

Keep this repository strictly limited to `mila-ui` code, tests, and documentation grounded directly in the current implementation. Never write any information outside `mila-ui` code itself into the repository — keep discussions, requests, visual or interaction references, inspiration notes, competitor comparisons, research links, review history, and material recalled from earlier sessions strictly in private notes outside the repository. If you link those notes into a checkout, exclude the link in the clone's `info/exclude` file before creating it. The public guides in `docs/` must work in a fresh clone. An external technical reference belongs in a guide only when it documents an API the implementation uses.

**Automated agents must never create, modify, or delete any `licenses/` directory or any license/notice file anywhere in the repository.** All additions or edits to [the third-party inventory](licenses/README.md) and `licenses/` are performed manually by maintainers: identify the upstream, link the file that imports, embeds or adapts its material, and cite the applicable license. Keep links consulted only for appearance or interaction outside the repository.

## Reporting a bug or proposing a design change

Use the [issue tracker](https://github.com/mira-lake/mila-ui/issues) for bugs
and design proposals. For a bug, include the Gallery form code or Go package,
the Mila UI revision, the steps you took, and the expected and observed result.
For a rendering or input problem, include the platform, SDK version, appearance
and window size. A small consumer example or a screenshot can make the
difference visible.

For a design proposal, describe what someone is trying to do and where the
current control gets in the way. Link the closest Gallery form so others can
try the same interaction. Sensitive findings have a
[private reporting procedure](.github/SECURITY.md).

## Choosing and updating a revision

The [Quick Start](README.md#run-the-example) shows how to use a local checkout
or a Git revision. Keep `go.mod` and `go.sum` in your application. When
updating, compare the package GoDoc with the previous revision and run your
application's interaction tests with its chosen SDK. For a renamed or updated
API, explain the replacement and state ownership in GoDoc. Use a `Deprecated:`
paragraph while the old entry point remains available.

The [example compiler](scripts/check-doc-examples.py) builds the README program,
complete programs in the component guides, and standalone apps in `examples/apps` against the checkout.

## Task worktrees

In a shared clone, keep the primary checkout on `main`. Start a new branch
and worktree from the current remote main, even when the primary checkout has
unfinished work:

```sh
python3 scripts/worktree.py start feature/project-panel ../mila-project-panel
```

For a local handoff, read `git show refs/heads/main:CONTRIBUTING.md` before
choosing checks. A fetch updates `origin/main` while existing worktrees keep
their checked-out files. Merge the finished branch into local `main` and run
the affected [quick checks](#pre-merge--stage-review-verification) there.
From the primary checkout, confirm the task tip is reachable from `main` with
`git merge-base --is-ancestor <task-branch> main`. Once the worktree is idle
and all local files worth keeping have been saved, use `git worktree remove`
on its path and `git branch -d` on its branch. A batch can be pushed later.

A comparison can finish with the old commits outside the history of `main`.
In the entry made when the branch was created, record the comparison result
and the destination commits for any fixes carried over. If the comparison
found nothing to carry over, record that outcome. The owner removes the
comparison branch and any associated worktree once its purpose is met.

After a mainline push, run the following command **in the primary checkout**.
It fetches main and fast-forwards a clean checkout. A local commit, an edit
or an unfinished Git operation requires reconciliation before it can advance.

```sh
python3 scripts/worktree.py sync-main
```

For a shared clone, [the pre-commit hook](scripts/git-hooks/pre-commit) also
catches accidental commits directly on local main. To install it in a clone
with the default hook directory and no existing pre-commit hook:

```sh
hook=$(git rev-parse --git-path hooks/pre-commit)
test ! -e "$hook" && install -m 755 scripts/git-hooks/pre-commit "$hook"
```

If the clone already uses hooks, call this check from its existing pre-commit
hook. Git configuration and hooks are local to each clone.

## Finding the implementation

[Public packages](ui) own the Go API. Read the package GoDoc and its matching
[external tests](tests) for behavior. [Gallery registrations](internal/gallery/catalog_entries.go)
identify the forms built from those packages. The [architecture tests](tests/architecture)
define responsibility layers, allowed peer dependencies, public naming and example placement.

## File Placement Rules for New or Refactored Components

- **Public implementation**: Responsibility-named files in `ui/<component>/` with `doc.go` (`package <component>`, lowercase single word or compound noun, no underscores, no Go keywords, no stuttering filename prefixes). Use names such as `button.go`, `editor.go` or `reader.go` according to the implementation's responsibility. Give every exported symbol an English GoDoc comment starting with its name.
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

Before adding or revising UI copy, check `scripts/locale_glossary.json` and run `python3 scripts/check-locales.py`. The checker validates both locale catalogs (`internal/uishared/i18n/locales` and `internal/gallery/locales`) and hardcoded Chinese string literals in non-test Go files under `ui/`, `x/`, `internal/gallery/`, and `internal/showcase/`. Whenever a new awkward translation is corrected, add a rule and its `bad` / `good` example to `scripts/locale_glossary.json` and re-run `python3 scripts/check-locales.py` to sweep the repository.

## Pre-Merge & Stage-Review Verification

Use Go 1.27.3 or later. The repository's `go.work` links the library to the
Gallery, its fonts and the test suites. Keep workspace mode enabled for
checkout commands such as `go build -tags e2e ./cmd/gallery`. Consumers only
need the root module. The MCP server remains in that module and reads a
local checkout.

At the repository root, `go test ./...` covers the root module. To include
the nested modules, run

```sh
go test ./... ./cmd/gallery/... ./internal/gallery/... ./internal/galleryfont/... ./tests/...
```

Run `scripts/check.sh` for a fast native Gallery build. For a changed behavior,
pass the relevant Go tests, for example `scripts/check.sh quick ./tests/button`.
The quick path checks the diff for whitespace errors, builds and vets the root
module with `GOWORK=off`, then runs the requested checks using per-worktree build
scratch with the shared Go build cache. Combine
finished branches locally and exercise the affected behavior on the combined
result.

### Before a GitHub push

Install the project verifier in each publishing clone so a regular `git push`
checks the committed branch or tagged commit being sent. In a clone using
the default hooks directory with a free pre-push slot, run:

```sh
hook=$(git rev-parse --git-path hooks/pre-push)
test ! -e "$hook" && install -m 755 scripts/verify.py "$hook"
```

The installed verifier also supports a fast check across linked worktrees:

```sh
git config --local alias.mila-check '!python3 "$(git rev-parse --path-format=absolute --git-path hooks/pre-push)" --quick'
git mila-check
```

Preserve existing hooks and invoke the verifier with Git's ref updates on stdin
when integrating it with another hook. Refresh the installed copy when the
verifier changes. The Go toolchain should be on `PATH`. A clone with a
dedicated toolchain can set `git config --local mila.goBinary /path/to/bin/go`.

The verifier runs in a fresh checkout of the outgoing commit. It stores logs
and passing receipts under `mila-checks/` in the shared Git directory.

- The default pre-push check (`scripts/check.sh pre-push`) runs the script
  tests (when applicable), locale and hygiene (`--strict`) checks, formatting
  and SDK verification, generated-file checks, Wasm probe size report
  (`size_gate.py --profile probe`; growth beyond a profile's review threshold
  prints a warning for reviewers, while forbidden dependency paths fail), Go
  vet, package tests, Gallery catalog
  tests (when applicable), `go tool mygo vet` for each module, and a native
  Gallery build.
- The full check (`scripts/check.sh full` or `MILA_FULL_VERIFY=1 git push`)
  also runs the documentation examples, visual regression tests, full sharded
  Gallery tests, Gallery Wasm build and Node Wasm tests. Use it for releases
  and SDK upgrades.

A matching full receipt also covers the fast check. A failed check blocks the
push and leaves its log available. To check the current working tree directly,
use `scripts/check.sh official`. Both checks load package-private tests from
`tests/<package>/testdata/private` and `tests/x/<package>/testdata/private`
through `scripts/private_tests.py`. Plain `go test ./...` skips those files.

For an interactive UI change, prefer verifying locally with the native Gallery
(`go build -tags e2e ./cmd/gallery` with native UI automation, or
`go run ./cmd/gallery`), opening the exact `#components/<form-code>` route and
exercising the changed interaction. When a shareable online Web preview is
needed, run `python3 scripts/publish-web.py` for a named task preview or
`python3 scripts/publish-web.py --build-only` for a local Web build, and report
the version you checked.
