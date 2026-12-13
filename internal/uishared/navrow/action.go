package navrow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
)

var (
	rowHoverProbeStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(-1),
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
// When row or action is a leaf element (such as ui.Text) that cannot host child
// hover probes, StyleRowAction does not panic and falls back to focus or any
// explicit Hovered/HoverHub source.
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
	var actionProbe ui.Element
	switch {
	case !readers.IsNil(o.Hovered):
		hoveredReader = o.Hovered
	case o.HoverHub != nil:
		hoveredReader = o.HoverHub.Hovered()
	default:
		// Only the topmost probe receives hover. Share that observation
		// across all the row's actions, including their own hit areas.
		hub := overlay.RowHover(row)
		observe := func(in bool) {
			if alive {
				hub.Dispatch(in)
			}
		}
		attachHoverProbe(row, observe)
		actionProbe = attachHoverProbe(action, observe)
		hoveredReader = hub.Hovered()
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

	visible := ui.NewMemo(func() bool {
		if readActive() {
			return true
		}
		if hoveredReader != nil && hoveredReader.Get() {
			return true
		}
		if action.Focused() {
			return true
		}
		if row.Valid() && (row.FocusVisible() || (row.FocusWithin() && !row.Focused())) {
			return true
		}
		return false
	})

	inputEnabled := ui.NewSignal(visible.Peek())
	returning := ui.NewSignal(false)
	var group *rowActions
	pending := false
	ui.Watch(visible.Get, func(vis, _ bool) {
		if !alive || pending || vis == inputEnabled.Peek() {
			return
		}
		// An unhovered press still belongs to the row. Settle both
		// hover probes before changing the pointer target.
		pending = true
		c.Post(func() {
			pending = false
			if alive {
				inputEnabled.Set(visible.Peek())
				if inputEnabled.Peek() && returning.Peek() {
					returning.Set(false)
					group.resumeReverse()
				}
			}
		})
	})

	action.IgnoreInput(func() bool {
		return disabled != nil && disabled.Get() || !inputEnabled.Get() && !returning.Get()
	})
	concealed := func() bool { return !inputEnabled.Get() }
	action.PassThrough(concealed)
	actionProbe.IgnoreInput(concealed)
	action.Style(s.Opacity(func() float32 {
		if visible.Get() {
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

func attachHoverProbe(target ui.Element, onHover func(bool)) (probe ui.Element) {
	if !target.Valid() {
		return
	}
	defer func() { _ = recover() }()
	target.Children(func() {
		probe = ui.Box().
			Style(rowHoverProbeStyle).
			AccessHidden(true).
			DimDisabled(false).
			OnHover(onHover)
	})
	ui.OnCleanup(probe.Remove)
	return probe
}
