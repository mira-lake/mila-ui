# Appearance (`ui/appearance`)

`github.com/mira-lake/mila-ui/ui/appearance` provides caller-owned appearance
controls demonstrated under **Layout, Overlays & Settings → Appearance Settings**
(`布局、浮层与设置 → 外观设置`).

| Code | Form | Typical use |
| --- | --- | --- |
| `Appearance-01` | Appearance Cards | Three-tier `ThemePicker` with live mode miniature cards, dynamic compact preset swatch cards (or single OLED notice), and a collapsed-by-default live workbench preview |
| `Appearance-02` | Appearance & Display Settings | Complete three-section `SettingsPanel` covering theme/color/shape, zoom/reading width/typography, and motion/hover rhythm with a default-collapsed pinnable live preview |

## Capabilities

**`ThemePicker`** has three tiers.

1. **Mode cards** use `radiocard.RadioCards` for `Moon bright`, `Moon dark`
   and `Pure Black OLED`. Each 92-DIP window miniature uses cached tokens
   for its mode, preset, `Accent`, `Radius` and `HighContrast`. Light and dark
   cards show the active preset name. The OLED subtitle is `True black`.
   Symbolic accents follow the outer painter's current palette while the
   preview keeps its own effective high-contrast setting.
2. **Preset cards** show paired color orbs and contrast bars in four equal-width
   cards (`radiocard.RadioCards` with `Compact: true`). Light offers `Warm Stone`,
   `Paper Slate`, `Mist Slate` and `Paper Ink`. Dark offers `Warm Charcoal`,
   `Quiet Noir`, `Graphite Ember` and `Midnight Slate`. `LightPreset` and
   `DarkPreset` are independent. In `theme.AppearanceBlack`, a single inset
   notice takes the place of the preset radios.
3. **Live workbench preview** starts collapsed in a `card.ExpandableCard`.
   It includes a compact sidebar, an interactive `card.ExpandableCard`, status
   badges, buttons, a `markdown.Reader` excerpt and reading-width
   and FPS readouts. Set `ThemePickerOptions.HidePreview` to omit it.

**`SettingsPanel`** groups controls into three sections.

- **Theme, Color & Shape** combines the mode and preset cards with curated
  `button.ToggleButton` accent swatches (`DefaultAccents()`), a
  `colorpicker.ColorPicker` with `ShowContrast` enabled, a global
  `settings.Scope.TintRow` with preview restoration on cancel, corner radius
  and floating panel material. OLED and the system `ReduceTransparency`
  preference lock floating panels to solid. `Contrast & code syntax` starts
  collapsed.
- **Zoom, Layout & Typography** controls window zoom, conversation reading
  width, reading font size (`slider.ElasticSlider` with a `Follow UI` reset),
  and interface and monospace fonts. The interface picker preserves
  `SettingsOptions.HostUIFont` fallback stacks. Expand `Advanced typography`
  to set the base size (12–16 DIP) or choose a dedicated reading font,
  including a custom stack via `input.Input`.
- **Motion & Interaction** includes an animation frame-rate cap and a reduce
  motion switch. Expand `Background saving & hover rhythm` to set background
  throttling and the hover tooltip delay.

The `settings.PinnedStage` preview starts collapsed. Use `Show` and `Hide`
to toggle it. Setting `ViewportHeight` or `FillHeight` gives the panel its
own scroll region and exposes `Pin` and `Unpin` when expanded. Leave both
unset inside a scrolling host.

## State and host ownership

Pass a `ui.Reader[theme.AppearanceOptions]` to `ThemePicker` or a
`ui.Reader[appearance.SettingsValue]` to `SettingsPanel`. A signal lets the
host publish accepted edits from the change callbacks. A nil reader disables
editing. The host owns the window theme, zoom, motion policy and persistence.

Keep one `ThemePickerState` or `SettingsState` per control and window. A nil
state gives the control local state for its mounted lifetime. Neither state
requires `Close`. `NewSettingsState()` returns a `*SettingsState` and initializes the disclosure and pin
signals so you can call `state.PreviewPinned.Set(false)` before mounting.
Call `state.ResetDrafts()` on external reset. The panel already does this
before calling `OnResetAll`. Resetting drafts preserves disclosure and
scroll state.

To switch profiles, wrap `ThemePicker` or `SettingsPanel` in `ui.DynamicOn`
keyed by the active profile identity and pass the matching reader and retained
state pointers for that profile. In `OnTintPreview`, check that the profile
is still active before applying a preview or restoring its original tint.

