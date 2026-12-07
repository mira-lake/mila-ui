# Appearance (`ui/appearance`)

`github.com/mira-lake/mila-ui/ui/appearance` provides caller-owned appearance
controls demonstrated under **Layout, Overlays & Settings → Appearance Settings**
(`布局、浮层与设置 → 外观设置`):

| Code | Form | Typical use |
| --- | --- | --- |
| `AppearanceCards-01` | Appearance Cards | Three-tier `ThemePicker` with live mode miniature cards, dynamic compact preset swatch cards (or single OLED notice), and a collapsed-by-default live workbench preview |
| `Settings-03` | Appearance & Display Settings | Complete three-section `SettingsPanel` covering theme/color/shape, zoom/reading width/typography, and motion/hover rhythm with a default-collapsed pinnable live preview |

## Capabilities

- **`ThemePicker`**:
  1. **Mode miniature preview cards**: `Moon bright`, `Moon dark`, and `Pure Black OLED` rendered via `radiocard.RadioCards`, each painting a 92-DIP desktop window miniature from cached tokens of that mode's active preset (`LightPreset`, `DarkPreset`, or OLED), current `Accent`, `Radius`, and `HighContrast`, with the active preset name as its subtitle.
  2. **Dynamic preset swatch cards**: four compact equal-width cards (`radiocard.RadioCards` with `Compact: true`) for Light (`Warm Stone`, `Paper Slate`, `Mist Slate`, `Paper Ink`) or Dark (`Warm Charcoal`, `Quiet Noir`, `Graphite Ember`, `Midnight Slate`), each displaying paired color orbs and contrast bars. Light and Dark presets are stored independently. In `theme.AppearanceBlack` (Pure Black OLED), Layer 2 collapses into a single inset notice strip with zero preset radios.
  3. **Live workbench preview**: built on `card.ExpandableCard`, starting collapsed (`PreviewExpanded: false`), combining a compact mini-sidebar, interactive `card.ToolCall`, status badges, buttons, a `markdown.MarkdownReader` excerpt, and reading-width/FPS readouts. Omit with `ThemePickerOptions.HidePreview: true`.
- **`SettingsPanel`**:
  - Embeds `ThemePicker` (`HidePreview: true`) at the top of Section 1 (`Theme, Color & Shape`) alongside `button.ToggleButton` curated accent swatches (`DefaultAccents(c)`), `colorpicker.ColorPicker` (`ShowContrast: true`), global `settings.Scope.TintRow` (with `OnCancel` preview restoration), corner radius, auto-locked floating panel material (solid in OLED or OS `ReduceTransparency`), and a collapsed `Contrast & code syntax` disclosure.
  - Section 2 (`Zoom, Layout & Typography`): whole-window zoom, conversation reading width, `ElasticSlider` reading font size + `Follow UI` reset chip, interface and monospace font pickers (preserving `SettingsOptions.HostUIFont` fallback stacks), and a collapsed `Advanced typography` disclosure (base size 12–16 DIP and dedicated reading font with custom `input.Input`).
  - Section 3 (`Motion & Interaction`): animation frame-rate cap, reduce motion switch, and a collapsed `Background saving & hover rhythm` disclosure (background auto-throttle and hover tooltip delay).
  - Top `settings.PinnedStage` preview starts collapsed (`PreviewExpanded: false`) as a single summary bar with `Show`/`Hide` and (when bounded with `ViewportHeight` or `FillHeight`) `Pin`/`Unpin`.

## State and host ownership

`ui/appearance` never constructs, retains, or adopts a window `*theme.Appearance`,
and holds no timers or background handles (no `Close` method is required). Pass
`theme.AppearanceOptions` and `SettingsValue` by value, retain `ThemePickerState`
or `SettingsState` on the owning window model, and apply updates from the
callbacks. Use `NewSettingsState()` when adjusting `PreviewPinned` before the
first frame, and call `SettingsState.ResetDrafts()` after external reset flows.

