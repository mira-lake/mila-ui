package editabletext

import (
	"math"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures typography, availability and the host adoption boundary.
// OnConfirm runs at most once per confirmation, with the exact untrimmed text.
// Return an error to retain the draft and show its message; nil ends editing,
// without changing Source or claiming persistence. Update Source in the host to
// adopt. Unchanged confirmation closes without invoking OnConfirm. Blank text is
// allowed unless the host rejects it. A nil OnConfirm behaves as ReadOnly.
// Multiline uses Enter for newline and Ctrl/Command+Enter for confirmation;
// single-line uses Enter. Unmodified Escape and leaving the whole control cancel.
type Options struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	SourceFunc      func() Source
	StateFunc       func() *State
	FontSize        float32
	FontSizeFunc    func() float32
	FontWeight      s.Weight
	FontWeightFunc  func() s.Weight
	Multiline       bool
	MultilineFunc   func() bool
	MaxLines        int
	MaxLinesFunc    func() int
	ReadOnly        bool
	ReadOnlyFunc    func() bool
	Disabled        bool
	DisabledFunc    func() bool
	OnConfirm       func(Change) error
}

type fieldKey struct {
	state     *State
	gen       uint64
	epoch     uint64
	editing   bool
	multiline bool
	emptyRead bool
}

type actionKey struct {
	state    *State
	gen      uint64
	epoch    uint64
	editing  bool
	writable bool
}

type availabilitySnap struct {
	state       *State
	source      Source
	editing     bool
	epoch       uint64
	inView      bool
	unavailable bool
	writable    bool
	focusWithin bool
	focused     bool
	focusReq    uint64
}

type scopeProbeState struct {
	sentinel      ui.Element
	disabledSize  ui.Reader[ui.Size]
	overrideTheme *ui.Signal[*ui.Theme]
}

func mountScopeProbe(c *ui.Context, tokReader ui.Reader[*theme.Tokens]) *scopeProbeState {
	p := &scopeProbeState{
		overrideTheme: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	box := ui.Box().
		Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true).
		DimDisabled(false)
	// Size publishes inherited availability after layout. The singular
	// pose also answers input that arrives before the next layout.
	box.Children(func() {
		p.sentinel = ui.Box().Style(s.Position(s.Absolute), s.Size(0),
			s.Disabled(s.Width(1), s.Pose(s.Transform{SkewX: 45, SkewY: 45}))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	p.disabledSize = p.sentinel.Size()

	// Recheck the live scope at delivery so a theme change and reversal
	// between paints cannot publish an obsolete override.
	readOverride := func() *ui.Theme {
		var nt *ui.Theme
		if box.Valid() {
			box.Children(func() { nt = ui.Untrack(c.Theme) })
		}
		base := tokReader.Peek()
		if nt == nil || (base != nil && base.Native != nil && *nt == *base.Native) {
			return nil
		}
		if prev := p.overrideTheme.Peek(); prev != nil && *prev == *nt {
			return prev
		}
		return nt
	}
	var queued bool
	box.Draw(func(*ui.Painter, ui.Rect) {
		if !alive || queued || readOverride() == p.overrideTheme.Peek() {
			return
		}
		queued = true
		c.Post(func() {
			queued = false
			if alive && box.Valid() {
				if nt := readOverride(); nt != p.overrideTheme.Peek() {
					if nt != nil {
						cp := *nt
						nt = &cp
					}
					p.overrideTheme.Set(nt)
				}
			}
		})
	})
	return p
}

func resolvePaintTokens(pt *ui.Theme, fallback *theme.Tokens) *theme.Tokens {
	if pt != nil && (fallback == nil || fallback.Native == nil || *pt != *fallback.Native) {
		return theme.TokensPtrFor(pt)
	}
	if fallback != nil {
		return fallback
	}
	return theme.TokensPtrFor(pt)
}

func sanitizeFontSize(v float32, fallback float32) float32 {
	if !(v > 0) || math.IsInf(float64(v), 1) {
		return fallback
	}
	return v
}

func sanitizeWeight(w s.Weight) s.Weight {
	if w <= 0 {
		return s.Regular
	}
	return w
}

func attachEditReleaseGuard(c *ui.Context, el ui.Element) func() bool {
	var pointerPressed bool
	var hadFocus bool
	var rejectActive bool
	var rejectSeq uint64
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				hadFocus = ui.Untrack(el.Focused)
				rejectActive = false
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				lostFocus := pointerPressed && hadFocus && !ui.Untrack(el.Focused)
				pointerPressed = false
				hadFocus = false
				if lostFocus {
					rejectActive = true
					rejectSeq++
					seq := rejectSeq
					c.Post(func() {
						if rejectSeq == seq {
							rejectActive = false
						}
					})
				}
			}
		case ui.PointerCancel:
			pointerPressed = false
			hadFocus = false
			rejectActive = false
		}
	})
	return func() bool {
		if !rejectActive {
			return false
		}
		if ui.Untrack(el.Focused) {
			rejectActive = false
			return false
		}
		rejectActive = false
		return true
	}
}

