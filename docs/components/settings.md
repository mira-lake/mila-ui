# Settings Primitives

`github.com/mira-lake/mila-ui/ui/settings` provides composable, caller-owned
layout primitives for native MyGo settings surfaces—covering in-page secondary
navigation (`SubNavLayout`), reading-width page headers (`Page`, `PageHeader`),
default-pinned live preview stages with one-click release (`PinnedStage`),
grouped card or borderless flat sections (`Section`, `Scope`), four standard
setting rows (`Row`, `StackedRow`, `DisclosureRow`, `Block`), and a quiet
per-row and per-section reset pattern.

Application persistence, validation, defaults comparison, and outer shell
navigation remain owned by the caller.

## Complete consumer example

```go
package example

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

type WorkspaceSettings struct {
	AutoSave bool
	Strength float64
	Open     bool
	Pinned   bool
	Scroll   ui.ScrollState
}

func RenderWorkspaceSettings(c *ui.Context, m *WorkspaceSettings) {
	modified := 0
	if !m.AutoSave {
		modified++
	}
	if math.Round(m.Strength) != 60 {
		modified++
	}

	settings.Page(c, settings.PageOptions{}, func() {
		settings.PageHeader(c.Key("head"), settings.PageHeaderOptions{
			Title:       "Workspace preferences",
			Context:     "Workspace · Default",
			Description: "Changes apply immediately; modified rows reveal a quiet inline reset action.",
		})

		settings.PinnedStage(c.Key("stage"), &m.Pinned, settings.PinnedStageOptions{
			Title:          "Live preview",
			Status:         fmt.Sprintf("%d%%", int(math.Round(m.Strength))),
			Scroll:         &m.Scroll,
			ViewportHeight: 480,
		}, func() {
			ui.Text(c, "Preview updates live while scrolling settings below.").FontSize(13)
		}, func() {
			settings.Section(c.Key("general"), settings.SectionOptions{
				Title:         "General",
				ModifiedCount: modified,
				OnReset: func() {
					m.AutoSave = true
					m.Strength = 60
				},
			}, func(s *settings.Scope) {
				s.Row(c.Key("auto-save"), settings.RowOptions{
					Title:       "Auto save",
					Description: "Apply edits without a separate save button.",
					Modified:    !m.AutoSave,
					OnReset:     func() { m.AutoSave = true },
				}, func() {
					toggle.Switch(c.Key("sw"), &m.AutoSave, toggle.SwitchOptions{Label: "Auto save"})
				})

				s.StackedRow(c.Key("strength"), settings.StackedRowOptions{
					Title:    "Tint strength",
					Value:    fmt.Sprintf("%d%%", int(math.Round(m.Strength))),
					Modified: math.Round(m.Strength) != 60,
					OnReset:  func() { m.Strength = 60 },
				}, func() {
					slider.ElasticSlider(c.Key("sl"), &m.Strength, 20, 100, slider.ElasticSliderOptions{
						Label: "Tint strength",
						Step:  5,
						Slim:  true,
					})
				})

				s.DisclosureRow(c.Key("advanced"), &m.Open, settings.DisclosureRowOptions{
					Title:   "Advanced overrides",
					Summary: "Default",
				}, func() {
					ui.Text(c, "Optional per-workspace override controls.").FontSize(12)
				})
			})
		})
	})
}
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Settings-01` | Settings Sections and Rows | Compare `SurfaceGrouped` vs `SurfaceFlat`, all four row primitives (`Row`, `StackedRow`, `DisclosureRow`, `Block`), and quiet inline `↩` / section `Reset (N)` affordances |
| `Settings-02` | Settings Sub-Navigation and Pinned Preview | Combine `SubNavLayout` (`SubNavAuto`, `SubNavVertical`, `SubNavHorizontal`) with `PinnedStage` (default pinned preview with one-click release into scroll flow) |
| `Settings-03` | Appearance & Display Settings | Unified three-section workspace settings page covering theme/color/shape, whole-window zoom, conversation reading width, three-track typography, and motion/hover rhythm with a pinnable collapsible live sandbox |

See also `ToolCall-07` ([Tool Call](tool-call.md)) for a full domain settings
page built directly on `ui/settings`.

## Package responsibilities

