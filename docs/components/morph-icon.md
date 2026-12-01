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

Example imports and consumer view example:

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type ToolbarState struct {
	MenuOpen bool
	Playing  bool
	Done     bool
}

func (s *ToolbarState) View(c *ui.Context) {
	tok := theme.TokensFor(c.Theme())
	ui.Row(c).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
		button.StyleButton(c, ui.ButtonBase(c.Key("menu-btn")).Row().Center().
			Role(ui.RoleToggleButton).Checked(s.MenuOpen).
			Label("Toggle menu").
			OnClick(func() { s.MenuOpen = !s.MenuOpen }).
			Children(func() {
				icons.Morph(c.Key("menu-ic"), icons.MorphMenu, s.MenuOpen, icons.MorphOptions{
					Size:  theme.IconDefault,
					Color: tok.Action.OnSecondary,
				})
				ui.Text(c, "Menu").FontSize(theme.TokensOf(c).Typography.Body)
			}), button.Style{Variant: button.Neutral, Size: button.Medium})

		button.StyleButton(c, ui.ButtonBase(c.Key("play-btn")).Row().Center().
			Role(ui.RoleToggleButton).Checked(s.Playing).
			Label("Toggle playback").
			OnClick(func() { s.Playing = !s.Playing }).
			Children(func() {
				icons.Morph(c.Key("play-ic"), icons.MorphPlay, s.Playing, icons.MorphOptions{
					Size:  theme.IconDefault,
					Color: tok.Action.OnPrimary,
				})
				ui.Text(c, "Play").FontSize(theme.TokensOf(c).Typography.Body)
			}), button.Style{Variant: button.Primary, Size: button.Medium})

		button.StyleButton(c, ui.ButtonBase(c.Key("check-btn")).Row().Center().
			Role(ui.RoleToggleButton).Checked(s.Done).
			Label("Mark done").
			OnClick(func() { s.Done = !s.Done }).
			Children(func() {
				icons.Morph(c.Key("check-ic"), icons.MorphCheck, s.Done, icons.MorphOptions{
					Size:  theme.IconDefault,
					Color: tok.Action.OnSecondary,
				})
				ui.Text(c, "Done").FontSize(theme.TokensOf(c).Typography.Body)
			}), button.Style{Variant: button.Neutral, Size: button.Medium})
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
  `button.StyleButton` / `ui.ButtonBase` own state, actions, focus rings,
  tooltips, and accessible names.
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
  `MorphOptions.ReduceMotion`, system `ReduceMotion`, `c.Instant()`, hidden or
  inactive windows, offscreen clipping, and disabled ancestors (including late
  `Disabled(true)` applied after `Children`).
- **Sizing, DPI, and appearances**: Icons render vector paths directly into
  committed DIP bounds (default `16` DIP slot, `2`-unit stroke on the 24×24
  grid), staying sharp at 14, 16, 20, and 24 DIP across HiDPI scales and Light,
  Dark, and OLED Pure Black appearances. Omitting `MorphOptions.Color` inherits
  the painter's active theme `Text` color; `MorphCheck` automatically chooses
  the highest-contrast visible color among the active theme's `Background`,
  `Text`, and `Surface` against the resolved fill (falling back to light/dark
  contrast defaults from `ui.LightTheme().Background` vs `ui.LightTheme().Text`
  when `p.Theme()` is `nil` or all theme candidates are transparent) unless
  `MorphOptions.CheckColor` is supplied. Passing an invalid `MorphVariant` to
  `Morph` is a safe no-op that clears local motion state and renders an empty
  sized `AccessHidden(true)` box without drawing or animating.

## Low-level painting and lookup

Custom-drawn controls that manage their own progress value in `[0, 1]` can call
`icons.PaintMorph` directly inside a `Draw` callback, and enumerate or look up
variants with `icons.MorphVariants` and `icons.MorphVariantByName`:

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

```go
func paintProgress(p *ui.Painter, r ui.Rect, progress float32, ink ui.Color) {
	if variant, ok := icons.MorphVariantByName("search"); ok {
		icons.PaintMorph(p, r, variant, progress, ink)
	}
}
```

See [Design foundations](foundation.md) and [Buttons](button.md) for appearance
tokens and host button styling.

[Implementation](../../ui/icons)
