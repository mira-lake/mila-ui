# Settings Primitives

`github.com/mira-lake/mila-ui/ui/settings` provides composable, caller-owned
layout primitives for native MyGo settings surfaces—covering in-page secondary
navigation (`SubNavLayout`), reading-width page headers (`Page`, `PageHeader`),
default-pinned live preview stages with one-click release (`PinnedStage`),
grouped card or borderless flat sections (`Section`, `Scope`), four standard
setting rows (`Row`, `StackedRow`, `DisclosureRow`, `Block`), preference-backed
autosave switches (`AutoSaveSwitch`), and a quiet
per-row and per-section reset pattern.

Application persistence, validation, defaults comparison, and outer shell
navigation remain owned by the caller.

## Complete consumer example

Create one model per window with `NewWorkspaceSettings()` and call
`RenderWorkspaceSettings(m)` from the view. The switch and slider update
their signals immediately. The preview, value label, reset buttons and
modified count read the same signals through option functions.

```go
package example

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

type WorkspaceSettings struct {
	AutoSave *ui.Signal[bool]
	Strength *ui.Signal[float64]
	Open     *ui.Signal[bool]
	Pinned   *ui.Signal[bool]
	Scroll   *ui.ScrollState
}

func NewWorkspaceSettings() *WorkspaceSettings {
	return &WorkspaceSettings{
		AutoSave: ui.NewSignal(true),
		Strength: ui.NewSignal(60.0),
		Open:     ui.NewSignal(false),
		Pinned:   ui.NewSignal(true),
		Scroll:   ui.NewScrollState(),
	}
}

func RenderWorkspaceSettings(m *WorkspaceSettings) {
	autoSaveModified := func() bool { return !m.AutoSave.Get() }
	strengthModified := func() bool { return math.Round(m.Strength.Get()) != 60 }
	strengthLabel := func() string { return fmt.Sprintf("%d%%", int(math.Round(m.Strength.Get()))) }
	modifiedCount := func() int {
		count := 0
		if autoSaveModified() {
			count++
		}
		if strengthModified() {
			count++
		}
		return count
	}

	settings.Page(settings.PageOptions{}, func() {
		settings.PageHeader(settings.PageHeaderOptions{
			Title:       prop.Str("Workspace preferences"),
			Context:     prop.Str("Workspace · Default"),
			Description: prop.Str("Changes apply immediately. Modified rows reveal a quiet inline reset action."),
		})

		settings.PinnedStage(m.Pinned, settings.PinnedStageOptions{
			Title:          prop.Str("Live preview"),
			Status:         strengthLabel,
			Scroll:         m.Scroll,
			ViewportHeight: 480,
		}, func() {
			ui.Text("Preview updates live while scrolling settings below.").Style(s.FontSize(13))
		}, func() {
			settings.Section(settings.SectionOptions{
				Title:         prop.Str("General"),
				ModifiedCount: modifiedCount,
				OnReset: func() {
					m.AutoSave.Set(true)
					m.Strength.Set(60)
				},
			}, func(sc *settings.Scope) {
				sc.Row(settings.RowOptions{
					Title:       prop.Str("Auto save"),
					Description: prop.Str("Apply edits without a separate save button."),
					Modified:    autoSaveModified,
					OnReset:     func() { m.AutoSave.Set(true) },
				}, func() {
					toggle.Switch(m.AutoSave, toggle.SwitchOptions{Label: prop.Str("Auto save")})
				})

				sc.StackedRow(settings.StackedRowOptions{
					Title:    prop.Str("Tint strength"),
					Value:    strengthLabel,
					Modified: strengthModified,
					OnReset:  func() { m.Strength.Set(60) },
				}, func() {
					slider.ElasticSlider(m.Strength, 20, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Tint strength"),
						Step:  5,
						Slim:  true,
					})
				})

				sc.DisclosureRow(m.Open, settings.DisclosureRowOptions{
					Title:   prop.Str("Advanced overrides"),
					Summary: prop.Str("Default"),
				}, func() {
					ui.Text("Optional per-workspace override controls.").Style(s.FontSize(12))
				})
			})
		})
	})
}
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Settings-01` | Settings Sections and Rows | Explore `SurfaceGrouped`, `SurfaceFlat`, all four row primitives (`Row`, `StackedRow`, `DisclosureRow`, `Block`), inline `↩` and section `Reset (N)` actions |
| `Settings-02` | Sticky Settings Preview | Combine `SubNavLayout` (`SubNavAuto`, `SubNavVertical`, `SubNavHorizontal`) with `PinnedStage` (default pinned preview with one-click release into scroll flow) |

See [Appearance](appearance.md) for `Appearance-02` (`appearance.SettingsPanel`) and `ToolCall-07` ([Tool Call](tool-call.md)) for a full domain settings
page built directly on `ui/settings`.

