# Changelog

All notable user-facing changes to Mila UI are recorded here.

## [Unreleased]

## [0.2.1] - 2027-01-01

A maintenance patch release over `v0.2.0` with no Go API or runtime behavior changes.

### Changed

- **README showcase video**: Embedded the 25-second showcase video inline near the top of `README.md` and `README.zh-CN.md`.

### Fixed

- **Gallery manifest version**: Updated `mygo.json` from `0.1.0` to `0.2.1` so release-tag verification (`scripts/check-sdk.py`) matches the tagged version.

## [0.2.0] - 2027-01-01

A major refinement release targeting Go `1.27.3+` and MyGo `v1.0.0-beta.17`. All public Go APIs under `ui/*` and `x/*` remain **100% additive** relative to `v0.1.0` (zero removed or renamed Go symbols), accompanied by the new `x/planreview` package, a zero-clone project-scoped MCP server, a runnable offline AI workbench example, unified Gallery form codes, and library-wide interaction, layout, and accessibility polish across Light, Dark, and Pure Black OLED appearances.

### Highlights

- **Markdown Plan Review (`x/planreview`)**: Added an experimental plan review card (`Card`) and side panel (`Panel`, `PlanReview-01`) supporting inline edits, quoted comments, stale-source markers, and version-bound decisions (`State.Restore`).
- **Zero-clone project-scoped MCP (`cmd/mila-ui-mcp`)**: Projects depending on Mila UI can run `go run github.com/mira-lake/mila-ui/cmd/mila-ui-mcp` directly from their project directory without cloning the repository, automatically serving docs, APIs, and Gallery examples from the pinned module, `replace`, `go.work`, or `-modfile`.
- **Runnable AI Workbench example (`examples/apps/workbench`)**: Added a standalone desktop workbench application featuring session drafts, scripted streaming replies, tool calls, and cancellation without API keys.
- **Faster Web Gallery and static catalog**: Served pre-compressed Brotli Wasm, deferred CJK font loading until needed, and generated static `catalog.html` and `llms.txt` directories.
- **Docked toolbars, conventional keyboard confirmation, and readable highlights**: Docked find/replace bars in `ui/codeeditor` and rich formatting toolbars in `ui/markdowneditor` below their headers so line 1 stays unobstructed; restored standard focused `Enter` confirmation in `x/approval` with cross-request focus isolation; softened default search-match highlights in `ui/codeblock` and `ui/codeeditor` for comment legibility across all three appearances; widened native split handles to 9 DIPs in `Split-01`–`Split-05`.
- **AI Workbench and reliability hardening**: Extensive focus, gesture, undo/archive, IME, and contrast improvements across `x/composer`, `x/filepanel`, `x/changespanel`, `x/sidebar`, `x/working`, `x/toolcall`, `x/threadpanel`, `ui/menu`, and `ui/undobutton`.

### Breaking Changes

- **Gallery form IDs and URLs**: Gallery form codes now match public package and control names (`#components/<FormCode>`), retiring legacy numeric page indices and entry slugs. Older Gallery links using retired IDs or numeric indices no longer resolve.
- **Focused `Enter` behavior in `x/approval`**: Focused decision buttons and action menu items now activate on plain `Enter` without calling `Options.OnConfirmKey` (which continues to control modified `Enter` shortcuts). Cards still never auto-focus decision buttons on mount, remount, or `ui.DynamicOn` request switches, and `Space`, `Escape`, key repeats, and active IME composition never confirm.

### Added

#### New Packages, Examples, and Tooling
- **`x/planreview`**: Experimental Markdown plan review package with `Card`, `Panel`, `State`, `Plan`, `Decision`, `Choice`, `Comment`, `Edit`, `Phase`, `Action`, and `(*State).Restore`, plus `examples/planreview` and Gallery form `PlanReview-01`.
- **`cmd/mila-ui-mcp`**: Project-scoped module resolution so consumer projects can launch the read-only stdio MCP server via `go run github.com/mira-lake/mila-ui/cmd/mila-ui-mcp` with no local clone.
- **`examples/apps/workbench`**: Standalone offline AI workbench desktop example with session drafts, scripted streaming Markdown, tool calls, and cancellation.
- **Web Gallery**: Pre-compressed Brotli Wasm delivery, on-demand CJK font loading, and static `catalog.html` / `llms.txt` catalogs.

