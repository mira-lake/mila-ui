package toggle

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	switchTrackHeight float32 = 24
	switchTrackRadius float32 = 12
	switchThumbSize   float32 = 20
)

type switchDragKey struct{}
type switchTrackHandleKey struct{}

type switchDragState struct {
	trackHandle *ui.Handle
	zeroOffset  ui.Point
	pressActive bool
	canceled    bool
	tracking    bool
	dragging    bool
	startPtr    *bool
	startVal    bool
	startPos    float32
	accumDX     float32
	dragPos     float32
}

// SwitchOptions styles a native immediate-setting switch. Label is its caller-
// localized accessible name and tooltip. Text and icons are decoration, never
// the value. Fully transparent OnColor and OffColor select the theme accent
// and inset surface, respectively.
// Custom track colors draw opaque.
// Icons normally sit in the thumb; TrackIcon puts them beside it in the track.
// Busy blocks input and shows progress in the thumb without asserting success.
type SwitchOptions struct {
	Label                                 string
	OnColor, OffColor                     ui.Color
	OnIcon, OffIcon                       *ui.SVG
	OnText, OffText                       string
	TrackIcon                             bool
	Disabled, Invalid, Busy, ReduceMotion bool
}

// Switch edits caller-owned state through native click/Space, focus and switch
// accessibility. Key before construction. Observe OnChange; do not toggle again.
// An immediate value change is an intent, not a receipt of persistence.
func Switch(c *ui.Context, on *bool, o SwitchOptions) ui.Element {
	tok := theme.TokensOf(c)
	width := switchWidth(c, o)
	e, unavailable, drag := switchInput(c, tok, on, o, o.Label, width, true)
	e.Width(width).MinHeight(36).AlignSelf(ui.Start).Center()
	e.Children(func() { switchFace(c, e, tok, *on, unavailable, o, width, drag) })
	return e
}

func switchInput(c *ui.Context, tok theme.Tokens, on *bool, o SwitchOptions, tooltip string, width float32, allowDragEverywhere bool) (ui.Element, bool, *switchDragState) {
	var e ui.Element
	if o.Busy {
		e = ui.Row(c).Role(ui.RoleSwitch).Checked(*on).AccessDisabled(true)
	} else {
		e = choiceinput.Switch(c, on, o.Disabled)
	}
	e.Label(o.Label).Disabled(o.Disabled)
	unavailable := e.IsDisabled()
	// A closing keyboard tooltip can return focus to its opener.
	if tooltip != "" && (!o.Busy || !e.Focused()) {
		e.Tooltip(tooltip)
	}
	if o.Busy {
		lockBusyInput(c, e)
	}
	tok.ConfigureFocusRing(e, o.Invalid)
	drag := updateSwitchDrag(c, e, on, unavailable, o.Busy, width, allowDragEverywhere)
	return e.DimDisabled(false).
		Invalid(o.Invalid).Busy(o.Busy).Radius(theme.RadiusPill).Shrink(0), unavailable, drag
}

func updateSwitchDrag(c *ui.Context, owner ui.Element, on *bool, unavailable, busy bool, width float32, allowDragEverywhere bool) *switchDragState {
	st := ui.Local(owner, switchDragKey{}, func() switchDragState { return switchDragState{} })
	if allowDragEverywhere {
		st.trackHandle = nil
	} else {
		st.trackHandle = handlepool.Local(c, owner, switchTrackHandleKey{})
	}
	if on == nil || unavailable || busy {
		if st.pressActive || owner.Pressed() {
			st.pressActive = true
			st.canceled = true
		} else {
			st.pressActive = false
			st.canceled = false
			st.startPtr = nil
		}
		st.tracking = false
		st.dragging = false
		st.accumDX = 0
		return st
	}

	// Zero-size rigid Draggable keeps layout untouched while suppressing native
	// SwitchBase clicks once pointer movement crosses MyGo's drag threshold.
	owner.Draggable(&st.zeroOffset, ui.DraggableOptions{
		Axis:   ui.Horizontal,
		Bounds: &ui.Rect{},
		Rigid:  true,
	})

	visible := switchVisibleForDrag(c, owner)
	travel := max(float32(1), width-switchThumbSize-4)
	dir := float32(1)
	if c.Direction() == ui.RightToLeft {
		dir = -1
	}

	dx, dy, held := owner.Dragged()
	if held {
		if !st.pressActive {
			st.pressActive = true
			st.startPtr = on
			st.startVal = *on
			st.canceled = false
			if visible && (allowDragEverywhere || pointerStartedNearTrack(c, owner, st.trackHandle, dx, dy)) {
				st.tracking = true
				st.dragging = false
				st.accumDX = 0
				if *on {
					st.startPos = 1
				} else {
					st.startPos = 0
				}
				st.dragPos = st.startPos
			} else {
				st.canceled = true
				st.tracking = false
				st.dragging = false
				st.accumDX = 0
			}
		}
		if st.canceled || !visible || on != st.startPtr || *on != st.startVal {
			st.canceled = true
			st.tracking = false
			st.dragging = false
			st.accumDX = 0
			return st
		}
		if st.tracking {
			st.accumDX += dx
			if owner.Dragging() {
				st.dragging = true
				p := st.startPos + dir*st.accumDX/travel
				st.dragPos = max(float32(0), min(float32(1), p))
			}
		}
		return st
	}

	if _, _, ended := owner.DragEnded(); ended && st.dragging && !st.canceled && !owner.PressCanceled() {
		if visible && on == st.startPtr && *on == st.startVal {
			wantOn := st.dragPos >= 0.5
			if wantOn != *on {
				targetPtr := on
				startVal := st.startVal
				// Register before returning owner so MyGo filters late Disabled
				// modifiers on the completed tree and runs this commit ahead of
				// host OnChange observers.
				owner.SetChanged()
				owner.OnChange(func() {
					if *targetPtr == startVal {
						*targetPtr = wantOn
					}
				})
			}
		}
	}

	if owner.Pressed() {
		st.pressActive = true
		st.canceled = true
	} else {
		st.pressActive = false
		st.canceled = false
		st.startPtr = nil
	}
	st.tracking = false
	st.dragging = false
	st.accumDX = 0
	return st
}

