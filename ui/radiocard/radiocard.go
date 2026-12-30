package radiocard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes a finite choice. IDs must be nonempty and unique;
// labels may repeat. DisabledReason also disables the option and remains visible.
type Option struct {
	// ID uniquely identifies this choice within the radio group and is stored in selected.
	ID string
	// Label is the primary visible title and accessible name for the card.
	Label string
	// Description provides optional supporting copy beneath Label.
	Description string
	// Meta provides optional short metadata shown alongside the card content.
	Meta string
	// Icon supplies an optional decorative leading SVG glyph.
	Icon *ui.SVG
	// Disabled makes this choice unavailable without changing the current selection.
	Disabled bool
	// DisabledReason explains why the choice is unavailable and also disables the card.
	DisabledReason string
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
// selected ID. Disable the group by chaining Disabled on the returned element
// or an ancestor, and configure reduced motion via theme.WithReducedMotion or
// motion.Adopt.
type Options struct {
	// Label sets the accessible name of the radio group.
	Label prop.Text
	// Layout arranges cards in a wrapping Grid (default) or stacked full-width List.
	Layout Layout
	// MinCardWidth sets the minimum Grid column width in DIPs (defaults to 160 DIP).
	MinCardWidth float32
	// DescriptionSize overrides the supporting description font size in DIPs (defaults to caption size).
	DescriptionSize float32
	// Compact switches to tighter card padding, single-line caption titles, and a 14-DIP radio indicator.
	Compact bool
	// Preview optionally renders noninteractive content above each option's label.
	Preview func(id string)
	// OnChange runs after user input updates the caller-owned selected ID.
	OnChange func(id string)
}

// RadioCards selects one original ID using native radio group roving-tab and
// arrow-key behavior, including dynamically loaded, appended, reordered, or
// removed options. Pass a writable *ui.Signal[T] to allow user selection; a nil
// signal renders an unavailable, disabled display. Unknown, removed, or newly
// disabled values are preserved until the host or an explicit user choice
// changes them. Rendering never selects a default.
func RadioCards[T ~string, V ui.ListValue[Option]](selected *ui.Signal[T], options V, o Options) ui.Element {
	return mountCards(bindSelection(selected), readers.SplitList[Option](options), o)
}

type selection struct {
	read   func() string
	input  func(string, ui.Reader[bool]) ui.Element
	choose func(string, ui.Element)
	peek   func() string
	nilSig bool
}

func bindSelection[T ~string](selected *ui.Signal[T]) selection {
	if selected == nil {
		return selection{
			nilSig: true,
			input: func(id string, blocked ui.Reader[bool]) ui.Element {
				return choiceinput.Radio[T](nil, T(id), blocked)
			},
		}
	}
	return selection{
		read: func() string { return string(selected.Get()) },
		peek: func() string { return string(selected.Peek()) },
		input: func(id string, blocked ui.Reader[bool]) ui.Element {
			return choiceinput.Radio(selected, T(id), blocked)
		},
		choose: func(id string, el ui.Element) {
			if selected.Peek() != T(id) {
				selected.Set(T(id))
				el.SetChanged()
			}
		},
	}
}

func mountCards(selected selection, list readers.List[Option], o Options) ui.Element {
	reduced := motion.Reduced()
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
		LabelFunc:       o.Label,
		Grid:            o.Layout != List,
		List:            o.Layout == List,
		MinWidth:        o.MinCardWidth,
		Radio:           true,
		Compact:         o.Compact,
		DescriptionSize: o.DescriptionSize,
		Choose:          selected.choose,
	}
	mapOption := cardOption
	if selected.nilSig {
		mapOption = cardOptionDisabled
	}
	choiceface.MountCards(group, g, list, mapOption, func(item *choiceface.Card) {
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
			card := selected.input(id, blocked)
			if selected.choose != nil {
				mount.BindFocusedClick(card, func() bool { return !blocked.Peek() }, func() { selected.choose(id, card) })
			}
			return card
		})
		progress := func() float32 {
			if chosenReader.Get() {
				return 1
			}
			return 0
		}
		item.Configure(card, progress)
		if selected.nilSig {
			card.TabStop(false)
		}
		if o.OnChange != nil && selected.peek != nil {
			onChange := o.OnChange
			card.OnChange(func() {
				onChange(selected.peek())
			})
		}

		card.Children(func() {
			if chosenMemo != nil {
				ui.Show(chosenMemo, func() {
					radioCardSelectionRing(tokens, matchTrans, reduced, item)
				})
			}

			if o.Preview != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).AccessHidden(true).Children(func() {
					o.Preview(id)
				})
			}

			item.Content(progress, func() {
				radioCardIndicator(tokens, chosenReader, item, reduced, dotTrans, o.Compact)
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

func cardOptionDisabled(o Option) choiceface.CardOption {
	opt := cardOption(o)
	opt.Disabled = true
	return opt
}

// A nonzero-sized local identity scopes the shared ring to one radio group,
// even when two groups bind the same caller-owned signal.
type radioCardMotionOwner struct{ marker byte }
type radioCardRingMatch struct{ owner *radioCardMotionOwner }

var radioCardSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: .10}}

func radioCardSelectionRing(tokens ui.Reader[*theme.Tokens], matchTrans *ui.Transition, reduced ui.Reader[bool], item *choiceface.Card) {
	// Absolute children fill the padding box; include the card's one-DIP
	// border so the settled ring exactly replaces its static edge.
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(-1), s.Right(-1), s.Bottom(-1), s.Left(-1),
		s.BorderWidth(1),
		s.ZIndex(1),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			suppressed := reduced.Get() || item.MotionDisabled()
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

func radioCardIndicator(tokens ui.Reader[*theme.Tokens], chosen ui.Reader[bool], item *choiceface.Card, reduced ui.Reader[bool], dotTrans *ui.Transition, compact bool) {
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
				suppressed := reduced.Get() || item.MotionDisabled()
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