`SettingsValue.Theme.Tint` is the single committed global tint truth source; keep
transient drag previews on the adopted `*theme.Appearance` until `OnTintCommit`
runs. Aborting a tint or reading-size drag (cancel, disable, hide, or unmount)
restores the pre-drag preview cleanly without committing. Custom
`SettingsOptions.Accents` entries must have unique non-empty `ID` and unique
`Color` values; duplicates or empty IDs are skipped. `ThemeModifiedCount` counts
both `LightPreset` and `DarkPreset` independently regardless of active `Mode`.

Candidate token swatch caching excludes `theme.Tint`, so live `OnTintPreview`
slider drags never recompute miniature palettes.

## Public API overview

| Symbol | Role |
| --- | --- |
| `ThemePicker(c, state, value, o)` | Three-tier mode, preset, and optional live workbench preview selector |
| `ThemePickerState`, `ThemePickerOptions` | Retained preview/cache state and configuration for `ThemePicker` |
| `SettingsPanel(c, state, value, o)` | Full three-section Appearance & Display settings page |
| `SettingsValue`, `SettingsState`, `NewSettingsState`, `SettingsOptions` | Value snapshot, retained transient state (`ResetDrafts`), and callbacks |
| `ReadingWidth`, `AccentChoice`, `FontChoice` | Reading column width enum (`ReadingWidthRegular`, `ReadingWidthWide`, `ReadingWidthFull`) and option entries |
| `PresetLabel`, `PresetDescription`, `DefaultAccents`, `ContextSummary` | Localized display and summary helpers |
| `ThemeModifiedCount`, `LayoutModifiedCount`, `MotionModifiedCount`, `TotalModifiedCount` | Pure default-diff counter helpers |

## Usage example

```go
package main

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearanceHost struct {
	Appearance *theme.Appearance
	State      appearance.SettingsState
	Value      appearance.SettingsValue
}

func (h *appearanceHost) rebuild(opts theme.AppearanceOptions) {
	app := theme.NewAppearance(opts)
	app.Theme.TooltipDelay = h.Value.TooltipDelay
	h.Appearance = app
}

func (h *appearanceHost) View(c *ui.Context) {
	c.SetZoom(h.Value.Zoom)
	theme.Adopt(c, h.Appearance)
	motion.Adopt(c, h.Value.Motion)

	ui.Column(c).Fill().Padding(24).Background(theme.TokensOf(c).Surface.Canvas).Children(func() {
		appearance.SettingsPanel(c.Key("appearance"), &h.State, h.Value, appearance.SettingsOptions{
			ViewportHeight: 620,
			OnThemeChange: func(next theme.AppearanceOptions) {
				h.Value.Theme = next
				h.rebuild(next)
			},
			OnTintPreview: func(t theme.Tint) {
				preview := h.Value.Theme
				preview.Tint = t
				h.rebuild(preview)
			},
			OnTintCommit: func(t theme.Tint) {
				h.Value.Theme.Tint = t
				h.rebuild(h.Value.Theme)
			},
			OnCodeStyleChange:    func(s codeblock.CodeStyle) { h.Value.CodeStyle = s },
			OnZoomChange:         func(z float32) { h.Value.Zoom = z },
			OnReadingWidthChange: func(rw appearance.ReadingWidth) { h.Value.ReadingWidth = rw },
			OnMotionChange:       func(p motion.Policy) { h.Value.Motion = p },
			OnTooltipDelayChange: func(d time.Duration) {
				h.Value.TooltipDelay = d
				h.Appearance.Theme.TooltipDelay = d
			},
			OnResetAll: func() {
				h.Value = appearance.SettingsValue{
					Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
					Zoom:         1,
					ReadingWidth: appearance.ReadingWidthRegular,
				}
				h.State.ResetDrafts()
				h.rebuild(h.Value.Theme)
			},
		})
	})
}

func main() {
	initial := appearance.SettingsValue{
		Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:         1,
		ReadingWidth: appearance.ReadingWidthRegular,
	}
	host := &appearanceHost{
		Appearance: theme.NewAppearance(initial.Theme),
		State:      appearance.NewSettingsState(),
		Value:      initial,
	}
	_ = host.View
}
```

[Implementation](../../ui/appearance)
