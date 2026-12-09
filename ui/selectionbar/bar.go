package selectionbar

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"

	"github.com/mira-lake/mila-ui/ui/theme"
)

// Action is one bulk action supplied by the host. ID is the stable identity
// used for layout state and must be unique among the bar's actions; Label is
// presentation and may be translated. Nil OnClick renders the action disabled.
// The host owns execution, availability and any confirmation workflow.
type Action struct {
	ID          string
	Label       string
	Icon        *ui.SVG
	Destructive bool
	Disabled    bool
	Busy        bool
	OnClick     func()
}

// Options configures one selection bar from host-owned facts. Count must be
// the current selection size; Total is the number of selectable objects and is
// used only to reserve the count slot so action positions stay fixed. Noun and
// NounPlural name the selected objects for the visible and announced count;
// empty values use localized "item"/"items". OnClear only reports the intent to
// clear and must reset the host's selection. Floating selects the raised
// bounded-container appearance; placement remains with the caller. ReturnFocus,
// when set, receives focus if the keyboard focus is still inside the bar when
// the host clears the selection, including after asynchronous actions.
// ReduceMotion removes surface travel and digit rolling while keeping fades.
type Options struct {
	Count        int
	Total        int
	Actions      []Action
	Noun         string
	NounPlural   string
	OnClear      func()
	Floating     bool
	ReturnFocus  *ui.Handle
	ReduceMotion bool
}

const (
	barMinHeight         float32 = 40
	enterDuration                = theme.DurationSlow
	reducedEnterDuration         = 160 * time.Millisecond
	exitDuration                 = 140 * time.Millisecond
	reducedExitDuration          = theme.DurationFast
	countSlotMinDigits           = 2
	nounSlotMaxWidth             = float32(160)
	actionMaxWidth               = float32(200)
)

type barState struct {
	shown     bool
	entering  bool
	exiting   bool
	exitAt    time.Time
	last      Options
	lastCount int
	announced bool
	countDown bool
}

// Bar renders the selection bar for the current host facts. Call it every pass
// of the view that owns the selection, even while Count is zero: the returned
// element is a zero-height placement slot that lets an exit finish and keeps
// the next entrance state local to this instance. Key the original collection
// or bar before calling. Count, actions and callbacks remain host-owned.
func Bar(c *ui.Context, o Options) ui.Element {
	if o.Count < 0 {
		o.Count = 0
	}
	// The wrapper is the retained identity for this bar. It stays content-sized
	// so a floating host can centre it inside its own bounded container.
	root := ui.Row(c).Shrink(0).MinHeight(0).MaxWidthPercent(100).MinWidth(0)
	st := ui.Local(root, "selectionbar", func() barState { return barState{} })
	if st == nil {
		return root
	}
	focus := handlepool.Local(c, root, "focus-handle")
	root.Bind(focus)

	now := c.Now()
	draw := o
	switch {
	case o.Count > 0:
		if !st.shown {
			st.shown, st.entering = true, true
			st.lastCount, st.announced = 0, false
		}
		st.exiting = false
		if !st.announced || o.Count != st.lastCount {
			st.countDown = st.announced && o.Count < st.lastCount
			c.Announce(countSentence(c, o, o.Count))
		}
		st.announced = true
		st.lastCount = o.Count
		st.last = cloneOptions(o, st.last.Actions)
	case st.shown:
		if !st.exiting {
			// Read committed focus before disabling the disappearing children.
			// This also handles delayed actions and external count changes,
			// without pulling focus back after the person moved elsewhere.
			if o.ReturnFocus != nil && focus.FocusWithin(c) {
				o.ReturnFocus.Focus(c)
			}
			st.exiting = true
			st.exitAt = now.Add(exitAnimationDuration(c, o))
			st.announced = false
		}
		remaining := st.exitAt.Sub(now)
		if remaining <= 0 {
			st.shown, st.entering, st.exiting = false, false, false
			clear(st.last.Actions)
			st.lastCount, st.last = 0, Options{}
			return root
		}
		// A pending native wake-up is re-armed with the remaining time on
		// every build, as MyGo owns no persistent timer for a view.
		c.After(remaining)
		// Keep the last visible facts while the bar leaves; the selection is
		// already empty and the bar must not claim otherwise during its exit.
		draw = st.last
		draw.ReduceMotion = o.ReduceMotion
	default:
		return root
	}

	root.Children(func() {
		buildBar(c, root, st, draw, st.countDown)
	})
	return root
}

