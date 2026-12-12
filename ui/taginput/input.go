package taginput

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

	overrideTheme := ui.NewSignal[*ui.Theme](nil)
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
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

	var root, frame, focusRingBox ui.Element
	var cb *suggestionBox
	kb := &tagKeyboard{
		chips:     make(map[tagKey]ui.Element),
		direction: ui.Untrack(c.Direction),
		ime:       &imeTracker{},
	}
	edits := &tagEdits{
		values:     values,
		draft:      draftSig,
		duplicate:  duplicateSig,
		completion: completionMemo,
		comma:      o.comma,
		onChange:   o.OnChange,
		canEdit: func() bool {
			return alive && root.Valid() && !paintDisabled && editableMemo.Peek() &&
				(kb.input == nil || acceptsText(c, kb.input.Element))
		},
	}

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
		kb.direction = dir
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
				if kb.input == nil || !kb.input.Valid() || !ui.Untrack(kb.input.Focused) {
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

			mountChips(kb, edits, tokens, disabledMemo, readOnlyMemo, editableMemo, reduceMotionMemo)

			// Draft editor wrapped in a non-clobbering InputHub so IME events are
			// observed without overwriting any ObserveInput slot on the input.
			inputHub := overlay.NewInputHub()
			inputHub.Wrap(func() {
				if useCombobox {
					cb = newSuggestionBox(draftSig)
					kb.input = cb.Input
					kb.input.AutoComplete(ui.AutoCompleteList)
				} else {
					kb.input = ui.TextInputBase(draftSig)
				}
				// Store *ui.TextInputElement methods before chaining promoted Element calls.
				kb.input.
					Placeholder(o.placeholder).
					ReadOnly(readOnlyMemo)
				kb.input.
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
					kb.input.LabelledBy(labelEl)
				}
			}).Style(s.MinWidth(80), s.Grow(1))
			kb.bindEditor(inputHub, edits, cb)
		})

		// Apply frame surface/border style after kb.input is mounted so the
		// dynamic binding subscribes to kb.input.Focused() on its first run.
		frame.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			attrs := []s.Attr{
				tok.ControlStyle(),
				s.Radius(tok.Radius.Control),
			}
			inv := invalidMemo.Get()
			edFoc := kb.input != nil && kb.input.Valid() && kb.input.Focused() && !disabledMemo.Get()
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
			edFoc := kb.input != nil && kb.input.Valid() && kb.input.Focused()
			return [4]any{edFoc, invalidMemo.Get(), disabledMemo.Get(), tokens.Get()}
		}, func(_, _ [4]any) {
			if alive && focusRingBox.Valid() {
				focusRingBox.Repaint()
			}
		})

		edits.watchDuplicate(root, editableMemo)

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
		wireSuggestionPopup(c, cb, frame, fieldBoundsSig, tokens, edits, o.suggestions,
			editableMemo, ownUnavailOrReadOnly, kb.composing)
	}

	return root
}
