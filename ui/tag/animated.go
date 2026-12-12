package tag

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AnimatedItem describes one transferable tag with a stable host-owned ID.
// Items with empty or duplicate IDs are ignored after their first occurrence.
type AnimatedItem struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Tone     Tone
	Color    s.Color
	Disabled bool
}

// AnimatedTagsOptions configures dual-zone transferable tags with soft-focus
// entrance/exit motion and continuous multi-line flex-wrap sibling reflow.
// The host owns both the catalog items and the selected ID slice. When OnChange
// is provided, it receives an independent snapshot of selected IDs after each
// user-initiated transfer or clear.
// Optional *Func fields override their static counterparts reactively when non-nil.
type AnimatedTagsOptions struct {
	// SelectedTitle overrides the Selected zone heading.
	SelectedTitle     string
	SelectedTitleFunc func() string
	// AvailableTitle overrides the Available zone heading.
	AvailableTitle     string
	AvailableTitleFunc func() string
	// SelectedEmpty overrides the placeholder shown when Selected is empty.
	SelectedEmpty     string
	SelectedEmptyFunc func() string
	// AvailableEmpty overrides the placeholder shown when Available is empty.
	AvailableEmpty     string
	AvailableEmptyFunc func() string
	// ClearLabel overrides the optional Clear action button text.
	ClearLabel     string
	ClearLabelFunc func() string
	// ShowClear displays an optional Clear button in the Selected header when
	// one or more tags are selected.
	ShowClear     bool
	ShowClearFunc func() bool
	// OnClear runs when the Clear button is activated. When nil, Clear removes
	// all unlocked selected items from selected and notifies OnChange.
	OnClear func()
	// OnChange receives a cloned snapshot of selected IDs after a transfer or clear.
	OnChange func([]string)
	// Tone selects the default semantic tone for selected tags when an item
	// leaves Tone and Color unset. TagNeutral keeps the neutral face.
	Tone     Tone
	ToneFunc func() Tone
	// Variant selects the surface treatment for selected tags (default Subtle).
	Variant     Variant
	VariantFunc func() Variant
	// Disabled prevents all transfers and clearing.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion snaps transfers and sibling layout immediately, converging
	// with the system ReduceMotion preference.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

type animatedTagsRuntime struct {
	c            *ui.Context
	tokens       ui.Reader[*theme.Tokens]
	probe        *animatedHost
	body         ui.Element
	buttons      map[string]ui.Element
	part         *ui.Memo[*animatedPartition]
	order        *ui.Memo[[]string]
	selected     *ui.Signal[[]string]
	readDisabled func() bool
	readReduced  func() bool
	readShowClr  func() bool
	readTone     func() Tone
	readVariant  func() Variant
	labels       animatedZoneLabels
	opts         AnimatedTagsOptions
}

type animatedZoneLabels struct {
	selTitle   func() string
	availTitle func() string
	selEmpty   func() string
	availEmpty func() string
	clearLabel func() string
}

func resolveAnimatedZoneLabels(c *ui.Context, o AnimatedTagsOptions) animatedZoneLabels {
	readSelTitle, _, _ := readers.Initial(o.SelectedTitle, o.SelectedTitleFunc)
	readAvailTitle, _, _ := readers.Initial(o.AvailableTitle, o.AvailableTitleFunc)
	readSelEmpty, _, _ := readers.Initial(o.SelectedEmpty, o.SelectedEmptyFunc)
	readAvailEmpty, _, _ := readers.Initial(o.AvailableEmpty, o.AvailableEmptyFunc)
	readClearLabel, _, _ := readers.Initial(o.ClearLabel, o.ClearLabelFunc)

	withFallback := func(read func() string, key string) func() string {
		return func() string {
			if txt := read(); txt != "" {
				return txt
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		}
	}
	return animatedZoneLabels{
		selTitle:   withFallback(readSelTitle, "animatedTagsSelected"),
		availTitle: withFallback(readAvailTitle, "animatedTagsAvailable"),
		selEmpty:   withFallback(readSelEmpty, "animatedTagsSelectedEmpty"),
		availEmpty: withFallback(readAvailEmpty, "animatedTagsAvailableEmpty"),
		clearLabel: withFallback(readClearLabel, "animatedTagsClear"),
	}
}

// AnimatedTags renders dual Selected and Available zones where clicking any
// tag transfers it smoothly between zones with soft-focus blur/opacity/offset
// transitions and continuous sibling reflow across multi-line flex wrap.
// Keep selected as a host-owned signal of item IDs; a nil signal renders
// disabled safely without panicking.
func AnimatedTags[V ui.ListValue[AnimatedItem]](selected *ui.Signal[[]string], items V, o AnimatedTagsOptions) ui.Element {
	c := ui.Current()
	readItems := readers.SplitList[AnimatedItem](items).Getter()
	if fn, ok := any(items).(func() []AnimatedItem); ok && fn != nil {
		readItems = ui.NewMemoFunc(fn, slices.Equal).Get
	}
	readOptDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readShowClear, _, _ := readers.InitialBool(o.ShowClear, o.ShowClearFunc)
	readTone, _, _ := readers.Initial(o.Tone, o.ToneFunc)
	readVariant, _, _ := readers.Initial(o.Variant, o.VariantFunc)
	baseReduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	winHidden := c.WindowHidden()

	disabled := ui.NewMemo(func() bool { return selected == nil || readOptDisabled() })
	readSelected := func() []string {
		if selected == nil {
			return nil
		}
		return selected.Get()
	}

	// Keep the host's Disabled binding independent of our own.
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).
			DimDisabled(false).Disabled(disabled)
	})
	probe := newAnimatedHost(root)
	inView := root.InView(ui.InViewOptions{})
	rootSize := root.Size()
	seenInView := false
	inViewMemo := ui.NewMemo(func() bool {
		if inView.Get() {
			seenInView = true
			return true
		}
		if seenInView {
			return false
		}
		sz := rootSize.Get()
		if sz.Width == 0 && sz.Height == 0 {
			return true
		}
		return probe.visible
	})

	effReduced := ui.NewMemo(func() bool {
		return baseReduced.Get() || disabled.Get() || probe.disabled.Get() || winHidden.Get() || !inViewMemo.Get()
	})

	part := ui.NewMemo(func() *animatedPartition {
		p := partitionAnimatedItems(readItems(), readSelected())
		return &p
	})
	order := ui.NewMemoFunc(func() []string {
		return part.Get().order
	}, slices.Equal)

	rt := &animatedTagsRuntime{
		c:       c,
		tokens:  probe.tokens,
		probe:   probe,
		body:    body,
		buttons: make(map[string]ui.Element),

		part:         part,
		order:        order,
		selected:     selected,
		readDisabled: disabled.Get,
		readReduced:  effReduced.Get,
		readShowClr:  readShowClear,
		readTone:     readTone,
		readVariant:  readVariant,
		labels:       resolveAnimatedZoneLabels(c, o),
		opts:         o,
	}

	rt.snapExits()
	body.Children(func() {
		renderAnimatedSelectedHeader(rt)
		renderAnimatedFlow(rt)
	})
	return root
}
