package navrow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
)

var (
	// InView skips invisible elements. Changing opacity also makes MyGo
	// refresh visibility after paint without resizing the row.
	rowHoverMarkerStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Invisible(true), s.Opacity(0),
		s.GroupHover(s.Invisible(false), s.Opacity(1)),
	)
	actionDisabledProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	releaseObserverStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(100),
	)
)

// RowActionOptions configures optional hover, availability, and guarded
// activation callbacks for RowAction and StyleRowAction without clobbering row
// or action handlers.
type RowActionOptions struct {
	// Active keeps the inline action visible while feedback or an undo window
	// is in progress. Takes precedence over static active flags when non-nil.
	Active ui.Reader[bool]
	// HoverHub observes pointer hover across row and its descendants via a
	// shared non-clobbering hub.
	HoverHub *overlay.HoverHub
	// Hovered supplies an explicit hover reader. Takes precedence over HoverHub.
	Hovered ui.Reader[bool]
	// Disabled supplies a synchronous disabled reader for the action control in
	// addition to automatic paint-time ancestor disabled probing.
	Disabled ui.Reader[bool]
	// OnClick registers an activation handler guarded against pre-frame
	// ancestor-disable releases (including under KeepFocus) without touching
	// caller-owned action.Disabled state.
	OnClick func()
}

// RowAction builds a quiet icon button that appears while its row is hovered
// or keyboard-focused, or while the action itself has focus. It retains its
// 28-DIP layout slot at rest without intercepting row presses. Tab visits
// actions in reading order from the focused row. Shift+Tab retraces it.
func RowAction[S ui.StringValue](row ui.Element, label S, icon *ui.SVG, opts ...RowActionOptions) ui.Element {
	action := button.IconButton(label, icon, button.Style{Variant: button.Quiet, Size: button.Small})
	return StyleRowAction(row, action, false, opts...)
}

// StyleRowAction applies RowAction's hover reveal and keyboard navigation to an
// existing inline action without overwriting row or action Draw, DrawOver,
// OnHover, ObserveInput, or Disabled slots. Keep the action's layout slot
// allocated at rest. Set active (or opts.Active) while feedback or an undo
// window must remain visible after hover leaves.
//
// Rows without a shared hover source become hover groups. Leaf rows that
// cannot host a group marker use focus or an explicit Hovered/HoverHub source.
func StyleRowAction[B ui.BoolValue](row, action ui.Element, active B, opts ...RowActionOptions) ui.Element {
	if !action.Valid() {
		return action
	}
	readActive, _, _ := boolSource(active)
	return styleRowAction(row, action, readActive, opts...)
}

