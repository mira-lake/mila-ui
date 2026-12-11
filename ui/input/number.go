package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NumberOptions configures NumberInput, an exact-decimal numeric stepper that
// rolls changing digits via motion.NumericText while stepping or scrubbing and
// switches cleanly to a native TextInputBase during direct text editing.
// Min and Max may be empty. Step defaults to "1" and must be a positive decimal;
// non-empty Min and Max must be valid decimals with at most Step's decimal
// places (matching DecimalInput, invalid Step or bounds panic).
// Omitted fields keep horizontal scrubbing and blur clamping disabled.
// Scrubbing commits steps live; a canceled pointer release ends the scrub
// without entering text editing.
// Optional *Func fields override their static counterparts reactively when non-nil.
type NumberOptions struct {
	Label            string
	LabelFunc        func() string
	Min              string
	MinFunc          func() string
	Max              string
	MaxFunc          func() string
	Step             string
	StepFunc         func() string
	Prefix           string
	PrefixFunc       func() string
	Suffix           string
	SuffixFunc       func() string
	Size             theme.ControlSize
	SizeFunc         func() theme.ControlSize
	Appearance       Appearance
	AppearanceFunc   func() Appearance
	Scrub            bool
	ScrubFunc        func() bool
	ClampOnBlur      bool
	ClampOnBlurFunc  func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// ValueFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	ValueFunc func() *ui.Signal[string]
	OnChange  func(string)
}

var numberRootBase = s.Of(
	s.Direction(s.Vertical),
	s.Reverse(true),
	s.Justify(s.End),
	s.Width(s.Fill),
	s.MinWidth(0),
	s.Gap(0),
)

func numberFaultMessageFor(loc string, st *inputcore.NumberState) string {
	switch st.Fault() {
	case inputcore.FaultTooExact:
		if st.Scale() == 0 {
			return i18n.TextFor(loc, "numberInputWhole", nil)
		}
		return i18n.TextFor(loc, "numberInputPlaces", map[string]any{"places": st.Scale()})
	case inputcore.FaultBelow:
		return i18n.TextFor(loc, "numberInputBelow", map[string]any{"min": st.MinText()})
	case inputcore.FaultAbove:
		return i18n.TextFor(loc, "numberInputAbove", map[string]any{"max": st.MaxText()})
	case inputcore.FaultInvalid:
		return i18n.TextFor(loc, "numberInputInvalid", nil)
	default:
		return ""
	}
}