Keep `SettingsValue.Theme.Tint` as the committed tint. Apply `OnTintPreview`
to the window appearance and store the new tint only in `OnTintCommit`.
Canceling a tint drag restores the original preview through `OnTintPreview`.
Reading-size drags send live theme snapshots through `OnThemeChange`,
including the original settings on cancellation. Disabling, hiding or
unmounting a control can cancel a drag.

Custom `SettingsOptions.Accents` entries need unique, non-empty `ID` values
and unique `Color` values. The panel skips duplicates and empty IDs.
`ThemeModifiedCount` counts `LightPreset` and `DarkPreset` independently,
regardless of the active `Mode`.

The miniature palette cache excludes `theme.Tint` so dragging the tint
slider can reuse the same palettes.

## Public API overview

| Symbol | Role |
| --- | --- |
| `ThemePicker(state, value, o)` | Three-tier mode, preset, and optional live workbench preview selector |
| `ThemePickerState`, `ThemePickerOptions` | Retained disclosure state and configuration for `ThemePicker` |
| `SettingsPanel(state, value, o)` | Full three-section Appearance & Display settings page |
| `SettingsValue`, `SettingsState`, `NewSettingsState`, `SettingsOptions` | Value snapshot, retained transient state (`ResetDrafts`), and callbacks |
| `ReadingWidth`, `AccentChoice`, `FontChoice` | Reading column width enum (`ReadingWidthRegular`, `ReadingWidthWide`, `ReadingWidthFull`) and option entries |
| `PresetLabel`, `PresetDescription`, `DefaultAccents`, `ContextSummary` | Localized display and summary helpers |
| `ThemeModifiedCount`, `LayoutModifiedCount`, `MotionModifiedCount`, `TotalModifiedCount` | Pure default-diff counter helpers |

## Usage example

The window follows the settings signal through `theme.AdoptAppearance`,
`motion.Adopt` and a zoom watcher. The theme and tooltip delay have separate
memos so changing the reading width leaves the window appearance intact.

```go
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func view() {
	defaults := appearance.SettingsValue{
		Theme:        theme.AppearanceOptions{Mode: theme.AppearanceDark},
		Zoom:         1,
		ReadingWidth: appearance.ReadingWidthRegular,
	}
	state := appearance.NewSettingsState()
	value := ui.NewSignal(defaults)
	update := func(edit func(*appearance.SettingsValue)) {
		next := value.Peek()
		edit(&next)
		value.Set(next)
	}

	c := ui.Current()
	preview := ui.NewSignal[*theme.Tint](nil)
	options := ui.NewMemo(func() theme.AppearanceOptions {
		opts := value.Get().Theme
		if tint := preview.Get(); tint != nil {
			opts.Tint = *tint
		}
		opts.HighContrast = opts.HighContrast || c.Preferences().HighContrast
		return opts
	})
	delay := ui.NewMemo(func() time.Duration { return value.Get().TooltipDelay })
	theme.AdoptAppearance(func() *theme.Appearance {
		app := theme.NewAppearance(options.Get())
		app.Theme.TooltipDelay = delay.Get()
		return app
	})
	motion.Adopt(func() motion.Policy { return value.Get().Motion })
	ui.Watch(func() float32 { return value.Get().Zoom }, func(z, _ float32) {
		c.SetZoom(z)
	})

	canvas := theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Canvas })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(canvas)).Children(func() {
		appearance.SettingsPanel(state, value, appearance.SettingsOptions{
			FillHeight: true,
			OnThemeChange: func(opts theme.AppearanceOptions) {
				update(func(v *appearance.SettingsValue) { v.Theme = opts })
			},
			OnTintPreview: func(t theme.Tint) {
				if t == value.Peek().Theme.Tint {
					preview.Set(nil)
					return
				}
				preview.Set(&t)
			},
			OnTintCommit: func(t theme.Tint) {
				update(func(v *appearance.SettingsValue) { v.Theme.Tint = t })
				preview.Set(nil)
			},
			OnCodeStyleChange: func(style codeblock.CodeStyle) {
				update(func(v *appearance.SettingsValue) { v.CodeStyle = style })
			},
			OnZoomChange: func(z float32) {
				update(func(v *appearance.SettingsValue) { v.Zoom = z })
			},
			OnReadingWidthChange: func(w appearance.ReadingWidth) {
				update(func(v *appearance.SettingsValue) { v.ReadingWidth = w })
			},
			OnMotionChange: func(p motion.Policy) {
				update(func(v *appearance.SettingsValue) { v.Motion = p })
			},
			OnTooltipDelayChange: func(d time.Duration) {
				update(func(v *appearance.SettingsValue) { v.TooltipDelay = d })
			},
			OnResetAll: func() {
				preview.Set(nil)
				value.Set(defaults)
			},
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Appearance", Width: 960, Height: 800, Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

[Implementation](../../ui/appearance)
