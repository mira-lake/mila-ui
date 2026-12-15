package numberinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AutoValueOptions configures AutoValue, a click-to-edit text input with an
// automatic resting value and an optional click-time seed prefix.
//
// An empty bound value represents automatic mode: the resting control shows
// AutoValue alongside an optional quiet BadgeLabel (such as "Auto") without
// mutating value. Clicking (or pressing Enter/Space while focused) switches
// in-place to a focused native TextInputBase seeded with SeedText and the caret
// placed at the end with no selection. Leaving the draft empty or unchanged
// from SeedText reverts value to "" and returns to automatic mode on blur or
// submit. When a custom value is set, a compact trailing button resets value
// back to automatic mode.
// Disable the control by chaining Disabled on the returned element or an ancestor.
type AutoValueOptions struct {
	Label       prop.Text
	AutoValue   prop.Text
	BadgeLabel  prop.Text
	SeedText    prop.Text
	Placeholder prop.Text
	ResetLabel  prop.Text
	Icon        func() *ui.SVG
	Size        theme.ControlSize
	Appearance  input.Appearance
	Monospace   bool
	MaxLength   int
	ReadOnly    prop.Bool
	Invalid     prop.Bool
	OnChange    func(string)
	OnSubmit    func(string)
}

var autoRootBase = s.Of(
	s.Width(s.Fill),
	s.MinWidth(0),
)

type autoPendingBlur struct {
	active       bool
	edGen        uint64
	availSession uint64
	draft        string
}

type autoCtrl struct {
	c       *ui.Context
	o       AutoValueOptions
	value   *ui.Signal[string]
	core    inputcore.AutoValueState
	alive   bool
	reduced ui.Reader[bool]

	tokens      ui.Reader[*theme.Tokens]
	disabled    ui.Reader[bool]
	readOnly    ui.Reader[bool]
	invalid     ui.Reader[bool]
	unavailable *ui.Memo[bool]
	showEditor  *ui.Memo[bool]
	inView      ui.Reader[bool]
	winHidden   ui.Reader[bool]

	stateRev *ui.Signal[uint64]
	editGen  *ui.Signal[uint64]
	draft    *ui.Signal[string]
	hovered  *ui.Signal[bool]

	frame     ui.Element
	triggerEl ui.Element
	blurProbe inputframe.BlurProbe

	everInView   bool
	availSession uint64
	pendingBlur  autoPendingBlur
	tabBlurArmed bool
}

func (a *autoCtrl) bumpState() {
	if !a.alive {
		return
	}
	if a.draft.Peek() != a.core.Draft {
		a.draft.Set(a.core.Draft)
	}
	if eg := a.core.EditorGen(); a.editGen.Peek() != eg {
		a.editGen.Set(eg)
	}
	a.stateRev.Set(a.stateRev.Peek() + 1)
}

func (a *autoCtrl) isOffscreenNow() bool {
	if a.inView.Peek() {
		a.everInView = true
		return false
	}
	return a.everInView || (a.frame.Valid() && a.frame.LayoutBounds().W > 0)
}

func (a *autoCtrl) liveActive() bool {
	if !a.alive || a.disabled.Peek() || a.readOnly.Peek() || a.winHidden.Peek() {
		return false
	}
	return !a.isOffscreenNow()
}

func (a *autoCtrl) applyEffective(next string, changed bool) {
	if a.value.Peek() != next {
		a.value.Set(next)
	}
	a.bumpState()
	if changed && a.o.OnChange != nil {
		a.o.OnChange(next)
	}
}

func (a *autoCtrl) commitPendingBlur(pb autoPendingBlur) {
	if !pb.active || !a.alive || !a.liveActive() {
		return
	}
	if a.availSession != pb.availSession {
		return
	}
	if !a.core.Editing() || a.core.EditorGen() != pb.edGen {
		return
	}
	a.core.Draft = pb.draft
	final, changed, ok := a.core.FinishEdit(a.value.Peek(), pb.edGen, false)
	if ok {
		a.applyEffective(final, changed)
	}
}