func buildBar(c *ui.Context, root ui.Element, st *barState, o Options, down bool) {
	tok := theme.TokensOf(c)
	bar := ui.Row(c).MinHeight(barMinHeight).Shrink(0).MaxWidthPercent(100).MinWidth(0).
		Padding(6, 8).Gap(theme.SpaceInline).AlignItems(ui.Center).Wrap().
		Role(ui.RoleToolbar).
		Label(i18n.Text(c, "selectionBarLabel", nil)).
		Description(countSentence(c, o, o.Count))
	if o.Floating {
		// Reuse the shared floating material and shadow. The caller still owns
		// the bounded container and the bar's position inside it.
		tok.ApplyFloating(bar)
	} else {
		bar.Background(tok.Surface.Base).Radius(tok.Radius.Control).Border(1, tok.Border.Base)
	}
	if st.exiting {
		// The bar stays in layout while it fades so the surrounding content does
		// not jump under a half-visible surface. It is neither focusable nor
		// clickable during that frame interval and is removed when the fade ends.
		bar.Disabled(true).DimDisabled(false).AccessHidden(true)
	}
	bar.Children(func() {
		countBlock(c, o, down)
		for i, a := range o.Actions {
			actionButton(c, o, i, a)
		}
		clearButton(c, o)
	})

	travel, fade := ui.Pose{}, ui.Pose{}
	still := reduced(c, o)
	travelAnim := ui.Animation{Spring: ui.SpringOptions{Duration: enterDuration, Bounce: .14}}
	fadeAnim := travelAnim
	if still {
		fadeAnim = ui.Animation{Duration: reducedEnterDuration, Ease: ui.EaseOut, NonMotion: true}
	}
	switch {
	case st.exiting:
		travel = ui.Pose{Y: 6, Scale: .985}
		fade.Fade = 1
		travelAnim = ui.Animation{Duration: exitAnimationDuration(c, o), Ease: ui.EaseOut}
		fadeAnim = travelAnim
	case st.entering:
		travel = ui.Pose{Y: 8, Scale: .96}
		fade.Fade = 1
		st.entering = false
		// Seed the poses before animating to rest on the next build.
		c.Invalidate()
	}
	// Dropping the wrapper's spatial pose settles it immediately. The bar
	// retains its own fade channel and native focus identity.
	if !still {
		root.AnimatePose(travel, travelAnim)
	}
	bar.AnimatePose(fade, fadeAnim)
}

func countBlock(c *ui.Context, o Options, down bool) {
	tok := theme.TokensOf(c)
	block := ui.Row(c).Shrink(1).MinWidth(0).MaxWidthPercent(100).AlignItems(ui.Center).Gap(theme.SpaceMicro).
		PaddingEnd(10).BorderColor(tok.Border.Base).BorderEndWidth(1)
	block.Children(func() {
		c.Key("count")
		// Explicit instance reduction must match the native preference for
		// content as well as the enclosing surface pose.
		numeric := ui.ContentTransition{Numeric: !reduced(c, o), Down: down}
		ui.Text(c, strconv.Itoa(o.Count)).
			Width(countSlotWidth(c, o)).Shrink(0).
			TextAlign(ui.End).
			FontSize(tok.Typography.Body).FontWeight(600).FontFeatures("tnum").
			SingleLine().
			ContentTransition(numeric)
		c.Key("noun")
		ui.Text(c, nounFor(c, o, o.Count)).
			Width(nounSlotWidth(c, o)).MinWidth(0).Shrink(1).
			FontSize(tok.Typography.Body).FontWeight(500).TextColor(tok.Text.Muted).
			SingleLine().Ellipsis("…").
			ContentTransition(ui.ContentTransition{})
	})
}

func countSlotWidth(c *ui.Context, o Options) float32 {
	tok := theme.TokensOf(c)
	n := max(o.Total, o.Count)
	digits := len(strconv.Itoa(n))
	if digits < countSlotMinDigits {
		digits = countSlotMinDigits
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text: strings.Repeat("0", digits), Font: tok.Typography.UIFont,
		Size: tok.Typography.Body, Weight: 600, Features: "tnum",
	})
	return w + 2
}

func nounSlotWidth(c *ui.Context, o Options) float32 {
	tok := theme.TokensOf(c)
	measure := func(text string) float32 {
		w, _ := c.MeasureText(0, ui.Span{
			Text: text, Font: tok.Typography.UIFont, Size: tok.Typography.Body, Weight: 500,
		})
		return w
	}
	w := max(measure(nounFor(c, o, 1)), measure(nounFor(c, o, 2)))
	return min(w+1, nounSlotMaxWidth)
}

func nounFor(c *ui.Context, o Options, count int) string {
	if count == 1 {
		if o.Noun != "" {
			return o.Noun
		}
		return i18n.Text(c, "selectionBarItem", nil)
	}
	if o.NounPlural != "" {
		return o.NounPlural
	}
	if o.Noun != "" {
		return o.Noun
	}
	return i18n.Text(c, "selectionBarItems", nil)
}

func countSentence(c *ui.Context, o Options, count int) string {
	return i18n.Text(c, "selectionBarAnnounce", map[string]any{
		"count": count,
		"noun":  nounFor(c, o, count),
	})
}

func exitAnimationDuration(c *ui.Context, o Options) time.Duration {
	if reduced(c, o) {
		return reducedExitDuration
	}
	return exitDuration
}

func reduced(c *ui.Context, o Options) bool {
	return motion.Reduced(c, o.ReduceMotion)
}

func cloneOptions(o Options, dst []Action) Options {
	prevLen := len(dst)
	if len(o.Actions) == 0 {
		clear(dst)
		o.Actions = dst[:0]
		return o
	}
	if cap(dst) >= len(o.Actions) {
		dst = dst[:len(o.Actions)]
		copy(dst, o.Actions)
		if prevLen > len(dst) {
			clear(dst[len(dst):prevLen])
		}
		o.Actions = dst
		return o
	}
	clear(dst)
	o.Actions = append([]Action(nil), o.Actions...)
	return o
}
