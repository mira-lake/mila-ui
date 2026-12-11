package taginput

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tagKey struct {
	value string
	occ   int
}

func (key tagKey) index(values []string) int {
	for i, value := range values {
		if value == key.value {
			if key.occ == 0 {
				return i
			}
			key.occ--
		}
	}
	return -1
}

func tagAt(values []string, i int) tagKey {
	key := tagKey{value: values[i]}
	for _, v := range values[:i] {
		if v == key.value {
			key.occ++
		}
	}
	return key
}

// State retains the uncommitted draft text for one TagInput instance.
// Its zero value is ready to use; keep one State per mounted instance.
// When Draft is nil at mount time, Input initializes it to an empty signal.
// Update Draft directly from host code to replace or clear uncommitted text.
type State struct {
	Draft *ui.Signal[string]
}

// NewState returns a State initialized with draft.
func NewState(draft string) *State {
	return &State{Draft: ui.NewSignal(draft)}
}

// EnsureDraft returns st.Draft, initializing it to an empty signal if nil.
func (st *State) EnsureDraft() *ui.Signal[string] {
	if st == nil {
		return nil
	}
	if st.Draft == nil {
		st.Draft = ui.NewSignal("")
	}
	return st.Draft
}

// Options configures free-text tag entry. The host owns validation and persistence.
// Reactive *Func fields override their corresponding static fields when non-nil.
type Options struct {
	Label           string
	LabelFunc       func() string
	Placeholder     string
	PlaceholderFunc func() string
	Description     string
	DescriptionFunc func() string
	Disabled        bool
	DisabledFunc    func() bool
	ReadOnly        bool
	ReadOnlyFunc    func() bool
	Invalid         bool
	InvalidFunc     func() bool
	// Comma confirms a draft ending in an ASCII comma, including pasted text.
	// Other commas remain literal; this is not a bulk import parser.
	Comma            bool
	CommaFunc        func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// OnChange receives an independent full snapshot after an add or removal.
	// Draft edits, rejected duplicates and external assignments do not call it.
	OnChange func([]string)
	// Suggestions enables local completion when non-nil (an empty slice still
	// offers creation). Nil preserves free-entry behavior. Values are strings,
	// matched case-insensitively after trimming; the host retains ownership.
	Suggestions []string
	// SuggestionsFunc reactively overrides Suggestions when non-nil. Returning
	// a nil slice disables completion; returning a non-nil empty slice enables
	// completion with creation.
	SuggestionsFunc func() []string
}

func (o Options) label() string {
	if o.LabelFunc != nil {
		return o.LabelFunc()
	}
	return o.Label
}

func (o Options) placeholder() string {
	if o.PlaceholderFunc != nil {
		return o.PlaceholderFunc()
	}
	return o.Placeholder
}

func (o Options) description() string {
	if o.DescriptionFunc != nil {
		return o.DescriptionFunc()
	}
	return o.Description
}

func (o Options) disabled() bool {
	if o.DisabledFunc != nil {
		return o.DisabledFunc()
	}
	return o.Disabled
}

func (o Options) readOnly() bool {
	if o.ReadOnlyFunc != nil {
		return o.ReadOnlyFunc()
	}
	return o.ReadOnly
}

func (o Options) invalid() bool {
	if o.InvalidFunc != nil {
		return o.InvalidFunc()
	}
	return o.Invalid
}

func (o Options) comma() bool {
	if o.CommaFunc != nil {
		return o.CommaFunc()
	}
	return o.Comma
}

func (o Options) reduceMotion() bool {
	if o.ReduceMotionFunc != nil {
		return o.ReduceMotionFunc()
	}
	return o.ReduceMotion
}

func (o Options) suggestions() []string {
	if o.SuggestionsFunc != nil {
		return o.SuggestionsFunc()
	}
	return o.Suggestions
}

