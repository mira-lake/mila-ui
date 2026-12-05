package checkboxcard

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type cardDisabledKey struct{}

// Option describes one independent choice. IDs must be nonempty and unique
// among siblings. Labels may repeat. Checked points to the host's persistent
// value; nil displays an unchecked, unavailable choice. DisabledReason also
// disables the option and remains visible.
type Option struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Checked                      *bool
	Disabled                     bool
	DisabledReason               string
}

// Layout controls arrangement without changing checkbox semantics.
type Layout uint8

const (
	// Grid wraps flexible cards within their actual parent width.
	Grid Layout = iota
	// List stacks full-width cards with metadata after their text.
	List
)

// Options configures a named group of independent checkbox cards.
// MinCardWidth defaults to 160 DIPs; narrow parents shrink to one column.
// OnChange receives the original item ID and updated value once per native edit.
// Rendering, external value updates and changes to availability do not emit it.
type Options struct {
	Label                  string
	Layout                 Layout
	MinCardWidth           float32
	Disabled, ReduceMotion bool
	OnChange               func(id string, checked bool)
}

// CheckboxCards edits zero or more caller-owned values through CheckboxBase.
// Key the group before calling and retain each item's original ID and bool
// storage across reorder, translation and availability changes. Rendering never
// initializes, clears or normalizes host values. Every enabled card is a Tab
// stop; Space or a click anywhere on the card toggles only that card. Observe
// Options.OnChange instead of the returned layout element's Changed notice.
func CheckboxCards(c *ui.Context, options []Option, o Options) ui.Element {
	tok := theme.TokensOf(c)
	minWidth := o.MinCardWidth
	if !(minWidth > 0) || math.IsInf(float64(minWidth), 1) {
		minWidth = 160
	}
	group := ui.Column(c).Role(ui.RoleGroup).Label(o.Label).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	if o.Layout == Grid {
		group.Row().Wrap().AlignItems(ui.Stretch)
	}
	// Once a hidden layout commits, its box is empty. Settle the feedback
	// on the next build so the hidden tree stops requesting frames.
	snap := motion.Reduced(c, o.ReduceMotion) || group.LayoutBounds().W <= 0
	groupDisabled := o.Disabled || group.IsDisabled()
	return group.Children(func() {
		for _, option := range options {
			checked := option.Checked != nil && *option.Checked
			disabled := groupDisabled || option.Disabled || option.DisabledReason != "" || option.Checked == nil
			// IgnoreInput also releases focus if the card just became disabled.
			c.Key(option.ID)
			card := choiceinput.Checkbox(c, option.Checked, disabled).Label(option.Label).
				Description(strings.Join(details(option.Description, option.Meta, option.DisabledReason), "; ")).
				Disabled(disabled).IgnoreInput(disabled).DimDisabled(false).
				Column().Gap(theme.SpaceControl).Padding(16).MinWidth(0).MaxWidthPercent(100).
				Radius(tok.Radius.Card)
			tok.ConfigureFocusRing(card, false)
			if o.Layout == List {
				card.FillWidth()
			} else {
				card.Basis(minWidth).Grow(1).Shrink(1)
			}
			if !disabled {
				card.Cursor(ui.CursorPointer)
			}
			lateDisabled := ui.Local(card, cardDisabledKey{}, func() bool { return false })
			if disabled {
				*lateDisabled = false
			}
			effectiveDisabled := disabled || *lateDisabled
			cardSnap := snap || effectiveDisabled || c.WindowHidden() || !c.WindowActive() || !card.InView()
			target := float32(0)
			// Use the pre-input value. The rebuilt view sees the host's
			// decision after OnChange, including a declined edit.
			if checked {
				target = 1
			}
			progress := target
			if cardSnap {
				card.Jump("checked", target)
			} else {
				progress = card.AnimateTo("checked", target, ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut})
			}
			if (progress != target || *lateDisabled) && !disabled {
				watch := paintutil.BindDisabledWatch(c, card)
				card.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					watch.Sample(c, lateDisabled)
				})
			}
			base, edge := tok.Surface.Canvas, tok.Border.Control
			selectedFace, selectedEdge := tok.Selection.Surface, tok.Selection.Border
			boxFill, boxInk := tok.Action.Primary, tok.Action.OnPrimary
			if tok.Mode == theme.AppearanceBlack {
				boxFill, boxInk = tok.Text.Primary, tok.Surface.Canvas
			}
			mark := tok.Selection.Mark
			supportInk := tok.Text.Secondary
			iconBase := tok.Text.Muted
			switch {
			case disabled:
				base, edge = tok.Disabled.Surface, tok.Disabled.Border
				selectedFace, selectedEdge = base, edge
				boxFill, boxInk = tok.Disabled.Icon, tok.Surface.Canvas
				mark = tok.Disabled.Icon
				iconBase = tok.Disabled.Icon
				supportInk = tok.Disabled.Text
				// Keep disabled titles above supporting text and metadata while
				// remaining clearly quieter than enabled cards across all appearances.
				card.TextColor(tok.Text.Muted)
			case card.Pressed():
				base, selectedFace = tok.Surface.Pressed, tok.Selection.SurfacePressed
			case card.Hovered():
				base, selectedFace = tok.Surface.Hover, tok.Selection.SurfaceHover
			}
			card.Border(1, edge.Mix(selectedEdge, progress)).Background(base.Mix(selectedFace, progress))
			if !disabled && o.OnChange != nil {
				card.OnChange(func() { o.OnChange(option.ID, *option.Checked) })
			}
			card.Children(func() {
				c.Key("content")
				ui.Row(c).FillWidth().Grow(1).MinWidth(0).Gap(theme.SpaceControl).AlignItems(ui.Stretch).AccessHidden(true).Children(func() {
					// The mark is decoration inside the one native input. It
					// never becomes a second checkbox or another click target.
					state := ui.CheckOff
					if checked {
						state = ui.CheckOn
					}
					uncheckedBoxFill := tok.Surface.Canvas
					checkedBoxFill := boxFill
					uncheckedBoxEdge, checkedBoxEdge := edge, selectedEdge
					hoverBoxEdge := tok.Border.Strong
					var pressGlow, uncheckedPressGlow ui.Color
					if disabled {
						uncheckedBoxFill = tok.Disabled.Surface
						checkedBoxFill = tok.Disabled.Icon
						hoverBoxEdge = tok.Disabled.Border
					} else if tok.Mode != theme.AppearanceBlack {
						pressGlow = checkedBoxFill
						uncheckedPressGlow = tok.Border.Strong
					}
					choiceface.CheckboxBox(c, card, choiceface.CheckboxBoxOptions{
						Size:               18,
						Radius:             tok.Radius.Small,
						State:              state,
						Pressed:            card.Pressed(),
						Hovered:            card.Hovered(),
						Disabled:           effectiveDisabled,
						ReduceMotion:       cardSnap,
						UncheckedFill:      uncheckedBoxFill,
						UncheckedBorder:    uncheckedBoxEdge,
						HoverBorder:        hoverBoxEdge,
						CheckedFill:        checkedBoxFill,
						CheckedBorder:      checkedBoxEdge,
						MarkInk:            boxInk,
						PressGlow:          pressGlow,
						UncheckedPressGlow: uncheckedPressGlow,
					}).Margin(2, 0, 0, 0).AlignSelf(ui.Start)
					ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
						if option.Icon != nil {
							ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
								ui.Icon(c, option.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(iconBase.Mix(mark, progress))
								ui.Text(c, option.Label).MinWidth(0).Shrink(1).FontSize(tok.Typography.Body).FontWeight(600)
							})
						} else {
							ui.Text(c, option.Label).FontSize(tok.Typography.Body).FontWeight(600)
						}
						if option.Description != "" {
							ui.Text(c, option.Description).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(supportInk)
						}
						if option.DisabledReason != "" {
							ui.Row(c).Gap(theme.SpaceMicro).AlignItems(ui.Start).Children(func() {
								ui.Icon(c, icons.Lock()).Size(12, 12).Margin(3, 0, 0, 0).Shrink(0).TextColor(supportInk)
								ui.Text(c, option.DisabledReason).MinWidth(0).Shrink(1).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(supportInk)
							})
						}
						if option.Meta != "" && o.Layout != List {
							ui.Spacer(c)
							ui.Text(c, option.Meta).FontSize(tok.Typography.Caption).TextColor(supportInk).Padding(4, 0, 0, 0)
						}
					})
					if option.Meta != "" && o.Layout == List {
						ui.Text(c, option.Meta).MaxWidthPercent(30).FontSize(tok.Typography.Caption).TextColor(supportInk)
					}
				})
			})
		}
	})
}

func details(values ...string) []string {
	var result []string
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
