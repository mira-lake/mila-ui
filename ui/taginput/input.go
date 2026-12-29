package taginput

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// State retains the uncommitted draft text for one TagInput instance.
// Its zero value is ready to use; keep one State per mounted instance.
// When Draft is nil at mount time, Input initializes it to an empty signal.
// Update Draft directly from host code to replace or clear uncommitted text.
type State struct {
	// Draft holds the uncommitted text currently in the tag editor.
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

// Options configures free-text tag entry. The host owns validation and
// persistence. Disable the field via native Element.Disabled on the returned
// element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Label sets the visible label and accessible name of the field.
	Label prop.Text
	// Placeholder sets the placeholder shown when the draft is empty.
	Placeholder prop.Text
	// Description sets the helper text shown below the field when no duplicate warning is active.
	Description prop.Text
	// ReadOnly makes the field inspectable without accepting edits or tag removals.
	ReadOnly prop.Bool
	// Invalid marks the field and its focus ring as invalid.
	Invalid prop.Bool
	// Comma confirms a draft ending in an ASCII comma, including pasted text,
	// when local completion is off. Other commas remain literal; this is not a
	// bulk import parser.
	Comma bool
	// OnChange receives an independent full snapshot after an add or removal.
	// Draft edits, rejected duplicates and external assignments do not call it.
	OnChange func([]string)
	// Suggestions enables local completion when non-nil (returning a non-nil
	// empty slice still offers creation; returning nil switches back to
	// free-entry behavior). Nil preserves free-entry TextInputBase mode.
	// Values are matched case-insensitively after trimming; the host retains ownership.
	Suggestions func() []string
}