// Input edits values using Enter and optional trailing comma confirmation.
// With non-nil Suggestions, Enter chooses only an active candidate or creation
// row; commas are literal. Up/Down navigate; Escape closes without clearing.
// Values are trimmed and deduplicated with strings.EqualFold on entry. Empty
// submissions clear whitespace only. Duplicates retain the draft for correction.
// Blur preserves the draft. With an empty draft, Left/Backspace (Right in RTL)
// focuses the last tag; arrows navigate tags, Escape returns to editing,
// Delete/Backspace removes. The host may update values and State.Draft directly,
// including explicit clears. Passing a nil state or values renders a disabled
// read-only field. Returns the outer root column.
func Input(state *State, values *ui.Signal[[]string], o Options) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	winHidden := c.WindowHidden()

	alive := true
	ui.OnCleanup(func() { alive = false })

	forcedDisabled := state == nil || values == nil
	var draftSig *ui.Signal[string]
	if state != nil {
		draftSig = state.EnsureDraft()
	} else {
		draftSig = ui.NewSignal("")
	}
	if values == nil {
		values = ui.NewSignalFunc([]string(nil), slices.Equal)
	}

	mountTheme := ui.Untrack(func() *ui.Theme { return c.Theme() })
	overrideTheme := ui.NewSignal[*ui.Theme](nil)
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		base := baseTokens.Get()
		if curWin := c.Theme(); curWin != nil && curWin != mountTheme && (base == nil || base.Native == nil || *curWin != *base.Native) {
			return theme.TokensPtrFor(curWin)
		}
		return base
	})

	ancestorDisabled := ui.NewSignal(false)
	var paintDisabled bool

	ownDisabledMemo := ui.NewMemo(func() bool {
		return forcedDisabled || o.disabled()
	})
	disabledMemo := ui.NewMemo(func() bool {
		return ownDisabledMemo.Get() || ancestorDisabled.Get()
	})
	readOnlyMemo := ui.NewMemo(func() bool {
		return forcedDisabled || o.readOnly()
	})
	invalidMemo := ui.NewMemo(o.invalid)
	reduceMotionMemo := motion.Reduced(o.reduceMotion)
	completionMemo := ui.NewMemo(func() bool {
		return o.suggestions() != nil
	})
	ownUnavailOrReadOnly := ui.NewMemo(func() bool {
		return ownDisabledMemo.Get() || readOnlyMemo.Get() || winHidden.Get()
	})
	editableMemo := ui.NewMemo(func() bool {
		return !disabledMemo.Get() && !readOnlyMemo.Get() && !winHidden.Get()
	})

	duplicateSig := ui.NewSignal("")
	fieldBoundsSig := ui.NewSignal(ui.Rect{})
	dirSig := ui.NewSignal(ui.Untrack(c.Direction))
	ime := &imeTracker{}

	// Track last draft before ComboboxBase overwrites draft on option activation.
	curDraft := draftSig.Peek()
	prevDraft := curDraft
	ui.Watch(draftSig.Get, func(cur, prev string) {
		prevDraft = prev
		curDraft = cur
	})
	origDraftFor := func(choice string) string {
		if curDraft == choice && prevDraft != choice {
			return prevDraft
		}
		return curDraft
	}

	var root, frame, focusRingBox ui.Element
	var editorIn *ui.TextInputElement
	var cb *ui.ComboboxParts
	chipElements := make(map[tagKey]ui.Element)

	previousKey := func() ui.Key {
		if dirSig.Peek() == ui.RightToLeft {
			return ui.KeyRight
		}
		return ui.KeyLeft
	}
	nextKey := func() ui.Key {
		if dirSig.Peek() == ui.RightToLeft {
			return ui.KeyLeft
		}
		return ui.KeyRight
	}

	focusEditor := func() {
		if editorIn != nil && editorIn.Valid() {
			editorIn.Focus()
		}
	}

	canEdit := func() bool {
		if forcedDisabled || ownDisabledMemo.Peek() || readOnlyMemo.Peek() || winHidden.Peek() || paintDisabled || ancestorDisabled.Peek() {
			return false
		}
		if !root.Valid() {
			return false
		}
		// When focus is inside the editor or an editable chip, FocusTakesText
		// synchronously checks ancestor disabled state even before the next paint.
		if editorIn != nil && editorIn.Valid() && ui.Untrack(editorIn.Focused) && !c.FocusTakesText() {
			return false
		}
		return true
	}

	notify := func(next []string) {
		if o.OnChange != nil {
			o.OnChange(slices.Clone(next))
		}
	}

	remove := func(key tagKey) {
		if !canEdit() {
			return
		}
		if chip, ok := chipElements[key]; ok && chip.Valid() && ui.Untrack(chip.Focused) && !c.FocusTakesText() {
			return
		}
		focusEditor()
		cur := values.Peek()
		idx := key.index(cur)
		if idx < 0 {
			return
		}
		next := slices.Delete(slices.Clone(cur), idx, idx+1)
		values.Set(next)
		duplicateSig.Set("")
		notify(next)
	}

	focusTagKey := func(key tagKey) bool {
		if el, ok := chipElements[key]; ok && el.Valid() {
			el.Focus()
			return true
		}
		return false
	}

	focusNeighbor := func(key tagKey, offset int) {
		cur := values.Peek()
		idx := key.index(cur)
		next := idx + offset
		switch {
		case idx < 0 || next >= len(cur):
			focusEditor()
		case next >= 0:
			focusTagKey(tagAt(cur, next))
		}
	}

	commit := func(draft string, allowNew bool) {
		if !canEdit() {
			return
		}
		value := strings.TrimSpace(draft)
		if value == "" {
			if allowNew {
				draftSig.Set("")
				duplicateSig.Set("")
			}
			return
		}
		cur := values.Peek()
		for _, existing := range cur {
			if strings.EqualFold(strings.TrimSpace(existing), value) {
				draftSig.Set(draft)
				duplicateSig.Set(existing)
				return
			}
		}
		if !allowNew {
			return
		}
		next := append(slices.Clone(cur), value)
		values.Set(next)
		draftSig.Set("")
		duplicateSig.Set("")
		notify(next)
	}

	tagKeysMemo := ui.NewMemoFunc(func() []tagKey {
		vals := values.Get()
		if len(vals) == 0 {
			return nil
		}
		counts := make(map[string]int, len(vals))
		keys := make([]tagKey, len(vals))
		for i, v := range vals {
			occ := counts[v]
			counts[v] = occ + 1
			keys[i] = tagKey{value: v, occ: occ}
		}
		return keys
	}, slices.Equal)

	root = ui.Column().
		Style(
			s.Width(s.Percent(100)),
			s.MinWidth(0),
			s.Gap(6),
			s.Position(s.Relative),
		).
		Disabled(ownDisabledMemo)
	overlay.BindAnchorLifecycle(root)

	// Keep effective layout direction synchronized with both window direction
	// changes and explicit subtree Direction overrides.
	ui.Watch(c.Direction, func(dir, _ ui.Direction) {
		if !alive {
			return
		}
		if root.Valid() {
			func() {
				defer func() { _ = recover() }()
				root.Children(func() { dir = ui.Untrack(c.Direction) })
			}()
		}
		if dirSig.Peek() != dir {
			dirSig.Set(dir)
		}
	})

	useCombobox := o.SuggestionsFunc != nil || o.Suggestions != nil

	var labelEl ui.Element
	root.Children(func() {
		// Inert 1x1 probe tracks ancestor disabled and dynamic ui.Themed switches.
		rootProbe := ui.Box().
			Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(1), s.Height(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		rootProbe.Draw(func(p *ui.Painter, _ ui.Rect) {
			if !alive {
				return
			}
			paintDisabled = p.Disabled()
			ancDis := p.Disabled() && !ownDisabledMemo.Peek()
			if ancDis != ancestorDisabled.Peek() {
				c.Post(func() {
					if alive {
						ancestorDisabled.Set(ancDis)
					}
				})
			}
			if frame.Valid() {
				if fb := frame.Bounds(); fb.W > 0 && fb.H > 0 && fb != fieldBoundsSig.Peek() {
					c.Post(func() {
						if alive {
							fieldBoundsSig.Set(fb)
						}
					})
				}
			}
			base := baseTokens.Peek()
			winTheme := ui.Untrack(func() *ui.Theme { return c.Theme() })
			nt := p.Theme()
			if nt != nil && (winTheme == nil || *nt != *winTheme) && (base == nil || base.Native == nil || *nt != *base.Native) {
				if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
					cp := *nt
					c.Post(func() {
						if alive {
							overrideTheme.Set(&cp)
						}
					})
				}
			} else if overrideTheme.Peek() != nil {
				c.Post(func() {
					if alive {
						overrideTheme.Set(nil)
					}
				})
			}
		})

		ui.Show(func() bool { return o.label() != "" }, func() {
			labelEl = ui.Text(o.label).Style(
				s.AlignSelf(s.Start),
				s.FontSize(func() float32 { return tokens.Get().Typography.Body }),
				s.FontWeight(500),
			)
			ui.OnCleanup(func() { labelEl = ui.Element{} })
		})

		frame = ui.Row().
			Style(
				s.Position(s.Relative),
				s.Width(s.Percent(100)),
				s.MinWidth(0),
				s.MinHeight(38),
				s.Wrap(true),
				s.Gap(6),
				s.Padding(6),
				s.Align(s.Center),
			)
		overlay.BindAnchorLifecycle(frame)
		// Register InView at mount time so WatchAnchorWith sees true on the
		// very first open frame even when frame has not moved since mount.
		_ = frame.InView(ui.InViewOptions{})

		frame.Children(func() {
			// Outer focus ring painted via an internal child so frame's DrawOver
			// slot remains available.
			focusRingBox = ui.Box().
				Style(s.Position(s.Absolute), s.Insets(0)).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
			focusRingBox.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if editorIn == nil || !editorIn.Valid() || !ui.Untrack(editorIn.Focused) {
					return
				}
				if disabledMemo.Peek() || p.Disabled() {
					return
				}
				tok := tokens.Peek()
				if tok == nil {
					return
				}
				tok.PaintFocusRing(p, r, tok.Radius.Control, invalidMemo.Peek())
			})

			// Tag chips keyed by (value, occurrence) so repeated values and
			// adversarial strings maintain independent focus identities.
			ui.For(tagKeysMemo, func(k tagKey) tagKey { return k }, func(key tagKey) {
				chipHovered := ui.NewSignal(false)
				chipPressed := ui.NewSignal(false)
				var chipPointerPressed bool
				var chipReleaseSeen bool
				var chipPressInvalid bool

				chipName := func() string {
					if readOnlyMemo.Get() {
						return key.value
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagClose", map[string]any{"label": key.value})
				}

				chip := ui.ButtonBase()
				chip.
					Label(chipName).
					Disabled(func() bool { return disabledMemo.Get() || readOnlyMemo.Get() }).
					DimDisabled(false).
					TooltipTruncated().
					Style(
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Height(24),
						s.Padding(0, 7),
						s.Gap(5),
						s.Radius(func() float32 { return tokens.Get().Radius.Small }),
						s.BorderWidth(1),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							foc := chip.Valid() && chip.Focused()
							dup := duplicateSig.Get() == key.value
							ed := editableMemo.Get()
							hov := ed && chipHovered.Get()
							prs := ed && chipPressed.Get()

							bg := tok.Surface.Base
							edge := tok.Border.Control
							if dup {
								bg = tok.Action.GhostHover
								edge = tok.Text.Muted
							}
							if foc {
								edge = tok.Focus.Ring
							}
							if ed {
								if prs {
									bg = tok.Action.GhostPressed
									if !foc {
										edge = tok.Text.Muted
									}
								} else if hov {
									bg = tok.Action.GhostHover
									if !foc {
										edge = tok.Text.Muted
									}
								}
							}
							attrs := []s.Attr{
								s.Background(bg),
								s.BorderColor(edge),
							}
							if ed {
								attrs = append(attrs, s.Cursor(s.CursorPointer))
							}
							if !reduceMotionMemo.Get() {
								attrs = append(attrs, ui.Animate(&ui.Transition{
									Animation: ui.Animation{Duration: theme.DurationFast},
									Colors:    true,
								}))
							}
							return s.Of(attrs...)
						}),
					)

				chipID := chip.ID()
				chipElements[key] = chip
				ui.OnCleanup(func() {
					if cur, ok := chipElements[key]; ok && cur == chip {
						delete(chipElements, key)
					}
					if ime.chipOwner == chipID {
						ime.clearChipIME()
					}
				})

				chip.OnHover(func(in bool) {
					chipHovered.Set(in)
					if !in && chipPressed.Peek() {
						chipPressed.Set(false)
					}
				})
				chip.ObserveInput(func(ev ui.InputEvent) {
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button == 0 && canEdit() {
							chipPointerPressed = true
							chipReleaseSeen = false
							chipPressInvalid = false
							chipPressed.Set(true)
						}
					case ui.InputPointerUp:
						if ev.Button == 0 {
							if chipPointerPressed && !ev.Canceled {
								chipReleaseSeen = true
							}
							if chipPressed.Peek() {
								chipPressed.Set(false)
							}
						}
					case ui.InputCommand:
						if !ime.chipComposing(chipID) {
							ime.chipCandidate = noCandidate
						}
					}
				})
				chip.OnFocus(func(focused bool) {
					if !focused {
						if chipPointerPressed {
							chipPressInvalid = true
						}
						if ime.chipOwner == chipID {
							ime.clearChipIME()
						}
					}
				})
				chip.OnPointer(func(ev ui.PointerEvent) {
					if !alive || ev.Button != 0 {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						chipPointerPressed = true
						chipReleaseSeen = false
						chipPressInvalid = false
					case ui.PointerRelease:
						if chipPressed.Peek() {
							chipPressed.Set(false)
						}
						c.Post(func() {
							chipPointerPressed = false
							chipReleaseSeen = false
							chipPressInvalid = false
						})
					case ui.PointerCancel:
						chipPointerPressed = false
						chipReleaseSeen = false
						chipPressInvalid = false
						if chipPressed.Peek() {
							chipPressed.Set(false)
						}
					}
				})

				chip.OnClick(func() {
					wasPointer := chipPointerPressed
					releaseOK := chipReleaseSeen && !chipPressInvalid
					chipPointerPressed = false
					chipReleaseSeen = false
					chipPressInvalid = false
					if wasPointer && !releaseOK {
						return
					}
					remove(key)
				})

				insertFromChip := func(typed string, fromPreedit bool) {
					duplicateSig.Set("")
					oldDraft := draftSig.Peek()
					nextDraft := oldDraft + typed
					focusEditor()
					if completionMemo.Peek() {
						if editorIn != nil && editorIn.Valid() {
							oldLen := len([]rune(oldDraft))
							editorIn.ReplaceText(oldLen, oldLen, typed)
						} else {
							draftSig.Set(nextDraft)
						}
						return
					}
					if o.comma() && !fromPreedit && strings.HasSuffix(nextDraft, ",") {
						commit(strings.TrimSuffix(nextDraft, ","), true)
						return
					}
					if editorIn != nil && editorIn.Valid() {
						if fromPreedit {
							ime.preeditComma = true
						}
						oldLen := len([]rune(oldDraft))
						editorIn.ReplaceText(oldLen, oldLen, typed)
					} else {
						draftSig.Set(nextDraft)
					}
				}

				chipClient := &chipTextClient{
					caret: func() ui.Rect {
						if chip.Valid() {
							b := chip.Bounds()
							return ui.Rect{X: b.X + b.W, Y: b.Y, W: 1, H: max(float32(16), b.H)}
						}
						return ui.Rect{W: 1, H: 24}
					},
					onCompose: func(text string) {
						if !canEdit() {
							return
						}
						if ime.chipOwner != 0 && ime.chipOwner != chipID {
							ime.clearChipIME()
						}
						ime.chipMarked = text != ""
						if ime.chipMarked {
							ime.chipOwner = chipID
							ime.chipCandidate = awaitingText
							ime.chipClearGen++
						} else if ime.chipOwner == chipID && ime.chipCandidate == awaitingText {
							// Clear awaitingText after the current event turn if no
							// replacement text arrives; confirmedByEnter survives frames.
							ime.chipClearGen++
							gen := ime.chipClearGen
							c.Post(func() {
								if alive && ime.chipClearGen == gen && !ime.chipMarked && ime.chipCandidate == awaitingText {
									ime.chipCandidate = noCandidate
								}
							})
						}
					},
					onEnd: func() {
						if ime.chipOwner == chipID {
							ime.clearChipIME()
						}
					},
					onInsert: func(text string) {
						if !canEdit() {
							return
						}
						if ime.chipOwner != 0 && ime.chipOwner != chipID {
							ime.clearChipIME()
						}
						fromPreedit := ime.chipOwner == chipID && (ime.chipMarked || ime.chipCandidate != noCandidate)
						ime.clearChipIME()
						typed := singleLineText(text)
						if typed == "" {
							return
						}
						insertFromChip(typed, fromPreedit)
					},
					onCommand: func(name string, run bool) bool {
						if name != "paste" && name != "pasteAndMatchStyle" {
							return false
						}
						if !canEdit() {
							return false
						}
						if chip.Valid() && ui.Untrack(chip.Focused) && !c.FocusTakesText() {
							return false
						}
						typed := singleLineText(c.Clipboard().Text())
						if typed == "" {
							return false
						}
						if !run {
							return true
						}
						if ime.chipOwner != 0 && ime.chipOwner != chipID {
							ime.clearChipIME()
						}
						ime.clearChipIME()
						insertFromChip(typed, false)
						return true
					},
				}

				chip.OnKey(func(k ui.KeyEvent) bool {
					chipPointerPressed = false
					chipReleaseSeen = false
					chipPressInvalid = false
					if !canEdit() {
						return false
					}
					if ime.chipOwner != 0 && ime.chipOwner != chipID {
						ime.clearChipIME()
					}
					composing := ime.chipComposing(chipID)
					if k.Mods != 0 {
						if !composing {
							ime.chipCandidate = noCandidate
							if k.Mods == ui.Cmd && k.Key == ui.KeyV {
								return chipClient.Command("paste", true)
							}
						}
						return false
					}
					switch k.Key {
					case ui.KeyBackspace, ui.KeyDelete:
						if !composing {
							ime.chipCandidate = noCandidate
							remove(key)
						}
						return true
					case ui.KeyEnter:
						if composing {
							ime.chipCandidate = confirmedByEnter
						} else {
							ime.chipCandidate = noCandidate
						}
						// Enter never triggers chip click removal.
						return true
					case ui.KeySpace:
						if !composing {
							ime.chipCandidate = noCandidate
						}
						// Swallow activation so Space disarms into editor via TextClient.
						return true
					case ui.KeyEscape:
						if composing {
							ime.chipCandidate = noCandidate
							return true
						}
						ime.chipCandidate = noCandidate
						focusEditor()
						return true
					case previousKey():
						if !composing {
							ime.chipCandidate = noCandidate
							focusNeighbor(key, -1)
						}
						return true
					case nextKey():
						if !composing {
							ime.chipCandidate = noCandidate
							focusNeighbor(key, +1)
						}
						return true
					default:
						if !composing {
							ime.chipCandidate = noCandidate
						}
						return false
					}
				})

				chip.TextClient(chipClient)

				chip.Children(func() {
					ui.Text(key.value).
						Style(
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(
									s.Font(tok.Typography.UIFont),
									s.FontSize(tok.Typography.Caption),
									s.FontWeight(500),
								)
							}),
							s.MaxLines(1),
							s.MinWidth(0),
							s.Shrink(1),
						).
						AccessHidden(true)

					ui.Show(func() bool { return !readOnlyMemo.Get() }, func() {
						ui.Icon(icons.X()).
							Style(
								s.Width(12),
								s.Height(12),
								s.Shrink(0),
								s.TextColor(func() s.Color {
									tok := tokens.Get()
									if editableMemo.Get() && (chipHovered.Get() || chipPressed.Get()) {
										return tok.Text.Primary
									}
									return tok.Text.Muted
								}),
							).
							AccessHidden(true)
					})
				})
			})

			// Draft editor wrapped in a non-clobbering InputHub so IME events are
			// observed without overwriting any ObserveInput slot on the input.
			inputHub := overlay.NewInputHub()
			inputHub.Wrap(func() {
				if useCombobox {
					cb = ui.ComboboxBase(draftSig)
					editorIn = cb.Input
					editorIn.AutoComplete(ui.AutoCompleteList)
				} else {
					editorIn = ui.TextInputBase(draftSig)
				}
				// Store *ui.TextInputElement methods before chaining promoted Element calls.
				editorIn.
					Placeholder(o.placeholder).
					ReadOnly(readOnlyMemo)
				editorIn.
					Label(o.label).
					DimDisabled(false).
					Invalid(invalidMemo).
					FocusRing(false).
					Style(
						s.MinWidth(80),
						s.Grow(1),
						s.Height(24),
						s.Padding(0, 2),
						s.FontSize(func() float32 { return tokens.Get().Typography.Body }),
					)
				if labelEl.Valid() {
					editorIn.LabelledBy(labelEl)
				}
			}).Style(s.MinWidth(80), s.Grow(1))

			// Keep combobox vs plain text field role aligned when SuggestionsFunc toggles.
			if cb != nil {
				ui.Watch(completionMemo.Get, func(on, _ bool) {
					if !alive || editorIn == nil || !editorIn.Valid() {
						return
					}
					if on {
						editorIn.Role(ui.RoleComboBox)
					} else {
						editorIn.Role(ui.RoleTextField)
						cb.Close()
					}
				})
			}

			// Observe editor IME composition and text events via InputHub.
			inputHub.Observe(func(ev ui.InputEvent) {
				if !alive {
					return
				}
				switch ev.Kind {
				case ui.InputCompose:
					ime.editorMarked = ev.Text != ""
					if ime.editorMarked {
						ime.editorCandidate = awaitingText
						ime.editorClearGen++
						if cb != nil && ui.Untrack(cb.Open) {
							cb.Close()
						}
					} else if ime.editorCandidate == awaitingText {
						ime.editorClearGen++
						gen := ime.editorClearGen
						c.Post(func() {
							if alive && ime.editorClearGen == gen && !ime.editorMarked && ime.editorCandidate == awaitingText {
								ime.editorCandidate = noCandidate
							}
						})
					}
				case ui.InputText:
					ime.preeditComma = ime.editorMarked ||
						ime.editorCandidate == confirmedByEnter ||
						(ime.editorCandidate == awaitingText && ev.Text != ",")
					ime.editorMarked = false
					ime.editorCandidate = noCandidate
					ime.editorClearGen++
				case ui.InputKeyDown, ui.InputCommand:
					if !ime.editorMarked && (editorIn == nil || !ui.Untrack(editorIn.Composing)) {
						ime.editorCandidate = noCandidate
					}
				}
			})

			// Use Watch instead of OnFocus so ComboboxBase's native blur-to-close
			// handler is never overwritten.
			ui.Watch(editorIn.Focused, func(focused, _ bool) {
				if alive && !focused {
					ime.clearEditorIME()
				}
			})

			// Guard editor keys ahead of ComboboxBase.key and TextInputElement.OnSubmit.
			editorIn.OnKey(func(k ui.KeyEvent) bool {
				composing := ime.editorMarked || (editorIn != nil && ui.Untrack(editorIn.Composing))
				if composing {
					switch k.Key {
					case ui.KeyEnter:
						if k.Mods == 0 || k.Mods == ui.Ctrl || k.Mods == ui.Cmd {
							ime.editorCandidate = confirmedByEnter
							return true
						}
					case ui.KeyDown, ui.KeyUp:
						if k.Mods == 0 {
							return true
						}
					case ui.KeyEscape:
						if k.Mods == 0 {
							ime.editorCandidate = noCandidate
							return false
						}
					}
					return false
				}

				if !canEdit() {
					if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp || k.Key == ui.KeyEnter) {
						if cb != nil {
							cb.Close()
						}
						return true
					}
					return false
				}

				if k.Mods == 0 && (k.Key == previousKey() || k.Key == ui.KeyBackspace) && draftSig.Peek() == "" {
					vals := values.Peek()
					if len(vals) > 0 && focusTagKey(tagAt(vals, len(vals)-1)) {
						return true
					}
				}

				if cb != nil && !completionMemo.Peek() {
					if k.Mods == 0 {
						switch k.Key {
						case ui.KeyDown, ui.KeyUp:
							cb.Close()
							return true
						case ui.KeyEnter:
							commit(draftSig.Peek(), true)
							return true
						}
					}
				}
				return false
			})

			editorIn.OnChange(func() {
				duplicateSig.Set("")
				if !canEdit() {
					return
				}
				composing := ime.editorMarked || ui.Untrack(editorIn.Composing)
				suppressComma := overlay.TakePreeditSubmit(&ime.preeditComma) || composing || ime.editorCandidate != noCandidate
				if completionMemo.Peek() {
					return
				}
				cur := draftSig.Peek()
				if o.comma() && !suppressComma && strings.HasSuffix(cur, ",") {
					commit(strings.TrimSuffix(cur, ","), true)
				}
			})

			editorIn.OnSubmit(func() {
				composing := ime.editorMarked || ui.Untrack(editorIn.Composing)
				if composing {
					return
				}
				commit(draftSig.Peek(), !completionMemo.Peek())
			})
		})

		// Apply frame surface/border style after editorIn is mounted so the
		// dynamic binding subscribes to editorIn.Focused() on its first run.
		frame.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			attrs := []s.Attr{
				tok.ControlStyle(),
				s.Radius(tok.Radius.Control),
			}
			inv := invalidMemo.Get()
			edFoc := editorIn != nil && editorIn.Valid() && editorIn.Focused() && !disabledMemo.Get()
			if inv {
				attrs = append(attrs, s.BorderColor(tok.Focus.InvalidRing))
			} else if edFoc {
				attrs = append(attrs, s.BorderColor(tok.Focus.Ring))
			}
			return s.Of(attrs...)
		}))

		// Keep fieldBoundsSig synced on layout resize.
		frameSize := frame.Size()
		ui.Watch(frameSize.Get, func(_, _ ui.Size) {
			if alive && frame.Valid() {
				if fb := frame.Bounds(); fb.W > 0 && fb.H > 0 && fb != fieldBoundsSig.Peek() {
					fieldBoundsSig.Set(fb)
				}
			}
		})

		// Repaint focus ring when editor focus, invalid state, disabled state, or theme changes.
		ui.Watch(func() [4]any {
			edFoc := editorIn != nil && editorIn.Valid() && editorIn.Focused()
			return [4]any{edFoc, invalidMemo.Get(), disabledMemo.Get(), tokens.Get()}
		}, func(_, _ [4]any) {
			if alive && focusRingBox.Valid() {
				focusRingBox.Repaint()
			}
		})

		// Clear stale duplicate feedback when focus leaves, control turns read-only
		// or disabled, the duplicated tag disappears, or the draft diverges.
		ui.Watch(func() [5]any {
			dup := duplicateSig.Get()
			focWithin := root.Valid() && root.FocusWithin()
			dis := disabledMemo.Get()
			ro := readOnlyMemo.Get()
			hid := winHidden.Get()
			vals := values.Get()
			draft := draftSig.Get()
			keep := dup != "" && !dis && !ro && !hid && focWithin &&
				slices.Contains(vals, dup) &&
				strings.EqualFold(strings.TrimSpace(draft), strings.TrimSpace(dup))
			return [5]any{dup, keep, dis, ro, hid}
		}, func(next, _ [5]any) {
			if !alive {
				return
			}
			dup := next[0].(string)
			keep := next[1].(bool)
			if dup != "" && !keep {
				duplicateSig.Set("")
			}
		})

		// Duplicate status or helper description below the field.
		ui.Show(func() bool { return duplicateSig.Get() != "" }, func() {
			ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagInputDuplicate", map[string]any{"label": duplicateSig.Get()})
			}).Role(ui.RoleStatus).Style(
				s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
				s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
			)
		})
		ui.Show(func() bool { return duplicateSig.Get() == "" && o.description() != "" }, func() {
			ui.Text(o.description).Style(
				s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
				s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
			)
		})
	})

	if cb != nil {
		wireSuggestionPopup(
			c,
			cb,
			frame,
			fieldBoundsSig,
			tokens,
			values,
			draftSig,
			o,
			completionMemo,
			editableMemo,
			ownUnavailOrReadOnly,
			func() bool {
				return ime.editorMarked || (editorIn != nil && ui.Untrack(editorIn.Composing))
			},
			canEdit,
			func(choice string) {
				if orig := origDraftFor(choice); draftSig.Peek() != orig {
					draftSig.Set(orig)
				}
			},
			origDraftFor,
			commit,
			focusEditor,
		)
	}

	return root
}