- **Two section surfaces & semantic tone**: `SurfaceGrouped` (default) wraps
  related rows in a rounded 5-DIP (`ApplyPanel`, `theme.TokensOf(c).Radius.Card`) container with
  elevated light/dark surface contrast, hairline border, and full-width `1px`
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
  status cues.
- **Page header context slot**: `PageHeaderOptions.Context` renders static
  entity metadata beside the title; `ContextSlot` mounts an interactive switcher
  (such as an account or profile selector) beside the title while keeping
  trailing `Actions` reserved for page-level actions.
- **Persisted slider previews (`SliderEdit`) & color concentration (`TintRow`)**: Keep a `settings.SliderEdit`
  beside a persisted `float64` setting and render the control through
  `edit.ElasticSlider(...)`. Use `edit.Preview(committed)` for live readouts
  and immediate visual previews while deriving `Modified`, `ModifiedCount`,
  reset actions, and persistence from the committed value updated on release.
  For semantic icon and badge color concentration, bind `sc.TintRow` directly
  to a host `*theme.Tint` (`Global: true` for workspace-wide defaults tracking
  `theme.DefaultTintPercent`, or `Global: false` for component-level rows that
  inherit `tok.DefaultTint` until overridden and preview live via `edit.PreviewTint`).
- **Unified modified & reset placement**: Untouched rows emit zero extra icons
  or chrome. Across every row type (`Row`, `StackedRow`, and `DisclosureRow`),
  modified rows paint a flush logical-start `2.5` DIP accent capsule beside the
  row header and place a quiet borderless `RotateCcw` + short reset micro-action
  **immediately beside the row title** on the leading side (keeping trailing
  controls, tabular value pills, and chevrons aligned). Group-level `Reset (N)`
  / `恢复默认 (N)` sits on the trailing edge of the section title line; sections
  with `OnReset != nil` reserve header height even without a title so toggling
  modified state incurs zero vertical shift.
- **Disabled propagation**: Setting `Disabled: true` on a `Section`, `Row`,
  `StackedRow`, `DisclosureRow`, or `Block` natively disables both row chrome
  and embedded control/content subtrees (including already-expanded disclosures).
- **Disclosure safety & Tab order**: `DisclosureRow` uses MyGo `CollapsibleBase`
  as the primary flow child (first in keyboard Tab order) with a non-nested
  sibling overlay for the title-adjacent reset button (second in Tab order),
  continuously rotating chevron, start-aligned description, and a recessed
  expanded body anchored by a vertical indent guide rail. Resetting never
  toggles expansion. Folded bodies stay mounted, inert and inaccessible, so
  nested editors retain their undo history. Passing nil for `expanded` keeps
  the toggle state in keyed local storage.
- **In-page secondary navigation (`SubNavLayout`)**: Built on native MyGo
  `TabsBase` for roving single-stop Tab focus, arrow/`Home`/`End` navigation
  skipping disabled items, `Orientation` metadata, and tab-to-panel ARIA
  linkage. Supports `SubNavHorizontal` (open pill-tab strip over a full-width
  baseline divider so narrow wrapped strips stay airy without an enclosing box),
  `SubNavVertical` (full-height hairline rail with leading active accent
  capsule), and container-width `SubNavAuto` (default `720` DIP) inside a single
  keyed container with a matched spring active pill underlay (respecting reduced
  motion and OLED Black pure-black stroke hierarchy) so crossing the breakpoint
  preserves tab focus and panel state; nil `activeID` retains selection locally.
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
- **Pinned preview stage (`PinnedStage`)**: Keeps a compact live preview pinned
  above a bounded scroll body (a nil pin pointer requests pinning without a toggle; otherwise the host’s bool controls the preference) with aligned outer
  edges, an `8`-DIP bottom air cushion, and a top scroll-fade veil beneath the
  elevated stage while scrolling, releases into top of scroll flow (anchoring
  `Scroll.Y` to `0` and preserving toggle focus) in one click, hides the toggle
  in unbounded flow, and automatically falls back to flow if a tall preview
  would crush the body viewport. In that layout the toggle shows that the
  preview scrolls and lets the reader cancel automatic pinning. The pin
  preference takes effect again when the viewport has enough space. Pass a
  dedicated caller-owned `ScrollState` per page identity when restoring scroll
  across page transitions; leaving `Scroll` nil allocates a per-mount
  `ScrollState`.

[Implementation](../../ui/settings)