// NumberInput builds an exact-decimal numeric input whose digits roll per
// position via motion.NumericText when stepping or horizontally scrubbing, and
// switches cleanly to a native TextInputBase when the user clicks or presses
// Enter to type directly. Invalid drafts remain editable with localized
// feedback until corrected, cancelled with Escape, or replaced by stepping.
// An interaction belongs to the bound signal last supplied to NumberInput at
// this position and ends when ValueFunc supplies a different signal. Relative
// steps read the live bound string when applied. A caller assignment to the
// signal supersedes an active draft or scrub.
func NumberInput(value *ui.Signal[string], o NumberOptions) ui.Element {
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

	readLabel, labelDyn := optString(o.Label, o.LabelFunc)
	readMin, _ := optString(o.Min, o.MinFunc)
	readMax, _ := optString(o.Max, o.MaxFunc)
	readStep, _ := optString(o.Step, o.StepFunc)
	readPrefix, prefixDyn := optString(o.Prefix, o.PrefixFunc)
	readSuffix, suffixDyn := optString(o.Suffix, o.SuffixFunc)
	readSize, _ := optSize(o.Size, o.SizeFunc)
	readApp, _ := optAppearance(o.Appearance, o.AppearanceFunc)
	readScrub, _ := optBool(o.Scrub, o.ScrubFunc)
	readClamp, _ := optBool(o.ClampOnBlur, o.ClampOnBlurFunc)
	readOwnDis, ownDisDyn := optBool(o.Disabled, o.DisabledFunc)
	readRO, _ := optBool(o.ReadOnly, o.ReadOnlyFunc)
	reduceReader := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	var core inputcore.NumberState
	if _, err := core.SyncLimits(ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)); err != nil {
		panic("input: " + err.Error())
	}
	core.AdoptHost(ui.Untrack(readValue).Peek())

	stateRevSig := ui.NewSignal(uint64(1)).OwnedWrite()
	editGenSig := ui.NewSignal(core.EditorGeneration()).OwnedWrite()
	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	availGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	draftSig := ui.NewSignal(core.Draft).OwnedWrite()

	bumpState := func() {
		if !alive {
			return
		}
		if draftSig.Peek() != core.Draft {
			draftSig.Set(core.Draft)
		}
		if eg := core.EditorGeneration(); editGenSig.Peek() != eg {
			editGenSig.Set(eg)
		}
		stateRevSig.Set(stateRevSig.Peek() + 1)
	}

	root := ui.Column().BaseStyle(numberRootBase).DimDisabled(false)
	if ownDisDyn {
		root.Disabled(readOwnDis)
	} else if o.Disabled {
		root.Disabled(true)
	}

	probe := attachDisabledProbe(root, true, readOwnDis, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)

	var frame ui.Element
	var primaryEl ui.Element
	var errTextEl ui.Element
	var activeEd *ui.TextInputElement
	var activeEdKeys *overlay.PreeditTracker
	var displaySlot ui.Element
	var decGuard, incGuard *pressReleaseGuard

	// Track whether the retiring editor had active IME composition so a
	// candidate key accompanying a host replacement is swallowed cleanly
	// instead of stepping the newly adopted value.
	var swallowCandidateKey bool

	type numberPendingBlur struct {
		active   bool
		edGen    uint64
		ownerGen uint64
		availGen uint64
		draft    string
		sig      *ui.Signal[string]
	}
	var pendingBlur numberPendingBlur
	var tabBlurArmed bool

	everInView := false
	isOffscreenNow := func() bool {
		if inView.Peek() {
			everInView = true
			return false
		}
		return everInView || frame.Valid() && frame.LayoutBounds().W > 0
	}

	isDisabledNow := func() bool {
		return ui.Untrack(readOwnDis) || probe.Peek()
	}

	liveActive := func() bool {
		if !alive || isDisabledNow() || readOnlyMemo.Peek() || winHidden.Peek() {
			return false
		}
		if isOffscreenNow() {
			return false
		}
		return true
	}

	retireOnUnavailable := func() {
		pendingBlur.active = false
		core.AdoptHost(ui.Untrack(readValue).Peek())
		availGenSig.Set(availGenSig.Peek() + 1)
		if decGuard != nil {
			decGuard.Invalidate()
		}
		if incGuard != nil {
			incGuard.Invalidate()
		}
		bumpState()
	}

	// Synchronize bound signal, limits, and availability changes reactively.
	type syncSnap struct {
		orig   *ui.Signal[string]
		val    string
		min    string
		max    string
		step   string
		dis    bool
		ro     bool
		hidden bool
		inView bool
	}
	curOwner := ui.Untrack(readOrigValue)
	syncInit := false
	wasUnavailable := ui.Untrack(func() bool {
		return disabledMemo.Peek() || readOnlyMemo.Peek() || winHidden.Peek()
	})

	ui.Watch(func() syncSnap {
		orig := readOrigValue()
		sig := fallback
		if orig != nil {
			sig = orig
		}
		return syncSnap{
			orig:   orig,
			val:    sig.Get(),
			min:    readMin(),
			max:    readMax(),
			step:   readStep(),
			dis:    disabledMemo.Get(),
			ro:     readOnlyMemo.Get(),
			hidden: winHidden.Get(),
			inView: inView.Get(),
		}
	}, func(next, _ syncSnap) {
		if !alive {
			return
		}
		if next.inView {
			everInView = true
		}
		if !syncInit {
			syncInit = true
			return
		}

		limitsChanged, err := core.SyncLimits(next.min, next.max, next.step)
		if err != nil {
			panic("input: " + err.Error())
		}

		unavail := next.dis || next.ro || next.hidden || (everInView && !next.inView)
		ownerChanged := next.orig != curOwner
		if ownerChanged {
			curOwner = next.orig
			if next.orig == nil {
				fallback.Set("")
				next.val = ""
			}
			wasUnavailable = unavail
			pendingBlur.active = false
			ownerGenSig.Set(ownerGenSig.Peek() + 1)
			availGenSig.Set(availGenSig.Peek() + 1)
			if decGuard != nil {
				decGuard.Invalidate()
			}
			if incGuard != nil {
				incGuard.Invalidate()
			}
			core.AdoptHost(next.val)
			bumpState()
			return
		}

		if unavail && !wasUnavailable {
			wasUnavailable = true
			retireOnUnavailable()
			return
		}
		if !unavail && wasUnavailable {
			wasUnavailable = false
			availGenSig.Set(availGenSig.Peek() + 1)
		}

		if limitsChanged {
			pendingBlur.active = false
			core.AdoptHost(next.val)
			bumpState()
			return
		}

		// External host write supersedes active draft/scrub.
		hadEdFocus := activeEd != nil && activeEd.Valid() && ui.Untrack(activeEd.Element.Focused)
		hadEdCompose := activeEd != nil && activeEd.Valid() &&
			(ui.Untrack(activeEd.Composing) || (activeEdKeys != nil && activeEdKeys.Marked()))
		if core.RefreshHost(next.val) {
			pendingBlur.active = false
			if hadEdFocus && !unavail {
				if hadEdCompose {
					swallowCandidateKey = true
					c.Post(func() { swallowCandidateKey = false })
				}
				core.SetWasEditorFocused(false)
			}
			bumpState()
			if hadEdFocus && !unavail && displaySlot.Valid() && !isDisabledNow() {
				displaySlot.Hidden(false)
				displaySlot.Focus()
			}
		}
	})

	invalidMemo := ui.NewMemo(func() bool {
		_ = stateRevSig.Get()
		return core.Fault() != inputcore.FaultNone
	})
	showEditorMemo := ui.NewMemo(func() bool {
		_ = stateRevSig.Get()
		return !disabledMemo.Get() && !readOnlyMemo.Get() && (core.Editing() || core.Fault() != inputcore.FaultNone)
	})
	canonicalMemo := ui.NewMemo(func() string {
		_ = stateRevSig.Get()
		return core.Canonical()
	})
	rollValMemo := ui.NewMemo(func() float64 {
		_ = stateRevSig.Get()
		return core.SyncRollSeq()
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

	applyHost := func(sig *ui.Signal[string], next string, changed bool) {
		if !changed {
			return
		}
		sig.Set(next)
		bumpState()
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}

	stepButton := func(direction int64) {
		ui.Flush()
		if !liveActive() {
			return
		}
		sig := ui.Untrack(readValue)
		next, changed := core.StepButton(sig.Peek(), direction)
		applyHost(sig, next, changed)
	}

	stepFromEditor := func(ed *ui.TextInputElement, mult int64) {
		if !liveActive() || !checkFocusedEnabled(ed.Element, probe) {
			return
		}
		startOwner := ownerGenSig.Peek()
		startAvail := availGenSig.Peek()
		sig := ui.Untrack(readValue)
		core.Draft = draftSig.Peek()
		showEd := showEditorMemo.Peek()

		next, changed := core.CommitValidDraftForStep(sig.Peek(), showEd)
		applyHost(sig, next, changed)
		ui.Flush()

		// Re-validate live state after OnChange before applying the relative step.
		// RefreshHost inside OnChange may have transitioned focus from ed back to
		// displaySlot within frame, whereas ancestor Disabled(true) evicts focus
		// out of frame entirely.
		if !alive || !liveActive() || ownerGenSig.Peek() != startOwner || availGenSig.Peek() != startAvail {
			return
		}
		if !frame.Valid() || !ui.Untrack(frame.FocusWithin) {
			return
		}
		curSig := ui.Untrack(readValue)
		if curSig != sig {
			return
		}
		next2, changed2 := core.StepAfterDraft(curSig.Peek(), mult, showEditorMemo.Peek())
		applyHost(curSig, next2, changed2)
	}

	submitEdit := func(ed *ui.TextInputElement, gen uint64) {
		if !liveActive() || core.EditorGeneration() != gen || !checkFocusedEnabled(ed.Element, probe) {
			return
		}
		pendingBlur.active = false
		sig := ui.Untrack(readValue)
		core.Draft = draftSig.Peek()
		next, changed := core.FinishEdit(sig.Peek(), true, ui.Untrack(readClamp))
		applyHost(sig, next, changed)
		bumpState()
		ui.Flush()
		if core.TakePendingFocusDisplay() && displaySlot.Valid() && !isDisabledNow() {
			displaySlot.Hidden(false)
			displaySlot.Focus()
		} else if core.TakePendingFocusEditor() && activeEd != nil && activeEd.Valid() && !isDisabledNow() {
			activeEd.Element.Focus()
		}
	}

	commitPendingBlur := func(pb numberPendingBlur) {
		if !pb.active || !alive || !liveActive() {
			return
		}
		if ownerGenSig.Peek() != pb.ownerGen || availGenSig.Peek() != pb.availGen {
			return
		}
		if !core.Editing() || core.EditorGeneration() != pb.edGen {
			return
		}
		sig := ui.Untrack(readValue)
		if sig != pb.sig {
			return
		}
		core.Draft = pb.draft
		next, changed := core.FinishEdit(sig.Peek(), false, ui.Untrack(readClamp))
		applyHost(sig, next, changed)
		bumpState()
	}

	probe.SetOnPaint(func(disabled bool) {
		if !pendingBlur.active {
			return
		}
		if disabled {
			pendingBlur.active = false
			return
		}
		pb := pendingBlur
		pendingBlur.active = false
		c.Post(func() {
			commitPendingBlur(pb)
		})
	})

	cancelEdit := func(ed *ui.TextInputElement, gen uint64) {
		if !liveActive() || core.EditorGeneration() != gen || !checkFocusedEnabled(ed.Element, probe) {
			return
		}
		pendingBlur.active = false
		sig := ui.Untrack(readValue)
		next, changed := core.CancelEdit(sig.Peek())
		applyHost(sig, next, changed)
		bumpState()
		ui.Flush()
		if core.TakePendingFocusDisplay() && displaySlot.Valid() && !isDisabledNow() {
			displaySlot.Hidden(false)
			displaySlot.Focus()
		}
	}

	root.Children(func() {
		frame = ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)

		focusWithinMemo := ui.NewMemo(func() bool {
			return !disabledMemo.Get() && frame.FocusWithin()
		})

		computeFrameState := func() (tok *theme.Tokens, sz theme.ControlSize, app Appearance, radius float32, bg, edge s.Color, filledQuiet, borderless, dis, ro, inv, foc bool) {
			tok = tokens.Get()
			sz = readSize()
			app = readApp()
			dis = disabledMemo.Get()
			ro = readOnlyMemo.Get()
			inv = invalidMemo.Get()
			foc = focusWithinMemo.Get()
			borderless = app == Borderless
			radius = tok.Radius.Control
			if borderless || app == Underlined {
				radius = 0
			}
			bg = tok.Surface.Inset
			edge = tok.Border.Control
			switch app {
			case Filled:
				bg = filledInputSurface(*tok)
				edge, filledQuiet = resolveFilledBorder(*tok, edge, inv, foc, false, ro)
			case Underlined:
				bg = s.Transparent
			case Borderless:
				bg = s.Transparent
				edge = s.Transparent
			}
			if ro && !borderless {
				filledQuiet = false
				edge = tok.Disabled.Border
				if app != Underlined {
					bg = tok.Disabled.Surface
				} else {
					bg = s.Transparent
				}
			}
			if inv && !borderless {
				edge = tok.Status.Danger.Mark
			}
			if dis {
				filledQuiet = false
				if !borderless {
					edge = tok.Disabled.Border
					if app != Underlined {
						bg = tok.Disabled.Surface
					}
				}
			}
			if foc && !dis && !borderless && app == Underlined {
				if inv {
					edge = tok.Focus.InvalidRing
				} else {
					edge = tok.Focus.Ring
				}
			}
			return
		}

		frame.Style(s.Dynamic(func() s.Attr {
			tok, sz, app, radius, bg, edge, _, borderless, dis, _, _, foc := computeFrameState()
			var bwAttr s.Attr
			switch app {
			case Underlined:
				bwAttr = s.BorderWidth(0, 0, theme.BorderWidthBase, 0)
			case Borderless:
				bwAttr = s.BorderWidth(0)
			default:
				bwAttr = s.BorderWidth(theme.BorderWidthBase)
			}
			z := 0
			if foc && !dis && !borderless {
				z = 1
			}
			var disAttr s.Attr
			if !borderless {
				disBg := tok.Disabled.Surface
				if app == Underlined {
					disBg = s.Transparent
				}
				disAttr = s.Disabled(
					s.Background(disBg),
					s.BorderColor(tok.Disabled.Border),
				)
			}
			return s.Of(
				s.Height(sz.Height()),
				s.Background(bg),
				bwAttr,
				s.BorderColor(edge),
				s.Radius(radius),
				s.ZIndex(z),
				disAttr,
			)
		}))

		var chromeSnap inputChromeSnap
		bgCanvas, _ := tryMountPassiveCanvas(frame, fullCanvasStyle)
		focusCanvas, _ := tryMountPassiveCanvas(frame, fullCanvasStyle)

		if bgCanvas.Valid() {
			bgCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if p.Disabled() || chromeSnap.disabled || !chromeSnap.filledQuiet {
					return
				}
				tok := resolvePaintTokens(chromeSnap.tok, p.Theme())
				if tok.Traits.StrokeElevation {
					drawFilledBottomRule(p, r, tok.Border.Control, chromeSnap.radius)
				}
			})
		}
		if focusCanvas.Valid() {
			focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if p.Disabled() || chromeSnap.disabled || !chromeSnap.focusWithin || chromeSnap.app == Borderless {
					return
				}
				tok := resolvePaintTokens(chromeSnap.tok, p.Theme())
				if chromeSnap.app == Underlined {
					paintUnderlinedFocusBar(p, r, tok, chromeSnap.invalid)
					return
				}
				tok.PaintFocusRing(p, r, chromeSnap.radius, chromeSnap.invalid)
			})
		}

		chromeInit := false
		ui.Watch(func() inputChromeSnap {
			tok, _, app, radius, _, _, filledQuiet, _, dis, _, inv, foc := computeFrameState()
			return inputChromeSnap{
				tok:         tok,
				app:         app,
				radius:      radius,
				focusWithin: foc,
				disabled:    dis,
				invalid:     inv,
				filledQuiet: filledQuiet,
			}
		}, func(next, _ inputChromeSnap) {
			chromeSnap = next
			if chromeInit {
				if bgCanvas.Valid() {
					bgCanvas.Repaint()
				}
				if focusCanvas.Valid() {
					focusCanvas.Repaint()
				}
			}
			chromeInit = true
		})

		renderEditor := func() {
			ui.DynamicOn(editGenSig.Get, func(gen uint64) {
				hub := overlay.NewInputHub()
				var ed *ui.TextInputElement
				wrap := hub.Wrap(func() {
					ed = ui.TextInputBase(draftSig)
					if labelDyn {
						ed.Element.Label(readLabel)
					} else if o.Label != "" {
						ed.Element.Label(o.Label)
					}
					ed.ReadOnly(readOnlyMemo)
					ed.Element.Invalid(invalidMemo).FocusRing(false).DimDisabled(false)

					tok0 := tokens.Peek()
					sz0 := ui.Untrack(readSize)
					fontSize0 := tok0.Typography.Body
					if sz0 == button.Compact || sz0 == button.Mini {
						fontSize0 = tok0.Typography.Caption
					}
					editW := core.DisplaySlotWidth()
					if editW <= 0 {
						font := resolveFontFamily(tok0, false)
						tw := ui.ShapeText(core.Draft, s.Of(s.Font(font), s.FontSize(fontSize0), s.FontFeatures("tnum")), 0).Width
						editW = core.EditWidth(tw)
					}

					ed.Element.Style(
						s.Width(editW),
						s.Grow(1),
						s.MinWidth(0),
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							sz := readSize()
							app := readApp()
							dis := disabledMemo.Get()
							innerH := sz.Height() - 2
							if app == Borderless {
								innerH = sz.Height()
							}
							fontSize := tok.Typography.Body
							if sz == button.Compact || sz == button.Mini {
								fontSize = tok.Typography.Caption
							}
							padStart := float32(12)
							if readPrefix() != "" {
								padStart = 0
							}
							padEnd := float32(8)
							if readSuffix() != "" {
								padEnd = 4
							}
							ink := tok.Text.Primary
							if dis {
								ink = tok.Disabled.Text
							}
							return s.Of(
								s.Height(innerH),
								s.Padding(s.Pad(0, padEnd, 0, padStart).Logical()),
								s.FontSize(fontSize),
								s.TextColor(ink),
								s.CaretColor(ink),
								s.SelectionColor(tok.Selection.TextSurface),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)

					keys := overlay.TrackPreeditOn(ed, hub, func(ev ui.InputEvent, _ bool) {
						if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
							tabBlurArmed = true
							c.Post(func() { tabBlurArmed = false })
						}
					})
					activeEdKeys = keys

					// Preedit key guard: suppress candidate Enter/Escape/Up/Down.
					ed.Element.OnKey(func(ev ui.KeyEvent) bool {
						if !ed.Composing() && !keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods}) {
							return false
						}
						switch ev.Key {
						case ui.KeyEnter, ui.KeyEscape, ui.KeyUp, ui.KeyDown:
							return true
						}
						return false
					})

					ed.OnTextKey(func(k ui.TextKey) bool {
						return k.Key == ui.KeyEnter && keys.Composing(k)
					})
					ed.OnSubmit(func() {
						submitEdit(ed, gen)
					})
					ed.Element.OnChange(func() {
						if !liveActive() || core.EditorGeneration() != gen {
							return
						}
						if !checkFocusedEnabled(ed.Element, probe) {
							return
						}
						core.Draft = draftSig.Peek()
						if !core.Editing() {
							core.BeginEditFromInvalid(ui.Untrack(readValue).Peek())
						}
						core.ValidateDraft()
						bumpState()
					})

					keys.OnShortcut(ed.Element, 0, ui.KeyEscape, func() {
						cancelEdit(ed, gen)
					})
					keys.OnShortcut(ed.Element, 0, ui.KeyUp, func() {
						stepFromEditor(ed, 1)
					})
					keys.OnShortcut(ed.Element, 0, ui.KeyDown, func() {
						stepFromEditor(ed, -1)
					})
					keys.OnShortcut(ed.Element, ui.Shift, ui.KeyUp, func() {
						stepFromEditor(ed, 10)
					})
					keys.OnShortcut(ed.Element, ui.Shift, ui.KeyDown, func() {
						stepFromEditor(ed, -10)
					})

					wasFocused := false
					ui.Watch(ed.Element.Focused, func(now, _ bool) {
						if !alive {
							return
						}
						if now {
							pendingBlur.active = false
							if !core.Editing() && liveActive() {
								core.BeginEditFromInvalid(ui.Untrack(readValue).Peek())
							}
						}
						if wasFocused && !now && core.Editing() && core.EditorGeneration() == gen && liveActive() {
							pb := numberPendingBlur{
								active:   true,
								edGen:    gen,
								ownerGen: ownerGenSig.Peek(),
								availGen: availGenSig.Peek(),
								draft:    draftSig.Peek(),
								sig:      ui.Untrack(readValue),
							}
							if tabBlurArmed {
								tabBlurArmed = false
								commitPendingBlur(pb)
							} else {
								pendingBlur = pb
								probe.Repaint()
							}
						}
						wasFocused = now
						core.SetWasEditorFocused(now)
					})

					if !isDisabledNow() && !readOnlyMemo.Peek() && core.TakePendingFocusEditor() {
						ed.Element.Focus()
					}
				})
				wrap.Style(s.Grow(1), s.MinWidth(0)).OnPressOutside(func() {
					if pendingBlur.active {
						pb := pendingBlur
						pendingBlur.active = false
						commitPendingBlur(pb)
					}
				})
				activeEd = ed
				primaryEl = ed.Element
				if errTextEl.Valid() {
					ed.Element.ErrorMessage(errTextEl)
				}
				ui.OnCleanup(func() {
					if activeEd == ed {
						activeEd = nil
						activeEdKeys = nil
					}
				})
			})
		}

		renderDisplay := func() {
			core.SetWasEditorFocused(false)
			slot := ui.ButtonBase().
				FocusRing(false).DimDisabled(false).
				Role(ui.RoleTextField).
				ReadOnly(readOnlyMemo).
				Value(canonicalMemo)
			if labelDyn {
				slot.Label(readLabel)
			} else if o.Label != "" {
				slot.Label(o.Label)
			}
			slot.Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Dynamic(func() s.Attr {
					sz := readSize()
					app := readApp()
					dis := disabledMemo.Get()
					ro := readOnlyMemo.Get()
					innerH := sz.Height() - 2
					if app == Borderless {
						innerH = sz.Height()
					}
					padStart := float32(12)
					if readPrefix() != "" {
						padStart = 0
					}
					padEnd := float32(8)
					if readSuffix() != "" {
						padEnd = 4
					}
					var curAttr s.Attr
					if !dis && !ro {
						if readScrub() {
							curAttr = s.Cursor(s.CursorResizeEW)
						} else {
							curAttr = s.Cursor(s.CursorText)
						}
					}
					return s.Of(
						s.Height(innerH),
						s.Padding(s.Pad(0, padEnd, 0, padStart).Logical()),
						curAttr,
					)
				}),
			)

			// Update accessible Range whenever limits/value change.
			ui.Watch(stateRevSig.Get, func(_, _ uint64) {
				if !slot.Valid() {
					return
				}
				if minF, maxF, nowF, ok := core.Range(); ok {
					slot.Range(minF, maxF, nowF)
				}
			})

			// Pointer press/scrub/release with WindowToLocal projection and
			// synchronous ancestor-disable confirmation via ObserveInput.
			scrubGen := uint64(0)
			scrubEdges := uint64(0)
			scrubPressed := false
			observedUp := false
			cancelScrub := func() {
				if !scrubPressed {
					return
				}
				scrubPressed = false
				observedUp = false
				sig := ui.Untrack(readValue)
				_, _ = core.ApplyDisplayEvent(sig.Peek(), inputcore.DisplayEvent{
					Kind:     inputcore.DisplayPointerUp,
					Canceled: true,
				}, ui.Untrack(readScrub))
				bumpState()
			}
			slot.ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
					observedUp = true
				}
			})
			// Retire an active scrub whenever another pointer press (including a
			// secondary press on a sibling control) steals SDK capture.
			slot.OnPressOutside(cancelScrub)

			slot.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Button != 0 {
					cancelScrub()
					return
				}
				if ev.Button != 0 && ev.Kind != ui.PointerCancel {
					return
				}
				switch ev.Kind {
				case ui.PointerPress:
					if !liveActive() || !checkFocusedEnabled(slot, probe) {
						return
					}
					core.SetDisplaySlotWidth(slot.LayoutBounds().W)
					scrubPressed = true
					observedUp = false
					scrubGen = availGenSig.Peek()
					scrubEdges = probe.DisabledEdges()
					lx := projectLocalX(slot, ev)
					sig := ui.Untrack(readValue)
					next, changed := core.ApplyDisplayEvent(sig.Peek(), inputcore.DisplayEvent{
						Kind:  inputcore.DisplayPointerDown,
						X:     lx,
						Shift: ev.Mods&ui.Shift != 0,
					}, ui.Untrack(readScrub))
					applyHost(sig, next, changed)
				case ui.PointerMove:
					if !scrubPressed {
						return
					}
					if !liveActive() || availGenSig.Peek() != scrubGen || probe.DisabledEdges() != scrubEdges || !checkFocusedEnabled(slot, probe) {
						scrubPressed = false
						core.AdoptHost(ui.Untrack(readValue).Peek())
						return
					}
					lx := projectLocalX(slot, ev)
					sig := ui.Untrack(readValue)
					next, changed := core.ApplyDisplayEvent(sig.Peek(), inputcore.DisplayEvent{
						Kind:  inputcore.DisplayPointerMove,
						X:     lx,
						Shift: ev.Mods&ui.Shift != 0,
					}, ui.Untrack(readScrub))
					applyHost(sig, next, changed)
				case ui.PointerRelease:
					if !scrubPressed {
						return
					}
					wasPressed := scrubPressed
					gotUp := observedUp
					genOK := availGenSig.Peek() == scrubGen
					edgesOK := probe.DisabledEdges() == scrubEdges
					scrubPressed = false
					observedUp = false
					if !wasPressed {
						return
					}
					canceled := !gotUp || !genOK || !edgesOK || !liveActive() || !checkFocusedEnabled(slot, probe)
					lx := projectLocalX(slot, ev)
					sig := ui.Untrack(readValue)
					next, changed := core.ApplyDisplayEvent(sig.Peek(), inputcore.DisplayEvent{
						Kind:     inputcore.DisplayPointerUp,
						X:        lx,
						Shift:    ev.Mods&ui.Shift != 0,
						Canceled: canceled,
					}, ui.Untrack(readScrub))
					applyHost(sig, next, changed)
					bumpState()
				case ui.PointerCancel:
					cancelScrub()
				}
			})

			slot.OnKey(func(ev ui.KeyEvent) bool {
				if swallowCandidateKey {
					swallowCandidateKey = false
					return true
				}
				if !liveActive() || !checkFocusedEnabled(slot, probe) {
					return false
				}
				dev, ok := toCoreDisplayKeyEvent(ev)
				if !ok {
					return false
				}
				if !core.AcceptDisplayEvent(dev) {
					return false
				}
				core.ClearDisplayEvents()
				core.SetDisplaySlotWidth(slot.LayoutBounds().W)
				sig := ui.Untrack(readValue)
				next, changed := core.ApplyDisplayEvent(sig.Peek(), dev, ui.Untrack(readScrub))
				applyHost(sig, next, changed)
				bumpState()
				return true
			})

			slotInView := slot.InView(ui.InViewOptions{})
			slot.Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Overflow(s.Clip)).
					AccessHidden(true).Children(func() {
					motion.NumericText(canonicalMemo, rollValMemo, motion.NumericOptions{
						Tempo: motion.NumericCompact,
						ReduceMotionFunc: func() bool {
							red := reduceReader.Get()
							dis := disabledMemo.Get()
							ro := readOnlyMemo.Get()
							ed := showEditorMemo.Get()
							hid := winHidden.Get()
							act := winActive.Get()
							iv := inView.Get()
							siv := slotInView.Get()
							return red || dis || ro || ed || hid || !act || !iv || !siv
						},
					}).AccessHidden(true).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							sz := readSize()
							fontSize := tok.Typography.Body
							if sz == button.Compact || sz == button.Mini {
								fontSize = tok.Typography.Caption
							}
							ink := tok.Text.Primary
							if disabledMemo.Get() {
								ink = tok.Disabled.Text
							}
							return s.Of(
								s.FontSize(fontSize),
								s.TextColor(ink),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)
				})
			})

			displaySlot = slot
			primaryEl = slot
			if errTextEl.Valid() {
				slot.ErrorMessage(errTextEl)
			}
			ui.Watch(showEditorMemo.Get, func(showEd, _ bool) {
				if !alive || !slot.Valid() {
					return
				}
				slot.Hidden(showEd)
				if !showEd {
					core.SetWasEditorFocused(false)
					primaryEl = slot
					if errTextEl.Valid() {
						slot.ErrorMessage(errTextEl)
					}
					if !isDisabledNow() && core.TakePendingFocusDisplay() {
						slot.Focus()
					}
				}
			})
			ui.OnCleanup(func() {
				if displaySlot == slot {
					displaySlot = ui.Element{}
				}
			})
		}

		renderStepper := func(labelKey string, icon *ui.SVG, direction int64, atLimitMemo *ui.Memo[bool], guardSlot **pressReleaseGuard) {
			stepBlocked := ui.NewMemo(func() bool {
				return readOwnDis() || readOnlyMemo.Get() || atLimitMemo.Get()
			})
			labelFn := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
			}
			btn := button.Button(labelFn, button.Options{
				Icon: icon,
				Style: button.Style{
					Variant:          button.Quiet,
					Size:             ui.Untrack(readSize),
					IconOnly:         true,
					DisabledFunc:     stepBlocked.Get,
					ReduceMotionFunc: reduceReader.Get,
				},
			}).DimDisabled(false).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				sz := readSize()
				btnSide := max(float32(22), sz.Height()-8)
				if sz.Height() < theme.ControlHeightSmall {
					btnSide = max(float32(16), sz.Height()-4)
				}
				return s.Of(
					s.Width(btnSide),
					s.Height(btnSide),
					s.Radius(theme.NestedRadius(tok.Radius.Control, 2)),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
				)
			}))
			stepGen := ui.NewSignal(uint64(1)).OwnedWrite()
			guard := attachPressReleaseGuard(btn, stepGen.Peek, probe, func() bool {
				return stepBlocked.Peek() || !liveActive()
			})
			*guardSlot = guard
			ui.Watch(func() uint64 {
				// Combine availGen + atLimit transitions so hitting a bound or
				// losing availability retires any in-flight pointer press.
				lim := uint64(0)
				if atLimitMemo.Get() {
					lim = 1
				}
				return (availGenSig.Get() << 1) | lim
			}, func(_, _ uint64) {
				stepGen.Set(stepGen.Peek() + 1)
				guard.Invalidate()
			})
			btn.OnClick(func() {
				if !guard.AllowClick() || atLimitMemo.Peek() {
					return
				}
				stepButton(direction)
			})
		}

		frame.Children(func() {
			renderPrefix := func() {
				var t ui.Element
				if prefixDyn {
					t = ui.Text(readPrefix)
				} else {
					t = ui.Text(o.Prefix)
				}
				t.AccessHidden(true).Style(
					s.SingleLine(true),
					s.NoShrink(true),
					s.Padding(s.Pad(0, 4, 0, 12).Logical()),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						fontSize := tok.Typography.Body
						if sz == button.Compact || sz == button.Mini {
							fontSize = tok.Typography.Caption
						}
						hint := tok.Text.Muted
						if disabledMemo.Get() {
							hint = tok.Disabled.Text
						}
						return s.Of(s.FontSize(fontSize), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}),
				)
			}
			if prefixDyn {
				ui.Show(func() bool { return readPrefix() != "" }, renderPrefix)
			} else if o.Prefix != "" {
				renderPrefix()
			}

			renderDisplay()
			ui.Show(showEditorMemo, renderEditor)

			renderSuffix := func() {
				var t ui.Element
				if suffixDyn {
					t = ui.Text(readSuffix)
				} else {
					t = ui.Text(o.Suffix)
				}
				t.AccessHidden(true).Style(
					s.SingleLine(true),
					s.NoShrink(true),
					s.Padding(s.Pad(0, 6, 0, 0).Logical()),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						fontSize := tok.Typography.Body
						if sz == button.Compact || sz == button.Mini {
							fontSize = tok.Typography.Caption
						}
						hint := tok.Text.Muted
						if disabledMemo.Get() {
							hint = tok.Disabled.Text
						}
						return s.Of(s.FontSize(fontSize), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
					}),
				)
			}
			if suffixDyn {
				ui.Show(func() bool { return readSuffix() != "" }, renderSuffix)
			} else if o.Suffix != "" {
				renderSuffix()
			}

			ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(2),
				s.Dynamic(func() s.Attr {
					sz := readSize()
					stepperPadEnd := float32(3)
					if sz.Height() < theme.ControlHeightSmall {
						stepperPadEnd = 2
					}
					return s.Padding(s.Pad(0, stepperPadEnd, 0, 0).Logical())
				}),
			).Children(func() {
				renderStepper("numberInputDecrease", icons.Minus(), -1, atLimitDecMemo, &decGuard)
				renderStepper("numberInputIncrease", icons.Plus(), 1, atLimitIncMemo, &incGuard)
			})
		})

		ui.Show(func() bool { return faultMsgMemo.Get() != "" }, func() {
			t := ui.Text(faultMsgMemo).Style(
				s.LineHeight(1.5),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Status.Danger.Text),
					)
				}),
			)
			errTextEl = t
			if primaryEl.Valid() {
				primaryEl.ErrorMessage(t)
			}
			ui.OnCleanup(func() {
				if errTextEl == t {
					errTextEl = ui.Element{}
				}
			})
		})
	})

	return root
}
