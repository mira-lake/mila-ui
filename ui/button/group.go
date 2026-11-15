package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toggleGroupPad float32 = 3
	toggleGroupGap float32 = 2
)

var (
	toggleFillFadeAnim   = ui.Animation{Duration: 150 * time.Millisecond}
	toggleFillJoinAnim   = ui.Animation{Duration: 180 * time.Millisecond}
	toggleFillScaleAnim  = ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: .08}}
	togglePressDownAnim  = ui.Animation{Duration: 70 * time.Millisecond}
	togglePressRelaxAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: .08}}
)

// ToggleItem describes one independent on/off member of a ToggleGroup.
// IDs must be nonempty and unique within the group; Label is required,
// including for icon-only items. On points to caller-owned boolean state;
// a nil On pointer leaves the item unchecked and unavailable.
type ToggleItem struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	On                     *bool
	Disabled               bool
}

// ToggleGroupOptions configures a compact multiple-selection toggle strip.
// IconOnly renders square icon items with native tooltips while keeping Label
// as the accessible name. OnChange runs once after native input flips an item's
// caller-owned On value; rendering and external updates never invoke it.
type ToggleGroupOptions struct {
	Label        string
	Size         Size
	IconOnly     bool
	Disabled     bool
	ReduceMotion bool
	OnChange     func(id string, on bool)
}

