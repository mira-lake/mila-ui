package numberinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/input"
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
// placed at the end with no selection. A blank draft or one matching SeedText after
// trimming surrounding whitespace from both restores automatic mode on blur
// or submit. When a custom value is set, a compact trailing button resets value
// back to automatic mode.
// Disable the control by chaining Disabled on the returned element or an ancestor.
type AutoValueOptions struct {
	// Label sets the accessible name for both the automatic display trigger and native editor.
	Label prop.Text
	// AutoValue supplies the resting automatic display text shown when the bound value is empty.
	AutoValue prop.Text
	// BadgeLabel supplies an optional quiet tag (such as "Auto") displayed alongside AutoValue in automatic mode.
	BadgeLabel prop.Text
	// SeedText supplies optional prefix text pre-populated when entering edit mode from automatic mode.
	SeedText prop.Text
	// Placeholder sets hint text shown in the native editor when the draft is empty.
	Placeholder prop.Text
	// ResetLabel overrides the accessible label of the trailing reset-to-auto button.
	ResetLabel prop.Text
	// Icon renders an optional leading icon inside the field frame.
	Icon func() *ui.SVG
	// Size selects the control height and typography density; zero defaults to theme.ControlMedium.
	Size theme.ControlSize
	// Appearance selects the resting field surface style; zero defaults to input.Outlined.
	Appearance input.Appearance
	// Monospace renders the display and editor values using the theme's monospace font.
	Monospace bool
	// MaxLength limits user input in UTF-16 code units. Nonpositive values leave it unbounded.
	MaxLength int
	// ReadOnly prevents entering edit mode and hides the reset button; the resting display does not mount a selectable native editor.
	ReadOnly prop.Bool
	// Invalid marks the control as invalid for border, focus ring, and accessibility state.
	Invalid prop.Bool
	// OnChange runs after a user edit or reset commits a changed value.
	OnChange func(string)
	// OnSubmit runs when the user submits the native editor with Enter.
	OnSubmit func(string)
}

var autoRootBase = s.Of(
	s.Width(s.Fill),
	s.MinWidth(0),
)

type autoPendingBlur struct {
	posted       bool
	edGen        uint64
	availSession uint64
	draft        string
}

type autoPendingSubmit struct {
	availSession uint64
	editorGen    uint64
	final        string
	painted      bool
}

type autoCtrl struct {
	c     *ui.Context
	o     AutoValueOptions
	value *ui.Signal[string]
	core  inputcore.AutoValueState
	alive bool

	tokens      ui.Reader[*theme.Tokens]
	disabled    ui.Reader[bool]
	hostDisNow  func() bool
	readOnly    ui.Reader[bool]
	invalid     ui.Reader[bool]
	unavailable *ui.Memo[bool]
	showEditor  *ui.Memo[bool]
	inView      ui.Reader[bool]
	winHidden   ui.Reader[bool]

	stateRev    *ui.Signal[uint64]
	editGen     *ui.Signal[uint64]
	draft       *ui.Signal[string]
	hovered     *ui.Signal[bool]
	submitCheck *ui.Signal[bool]

	frame     ui.Element
	triggerEl ui.Element
	blurProbe inputframe.BlurProbe

	everInView    bool
	availSession  uint64
	pendingBlur   *autoPendingBlur
	pendingSubmit *autoPendingSubmit
	tabBlurArmed  bool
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

func (a *autoCtrl) disabledNow() bool {
	return !a.alive || a.hostDisNow()
}

func (a *autoCtrl) liveActive() bool {
	if !a.alive || a.disabledNow() || a.readOnly.Peek() || a.winHidden.Peek() {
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

func (a *autoCtrl) clearPendingSubmit() {
	a.pendingSubmit = nil
	if a.submitCheck != nil && a.submitCheck.Peek() {
		a.submitCheck.Set(false)
	}
}

func (a *autoCtrl) submitValid(startAvail, finishedGen uint64, final string) bool {
	if !a.alive || a.o.OnSubmit == nil || !a.frame.Valid() || !a.liveActive() {
		return false
	}
	if a.availSession != startAvail || a.core.EditorGen() != finishedGen {
		return false
	}
	return a.value.Peek() == final
}

func (a *autoCtrl) commitPendingBlur(pb *autoPendingBlur) {
	if !a.liveActive() {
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
	disabled, hostDisNow := mount.ObserveHostDisabled(root)
	a := &autoCtrl{
		c:            c,
		o:            o,
		value:        value,
		alive:        true,
		tokens:       paintutil.ObserveTheme(root),
		disabled:     disabled,
		hostDisNow:   hostDisNow,
		readOnly:     inputframe.PropBoolReader(o.ReadOnly),
		invalid:      inputframe.PropBoolReader(o.Invalid),
		inView:       root.InView(ui.InViewOptions{}),
		winHidden:    c.WindowHidden(),
		availSession: 1,
	}
	ui.OnCleanup(func() {
		a.alive = false
		a.pendingBlur = nil
		a.pendingSubmit = nil
	})

	a.core.SyncHost(value.Peek(), false)
	a.stateRev = ui.NewSignal(uint64(1)).OwnedWrite()
	a.editGen = ui.NewSignal(a.core.EditorGen()).OwnedWrite()
	a.draft = ui.NewSignal(a.core.Draft).OwnedWrite()
	a.hovered = ui.NewSignal(false).OwnedWrite()
	a.submitCheck = ui.NewSignal(false).OwnedWrite()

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
		if ps := a.pendingSubmit; ps != nil {
			if dis {
				a.clearPendingSubmit()
			} else {
				ps.painted = true
			}
		}
		pb := a.pendingBlur
		if pb == nil {
			return
		}
		if dis {
			a.pendingBlur = nil
			return
		}
		if pb.posted {
			return
		}
		pb.posted = true
		c.Post(func() {
			if a.pendingBlur == pb {
				a.pendingBlur = nil
				a.commitPendingBlur(pb)
			}
		})
	})

	// Reconcile external host writes and availability transitions. Use nil
	// equality so a same-batch OnChange rejection restoring the previous value
	// still runs SyncHost and keeps LastBound aligned with the host signal.
	wasUnavail := a.unavailable.Peek()
	mounted := false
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
		if !mounted {
			return
		}
		if curUnavail != wasUnavail {
			wasUnavail = curUnavail
			if curUnavail {
				a.pendingBlur = nil
				a.clearPendingSubmit()
			}
			a.availSession++
		}
		prevEditing := a.core.Editing()
		prevGen := a.core.EditorGen()
		a.core.SyncHost(curVal, curUnavail)
		if prevEditing != a.core.Editing() || prevGen != a.core.EditorGen() {
			a.pendingBlur = nil
			a.clearPendingSubmit()
			a.bumpState()
		}
	}, nil)
	mounted = true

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
			if f.Appearance != inputframe.Borderless && !f.Invalid && !f.FocusWithin && f.Appearance != inputframe.Filled &&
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
		ui.Show(a.submitCheck.Get, func() {
			ui.AfterFrame(func() {
				ps := a.pendingSubmit
				a.clearPendingSubmit()
				if ps == nil || !ps.painted || !a.submitValid(ps.availSession, ps.editorGen, ps.final) {
					return
				}
				a.o.OnSubmit(ps.final)
			})
		})
	})

	return root
}
