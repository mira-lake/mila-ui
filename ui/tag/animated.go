package tag

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// AnimatedItem describes one transferable tag with a stable host-owned ID.
// Items with empty or duplicate IDs are ignored after their first occurrence.
type AnimatedItem struct {
	ID       string
	Label    string
	Icon     *ui.SVG
	Tone     Tone
	Color    ui.Color
	Disabled bool
}

// AnimatedTagsOptions configures dual-zone transferable tags with soft-focus
// entrance/exit motion and continuous multi-line flex-wrap sibling reflow.
// The host owns both the catalog items and the selected ID slice. When OnChange
// is provided, it receives an independent snapshot of selected IDs after each
// user-initiated transfer or clear.
type AnimatedTagsOptions struct {
	// SelectedTitle overrides the Selected zone heading.
	SelectedTitle string
	// AvailableTitle overrides the Available zone heading.
	AvailableTitle string
	// SelectedEmpty overrides the placeholder shown when Selected is empty.
	SelectedEmpty string
	// AvailableEmpty overrides the placeholder shown when Available is empty.
	AvailableEmpty string
	// ClearLabel overrides the optional Clear action button text.
	ClearLabel string
	// ShowClear displays an optional Clear button in the Selected header when
	// one or more tags are selected.
	ShowClear bool
	// OnClear runs when the Clear button is activated. When nil, Clear removes
	// all unlocked selected items from *selected and notifies OnChange.
	OnClear func()
	// OnChange receives a cloned snapshot of selected IDs after a transfer or clear.
	OnChange func([]string)
	// Tone selects the default semantic tone for selected tags when an item
	// leaves Tone and Color unset. TagNeutral uses the active selection role.
	Tone Tone
	// Variant selects the surface treatment for selected tags (default TagSubtle).
	Variant Variant
	// Disabled prevents all transfers and clearing.
	Disabled bool
	// ReduceMotion snaps transfers and sibling layout immediately, converging
	// with the system ReduceMotion preference.
	ReduceMotion bool
}

// AnimatedTags renders dual Selected and Available zones where clicking any
// tag transfers it smoothly between zones with soft-focus blur/opacity/offset
// transitions and continuous sibling reflow across multi-line flex wrap.
// Keep selected as a host-owned slice of item IDs; a nil pointer renders
// disabled safely. Set c.Key before construction when rendering multiple instances.
func AnimatedTags(c *ui.Context, selected *[]string, items []AnimatedItem, o AnimatedTagsOptions) ui.Element {
	tok := theme.TokensOf(c)
	disabled := o.Disabled || selected == nil
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceGroup).Disabled(disabled).DimDisabled(false)
	disabled = root.IsDisabled()
	if selected == nil {
		empty := []string(nil)
		selected = &empty
	}

	part := partitionAnimatedItems(items, *selected)

	st := ui.Local(root, animatedTagsStateKey{}, func() animatedTagsState {
		return animatedTagsState{
			selected:  make(map[string]*ui.Handle),
			available: make(map[string]*ui.Handle),
		}
	})
	pool := handlepool.For(c)
	st.pool = pool
	st.pruneHandles(pool, part.byID, part.selectedSet)
	if st.clearHandle == (ui.Handle{}) {
		st.clearHandle = pool.Take()
	}

	reduced := motion.Reduced(c, o.ReduceMotion) || disabled || c.WindowHidden()
	trans := buildAnimatedTagTransitions(reduced)
	labels := resolveAnimatedZoneLabels(c, o)

	root.Children(func() {
		renderAnimatedSelectedZone(c, tok, st, pool, part, selected, labels, o, trans, disabled, reduced)
		renderAnimatedAvailableZone(c, tok, st, pool, part, selected, labels, o, trans, disabled, reduced)
	})

	applyAnimatedPendingFocus(c, st, disabled)
	return root
}

type animatedZoneLabels struct {
	selTitle   string
	availTitle string
	selEmpty   string
	availEmpty string
	clearLabel string
}

func resolveAnimatedZoneLabels(c *ui.Context, o AnimatedTagsOptions) animatedZoneLabels {
	l := animatedZoneLabels{
		selTitle:   o.SelectedTitle,
		availTitle: o.AvailableTitle,
		selEmpty:   o.SelectedEmpty,
		availEmpty: o.AvailableEmpty,
		clearLabel: o.ClearLabel,
	}
	if l.selTitle == "" {
		l.selTitle = i18n.Text(c, "animatedTagsSelected", nil)
	}
	if l.availTitle == "" {
		l.availTitle = i18n.Text(c, "animatedTagsAvailable", nil)
	}
	if l.selEmpty == "" {
		l.selEmpty = i18n.Text(c, "animatedTagsSelectedEmpty", nil)
	}
	if l.availEmpty == "" {
		l.availEmpty = i18n.Text(c, "animatedTagsAvailableEmpty", nil)
	}
	if l.clearLabel == "" {
		l.clearLabel = i18n.Text(c, "animatedTagsClear", nil)
	}
	return l
}
