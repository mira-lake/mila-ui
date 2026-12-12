package slider

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderInputOptions adds a native text editor to the slider. InputLabel names
// that distinct editing target. The editor defaults to 80 DIP wide. This edits
// ordinary floating-point quantities, not exact decimal money or protocol data.
type SliderInputOptions struct {
	Options
	InputLabel     string
	InputLabelFunc func() string
	InputWidth     float32
	InputWidthFunc func() float32
}

// SliderInput shares one host value between a slider and a labelled native
// input. Enter or leaving the editor applies and formats a valid numeric draft.
// Invalid drafts stay editable with an associated error and leave the value
// unchanged. Slider adjustments apply immediately and supersede the draft, as
// does an external value change. Hiding a retained composition preserves its
// draft without finishing the edit.
func SliderInput(value *ui.Signal[float64], minVal, maxVal float64, o SliderInputOptions) ui.Element {
	c := ui.Current()
	readMin, _ := optFloat64(minVal, o.MinFunc)
	readMax, _ := optFloat64(maxVal, o.MaxFunc)
	readStep, _ := optFloat64(o.Step, o.StepFunc)
	readDis, _ := readers.Option(o.Disabled, o.DisabledFunc)
	readInputWidth, _ := readers.Option(o.InputWidth, o.InputWidthFunc)

	initMin := ui.Untrack(readMin)
	readValSig, valSigDyn, valFallback := resolveFloatSignal(value, o.ValueFunc, initMin)
	initVal := ui.Untrack(readValSig).Peek()

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)

	// Each host value owner gets a dedicated draft signal keyed by ownerGen so
	// ordinary commits preserve native undo/redo history on Signal[string], while
	// swapping ValueFunc or discarding active IME composition cleanly retires the
	// old edit session and undo stack.
	draftSig := ui.NewSignal(slidercore.FormatNumber(initVal)).OwnedWrite()
	ownerGen := uint64(1)
	ownerGensSig := ui.NewSignalFunc([]uint64{ownerGen}, slices.Equal).OwnedWrite()
	badSig := ui.NewSignal(false).OwnedWrite()

	var (
		lastOwner         = ui.Untrack(readValSig)
		lastSyncedVal     = initVal
		dirty             bool
		wasFocused        bool
		sliderIntent      bool
		userBlurIntent    bool
		pendingBlurCommit bool
		blurPostGen       uint64
		alive             = true
		replacingText     bool
		editor            *ui.TextInputElement
		sliderEl          ui.Element
		preedit           *overlay.PreeditTracker
		probe             *paintStateProbe
		commit            func()
	)
	ui.OnCleanup(func() {
		alive = false
		blurPostGen++
	})

	isDisabled := func() bool {
		return ui.Untrack(readDis) || (probe != nil && probe.PeekPaintDisabled())
	}

	probe = attachPaintStateProbeWith(c, root, readDis, paintProbeOptions{
		onDrawSample: func(_ *ui.Painter, dis bool) {
			if !pendingBlurCommit {
				return
			}
			pendingBlurCommit = false
			if dis || ui.Untrack(readDis) || c.WindowHidden().Peek() || !c.WindowActive().Peek() ||
				editor == nil || !editor.Valid() || editor.LayoutBounds().W <= 0 || ui.Untrack(editor.Focused) {
				return
			}
			blurPostGen++
			gen := blurPostGen
			c.Post(func() {
				if !alive || gen != blurPostGen || isDisabled() || c.WindowHidden().Peek() || !c.WindowActive().Peek() ||
					editor == nil || !editor.Valid() || editor.LayoutBounds().W <= 0 || ui.Untrack(editor.Focused) {
					return
				}
				commit()
			})
		},
	})

	replaceDraft := func(v float64, rotateOwner bool) {
		formatted := slidercore.FormatNumber(v)
		lastSyncedVal = v
		dirty = false
		badSig.Set(false)
		replacingText = true
		if rotateOwner {
			nextSig := ui.NewSignal(formatted).OwnedWrite()
			draftSig = nextSig
			ownerGen++
			ownerGensSig.Set([]uint64{ownerGen})
		} else {
			draftSig.Set(formatted)
		}
		replacingText = false
	}

	commit = func() {
		if !dirty || isDisabled() {
			return
		}
		lo, hi, st := ui.Untrack(readMin), ui.Untrack(readMax), ui.Untrack(readStep)
		v, valid := slidercore.ParseNumber(draftSig.Peek(), lo, hi, st)
		badSig.Set(!valid)
		if !valid {
			return
		}
		sig := ui.Untrack(readValSig)
		changed := !slidercore.SameFloat(sig.Peek(), v)
		replaceDraft(v, false)
		if changed {
			sig.Set(v)
			if o.OnChange != nil {
				o.OnChange()
			}
		}
	}

	root.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Start),
			s.Gap(theme.SpaceControl),
		).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				sliderOpts := o.Options
				// Share the single normalized owner signal between the inner
				// Slider and the numeric input even when value/ValueFunc is nil.
				var innerStatic *ui.Signal[float64]
				if valSigDyn {
					sliderOpts.ValueFunc = readValSig
				} else {
					innerStatic = readValSig()
					sliderOpts.ValueFunc = nil
				}
				sliderEl = Slider(innerStatic, minVal, maxVal, sliderOpts)
				// Observe slider press/key intent in capture phase BEFORE focus
				// transfers from the text input so blur never commits a stale
				// draft or IME composition onto the slider.
				sliderEl.ObserveInput(func(ev ui.InputEvent) {
					if isDisabled() {
						return
					}
					if (ev.Kind == ui.InputPointerDown && ev.Button == 0) || isSliderStepKey(ev) {
						sliderIntent = true
						wasFocused = false
						pendingBlurCommit = false
						blurPostGen++
						// Rotate the editor only when discarding active IME
						// composition so ordinary slider adjustments do not
						// discard unrelated state unnecessarily.
						composing := preedit != nil && preedit.Marked()
						replaceDraft(ui.Untrack(readValSig).Peek(), composing)
					}
				})
				sliderEl.OnChange(func() {
					sliderIntent = false
					replaceDraft(ui.Untrack(readValSig).Peek(), false)
				})
			})

			hub := overlay.NewInputHub()
			inputBox := ui.Box().Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					w := readInputWidth()
					if w <= 0 {
						w = 80
					}
					return s.Width(w)
				}),
			)
			inputBox.ObserveInput(func(ev ui.InputEvent) {
				hub.Dispatch(ev)
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab {
					userBlurIntent = true
				}
			})
			inputBox.Children(func() {
				ui.For(ownerGensSig, func(gen uint64) uint64 { return gen }, func(_ uint64) {
					sig := draftSig
					edOpts := inputpkg.Options{
						Label:        o.InputLabel,
						LabelFunc:    o.InputLabelFunc,
						Disabled:     o.Disabled,
						DisabledFunc: o.DisabledFunc,
						InvalidFunc:  badSig.Get,
					}
					editor = inputpkg.Input(sig, edOpts)
					// Watch the bound draft signal directly in addition to OnChange
					// so Undo/Redo text restorations also mark the draft dirty.
					draftWatchInit := false
					ui.Watch(func() string {
						return sig.Get()
					}, func(_, _ string) {
						if !draftWatchInit {
							draftWatchInit = true
							return
						}
						if replacingText {
							return
						}
						if sliderIntent {
							sliderIntent = false
							replaceDraft(ui.Untrack(readValSig).Peek(), false)
							return
						}
						dirty = true
						badSig.Set(false)
					})
					editor.OnPressOutside(func() {
						if pendingBlurCommit {
							pendingBlurCommit = false
							blurPostGen++
							if !sliderIntent && !isDisabled() && c.WindowActive().Peek() && !c.WindowHidden().Peek() && editor.LayoutBounds().W > 0 {
								commit()
							}
							return
						}
						if wasFocused {
							userBlurIntent = true
						}
					})
					editorInView := editor.InView(ui.InViewOptions{})
					ui.Watch(func() bool {
						return editorInView.Get()
					}, func(visible, _ bool) {
						if !visible {
							pendingBlurCommit = false
							blurPostGen++
						}
					})
					editor.OnChange(func() {
						if replacingText {
							return
						}
						if sliderIntent {
							// Blur-driven preedit flush after a slider press must
							// not resurrect the discarded composition.
							sliderIntent = false
							replaceDraft(ui.Untrack(readValSig).Peek(), false)
							return
						}
						dirty = true
						badSig.Set(false)
					})
					editor.OnSubmit(func() {
						if preedit != nil && preedit.Marked() {
							return
						}
						commit()
					})
					preedit = overlay.TrackPreedit(editor, hub)
					editor.OnTextKey(func(k ui.TextKey) bool {
						return (k.Key == ui.KeyEnter || (k.Key == ui.KeyEscape && k.Mods == 0)) && preedit.Composing(k)
					})
					editor.OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == ui.KeyEscape && ev.Mods == 0 && preedit.Marked() {
							return true
						}
						return false
					})
					editor.OnFocus(func(in bool) {
						if in {
							sliderIntent = false
							userBlurIntent = false
							pendingBlurCommit = false
							blurPostGen++
							wasFocused = true
							return
						}
						prevFocused := wasFocused
						wasFocused = false
						fromUser := userBlurIntent
						userBlurIntent = false
						if sliderIntent {
							sliderIntent = false
							pendingBlurCommit = false
							blurPostGen++
							replaceDraft(ui.Untrack(readValSig).Peek(), false)
							return
						}
						// Window blur or hidden window never commits a pending edit.
						if !prevFocused || !c.WindowActive().Peek() || c.WindowHidden().Peek() {
							pendingBlurCommit = false
							blurPostGen++
							return
						}
						// Pointer clicks outside and Tab key navigation commit
						// synchronously; non-input blurs (ancestor disable, hide, or
						// programmatic Focus) wait for OnPressOutside or the next
						// paint sample to confirm the editor remained enabled and visible.
						if fromUser {
							if !isDisabled() && editor.LayoutBounds().W > 0 {
								commit()
							}
						} else if dirty && !isDisabled() {
							pendingBlurCommit = true
						}
					})
				})
			})
		})

		ui.Show(badSig, func() {
			errEl := ui.Text(func() string {
				lo, hi, st := readMin(), readMax(), readStep()
				key := "sliderNumberInvalid"
				if st > 0 {
					key = "sliderNumberStepInvalid"
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{
					"min":  slidercore.FormatNumber(lo),
					"max":  slidercore.FormatNumber(hi),
					"step": slidercore.FormatNumber(st),
				})
			}).Style(
				s.LineHeight(1.5),
				s.Dynamic(func() s.Attr {
					tok := probe.Tokens()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Status.Danger.Text),
					)
				}),
			)
			if editor != nil && editor.Valid() {
				editor.Element.ErrorMessage(errEl)
			}
		})
	})

	// Watch host value and owner swaps to synchronize the numeric draft cleanly.
	type inputHostSnap struct {
		sig    *ui.Signal[float64]
		val    float64
		minVal float64
	}
	ui.WatchFunc(func() inputHostSnap {
		sig := readValSig()
		return inputHostSnap{sig: sig, val: sig.Get(), minVal: readMin()}
	}, func(next, _ inputHostSnap) {
		rebound := valSigDyn && next.sig != lastOwner
		if rebound {
			lastOwner = next.sig
			sliderIntent = false
			if next.sig == valFallback {
				valFallback.Set(next.minVal)
				next.val = next.minVal
			}
			replaceDraft(next.val, true)
			return
		}
		if !slidercore.SameFloat(next.val, lastSyncedVal) {
			sliderIntent = false
			replaceDraft(next.val, false)
		}
	}, func(a, b inputHostSnap) bool {
		return a.sig == b.sig && slidercore.SameFloat(a.val, b.val) && slidercore.SameFloat(a.minVal, b.minVal)
	})

	return root
}