func styleRowAction(row, action ui.Element, readActive func() bool, opts ...RowActionOptions) ui.Element {
	var o RowActionOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	if !readers.IsNil(o.Active) {
		readActive = o.Active.Get
	}

	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var hoveredReader ui.Reader[bool]
	switch {
	case !readers.IsNil(o.Hovered):
		hoveredReader = o.Hovered
	case o.HoverHub != nil:
		hoveredReader = o.HoverHub.Hovered()
	default:
		hoveredReader = overlay.RowHover(row)
	}
	// Track the whole row even when a button border or a nested control
	// takes the pointer. A hit target that hides itself on leave can keep
	// swapping hover with the row under a stationary pointer.
	var markerInView, windowHidden ui.Reader[bool]
	if hoveredReader == nil {
		if marker, ok := paintutil.PassiveCanvas(row, rowHoverMarkerStyle); ok {
			row.Group()
			ui.OnCleanup(marker.Remove)
			markerInView = marker.InView(ui.InViewOptions{})
			windowHidden = c.WindowHidden()
		}
	}

	disabled := o.Disabled
	if readers.IsNil(disabled) {
		disabled = nil
	}
	if o.OnClick != nil {
		var paintedDisabled bool
		if probe, ok := tryMountPassiveCanvas(action, actionDisabledProbeStyle); ok {
			probe.Draw(func(p *ui.Painter, _ ui.Rect) {
				if alive {
					paintedDisabled = p.Disabled()
				}
			})
		}
		unavailable := func() bool { return paintedDisabled || disabled != nil && disabled.Peek() }
		guard := attachActionReleaseGuard(action, unavailable)
		action.OnClick(func() {
			if alive && !guard.consumeBlocked() && !unavailable() {
				o.OnClick()
			}
		})
	}

	type visibility struct{ shown, marked bool }
	state := ui.NewMemo(func() visibility {
		marked := markerInView != nil && markerInView.Get() && !windowHidden.Get()
		shown := marked || readActive() || hoveredReader != nil && hoveredReader.Get()
		if !shown {
			shown = action.Focused() || row.Valid() && (row.FocusVisible() || row.FocusWithin() && !row.Focused())
		}
		return visibility{shown: shown, marked: marked}
	})

	inputEnabled := ui.NewSignal(state.Peek().shown)
	returning := ui.NewSignal(false)
	var group *rowActions
	pending := false
	syncInput := func() {
		pending = false
		if !alive {
			return
		}
		inputEnabled.Set(state.Peek().shown)
		if inputEnabled.Peek() && returning.Peek() {
			returning.Set(false)
			group.resumeReverse()
		}
	}
	ui.Watch(state.Get, func(now, was visibility) {
		if !alive || pending || now.shown == inputEnabled.Peek() {
			return
		}
		// The marker reports after paint. Other changes can happen during
		// a press or a focus transfer, which must finish before we retarget.
		if now.marked != was.marked {
			syncInput()
			return
		}
		pending = true
		c.Post(syncInput)
	})

	action.IgnoreInput(func() bool {
		return disabled != nil && disabled.Get() || !inputEnabled.Get() && !returning.Get()
	})
	action.PassThrough(func() bool { return !inputEnabled.Get() })
	action.Style(s.Opacity(func() float32 {
		if state.Get().shown {
			return 1
		}
		return 0
	}))

	if row.Valid() {
		group = bindActionKeys(row, &rowAction{el: action, disabled: disabled, input: inputEnabled, returning: returning})
	}

	return action
}

type actionReleaseGuard struct {
	obsMounted     bool
	releaseFromPtr bool
	enabledRelease bool
	fallbackBlock  bool
}

func attachActionReleaseGuard(el ui.Element, knownDisabled func() bool) *actionReleaseGuard {
	g := &actionReleaseGuard{}
	if !el.Valid() {
		return g
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	// Mount an inert observer child (non-clickable so hitIn skips it, non-pass
	// so deepHit hits it) to leverage MyGo's synchronous flagDisabled check in
	// ObserveInput without clobbering el.ObserveInput.
	func() {
		defer func() { _ = recover() }()
		el.Children(func() {
			ui.Box().
				Style(releaseObserverStyle).
				AccessHidden(true).
				DimDisabled(false).
				ObserveInput(func(ev ui.InputEvent) {
					if !alive {
						return
					}
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button == 0 {
							g.releaseFromPtr = false
							g.enabledRelease = false
							g.fallbackBlock = false
						}
					case ui.InputPointerUp:
						if ev.Button == 0 && !ev.Canceled {
							g.enabledRelease = true
						}
					}
				})
			g.obsMounted = true
		})
	}()

	var pointerPressed bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				g.releaseFromPtr = false
				g.enabledRelease = false
				g.fallbackBlock = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPressed := pointerPressed
			pointerPressed = false
			r := el.LayoutBounds()
			inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			if !wasPressed || !inBounds {
				g.releaseFromPtr = false
				g.enabledRelease = false
				g.fallbackBlock = false
				return
			}
			if g.obsMounted {
				g.releaseFromPtr = true
			} else if knownDisabled != nil && knownDisabled() {
				g.fallbackBlock = true
			}
			c.Post(func() {
				if alive {
					g.releaseFromPtr = false
					g.enabledRelease = false
					g.fallbackBlock = false
				}
			})
		case ui.PointerCancel:
			pointerPressed = false
			g.releaseFromPtr = false
			g.enabledRelease = false
			g.fallbackBlock = false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		g.releaseFromPtr = false
		g.enabledRelease = false
		g.fallbackBlock = false
		return false
	})
	return g
}

func (g *actionReleaseGuard) consumeBlocked() bool {
	if g == nil {
		return false
	}
	if g.releaseFromPtr {
		ok := g.enabledRelease
		g.releaseFromPtr = false
		g.enabledRelease = false
		return !ok
	}
	if g.fallbackBlock {
		g.fallbackBlock = false
		return true
	}
	return false
}