#### Public API Additions (`ui/*`)
- `ui/dropzone`: Added `(*State).Closed()` to distinguish permanent disposal from clearing the selection.
- `ui/list`: Added `Options.ActivateOnClick` for explicit single-click row activation.
- `ui/searchresults`: Added `(*State).FocusResults()` to move keyboard focus to the selected match (or back to the query field when empty, loading, or edited).
- `ui/segmented`: Added `Options.Recessed` for recessed segmented tracks.
- `ui/theme`: Added shared surface and ink helpers `(*Tokens).FieldSurface()`, `(*Tokens).ReadingLink()`, `(*Tokens).RunningFrameStyle()`, `(*Tokens).SegmentedRecess()`, and `(Tokens).MenuRowSurface()`.

#### Public API Additions (`x/*`)
- `x/approval`: Added `Action.Menu` (`MenuItem`) for split-button secondary decisions and `Options.Scope` for explicit decision scope descriptions beside footer actions.
- `x/changespanel`: Added `Options.OnEditNote` for editing saved review notes in place, plus `ReviewNote.Revision` and `ReviewNote.Snippet` to retain original file revision and source excerpts.
- `x/composer`: Added `Options.SendLabel`, `Options.SendHint`, and `OrchestrationOptions.SteerDisabledReason`.
- `x/goal`: Added `Blocked` status (`Status = 5`) to distinguish blocked goals from deliberate pauses.
- `x/sendbutton`: Added `Labels.SendTooltip`.
- `x/sidebar`: Added `WorkspaceTreeOptions.Filter` (`*WorkspaceFilterState`).
- `x/todo`: Added `Options.HideWhenEmpty` to collapse empty plan triggers independently of host visibility.

### Changed

#### Editors, Code, and Split Layouts
- **`ui/markdowneditor`**: Docked the rich-text formatting toolbar directly beneath the editor header as a full-width strip (replacing the floating pill over line 1) with single-frame short-height sizing; `State.Undo()` and `State.Redo()` emit `Options.OnChange` once per successful step while mounted; unmounted source edits stay silent on remount.
- **`ui/codeeditor` and `ui/codeblock`**: Docked Find and Replace bars above code so matches stay visible and pointer targets stay stationary; softened generated `CurrentMatch` and `Match` highlight washes so comments and plain code remain legible across Light, Dark, and Pure Black OLED without overriding explicit caller themes.
- **`ui/markdown`**: Allowed programmatic focus on the reading area without adding a Tab stop when Find is enabled with `ReaderOptions.Streaming`.
- **`Split-01`–`Split-05` (`examples/split` and Gallery)**: Widened native `ui.Split` invisible drag handles to 9 DIPs via `.Handle(9)` while keeping the centered 1-DIP divider unchanged.

#### AI Workbench Controls
- **`x/composer`**: Rendered send hints above Send without shifting toolbar controls; displayed explicit paused-queue delivery semantics (`Queue (paused)`) aligned cleanly inside the card bounds; gave the queue overview popover an independently scrollable list with a sticky action footer and scrollbar clearance; lifted low-quota (`<= 15%`) focused perimeter tracks for legibility and surfaced a `0%` toolbar indicator when quota is exhausted; kept `Plan` focus outlines and pinned Plan pills consistently tinted green.
- **`x/working`**: Animated status bar entries, collapsed trailing separators smoothly with the last trailing control, and floated round action labels so readings and click targets stay fixed.
- **`x/filepanel`**: Kept `HasUnsavedChanges` accurate during in-flight writes, reported restored text via `OnDraftChange` on undo during save, sent `nil` to release clean drafts across tab switches or closes, and retained unsaved drafts against external revisions carrying the same draft until saved, undone, or superseded.
- **`x/approval`**: Enabled plain `Enter` on focused actions and menu items, and normalized empty JSON arrays or `null` passed to `State.SetAnswer` for multi-select questions to `""`.
- **`ui/undobutton` and `x/sidebar`**: Kept undo countdowns active until explicit re-activation or reset, kept `ui/undobutton.State` comparable with explicit host settlement hoisting, and bound sidebar archive receipts to the active session attempt so retries survive search filtering and closed views clean up cleanly.

