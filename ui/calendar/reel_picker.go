package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DateReelPickerOptions configures a trigger button and popover hosting a DateReel.
// Opening initializes the popover draft from *value; Cancel, Escape, and outside
// dismissal discard the draft and return focus to the trigger.
type DateReelPickerOptions struct {
	DateReelOptions
	// Placeholder is shown on the trigger when *value is zero.
	Placeholder string
	// Clearable adds an explicit clear action when *value is non-zero.
	Clearable bool
	// OnChange runs after explicit Confirm or Clear updates *value.
	OnChange func(time.Time)
}

// DateReelFieldState retains popover open state and uncommitted reel state for
// one DateReelPicker instance. Do not share across instances or windows.
type DateReelFieldState struct {
	Open    bool
	wasOpen bool
	reel    DateReelState
}

// Draft returns the candidate held by the popover. It is zero before opening
// and after the popup is discarded because its field became unavailable.
func (s *DateReelFieldState) Draft() time.Time {
	if s == nil {
		return time.Time{}
	}
	return s.reel.Draft()
}

func (s *DateReelFieldState) closePopup() {
	s.Open, s.wasOpen = false, false
	s.reel.detach()
}

func (s *DateReelFieldState) discardPopup() {
	s.closePopup()
	s.reel = DateReelState{handles: s.reel.handles}
}