// AutoValue builds a fixed-height click-to-edit input that displays a resting
// automatic value when value is empty and transitions in-place to a native
// TextInputBase seeded with o.SeedText (caret at end, no selection) on click.
// Passing a nil value creates a local fallback draft.
func AutoValue(value *ui.Signal[string], o AutoValueOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		value = ui.NewSignal("")
	}

	root := ui.Box().BaseStyle(autoRootBase).DimDisabled(false)
	a := &autoCtrl{
		c:            c,
		o:            o,
		value:        value,
		alive:        true,
		reduced:      motion.Reduced(),
		tokens:       paintutil.ObserveTheme(root),
		disabled:     paintutil.EffectiveDisabled(root),
		readOnly:     inputframe.PropBoolReader(o.ReadOnly),
		invalid:      inputframe.PropBoolReader(o.Invalid),
		inView:       root.InView(ui.InViewOptions{}),
		winHidden:    c.WindowHidden(),
		availSession: 1,
	}
	ui.OnCleanup(func() { a.alive = false })

	a.core.SyncHost(value.Peek(), false)
	a.stateRev = ui.NewSignal(uint64(1)).OwnedWrite()
	a.editGen = ui.NewSignal(a.core.EditorGen()).OwnedWrite()
	a.draft = ui.NewSignal(a.core.Draft).OwnedWrite()
	a.hovered = ui.NewSignal(false).OwnedWrite()

	a.unavailable = ui.NewMemo(func() bool {
		dis := a.disabled.Get()
		ro := a.readOnly.Get()
		hid := a.winHidden.Get()
		iv := a.inView.Get()
		if iv {
			a.everInView = true
		}
		return dis || ro || hid || (a.everInView && !iv)
	})
	a.showEditor = ui.NewMemo(func() bool {
		_ = a.stateRev.Get()
		return !a.unavailable.Get() && a.core.Editing()
	})

	a.blurProbe = inputframe.AttachBlurProbe(root, &a.alive, func(dis bool) {
		if !a.pendingBlur.active {
			return
		}
		pb := a.pendingBlur
		a.pendingBlur.active = false
		if !dis {
			c.Post(func() { a.commitPendingBlur(pb) })
		}
	})

	// Reconcile external host writes and availability transitions. Use nil
	// equality so a same-batch OnChange rejection restoring the previous value
	// still runs SyncHost and keeps LastBound aligned with the host signal.
	wasUnavail := a.unavailable.Peek()
	syncInit := false
	var syncRev uint64
	var curVal string
	var curUnavail bool
	readers.WatchFunc(func() uint64 {
		curVal = value.Get()
		curUnavail = a.unavailable.Get()
		syncRev++
		return syncRev
	}, func(_, _ uint64) {
		if !a.alive {
			return
		}
		if !syncInit {
			syncInit = true
			return
		}
		if curUnavail != wasUnavail {
			wasUnavail = curUnavail
			if curUnavail {
				a.pendingBlur.active = false
			}
			a.availSession++
		}
		prevEditing := a.core.Editing()
		prevGen := a.core.EditorGen()
		a.core.SyncHost(curVal, curUnavail)
		if prevEditing != a.core.Editing() || prevGen != a.core.EditorGen() {
			a.pendingBlur.active = false
			a.bumpState()
		}
	}, nil)

	app := inputframe.Appearance(o.Appearance)
	state := inputframe.FieldState{
		Size: o.Size, Appearance: app,
		Tokens: a.tokens, Disabled: a.disabled,
		ReadOnly: a.readOnly, Invalid: a.invalid,
	}

	root.Children(func() {
		a.frame = inputframe.NewFieldFrame()
		paintutil.HoverLayer(a.frame, 0, func(h bool) {
			if a.alive {
				a.hovered.Set(h)
			}
		}, nil)

		inputframe.BindFrame(a.frame, o.Size, func() inputframe.FieldFrame {
			f := state.Frame(a.frame, false, s.Color{})
			f.Radius = inputframe.EffectiveControlRadius(f.Tokens, o.Size, f.Appearance, false)
			if f.Appearance != inputframe.Borderless && !f.Invalid && !f.FocusWithin && !f.FilledQuiet &&
				!a.unavailable.Get() && !a.showEditor.Get() && a.hovered.Get() {
				f.Edge = f.Tokens.Border.Strong
			}
			return f
		})

		a.frame.Children(func() {
			if o.Icon != nil {
				ui.Show(func() bool { return o.Icon() != nil }, func() {
					state.AffixRow(true, func() { state.AffixIcon(o.Icon) })
				})
			}
			ui.Show(a.showEditor, func() { a.mountEditor(state) }, func() { a.mountDisplay() })
		})
	})

	return root
}
