# Morphing icons

`ui/icons` provides eight native two-state geometric morphing icons built on
MyGo's `ui.Path` vector primitives:

- `MorphSidebar` (`"sidebar"`) — slides a vertical divider from the left sidebar pane (`active: false`) to the right sidebar pane (`active: true`).
- `MorphList` (`"list"`) — expands a leading rail bar while indenting three horizontal rows.
- `MorphGrid` (`"grid"`) — rounds four rounded-square cells into circular dots.
- `MorphCompact` (`"compact"`) — pulls three horizontal bars closer together for dense spacing.
- `MorphMenu` (`"menu"`) — morphs three horizontal menu bars into a diagonal close cross.
- `MorphSearch` (`"search"`) — enlarges the search lens and extends its diagonal handle.
- `MorphPlay` (`"play"`) — morphs a filled play triangle into a filled stop square.
- `MorphCheck` (`"check"`) — fills a rounded square and draws a contrasting checkmark via `ui.Path.Trim`.

Call `NewToolbarState()` once per toolbar and mount its `View`. Each button
binds its checked state and its icon to the same signal. Passing the signal to
`icons.Morph` keeps the icon mounted through reversals. `ColorFunc` follows
the button's theme tokens.

```go
package example

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type ToolbarState struct {
	MenuOpen, Playing, Done *ui.Signal[bool]
}

func NewToolbarState() *ToolbarState {
	return &ToolbarState{
		MenuOpen: ui.NewSignal(false),
		Playing:  ui.NewSignal(false),
		Done:     ui.NewSignal(false),
	}
}

func (t *ToolbarState) View() {
	tokens := theme.TokensOf()
	toggle := func(on *ui.Signal[bool], label, text string, icon icons.MorphVariant, face button.Variant) {
		button.Button(label, button.Options{
			Style: button.Style{Variant: face, Size: button.Medium},
			Content: func() {
				icons.Morph(icon, on, icons.MorphOptions{
					Size: theme.IconDefault,
					ColorFunc: func() s.Color {
						action := tokens.Get().Action
						if face == button.Primary {
							return action.OnPrimary
						}
						return action.OnSecondary
					},
				})
				ui.Text(text)
			},
		}).Role(ui.RoleToggleButton).Checked(on).OnClick(func() {
			on.Set(!on.Peek())
		})
	}
	ui.Row().Style(s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
		toggle(t.MenuOpen, "Toggle menu", "Menu", icons.MorphMenu, button.Neutral)
		toggle(t.Playing, "Toggle playback", "Play", icons.MorphPlay, button.Primary)
		toggle(t.Done, "Mark done", "Done", icons.MorphCheck, button.Neutral)
	})
}
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `MorphIcon-01` | Morphing Icons | Interactive 8-variant matrix, rapid mid-flight reversal, size scaling, reduced motion, and host button composition |

## State, motion, and dormancy contract

- **Decorative responsibility**: `icons.Morph` sets `AccessHidden(true)` by
  default and owns no click or focus handlers. Enclosing host controls such as
  `button.Button` own actions, focus rings, tooltips and accessible names.
  The host supplies the state.
- **Seamless mid-flight reversal**: Transitions run along a `300 ms`
  `cubic-bezier(0.645, 0.045, 0.355, 1)` curve by default (overridable via
  `MorphOptions.Duration`). Flipping `active` mid-flight snaps directly to the
  target when remaining progress distance is `<= 1e-4`; otherwise it reverses
  smoothly from the current interpolated progress with duration scaled
  proportionally to the remaining distance (floored at `1 ms`, or at the
  configured duration if shorter than `1 ms`), without jumping back to either
  endpoint.
- **Zero idle frames & dormancy**: Initial mounts start settled at `active`.
  Once a transition reaches its target, `Morph` schedules zero animation frames.
  Transitions snap immediately with zero pending frames under
  `MorphOptions.ReduceMotion`, system `ReduceMotion`, instant updates, hidden or
  inactive windows, offscreen clipping, and disabled ancestors (including late
  `Disabled(true)` applied after `Children`).
- **Sizing, DPI, and appearances**: Icons render vector paths directly into
  committed DIP bounds (default `16` DIP slot, `2`-unit stroke on the 24×24
  grid), staying sharp at 14, 16, 20, and 24 DIP across HiDPI scales and Light,
  Dark, and OLED Pure Black appearances. With both `Color` and `ColorFunc`
  unset, the icon uses the painter's theme `Text` color. `MorphCheck` chooses
  the highest-contrast visible color among the active theme's `Background`,
  `Text`, and `Surface` against the resolved fill. It falls back to light and
  dark defaults when `p.Theme()` is `nil` or all candidates are transparent.
  Set `CheckColor` or `CheckColorFunc` to override the checkmark color.
  Passing an invalid `MorphVariant` to
  `Morph` is a safe no-op that clears local motion state and renders an empty
  sized `AccessHidden(true)` box without drawing or animating.

## Low-level painting and lookup

Custom-drawn controls that manage their own progress value in `[0, 1]` can call
`icons.PaintMorph` directly inside a `Draw` callback, and enumerate or look up
variants with `icons.MorphVariants` and `icons.MorphVariantByName`.

- `icons.MorphVariants()` allocates and returns a fresh slice of all eight
  variants in display order (`MorphSidebar` through `MorphCheck`), so callers
  may mutate or reorder the returned slice safely.
- `icons.MorphVariantByName(name)` trims surrounding whitespace and matches
  case-insensitively against the eight canonical names (`"sidebar"`, `"list"`,
  `"grid"`, `"compact"`, `"menu"`, `"search"`, `"play"`, `"check"`).
- `icons.PaintMorph` clamps finite out-of-range `progress` values to `[0, 1]`
  (and falls back to `0` for non-finite values), fits the 24×24 viewBox
  uniformly into the largest centered square inside non-square rects
  (`min(r.W, r.H)`), applies the same theme-or-light/dark contrast selection
  for `MorphCheck`, and safely no-ops on invalid variants, `nil` painters,
  invalid rects, or transparent colors.

Use the imports from the toolbar example. For a changing progress value,
read the current sample with `Peek` in the draw callback and request a repaint
from a handler or an effect that follows the signal.

```go
func paintProgress(p *ui.Painter, r ui.Rect, progress float32, ink s.Color) {
	if variant, ok := icons.MorphVariantByName("search"); ok {
		icons.PaintMorph(p, r, variant, progress, ink)
	}
}
```

See [Design foundations](foundation.md) and [Buttons](button.md) for appearance
tokens and host button styling.

[Implementation](../../ui/icons)
