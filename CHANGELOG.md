# Changelog

All notable user-facing changes to Mila UI are recorded here.

## [Unreleased]

### Breaking Changes

- **Gallery form IDs and URLs**: Gallery form codes now match public package and control names, and legacy numeric page indices and entry slugs have been retired. Older `#components/...` Gallery links using retired IDs or numeric indices no longer resolve.

### Added

- **Project-scoped MCP server (`cmd/mila-ui-mcp`)**: Projects depending on Mila UI can now run `go run github.com/mira-lake/mila-ui/cmd/mila-ui-mcp` directly from the project directory without cloning the repository. The server reads component docs, bundled Gallery metadata, and version details from the project's pinned module version (or local `replace`/workspace).
- **AI workbench example**: Added a standalone runnable workbench application (`examples/apps/workbench`) with session drafts, simulated tool calls, and stoppable scripted streaming Markdown replies.
- **Web Gallery startup and static catalog**: Served pre-compressed Brotli Wasm, deferred CJK font loading until needed so startup does not block on it, generated a static `catalog.html` and `llms.txt` directory, and hid section headings that repeat the component title.
- `ui/dropzone`: Added `(*State).Closed()` so hosts can react to permanent disposal and distinguish it from clearing the selection.

### Fixed

- **Crashes, nil callbacks, and tree reconciliation (`ui/filetree`, `ui/theme`, `ui/tabs`)**: Fixed nil-callback panics in `theme.Style`/`theme.Color` and `ui/tabs` recently-closed search submission (also blocking hidden pending results and interrupted tab presses), preserved adopted root theme memo updates, prevented `ui/filetree` from duplicating moved cached nodes on `Replace`, and stopped `CanMove` status updates from re-entering drag hover.
- **Repeated Enter/Space activation (`ui/menu`, `ui/toolbar`, `ui/filter`)**: Prevented holding Enter or Space from repeatedly firing menu items, toolbar items, or filter controls across focus and target changes, kept keyboard focus in the active branch, ended action-menu holds cleanly at capture or session boundaries, and waited for initial async filter conditions before allowing edits. Holding Enter no longer repeats `x/composer` submissions or `ui/dropzone` file actions.
- **Target changes during pointer or keyboard presses**: Revalidated press targets, nil callbacks, and control availability at click or release time so controls whose target moved, changed, or became disabled mid-press no longer fire stale actions across `ui/button`, `ui/breadcrumb`, `ui/checkbox`, `ui/checkboxcard`, `ui/keybindings`, `ui/list`, `ui/stepper`, `ui/toggle`, `ui/undobutton`, `x/sessioncanvas`, and `x/sendbutton`. In `ui/holdbutton`, a competing press, focus loss, or Escape cancels an active hold.
- **Canceling captured presses on collapse (`ui/compare`, `x/shell`, `x/speechbubble`, `x/taskcard`)**: Canceled active pointer capture when side panes, previews, or disclosures collapse or close so hidden child controls cannot trigger on release or after reopening.
- **Local right-to-left (RTL) direction**: Resolved layout, icon mirroring, painting, and text shaping from each mounted component's local direction rather than only the window direction across `ui/commandpalette`, `ui/motion`, `ui/notification` (including countdown bars), `ui/searchresults`, `ui/terrain` (tick labels), `ui/menubar`, `ui/reorderlist`, `ui/toggle`, and `x/*` panels.
- `ui/diffviewer`: Retired hunk actions when pane edit permissions change so read-only panes cannot be modified, suspended hunk controls while floating find or go-to-line panels own input, tracked IME composition independently per pane, and preserved caller-replaced themes across appearance updates.
- `x/composer`: Allowed `KeepVerbatimAction`, `DraftBoxShortcutRows`, and `ShortcutGuide` to resolve labels before window creation without panicking, respected read-only pin controls and live toolbar/attachment/completion targets, and preserved pill projections, verbatim undo history, clipboard text, and draft ownership across edits and remounts. Hidden inline files now block submission, queued drafts survive attachment source changes, and removing a dock reference can be undone.
- `x/filepanel`: Bound unsaved source/preview drafts, IME commits, delayed save echoes, and toolbar actions to the active document load and workspace across tab switches and remounts, and checked queued and automatic saves against the current host write-access policy. Returning to a file before the host refreshes its snapshot now shows the confirmed save.
- `ui/markdowneditor` & `ui/annotation`: Preserved unchanged line endings, active theme canvas colors, and IME composition boundaries during Markdown edits, isolated annotation drafts per reader, and ignored editor find/go-to-line panel actions when no live document is mounted. Markdown source snapshots now include explicit line ending conversions, and late save confirmations cannot mark a replacement document clean.
- **Control gestures and focus (`ui/slideconfirm`, `ui/terrain`, `ui/slider`, `ui/actioncluster`)**: Separated pointer slide gestures from keyboard and accessibility confirmation in `ui/slideconfirm`, enabled reliable keyboard activation on focused `ui/terrain` controls, preserved `ui/slider` drafts on focus alongside host corrections and overlapping range hits, and kept `ui/actioncluster` focus local across async opening and dismissal.
- **Pending data, resets, and CJK sizing (`ui/floatinput`, `ui/tableofcontents`, `ui/card`, `ui/dropzone`)**: Kept `ui/floatinput` layout and paint independent of pending icons, preserved mounted rows and scroll position across `ui/tableofcontents` resets, kept expandable `ui/card` controls usable while descriptions load, and sized `ui/dropzone` prompt notes for CJK font metrics.
- **Text and numeric input**: `ui/editabletext` keeps focused drafts when scrolled out of view, and `ui/floatinput` checks for a disabled editor before revealing a password. In `ui/numberinput`, Shift+Enter validates the draft, decimal fields apply completed IME input and respect host corrections, and refocusing an automatic value field cancels a pending blur commit.
- `ui/colorpicker`: Preserved color drafts across theme changes and refreshed saved swatches on opening and between consecutive saves.
- **Calendar and path selection**: `ui/calendar` date reels follow the reference time zone for empty values and preserve the intended clock time across partial day matches during daylight saving transitions. `ui/pathpicker` resolves dismissed suggestions from the visible text and no longer creates a missing base directory from blank input.
- **Tree selection**: `ui/picker` uses the displayed children for cascading selections in static trees. `ui/treetable` cancels bulk actions if the checked leaves change mid-press and preserves new selections made while leaving batch mode.
- `ui/codeeditor`: Protected shared drafts from incoming file reads during IME composition, kept uncommitted text out of saves, and rechecked write permissions before issuing save requests.
- `ui/markdown`: Task checkboxes now target the correct source line after paragraphs with soft line breaks.
- `x/approval`: Blocked decisions and edits while their restrictions are pending or unavailable, and prevented unfinished IME input from overwriting an explicit answer reset.
- `x/changespanel`: Selecting another line brings an unfinished review draft back into view on its original line. Review jumps now wait for diff layout, and file menus close when their source disappears.
- **Workspace navigation**: `x/sidebar` rejects drops outside the viewport or after the target layout changes. `x/messagenav` respects focus changes made by navigation callbacks, and `x/taskmonitor` restores focus when an action disappears.

## [0.1.0] - 2026-12-28

Initial open-source release targeting Go `1.27.3+` and MyGo `v1.0.0-beta.17`.

- **Component library**: 91 public `ui/*` packages (foundations, atomic controls, navigation and surfaces, composite widgets) and 24 experimental `x/*` AI workbench and domain packages.
- **Interactive Gallery**: Desktop (`cmd/gallery`) and WebAssembly component browser with bilingual `en` / `zh-Hans` catalogs and Light, Dark, and OLED Black appearances.
- **AI agent tooling**: Mila UI Agent Skill (`.agents/skills/mila-ui`) and read-only local MCP server (`cmd/mila-ui-mcp`).