## Package responsibilities

- **Two section surfaces & semantic tone**: `SurfaceGrouped` (default) wraps
  related rows in a rounded container using the theme's card radius
  (`Radius.Card`, 5 DIP by default) with elevated light/dark surface contrast,
  a hairline border, and full-width `1px`
  hairline dividers spanning edge to edge inside the card. `SurfaceFlat` removes
  the outer box, keeps section headers
  flush, and uses full-width hairlines with flush trailing controls so settings
  inside an already-framed sheet, card, or drawer never create card-in-card
  nesting. `SectionOptions.Tone` (`ToneNeutral`, `ToneAccent`, `ToneWarning`,
  `ToneDanger`) provides restrained semantic emphasis for danger zones and
  caution groups without painting gray fills on OLED Black.
- **Nested disclosure rows & inline feedback**: `Nested` provides a compact,
  borderless `*Scope` for `DisclosureRow` bodies and custom `Block` slots so
  multi-row advanced overrides share consistent `1px` hairlines, flush trailing
  controls, and per-row inline resets without duplicating separator boilerplate.
  `RowOptions` and `StackedRowOptions` accept `Badge`/`BadgeTone` for provenance
  or scope metadata (for example workspace overrides or irreversible tags) and
  `Notice`/`NoticeTone` for inline validation errors, restart reminders, and
  status cues. `RowOptions.Leading`, `StackedRowOptions.Leading`,
  `DisclosureRowOptions.Leading`, and `TintRowOptions.Leading` (`func()`)
  optionally render a leading icon or visual beside the row title (nil omits the
  slot); `RowOptions.MinLabelWidth` sets the minimum label column width in DIPs
  (`<= 0` defaults to `190`, or `160` inside `Nested`), and
  `StackedRowOptions.HeaderTrailing` (`func()`) adds trailing controls in the
  stacked row header beside `Value`.
- **Page header context slot**: `PageHeaderOptions.Context` renders static
  entity metadata beside the title; `ContextSlot` mounts an interactive switcher
  (such as an account or profile selector) beside the title while keeping
  trailing `Actions` reserved for page-level actions.
- **Persisted slider previews (`SliderEdit`) & color concentration (`TintRow`)** —
  To commit on release, keep a `settings.SliderEdit` beside each persisted
  `*ui.Signal[float64]` and call `edit.ElasticSlider(value, lo, hi, opts)`.
  Use `edit.Preview(value.Get())` in readout and preview bindings. Derive
  `Modified` and `ModifiedCount` from the committed signal, reset it
  with `Set` (and `edit.ResetDraft()` if discarding an active drag outside a cancel callback), and read it in `OnCommit` for persistence.
  For semantic icon and badge color concentration, pass a `*ui.Signal[theme.Tint]`
  to `sc.TintRow(&edit, tint, opts)`. Set `Global: true` for workspace defaults
  tracking `theme.DefaultTintPercent`. With `Global: false`, component rows
  inherit `tok.DefaultTint` until overridden. Bind previews with
  `edit.PreviewTint(tint.Get())`. Wrap in `theme.WithReducedMotion` to snap
  slider and row motion alongside system reduced motion.
- **Unified modified & reset placement**: Untouched rows emit zero extra icons
  or chrome. Across every row type (`Row`, `StackedRow`, and `DisclosureRow`),
  modified rows paint a flush logical-start `2.5` DIP accent capsule beside the
  row header and place a quiet borderless `RotateCcw` + short reset micro-action
  **immediately beside the row title** on the leading side (keeping trailing
  controls, tabular value pills, and chevrons aligned). Group-level `Reset (N)`
  / `恢复默认 (N)` sits on the trailing edge of the section title line; sections
  with `OnReset != nil` reserve header height even without a title so toggling
  modified state incurs zero vertical shift.
- **Disabled propagation**: Chaining native `.Disabled(...)` on a `Section`, `Row`,
  `StackedRow`, `DisclosureRow`, or `Block` (or an ancestor) natively disables both row chrome
  and embedded control/content subtrees (including already-expanded disclosures).
- **Disclosure safety & Tab order** — `DisclosureRow` uses a `RoleDisclosure` button
  as the primary flow child (first in keyboard Tab order) with a non-nested
  sibling overlay for the title-adjacent reset button (second in Tab order),
  continuously rotating chevron, start-aligned description, and a recessed
  expanded body anchored by a vertical indent guide rail. Resetting never
  toggles expansion. Folded bodies stay mounted, inert and inaccessible, so
  nested editors retain their undo history. Pass a `*ui.Signal[bool]` for
  `expanded` or nil for state local to the mount.