#### Inputs, Navigation, and Surfaces
- **`ui/dropzone`**: Excluded canceled work and attachments belonging to another composer draft from `State.PendingAsync()`.
- **`ui/filetree`**: Reflected pending `SetSelected` and `Reveal` requests in `State.Selection()` immediately before redraw.
- **`ui/keybindings` and `ui/commandpalette`**: Unified empty/global scope semantics in `AddScopeSignal` and only fired `OnScopeChange` on explicit fallback selection.
- **`ui/settings`**: Marked confirmed values dirty on `PreferenceField.Refresh()` while leaving unchanged confirmed secret fields confirmed.
- **`ui/treetable` and `ui/tableofcontents`**: Preserved leaf check states across disable/re-enable cycles in `ReplaceRows` and `ReceiveChildren`, and retained active heading scroll positions across `State.Reset()`.
- **`ui/calendar` and `ui/filter`**: Switched month headers in place in calendar pickers and enabled editing existing filter conditions directly from their chip menus.

### Fixed

#### Focus, Keyboard, and Input Safeguards
- **`x/approval` anti-blind-approval**: Prevented `ui.DynamicOn` request switches from inheriting decision-button focus by child position onto replacement approval cards, preserved assistive Press activation without weakening pointer-release guards, blocked actions while async restrictions are pending or unavailable, and prevented active IME text from overwriting explicit answer resets.
- **Repeated activation and stale targets**: Prevented holding `Enter` or `Space` from firing repeatedly across focus or target changes in `ui/menu`, `ui/toolbar`, `ui/filter`, `ui/dropzone`, and `x/composer`; stopped repeated Backspace at the draft/tag boundary in `ui/taginput`; revalidated press targets, nil callbacks, and disabled states at click/release across `ui/button`, `ui/breadcrumb`, `ui/checkbox`, `ui/checkboxcard`, `ui/enveditor`, `ui/holdbutton`, `ui/keybindings`, `ui/list`, `ui/stepper`, `ui/toggle`, `ui/undobutton`, `x/sendbutton`, `x/sessioncanvas`, and `x/taskcard`.
- **Keyboard focus recovery**: Restored predictable focus after resets, dismissals, and disappearing controls across `ui/calendar`, `ui/commandpalette`, `ui/input`, `ui/keybindings`, `ui/markdowneditor`, `ui/picker`, `ui/searchresults`, `ui/settings`, `ui/surface`, `ui/treetable`, `x/messagenav`, `x/sidebar`, `x/taskmonitor`, `x/threadpanel`, and `x/toolcall`.
- **Clipped focus rings and scroll accumulation**: Kept window-caption and diff-stats focus rings inside clipped containers and accumulated rapid keyboard scroll steps cleanly before the next frame.

#### Editors, Markdown, and Diff Views
- **`ui/markdowneditor` and `ui/markdown`**: Preserved mixed LF/CRLF line endings across shifted paragraphs, routed rich edits to `x/filepanel` before tab or read-only switches without duplicating IME commits, fixed task checkbox line targeting after soft breaks, kept link-popover dismissal returning focus cleanly, and honored `State.Native.WrapCode` on mount and remount.
- **`ui/codeeditor` and `ui/diffviewer`**: Protected unsaved edits during IME composition from incoming buffer reads, blocked `BeginSave` during composition or revoked write access, preserved scroll positions and selection across Find/Replace and remounts, canceled stale hunk actions on permission or comparison changes, and remeasured wrapped diff columns accurately.
- **`ui/annotation` and `x/changespanel`**: Kept draft review notes visible and focused across revision refreshes and narrow layouts, revealed note targets in wrapped diffs, counted only visible files in review progress, and prevented second clicks on shifted markers from deleting comments.

