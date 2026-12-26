---
packages: ["ui/button"]
---

# Toggle Group (`ui/button`)

Compact bordered strip of independent on/off formatting or filter toggles (`button.ToggleGroup`) where zero, one, or multiple items can stay active simultaneously and adjacent active items merge visually.

## Use / Do Not Use

- Use `button.ToggleGroup` for compact multi-select formatting bars (`Bold`, `Italic`, `Underline`) or search filter strips (`Match Case`, `Whole Word`, `Regex`).
- Use `ui/segmented` for mutually exclusive choices, `button.ToggleButton` for a standalone toggle button, `ui/toggle` for labeled settings switches, and `ui/checkbox` for checklists.
- Each item writes the new value to its writable `*ui.Signal[bool]` and calls `SetChanged()` before invoking `OnChange(id, on)`. Use the callback for side effects without toggling `ToggleItem.On` again.
- Do not pass a nil or read-only `ToggleItem.On` binding if interaction is expected; read-only `ui.Reader[bool]` follows external updates while disabled, and nil renders unchecked and disabled.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/button` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call & types: `button.ToggleGroup(items, o) ui.Element` with `ui.ListValue[button.ToggleItem]` (`[]button.ToggleItem`, `func() []button.ToggleItem`, or `*ui.Signal[[]button.ToggleItem]`) and `button.ToggleGroupOptions` (`Label prop.Text`, `Size`, `IconOnly`, `OnChange`).
- Availability & motion: disable the strip via native `.Disabled(...)` on the returned `ui.Element` or an ancestor, and scope reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Sizing constants: `button.Small` (28-DIP items / 36-DIP strip), `button.Medium` (default, 36-DIP items / 44-DIP strip), `button.Large` (44-DIP items / 52-DIP strip).
- Forms: `ToggleGroup-01..03` (square `IconOnly` formatting strip, intrinsic icon+text filter strip, `Small`/`Medium`/`Large` side-by-side single-Tab-stop groups).

## State, Identity & Host Ownership

- Give each `ToggleItem` a nonempty unique `ID` (repeated IDs are disambiguated internally, so keep each ID and `On` signal paired across reorders).
- Caller owns each `ToggleItem.On` (`ui.Reader[bool]`, typically `*ui.Signal[bool]`) outside the view; rendering, option reordering, and disabling never mutate the signal or alias state by slice index.
- No public `Close()` method exists on `ToggleGroupOptions` or `ToggleItem`; fill and bridge animations settle to zero idle frames and clean up on unmount.
- The host owns applying filter/formatting side effects in `OnChange(id, on)` and persisting item flags.

## Key Contracts & Pitfalls

- `ToggleItem.Label` is required even when `IconOnly: true` (used as both accessible name and tooltip); an `IconOnly` item with a nil `Icon` falls back to its visible `Label` instead of an empty square.
- `Tab` enters the group once (restoring the last focused enabled item, else the first enabled item); `Left`/`Right` (mirrored in RTL) and `Home`/`End` move focus without toggling values or firing `OnChange`, while `Space`, `Enter`, or click toggles the focused item.
- Labels shrink proportionally and show the full text on hover when truncated. Allow room for each minimum hit width and any icons.
- Active adjacent items bridge the 2-DIP gap and square shared inner corners into one continuous tinted shape; joined active items show a bottom focus bar instead of slicing vertical seams.
- Scoped `theme.WithReducedMotion`, `motion.Adopt`, and system reduced motion snap transitions immediately with zero pending frames.

## Related & Next Hop

- Standalone buttons, hold/slide/undo actions in the same package: [button.md](button.md)
- Form and toolbar ergonomics: [patterns-forms.md](../patterns-forms.md)
- Toolbar strip layout: [toolbar.md](toolbar.md)
