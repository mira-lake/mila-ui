package checkboxcard

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes one independent choice. IDs must be nonempty and unique
// among siblings. Labels may repeat. Checked points to the host's persistent
// reactive value (*ui.Signal[bool] for user edits, or a read-only ui.Reader[bool]
// rendered as a live-synced disabled, non-tabbable choice); nil displays an
// unchecked, unavailable choice. DisabledReason also disables the option and
// remains visible.
type Option struct {
	// ID uniquely identifies this choice among siblings and is passed to OnChange.
	ID string
	// Label is the primary visible title and accessible name for the card.
	Label string
	// Description provides optional supporting text beneath Label.
	Description string
	// Meta provides optional short metadata shown alongside the card content.
	Meta string
	// Icon supplies an optional decorative leading SVG glyph.
	Icon *ui.SVG
	// Checked binds the caller-owned boolean state (*ui.Signal[bool] for edits, or a read-only ui.Reader[bool]).
	Checked ui.Reader[bool]
	// Disabled makes this card unavailable without mutating Checked.
	Disabled bool
	// DisabledReason explains why the card is unavailable and also disables the card.
	DisabledReason string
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
// Disable the group by chaining Disabled on the returned element or an ancestor,
// and configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Label sets the accessible group name announced for the checkbox cards.
	Label prop.Text
	// Layout arranges cards in a wrapping Grid (default) or stacked full-width List.
	Layout Layout
	// MinCardWidth sets the minimum Grid column width in DIPs (defaults to 160 DIP).
	MinCardWidth float32
	// OnChange runs once per user edit with the item ID and updated checked state.
	OnChange func(id string, checked bool)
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
	reduced := motion.Reduced()
	group := ui.Column().Role(ui.RoleGroup)
	g := &choiceface.CardGroup{
		LabelFunc: o.Label,
		Grid:      o.Layout == Grid,
		List:      o.Layout == List,
		MinWidth:  o.MinCardWidth,
	}
	choiceface.MountCards(group, g, options,
		func(opt Option) choiceface.CardOption { return choiceface.CardOption(opt) },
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
	var reject func() bool
	card := item.Input(func(blocked ui.Reader[bool]) ui.Element {
		if !writable {
			return choiceinput.Checkbox(checked, blocked)
		}
		return choiceinput.Checkbox(checked, readers.Pair[bool]{
			Read:   blocked.Get,
			Sample: func() bool { return reject != nil && reject() || blocked.Peek() },
		})
	})
	if !writable {
		card.TabStop(false)
	} else {
		reject = guardCardRelease(card)
		if onChange != nil {
			card.OnChange(func() { onChange(item.ID, checked.Peek()) })
		}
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
					boxFill, boxInk := tok.Selection.ControlFill, tok.Selection.ControlInk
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
					} else if tok.Shadow.Subtle.Color.A != 0 {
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
	})
	paintutil.HoverLayer(card, -1, hovered.Set, nil)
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

	const (
		flagChecked = 1 << iota
		flagDisabled
		flagReduced
		flagHidden
		flagActive
		flagInView
	)
	motionInit := false
	readers.WatchInt(func() int {
		bits := 0
		if readChecked() {
			bits |= flagChecked
		}
		if disabled.Get() {
			bits |= flagDisabled
		}
		if reduced.Get() {
			bits |= flagReduced
		}
		if hidden.Get() {
			bits |= flagHidden
		}
		if active.Get() {
			bits |= flagActive
		}
		if inView.Get() {
			bits |= flagInView
		}
		return bits
	}, func(next, _ int) {
		target := float32(0)
		if next&flagChecked != 0 {
			target = 1
		}
		snap := next&(flagReduced|flagDisabled|flagHidden) != 0 || next&flagActive == 0 || next&flagInView == 0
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

// OnPointer would make tall cards claim vertical drags from their scroller.
// Observe the native checkbox passively so only a matching release can edit.
func guardCardRelease(card ui.Element) func() bool {
	c := ui.Current()
	var primary, blocked bool
	mount.ObserveInput(card, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			primary, blocked = ev.Button == 0, false
		case ui.InputPointerUp:
			blocked = !primary || ev.Button != 0 || ev.Canceled
			primary = false
			if blocked {
				c.Post(func() { blocked = false })
			}
		case ui.InputKeyDown, ui.InputKeyUp:
			blocked = false
		}
	})
	card.OnFocus(func(in bool) {
		if !in {
			primary = false
		}
	})
	return func() bool { return blocked }
}