#### AI Composer and Workbench Panels
- **`x/composer` queue orchestration and attachments**: Intercepted `Escape` inside the queue overview popover without stopping active generation, updated overview checkboxes in place without dropping keyboard focus, reserved scrollbar space clear of row remove buttons, moved focus to the editor end only when checkout succeeds, paged attachment docks by complete items without blank reverse-scroll gaps, prevented display non-breaking spaces from leaking into canonical text across batched edits, cleared pending-delete styling on `Ctrl+Z` image undo, split draft-slot shortcut keycaps cleanly, and preserved references/verbatim undo across remounts and slot switches.
- **`x/filepanel`**: Kept drafts, undo history, IME commits, and save confirmations bound to their active document and workspace; reconciled conflicting revisions and queued manual saves across tab switches and remounts.
- **`x/sessioncanvas`, `x/inlineedit`, `x/threadpanel`, and `x/sidebar`**: Prevented streaming replies from pulling active drag selections, kept inline edit actions visible during long selections, synchronized overview file selections without extra callbacks, and fixed sidebar drop targeting and filter-clear focus.

#### Menus, Popovers, Dragging, and Layout
- **`ui/menu` and `ui/menubar`**: Kept popup drags local to the opening menu while preserving page input, scoped menu bar drops to the original press, kept fixed headers outside scroll viewports, closed only one nested level on held `Escape`, and prevented submenu search from stealing focus from dialogs.
- **Popovers, dragging, and controls**: Canceled active pointer captures when panes or disclosures collapse (`ui/compare`, `x/shell`, `x/speechbubble`, `x/taskcard`), fixed horizontal wheel scrolling on overflowing `ui/tabs`, kept `ui/slider` and `ui/reorderlist` drags stable under moving geometry, fixed dense bar visibility in `ui/chart`, kept `ui/statusbar` tooltips tracking moving bars, fixed `ui/colorpicker` swatch refreshes, fixed `ui/calendar` reverse range previews and time-zone reels, fixed `ui/pathpicker` Escape-then-Enter confirmation, and fixed `ui/numberinput`/`ui/codeinput`/`ui/floatinput`/`ui/editabletext` IME and validation edge cases.

#### RTL, Contrast, Stability, and MCP
- **Local RTL direction**: Resolved layout, icon mirroring, painting, and text shaping from local component direction across `ui/commandpalette`, `ui/menubar`, `ui/motion`, `ui/notification`, `ui/reorderlist`, `ui/searchresults`, `ui/terrain`, `ui/toggle`, and `x/*` panels.
- **Crashes and nil safety**: Fixed nil-callback panics in `ui/theme` and `ui/tabs`, preserved adopted root theme updates, prevented `ui/filetree` node duplication on `Replace`, and allowed `x/composer` label helpers to run before window creation.
- **MCP search (`cmd/mila-ui-mcp`)**: Improved package-query ranking, prioritized copyable usage snippets, and resolved controls mounted via local render helpers.

## [0.1.0] - 2026-12-28

Initial open-source release targeting Go `1.27.3+` and MyGo `v1.0.0-beta.17`.

- **Component library**: 91 public `ui/*` packages (foundations, atomic controls, navigation and surfaces, composite widgets) and 24 experimental `x/*` AI workbench and domain packages.
- **Interactive Gallery**: Desktop (`cmd/gallery`) and WebAssembly component browser with bilingual `en` / `zh-Hans` catalogs and Light, Dark, and OLED Black appearances.
- **AI agent tooling**: Mila UI Agent Skill (`.agents/skills/mila-ui`) and read-only local MCP server (`cmd/mila-ui-mcp`).