func attachKeepFocusReleaseGuard(c *ui.Context, el, groupRow ui.Element) func() bool {
	var pointerPressed bool
	var hadFocusWithin bool
	var rejectActive bool
	var rejectSeq uint64
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
			rejectActive = false
		}
		return false
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				hadFocusWithin = groupRow.Valid() && ui.Untrack(groupRow.FocusWithin)
				rejectActive = false
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				lostFocus := pointerPressed && hadFocusWithin && !(groupRow.Valid() && ui.Untrack(groupRow.FocusWithin))
				pointerPressed = false
				hadFocusWithin = false
				if lostFocus {
					rejectActive = true
					rejectSeq++
					seq := rejectSeq
					c.Post(func() {
						if rejectSeq == seq {
							rejectActive = false
						}
					})
				}
			}
		case ui.PointerCancel:
			pointerPressed = false
			hadFocusWithin = false
			rejectActive = false
		}
	})
	return func() bool {
		if !rejectActive {
			return false
		}
		rejectActive = false
		return true
	}
}

func sanitizeMaxLines(n int) int {
	if n <= 0 {
		return 4
	}
	return n
}

// Text builds a naturally styled native reader/editor with reserved action space.
// Retain a distinct State for each field at a stable address.
// Reading and editing share typography, padding and available text width.
// Click text or the pencil, or focus the text and press Enter/F2, to edit with
// all text selected.
// Read-only text remains selectable/copyable. Confirm/cancel returns focus to the
// text; blur cancellation does not steal the destination's focus. External Source
// changes overwrite the current draft, including during editing. Changing ID
// closes editing.
func Text(st *State, source Source, o Options) ui.Element {
	if st == nil && o.StateFunc == nil {
		panic("editabletext: Text requires a non-nil *State")
	}
	c := ui.Current()
	winHidden := c.WindowHidden()
	tokReader := theme.TokensOf()

	readState := func() *State {
		if o.StateFunc != nil {
			if cur := o.StateFunc(); cur != nil {
				cur.ensureSignals()
				return cur
			}
			if st != nil {
				st.ensureSignals()
			}
			return st
		}
		st.ensureSignals()
		return st
	}
	readSource := func() Source {
		if o.SourceFunc != nil {
			return o.SourceFunc()
		}
		return source
	}
	readLabel := func() string {
		if o.LabelFunc != nil {
			return o.LabelFunc()
		}
		return o.Label
	}
	readPlaceholder := func() string {
		if o.PlaceholderFunc != nil {
			return o.PlaceholderFunc()
		}
		return o.Placeholder
	}
	readMultiline := func() bool {
		if o.MultilineFunc != nil {
			return o.MultilineFunc()
		}
		return o.Multiline
	}
	readMaxLines := func() int {
		if o.MaxLinesFunc != nil {
			return sanitizeMaxLines(o.MaxLinesFunc())
		}
		return sanitizeMaxLines(o.MaxLines)
	}
	readReadOnly := func() bool {
		if o.ReadOnlyFunc != nil {
			return o.ReadOnlyFunc()
		}
		return o.ReadOnly
	}
	readOptDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	readFontWeight := func() s.Weight {
		if o.FontWeightFunc != nil {
			return sanitizeWeight(o.FontWeightFunc())
		}
		return sanitizeWeight(o.FontWeight)
	}

	initState := ui.Untrack(readState)
	initSource := ui.Untrack(readSource)
	if initState != nil {
		initState.ensureSignals()
		initState.sync(initSource)
	}

	ownerGenSig := ui.NewSignal(uint64(1)).OwnedWrite()
	lastState := initState
	stateMemo := ui.NewMemo(func() *State {
		_ = winHidden.Get()
		return readState()
	})
	if o.StateFunc != nil {
		mount.BindReader(stateMemo, (*State).retire)
	} else {
		mount.Bind(st, (*State).retire)
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	inView := root.InView(ui.InViewOptions{})
	var probe *scopeProbeState
	var groupRow ui.Element
	var activeInput *editorInput
	alive := true
	initialFramePassed := false
	ui.OnCleanup(func() { alive = false })
	c.Post(func() {
		if alive {
			initialFramePassed = true
		}
	})

	activeTok := ui.NewMemo(func() *theme.Tokens {
		base := tokReader.Get()
		if probe != nil {
			if ov := probe.overrideTheme.Get(); ov != nil {
				return theme.TokensPtrFor(ov)
			}
		}
		return base
	})
	readFontSize := func() float32 {
		tok := activeTok.Get()
		if o.FontSizeFunc != nil {
			return sanitizeFontSize(o.FontSizeFunc(), tok.Typography.Body)
		}
		return sanitizeFontSize(o.FontSize, tok.Typography.Body)
	}

	disabledNow := func() bool {
		if !alive || !probe.sentinel.Valid() {
			return true
		}
		_, _, ok := probe.sentinel.WindowToLocal(0, 0)
		return !ok
	}
	isUnavailable := func() bool {
		// Size wakes bindings after layout. A reader can be clicked again
		// as soon as the host enables it, before that notification.
		return readOptDisabled() || winHidden.Get() || (probe != nil && probe.disabledSize.Get().Width > 0 && disabledNow())
	}
	var rejectRelease bool
	isWritable := func() bool {
		src := readSource()
		return src.ID != "" && !readReadOnly() && !isUnavailable() && o.OnConfirm != nil
	}

	actionLabel := func(key string) string {
		label := i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		if name := readLabel(); name != "" {
			label += ": " + name
		}
		return label
	}

	rowHoveredSig := ui.NewSignal(false).OwnedWrite()

	root.Children(func() {
		probe = mountScopeProbe(c, tokReader)

		body := ui.Column().
			Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).
			Disabled(func() bool {
				return readOptDisabled() || winHidden.Get()
			})

		// Keep the primary press with its original field or action, including
		// the confirmation button that retains the editor's focus.
		var secondaryPress bool
		body.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				secondaryPress = ev.Button != 0
				rejectRelease = false
			case ui.InputPointerUp:
				rejectRelease = secondaryPress && ev.Button == 0
				secondaryPress = false
				if rejectRelease {
					c.Post(func() { rejectRelease = false })
				}
			case ui.InputKeyDown:
				rejectRelease = false
			}
		})
		body.Children(func() {
			groupRow = ui.Row().
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Start),
					s.Gap(4),
					s.Dynamic(func() s.Attr {
						cur := stateMemo.Get()
						if cur == nil {
							return s.Background(s.Transparent)
						}
						editing := cur.editingSig.Get()
						_ = cur.epochSig.Get()
						_ = cur.focusReqSig.Get()
						unavail := isUnavailable()
						fv := cur.editorSlot.Element().FocusVisible()
						foc := cur.editorSlot.Focused()
						sf := cur.showFocusSg.Get()
						readFocused := !editing && !unavail && (fv || (sf && (foc || cur.focus || cur.focusPend)))
						if !editing && !readFocused && rowHoveredSig.Get() && isWritable() {
							tok := activeTok.Get()
							return s.Of(s.Background(tok.Action.GhostHover), s.Radius(tok.Radius.Control))
						}
						return s.Background(s.Transparent)
					}),
				).
				OnHover(func(in bool) {
					if rowHoveredSig.Peek() != in {
						rowHoveredSig.Set(in)
					}
				})

			groupRow.Children(func() {
				fieldSlot := ui.Box().Style(s.Grow(1), s.MinWidth(0))
				fieldSlot.Children(func() {
					ui.DynamicOn(func() fieldKey {
						cur := stateMemo.Get()
						if cur == nil {
							return fieldKey{}
						}
						editing := cur.editingSig.Get()
						multi := readMultiline()
						emptyRead := !editing && !multi && cur.draftSig.Get() == ""
						return fieldKey{
							state:     cur,
							gen:       ownerGenSig.Get(),
							epoch:     cur.epochSig.Get(),
							editing:   editing,
							multiline: multi,
							emptyRead: emptyRead,
						}
					}, func(k fieldKey) {
						activeInput = nil
						cur := k.state
						if cur == nil {
							return
						}
						epoch := k.epoch
						srcAtMount := ui.Untrack(readSource)
						current := func() bool {
							return alive && ui.Untrack(stateMemo.Get) == cur && cur.epoch == epoch && cur.source == ui.Untrack(readSource)
						}
						begin := func() {
							if !current() || rejectRelease || disabledNow() || !ui.Untrack(isWritable) || cur.editing {
								return
							}
							src := ui.Untrack(readSource)
							cur.draft, cur.errorText = src.Value, ""
							cur.epoch++
							cur.editing, cur.focus, cur.selectAll, cur.sawFocus, cur.showFocus = true, true, true, false, false
							cur.publish(true)
						}
						cancel := func(keyboard bool) {
							if !current() || rejectRelease || disabledNow() || !cur.editing {
								return
							}
							cur.Cancel()
							cur.focus = true
							cur.showFocus = keyboard
							cur.publish(true)
						}
						confirm := func(value string, keyboard bool) {
							if !current() || rejectRelease || disabledNow() || !cur.editing || !ui.Untrack(isWritable) {
								return
							}
							cur.inConfirm = true
							cur.draft = value
							src := cur.source
							if value != src.Value {
								err := o.OnConfirm(Change{ID: src.ID, Revision: src.Revision, Value: value})
								if !alive || ui.Untrack(stateMemo.Get) != cur || cur.epoch != epoch || cur.source != src {
									cur.inConfirm = false
									return
								}
								if err != nil {
									cur.inConfirm = false
									cur.errorText = err.Error()
									cur.focus = true
									cur.publish(true)
									return
								}
							}
							cur.Cancel()
							cur.focus = true
							cur.showFocus = keyboard
							cur.inConfirm = false
							cur.sync(ui.Untrack(readSource))
							cur.publish(true)
						}

						readingName := !k.editing && !k.multiline
						var editorEl ui.Element
						var input *editorInput

						editorStyle := s.Of(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(30),
							s.Padding(4, 6),
							s.LineHeight(1.5),
							s.Dynamic(func() s.Attr {
								tok := activeTok.Get()
								fs := readFontSize()
								fw := readFontWeight()
								hasErr := cur.errorSig.Get() != ""
								unavail := isUnavailable()
								attrs := []s.Attr{
									s.FontSize(fs),
									s.FontWeight(fw),
									s.Radius(tok.Radius.Control),
									s.BorderWidth(theme.BorderWidthBase),
								}
								if k.editing {
									borderCol := tok.Focus.Ring
									if hasErr {
										borderCol = tok.Focus.InvalidRing
									}
									attrs = append(attrs, s.Background(tok.Surface.Inset), s.BorderColor(borderCol))
								} else {
									borderCol := s.Transparent
									if hasErr {
										borderCol = tok.Focus.InvalidRing
									}
									attrs = append(attrs, s.BorderColor(borderCol))
									if readingName && k.emptyRead {
										attrs = append(attrs, s.TextColor(tok.Text.Muted))
									}
									_ = cur.focusReqSig.Get()
									fv := cur.editorSlot.Element().FocusVisible()
									foc := cur.editorSlot.Focused()
									sf := cur.showFocusSg.Get()
									readFocused := !unavail && (fv || (sf && (foc || cur.focus || cur.focusPend)))
									if readFocused {
										attrs = append(attrs, s.ZIndex(1))
									}
								}
								return s.Of(attrs...)
							}),
						)

						if readingName {
							el := ui.Text(func() string {
								v := cur.draftSig.Get()
								if v == "" {
									return readPlaceholder()
								}
								return v
							}).
								Style(editorStyle, s.SingleLine(true)).
								Focusable().
								FocusRing(false).
								Label(readLabel).
								Tooltip(func() string { return cur.draftSig.Get() }).
								Invalid(func() bool { return cur.errorSig.Get() != "" })
							readBlocked := attachEditReleaseGuard(c, el)
							el.OnClick(func() {
								if readBlocked() {
									return
								}
								begin()
							})
							if k.emptyRead {
								el.Unselectable()
							} else {
								el.Selectable()
							}
							// Install shortcuts after Selectable, which replaces x.onKey.
							el.OnShortcut(0, ui.KeyEnter, begin).
								OnShortcut(0, ui.KeyF2, begin)
							editorEl = el
						} else if k.multiline {
							editorHub := overlay.NewInputHub()
							var ta *ui.TextAreaElement
							editorHub.Wrap(func() {
								ta = ui.TextAreaBase(cur.draftSig).
									Lines(1, ui.Untrack(readMaxLines)).
									Placeholder(readPlaceholder).
									ReadOnly(!k.editing)
								if o.MaxLinesFunc != nil {
									ui.Watch(func() int {
										_ = cur.epochSig.Get()
										return readMaxLines()
									}, func(n, _ int) {
										ta.Lines(1, n)
									})
								}
								if k.editing {
									input = newEditorInput(ta, editorHub)
									ta.Element.OnKey(func(ke ui.KeyEvent) bool {
										if !current() {
											return false
										}
										if ke.Key == ui.KeyEscape && (ke.Mods != 0 || input.markedNow()) {
											return true
										}
										if ke.Key == ui.KeyEnter && input.markedNow() {
											return true
										}
										return false
									})
									ta.OnTextKey(func(tk ui.TextKey) bool {
										if !current() {
											return false
										}
										if (tk.Key == ui.KeyEnter || tk.Key == ui.KeyEscape) && input.composing(tk) {
											return true
										}
										if tk.Key == ui.KeyEscape && tk.Mods == 0 {
											tk.SetText(cur.source.Value)
											cancel(true)
											return true
										}
										if tk.Key == ui.KeyEnter && (tk.Mods == ui.Ctrl || tk.Mods == ui.Super) {
											confirm(tk.Text(), true)
											return true
										}
										return false
									})
								} else {
									ta.Element.OnKey(func(ke ui.KeyEvent) bool {
										if !current() {
											return false
										}
										if ke.Mods == 0 && (ke.Key == ui.KeyEnter || ke.Key == ui.KeyF2) {
											begin()
											return ui.Untrack(isWritable)
										}
										return false
									})
								}
								taBlocked := attachEditReleaseGuard(c, ta.Element)
								ta.Element.
									Style(editorStyle).
									Label(readLabel).
									FocusRing(false).
									Invalid(func() bool { return cur.errorSig.Get() != "" }).
									OnClick(func() {
										if taBlocked() {
											return
										}
										begin()
									})
								if !k.editing && cur.readEpoch != cur.epoch {
									ta.SetTextSelection(0, 0)
									cur.readEpoch = cur.epoch
								}
								if k.editing && cur.selectAll {
									ta.SetTextSelection(utf8.RuneCountInString(cur.draftPeek()), 0)
									cur.selectAll = false
								}
							}).Style(s.Width(s.Fill), s.MinWidth(0))
							editorEl = ta.Element
						} else {
							editorHub := overlay.NewInputHub()
							var in *ui.TextInputElement
							editorHub.Wrap(func() {
								in = ui.TextInputBase(cur.draftSig).
									Placeholder(readPlaceholder).
									ReadOnly(!k.editing)
								input = newEditorInput(in, editorHub)
								in.Element.OnKey(func(ke ui.KeyEvent) bool {
									if !current() {
										return false
									}
									if ke.Key == ui.KeyEscape && (ke.Mods != 0 || input.markedNow()) {
										return true
									}
									if ke.Key == ui.KeyEnter && input.markedNow() {
										return true
									}
									return false
								})
								in.OnTextKey(func(tk ui.TextKey) bool {
									if !current() {
										return false
									}
									if (tk.Key == ui.KeyEnter || tk.Key == ui.KeyEscape) && input.composing(tk) {
										return true
									}
									if tk.Key == ui.KeyEscape && tk.Mods == 0 {
										tk.SetText(cur.source.Value)
										cancel(true)
										return true
									}
									if tk.Key == ui.KeyEnter && tk.Mods == 0 {
										confirm(tk.Text(), true)
										return true
									}
									return false
								})
								inBlocked := attachEditReleaseGuard(c, in.Element)
								in.Element.
									Style(editorStyle).
									Label(readLabel).
									FocusRing(false).
									Invalid(func() bool { return cur.errorSig.Get() != "" }).
									OnClick(func() {
										if inBlocked() {
											return
										}
										begin()
									}).
									DrawOver(func(p *ui.Painter, r ui.Rect) {
										const inlineGutter = float32(5)
										h := r.H - 2
										w := min(inlineGutter, max(0, (r.W-2)/4))
										if w <= 0 || h <= 0 {
											return
										}
										ptok := resolvePaintTokens(p.Theme(), activeTok.Peek())
										mask := p.Theme().Resolve(ptok.Surface.Inset)
										p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: w, H: h}, mask, 0)
										p.Fill(ui.Rect{X: r.X + r.W - 1 - w, Y: r.Y + 1, W: w, H: h}, mask, 0)
									})
								if cur.selectAll {
									in.SetTextSelection(utf8.RuneCountInString(cur.draftPeek()), 0)
									cur.selectAll = false
								}
							}).Style(s.Width(s.Fill), s.MinWidth(0))
							editorEl = in.Element
						}

						activeInput = input
						if input != nil {
							ui.OnCleanup(func() {
								if activeInput == input {
									activeInput = nil
								}
							})
						}
						cur.editorSlot.Bind(editorEl)
						if cur.focus {
							cur.focus = false
							cur.focusPend = true
							focusEpoch := cur.epoch
							c.Post(func() {
								if !alive || cur.epoch != focusEpoch || !cur.focusPend {
									return
								}
								cur.focusPend = false
								cur.editorSlot.Focus()
								cur.focusReqSig.Set(cur.focusReqSig.Peek() + 1)
							})
						}

						if k.editing {
							ui.Watch(cur.draftSig.Get, func(next, prev string) {
								if !current() || cur.syncing || next == prev {
									return
								}
								cur.draft = next
								cur.setError("")
							})
						}
						_ = srcAtMount
					})
				})

				// Paint read-mode keyboard focus ring on the outer field slot so
				// clipped text or leaf ui.Text never cuts or rejects the outer ring.
				type focusCueState struct {
					show, invalid bool
					tok           *theme.Tokens
				}
				readFocusCue := paintutil.Bind(func() focusCueState {
					cur := stateMemo.Get()
					tok := activeTok.Get()
					if cur == nil {
						return focusCueState{tok: tok}
					}
					editing := cur.editingSig.Get()
					_ = cur.epochSig.Get()
					_ = cur.focusReqSig.Get()
					unavail := isUnavailable()
					fv := cur.editorSlot.Element().FocusVisible()
					foc := cur.editorSlot.Focused()
					sf := cur.showFocusSg.Get()
					show := !editing && !unavail && (fv || (sf && (foc || cur.focus || cur.focusPend)))
					inv := cur.errorSig.Get() != ""
					return focusCueState{show: show, invalid: inv, tok: tok}
				}, fieldSlot)
				fieldSlot.DrawOver(func(p *ui.Painter, r ui.Rect) {
					focusCueSnap := readFocusCue()
					if !focusCueSnap.show || r.W <= 0 || r.H <= 0 {
						return
					}
					ptok := resolvePaintTokens(p.Theme(), focusCueSnap.tok)
					ptok.PaintFocusRing(p, r, ptok.Radius.Control, focusCueSnap.invalid)
				})

				// Reserve two 28 DIP action slots in both modes so wrapping never
				// changes simply because the editor was activated. Key actions by
				// state/gen/epoch so a press from an old draft cannot fire on a new one.
				ui.Row().
					Style(
						s.Width(60),
						s.Align(s.Center),
						s.Gap(4),
						s.Dynamic(func() s.Attr {
							fs := readFontSize()
							return s.Height(max(float32(30), fs*1.5+8))
						}),
					).
					Children(func() {
						ui.DynamicOn(func() actionKey {
							cur := stateMemo.Get()
							if cur == nil {
								return actionKey{}
							}
							return actionKey{
								state:    cur,
								gen:      ownerGenSig.Get(),
								epoch:    cur.epochSig.Get(),
								editing:  cur.editingSig.Get(),
								writable: isWritable(),
							}
						}, func(ak actionKey) {
							cur := ak.state
							if cur == nil {
								return
							}
							epoch := ak.epoch
							current := func() bool {
								return alive && ui.Untrack(stateMemo.Get) == cur && cur.epoch == epoch && cur.source == ui.Untrack(readSource)
							}
							begin := func() {
								if !current() || rejectRelease || disabledNow() || !ui.Untrack(isWritable) || cur.editing {
									return
								}
								src := ui.Untrack(readSource)
								cur.draft, cur.errorText = src.Value, ""
								cur.epoch++
								cur.editing, cur.focus, cur.selectAll, cur.sawFocus, cur.showFocus = true, true, true, false, false
								cur.publish(true)
							}
							cancel := func(keyboard bool) {
								if !current() || rejectRelease || disabledNow() || !cur.editing {
									return
								}
								cur.Cancel()
								cur.focus = true
								cur.showFocus = keyboard
								cur.publish(true)
							}
							confirm := func(keyboard bool) {
								if !current() || rejectRelease || disabledNow() || !cur.editing || !ui.Untrack(isWritable) {
									return
								}
								cur.inConfirm = true
								value := cur.draftPeek()
								cur.draft = value
								src := cur.source
								if value != src.Value {
									err := o.OnConfirm(Change{ID: src.ID, Revision: src.Revision, Value: value})
									if !alive || ui.Untrack(stateMemo.Get) != cur || cur.epoch != epoch || cur.source != src {
										cur.inConfirm = false
										return
									}
									if err != nil {
										cur.inConfirm = false
										cur.errorText = err.Error()
										cur.focus = true
										cur.publish(true)
										return
									}
								}
								cur.Cancel()
								cur.focus = true
								cur.showFocus = keyboard
								cur.inConfirm = false
								cur.sync(ui.Untrack(readSource))
								cur.publish(true)
							}
							style := button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								Disabled:     !ak.writable,
								ReduceMotion: true,
							}
							if ak.editing {
								var applyBtn ui.Element
								in := activeInput
								buildConfirm := func() ui.Element {
									applyBtn = button.IconButton(
										func() string { return actionLabel("editableTextConfirm") },
										icons.Check(),
										style,
									).Style(s.Width(28), s.Height(28)).OnShortcut(0, ui.KeyEscape, func() { cancel(true) })
									return applyBtn
								}
								if in != nil {
									in.bindConfirm(c, groupRow, buildConfirm, func() {
										confirm(ui.Untrack(applyBtn.FocusVisible))
									})
								} else {
									confirmBtn := buildConfirm().KeepFocus()
									confirmBlocked := attachKeepFocusReleaseGuard(c, confirmBtn, groupRow)
									confirmBtn.OnClick(func() {
										if confirmBlocked() {
											return
										}
										confirm(ui.Untrack(applyBtn.FocusVisible))
									})
								}
								cancelBtn := button.IconButton(
									func() string { return actionLabel("editableTextCancel") },
									icons.X(),
									style,
								).Style(s.Width(28), s.Height(28))
								cancelBlocked := attachEditReleaseGuard(c, cancelBtn)
								cancelBtn.OnClick(func() {
									if cancelBlocked() {
										return
									}
									cancel(ui.Untrack(cancelBtn.FocusVisible))
								}).OnShortcut(0, ui.KeyEscape, func() { cancel(true) })
							} else if ak.writable {
								editBtn := button.IconButton(
									func() string { return actionLabel("editableTextEdit") },
									icons.Pencil(),
									style,
								).Style(s.Width(28), s.Height(28))
								editBlocked := attachEditReleaseGuard(c, editBtn)
								editBtn.OnClick(func() {
									if editBlocked() {
										return
									}
									begin()
								})
							}
						})
					})
			})

			ui.Show(func() bool {
				cur := stateMemo.Get()
				return cur != nil && cur.errorSig.Get() != ""
			}, func() {
				ui.Text(func() string {
					cur := stateMemo.Get()
					if cur == nil {
						return ""
					}
					return cur.errorSig.Get()
				}).
					Style(s.Dynamic(func() s.Attr {
						tok := activeTok.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
					})).
					Role(ui.RoleAlert)
			})
		})
	})

	// Reactive coordinator: synchronize external source, state swap,
	// availability retirement, focus delivery, and blur cancellation.
	var hiddenCheck *ui.FrameLoop
	stopHiddenCheck := func() {
		if hiddenCheck != nil {
			hiddenCheck.Stop()
			hiddenCheck = nil
		}
	}
	ui.OnCleanup(stopHiddenCheck)

	ui.Watch(func() availabilitySnap {
		cur := stateMemo.Get()
		src := readSource()
		iv := inView.Get()
		unavail := isUnavailable()
		wr := isWritable()
		fw := groupRow.FocusWithin()
		var editing, focused bool
		var epoch, focusReq uint64
		if cur != nil {
			editing = cur.editingSig.Get()
			epoch = cur.epochSig.Get()
			focused = cur.editorSlot.Focused()
			focusReq = cur.focusReqSig.Get()
		}
		return availabilitySnap{
			state:       cur,
			source:      src,
			editing:     editing,
			epoch:       epoch,
			inView:      iv,
			unavailable: unavail,
			writable:    wr,
			focusWithin: fw,
			focused:     focused,
			focusReq:    focusReq,
		}
	}, func(next, prev availabilitySnap) {
		if !alive {
			return
		}
		cur := next.state
		if cur != lastState {
			lastState = cur
			ownerGenSig.Set(ownerGenSig.Peek() + 1)
		}
		if cur == nil {
			stopHiddenCheck()
			return
		}
		if cur.publishing || cur.inConfirm {
			return
		}
		cur.sync(next.source)

		if cur.editing && (!next.writable || next.unavailable) {
			stopHiddenCheck()
			cur.retire()
			return
		}
		if cur.editing {
			if next.inView {
				stopHiddenCheck()
			} else if initialFramePassed {
				stopHiddenCheck()
				cur.retire()
				return
			} else if hiddenCheck == nil {
				var loop *ui.FrameLoop
				loop = ui.OnFrame(func(_ ui.Frame) bool {
					if hiddenCheck == loop {
						hiddenCheck = nil
					}
					if !alive || !cur.editing {
						return false
					}
					if !inView.Peek() {
						cur.retire()
					}
					return false
				})
				hiddenCheck = loop
			}
		} else {
			stopHiddenCheck()
		}

		if cur.focus && cur.editorSlot.Valid() {
			cur.focus = false
			cur.focusPend = true
			focusEpoch := cur.epoch
			c.Post(func() {
				if !alive || cur.epoch != focusEpoch || !cur.focusPend {
					return
				}
				cur.focusPend = false
				cur.editorSlot.Focus()
				cur.focusReqSig.Set(cur.focusReqSig.Peek() + 1)
			})
		}

		if cur.editing && !cur.focus && !cur.focusPend {
			if next.focusWithin {
				cur.sawFocus = true
			} else if cur.sawFocus {
				cur.Cancel()
			}
		}

		if !cur.editing && !cur.focus && !cur.focusPend && !next.focused && prev.focused {
			cur.setShowFocus(false)
		}
	})

	return root
}
