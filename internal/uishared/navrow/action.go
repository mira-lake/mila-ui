package navrow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
)

// InView skips invisible elements. Changing opacity also makes MyGo
// refresh visibility after paint without resizing the row.
var rowHoverMarkerStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.Invisible(true), s.Opacity(0),
	s.GroupHover(s.Invisible(false), s.Opacity(1)),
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
	readActive, _, _ := readers.MemoBool(active)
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
	var markerGate *overlay.AvailabilityGate
	if hoveredReader == nil {
		if marker, ok := paintutil.PassiveCanvas(row, rowHoverMarkerStyle); ok {
			row.Group()
			ui.OnCleanup(marker.Remove)
			markerGate = overlay.TrackAvailability(marker, o.Disabled, nil)
		}
	}

	disabled := o.Disabled
	if readers.IsNil(disabled) {
		disabled = nil
	}
	if o.OnClick != nil {
		mount.BindAvailableRootClick(action, disabled, o.OnClick)
	}

	const (
		visible = 1 << iota
		hovered
		focused
	)
	state := readers.Memo(func() int {
		marked := false
		if markerGate != nil {
			a := markerGate.Get()
			marked = a.InView && a.CanAnimate()
		}
		shown := marked || readActive() || hoveredReader != nil && hoveredReader.Get()
		if !shown {
			shown = action.Focused() || row.Valid() && (row.FocusVisible() || row.FocusWithin() && !row.Focused())
		}
		var flags int
		if shown {
			flags |= visible
		}
		if marked {
			flags |= hovered
		}
		if row.Valid() && row.FocusVisible() && row.Focused() {
			flags |= focused
		}
		return flags
	})

	inputEnabled := ui.NewSignal(state.Peek()&visible != 0)
	returning := ui.NewSignal(false)
	var group *rowActions
	var pending, reverse bool
	syncInput := func() {
		redirect := reverse
		pending, reverse = false, false
		if !alive {
			return
		}
		inputEnabled.Set(state.Peek()&visible != 0)
		if inputEnabled.Peek() && returning.Peek() {
			returning.Set(false)
			if redirect {
				group.resumeReverse()
			}
		}
	}
	readers.WatchInt(state.Get, func(now, was int) {
		if !alive {
			return
		}
		// Finish the row's native focus binding before redirecting focus
		// to the last surviving action, even when it was already visible.
		resume := now&focused != 0 && returning.Peek()
		// Shift may change before the posted focus transfer runs.
		if now&focused != was&focused {
			reverse = resume && c.Modifiers() == ui.Shift
		}
		if pending || !resume && (now&visible != 0) == inputEnabled.Peek() {
			return
		}
		// The marker reports after paint. Other changes can happen during
		// a press or a focus transfer, which must finish before we retarget.
		if !resume && now&hovered != was&hovered {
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
		if state.Get()&visible != 0 {
			return 1
		}
		return 0
	}))

	if row.Valid() {
		group = bindActionKeys(row, &rowAction{el: action, disabled: disabled, input: inputEnabled, returning: returning})
	}

	return action
}
