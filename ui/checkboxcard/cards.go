package checkboxcard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes one independent choice. IDs must be nonempty and unique
// among siblings. Labels may repeat. Checked points to the host's persistent
// reactive value (*ui.Signal[bool] for user edits, or a read-only ui.Reader[bool]
// rendered as a live-synced disabled, non-tabbable choice); nil displays an
// unchecked, unavailable choice. DisabledReason also disables the option and
// remains visible.
type Option struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Checked                      ui.Reader[bool]
	Disabled                     bool
	DisabledReason               string
}

// Layout controls arrangement without changing checkbox semantics.
type Layout uint8

const (
	// Grid wraps flexible cards within their actual parent width.
	Grid Layout = iota
	// List stacks full-width cards with metadata after their text.
	List
)

// Options configures a named group of independent checkbox cards.
// MinCardWidth defaults to 160 DIPs; narrow parents shrink to one column.
// OnChange receives the original item ID and updated value once per native edit.
// Rendering, external value updates, and changes to availability do not emit it.
type Options struct {
	Label            string
	LabelFunc        func() string
	Layout           Layout
	MinCardWidth     float32
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnChange         func(id string, checked bool)
}

var cardFaceAnim = ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}

// CheckboxCards edits zero or more caller-owned values through native checkbox
// controls. Retain each item's original ID and bool signal storage across
// reorder, translation, and availability changes. Rendering never initializes,
// clears, or normalizes host values. Every enabled card is a Tab stop; Space
// or a click anywhere on the card toggles only that card. Observe
// Options.OnChange instead of the returned layout element's Changed notice.
func CheckboxCards[V ui.ListValue[Option]](options V, o Options) ui.Element {
	return mountCards(readers.ListOf[Option](options), o)
}

func mountCards(options readers.List[Option], o Options) ui.Element {
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)
	group := ui.Column().Role(ui.RoleGroup)
	g := &choiceface.CardGroup{
		Label: o.Label, LabelFunc: o.LabelFunc,
		Disabled: o.Disabled && o.DisabledFunc == nil, DisabledFunc: o.DisabledFunc,
		Grid: o.Layout == Grid, List: o.Layout == List, MinWidth: o.MinCardWidth,
	}
	choiceface.MountCards(group, g, options,
		func(o Option) choiceface.CardOption { return choiceface.CardOption(o) },
		func(item *choiceface.Card) {
			mountCard(g, item, reduced, o.OnChange)
		})
	return group
}

func mountCard(g *choiceface.CardGroup, item *choiceface.Card, reduced ui.Reader[bool], onChange func(string, bool)) {
	readChecked := func() bool { return readers.Flag(item.Read().Checked) }
	tokens := g.Tokens
	var checked ui.Reader[bool]
	readers.Untrack(func() { checked = item.Read().Checked })
	writable := readers.Writable(checked)
	if !writable {
		// Read-only rows keep their native element as the reader changes.
		checked = readers.Func[bool](readChecked)
	}
	card := item.Input(func(blocked ui.Reader[bool]) ui.Element {
		return choiceinput.Checkbox(checked, blocked)
	})
	if !writable {
		card.TabStop(false)
	} else if onChange != nil {
		card.OnChange(func() { onChange(item.ID, checked.Peek()) })
	}

	hovered := ui.NewSignal(false).OwnedWrite()
	pressed := ui.NewSignal(false).OwnedWrite()
	card.OnPress(pressed.Set)
	progress := selectionProgress(card, readChecked, item.Disabled, reduced)
	item.Configure(card, progress.Get)
	stateReader := readers.Func[ui.CheckState](func() ui.CheckState {
		if readChecked() {
			return ui.CheckOn
		}
		return ui.CheckOff
	})
	card.Children(func() {
		item.Content(progress.Get, func() {
			// The mark is decoration inside the one native input. It
			// never becomes a second checkbox or another click target.
			choiceface.CheckboxBox(card, choiceface.CheckboxBoxOptions{
				Size:               18,
				RadiusFunc:         func() float32 { return tokens.Get().Radius.Small },
				StateReader:        stateReader,
				PressedReader:      pressed,
				HoveredReader:      hovered,
				DisabledReader:     item.Disabled,
				ReduceMotionReader: reduced,
				Colors: func(dis bool) choiceface.CheckboxColors {
					tok := tokens.Get()
					boxFill, boxInk := tok.CheckFill()
					uncheckedFill := tok.Surface.Canvas
					checkedFill := boxFill
					uncheckedEdge, checkedEdge := tok.Border.Control, tok.Selection.Border
					hoverEdge := tok.Border.Strong
					pressGlow, uncheckedPressGlow := s.Transparent, s.Transparent
					if dis {
						uncheckedFill = tok.Disabled.Surface
						checkedFill = tok.Disabled.Icon
						boxInk = tok.Surface.Canvas
						uncheckedEdge = tok.Disabled.Border
						checkedEdge = tok.Disabled.Border
						hoverEdge = tok.Disabled.Border
					} else if !tok.Traits.SuppressShadows {
						pressGlow = checkedFill
						uncheckedPressGlow = tok.Border.Strong
					}
					return choiceface.CheckboxColors{
						UncheckedFill:      uncheckedFill,
						UncheckedBorder:    uncheckedEdge,
						HoverBorder:        hoverEdge,
						CheckedFill:        checkedFill,
						CheckedBorder:      checkedEdge,
						MarkInk:            boxInk,
						PressGlow:          pressGlow,
						UncheckedPressGlow: uncheckedPressGlow,
					}
				},
			}).Style(s.MarginTop(2), s.AlignSelf(s.Start))
		})

		// Non-clobbering hover sensor covering card bounds including 1px border.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(-1), s.Right(-1), s.Bottom(-1), s.Left(-1),
		).AccessHidden(true).OnHover(hovered.Set)
	})
}

func selectionProgress(card ui.Element, readChecked func() bool, disabled, reduced ui.Reader[bool]) *ui.Animated {
	c := ui.Current()
	hidden, active := c.WindowHidden(), c.WindowActive()
	inView := card.InView(ui.InViewOptions{})
	initProgress := float32(0)
	if ui.Untrack(readChecked) {
		initProgress = 1
	}
	progressAnim := ui.NewAnimated(initProgress, cardFaceAnim)

	type cardMotionEnv struct {
		checked  bool
		disabled bool
		reduced  bool
		hidden   bool
		active   bool
		inView   bool
	}
	motionInit := false
	readers.WatchSnapshot(func() cardMotionEnv {
		return cardMotionEnv{
			checked:  readChecked(),
			disabled: disabled.Get(),
			reduced:  reduced.Get(),
			hidden:   hidden.Get(),
			active:   active.Get(),
			inView:   inView.Get(),
		}
	}, func(next, _ cardMotionEnv) {
		target := float32(0)
		if next.checked {
			target = 1
		}
		snap := next.reduced || next.disabled || next.hidden || !next.active || !next.inView
		if !motionInit || snap {
			motionInit = true
			paintutil.Snap(progressAnim, target)
			return
		}
		if progressAnim.Target() != target || progressAnim.Peek() != target {
			progressAnim.Animate(target, cardFaceAnim)
		}
	})

	return progressAnim
}
