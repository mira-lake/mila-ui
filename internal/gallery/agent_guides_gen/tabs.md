---
packages: ["ui/tabs"]
---

# Tabs (`ui/tabs`)

Horizontal tabbed switcher (`tabs.Tabs`) over MyGo `TabsBase` supporting line, card, deck, and plucked-string underline variants, overflow paging arrows, close/add intents, attention markers, and drag/keyboard reordering.

## Use / Do Not Use

- Use `tabs.Tabs` for switching local content panes (`TabItem.Content`) in a finite horizontal strip, with optional `OnClose`, `OnAdd`, and same-strip `OnReorder`.
- Use `ui/segmented` for compact mutually-exclusive option selectors without full tabbed panels, or `ui/sidebar` / `ui/split` for multi-pane workspace navigation.
- Do not expect `tabs.Tabs` to mutate `[]tabs.TabItem`, delete documents, save unsaved drafts, or push browser history; close, add, and reorder callbacks emit intents only.
- `TabItem.Content` runs each build, including inactive pages under `Hidden` parents keyed by tab ID. Keep builds lightweight and side-effect free. Compare the tab ID with `*selectedID` inside the callback to pause hidden content.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/tabs`.
- Primary call: `tabs.Tabs(c, selectedID, items, o)` with `*string`, `[]tabs.TabItem`, and `tabs.Options`.
- Variants (`tabs.Variant`): `tabs.TabsLine` (default), `tabs.TabsCard`, `tabs.TabsDeck`, `tabs.TabsPlucked`.
- Forms: `Tabs-01..08` (basic line tabs, icons, custom `Accent`, closable `TabsCard`, 20-tab horizontal overflow with paging arrows, programmatic `selectedID` + `Attention` dots, draggable `TabsDeck` with `OnReorder`, `TabsPlucked` elastic hover/selection underline).

## State, Identity & Host Ownership

- Key `tabs.Tabs` with `c.Key(...)` and give every `TabItem` a nonempty, unique, stable `ID` (not its label or slice index).
- Caller owns `*selectedID` (`*string`) and the `[]tabs.TabItem` slice (plus any page drafts inside `Content`).
- No public `Close()` method exists on `ui/tabs`; drag, overflow, and `TabsPlucked` indicator animations settle to zero idle frames and clean up on unmount.
- The host owns accepting or rejecting `OnClose(id)`, creating fresh IDs in `OnAdd()`, reordering `items` in `OnReorder(id, toIndex)`, and closing non-UI resources when a tab is permanently removed.

## Key Contracts & Pitfalls

- `Tabs` keeps a valid enabled selection. Otherwise it checks the previous index (clamped to the current list), then scans right and then left for an enabled page. It writes the resulting ID, or an empty string, to `*selectedID` before building content.
- Supply `Options.OnClose` when setting `TabItem.Closable: true` (omitting `OnClose` disables close controls); omitting `Options.OnAdd` hides the add button.
- Supply `Options.OnReorder` to enable drag-and-drop (past a 5-DIP threshold) and `Alt+Shift+Left` / `Alt+Shift+Right` keyboard reordering; pressing `Escape`, losing capture, or host rejection glides tabs back without stealing `*selectedID`.
- Cap `Options.MaxTabWidth` (defaults to 260 DIP) explicitly for narrow `TabsDeck` strips so adjacent add buttons stay visible; set `Options.Compact` for a 36-DIP desktop pane header strip (zero panel gap, mini close controls, growing panels) and `Options.Trailing` for non-tab actions after `OnAdd`. `TabItem.Attention` shows a status dot and tooltip notice without selecting or focusing the tab.

## Related & Next Hop

- Multi-pane split and workbench layouts: [split.md](split.md)
- Semantic tokens and accent contrast: [theme-and-tokens.md](../theme-and-tokens.md)
