# Component Authoring

These rules apply to every new component, variant, gallery example, and usage guide in `github.com/mira-lake/mila-ui`.

## Ownership & Package Placement

Follow [Architecture & Package Boundaries](../architecture/README.md) and [Design Rationale & Naming Governance](../architecture/design-rationale.md):

- Place public component code in `ui/<component>/` (`package <component>`) with a `doc.go` package comment and 100% exported-symbol GoDoc coverage (`// <SymbolName> ...`).
- Place black-box tests in `tests/<component>/` (`package <component>_test`). Never place `*_test.go` inside `ui/`.
- Register each discoverable form once in `internal/gallery/catalog_entries.go` with a stable code, fixed English name, and explicit static `Guide` slug following [catalog-identities.md](../architecture/catalog-identities.md).
- Maintain bilingual catalogue strings in `internal/gallery/locales/{zh-Hans,en}.json` following [i18n.md](../architecture/i18n.md) and performance/idle invariants following [performance.md](../architecture/performance.md).
- Keep repository engineering docs and consumer Skill guides distinct and permanently coexisting:
  - Write `docs/components/<name>.md` as the engineering reference from the public API and its black-box tests. Describe what the caller supplies and what the user observes. For a keyboard interaction, link the test that exercises the documented key. Apply the [public documentation and third-party notice rules](../../CONTRIBUTING.md#public-documentation) to the guide, GoDoc and examples.
  - Maintain the matching portable English consumer guide at `.agents/skills/mila-ui/references/components/<slug>.md` (served directly by `mila-ui-mcp`'s `get_component_guide` and embedded into Gallery via `internal/gallery/agent_guides_gen/`). After editing component guides, catalog entries, or Gallery snippets, run `python3 scripts/generate-agent-guides.py`, `python3 scripts/generate-skill-index.py`, and `python3 scripts/generate-gallery-examples.py`.

## Authoring Principles

- **Reuse native MyGo primitives**: Delegate focus, keyboard traversal, overlays, text editing, and accessibility roles to MyGo rather than building parallel event engines.
- **Use color by meaning and emphasis**: Follow the [foundation color and state guidance](../components/foundation.md#color-meaning-and-emphasis). Check selected, focused, hovered, busy and disabled combinations in a real task area; sharing an accent does not require giving every control a primary face.
- **Explicit discoverable forms, shared implementation**: Give distinct user-facing forms (icon-only, split button, searchable multi-select, compact vs detailed meter) clear catalogue entries and copyable `ui/<pkg>` Go snippets while sharing one clean underlying implementation.
- When a new component or example follows an existing rule, find and reuse
  its implementation through a working caller. If two entry points could
  drift apart, cover the behavior they should share in a regression test.
  For example, the Button-03 test runs the Go returned by **Copy code** and
  compares the button's appearance with the Gallery preview. [Icon button regression](../../internal/gallery/button_icon_test.go)
- **Separate mounted instances**: Catalogue preview cards, Level-2 module stages, and Level-3 detail pages must each own independent editor/tree/scroll state constructed lazily so switching routes preserves drafts and native undo history.
- **Portable public examples**: Use neutral, synthetic domain fixtures. Never embed private names, internal hostnames, or host-application business logic inside `ui/*` or `internal/gallery`.
- When a control displays the outcome of a platform action, update its feedback when the platform reports the result. For a copy action, check both the clipboard contents and the visible or accessible feedback after a refused write and a successful retry. [Copy actions](../components/button.md#copy-actions-and-expanding-labels)

- Check the [custom-pattern registry](../architecture/custom-patterns.md) before adding bespoke styling or motion. Record shared-pattern candidates and intentional exceptions, and keep the AST budgets current.
- **Reuse shared lifetime & motion contracts**: Follow [Shared Library Maintenance](../architecture/maintenance.md#shared-native-lifetime-primitives-internaluishared) for window-scoped `handlepool` reuse, `mount.Bind` owner retirement, keyed `overlay.Owner` layers, and `o.ReduceMotion || c.Preferences().ReduceMotion` convergence. Clear all gesture-scoped fields in reset paths and delete zero-read state fields promptly.
- **Fix shared-mechanism defects once across the library**: When a defect occurs in a shared primitive (handle lifetime, mount ownership, overlay scoping, reduced motion, dual-track parity), sweep all `ui/*` callers of that same mechanism and migrate every same-root sibling in one pass rather than patching only the reported package and leaving two competing rules behind. Keep genuinely distinct mechanisms separate instead of forcing a fake abstraction, and cover each migrated behavior with dual-SDK regressions that fail against the broken baseline.

## Frame Budget & Retained-Tree Rules

In MyGo (especially single-threaded WebAssembly), every pointer move, smooth wheel tick, and layout transition runs `View -> layout -> paint`. Use the following practices to keep builds bounded. The [Gallery performance tests](../../internal/gallery/performance_lifecycle_test.go) check mounted previews, idle rebuilds and total allocations per warm frame: at most 800 objects in the catalog, 650 in detail after visiting the catalog, and 900 in search.

1. **Window long scrollable collections**: Never mount an unbounded or multi-screen card/row list unconditionally inside `ui.Scroll`. Keep per-frame visible card construction bounded to the active viewport plus overscan (`<= 36` cards in `#components`).
2. **`Hidden(true)` skips layout/paint, NOT `Children` execution**: Never add a new component family unconditionally to `retainsHiddenCatalogPreview`. Only cards that actually received user focus/interaction (`InteractedCatalogCards`, such as active inline editors, open searchable popups, or pinned inspection focus) may stay mounted while offscreen or during detail/module visits; untouched cards and model-bound read-only previews must unmount cleanly.
3. **Avoid per-frame slice/map allocations and repeated `MeasureText` on unchanged state**: Precompute immutable grouping tables once (`sync.Once`) and cache query-filtered slices, generated usage snippets, localized trees, and text-overflow measurements on state structs (releasing them in `Close()`).
4. **Lazy heavy fixtures & zero idle rebuilds**: Large synthetic fixtures (multi-thousand-node trees, 10,000-line buffers, 366-day grids, high-resolution bitmaps) must materialize only when their stage or viewport card actually mounts, and all idle/hidden surfaces must settle to `0` view rebuilds with `!FramePending()`.
