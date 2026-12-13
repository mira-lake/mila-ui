package radiocard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes a finite choice. IDs must be nonempty and unique;
// labels may repeat. DisabledReason also disables the option and remains visible.
type Option struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Disabled                     bool
	DisabledReason               string
}

// Layout controls the arrangement, without changing radio semantics.
type Layout uint8

const (
	// Grid wraps cards within their actual parent width.
	Grid Layout = iota
	// List stacks full-width options with metadata after their text.
	List
)

// Options configures a single native radio group. Preview is optional
// noninteractive content above each option's label; do not nest controls in it.
// MinCardWidth defaults to 160 DIP; narrow parents can shrink to one column.
// DescriptionSize sets the supporting text size in DIP and defaults to the
// caption size. Compact switches to tighter 8-DIP group and card rhythm, 10×12
// card padding, single-line caption titles, and a vertically centered 14-DIP
// radio indicator. OnChange runs after native input updates the caller-owned
// selected ID.
type Options struct {
	Label            string
	LabelFunc        func() string
	Layout           Layout
	MinCardWidth     float32
	DescriptionSize  float32
	Compact          bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Preview          func(id string)
	OnChange         func(id string)
}

// RadioCards selects one original ID using native radio group roving-tab and
// arrow-key behavior, including dynamically loaded, appended, reordered, or
// removed options. Pass a writable *ui.Signal[T] to allow user selection, or a
// read-only ui.Reader[T] (or nil) for a read-only display. Unknown, removed, or
// newly disabled values are preserved until the host or an explicit user choice
// changes them. Rendering never selects a default.
func RadioCards[T ~string, V ui.ListValue[Option]](selected ui.Reader[T], options V, o Options) ui.Element {
	return mountCards(bindSelection(selected), readers.ListOf[Option](options), o)
}

type selection struct {
	read   func() string
	input  func(string, ui.Reader[bool]) ui.Element
	choose func(string, ui.Element)
	peek   func() string
}

func bindSelection[T ~string](selected ui.Reader[T]) selection {
	b := selection{input: func(id string, blocked ui.Reader[bool]) ui.Element {
		return choiceinput.Radio(selected, T(id), blocked)
	}}
	if !readers.IsNil(selected) {
		b.read = func() string { return string(selected.Get()) }
	}
	if sig, _ := selected.(*ui.Signal[T]); sig != nil {
		b.peek = func() string { return string(sig.Peek()) }
		b.choose = func(id string, el ui.Element) {
			if sig.Peek() != T(id) {
				sig.Set(T(id))
				el.SetChanged()
			}
		}
	}
	return b
}

func mountCards(selected selection, list readers.List[Option], o Options) ui.Element {
	reduced := mount.ForceReduced(o.ReduceMotion, o.ReduceMotionFunc)
	owner := &radioCardMotionOwner{}
	matchTrans := &ui.Transition{
		Match:     radioCardRingMatch{owner: owner},
		Animation: radioCardSpring,
	}
	dotTrans := &ui.Transition{
		Animation: radioCardSpring,
		Pose:      true,
		Opacity:   true,
	}

	// FocusGroup keeps a single Tab stop even when the group starts empty.
	group := ui.Column().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal | ui.Vertical)
	g := &choiceface.CardGroup{
		Label: o.Label, LabelFunc: o.LabelFunc, Disabled: o.Disabled, DisabledFunc: o.DisabledFunc,
		Grid: o.Layout == Grid, List: o.Layout == List, MinWidth: o.MinCardWidth,
		Radio: true, Compact: o.Compact, DescriptionSize: o.DescriptionSize,
	}
	g.Choose = selected.choose
	choiceface.MountCards(group, g, list, cardOption, func(item *choiceface.Card) {
		id := item.ID
		tokens := g.Tokens
		var chosenMemo *ui.Memo[bool]
		var chosenReader ui.Reader[bool]
		if selected.read != nil {
			chosenMemo = ui.NewMemo(func() bool { return selected.read() == id })
			chosenReader = chosenMemo
		} else {
			chosenReader = choiceinput.Static(false)
		}

		card := item.Input(func(blocked ui.Reader[bool]) ui.Element {
			return selected.input(id, blocked)
		})
		progress := func() float32 {
			if chosenReader.Get() {
				return 1
			}
			return 0
		}
		item.Configure(card, progress)
		if o.OnChange != nil && selected.peek != nil {
			onChange := o.OnChange
			card.OnChange(func() {
				onChange(selected.peek())
			})
		}

		card.Children(func() {
			if chosenMemo != nil {
				ui.Show(chosenMemo, func() {
					radioCardSelectionRing(tokens, matchTrans, reduced, item.Disabled)
				})
			}

			if o.Preview != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).AccessHidden(true).Children(func() {
					o.Preview(id)
				})
			}

			item.Content(progress, func() {
				radioCardIndicator(tokens, chosenReader, item.Disabled, reduced, dotTrans, o.Compact)
			})
		})
	})

	return group
}

