package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Appearance changes the resting face, preserving focus and error feedback.
type Appearance uint8

const (
	Outlined Appearance = iota
	Filled
	Underlined
	// Borderless removes the outer frame border, background, and frame
	// focus ring for search or edit fields embedded inside a framed header.
	Borderless
)

// Options describes one native editor and its decorative content.
// Prefix, Suffix and glyphs are not part of the bound editable string.
// Keep value and Reveal with the original host; never bind temporary copies.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	Prefix          string
	PrefixFunc      func() string
	Suffix          string
	SuffixFunc      func() string
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	EndIcon         *ui.SVG
	EndIconFunc     func() *ui.SVG
	Size            theme.ControlSize
	SizeFunc        func() theme.ControlSize
	Appearance      Appearance
	AppearanceFunc  func() Appearance
	// BorderColor customizes the enabled edge when set (s.Color.IsSet()). Invalid state takes priority.
	BorderColor     s.Color
	BorderColorFunc func() s.Color
	Disabled        bool
	DisabledFunc    func() bool
	ReadOnly        bool
	ReadOnlyFunc    func() bool
	Invalid         bool
	InvalidFunc     func() bool
	Password        bool
	PasswordFunc    func() bool
	// Reveal optionally enables an inline visibility button for a local password.
	// It never reads a stored credential or changes the current text.
	Reveal     *ui.Signal[bool]
	RevealFunc func() *ui.Signal[bool]
	// ValueFunc selects the text signal while mounted. Returning nil uses
	// a local draft. A source notification in the same batch as a
	// TextKey.SetText rewrite discards that rewrite, even if the signal
	// is unchanged. An upstream memo can suppress equal notifications.
	ValueFunc     func() *ui.Signal[string]
	MaxLength     int
	MaxLengthFunc func() int
}

// Input builds an inset frame around a real native TextInputBase. It returns
// that editor, so labels, OnChange/OnSubmit, OnTextKey and selection target the
// actual input, not the surrounding layout. The host owns current text and all
// application effects. Passing a nil value creates a local fallback draft.
func Input(value *ui.Signal[string], o Options) *ui.TextInputElement {
	_, editor := inputControl(value, o, inputControlCfg{})
	return editor
}

// stopCaretOnCleanup cancels the native editor's pending blink when its
// owner goes away. A live editor keeps its ReadOnly bindings across blur
// and changes of value source.
func stopCaretOnCleanup(ed *ui.TextInputElement) {
	c := ui.Current()
	ui.OnCleanup(func() {
		// A row can retire its nodes before cleanup. An editor removed
		// earlier can also have its slot reused by the focused input.
		if !ed.Valid() && c.FocusTakesText() {
			return
		}
		ed.ReadOnly(true)
	})
}

// PasswordInput edits a local secret, optionally revealing it through o.Reveal
// or o.RevealFunc. Reveal affects presentation only. Do not supply an existing
// saved credential.
func PasswordInput(value *ui.Signal[string], o Options) *ui.TextInputElement {
	o.Password = true
	o.PasswordFunc = nil
	return Input(value, o)
}

type inputSlotCtx struct {
	fieldState
	rtl         ui.Reader[bool]
	probe       *disabledProbe
	ownDisabled func() bool
	readValue   func() *ui.Signal[string]
	ownerGen    *ui.Signal[uint64]
	editorRef   func() *ui.TextInputElement
}

type inputControlCfg struct {
	pill         func() bool
	groupCorners func() (first, last, trail bool)
	hub          *overlay.InputHub
	before       func(*inputSlotCtx)
	after        func(*inputSlotCtx)
	onEditor     func(ed *ui.TextInputElement)
}

