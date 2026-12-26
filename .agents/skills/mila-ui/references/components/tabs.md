---
packages: ["ui/tabs"]
---

# Tabs (`ui/tabs`)

Horizontal tabbed switcher (`tabs.Tabs`) uses `ui.RoleTabList` and `ui.RoleTab`. It supports line, card, deck, and plucked-string underline variants, overflow paging arrows or uniform compression, tab search popover, close/add intents, attention markers, and drag/keyboard reordering.

## Use / Do Not Use

- Use `tabs.Tabs` for switching local content panes (`Item.Content`) in a finite horizontal strip, with optional `OnClose`, `OnAdd`, and same-strip `OnReorder`.
- Use `ui/segmented` for compact mutually-exclusive option selectors without full tabbed panels, or `x/sidebar` / `x/shell` for multi-pane workspace navigation.
- Do not expect `tabs.Tabs` to mutate `[]tabs.Item`, delete documents, save unsaved drafts, or push browser history; close, add, and reorder callbacks emit intents only.
- By default `Item.Content` builds under a keyed native `Hidden` parent even when inactive, keeping editing state and undo. Set `Options.MountActiveOnly: true` for heavy workspace/editor views so only the selected tab mounts its `Content` (retain drafts in caller-owned signals). Keep `Content` callbacks build-only and side-effect free.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/tabs` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call: `tabs.Tabs(selectedID, items, o)` (`func Tabs[V ui.ListValue[Item]](selectedID *ui.Signal[string], items V, o Options) ui.Element`) with `*ui.Signal[string]`, `ui.ListValue[tabs.Item]`, and `tabs.Options`.
- Variants (`tabs.Variant`): `tabs.Line` (default), `tabs.Card`, `tabs.Deck`, `tabs.Plucked`.
- Overflow & search: `tabs.TabOverflowMode` (`tabs.TabOverflowScroll` default, `tabs.TabOverflowCompress` uniform compression down to 32 DIP), `tabs.TabSearchOptions` (`Label`, `Placeholder`, `ShortcutHint` as `prop.Text`, `RecentlyClosed` as `func() []TabSearchEntry`, static `EnableShortcut`, `OnRestoreClosed`), `tabs.TabSearchEntry` (`ID`, `Label`, `Subtitle`, `Icon`).
- Reactive inputs: `items` accepts `[]tabs.Item`, `func() []tabs.Item`, `*ui.Signal[[]tabs.Item]` (e.g. `ui.NewSignalFunc`), `*ui.Memo[[]tabs.Item]`, or `*ui.Async[[]tabs.Item]` (pass an interface `ui.Reader`'s Get method as getter). `Options.Label` is `prop.Text` (`prop.Str` or `func() string`); structural flags (`Variant`, `Overflow`, `Search`, `Accent`, `MaxTabWidth`, `MountActiveOnly`, `Compact`, `StripInset`, `FillContent`, `Trailing`, `HideAddButton`) are static at mount (use `ui.DynamicOn` to reconfigure, or `ui.Show` inside `Trailing`).
- Forms: `Tabs-01..04` (`tabs-basic`, `tabs-closable`, `tabs-draggable`, `tabs-plucked`: basic `Line` with icon, custom `Accent`, 20-tab overflow/compress + search, and programmatic `Attention` toggles; closable `Card`; draggable `Deck` with `OnReorder`; `Plucked` elastic hover/selection underline).

## State, Identity & Host Ownership

- Give every `Item` a nonempty, unique, stable `ID` (not its label or slice index). Panel mounts are keyed by `Item.ID` and whether `Content` is non-nil; bind reactive signals inside `Content` rather than swapping closures for an existing tab ID.
- Caller owns `selectedID` (`*ui.Signal[string]`; passing `nil` falls back to internal state; wrap in `ui.DynamicOn` or sync through a persistent proxy signal if switching owners) and the `items` source (plus any page draft signals inside `Content`).
- No public `Close()` method exists on `ui/tabs`; drag, overflow, search, and `Plucked` indicator animations settle to zero idle frames and clean up on unmount.
- The host owns accepting or rejecting `OnClose(id)`, creating fresh IDs in `OnAdd()`, reordering `items` in `OnReorder(id, toIndex)`, and closing non-UI resources when a tab is permanently removed.

## Key Contracts & Pitfalls

- `Tabs` preserves the requested ID while waiting for the first async list. If a selection becomes invalid, it checks the previous index clamped to the list, then scans right and left for an enabled page. Content can show that fallback before `Tabs` rechecks the current binding and writes the ID back.
- Supply `Options.OnClose` when setting `Item.Closable: true` (omitting `OnClose` disables close controls); omitting `Options.OnAdd` hides the add button, and `Options.HideAddButton` suppresses it statically. Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to disable the entire component including content, reordering, and add/close controls, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Supply `Options.OnReorder` to enable drag-and-drop (past a 5-DIP threshold) and `Alt+Shift+Left` / `Alt+Shift+Right` keyboard reordering; pressing `Escape`, losing capture, or host rejection glides tabs back without stealing `selectedID`.
- Cap `Options.MaxTabWidth` (defaults to 260 DIP; 200/220 DIP under `TabOverflowCompress`) explicitly for narrow `Deck` strips so adjacent add buttons stay visible; `Item.Attention` shows a status dot and tooltip notice without selecting or focusing the tab.
- Workspace strip modifiers on `tabs.Options`: `Overflow` (`TabOverflowCompress` sheds inactive close buttons `< 110` DIP, labels `< 56` DIP, and active close `< 48` DIP, pinning `+` after the last tab without scrollbars/arrows), `Search` (leading chevron search popover; `Item.Subtitle` disambiguates duplicates in search and tooltips without affecting strip width; `EnableShortcut` binds `Ctrl+Shift+A`/`Cmd+Shift+A`), `OnSelect(id)` (explicit click/arrow/search activation including re-click on active tab; never fires on re-render, programmatic select, or drag-reorder release), `Compact` (36 DIP strip), `StripInset` (symmetric horizontal strip padding on non-`Compact`, non-`Deck` strips while keeping the full-width bottom seam, useful in card-mounted strips), `FillContent`, and `Trailing`. `tabs.Plucked` anchors its resting underline flush on the strip seam with downward swing clearance below.

## Related & Next Hop

- Splits & workbench shells: [split.md](split.md), [shell.md](shell.md)
- Semantic tokens and accent contrast: [theme-and-tokens.md](../theme-and-tokens.md)