// ToggleGroup builds a single-row bordered multiple-selection toggle strip.
// Each item binds directly to its caller-owned On pointer through native
// ToggleBase semantics, allowing zero or multiple active items simultaneously
// without double-inverting in OnClick. Adjacent active items bridge their gap
// and square inner corners into one continuous fill, splitting smoothly when
// separated. The strip is a single Tab stop; Left/Right and Home/End move focus
// among enabled items without toggling, and Space, Enter, or Click toggles.
// Set c.Key before calling. For exclusive single choice, use segmented.Segmented.
func ToggleGroup(c *ui.Context, items []ToggleItem, o ToggleGroupOptions) ui.Element {
	t := c.Theme()
	innerRadius := t.Radius
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	rtl := c.Direction() == ui.RightToLeft

	itemHeight := o.Size.Height()
	iconSize := o.Size.IconSize()
	padX, contentGap, fontSize := toggleGroupMetrics(o.Size)

	trackBg := t.Background.Mix(t.Surface, .45)
	activeFill := t.SurfacePressed
	activeHoverFill := t.SurfacePressed.Mix(t.Text, .06)
	if t.Dark {
		trackBg = t.Surface
		activeFill = t.SurfacePressed.Mix(t.Text, .06)
		activeHoverFill = t.SurfacePressed.Mix(t.Text, .11)
	}

	group := ui.ToggleGroup(c, func() {
		for i, item := range items {
			value := item.On
			if value == nil {
				value = new(bool)
			}
			on := *value
			prevOn := i > 0 && toggleItemActive(items[i-1])
			nextOn := i+1 < len(items) && toggleItemActive(items[i+1])
			disabled := o.Disabled || item.Disabled || item.On == nil

			c.Key(item.ID)
			btn := ui.ToggleBase(c, value).
				Label(item.Label).
				Description(item.Description).
				Disabled(disabled).
				DimDisabled(!o.Disabled).
				Shrink(0).
				MinWidth(itemHeight).
				Height(itemHeight).
				Padding(0, padX).
				Radius(innerRadius).
				Background(ui.Transparent).
				BorderWidth(0).
				Shadow(0, 0, 0, 0, ui.Transparent).
				Center().
				FontSize(fontSize).
				FontWeight(500).
				FocusRingOffset(-2)

			if o.IconOnly {
				btn.Tooltip(item.Label)
				if item.Icon != nil {
					btn.Width(itemHeight).Padding(0)
				}
			}
			if on {
				btn.TextColor(t.Text)
			} else {
				btn.TextColor(t.TextMuted)
			}
			if !btn.IsDisabled() {
				btn.Cursor(ui.CursorPointer)
				if btn.Hovered() || btn.FocusVisible() {
					btn.TextColor(t.Text)
					if !on {
						btn.Background(t.Text.Alpha(.05))
					}
				}
			}
			if o.OnChange != nil && item.On != nil {
				id := item.ID
				ptr := item.On
				btn.OnChange(func() {
					o.OnChange(id, *ptr)
				})
			}

			fillColor := activeFill
			if !btn.IsDisabled() && on && btn.Hovered() {
				fillColor = activeHoverFill
			}
			pressed := !btn.IsDisabled() && btn.Pressed()

			btn.Children(func() {
				c.Key("fill")
				fill := ui.Box(c).Absolute().Top(0).Bottom(0).Start(0).
					ZIndex(-1).
					Background(fillColor).
					AccessHidden(true).
					HitTest(toggleGroupNoHitTest)

				targetOpacity := float32(0)
				targetScale := float32(.90)
				if on {
					targetOpacity = 1
					targetScale = 1
				}
				targetStartRadius := innerRadius
				if on && prevOn {
					targetStartRadius = 0
				}
				targetEndRadius := innerRadius
				targetEndInset := float32(0)
				if on && nextOn {
					targetEndRadius = 0
					targetEndInset = -toggleGroupGap
				}

				opacity := toggleAnimate(fill, "mila-tg-opacity", targetOpacity, toggleFillFadeAnim, reduced)
				scale := toggleAnimate(fill, "mila-tg-scale", targetScale, toggleFillScaleAnim, reduced)
				startR := toggleAnimate(fill, "mila-tg-r-start", targetStartRadius, toggleFillJoinAnim, reduced)
				endR := toggleAnimate(fill, "mila-tg-r-end", targetEndRadius, toggleFillJoinAnim, reduced)
				endInset := toggleAnimate(fill, "mila-tg-end", targetEndInset, toggleFillJoinAnim, reduced)

				// Tuck settled opaque bridges half a DIP under an active enabled
				// neighbor so fractional DPI scaling never leaves a hairline seam.
				if on && nextOn && opacity > .98 && scale > .98 && (o.Disabled || !items[i+1].Disabled) {
					endInset -= .5
				}

				tl, tr, br, bl := startR, endR, endR, startR
				if rtl {
					tl, tr, br, bl = endR, startR, startR, endR
				}
				fill.End(endInset).Radius(tl, tr, br, bl).Opacity(opacity).Scale(scale, scale)

				c.Key("content")
				content := ui.Row(c).ZIndex(1).Gap(contentGap).Center().AccessHidden(true)
				pressTarget := float32(1)
				pressAnim := togglePressRelaxAnim
				if pressed {
					pressTarget = .95
					pressAnim = togglePressDownAnim
				}
				pressScale := toggleAnimate(content, "mila-tg-press", pressTarget, pressAnim, reduced)
				content.Scale(pressScale, pressScale)
				content.Children(func() {
					if item.Icon != nil {
						ui.Icon(c, item.Icon).Size(iconSize, iconSize).Shrink(0).AccessHidden(true)
					}
					if !o.IconOnly || item.Icon == nil {
						ui.Text(c, item.Label).SingleLine()
					}
				})
			})
		}
	})

	return group.
		Role(ui.RoleGroup).
		Label(o.Label).
		FocusGroup(ui.Horizontal).
		Orientation(ui.Horizontal).
		AlignSelf(ui.Start).
		MinWidth(0).
		MaxWidthPercent(100).
		Padding(toggleGroupPad).
		Gap(toggleGroupGap).
		Radius(innerRadius+toggleGroupPad).
		Background(trackBg).
		Border(1, t.Border).
		Disabled(o.Disabled).
		DimDisabled(o.Disabled)
}

func toggleItemActive(item ToggleItem) bool {
	return item.On != nil && *item.On
}

func toggleGroupMetrics(size Size) (padX, gap, fontSize float32) {
	switch size {
	case Small:
		return 8, 5, theme.FontCaption
	case Large:
		return 14, 8, theme.FontBody
	default:
		return 10, theme.SpaceInline, theme.FontBody
	}
}

func toggleAnimate(el ui.Element, key string, target float32, anim ui.Animation, reduced bool) float32 {
	if reduced {
		return el.Jump(key, target)
	}
	return el.AnimateTo(key, target, anim)
}

func toggleGroupNoHitTest(float32, float32, ui.Rect) bool { return false }
