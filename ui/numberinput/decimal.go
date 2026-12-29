package numberinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DecimalInputOptions configures exact decimal editing. Min and Max may be
// empty; Step defaults to "1" and sets the fixed decimal places.
// Reversed bounds are swapped. There is no digit limit. Validation scans
// the draft linearly, while stepping uses exact integer arithmetic.
// Disable the field by chaining Disabled on the returned element or an ancestor.
type DecimalInputOptions struct {
	// Label sets the accessible name for the stepper group and inner editor.
	Label prop.Text
	// Min sets an optional inclusive lower bound as an exact decimal string; empty leaves the lower bound open.
	Min string
	// Max sets an optional inclusive upper bound as an exact decimal string; empty leaves the upper bound open.
	Max string
	// Step sets the exact decimal increment and fixed decimal precision; empty defaults to "1".
	Step string
	// OnChange is an optional user-change callback fired alongside field.OnChange.
	OnChange func(string)
}

var (
	decimalOuterBase = s.Of(
		s.Direction(s.Vertical),
		s.MinWidth(0),
		s.AlignSelf(s.Start),
		s.Gap(0),
	)
	decimalFieldBase = s.Of(
		s.Direction(s.Horizontal),
		s.AlignSelf(s.Start),
		s.MinWidth(0),
		s.Height(buttonpkg.Medium.Height()),
		s.Padding(3, 4),
		s.Gap(4),
		s.Align(s.Center),
	)
)

