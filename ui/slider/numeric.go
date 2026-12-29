package slider

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderInputOptions adds a native text editor to the slider. InputLabel names
// that distinct editing target. The editor defaults to 80 DIP wide. This edits
// ordinary floating-point quantities, not exact decimal money or protocol data.
type SliderInputOptions struct {
	Options
	// InputLabel supplies the accessible name for the paired numeric text input.
	InputLabel prop.Text
	// InputWidth sets the numeric editor width in DIPs; non-positive or non-finite values default to 80.
	InputWidth float32
}

// Input shares one host value between a slider and a labelled native
// input. Enter or leaving the editor applies and formats a valid numeric draft.
// Invalid drafts stay editable with an associated error and leave the value
// unchanged. Slider adjustments apply immediately and supersede the draft, as
// does an external value change. Hiding a retained composition preserves its
// draft without finishing the edit.
func Input(value *ui.Signal[float64], minVal, maxVal float64, o SliderInputOptions) ui.Element {
	c := ui.Current()
	valSig := value
	if valSig == nil {
		valSig = ui.NewSignal(minVal).OwnedWrite()
	}
	initVal := valSig.Peek()
	inputWidth := o.InputWidth
	if !slidercore.IsFinite32(inputWidth) || inputWidth <= 0 {
		inputWidth = 80
	}

	root := ui.Column().DimDisabled(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)

	// Ordinary commits preserve native undo/redo history on Signal[string];
	// discarding an active IME composition on slider press rotates imeResetGen
	// to clear marked preedit state cleanly.
	draftSig := ui.NewSignal(slidercore.FormatNumber(initVal)).OwnedWrite()
	imeResetGen := ui.NewSignal(1).OwnedWrite()
	badSig := ui.NewSignal(false).OwnedWrite()

	var (
		lastSyncedVal     = initVal
		dirty             bool
		wasFocused        bool
		sliderIntent      bool
		tabIntent         bool
		pendingBlurCommit bool
		blurPostGen       uint64
		imeCancelGen      uint64
		alive             = true
		editor            *ui.TextInputElement
		sliderEl          ui.Element
		preedit           *overlay.PreeditTracker
		commit            func()
	)
	ui.OnCleanup(func() {
		alive = false
		blurPostGen++
	})

	tokens := paintutil.ObserveTheme(root)
	disReader, isDisabled := sliderface.ObserveControlDisabled(root)
	gate := overlay.TrackAvailability(root, disReader, nil)
	windowReady := func() bool { a := gate.Peek(); return !a.Inactive && !a.Hidden }

	blurLeaf, ok := paintutil.PassiveLeaf(root, paintutil.ProbeStyle)
	if ok {
		blurLeaf.Draw(func(p *ui.Painter, _ ui.Rect) {
			if !pendingBlurCommit {
				return
			}
			pendingBlurCommit = false
			if p.Disabled() || isDisabled() || !windowReady() ||
				editor == nil || !editor.Valid() || editor.LayoutBounds().W <= 0 || ui.Untrack(editor.Focused) {
				return
			}
			blurPostGen++
			gen := blurPostGen
			c.Post(func() {
				if !alive || gen != blurPostGen || isDisabled() || !windowReady() ||
					editor == nil || !editor.Valid() || editor.LayoutBounds().W <= 0 || ui.Untrack(editor.Focused) {
					return
				}
				commit()
			})
		})
	}

	replaceDraft := func(v float64, resetIME bool) {
		formatted := slidercore.FormatNumber(v)
		lastSyncedVal = v
		dirty = false
		badSig.Set(false)
		if resetIME {
			nextSig := ui.NewSignal(formatted).OwnedWrite()
			draftSig = nextSig
			imeResetGen.Set(imeResetGen.Peek() + 1)
		} else {
			draftSig.Set(formatted)
		}
	}

	commit = func() {
		if !dirty || isDisabled() {
			return
		}
		v, valid := slidercore.ParseNumber(draftSig.Peek(), minVal, maxVal, o.Step)
		badSig.Set(!valid)
		if !valid {
			return
		}
		changed := !slidercore.SameFloat(valSig.Peek(), v)
		replaceDraft(v, false)
		if changed {
			valSig.Set(v)
			if o.OnChange != nil {
				o.OnChange()
			}
		}
	}

	root.Children(func() {
		row := ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Start),
			s.Gap(theme.SpaceControl),
		)
		errEl := ui.Text(func() string {
			key := "sliderNumberInvalid"
			if o.Step > 0 {
				key = "sliderNumberStepInvalid"
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), key, map[string]any{
				"min":  slidercore.FormatNumber(minVal),
				"max":  slidercore.FormatNumber(maxVal),
				"step": slidercore.FormatNumber(o.Step),
			})
		}).Style(
			s.LineHeight(1.5),
			paintutil.DangerCaption(tokens),
		).Hidden(func() bool { return !badSig.Get() })
		row.Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				sliderEl = Slider(valSig, minVal, maxVal, o.Options)
				// Observe slider press/key intent in capture phase BEFORE focus
				// transfers from the text input so blur never commits a stale
				// draft or IME composition onto the slider.
				mount.ObserveInput(sliderEl, func(ev ui.InputEvent) {
					if isDisabled() {
						return
					}
					if (ev.Kind == ui.InputPointerDown && ev.Button == 0) || isSliderStepKey(ev) {
						// Only a marked draft can flush a late edit on blur.
						sliderIntent = preedit != nil && preedit.Marked()
						pendingBlurCommit = false
						blurPostGen++
						replaceDraft(valSig.Peek(), sliderIntent)
					}
				})
				sliderEl.OnChange(func() {
					sliderIntent = false
					replaceDraft(valSig.Peek(), false)
				})
			})

			hub := overlay.NewInputHub()
			inputBox := ui.Box().Style(
				s.NoShrink(true),
				s.Width(inputWidth),
			)
			mount.ObserveInput(inputBox, func(ev ui.InputEvent) {
				hub.Dispatch(ev)
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
					tabIntent = true
					// A shortcut can consume Tab without moving focus.
					c.Post(func() { tabIntent = false })
				}
			})
			inputBox.Children(func() {
				mount.ForStrings(func() []string { return []string{strconv.Itoa(imeResetGen.Get())} }, func(_ string) {
					sig := draftSig
					editor = inputpkg.Input(sig, inputpkg.Options{
						Label:   o.InputLabel,
						Invalid: badSig.Get,
					})
					editor.Element.ErrorMessage(errEl)
					draftChanged := func() {
						if sliderIntent {
							// Blur-driven preedit flush after a slider press must
							// not resurrect the discarded composition.
							sliderIntent = false
							replaceDraft(valSig.Peek(), false)
							return
						}
						dirty = true
						badSig.Set(false)
					}
					editor.OnPressOutside(func() {
						if pendingBlurCommit {
							pendingBlurCommit = false
							blurPostGen++
							if !sliderIntent && !isDisabled() && windowReady() && editor.LayoutBounds().W > 0 {
								commit()
							}
						}
					})
					editorGate := overlay.TrackAvailability(editor.Element, disReader, nil)
					ui.Watch(func() bool {
						return editorGate.Get().InView
					}, func(visible, _ bool) {
						if !visible {
							pendingBlurCommit = false
							blurPostGen++
						}
					})
					// Native edits, including undo and redo, fire OnChange.
					// Host replacements and formatting only write the signal.
					editor.OnChange(draftChanged)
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
							tabIntent = false
							pendingBlurCommit = false
							blurPostGen++
							wasFocused = true
							return
						}
						if sliderIntent {
							sliderIntent = false
							pendingBlurCommit = false
							blurPostGen++
							replaceDraft(valSig.Peek(), false)
						}
					})
					// On a window blur MyGo notifies leave while the editor
					// still owns focus. A real transfer notifies it afterwards.
					editor.OnFocusLeave(func() {
						if !wasFocused || ui.Untrack(editor.Focused) {
							return
						}
						wasFocused = false
						fromTab := tabIntent
						tabIntent = false
						if !windowReady() || isDisabled() || !dirty {
							return
						}
						// Pointer transfers finish in OnPressOutside. For other
						// transfers, verify visibility and enabled state at paint.
						if fromTab {
							if editor.LayoutBounds().W > 0 {
								commit()
							}
						} else {
							pendingBlurCommit = true
							blurLeaf.Repaint()
						}
					})
				})
			})
		})
	})

	cancelPreedit := func(field *ui.TextInputElement) {
		imeCancelGen++
		gen := imeCancelGen
		current := func() bool { return alive && gen == imeCancelGen && field == editor && field.Valid() }
		field.InputMethod(false)
		resume := func() {
			if current() {
				field.InputMethod(true)
			}
		}
		// The desktop backend samples input state at frame end.
		// Register outside the host watch so another value change
		// cannot dispose the pending restore.
		c.Post(func() {
			if !current() {
				return
			}
			field.Repaint()
			overlay.AfterLayout(c, func() { c.Post(resume) })
		})
	}

	// Watch host value changes (nil equality handles same-batch rejection).
	readers.WatchFunc(valSig.Get, func(val, _ float64) {
		if !slidercore.SameFloat(val, lastSyncedVal) {
			sliderIntent = false
			// Equal text does not wake the native text binding. Drop any
			// marked text before the next blur can append it to the host value.
			if editor != nil && editor.Valid() && preedit.Marked() {
				cancelPreedit(editor)
			}
			replaceDraft(val, false)
		}
	}, nil)

	return root
}