func switchVisibleForDrag(c *ui.Context, owner ui.Element) bool {
	if c.WindowHidden() || !c.WindowActive() || !owner.InView() {
		return false
	}
	lb := owner.LayoutBounds()
	return lb.W > 0 && lb.H > 0
}

func pointerStartedNearTrack(c *ui.Context, owner ui.Element, trackHandle *ui.Handle, dx, dy float32) bool {
	if trackHandle == nil {
		return false
	}
	tb := trackHandle.Bounds(c)
	ob := owner.Bounds()
	if tb.W <= 0 || tb.H <= 0 || ob.W <= 0 || ob.H <= 0 {
		return false
	}
	px, py, _ := owner.PointerPosition()
	startX, startY := px-dx, py-dy
	localX := tb.X - ob.X
	localY := tb.Y - ob.Y
	const apronX, apronY float32 = 6, 8
	return startX >= localX-apronX && startX <= localX+tb.W+apronX &&
		startY >= localY-apronY && startY <= localY+tb.H+apronY
}

func switchFace(c *ui.Context, owner ui.Element, tok theme.Tokens, on, unavailable bool, o SwitchOptions, width float32, drag *switchDragState) ui.Element {
	active, onInk := tok.Action.Primary, tok.Action.OnPrimary
	onThumb := onInk
	inactive, offInk, offThumb := tok.Surface.Inset, tok.Text.Primary, tok.Border.Control
	if tok.Traits.FlatRestingSurfaces {
		if o.OnColor.A == 0 {
			active, onInk, onThumb = tok.Text.Primary, tok.Surface.Canvas, tok.Surface.Canvas
		}
		if o.OffColor.A == 0 {
			inactive, offThumb = tok.Surface.Canvas, tok.Text.Muted
		}
	}
	if o.OnColor.A != 0 || active.A != 255 {
		if o.OnColor.A != 0 {
			active = o.OnColor
		}
		active, onInk = checkbox.StateColors(c, active)
		onThumb = switchOnThumbColor(tok, active, onInk)
	}
	if o.OffColor.A != 0 {
		inactive, offInk = checkbox.StateColors(c, o.OffColor)
		offThumb = switchOnThumbColor(tok, inactive, offInk)
	}

	reduced := motion.Reduced(c, o.ReduceMotion)
	dragging := drag != nil && drag.dragging && !unavailable && !o.Busy
	dragPos := float32(0)
	if dragging {
		dragPos = drag.dragPos
	}
	displayOn := on
	if dragging {
		displayOn = dragPos >= 0.5
	}
	text, glyph := o.OffText, o.OffIcon
	if displayOn {
		text, glyph = o.OnText, o.OnIcon
	}

	var trackContent func(c *ui.Context, ink ui.Color)
	if text != "" || o.TrackIcon && glyph != nil {
		trackContent = func(c *ui.Context, ink ui.Color) {
			start := float32(26)
			if displayOn {
				start = 6
			}
			ui.Row(c).Absolute().Start(start).Top(0).Height(switchTrackHeight).Gap(4).AlignItems(ui.Center).Children(func() {
				if o.TrackIcon && glyph != nil {
					ui.Icon(c, glyph).Size(14, 14).TextColor(ink).AccessHidden(true)
				}
				if text != "" {
					ui.Text(c, text).FontSize(tok.Typography.Caption).TextColor(ink).SingleLine().AccessHidden(true)
				}
			})
		}
	}

	var thumbContent func(c *ui.Context, ink ui.Color)
	if o.Busy || (!o.TrackIcon && glyph != nil) {
		thumbContent = func(c *ui.Context, ink ui.Color) {
			if o.Busy {
				if reduced {
					ui.Icon(c, icons.LoaderCircle()).Size(14, 14).TextColor(ink).AccessHidden(true)
				} else {
					busyArc(c, ink)
				}
			} else if !o.TrackIcon && glyph != nil {
				ui.Icon(c, glyph).Size(14, 14).TextColor(ink).AccessHidden(true)
			}
		}
	}

	track := choiceface.SwitchTrack(c, owner, choiceface.SwitchTrackOptions{
		Width:        width,
		Height:       switchTrackHeight,
		ThumbSize:    switchThumbSize,
		On:           on,
		Pressed:      owner.Pressed(),
		Dragging:     dragging,
		DragPos:      dragPos,
		Busy:         o.Busy,
		Disabled:     unavailable,
		ReduceMotion: o.ReduceMotion,
		Colors: func(pos float32) choiceface.SwitchColors {
			if unavailable {
				return choiceface.SwitchColors{
					Track:           tok.Disabled.Surface,
					Thumb:           tok.Disabled.Icon,
					Edge:            tok.Disabled.Border,
					ContentInk:      tok.Disabled.Text,
					ThumbContentInk: tok.Disabled.Surface,
				}
			}
			trackColor := inactive.Mix(active, pos)
			backdrop := theme.Composite(trackColor, tok.Surface.Canvas)
			ink, thumb := switchInks(backdrop, offInk, offThumb, onInk, onThumb, pos)
			edge := tok.Border.Control.Alpha(1 - pos)
			if o.OffColor.A != 0 {
				edge = ui.Transparent
			}
			if o.Invalid {
				edge = tok.Status.Danger.Mark
			}
			thumbRim := tok.Border.Control
			if tok.Traits.StrokeElevation {
				thumbRim = tok.Text.Primary
			}
			var glow ui.Color
			var thumbShadow theme.ShadowSpec
			if !tok.Traits.SuppressShadows {
				thumbShadow = tok.Shadow.Subtle
				if o.Invalid {
					glow = tok.Status.Danger.Mark
				} else {
					glow = tok.Border.Strong.Mix(active, pos)
				}
			}
			return choiceface.SwitchColors{
				Track:           trackColor,
				Thumb:           thumb,
				Edge:            edge,
				ContentInk:      ink,
				ThumbContentInk: backdrop,
				ThumbRim:        thumbRim,
				ThumbShadow:     thumbShadow,
				PressGlow:       glow,
			}
		},
		TrackContent: trackContent,
		ThumbContent: thumbContent,
	})
	if drag != nil && drag.trackHandle != nil {
		track.Bind(drag.trackHandle)
	}
	return track
}

