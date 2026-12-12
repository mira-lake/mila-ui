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
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
// Optional *Func fields override their static counterparts reactively when non-nil.
type AutoValueOptions struct {
	Label            string
	LabelFunc        func() string
	AutoValue        string
	AutoValueFunc    func() string
	BadgeLabel       string
	BadgeLabelFunc   func() string
	SeedText         string
	SeedTextFunc     func() string
	Placeholder      string
	PlaceholderFunc  func() string
	ResetLabel       string
	ResetLabelFunc   func() string
	Icon             *ui.SVG
	IconFunc         func() *ui.SVG
	Size             theme.ControlSize
	SizeFunc         func() theme.ControlSize
	Appearance       Appearance
	AppearanceFunc   func() Appearance
	Monospace        bool
	MonospaceFunc    func() bool
	MaxLength        int
	MaxLengthFunc    func() int
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	Invalid          bool
	InvalidFunc      func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// ValueFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	ValueFunc func() *ui.Signal[string]
	OnChange  func(string)
	OnSubmit  func(string)
}

var autoRootBase = s.Of(
	s.Width(s.Fill),
	s.MinWidth(0),
)

// AutoValue builds a fixed-height click-to-edit input that displays a resting
// automatic value when value is empty and transitions in-place to a native
// TextInputBase seeded with o.SeedText (caret at end, no selection) on click.
// Passing a nil value creates a local fallback draft.
func AutoValue(value *ui.Signal[string], o AutoValueOptions) ui.Element {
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
	readAutoVal, _ := readers.Option(o.AutoValue, o.AutoValueFunc)
	readBadge, _ := readers.Option(o.BadgeLabel, o.BadgeLabelFunc)
	readSeed, _ := readers.Option(o.SeedText, o.SeedTextFunc)
	readPlaceholder, _ := readers.Option(o.Placeholder, o.PlaceholderFunc)
	readResetLabel, _ := readers.Option(o.ResetLabel, o.ResetLabelFunc)
	readIcon, iconDyn := readers.Option(o.Icon, o.IconFunc)
	readSize, _ := readers.Option(o.Size, o.SizeFunc)
	readApp, _ := readers.Option(o.Appearance, o.AppearanceFunc)
	readMono, _ := readers.Option(o.Monospace, o.MonospaceFunc)
	readMaxLen, maxLenDyn := readers.Option(o.MaxLength, o.MaxLengthFunc)
	readOwnDis, ownDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readRO, _ := readers.Option(o.ReadOnly, o.ReadOnlyFunc)
	readInv, _ := readers.Option(o.Invalid, o.InvalidFunc)
	reduceReader := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	var core inputcore.AutoValueState
	core.SyncHost(ui.Untrack(readValue).Peek(), false)

	stateRevSig := ui.NewSignal(uint64(1)).OwnedWrite()
	editGenSig := ui.NewSignal(core.EditorGen()).OwnedWrite()
	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	availGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	draftSig := ui.NewSignal(core.Draft).OwnedWrite()
	hoveredSig := ui.NewSignal(false).OwnedWrite()

	bumpState := func() {
		if !alive {
			return
		}
		if draftSig.Peek() != core.Draft {
			draftSig.Set(core.Draft)
		}
		if eg := core.EditorGen(); editGenSig.Peek() != eg {
			editGenSig.Set(eg)
		}
		stateRevSig.Set(stateRevSig.Peek() + 1)
	}

	root := ui.Box().BaseStyle(autoRootBase).DimDisabled(false)
	if ownDisDyn {
		root.Disabled(readOwnDis)
	} else if o.Disabled {
		root.Disabled(true)
	}

	probe := attachDisabledProbe(root, true, readOwnDis, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()

	disabledMemo := ui.NewMemo(func() bool {
		return readOwnDis() || probe.Get()
	})
	readOnlyMemo := ui.NewMemo(readRO)
	invalidMemo := ui.NewMemo(readInv)

	var frame ui.Element
	var triggerEl ui.Element
	var triggerGuard, resetGuard *pressReleaseGuard

	type autoPendingBlur struct {
		active   bool
		edGen    uint64
		ownerGen uint64
		availGen uint64
		draft    string
		sig      *ui.Signal[string]
	}
	var pendingBlur autoPendingBlur
	var tabBlurArmed bool

	everInView := false
	isOffscreenNow := func() bool {
		if inView.Peek() {
			everInView = true
			return false
		}
		return everInView || (frame.Valid() && frame.LayoutBounds().W > 0)
	}

	unavailableMemo := ui.NewMemo(func() bool {
		dis := disabledMemo.Get()
		ro := readOnlyMemo.Get()
		hid := winHidden.Get()
		iv := inView.Get()
		if iv {
			everInView = true
		}
		return dis || ro || hid || (everInView && !iv)
	})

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

	// Reconcile bound signal pointer, external writes, and availability changes.
	type autoSyncSnap struct {
		orig    *ui.Signal[string]
		val     string
		unavail bool
	}
	curOwner := ui.Untrack(readOrigValue)
	syncInit := false
	wasUnavail := ui.Untrack(unavailableMemo.Peek)

	readers.WatchSnapshot(func() autoSyncSnap {
		orig := readOrigValue()
		sig := fallback
		if orig != nil {
			sig = orig
		}
		return autoSyncSnap{
			orig:    orig,
			val:     sig.Get(),
			unavail: unavailableMemo.Get(),
		}
	}, func(next, _ autoSyncSnap) {
		if !alive {
			return
		}
		if !syncInit {
			syncInit = true
			return
		}
		ownerChanged := next.orig != curOwner
		if ownerChanged {
			curOwner = next.orig
			if next.orig == nil {
				fallback.Set("")
				next.val = ""
			}
			wasUnavail = next.unavail
			pendingBlur.active = false
			ownerGenSig.Set(ownerGenSig.Peek() + 1)
			availGenSig.Set(availGenSig.Peek() + 1)
			if triggerGuard != nil {
				triggerGuard.Invalidate()
			}
			if resetGuard != nil {
				resetGuard.Invalidate()
			}
			core = inputcore.AutoValueState{}
			core.SyncHost(next.val, next.unavail)
			bumpState()
			return
		}

		if next.unavail != wasUnavail {
			wasUnavail = next.unavail
			if next.unavail {
				pendingBlur.active = false
			}
			availGenSig.Set(availGenSig.Peek() + 1)
			if triggerGuard != nil {
				triggerGuard.Invalidate()
			}
			if resetGuard != nil {
				resetGuard.Invalidate()
			}
		}

		prevEditing := core.Editing()
		prevGen := core.EditorGen()
		core.SyncHost(next.val, next.unavail)
		if prevEditing != core.Editing() || prevGen != core.EditorGen() {
			pendingBlur.active = false
			bumpState()
		}
	})

	showEditorMemo := ui.NewMemo(func() bool {
		_ = stateRevSig.Get()
		return !unavailableMemo.Get() && core.Editing()
	})

	applyEffective := func(sig *ui.Signal[string], next string, changed bool) {
		if sig.Peek() != next {
			sig.Set(next)
		}
		bumpState()
		if changed && o.OnChange != nil {
			o.OnChange(next)
		}
	}

	commitPendingBlur := func(pb autoPendingBlur) {
		if !pb.active || !alive || !liveActive() {
			return
		}
		if ownerGenSig.Peek() != pb.ownerGen || availGenSig.Peek() != pb.availGen {
			return
		}
		if !core.Editing() || core.EditorGen() != pb.edGen {
			return
		}
		sig := ui.Untrack(readValue)
		if sig != pb.sig {
			return
		}
		core.Draft = pb.draft
		final, changed, ok := core.FinishEdit(sig.Peek(), pb.edGen, false)
		if ok {
			applyEffective(sig, final, changed)
		}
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

	root.Children(func() {
		frame = ui.Row().BaseStyle(inputFrameBase).DimDisabled(false)
		attachHoverProbe(frame, func(h bool) {
			if alive {
				hoveredSig.Set(h)
			}
		})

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
			compact := sz == button.Compact || sz == button.Mini
			radius = tok.Radius.Control
			if compact {
				radius = tok.Radius.Small
			}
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
			hovered := !unavailableMemo.Get() && !showEditorMemo.Get() && hoveredSig.Get()
			if hovered && !inv && !foc && !borderless && !filledQuiet {
				edge = tok.Border.Strong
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

		bgCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
		focusCanvas, _ := paintutil.PassiveCanvas(frame, paintutil.CanvasStyle)
		readChrome := paintutil.Bind(func() inputChromeSnap {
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
		}, bgCanvas, focusCanvas)
		if bgCanvas.Valid() {
			bgCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				chromeSnap := readChrome()
				if p.Disabled() || chromeSnap.disabled || !chromeSnap.filledQuiet {
					return
				}
				tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
				if tok.Traits.StrokeElevation {
					drawFilledBottomRule(p, r, tok.Border.Control, chromeSnap.radius)
				}
			})
		}
		if focusCanvas.Valid() {
			focusCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				chromeSnap := readChrome()
				if p.Disabled() || chromeSnap.disabled || !chromeSnap.focusWithin || chromeSnap.app == Borderless {
					return
				}
				tok := paintutil.PaintTokens(chromeSnap.tok, p.Theme())
				if chromeSnap.app == Underlined {
					paintUnderlinedFocusBar(p, r, tok, chromeSnap.invalid)
					return
				}
				if outer, ok := outerFocusRect(frame, focusCanvas, r); ok {
					tok.PaintFocusRing(p, outer, chromeSnap.radius, chromeSnap.invalid)
				}
			})
		}

		renderLeading := func() {
			ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					sz := readSize()
					app := readApp()
					compact := sz == button.Compact || sz == button.Mini
					padX, affixInner := float32(12), float32(8)
					if compact {
						padX, affixInner = 8, 6
					}
					leadStart := padX
					if app == Borderless {
						leadStart = 0
					}
					return s.Padding(s.Pad(0, affixInner, 0, leadStart).Logical())
				}),
			).Children(func() {
				var iconEl ui.Element
				if iconDyn {
					iconEl = ui.Icon(readIcon)
				} else {
					iconEl = ui.Icon(o.Icon)
				}
				iconEl.AccessHidden(true).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					side := readSize().IconSize()
					hint := tok.Text.Muted
					if disabledMemo.Get() {
						hint = tok.Disabled.Text
					}
					return s.Of(
						s.Width(side),
						s.Height(side),
						s.TextColor(hint),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}))
			})
		}

		renderEditor := func() {
			ui.DynamicOn(editGenSig.Get, func(gen uint64) {
				hub := overlay.NewInputHub()
				var ed *ui.TextInputElement
				wrap := hub.Wrap(func() {
					ed = ui.TextInputBase(draftSig)
					stopCaretOnCleanup(ed)
					if labelDyn {
						ed.Element.Label(readLabel)
					} else if o.Label != "" {
						ed.Element.Label(o.Label)
					}
					ed.Placeholder(func() string {
						if ph := readPlaceholder(); ph != "" {
							return ph
						}
						return readAutoVal()
					})
					ed.ReadOnly(readOnlyMemo)
					ed.Element.Invalid(invalidMemo).FocusRing(false).DimDisabled(false)
					if maxLenDyn {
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

					ed.Element.Style(
						s.Grow(1),
						s.MinWidth(0),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							sz := readSize()
							app := readApp()
							dis := disabledMemo.Get()
							compact := sz == button.Compact || sz == button.Mini
							borderless := app == Borderless
							fontSize := tok.Typography.Body
							padX := float32(12)
							if compact {
								fontSize = tok.Typography.Caption
								padX = 8
							}
							editorH := sz.Height() - 2
							if borderless {
								editorH = sz.Height()
							}
							innerPadX := padX
							if borderless {
								innerPadX = 0
							}
							padStart := innerPadX
							if readIcon() != nil {
								padStart = 0
							}
							ink, hint := tok.Text.Primary, tok.Text.Muted
							if dis {
								ink, hint = tok.Disabled.Text, tok.Disabled.Text
							}
							return s.Of(
								s.Height(editorH),
								s.Padding(s.Pad(0, innerPadX, 0, padStart).Logical()),
								s.Font(resolveFontFamily(tok, readMono())),
								s.FontSize(fontSize),
								s.TextColor(ink),
								s.PlaceholderColor(hint),
								s.CaretColor(ink),
								s.SelectionColor(tok.Selection.TextSurface),
								s.Disabled(
									s.TextColor(tok.Disabled.Text),
									s.PlaceholderColor(tok.Disabled.Text),
								),
							)
						}),
					)

					keys := overlay.TrackPreeditOn(ed, hub, func(ev ui.InputEvent, _ bool) {
						if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
							tabBlurArmed = true
							c.Post(func() { tabBlurArmed = false })
						}
					})
					ed.Element.OnKey(func(ev ui.KeyEvent) bool {
						if (ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape) &&
							(ed.Composing() || keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods})) {
							return true
						}
						return false
					})
					ed.OnTextKey(func(k ui.TextKey) bool {
						return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && keys.Composing(k)
					})

					escaped := false
					keys.OnShortcut(ed.Element, 0, ui.KeyEscape, func() {
						if !liveActive() || !mount.FocusedEnabled(ed.Element, probe) {
							return
						}
						escaped = true
						pendingBlur.active = false
						sig := ui.Untrack(readValue)
						origin, changed, ok := core.CancelEdit(sig.Peek(), gen)
						if ok {
							applyEffective(sig, origin, changed)
							if core.TakePendingFocusDisplay() && triggerEl.Valid() && !isDisabledNow() {
								triggerEl.Focus()
							}
						}
					})

					ed.Element.OnChange(func() {
						if escaped || !liveActive() || !mount.FocusedEnabled(ed.Element, probe) {
							return
						}
						sig := ui.Untrack(readValue)
						core.Draft = draftSig.Peek()
						next, changed, ok := core.ApplyDraftChange(sig.Peek(), gen)
						if ok {
							applyEffective(sig, next, changed)
						}
					})

					ed.OnSubmit(func() {
						if !liveActive() || !mount.FocusedEnabled(ed.Element, probe) {
							return
						}
						pendingBlur.active = false
						startOwner := ownerGenSig.Peek()
						startAvail := availGenSig.Peek()
						bound := ui.Untrack(readValue)
						core.Draft = draftSig.Peek()
						final, changed, ok := core.FinishEdit(bound.Peek(), gen, true)
						if !ok {
							return
						}
						applyEffective(bound, final, changed)
						ui.Flush()
						if core.TakePendingFocusDisplay() && triggerEl.Valid() && !isDisabledNow() {
							triggerEl.Focus()
						}
						// Re-validate live state after OnChange before firing OnSubmit.
						// triggerEl.Focus() above is refused synchronously if OnChange
						// disabled any ancestor, leaving frame.FocusWithin() false.
						if !alive || o.OnSubmit == nil || !liveActive() {
							return
						}
						if ownerGenSig.Peek() != startOwner || availGenSig.Peek() != startAvail {
							return
						}
						if !frame.Valid() || !ui.Untrack(frame.FocusWithin) {
							return
						}
						if ui.Untrack(readValue) != bound || bound.Peek() != final {
							return
						}
						o.OnSubmit(final)
					})

					wasFocused := false
					ui.Watch(ed.Element.Focused, func(now, _ bool) {
						if !alive {
							return
						}
						if now {
							pendingBlur.active = false
						}
						if wasFocused && !now && !escaped && core.Editing() && core.EditorGen() == gen && liveActive() {
							pb := autoPendingBlur{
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

					if caret, ok := core.TakePendingFocusEditor(); ok && !isDisabledNow() && !readOnlyMemo.Peek() {
						ed.Element.Focus()
						ed.SetTextSelection(caret, caret)
					}
				})
				wrap.Style(s.Grow(1), s.MinWidth(0)).OnPressOutside(func() {
					if pendingBlur.active {
						pb := pendingBlur
						pendingBlur.active = false
						commitPendingBlur(pb)
					}
				})
			})
		}

		renderDisplay := func() {
			core.SetWasEditorFocused(false)
			type dispSnap struct {
				text string
				kind inputcore.AutoDisplayKind
			}
			dispMemo := ui.NewMemo(func() dispSnap {
				txt, kind := inputcore.ResolveAutoDisplay(readValue().Get(), readAutoVal(), readPlaceholder())
				return dispSnap{text: txt, kind: kind}
			})
			isAutoMemo := ui.NewMemo(func() bool {
				return dispMemo.Get().kind != inputcore.AutoDisplayCustom
			})
			dispTextMemo := ui.NewMemo(func() string {
				return dispMemo.Get().text
			})

			triggerDisabled := ui.NewMemo(func() bool {
				return readOwnDis() || readOnlyMemo.Get()
			})

			var labelSource func() string
			if labelDyn {
				labelSource = readLabel
			} else {
				labelSource = func() string { return o.Label }
			}

			trigger := button.Button(labelSource, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         ui.Untrack(readSize),
					DisabledFunc: triggerDisabled.Get,
					ReduceMotion: true,
				},
				Content: func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							sz := readSize()
							gap := float32(8)
							if sz == button.Compact || sz == button.Mini {
								gap = 6
							}
							return s.Gap(gap)
						}),
					).AccessHidden(true).Children(func() {
						ui.Text(dispTextMemo).Style(
							s.Grow(1),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.FontWeight(400),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								sz := readSize()
								fontSize := tok.Typography.Body
								if sz == button.Compact || sz == button.Mini {
									fontSize = tok.Typography.Caption
								}
								kind := dispMemo.Get().kind
								ink := tok.Text.Primary
								switch kind {
								case inputcore.AutoDisplayAuto:
									ink = tok.Text.Secondary
								case inputcore.AutoDisplayPlaceholder:
									ink = tok.Text.Muted
								}
								if disabledMemo.Get() {
									ink = tok.Disabled.Text
								}
								return s.Of(
									s.Font(resolveFontFamily(tok, readMono())),
									s.FontSize(fontSize),
									s.TextColor(ink),
									s.Disabled(s.TextColor(tok.Disabled.Text)),
								)
							}),
						)

						showBadge := ui.NewMemo(func() bool {
							return isAutoMemo.Get() && readBadge() != ""
						})
						ui.Show(showBadge, func() {
							ui.Box().Style(
								s.Padding(0, 5),
								s.NoShrink(true),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									sz := readSize()
									compact := sz == button.Compact || sz == button.Mini
									radius := tok.Radius.Control
									if compact {
										radius = tok.Radius.Small
									}
									badgeH := float32(18)
									if sz == button.Compact {
										badgeH = 16
									} else if sz == button.Mini {
										badgeH = 14
									}
									badgeBg := tok.Surface.Raised
									if tok.Mode == theme.AppearanceLight {
										badgeBg = tok.Surface.Base
									}
									badgeBg = tok.RestingSurface(badgeBg)
									badgeEdge := tok.ControlInsetBorder()
									return s.Of(
										s.Height(badgeH),
										s.Radius(theme.NestedRadius(radius, 2)),
										s.Background(badgeBg),
										s.BorderWidth(theme.BorderWidthBase),
										s.BorderColor(badgeEdge),
									)
								}),
							).Children(func() {
								ui.Text(readBadge).Style(
									s.FontWeight(500),
									s.SingleLine(true),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										sz := readSize()
										fontSize := tok.Typography.Body
										if sz == button.Compact || sz == button.Mini {
											fontSize = tok.Typography.Caption
										}
										badgeFont := max(float32(10), fontSize-1.5)
										hint := tok.Text.Muted
										if disabledMemo.Get() {
											hint = tok.Disabled.Text
										}
										return s.Of(
											s.Font(resolveFontFamily(tok, false)),
											s.FontSize(badgeFont),
											s.TextColor(hint),
											s.Disabled(s.TextColor(tok.Disabled.Text)),
										)
									}),
								)
							})
						})
					})
				},
			}).FocusRing(false).DimDisabled(false).
				Role(ui.RoleTextField).
				ReadOnly(readOnlyMemo).
				Invalid(invalidMemo).
				Value(dispTextMemo).
				Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Background(s.Transparent),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Justify(s.Start),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						app := readApp()
						compact := sz == button.Compact || sz == button.Mini
						borderless := app == Borderless
						padX := float32(12)
						radius := tok.Radius.Control
						if compact {
							padX = 8
							radius = tok.Radius.Small
						}
						editorH := sz.Height() - 2
						innerPadX := padX
						if borderless {
							editorH = sz.Height()
							innerPadX = 0
						}
						displayPadStart := innerPadX
						if readIcon() != nil {
							displayPadStart = 0
						}
						displayPadEnd := innerPadX
						isAuto := isAutoMemo.Get()
						unavail := unavailableMemo.Get()
						if isAuto && readBadge() != "" {
							displayPadEnd = max(float32(3), innerPadX-4)
						} else if !isAuto && !unavail {
							displayPadEnd = 2
						}
						var curAttr s.Attr
						if !unavail {
							curAttr = s.Cursor(s.CursorText)
						}
						return s.Of(
							s.Height(editorH),
							s.Padding(s.Pad(0, displayPadEnd, 0, displayPadStart).Logical()),
							s.Radius(theme.NestedRadius(radius, 1)),
							curAttr,
						)
					}),
				)

			guard := attachPressReleaseGuard(trigger, availGenSig.Peek, probe, func() bool {
				return !liveActive()
			})
			triggerGuard = guard
			trigger.OnClick(func() {
				if !guard.AllowClick() || !liveActive() {
					return
				}
				sig := ui.Untrack(readValue)
				if core.EnterEdit(sig.Peek(), ui.Untrack(readSeed), false) {
					bumpState()
				}
			})

			triggerEl = trigger
			if !isDisabledNow() && core.TakePendingFocusDisplay() {
				trigger.Focus()
			}
			ui.OnCleanup(func() {
				if triggerEl == trigger {
					triggerEl = ui.Element{}
				}
				if triggerGuard == guard {
					triggerGuard = nil
				}
			})

			// Keep the reset button mounted across ancestor Disabled toggles so
			// re-enabling an ancestor restores its layout bounds on the very first
			// frame while hiding it visually and from assistive tech while disabled.
			showReset := ui.NewMemo(func() bool {
				return !isAutoMemo.Get() && !readOwnDis() && !readOnlyMemo.Get() && !winHidden.Get()
			})
			ui.Show(showReset, func() {
				resetLabelFn := func() string {
					if lbl := readResetLabel(); lbl != "" {
						return lbl
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "autoValueReset", nil)
				}
				btn := button.Button(resetLabelFn, button.Options{
					Icon: icons.RotateCcw(),
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             ui.Untrack(readSize),
						IconOnly:         true,
						DisabledFunc:     readOwnDis,
						ReduceMotionFunc: reduceReader.Get,
					},
				}).DimDisabled(false).AccessHidden(probe.Get).Style(
					s.Disabled(s.Opacity(0)),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := readSize()
						compact := sz == button.Compact || sz == button.Mini
						radius := tok.Radius.Control
						if compact {
							radius = tok.Radius.Small
						}
						resetSize := max(float32(16), sz.Height()-8)
						resetMargin := float32(3)
						if sz.Height() < theme.ControlHeightSmall {
							resetSize = max(float32(16), sz.Height()-4)
							resetMargin = 1
						}
						return s.Of(
							s.Width(resetSize),
							s.Height(resetSize),
							s.Margin(resetMargin),
							s.Radius(theme.NestedRadius(radius, 2)),
							s.BorderWidth(0),
							s.BorderColor(s.Transparent),
						)
					}),
				)
				rGuard := attachPressReleaseGuard(btn, availGenSig.Peek, probe, func() bool {
					return !liveActive()
				})
				resetGuard = rGuard
				ui.OnCleanup(func() {
					if resetGuard == rGuard {
						resetGuard = nil
					}
				})
				btn.OnClick(func() {
					if !rGuard.AllowClick() || !liveActive() {
						return
					}
					sig := ui.Untrack(readValue)
					changed := core.ResetToAuto(sig.Peek())
					applyEffective(sig, "", changed)
					if core.TakePendingFocusDisplay() && triggerEl.Valid() && !isDisabledNow() {
						triggerEl.Focus()
					}
				})
			})
		}

		frame.Children(func() {
			if iconDyn {
				ui.Show(func() bool { return readIcon() != nil }, renderLeading)
			} else if o.Icon != nil {
				renderLeading()
			}
			ui.Show(showEditorMemo, renderEditor, renderDisplay)
		})
	})

	return root
}