- **In-page secondary navigation (`SubNavLayout`)** — A native tab list provides
  roving single-stop Tab focus, arrow/`Home`/`End` navigation
  skipping disabled items, `Orientation` metadata, and tab-to-panel ARIA
  linkage. Supports `SubNavHorizontal` (open pill-tab strip over a full-width
  baseline divider so narrow wrapped strips stay airy without an enclosing box),
  `SubNavVertical` (full-height hairline rail with leading active accent
  capsule; `SubNavOptions.RailWidth` sets the vertical rail width in DIPs, with
  `<= 0` defaulting to `176`), and container-width `SubNavAuto` (default `720` DIP) inside a single
  container with a matched spring active pill underlay (respecting
  `theme.WithReducedMotion`, system reduced motion, and OLED Black pure-black stroke hierarchy) so crossing the breakpoint
  preserves tab focus and panel state. Give each `SubNavItem` a stable, unique,
  nonempty ID. Pass a `*ui.Signal[string]` for `activeID` or nil for local selection.
  When the focused tab disappears or becomes disabled, focus follows the
  displayed selection. With no enabled tabs, Tab moves on to the next control.
  Setting `ViewportHeight` or `FillHeight` pins the navigation rail or strip
  while the active panel scrolls independently (with optional caller-owned
  `Scroll` state; internal scroll resets to top on tab switch). Set
  `PanelOwnsScroll: true` when the active panel mounts its own bounded scroll
  region (such as `PinnedStage` with `FillHeight: true`) to keep both navigation
  and the inner stage pinned without nested scroll containers. A long rail or
  wrapped strip scrolls separately so the panel remains reachable at narrow
  widths.
- **Pinned preview stage (`PinnedStage`)** — Pass a `*ui.Signal[bool]` for the
  pin preference or nil to request pinning without a toggle. The preview sits
  above a bounded scroll body with aligned edges, 8 DIP of space beneath the
  preview and a fade at the top of the scrolling content. Unpinning moves the
  preview into the scroll flow, resets `Scroll.Y()` to zero and keeps focus on
  the toggle. Unbounded layouts hide the toggle. A tall preview automatically
  scrolls with the body if pinning would leave too little room for content.
  In that layout the toggle shows that the
  preview scrolls and lets the reader cancel automatic pinning. The pin
  preference takes effect again when the viewport has enough space. Pass a
  dedicated caller-owned `ScrollState` per page identity when restoring scroll
  across page transitions; leaving `Scroll` nil allocates a per-mount
  `ScrollState`. `PinnedStageOptions.HeaderExtra` (`func()`) adds custom
  header controls beside the pin toggle, `PinLabel` / `UnpinLabel` (`prop.Text`)
  override the localized toggle labels, and `OnPinChange(pinned bool)` reports
  user pin/unpin toggles.

## Automatic save and preference receipts

`AutoSaveSwitch` (entry 128, `AutoSaveSwitch-01`) composes `toggle.SwitchRow`
with `settings.PreferenceField[bool]` and `status.SaveFeedback`. Initialize a
field once from the real host snapshot, including its original
target/window/scope/source, field ID, `Known`, value and stored value. A field
is owned by exactly that setting and window; create a new field for a different
owner. Never rebind one in-flight.

```go
settings.AutoSaveSwitch(&model.Preference, settings.AutoSaveSwitchOptions{
	Title:       prop.Str(messages.Notifications),
	Description: prop.Str(messages.NotificationsHelp),
	Card:        true,
	OnSave:      host.SavePreference,
	OnCheck:     host.CheckPreference,
})
```

`OnSave` takes `func(settings.PreferenceChange)`. Keep the embedded
`PreferenceRequest`. `OnCheck` takes `func(settings.PreferenceRequest)`. Deliver the
receipt on the original window’s UI thread via `Window.Update` or
`Context.Post`. `PreferenceField` notifies mounted views automatically when
its state updates, including after a late receipt (call `model.Preference.Refresh()`
after direct mutations to exported fields).

```go
model.Preference.Receive(originalRequest, receipt.State, receipt.Detail, receipt.Applied)
```

Close the field when its owner is permanently disposed.

```go
model.Preference.Close()
```

The library dispatches `OnSave` once after an explicit toggle or retry. It never
performs persistence during rendering. Saving locks further toggles, shows
progress on the thumb and keeps the setting text readable. Failed writes retain
the attempted value and the previous stored value, with an outlined retry
button. A retry gets a new request ID. An unknown result locks further writes,
adds a warning edge to a card and shows an outlined check button when `OnCheck`
is available. Check reconciles the original request. Only an accepted
authoritative receipt yields confirmed status. Old-owner, superseded request and
closed-field receipts are rejected; an old version cannot certify a newer draft.
Unloaded values show an unknown message without a fabricated Off switch.
Read-only, disabled and missing save callback prevent writes.

[Implementation](../../ui/settings)
