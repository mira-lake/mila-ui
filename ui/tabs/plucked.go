package tabs

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// Plucked string reveal and pointer velocity sampling windows.
	pluckedOpenDuration  = 138 * time.Millisecond
	pluckedCloseDuration = 108 * time.Millisecond
	pluckedTouchGuard    = theme.DurationPress
	pluckedVelWindow     = 90 * time.Millisecond
)

var pluckedTimings = tabscore.PluckedTimings{
	OpenDuration:  pluckedOpenDuration,
	CloseDuration: pluckedCloseDuration,
	TouchGuard:    pluckedTouchGuard,
	VelWindow:     pluckedVelWindow,
}

func pluckedSeamColor(o Options, tok theme.Tokens) ui.Color {
	if tok.Traits.StrokeElevation {
		return tok.Border.Hairline
	}
	if o.Compact && tok.Mode == theme.AppearanceDark {
		return tok.Border.Hairline
	}
	return tok.Border.Subtle
}

type tabsPluckedHost struct {
	core         tabscore.PluckedState
	path         ui.Path
	handleInput  func(ui.InputEvent) bool
	observeInput func(ui.InputEvent)
}

func toPointerDevice(pt ui.PointerType) tabscore.PointerDevice {
	switch pt {
	case ui.PointerTouch:
		return tabscore.PointerTouch
	case ui.PointerPen:
		return tabscore.PointerPen
	default:
		return tabscore.PointerMouse
	}
}

// onStripHandleInput passively records real pointer coordinates, continuous
// movement direction, and pointer device type without setting flagTrackPointer
// or intercepting native clicks, drags, or touch scrolling. It returns true
// only once when a genuine pointer move needs to wake an armed post-scroll tab.
func (p *tabsPluckedHost) onStripHandleInput(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerMove:
		return p.core.OnPointerMove(ev.X, ev.Y, ev.Time, pluckedVelWindow)
	case ui.InputPointerDown:
		p.core.OnPointerDown(ev.X, ev.Y, toPointerDevice(ev.Pointer))
		return false
	}
	return false
}

// onStripObserveInput catches PointerUp (including rapid touch taps that press
// and release within a single gesture and canceled presses) at the strip level
// so emulated mouse hover suppression does not depend on tab iteration order or
// whether the pressed tab stayed enabled.
func (p *tabsPluckedHost) onStripObserveInput(ev ui.InputEvent) {
	if ev.Kind != ui.InputPointerUp {
		return
	}
	p.core.OnPointerUp(ev.X, ev.Y, ev.Time)
}

type pluckedColors struct {
	selectedStroke   ui.Color
	selectedWidth    float32
	hoverStroke      ui.Color
	pressedStroke    ui.Color
	inactiveWidth    float32
	disabledSelected ui.Color
}

func resolvePluckedColors(o Options, tok theme.Tokens, mark ui.Color) pluckedColors {
	c := pluckedColors{
		selectedStroke:   mark,
		selectedWidth:    2,
		hoverStroke:      tok.Text.Muted,
		pressedStroke:    tok.Text.Primary,
		inactiveWidth:    1.5,
		disabledSelected: tok.Disabled.Icon,
	}
	if tok.HighContrast {
		c.selectedWidth = 2.25
		c.inactiveWidth = 1.75
	}
	if o.Accent.A != 0 {
		tone := tok.ToneFromSeed(o.Accent)
		c.hoverStroke = paintutil.FitInk(tone.Border, tok.Surface.Canvas, theme.ContrastNonText, tone.Mark)
		c.pressedStroke = tone.Mark
	}
	return c
}

type pluckedDrawSpec struct {
	st        *tabscore.PluckedString
	on        bool
	closable  bool
	strokeCol ui.Color
	strokeW   float32
}