func switchOnThumbColor(tok theme.Tokens, track, fallbackInk ui.Color) ui.Color {
	white := tok.Status.Neutral.OnFill
	if theme.ContrastRatio(white, track) >= theme.ContrastNonText {
		return white
	}
	return fallbackInk
}

func switchInks(backdrop, offInk, offThumb, onInk, onThumb ui.Color, pos float32) (ink, thumb ui.Color) {
	switch pos {
	case 0:
		return offInk, paintutil.FitInk(offThumb, backdrop, theme.ContrastNonText, offInk)
	case 1:
		return onInk, paintutil.FitInk(onThumb, backdrop, theme.ContrastNonText, onInk)
	default:
		return theme.ContrastInk(backdrop, offInk, onInk), paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
	}
}

func switchWidth(c *ui.Context, o SwitchOptions) float32 {
	t := c.Theme()
	captionSize := theme.TokensOf(c).Typography.Caption
	textWidth := float32(0)
	for _, label := range [2]string{o.OnText, o.OffText} {
		if label == "" {
			continue
		}
		w, _ := c.MeasureText(0, ui.Span{Text: label, Font: t.Font, Size: captionSize})
		textWidth = max(textWidth, w)
	}
	contentWidth := textWidth
	if o.TrackIcon && (o.OnIcon != nil || o.OffIcon != nil) {
		contentWidth += 14
		if textWidth > 0 {
			contentWidth += 4
		}
	}
	return max(float32(44), 24+contentWidth+12)
}
