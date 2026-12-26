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
	// InputWidth sets the numeric editor width in DIPs; non-positive values default to 80.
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
	if inputWidth <= 0 {
		inputWidth = 80
	}

	root := ui.Column().Style(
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
		userBlurIntent    bool
		pendingBlurCommit bool
		blurPostGen       uint64
		alive             = true
		replacingText     bool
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
	_, isDisabled := sliderface.ObserveControlDisabled(root)

	if blurLeaf, ok := paintutil.PassiveLeaf(root, paintutil.ProbeStyle); ok {
		blurLeaf.Draw(func(p *ui.Painter, _ ui.Rect) {
			if !pendingBlurCommit {
				return
			}
			pendingBlurCommit = false
			if p.Disabled() || isDisabled() || c.WindowHidden().Peek() || !c.WindowActive().Peek() ||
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
		})
	}

	replaceDraft := func(v float64, resetIME bool) {
		formatted := slidercore.FormatNumber(v)
		lastSyncedVal = v
		dirty = false
		badSig.Set(false)
		replacingText = true
		if resetIME {
			nextSig := ui.NewSignal(formatted).OwnedWrite()
			draftSig = nextSig
			imeResetGen.Set(imeResetGen.Peek() + 1)
		} else {
			draftSig.Set(formatted)
		}
		replacingText = false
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
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Start),
			s.Gap(theme.SpaceControl),
		).Children(func() {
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
						sliderIntent = true
						wasFocused = false
						pendingBlurCommit = false
						blurPostGen++
						composing := preedit != nil && preedit.Marked()
						replaceDraft(valSig.Peek(), composing)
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
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab {
					userBlurIntent = true
				}
			})
			inputBox.Children(func() {
				mount.ForStrings(func() []string { return []string{strconv.Itoa(imeResetGen.Get())} }, func(_ string) {
					sig := draftSig
					editor = inputpkg.Input(sig, inputpkg.Options{
						Label:   o.InputLabel,
						Invalid: badSig.Get,
					})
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
							replaceDraft(valSig.Peek(), false)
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
							replaceDraft(valSig.Peek(), false)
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
							replaceDraft(valSig.Peek(), false)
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
			)
			if editor != nil && editor.Valid() {
				editor.Element.ErrorMessage(errEl)
			}
		})
	})

	// Watch host value changes (nil equality handles same-batch rejection).
	readers.WatchFunc(valSig.Get, func(val, _ float64) {
		if !slidercore.SameFloat(val, lastSyncedVal) {
			sliderIntent = false
			replaceDraft(val, false)
		}
	}, nil)

	return root
}
