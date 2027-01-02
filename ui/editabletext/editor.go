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
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// Disabled state is controlled via the returned element's .Disabled(...) method.
type Options struct {
	// Label supplies the accessible name for the field and its edit actions.
	Label prop.Text
	// Placeholder supplies the empty-value display text and editor placeholder.
	Placeholder prop.Text
	// FontSize overrides the text size in DIPs. Non-positive or non-finite
	// values use the active theme's body size.
	FontSize float32
	// FontWeight overrides the text weight. Zero uses s.Regular.
	FontWeight s.Weight
	// Multiline switches from a single-line input to a multiline text area.
	Multiline bool
	// MaxLines sets the maximum visible line count in multiline mode (default 4).
	MaxLines int
	// ReadOnly prevents entering edit mode while keeping text selectable/copyable.
	ReadOnly prop.Bool
	// OnConfirm validates and requests host adoption of a confirmed draft.
	// A nil OnConfirm behaves as ReadOnly.
	OnConfirm func(Change) error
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

func sanitizeMaxLines(n int) int {
	if n <= 0 {
		return 4
	}
	return n
}

func readSourceValue[V SourceValue](source V) (func() Source, Source) {
	if fn, ok := any(source).(func() Source); ok {
		if fn == nil {
			return func() Source { return Source{} }, Source{}
		}
		var initSrc Source
		readers.Untrack(func() { initSrc = fn() })
		return fn, initSrc
	}
	v := any(source).(Source)
	return func() Source { return v }, v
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
func Text[V SourceValue](state *State, source V, o Options) ui.Element {
	if state == nil {
		panic("editabletext: Text requires a non-nil *State")
	}
	readSource, initSource := readSourceValue(source)
	return mountText(state, readSource, initSource, o)
}

func mountText(st *State, readSource func() Source, initSource Source, o Options) ui.Element {
	c := ui.Current()
	winHidden := c.WindowHidden()

	readLabel := readers.Empty
	if o.Label != nil {
		readLabel = o.Label
	}
	readPlaceholder := readers.Empty
	if o.Placeholder != nil {
		readPlaceholder = o.Placeholder
	}
	readReadOnly := prop.False
	if o.ReadOnly != nil {
		readReadOnly = o.ReadOnly
	}
	fontWeight := sanitizeWeight(o.FontWeight)
	multiline := o.Multiline
	maxLines := sanitizeMaxLines(o.MaxLines)

	peekSource := func() (src Source) {
		readers.Untrack(func() { src = readSource() })
		return src
	}

	st.ensureSignals()
	st.sync(initSource)
	mount.Bind(st, func(s *State) { s.retire() })

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
	inView := root.InView(ui.InViewOptions{})
	activeTok := paintutil.ObserveTheme(root)
	disabled := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)

	var groupRow ui.Element
	var escape mount.EscapePress
	var activeInput *editorInput
	var boundEpoch uint64
	alive := true
	sawInView := false
	mountTime := c.Now()
	ui.OnCleanup(func() { alive = false })

	readFontSize := func() float32 {
		tok := activeTok.Get()
		return sanitizeFontSize(o.FontSize, tok.Typography.Body)
	}

	disabledNow := func() bool {
		if !alive || winHidden.Peek() {
			return true
		}
		if !disSentinel.Valid() || !root.Valid() {
			return disabled.Peek()
		}
		if !paintutil.DisabledNow(root, disSentinel) {
			return false
		}
		_, _, ok := root.WindowToLocal(0, 0)
		return ok || disabled.Peek()
	}
	disabledNowSync := func() bool {
		if !alive || winHidden.Peek() {
			return true
		}
		ui.Flush()
		return disabledNow()
	}
	isUnavailable := func() bool {
		return winHidden.Get() || (disabled.Get() && disabledNow())
	}
	var rejectRelease bool
	isWritableWith := func(src Source, unavail bool) bool {
		return src.ID != "" && !readReadOnly() && !unavail && o.OnConfirm != nil
	}
	isWritable := func() bool {
		return isWritableWith(readSource(), isUnavailable())
	}

	var outsidePressSeq uint64
	watchOutsidePress := ui.NewSignal(false).OwnedWrite()
	stopOutsidePressWatch := func() {
		if watchOutsidePress.Peek() {
			watchOutsidePress.Set(false)
		}
	}
	winRoot := c.Root()
	hasExternalFocus := func() bool {
		if groupRow.Valid() && ui.Untrack(groupRow.FocusWithin) {
			return false
		}
		return ui.Untrack(c.FocusInOverlay) || (winRoot.Valid() && ui.Untrack(winRoot.FocusWithin))
	}
	scheduleFocus := func(fromWatch bool) {
		if !st.focus || !st.editorSlot.Valid() {
			return
		}
		if st.directFocus {
			if !fromWatch {
				st.focusReqSig.Set(st.focusReqSig.Peek() + 1)
				return
			}
			if boundEpoch != st.epoch {
				return
			}
			st.directFocus = false
			st.focus = false
			st.editorSlot.Focus()
			st.focusReqSig.Set(st.focusReqSig.Peek() + 1)
			return
		}
		st.focus = false
		st.focusPend = true
		if !watchOutsidePress.Peek() {
			watchOutsidePress.Set(true)
		}
		focusEpoch := st.epoch
		queuedPressSeq := outsidePressSeq
		hadExternalFocus := hasExternalFocus()
		c.Post(func() {
			if !alive || st.epoch != focusEpoch || !st.focusPend {
				if alive && !st.focusPend {
					stopOutsidePressWatch()
				}
				return
			}
			st.focusPend = false
			stopOutsidePressWatch()
			externalMoved := outsidePressSeq != queuedPressSeq ||
				((!st.editing || !hadExternalFocus) && hasExternalFocus())
			if externalMoved {
				if st.editing {
					st.Cancel()
				} else {
					st.setShowFocus(false)
				}
				return
			}
			st.editorSlot.Focus()
			st.focusReqSig.Set(st.focusReqSig.Peek() + 1)
		})
	}

	cancel := func(epoch uint64, keyboard bool) bool {
		if !alive || rejectRelease || disabledNowSync() || st.epoch != epoch || !st.editing || st.source != peekSource() {
			return false
		}
		st.Cancel()
		st.focus = true
		st.showFocus = keyboard
		st.publish()
		return true
	}
	actions := func(epoch uint64) (func() bool, func(), func(), func(string, bool)) {
		current := func() bool {
			return alive && st.epoch == epoch && st.source == peekSource()
		}
		begin := func() {
			if !alive || rejectRelease || disabledNowSync() || st.epoch != epoch || st.editing {
				return
			}
			src := peekSource()
			if st.source != src || !ui.Untrack(func() bool { return isWritableWith(src, false) }) {
				return
			}
			st.draft, st.errorText = src.Value, ""
			st.epoch++
			st.editing, st.focus, st.selectAll, st.sawFocus, st.showFocus = true, true, true, false, false
			st.publish()
		}
		cancelEdit := func() {
			if cancel(epoch, true) {
				escape.Take()
			}
		}
		confirm := func(value string, keyboard bool) {
			if !alive || rejectRelease || disabledNowSync() || st.epoch != epoch || !st.editing {
				return
			}
			src := peekSource()
			if st.source != src || !ui.Untrack(func() bool { return isWritableWith(src, false) }) {
				return
			}
			st.inConfirm = true
			st.confirmEpoch = epoch
			st.draft = value
			if value != src.Value {
				err := o.OnConfirm(Change{ID: src.ID, Revision: src.Revision, Value: value})
				if !alive || st.epoch != epoch || st.source != src {
					st.inConfirm = false
					if alive && st.directFocus && hasExternalFocus() {
						st.Cancel()
					}
					return
				}
				if err != nil {
					st.inConfirm = false
					st.errorText = err.Error()
					st.focus = !hasExternalFocus()
					st.publish()
					return
				}
			}
			movedOutside := hasExternalFocus()
			st.Cancel()
			st.focus = !movedOutside
			st.showFocus = keyboard && !movedOutside
			st.inConfirm = false
			st.sync(peekSource())
			st.publish()
		}
		return current, begin, cancelEdit, confirm
	}

	actionLabel := func(key string) string {
		label := i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		if name := readLabel(); name != "" {
			label += ": " + name
		}
		return label
	}

	rowHoveredSig := ui.NewSignal(false).OwnedWrite()

	needHiddenCheck := ui.NewSignal(false)

	root.Children(func() {
		groupRow = ui.Row().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Start),
				s.Gap(4),
				s.Dynamic(func() s.Attr {
					editing := st.editingSig.Get()
					_ = st.epochSig.Get()
					_ = st.focusReqSig.Get()
					unavail := isUnavailable()
					fv := st.editorSlot.Element().FocusVisible()
					foc := st.editorSlot.Focused()
					sf := st.showFocusSg.Get()
					readFocused := !editing && !unavail && (fv || (sf && (foc || st.focus || st.focusPend)))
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

		// Keep the primary press with its original field or action, including
		// the confirmation button that retains the editor's focus.
		var actionClicks mount.RowClicks[ui.Element]
		var secondaryPress bool
		mount.ObserveInput(groupRow, func(ev ui.InputEvent) {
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
			case ui.InputKeyUp:
				if ev.Key == ui.KeyEnter && activeInput != nil {
					activeInput.allowNewlineRep = false
				}
			}
		})

		groupRow.Children(func() {
			fieldSlot := ui.Box().Style(s.Grow(1), s.MinWidth(0))
			fieldSlot.Children(func() {
				ui.DynamicOn(func() uint64 {
					editing := st.editingSig.Get()
					emptyRead := !editing && !multiline && st.draftSig.Get() == ""
					k := st.epochSig.Get() << 2
					if editing {
						k |= 2
					}
					if emptyRead {
						k |= 1
					}
					return k
				}, func(k uint64) {
					activeInput = nil
					epoch := k >> 2
					editing := (k & 2) != 0
					emptyRead := (k & 1) != 0
					current, begin, cancelEdit, confirm := actions(epoch)
					readingName := !editing && !multiline
					var editorEl ui.Element
					var input *editorInput

					editorStyle := s.Of(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.MinHeight(30),
						s.Padding(4, 6),
						s.LineHeight(1.5),
						s.FontWeight(fontWeight),
						s.Dynamic(func() s.Attr {
							tok := activeTok.Get()
							fs := readFontSize()
							hasErr := st.errorSig.Get() != ""
							unavail := isUnavailable()
							attrs := []s.Attr{
								s.FontSize(fs),
								s.Radius(tok.Radius.Control),
								s.BorderWidth(theme.BorderWidthBase),
							}
							if editing {
								borderCol := tok.Focus.Ring
								if hasErr {
									borderCol = tok.Focus.InvalidRing
								}
								attrs = append(attrs, s.Background(tok.FieldSurface()), s.BorderColor(borderCol))
							} else {
								borderCol := s.Transparent
								if hasErr {
									borderCol = tok.Focus.InvalidRing
								}
								attrs = append(attrs, s.BorderColor(borderCol))
								if readingName && emptyRead {
									attrs = append(attrs, s.TextColor(tok.Text.Muted))
								}
								_ = st.focusReqSig.Get()
								fv := st.editorSlot.Element().FocusVisible()
								foc := st.editorSlot.Focused()
								sf := st.showFocusSg.Get()
								readFocused := !unavail && (fv || (sf && (foc || st.focus || st.focusPend)))
								if readFocused {
									attrs = append(attrs, s.ZIndex(1))
								}
							}
							return s.Of(attrs...)
						}),
					)

					if readingName {
						el := ui.Text(func() string {
							v := st.draftSig.Get()
							if v == "" {
								return readPlaceholder()
							}
							return v
						}).
							Style(editorStyle, s.SingleLine(true)).
							Focusable().
							FocusRing(false).
							Label(readLabel).
							Tooltip(func() string { return st.draftSig.Get() }).
							Invalid(func() bool { return st.errorSig.Get() != "" })
						if emptyRead {
							el.Unselectable()
						} else {
							el.Selectable()
						}
						// Install pointer and key handlers after Selectable, which replaces x.onKey/x.onPointer.
						bindReadClick(c, el, !emptyRead, nil, begin)
						el.OnKey(func(ke ui.KeyEvent) bool {
							if !current() {
								return false
							}
							if ke.Mods == 0 && (ke.Key == ui.KeyEnter || ke.Key == ui.KeyF2) {
								if ke.Repeat {
									return true
								}
								begin()
								return true
							}
							return escape.Handle(ke)
						})
						editorEl = el
					} else if multiline {
						editorHub := overlay.NewInputHub()
						var ta *ui.TextAreaElement
						editorHub.Wrap(func() {
							ta = ui.TextAreaBase(st.draftSig).
								Lines(1, maxLines).
								Placeholder(readPlaceholder).
								ReadOnly(!editing)
							mount.StopAreaCaretOnCleanup(ta)
							if editing {
								input = &editorInput{}
								input.preedit = overlay.TrackPreeditOn(ta, editorHub, func(ev ui.InputEvent, isMarked bool) {
									input.observePreedit(ev, isMarked)
								})
								input.bindKeys(ta.Element, func(fn func(ui.TextKey) bool) { ta.OnTextKey(fn) }, st, true, current, cancelEdit, confirm)
							} else {
								bindReadClick(c, ta.Element, true, func() bool {
									a, b := ta.TextSelection()
									return a != b
								}, begin)
								ta.Element.OnKey(func(ke ui.KeyEvent) bool {
									if !current() {
										return false
									}
									if ke.Mods == 0 && (ke.Key == ui.KeyEnter || ke.Key == ui.KeyF2) {
										writable := ui.Untrack(isWritable)
										if ke.Repeat {
											return writable
										}
										begin()
										return writable
									}
									return escape.Handle(ke)
								})
							}
							ta.Element.
								Style(editorStyle).
								Label(readLabel).
								FocusRing(false).
								Invalid(func() bool { return st.errorSig.Get() != "" })
							if !editing && st.readEpoch != st.epoch {
								ta.SetTextSelection(0, 0)
								st.readEpoch = st.epoch
							}
							if editing && st.selectAll {
								ta.SetTextSelection(utf8.RuneCountInString(st.draftPeek()), 0)
								st.selectAll = false
							}
						}).Style(s.Width(s.Fill), s.MinWidth(0))
						editorEl = ta.Element
					} else {
						editorHub := overlay.NewInputHub()
						var in *ui.TextInputElement
						editorHub.Wrap(func() {
							in = ui.TextInputBase(st.draftSig).
								Placeholder(readPlaceholder).
								ReadOnly(!editing)
							mount.StopInputCaretOnCleanup(in)
							input = &editorInput{}
							input.preedit = overlay.TrackPreeditOn(in, editorHub, func(ev ui.InputEvent, isMarked bool) {
								input.observePreedit(ev, isMarked)
							})
							input.bindKeys(in.Element, func(fn func(ui.TextKey) bool) { in.OnTextKey(fn) }, st, false, current, cancelEdit, confirm)
							in.Element.
								Style(editorStyle).
								Label(readLabel).
								FocusRing(false).
								Invalid(func() bool { return st.errorSig.Get() != "" }).
								DrawOver(func(p *ui.Painter, r ui.Rect) {
									const inlineGutter = float32(5)
									h := r.H - 2
									w := min(inlineGutter, max(0, (r.W-2)/4))
									if w <= 0 || h <= 0 {
										return
									}
									ptok := paintutil.PaintTokens(activeTok.Peek(), p.Theme())
									mask := p.Theme().Resolve(ptok.FieldSurface())
									p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: w, H: h}, mask, 0)
									p.Fill(ui.Rect{X: r.X + r.W - 1 - w, Y: r.Y + 1, W: w, H: h}, mask, 0)
								})
							if st.selectAll {
								in.SetTextSelection(utf8.RuneCountInString(st.draftPeek()), 0)
								st.selectAll = false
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
					boundEpoch = epoch
					st.editorSlot.Bind(editorEl)
					scheduleFocus(false)

					// Watch draftSig directly so both typed input and native
					// Ctrl+Z/Cmd+Z undo/redo updates stay synced with State.
					if editing {
						ui.Watch(st.draftSig.Get, func(next, prev string) {
							if !current() || st.syncing || next == prev {
								return
							}
							st.draft = next
							st.setError("")
						})
					}
				})
			})

			// Paint read-mode keyboard focus ring on the outer field slot so
			// clipped text or leaf ui.Text never cuts or rejects the outer ring.
			var focusCueShow, focusCueInvalid bool
			focusCueInit := false
			readers.WatchUint64(func() uint64 {
				tokStamp := paintutil.TokenStamp(activeTok.Get())
				editing := st.editingSig.Get()
				_ = st.epochSig.Get()
				_ = st.focusReqSig.Get()
				unavail := isUnavailable()
				fv := st.editorSlot.Element().FocusVisible()
				foc := st.editorSlot.Focused()
				sf := st.showFocusSg.Get()
				show := !editing && !unavail && (fv || (sf && (foc || st.focus || st.focusPend)))
				inv := st.errorSig.Get() != ""
				focusCueShow = show
				focusCueInvalid = inv
				var bits uint64
				if show {
					bits |= 1
				}
				if inv {
					bits |= 2
				}
				return (tokStamp << 2) | bits
			}, func(_, _ uint64) {
				if !alive {
					return
				}
				if !focusCueInit {
					focusCueInit = true
					return
				}
				if fieldSlot.Valid() {
					fieldSlot.Repaint()
				}
			})
			fieldSlot.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if !focusCueShow || r.W <= 0 || r.H <= 0 {
					return
				}
				ptok := paintutil.PaintTokens(activeTok.Peek(), p.Theme())
				ptok.PaintFocusRing(p, r, ptok.Radius.Control, focusCueInvalid)
			})

			// Reserve two 28 DIP action slots in both modes so wrapping never
			// changes simply because the editor was activated. Key actions by
			// epoch so a press from an old draft cannot fire on a new one.
			ui.Row().
				Style(
					s.Width(60),
					s.Align(s.Center),
					s.Gap(4),
					s.Height(func() float32 {
						return max(float32(30), readFontSize()*1.5+8)
					}),
				).
				Children(func() {
					ui.DynamicOn(func() uint64 {
						k := st.epochSig.Get() << 2
						if st.editingSig.Get() {
							k |= 2
						}
						if isWritableWith(st.source, isUnavailable()) {
							k |= 1
						}
						return k
					}, func(k uint64) {
						epoch := k >> 2
						editing := (k & 2) != 0
						writable := (k & 1) != 0
						_, begin, cancelEdit, confirm := actions(epoch)
						style := button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}
						if editing {
							cancelBtn := button.IconButton(
								func() string { return actionLabel("editableTextCancel") },
								icons.X(),
								style,
							).Disabled(!writable).Style(s.Width(28), s.Height(28))
							cancelBtn.OnClick(actionClicks.Guard(cancelBtn, cancelBtn, func() bool {
								return cancel(epoch, ui.Untrack(cancelBtn.FocusVisible))
							})).OnShortcut(0, ui.KeyEscape, cancelEdit)
							guardActionRepeat(cancelBtn)
							var applyBtn ui.Element
							in := activeInput
							buildConfirm := func() ui.Element {
								applyBtn = button.IconButton(
									func() string { return actionLabel("editableTextConfirm") },
									icons.Check(),
									style,
								).Disabled(!writable).Style(s.Width(28), s.Height(28)).OnShortcut(0, ui.KeyEscape, cancelEdit)
								return applyBtn
							}
							if in != nil {
								in.bindConfirm(c, groupRow, buildConfirm, func() {
									confirm(st.draftPeek(), ui.Untrack(applyBtn.FocusVisible))
								})
							} else {
								btn := buildConfirm().KeepFocus().OnClick(func() {
									confirm(st.draftPeek(), ui.Untrack(applyBtn.FocusVisible))
								})
								guardActionRepeat(btn)
							}
						} else if writable {
							editBtn := button.IconButton(
								func() string { return actionLabel("editableTextEdit") },
								icons.Pencil(),
								style,
							).Style(s.Width(28), s.Height(28))
							editBtn.OnClick(actionClicks.Guard(editBtn, editBtn, func() bool {
								begin()
								return st.editing
							}))
							guardActionRepeat(editBtn)
						}
					})
				})
		})

		ui.Show(func() bool {
			return st.errorSig.Get() != ""
		}, func() {
			ui.Text(func() string {
				return st.errorSig.Get()
			}).
				Style(paintutil.DangerCaption(activeTok)).
				Role(ui.RoleAlert)
		})

		ui.Show(watchOutsidePress.Get, func() {
			groupRow.OnPressOutside(func() {
				outsidePressSeq++
			})
		})

		ui.Show(needHiddenCheck.Get, func() {
			step := 0
			ui.OnFrame(func(_ ui.Frame) bool {
				if !alive || !st.editing {
					needHiddenCheck.Set(false)
					return false
				}
				if step == 0 {
					step = 1
					return true
				}
				needHiddenCheck.Set(false)
				if !inView.Peek() {
					st.retire()
				}
				return false
			})
		})
	})

	// Reactive coordinator: synchronize external source (including same-batch
	// host rejection restoring a prior value), availability retirement, focus
	// delivery, and blur cancellation.
	stopHiddenCheck := func() {
		if needHiddenCheck.Peek() {
			needHiddenCheck.Set(false)
		}
	}

	var (
		nextSrc         Source
		nextInView      bool
		nextUnavail     bool
		nextWritable    bool
		nextFocusWithin bool
		nextFocused     bool
		prevFocused     bool
	)
	readers.WatchFunc(func() bool {
		nextSrc = readSource()
		nextInView = inView.Get()
		nextUnavail = isUnavailable()
		nextWritable = isWritableWith(nextSrc, nextUnavail)
		nextFocusWithin = groupRow.FocusWithin()
		_ = st.editingSig.Get()
		_ = st.epochSig.Get()
		nextFocused = st.editorSlot.Focused()
		_ = st.focusReqSig.Get()
		return false
	}, func(_, _ bool) {
		if !alive {
			return
		}
		wasFocused := prevFocused
		prevFocused = nextFocused
		if st.publishing || (st.inConfirm && st.epoch == st.confirmEpoch) {
			return
		}
		if st.inConfirm && st.directFocus && hasExternalFocus() {
			st.Cancel()
		}
		if st.editing && !st.focus && !st.focusPend && st.sawFocus && !nextFocusWithin {
			st.Cancel()
		}
		st.sync(nextSrc)

		if st.editing && (!nextWritable || nextUnavail) {
			stopHiddenCheck()
			stopOutsidePressWatch()
			st.retire()
			st.focus = !nextUnavail && nextFocusWithin
			return
		}
		if nextInView {
			sawInView = true
		}
		if st.editing {
			// Scrolling can clip a live editor without moving focus.
			if nextInView || (sawInView && st.sawFocus && nextFocusWithin) {
				stopHiddenCheck()
			} else if sawInView || c.Now() != mountTime {
				stopHiddenCheck()
				stopOutsidePressWatch()
				st.retire()
				return
			} else if !needHiddenCheck.Peek() {
				needHiddenCheck.Set(true)
			}
		} else {
			stopHiddenCheck()
		}

		scheduleFocus(true)
		if !st.focusPend {
			stopOutsidePressWatch()
		}

		if st.editing && !st.focus && !st.focusPend {
			if nextFocusWithin {
				st.sawFocus = true
			} else if st.sawFocus {
				st.Cancel()
			}
		}

		if !st.editing && !st.focus && !st.focusPend && !nextFocused && wasFocused {
			st.setShowFocus(false)
		}
	}, nil)

	return root
}