func stepPluckedStrings(
	c *ui.Context,
	local *tabsLocal,
	stripRow, listEl ui.Element,
	elements []ui.Element,
	items []Item,
	selectedIdx int,
	dragFrom int,
	o Options,
	tok theme.Tokens,
	mark ui.Color,
	rtl, reduced, windowHidden bool,
) {
	p := &local.plucked
	if o.Variant != Plucked || len(items) == 0 {
		if p.core.HasState() {
			p.core.Reset()
		}
		return
	}

	now := c.Now()
	colors := resolvePluckedColors(o, tok, mark)
	swingRoom := tabscore.PluckedSwingRoom(o.Compact)

	// Hidden windows clear all transient motion and stop scheduling frames
	// while retaining selected ownership so re-showing never resurrects an old ring.
	if windowHidden {
		p.core.BeginHiddenFrame()
		for i, item := range items {
			p.core.SnapItemHidden(item.ID, selectedIdx >= 0 && selectedIdx == i)
		}
		p.core.Prune(len(items))
		return
	}

	var specsBuf [4]pluckedDrawSpec
	var drawElsBuf [4]ui.Element
	specs := specsBuf[:0]
	drawEls := drawElsBuf[:0]

	// Disabled tabs keep a static muted mark on the selected page and seed
	// current hover snapshots so re-enabling does not pluck under a still cursor.
	if o.Disabled {
		p.core.BeginDisabledFrame()
		for i, item := range items {
			el := elements[i]
			on := selectedIdx >= 0 && selectedIdx == i
			st := p.core.SnapItemDisabled(item.ID, on, el.Hovered())
			if on {
				drawEls = append(drawEls, el)
				specs = append(specs, pluckedDrawSpec{
					st:        st,
					on:        true,
					closable:  item.Closable,
					strokeCol: colors.disabledSelected,
					strokeW:   colors.selectedWidth,
				})
			}
		}
		attachPluckedListDraw(c, listEl, drawEls, specs, &p.path, swingRoom, rtl, true, motion.FramePace{})
		p.core.Prune(len(items))
		return
	}

	if !reduced {
		if p.handleInput == nil {
			p.handleInput = p.onStripHandleInput
		}
		if p.observeInput == nil {
			p.observeInput = p.onStripObserveInput
		}
		stripRow.HandleInput(p.handleInput).ObserveInput(p.observeInput)
	}

	dragging := dragFrom >= 0
	fc := p.core.BeginFrame(now, local.strip.X, rtl, reduced, pluckedTimings)

	var pace motion.FramePace
	if !reduced {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}

	var stripBox tabscore.Rect
	stripMeasured := false
	anyArmed := false
	for i, item := range items {
		el := elements[i]
		// selectedIdx is already resolved after drag suppression in Tabs; only
		// an actively lifted tab hides its string underneath the dragged card.
		on := selectedIdx >= 0 && selectedIdx == i
		st := p.core.PrepareItem(item.ID, on)

		if item.Disabled || el.IsDisabled() {
			p.core.SnapItemDisabledUnselected(st)
			continue
		}

		if dragging {
			if p.core.StepDraggingItem(st, i == dragFrom, on, el.FocusVisible()) {
				continue
			}
		} else {
			hovered := el.Hovered()
			pressed := el.Pressed()
			focusVis := el.FocusVisible()
			var tabBox tabscore.Rect
			hasBounds := false
			if p.core.NeedsInputSample(st, hovered, pressed, focusVis, on, &fc) {
				tabBox = toCoreRect(el.LayoutBounds())
				if !stripMeasured {
					stripBox = toCoreRect(stripRow.LayoutBounds())
					stripMeasured = true
				}
				hasBounds = true
			}
			if p.core.UpdateItem(st, item.Closable, hovered, pressed, focusVis, el.PressCanceled(), on, tabBox, stripBox, hasBounds, theme.SpaceControl, &fc) {
				anyArmed = true
			}
		}

		if !st.VisibleAt(now, on, reduced) {
			continue
		}
		strokeCol, strokeW := colors.hoverStroke, colors.inactiveWidth
		if on {
			strokeCol, strokeW = colors.selectedStroke, colors.selectedWidth
		} else if st.WasPressed() {
			strokeCol = colors.pressedStroke
		}
		drawEls = append(drawEls, el)
		specs = append(specs, pluckedDrawSpec{
			st:        st,
			on:        on,
			closable:  item.Closable,
			strokeCol: strokeCol,
			strokeW:   strokeW,
		})
	}

	attachPluckedListDraw(c, listEl, drawEls, specs, &p.path, swingRoom, rtl, reduced, pace)
	p.core.EndFrame(len(items), anyArmed, stripRow.Hovered())
}

func attachPluckedListDraw(
	c *ui.Context,
	listEl ui.Element,
	drawEls []ui.Element,
	specs []pluckedDrawSpec,
	path *ui.Path,
	swingRoom float32,
	rtl, reduced bool,
	pace motion.FramePace,
) {
	if !listEl.Valid() || len(specs) == 0 {
		return
	}
	listEl.DrawOver(func(painter *ui.Painter, listRect ui.Rect) {
		if !listEl.Valid() {
			return
		}
		lb := listEl.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			return
		}
		t := painter.Now()
		vis := painter.Visible()
		needFrame := false
		for i, sp := range specs {
			el := drawEls[i]
			if !el.Valid() {
				continue
			}
			tb := el.LayoutBounds()
			if tb.W <= 0 || tb.H <= 0 {
				continue
			}
			r := ui.Rect{
				X: listRect.X + (tb.X - lb.X),
				Y: listRect.Y + (tb.Y - lb.Y),
				W: tb.W,
				H: tb.H,
			}
			paintBox := ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H + swingRoom}
			if !paintutil.VisibleOverlap(paintBox, vis) {
				continue
			}
			stroke := tabscore.EvalPluckedStroke(toCoreRect(r), theme.SpaceControl, sp.closable, rtl, sp.st, t, sp.on, reduced)
			if stroke.Draw {
				path.Reset().Cap(ui.RoundCap).MoveTo(stroke.X0, stroke.RestY)
				if stroke.Flat {
					path.LineTo(stroke.X1, stroke.RestY)
				} else {
					path.QuadTo(stroke.CtrlX, stroke.CtrlY, stroke.X1, stroke.RestY)
				}
				if stroke.Trim {
					path.Trim(stroke.TrimFrom, stroke.TrimTo)
				}
				painter.StrokePath(path, sp.strokeW, sp.strokeCol)
			}
			if stroke.NeedFrame && paintutil.PaintActive(c, paintBox, vis) {
				needFrame = true
			}
		}
		if needFrame {
			motion.RequestFrame(painter, pace)
		}
	})
}