func cardOption(o Option) choiceface.CardOption {
	return choiceface.CardOption{
		ID: o.ID, Label: o.Label, Description: o.Description, Meta: o.Meta, Icon: o.Icon,
		Disabled: o.Disabled, DisabledReason: o.DisabledReason,
	}
}

// A nonzero-sized local identity scopes the shared ring to one radio group,
// even when two groups bind the same caller-owned signal.
type radioCardMotionOwner struct{ marker byte }
type radioCardRingMatch struct{ owner *radioCardMotionOwner }

var radioCardSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: .10}}

func radioCardSelectionRing(tokens ui.Reader[*theme.Tokens], matchTrans *ui.Transition, reduced, disabled ui.Reader[bool]) {
	// Absolute children fill the padding box; include the card's one-DIP
	// border so the settled ring exactly replaces its static edge.
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(-1), s.Right(-1), s.Bottom(-1), s.Left(-1),
		s.BorderWidth(1),
		s.ZIndex(1),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			suppressed := reduced.Get() || disabled.Get()
			attrs := [4]s.Attr{
				s.Radius(tok.Radius.Card),
				s.BorderColor(tok.Selection.Border),
				s.Disabled(s.BorderColor(tok.Disabled.Border)),
			}
			n := 3
			if !suppressed {
				attrs[n] = ui.Animate(matchTrans)
				n++
			}
			return s.Of(attrs[:n]...)
		}),
	).PassThrough(true).IgnoreInput(true).AccessHidden(true)
}

func radioCardIndicator(tokens ui.Reader[*theme.Tokens], chosen, disabled, reduced ui.Reader[bool], dotTrans *ui.Transition, compact bool) {
	outerSize, dotSize := float32(16), float32(8)
	if compact {
		outerSize, dotSize = 14, 6
	}
	outerAttrs := []s.Attr{
		s.Width(outerSize),
		s.Height(outerSize),
		s.NoShrink(true),
		s.Radius(theme.RadiusPill),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			on := chosen.Get()
			edge := tok.Border.Control
			disEdge := tok.Disabled.Border
			if on {
				edge = tok.Selection.Mark
				disEdge = tok.Disabled.Icon
			}
			return s.Of(s.BorderColor(edge), s.Disabled(s.BorderColor(disEdge)))
		}),
	}
	if compact {
		outerAttrs = append(outerAttrs, s.AlignSelf(s.Center))
	} else {
		outerAttrs = append(outerAttrs, s.MarginTop(2), s.AlignSelf(s.Start))
	}

	ui.Box().Style(outerAttrs...).Children(func() {
		ui.Box().Style(
			s.Width(dotSize),
			s.Height(dotSize),
			s.Radius(theme.RadiusPill),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				on := chosen.Get()
				suppressed := reduced.Get() || disabled.Get()
				scale := float32(0.001)
				op := float32(0)
				if on {
					scale = 1
					op = 1
				}
				attrs := [5]s.Attr{
					s.Background(tok.Selection.Mark),
					s.Disabled(s.Background(tok.Disabled.Icon)),
					s.Pose(s.Transform{Scale: scale}),
					s.Opacity(op),
				}
				n := 4
				if !suppressed {
					attrs[n] = ui.Animate(dotTrans)
					n++
				}
				return s.Of(attrs[:n]...)
			}),
		)
	})
}