func inputControl(value *ui.Signal[string], o Options, cfg inputControlCfg) (ui.Element, *ui.TextInputElement) {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readValue, source := editorValueReaders(value, o.ValueFunc)

	var readReveal func() *ui.Signal[bool]
	if o.RevealFunc != nil {
		m := ui.NewMemo(o.RevealFunc)
		readReveal = m.Get
	} else {
		readReveal = func() *ui.Signal[bool] { return o.Reveal }
	}

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readPlaceholder, placeholderDyn := readers.Option(o.Placeholder, o.PlaceholderFunc)
	prefix := fieldTextFor(o.Prefix, o.PrefixFunc)
	suffix := fieldTextFor(o.Suffix, o.SuffixFunc)
	icon := fieldIconFor(o.Icon, o.IconFunc)
	endIcon := fieldIconFor(o.EndIcon, o.EndIconFunc)
	readSize := readers.Value(o.Size, o.SizeFunc)
	readApp := readers.Value(o.Appearance, o.AppearanceFunc)
	readBorderCol := readers.Value(o.BorderColor, o.BorderColorFunc)
	readOwnDis, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readRO := readers.Live(o.ReadOnly, o.ReadOnlyFunc)
	readInv := readers.Live(o.Invalid, o.InvalidFunc)
	readPass, passDyn := readers.Option(o.Password, o.PasswordFunc)
	readMaxLen, maxLenDyn := readers.Option(o.MaxLength, o.MaxLengthFunc)

	readPill := cfg.pill
	if readPill == nil {
		readPill = readers.False
	}

	// Track owner & reveal generations across ValueFunc / RevealFunc swaps.
	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	revealGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	curRevealOwner := ui.Untrack(readReveal)

	if o.ValueFunc != nil || o.RevealFunc != nil {
		type revealPair struct {
			gen uint64
			r   *ui.Signal[bool]
		}
		lastGen := uint64(1)
		readers.WatchSnapshot(func() revealPair {
			return revealPair{gen: ownerGenSig.Get(), r: readReveal()}
		}, func(next, _ revealPair) {
			if !alive {
				return
			}
			if next.gen != lastGen || next.r != curRevealOwner {
				lastGen = next.gen
				curRevealOwner = next.r
				revealGenSig.Set(revealGenSig.Peek() + 1)
			}
		})
	}

	frame := newFieldFrame()
	if ownDisDyn {
		frame.Disabled(readOwnDis)
	} else if o.Disabled {
		frame.Disabled(true)
	}

	probe := attachDisabledProbe(frame, true, readOwnDis, nil)
	tokens := probe.Tokens()
	hasSlots := cfg.before != nil || cfg.after != nil
	var rtlReader ui.Reader[bool]
	if cfg.groupCorners != nil || hasSlots {
		rtlReader = mount.WatchRTL(c, frame)
	}

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)
	invalidMemo := ui.NewMemo(readInv)

	state := fieldState{
		size: readSize, appearance: readApp,
		tokens: tokens, disabled: disabledMemo,
		readOnly: readOnlyMemo, invalid: invalidMemo,
	}
	groupCorners := cfg.groupCorners
	bindFrame(frame, readSize, func() fieldFrame {
		f := state.frame(frame, false, readBorderCol())
		f.radius = effectiveControlRadius(f.tok, readSize(), f.app, readPill())
		if groupCorners != nil && f.app != Underlined && f.app != Borderless {
			f.grouped = true
			f.left, f.right, f.trail = groupCorners()
			if rtlReader.Get() {
				f.left, f.right = f.right, f.left
			}
		}
		return f
	})

	hasLeading := func() bool { return icon.present() || prefix.present() }
	if icon.dynamic || prefix.dynamic {
		hasLeading = ui.NewMemo(hasLeading).Get
	}
	hasTrailing := func() bool { return suffix.present() || endIcon.present() }
	if suffix.dynamic || endIcon.dynamic {
		hasTrailing = ui.NewMemo(hasTrailing).Get
	}

	var activeEditor *ui.TextInputElement
	var slotCtx *inputSlotCtx
	if hasSlots {
		slotCtx = &inputSlotCtx{
			fieldState:  state,
			rtl:         rtlReader,
			probe:       probe,
			ownDisabled: readOwnDis,
			readValue:   readValue,
			ownerGen:    ownerGenSig,
			editorRef:   func() *ui.TextInputElement { return activeEditor },
		}
	}

	buildEditor := func() *ui.TextInputElement {
		var ed *ui.TextInputElement
		mountIn := func() {
			if source != nil {
				ownerBox := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center)).DimDisabled(false)
				ownerBox.Children(func() {
					ed = bindSwappableEditor(source, ownerBox, ownerGenSig, &alive)
				})
			} else {
				ed = ui.TextInputBase(ui.Untrack(readValue))
			}
			stopCaretOnCleanup(ed)
			if labelDyn {
				ed.Element.Label(readLabel)
			} else if o.Label != "" {
				ed.Element.Label(o.Label)
			}
			if placeholderDyn {
				ed.Placeholder(readPlaceholder)
			} else if o.Placeholder != "" {
				ed.Placeholder(o.Placeholder)
			}
			if o.ReadOnlyFunc != nil {
				ed.ReadOnly(readOnlyMemo)
			} else if o.ReadOnly {
				ed.ReadOnly(true)
			}
			if o.InvalidFunc != nil {
				ed.Element.Invalid(invalidMemo)
			} else if o.Invalid {
				ed.Element.Invalid(true)
			}
			if passDyn || o.Reveal != nil || o.RevealFunc != nil {
				ed.Password(func() bool {
					if !readPass() {
						return false
					}
					rev := readReveal()
					return rev == nil || !rev.Get()
				})
			} else if o.Password {
				ed.Password(true)
			}
			if maxLenDyn {
				winHidden := c.WindowHidden()
				ui.Watch(func() int {
					_ = winHidden.Get()
					return readMaxLen()
				}, func(n, _ int) {
					if ed.Valid() {
						ed.MaxLength(n)
					}
				})
			} else if o.MaxLength > 0 {
				ed.MaxLength(o.MaxLength)
			}

			ed.Element.FocusRing(false).DimDisabled(false).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					return state.editorStyle(hasLeading(), hasTrailing(), nil)
				}),
			)
			if cfg.onEditor != nil {
				cfg.onEditor(ed)
			}
		}
		if cfg.hub != nil {
			wrap := cfg.hub.Wrap(mountIn)
			wrap.Style(s.Grow(1), s.MinWidth(0))
		} else {
			mountIn()
		}
		activeEditor = ed
		return ed
	}

	renderReveal := func() {
		labelFn := func() string {
			loc := i18n.ResolveLocaleIn(c)
			rev := readReveal()
			if rev != nil && rev.Get() {
				return i18n.TextFor(loc, "passwordHide", nil)
			}
			return i18n.TextFor(loc, "passwordShow", nil)
		}
		iconFn := func() *ui.SVG {
			rev := readReveal()
			if rev != nil && rev.Get() {
				return icons.EyeOff()
			}
			return icons.Eye()
		}
		btn := button.Button(labelFn, button.Options{
			IconFunc: iconFn,
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         ui.Untrack(readSize),
				IconOnly:     true,
				DisabledFunc: readOwnDis,
				ReduceMotion: true,
			},
		}).DimDisabled(false).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sz := readSize()
			app := readApp()
			radius := effectiveControlRadius(tok, sz, app, readPill())
			return fieldActionStyle(sz, radius)
		}))
		guard := attachPressReleaseGuard(btn, revealGenSig.Peek, probe, func() bool {
			return ui.Untrack(readOwnDis) || probe.Peek() || ui.Untrack(readReveal) == nil
		})
		ui.Watch(revealGenSig.Get, func(_, _ uint64) {
			guard.Invalidate()
		})
		btn.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			rev := ui.Untrack(readReveal)
			if rev == nil {
				return
			}
			rev.Set(!rev.Peek())
		})
	}

	var editor *ui.TextInputElement
	frame.Children(func() {
		if cfg.before != nil {
			cfg.before(slotCtx)
		}
		showSlot(icon.dynamic || prefix.dynamic, hasLeading, func() {
			state.affixRow(true, func() {
				showSlot(icon.dynamic, icon.present, func() { state.affixIcon(icon) })
				state.affixText(prefix, s.Attr{})
			})
		})
		editor = buildEditor()
		showSlot(suffix.dynamic || endIcon.dynamic, hasTrailing, func() {
			state.affixRow(false, func() {
				state.affixText(suffix, s.Attr{})
				showSlot(endIcon.dynamic, endIcon.present, func() { state.affixIcon(endIcon) })
			})
		})
		if passDyn || o.RevealFunc != nil {
			showRevealMemo := ui.NewMemo(func() bool {
				return readPass() && readReveal() != nil
			})
			ui.Show(showRevealMemo, renderReveal)
		} else if o.Password && o.Reveal != nil {
			renderReveal()
		}
		if cfg.after != nil {
			cfg.after(slotCtx)
		}
	})

	return frame, editor
}