// DecimalInput uses an exact-decimal editor with shared vector minus/plus
// stepper icons. Its contract retains invalid typed text separately, formats
// valid text on blur, and restores the last value after an empty edit loses
// focus. Validation reasons display below the stepper, and explicit stepping
// from an invalid draft starts from the last accepted value.
func DecimalInput(value *ui.Signal[string], o DecimalInputOptions) ui.Element {
	c := ui.Current()
	var field ui.Element
	var activeEd *ui.TextInputElement
	var errTextEl ui.Element

	notifyUserChange := func(next string) {
		if field.Valid() {
			field.SetChanged()
		}
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}

	b := bindNumeric(value, numberLimits{min: o.Min, max: o.Max, step: o.Step}, false, notifyUserChange)
	core := &b.core

	outer := ui.Column().BaseStyle(decimalOuterBase).DimDisabled(false)
	outer.Children(func() {
		field = ui.Row().BaseStyle(decimalFieldBase).DimDisabled(false)
		inputframe.BindTextLabel(field, o.Label)
		tokens := paintutil.ObserveTheme(field)
		disabled, disabledNow := mount.ObserveHostDisabled(field)

		invalidMemo, faultMsgMemo := numberFeedback(c, core, b.revision)
		focusWithinMemo := ui.NewMemo(func() bool {
			return !disabled.Get() && field.FocusWithin()
		})

		// The host can reject a step by restoring the previous value in
		// the same batch. RefreshHost compares against the proposed value.
		readers.WatchFunc(b.sig.Get, func(next, _ string) {
			if b.alive && core.RefreshHost(next) {
				// An equal formatted draft won't wake the native text binding.
				cancelDecimalPreedit(c, activeEd)
				b.publish()
			}
		}, nil)

		// Resting border stays tok.Border.Control; while focused the single-ring
		// focus border takes tok.Focus.Ring (or tok.Focus.InvalidRing when invalid).
		field.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			dis := disabled.Get()
			foc := focusWithinMemo.Get()
			inv := invalidMemo.Get()
			bg, edge := tok.Surface.Inset, tok.Border.Control
			if dis {
				bg, edge = tok.Disabled.Surface, tok.Disabled.Border
			} else if foc {
				edge = inputframe.FocusBorderColor(tok, inv)
			}
			z := 0
			if foc && !dis {
				z = 1
			}
			return s.Of(
				s.Background(bg),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(edge),
				s.Radius(tok.Radius.Control),
				s.ZIndex(z),
				s.Disabled(
					s.Background(tok.Disabled.Surface),
					s.BorderColor(tok.Disabled.Border),
				),
			)
		}))

		type decChromeSnap struct {
			tok         *theme.Tokens
			focusWithin bool
			disabled    bool
			invalid     bool
		}
		focusCanvas, _ := paintutil.PassiveCanvas(field, paintutil.OverlayStyle)
		readChrome := paintutil.Bind(func() decChromeSnap {
			return decChromeSnap{
				tok:         tokens.Get(),
				focusWithin: focusWithinMemo.Get(),
				disabled:    disabled.Get(),
				invalid:     invalidMemo.Get(),
			}
		}, focusCanvas)
		if focusCanvas.Valid() {
			focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				chromeSnap := readChrome()
				if p.Disabled() || chromeSnap.disabled || !chromeSnap.focusWithin {
					return
				}
				tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
				if outerRect, ok := inputframe.OuterFocusRect(field, focusCanvas, r); ok {
					inputframe.PaintFocusBorder(p, outerRect, tok, tok.Radius.Control, chromeSnap.invalid)
				}
			})
		}

		stepBy := func(direction int64, focusedText ui.Element) {
			if !b.alive || disabledNow() {
				return
			}
			if focusedText.Valid() {
				if !mount.FocusedEnabled(focusedText, disabled) {
					return
				}
			}
			if next, changed := core.StepDecimal(b.sig.Peek(), direction); changed {
				b.apply(next, true)
			} else {
				// Still replace an invalid draft with the canonical stepped value if unchanged.
				b.publish()
			}
		}

		renderEditor := func() {
			hub := overlay.NewInputHub()
			var ed *ui.TextInputElement
			hub.Wrap(func() {
				ed = ui.TextInputBase(b.draft)
				inputframe.StopCaretOnCleanup(ed)
				inputframe.BindTextLabel(ed.Element, o.Label)
				ed.Element.Invalid(invalidMemo).FocusRing(false).DimDisabled(false).Style(
					s.MinWidth(0),
					s.Height(buttonpkg.Medium.Height()-8),
					s.Padding(0, 6),
					s.FontFeatures("tnum"),
					s.Width(func() float32 { return paintutil.NativeSpace(tokens.Get(), 20) }),
					paintutil.BodySize(tokens),
					paintutil.EditorInk(tokens),
				)

				b.bindRange(ed.Element)

				keys := overlay.TrackPreedit(ed, hub)
				ed.Element.OnKey(func(ev ui.KeyEvent) bool {
					if (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown) &&
						(ed.Composing() || keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods})) {
						return true
					}
					return false
				})

				keys.OnShortcut(ed.Element, 0, ui.KeyUp, func() { stepBy(1, ed.Element) })
				keys.OnShortcut(ed.Element, 0, ui.KeyDown, func() { stepBy(-1, ed.Element) })

				applyDraft := func(draft string) {
					if !b.alive || disabledNow() {
						return
					}
					// A focus transfer can flush preedit before the host
					// watcher observes a replacement in the same batch.
					host := b.sig.Peek()
					if core.RefreshHost(host) {
						b.publish()
						return
					}
					core.Draft = draft
					if next, changed := core.ApplyDecimalDraft(host); changed {
						b.apply(next, true)
					} else {
						b.publish()
					}
				}
				watchNumericDraft(ed, b.draft, &core.Draft, applyDraft)

				ui.Watch(ed.Element.Focused, func(now, wasFocused bool) {
					if !b.alive || now || !wasFocused {
						return
					}
					// Disabling also ends native composition. Restore the last
					// accepted draft without publishing the preedit to the host.
					draft := b.draft.Peek()
					if disabledNow() {
						if draft != core.Draft {
							b.publish()
						}
						return
					}
					if draft != core.Draft {
						applyDraft(draft)
					}
					if b.alive && core.NormalizeDecimalOnBlur() {
						b.publish()
					}
				})
			})
			activeEd = ed
			if errTextEl.Valid() {
				ed.Element.ErrorMessage(errTextEl)
			}
			ui.OnCleanup(func() {
				if activeEd == ed {
					activeEd = nil
				}
			})
		}

		renderStepper := func(direction int64) {
			btn, _ := stepButton(direction, core, b.revision, buttonpkg.Style{
				Size: buttonpkg.Medium,
			}, disabled.Get)
			btnSide := max(float32(22), buttonpkg.Medium.Height()-10)
			btn.Style(
				s.Width(btnSide),
				s.Height(btnSide),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(func() float32 { return theme.NestedRadius(tokens.Get().Radius.Control, 2) }),
			)
			btn.OnClick(func() {
				stepBy(direction, ui.Element{})
			})
		}

		field.Children(func() {
			renderEditor()
			renderStepper(-1)
			renderStepper(1)
		})

		ui.Show(func() bool { return faultMsgMemo.Get() != "" }, func() {
			t := ui.Text(faultMsgMemo).Style(
				s.Padding(theme.SpaceMicro, 0, 0, 0),
				s.LineHeight(theme.LineHeightCaption),
				paintutil.DangerCaption(tokens),
			)
			errTextEl = t
			if activeEd != nil && activeEd.Valid() {
				activeEd.Element.ErrorMessage(t)
			}
			ui.OnCleanup(func() {
				if errTextEl == t {
					errTextEl = ui.Element{}
				}
			})
		})
	})

	return field
}

func cancelDecimalPreedit(c *ui.Context, ed *ui.TextInputElement) {
	if ed == nil || !ed.Valid() || !ui.Untrack(ed.Composing) {
		return
	}
	ed.InputMethod(false)
	// Close the undo step opened when the preedit replaced a selection.
	ed.SetTextSelection(ed.TextSelection())
	resume := func() {
		if ed.Valid() {
			ed.InputMethod(true)
		}
	}
	// Let the desktop backend see cancellation at frame end. Register
	// outside the host watcher so another update cannot cancel the restore.
	c.Post(func() {
		if ed.Valid() {
			ed.Repaint()
			overlay.AfterLayout(c, func() { c.Post(resume) })
		}
	})
}
