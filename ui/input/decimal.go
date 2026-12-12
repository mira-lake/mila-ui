package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DecimalInputOptions configures exact decimal editing. Min and Max may be
// empty; Step defaults to "1" and sets the fixed decimal places.
// Optional *Func fields override their static counterparts reactively when non-nil.
type DecimalInputOptions struct {
	Label        string
	LabelFunc    func() string
	Min          string
	MinFunc      func() string
	Max          string
	MaxFunc      func() string
	Step         string
	StepFunc     func() string
	Disabled     bool
	DisabledFunc func() bool
	// ValueFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	ValueFunc func() *ui.Signal[string]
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

// Native undo and redo update the draft without necessarily sending OnChange.
// Follow the editor through composition, ignoring drafts already applied by
// the host, a step, or blur normalization.
func watchNumericDraft(ed *ui.TextInputElement, draft *ui.Signal[string], core *inputcore.NumberState, apply func(string)) {
	type edit struct {
		text      string
		composing bool
	}
	readers.WatchSnapshot(func() edit {
		return edit{draft.Get(), ed.Composing()}
	}, func(next, _ edit) {
		if !next.composing && next.text != core.Draft && ed.Valid() && ed.Focused() {
			apply(next.text)
		}
	})
}

// DecimalInput uses an exact-decimal editor with shared vector minus/plus
// stepper icons. Its contract retains invalid typed text separately, formats
// valid text on blur, and restores the last value after an empty edit loses
// focus. Validation reasons display below the stepper, and explicit stepping
// from an invalid draft starts from the last accepted value.
func DecimalInput(value *ui.Signal[string], o DecimalInputOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	fallback := ui.NewSignal("")
	var readOrigValue func() *ui.Signal[string]
	if o.ValueFunc != nil {
		m := ui.NewMemo(o.ValueFunc)
		readOrigValue = m.Get
	} else {
		readOrigValue = func() *ui.Signal[string] { return value }
	}
	readValue := func() *ui.Signal[string] {
		if sig := readOrigValue(); sig != nil {
			return sig
		}
		return fallback
	}

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readMin, _ := readers.Option(o.Min, o.MinFunc)
	readMax, _ := readers.Option(o.Max, o.MaxFunc)
	readStep, _ := readers.Option(o.Step, o.StepFunc)
	readOwnDis, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)

	var core inputcore.NumberState
	if _, err := core.SyncLimits(ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)); err != nil {
		panic("input: " + err.Error())
	}
	core.AdoptHost(ui.Untrack(readValue).Peek())

	stateRevSig := ui.NewSignal(uint64(1)).OwnedWrite()
	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	draftSig := ui.NewSignal(core.Draft).OwnedWrite()

	bumpState := func() {
		if !alive {
			return
		}
		if draftSig.Peek() != core.Draft {
			draftSig.Set(core.Draft)
		}
		stateRevSig.Set(stateRevSig.Peek() + 1)
	}

	var field ui.Element
	var activeEd *ui.TextInputElement
	var errTextEl ui.Element
	var decGuard, incGuard *pressReleaseGuard

	outer := ui.Column().BaseStyle(decimalOuterBase).DimDisabled(false)
	outer.Children(func() {
		field = ui.Row().BaseStyle(decimalFieldBase).DimDisabled(false)
		if labelDyn {
			field.Label(readLabel)
		} else if o.Label != "" {
			field.Label(o.Label)
		}
		if ownDisDyn {
			field.Disabled(readOwnDis)
		} else if o.Disabled {
			field.Disabled(true)
		}

		probe := attachDisabledProbe(field, true, readOwnDis, nil)
		tokens := probe.Tokens()
		var curOwnerBox ui.Element

		disabledMemo := ui.NewMemo(func() bool {
			return readOwnDis() || probe.Get()
		})
		isDisabledNow := func() bool {
			return ui.Untrack(readOwnDis) || probe.Peek()
		}
		invalidMemo := ui.NewMemo(func() bool {
			_ = stateRevSig.Get()
			return core.Fault() != inputcore.FaultNone
		})
		focusWithinMemo := ui.NewMemo(func() bool {
			return !disabledMemo.Get() && field.FocusWithin()
		})
		atLimitDecMemo := ui.NewMemo(func() bool {
			_ = stateRevSig.Get()
			return core.AtLimit(-1)
		})
		atLimitIncMemo := ui.NewMemo(func() bool {
			_ = stateRevSig.Get()
			return core.AtLimit(1)
		})
		faultMsgMemo := ui.NewMemo(func() string {
			_ = stateRevSig.Get()
			loc := i18n.ResolveLocaleIn(c)
			return numberFaultMessageFor(loc, &core)
		})

		// Synchronize external host value, owner swaps, and limit changes.
		type decSyncSnap struct {
			orig *ui.Signal[string]
			val  string
			min  string
			max  string
			step string
		}
		curOwner := ui.Untrack(readOrigValue)
		syncInit := false
		readers.WatchSnapshot(func() decSyncSnap {
			orig := readOrigValue()
			sig := fallback
			if orig != nil {
				sig = orig
			}
			return decSyncSnap{
				orig: orig,
				val:  sig.Get(),
				min:  readMin(),
				max:  readMax(),
				step: readStep(),
			}
		}, func(next, _ decSyncSnap) {
			if !alive {
				return
			}
			if !syncInit {
				syncInit = true
				return
			}
			if next.orig != curOwner {
				curOwner = next.orig
				if next.orig == nil {
					fallback.Set("")
				}
				core = inputcore.NumberState{}
				if _, err := core.SyncLimits(next.min, next.max, next.step); err != nil {
					panic("input: " + err.Error())
				}
				core.AdoptHost(next.val)
				evictFocusBeforeSwap(curOwnerBox)
				ownerGenSig.Set(ownerGenSig.Peek() + 1)
				if decGuard != nil {
					decGuard.Invalidate()
				}
				if incGuard != nil {
					incGuard.Invalidate()
				}
				bumpState()
				return
			}
			limitsChanged, err := core.SyncLimits(next.min, next.max, next.step)
			if err != nil {
				panic("input: " + err.Error())
			}
			if limitsChanged {
				core.AdoptHost(next.val)
				bumpState()
				return
			}
			if core.RefreshHost(next.val) {
				bumpState()
			}
		})

		// Keep resting border at tok.Border.Control (even when invalid) so only
		// the outer focus ring turns tok.Focus.InvalidRing while focused.
		field.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			dis := disabledMemo.Get()
			foc := focusWithinMemo.Get()
			bg, edge := tok.Surface.Inset, tok.Border.Control
			if dis {
				bg, edge = tok.Disabled.Surface, tok.Disabled.Border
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
		focusCanvas, _ := paintutil.PassiveCanvas(field, paintutil.CanvasStyle)
		readChrome := paintutil.Bind(func() decChromeSnap {
			return decChromeSnap{
				tok:         tokens.Get(),
				focusWithin: focusWithinMemo.Get(),
				disabled:    disabledMemo.Get(),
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
				if outer, ok := outerFocusRect(field, focusCanvas, r); ok {
					tok.PaintFocusRing(p, outer, tok.Radius.Control, chromeSnap.invalid)
				}
			})
		}

		notifyUserChange := func(next string) {
			if field.Valid() {
				field.SetChanged()
			}
			if o.OnChange != nil {
				o.OnChange(next)
			}
		}

		stepBy := func(direction int64, gen uint64, focusedText ui.Element) {
			if !alive || isDisabledNow() || ownerGenSig.Peek() != gen {
				return
			}
			if focusedText.Valid() {
				if !mount.FocusedEnabled(focusedText, probe) {
					return
				}
			} else {
				ui.Flush()
				if isDisabledNow() {
					return
				}
			}
			if core.AtLimit(direction) {
				return
			}
			sig := ui.Untrack(readValue)
			if next, changed := core.StepDecimal(sig.Peek(), direction); changed {
				sig.Set(next)
				bumpState()
				notifyUserChange(next)
			} else {
				// Still replace an invalid draft with the canonical stepped value if unchanged.
				bumpState()
			}
		}

		renderEditor := func(gen uint64) {
			hub := overlay.NewInputHub()
			var ed *ui.TextInputElement
			hub.Wrap(func() {
				ed = ui.TextInputBase(draftSig)
				stopCaretOnCleanup(ed)
				// Only set explicit Label when caller supplied one, so an
				// enclosing ui.Field("Amount", ...) names ed automatically.
				if labelDyn {
					ed.Element.Label(readLabel)
				} else if o.Label != "" {
					ed.Element.Label(o.Label)
				}
				ed.Element.Invalid(invalidMemo).FocusRing(false).DimDisabled(false).Style(
					s.MinWidth(0),
					s.Height(buttonpkg.Medium.Height()-8),
					s.Padding(0, 6),
					s.FontFeatures("tnum"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						ink := tok.Text.Primary
						if disabledMemo.Get() {
							ink = tok.Disabled.Text
						}
						return s.Of(
							s.Width(paintutil.NativeSpace(tok, 20)),
							s.FontSize(tok.Typography.Body),
							s.TextColor(ink),
							s.PlaceholderColor(tok.Text.Muted),
							s.CaretColor(ink),
							s.SelectionColor(tok.Selection.TextSurface),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					}),
				)

				ui.Watch(stateRevSig.Get, func(_, _ uint64) {
					if !ed.Valid() {
						return
					}
					if minF, maxF, nowF, ok := core.Range(); ok {
						ed.Element.Range(minF, maxF, nowF)
					}
				})

				keys := overlay.TrackPreedit(ed, hub)

				ed.Element.OnKey(func(ev ui.KeyEvent) bool {
					if (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown) &&
						(ed.Composing() || keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods})) {
						return true
					}
					return false
				})

				keys.OnShortcut(ed.Element, 0, ui.KeyUp, func() {
					stepBy(1, gen, ed.Element)
				})
				keys.OnShortcut(ed.Element, 0, ui.KeyDown, func() {
					stepBy(-1, gen, ed.Element)
				})

				watchNumericDraft(ed, draftSig, &core, func(draft string) {
					if !alive || isDisabledNow() || ownerGenSig.Peek() != gen || readOrigValue() != curOwner {
						return
					}
					sig := readValue()
					core.Draft = draft
					if next, changed := core.ApplyDecimalDraft(sig.Peek()); changed {
						sig.Set(next)
						bumpState()
						notifyUserChange(next)
					} else {
						bumpState()
					}
				})

				wasFocused := false
				ui.Watch(ed.Element.Focused, func(now, _ bool) {
					if !alive || ownerGenSig.Peek() != gen {
						return
					}
					if wasFocused && !now && !isDisabledNow() {
						core.Draft = draftSig.Peek()
						if core.NormalizeDecimalOnBlur() {
							bumpState()
						}
					}
					wasFocused = now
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

		renderStepper := func(labelKey string, icon *ui.SVG, direction int64, atLimitMemo *ui.Memo[bool], guardSlot **pressReleaseGuard) {
			stepBlocked := ui.NewMemo(func() bool {
				return readOwnDis() || atLimitMemo.Get()
			})
			labelFn := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
			}
			btnSide := max(float32(22), buttonpkg.Medium.Height()-10)
			btn := buttonpkg.Button(labelFn, buttonpkg.Options{
				Icon: icon,
				Style: buttonpkg.Style{
					Variant:      buttonpkg.Quiet,
					Size:         buttonpkg.Medium,
					IconOnly:     true,
					DisabledFunc: stepBlocked.Get,
					ReduceMotion: true,
				},
			}).DimDisabled(false).Style(
				s.Width(btnSide),
				s.Height(btnSide),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Dynamic(func() s.Attr {
					return s.Radius(theme.NestedRadius(tokens.Get().Radius.Control, 2))
				}),
			)
			stepGen := ui.NewSignal(uint64(1)).OwnedWrite()
			guard := attachPressReleaseGuard(btn, stepGen.Peek, probe, func() bool {
				return stepBlocked.Peek() || isDisabledNow()
			})
			*guardSlot = guard
			ui.Watch(func() uint64 {
				lim := uint64(0)
				if atLimitMemo.Get() {
					lim = 1
				}
				return (ownerGenSig.Get() << 1) | lim
			}, func(_, _ uint64) {
				stepGen.Set(stepGen.Peek() + 1)
				guard.Invalidate()
			})
			btn.OnClick(func() {
				if !guard.AllowClick() || atLimitMemo.Peek() {
					return
				}
				stepBy(direction, ownerGenSig.Peek(), ui.Element{})
			})
		}

		field.Children(func() {
			if o.ValueFunc != nil {
				ui.DynamicOn(ownerGenSig.Get, func(gen uint64) {
					box := ui.Box().DimDisabled(false)
					curOwnerBox = box
					ui.OnCleanup(func() {
						if curOwnerBox == box {
							curOwnerBox = ui.Element{}
						}
					})
					box.Children(func() {
						renderEditor(gen)
					})
				})
			} else {
				renderEditor(1)
			}
			renderStepper("numberInputDecrease", icons.Minus(), -1, atLimitDecMemo, &decGuard)
			renderStepper("numberInputIncrease", icons.Plus(), 1, atLimitIncMemo, &incGuard)
		})

		ui.Show(func() bool { return faultMsgMemo.Get() != "" }, func() {
			t := ui.Text(faultMsgMemo).Style(
				s.Padding(theme.SpaceMicro, 0, 0, 0),
				s.LineHeight(theme.LineHeightCaption),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Status.Danger.Text),
					)
				}),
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