// Input edits values using Enter and optional trailing comma confirmation.
// In free entry, values are trimmed and deduplicated with strings.EqualFold on
// entry, and empty submissions clear whitespace only. With non-nil Suggestions,
// empty or whitespace-only queries and queries matching a selected tag do
// not automatically highlight a row. Other matches remain available. Enter
// chooses an active row or reports a duplicate, leaving whitespace untouched
// when no row is active. Commas are literal, Up/Down navigate even on an empty
// query, and Escape closes without clearing.
// Duplicates retain the draft for correction. Blur preserves the draft. With an
// empty draft, Left/Backspace (Right in RTL) focuses the last tag; arrows
// navigate tags, Escape returns to editing, Delete/Backspace removes. The host
// may update values and State.Draft directly, including explicit clears.
// While a tag has focus, IME preedit text is not visible in the field.
// Passing a nil state or values renders a disabled read-only field. Returns the
// outer root column.
func Input(state *State, values *ui.Signal[[]string], o Options) ui.Element {
	c := ui.Current()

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

	readOnlyMemo := ui.NewMemo(func() bool {
		return forcedDisabled || prop.ReadBool(o.ReadOnly)
	})
	invalidMemo := ui.NewMemo(func() bool {
		return prop.ReadBool(o.Invalid)
	})
	reduceMotionMemo := motion.Reduced()

	useCombobox := o.Suggestions != nil
	var directory *ui.Memo[[]string]
	if useCombobox {
		directory = ui.NewMemoFunc(o.Suggestions, nil)
	}
	completionMemo := ui.NewMemo(func() bool { return directory != nil && directory.Get() != nil })
	duplicateSig := ui.NewSignal("")

	var root, frame, focusRingBox ui.Element
	var cb *suggestionBox

	root = ui.Column().
		Style(
			s.Width(s.Percent(100)),
			s.MinWidth(0),
			s.Gap(6),
			s.Position(s.Relative),
		)
	overlay.BindAnchorLifecycle(root)

	tokens := paintutil.ObserveTheme(root)
	availability := overlay.TrackAvailability(root, nil, nil)
	disProbe := paintutil.DisabledProbe(root)
	disabledNowSync := func() bool {
		if forcedDisabled || !root.Valid() {
			return true
		}
		if _, _, laidOut := root.WindowToLocal(0, 0); laidOut {
			return paintutil.DisabledNow(root, disProbe)
		}
		return availability.Peek().Disabled
	}
	disabledMemo := ui.NewMemo(func() bool {
		return forcedDisabled || availability.Get().Disabled
	})
	editableMemo := ui.NewMemo(func() bool {
		return !disabledMemo.Get() && !readOnlyMemo.Get() && !availability.Get().Hidden
	})

	kb := &tagKeyboard{
		chips: make(map[tagKey]ui.Element),
		rtl:   mount.WatchRTL(c, root),
		ime:   &imeTracker{},
	}
	edits := &tagEdits{
		values:     values,
		draft:      draftSig,
		duplicate:  duplicateSig,
		completion: completionMemo,
		comma:      o.Comma,
		onChange:   o.OnChange,
		canEdit: func() bool {
			return alive && root.Valid() && !disabledNowSync() && !readOnlyMemo.Peek() && !availability.Peek().Hidden &&
				(kb.input == nil || acceptsText(c, kb.input.Element))
		},
	}

	var labelEl ui.Element
	root.Children(func() {
		ui.Show(func() bool { return prop.ReadText(o.Label) != "" }, func() {
			labelEl = ui.Text(func() string { return prop.ReadText(o.Label) }).Style(
				s.AlignSelf(s.Start),
				paintutil.BodySize(tokens),
				s.FontWeight(500),
			)
			if kb.input != nil && kb.input.Valid() {
				kb.input.LabelledBy(labelEl)
			}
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
		if forcedDisabled {
			frame.Disabled(true)
		}
		if useCombobox {
			overlay.BindAnchorLifecycle(frame)
			// Prime the anchor before the first popup opens.
			_ = frame.InView(ui.InViewOptions{})
		}
		mount.ObserveInput(frame, func(ev ui.InputEvent) {
			if ev.Kind == ui.InputCommand && !kb.ime.chipMarked {
				kb.ime.chipCandidate = noCandidate
			}
		})

		frame.Children(func() {
			// Single-ring focus border painted via an internal child so frame's
			// DrawOver slot remains available.
			focusRingBox = ui.Box().
				Style(paintutil.OverlayStyle).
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
				tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
				if outer, ok := inputframe.OuterFocusRect(frame, focusRingBox, r); ok {
					inputframe.PaintFocusBorder(p, outer, tok, tok.Radius.Control, invalidMemo.Peek())
				}
			})

			mountChips(kb, edits, tokens, readOnlyMemo, editableMemo, reduceMotionMemo)

			// Draft editor wrapped in a non-clobbering InputHub so IME events are
			// observed without overwriting any ObserveInput slot on the input.
			inputHub := overlay.NewInputHub()
			inputHub.Wrap(func() {
				text := draftSig
				if useCombobox {
					text = ui.NewSignal(draftSig.Peek())
				}
				kb.input = ui.TextInputBase(text)
				if useCombobox {
					cb = bindSuggestions(kb.input, draftSig, text)
				}
				mount.StopInputCaretOnCleanup(kb.input)
				if o.ReadOnly != nil {
					kb.input.InputMethod(func() bool { return !readOnlyMemo.Get() })
				}
				// Store *ui.TextInputElement methods before chaining promoted Element calls.
				kb.input.
					Placeholder(func() string { return prop.ReadText(o.Placeholder) }).
					ReadOnly(readOnlyMemo)
				kb.input.
					Label(func() string { return prop.ReadText(o.Label) }).
					DimDisabled(false).
					Invalid(invalidMemo).
					FocusRing(false).
					Style(
						s.MinWidth(0),
						s.Grow(1),
						s.Height(24),
						s.Padding(0, 2),
						paintutil.BodySize(tokens),
					)
				if labelEl.Valid() {
					kb.input.LabelledBy(labelEl)
				}
			}).Style(s.Basis(80), s.MinWidth(0), s.Grow(1), s.Shrink(1))
			kb.bindEditor(inputHub, edits, cb)
		})

		// Apply frame surface/border style after kb.input is mounted so the
		// dynamic binding subscribes to kb.input.Focused() on its first run.
		frame.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			dis := disabledMemo.Get()
			ro := readOnlyMemo.Get()
			attrs := []s.Attr{
				tok.ControlStyle(),
				s.Radius(tok.Radius.Control),
				s.Disabled(s.Background(tok.Surface.Inset)),
			}
			if dis || ro {
				attrs = append(attrs, s.Background(tok.Surface.Inset))
			}
			inv := invalidMemo.Get()
			edFoc := kb.input != nil && kb.input.Valid() && kb.input.Focused() && !dis
			if inv {
				attrs = append(attrs, s.BorderColor(tok.Focus.InvalidRing))
			} else if edFoc {
				attrs = append(attrs, s.BorderColor(tok.Focus.Ring))
			}
			return s.Of(attrs...)
		}))

		// Repaint focus ring when editor focus, invalid state, disabled state, or theme changes.
		readers.WatchUint64(func() uint64 {
			var bits uint64
			if kb.input != nil && kb.input.Valid() && kb.input.Focused() {
				bits |= 1
			}
			if invalidMemo.Get() {
				bits |= 2
			}
			if disabledMemo.Get() {
				bits |= 4
			}
			return bits | (paintutil.TokenStamp(tokens.Get()) << 3)
		}, func(_, _ uint64) {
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
				paintutil.Caption(tokens),
			)
		})
		ui.Show(func() bool { return duplicateSig.Get() == "" && prop.ReadText(o.Description) != "" }, func() {
			ui.Text(func() string { return prop.ReadText(o.Description) }).Style(
				paintutil.Caption(tokens),
			)
		})
	})

	if cb == nil {
		frame.OnClick(func() { kb.focusEditor() })
	} else {
		ownUnavailOrReadOnly := ui.NewMemo(func() bool { return readOnlyMemo.Get() || availability.Get().Hidden })
		wireSuggestionPopup(c, cb, root, frame, tokens, edits, o.Suggestions, directory,
			editableMemo, ownUnavailOrReadOnly, func() bool { return kb.composing() }, &kb.escape)
	}

	return root
}