// DateReelPicker renders a native popup trigger button paired with a PopoverBase
// hosting DateReel. Opening seeds the draft from *value; Cancel, Escape, and
// outside clicks close without mutating *value and restore focus to the trigger.
func DateReelPicker(c *ui.Context, s *DateReelFieldState, value *time.Time, o DateReelPickerOptions) ui.Element {
	tok := theme.TokensOf(c)
	var current time.Time
	if value != nil {
		current = *value
	}
	twentyFour := resolveTwentyFourHour(c, o.Clock)

	display := formatReelFieldText(c, current, twentyFour)
	if o.Layout == DateReelTime && !current.IsZero() {
		display = formatReelTime(c, current, twentyFour)
	}
	if display == "" {
		display = o.Placeholder
		if display == "" {
			display = reelModeText(c, o.Layout, "Placeholder")
		}
	}
	groupLabel := o.Label
	if groupLabel == "" {
		groupLabel = reelModeText(c, o.Layout, "Label")
	}

	var anchor ui.Element
	root := ui.Column(c).MinWidth(0).Gap(theme.SpaceMicro)
	if s == nil {
		s = ui.Local(root, "date-reel-field-state", func() DateReelFieldState { return DateReelFieldState{} })
		bindLocalReelHandles(c, root, &s.reel)
	}
	mount.Bind(c, root, "date-reel-field", s, (*DateReelFieldState).discardPopup)
	root.Children(func() {
		var caption ui.Element
		if o.Label != "" {
			caption = ui.Text(c, o.Label).FontSize(tok.Typography.Body).FontWeight(500)
		}
		showClear := o.Clearable && !current.IsZero()
		clearInset := c.Theme().Space(3) + theme.IconDefault + 4
		ui.Row(c).AlignSelf(ui.Start).MinWidth(0).AlignItems(ui.Center).Children(func() {
			c.Key("trigger")
			anchor = button.StyleButton(c, ui.ButtonBase(c), button.Style{Disabled: o.Disabled}).
				Role(ui.RolePopUpButton).
				Expanded(false).
				Label(groupLabel).
				MinWidth(240).
				MaxWidth(380).
				Justify(ui.Start)
			if current.IsZero() {
				anchor.TextColor(theme.TokensOf(c).Text.Muted)
			}
			anchor.Children(func() {
				triggerIcon := icons.Calendar()
				if o.Layout == DateReelTime {
					triggerIcon = icons.Clock()
				}
				ui.Icon(c, triggerIcon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
				ui.Text(c, display).SingleLine().Ellipsis("…").MinWidth(0).FontFeatures("tnum").Grow(1)
				if showClear {
					ui.Box(c).Size(24, 1).Shrink(0).AccessHidden(true)
				}
				ui.Icon(c, icons.ChevronDown()).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
			})
			if caption.Valid() {
				anchor.LabelledBy(caption)
			}
			anchor.OnClick(func() {
				if !s.Open {
					s.reel.requestFocus = true
				}
				s.Open = !s.Open
			})
			if showClear {
				clearText := reelModeText(c, o.Layout, "Clear")
				c.Key("clear")
				clearBtn := button.StyleButton(c, ui.ButtonBase(c), button.Style{
					Variant:  button.Quiet,
					Size:     button.Small,
					IconOnly: true,
					Disabled: o.Disabled || o.ReadOnly,
				}).Size(22, 22).Radius(tok.Radius.Small).Label(clearText).Tooltip(clearText).
					Attach(ui.AnchorEnd, ui.AnchorEnd)
				if c.Direction() == ui.RightToLeft {
					clearBtn.Left(0).Right(-clearInset)
				} else {
					clearBtn.Left(-clearInset).Right(0)
				}
				clearBtn.Children(func() {
					ui.Icon(c, icons.X()).Size(theme.IconSmall, theme.IconSmall).AccessHidden(true)
				})
				clearBtn.OnClick(func() {
					s.closePopup()
					*value = time.Time{}
					if o.OnChange != nil {
						o.OnChange(*value)
					}
				})
			}
		})

		s.popup(c, anchor, value, o, groupLabel)
	})
	return anchor
}

func (s *DateReelFieldState) popup(c *ui.Context, anchor ui.Element, value *time.Time, o DateReelPickerOptions, groupLabel string) {
	if !s.Open {
		if s.wasOpen {
			s.closePopup()
		}
		return
	}
	act := overlay.WatchAnchor(c, anchor, &s.Open, s.discardPopup)
	if act == nil {
		return
	}
	anchor.Expanded(true)
	if !s.wasOpen {
		// The card seeds the new draft and validates the cached column layout.
		s.reel = DateReelState{handles: s.reel.handles, metrics: s.reel.metrics, requestFocus: s.reel.requestFocus}
		s.wasOpen = true
	}
	ui.PopoverBase(c.Key(datePopupKey{anchor.ID(), s}), anchor, &s.Open, func(panel ui.Element) {
		vw, vh := c.Size()
		targetW := float32(480)
		if o.Layout == DateReelTime {
			targetW = 320
		}
		if o.Layout == DateReelCalendar {
			targetW = 520
		}
		panelW := max(260, min(targetW, vw-24))
		edge := min(float32(12), max(0, min(vw, vh)/4))
		theme.TokensOf(c).ApplyFloating(panel).Column().MinWidth(0).AttachEdgeMargin(edge).Margin(6, 0, 0, 0).
			Padding(0).Width(panelW).Label(groupLabel)
		r := anchor.Bounds()
		room := max(r.Y, vh-r.Y-r.H) - 24
		if room < 180 {
			room = max(160, vh-24)
		}
		innerOpts := o.DateReelOptions
		innerOpts.ShowCancel = true
		if innerOpts.CancelLabel == "" {
			innerOpts.CancelLabel = calendarText(c, "Cancel")
		}
		userConfirm := innerOpts.OnConfirm
		userCancel := innerOpts.OnCancel
		innerOpts.OnConfirm = func(confirmed time.Time) {
			s.closePopup()
			if userConfirm != nil {
				userConfirm(confirmed)
			}
			if o.OnChange != nil {
				o.OnChange(confirmed)
			}
		}
		innerOpts.OnCancel = func() {
			s.closePopup()
			if userCancel != nil {
				userCancel()
			}
		}
		ui.Scroll(c).MaxHeight(room).MinHeight(0).MinWidth(0).Children(func() {
			c.Key("reel")
			dateReelCard(c, &s.reel, value, innerOpts, panelW, act)
		})
	})
	if !s.Open {
		s.closePopup()
	}
}
