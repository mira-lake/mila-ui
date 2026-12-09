package filter

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels localizes toolbar actions. Empty labels use library locale defaults.
type Labels struct{ Add, Clear, Remove, Field, All, Empty, Invalid string }

// MenuStyle selects field-to-value navigation without changing condition data.
type MenuStyle uint8

const (
	// ClickMenu enters a field's values in place after a click or keyboard action.
	ClickMenu MenuStyle = iota
	// CascadingMenu keeps fields visible and opens an adjacent native submenu.
	// Windows narrower than 800 DIP use ClickMenu so both levels remain usable.
	CascadingMenu
)

// Options configures a controlled, flat AND facet toolbar. Scope identifies the
// dataset; Revision advances on explicit host replacement, even for equal data.
// OnChange receives a detached full snapshot on value selection, removal or clear.
// The host accepts it synchronously. Opening, navigation, dismissal and external
// updates never emit. Stacked forces the narrow composition; width also adapts.
type Options struct {
	Scope                           string
	Revision                        uint64
	Stacked, Disabled, ReduceMotion bool
	MenuStyle                       MenuStyle
	Labels                          Labels
	OnChange                        func([]Condition)
}

func labels(c *ui.Context, l Labels) Labels {
	defaults := [7]string{"filterAddCondition", "filterClearAll", "filterRemove", "filterField", "filterMatchAllConditions", "filterNoConditions", "filterNeedsAttention"}
	ptrs := [7]*string{&l.Add, &l.Clear, &l.Remove, &l.Field, &l.All, &l.Empty, &l.Invalid}
	for i, p := range ptrs {
		if *p == "" {
			*p = i18n.Text(c, defaults[i], nil)
		}
	}
	return l
}

func localizedIssue(c *ui.Context, issue *conditionIssue) string {
	return i18n.Text(c, issue.localeKey, nil)
}

// Editor renders controlled finite facets with click-through or cascading menus.
// ClickMenu follows Add, field, value; CascadingMenu keeps both levels visible.
// Choosing immediately adds/replaces that field and closes the menu. Modify
// through Add again; chip bodies are summaries with separate remove buttons. Back, Escape and outside dismissal never change conditions. Fields
// use finite Choice options and a host-selected fixed operator. Legacy text,
// date and multi-value conditions remain visible/removable without conversion.
// Key before calling; keep one stable State per mounted instance.
func Editor(c *ui.Context, s *State, conditions []Condition, fields []Field, o Options) ui.Element {
	if s == nil {
		panic("filter: Editor requires a non-nil *State")
	}
	wasOpen := s.open
	conditionsEdited, sourceChanged := s.sync(o.Scope, o.Revision, conditions)
	sourceEpoch := s.sourceEpoch
	mutation := "mut-" + s.keyID() + "-" + strconv.FormatUint(sourceEpoch, 10)
	width, _ := c.Size()
	menuStyle := o.MenuStyle
	if menuStyle != CascadingMenu || width < 800 {
		menuStyle = ClickMenu
	}
	if s.menuStyle != menuStyle {
		s.open, s.field, s.menuStyle = false, "", menuStyle
		if wasOpen {
			s.focusAdd = true
			s.focusAddEpoch = s.sourceEpoch
		}
	}
	cascade := menuStyle == CascadingMenu
	l := labels(c, o.Labels)
	tok := theme.TokensOf(c)
	root := ui.Row(c).FillWidth().MinWidth(0).Gap(8).Padding(6, 8).Radius(tok.Radius.Panel).Background(tok.Surface.Base).Border(1, tok.Border.Subtle).Role(ui.RoleGroup).Label(l.All).Disabled(o.Disabled).Clip()
	pool := handlepool.For(c)
	mount.Bind(c, root, "filter-mount", s, func(s *State) {
		pool.Put(s.addHandle)
		*s = State{sourceEpoch: s.sourceEpoch + 1}
	})
	pool = handlepool.For(c)
	if s.addHandle == (ui.Handle{}) {
		s.addHandle = pool.Take()
	}
	lateDisabled := ui.Local(root, "filter-disabled", func() bool { return false })
	watch := paintutil.BindDisabledWatch(c, root)
	root.Draw(func(_ *ui.Painter, _ ui.Rect) {
		if disabled, changed := watch.Sample(c, lateDisabled); disabled {
			s.focusAdd = false
			s.addHandle.CancelFocus(c)
			if changed {
				s.discardMenu()
			}
		}
	})
	wasVisible := ui.Local(root, "filter-visible", func() bool { return false })
	inView := root.InView()
	*wasVisible = *wasVisible || inView
	hidden := c.WindowHidden() || (*wasVisible && !inView)
	effectiveDisabled := root.IsDisabled() || *lateDisabled
	addDisabled := effectiveDisabled || len(fields) == 0
	if sourceChanged || addDisabled || hidden {
		s.focusAdd = false
		s.addHandle.CancelFocus(c)
	}
	if addDisabled || hidden {
		s.discardMenu()
	}
	// Mutation actions supply detached snapshots. Finish the editor's response
	// before handing ownership to the host, which can reuse or edit the slice.
	emit := func(next []Condition, announcement string, focusRemove conditionKey) {
		if s.sourceEpoch != sourceEpoch || effectiveDisabled || c.WindowHidden() {
			return
		}
		s.open = false
		s.field = ""
		s.focusRemove = focusRemove
		s.announcement = announcement
		if !addDisabled && !hidden {
			addEl := c.Resolve(s.addHandle)
			if addEl.Valid() && !addEl.IsDisabled() {
				s.focusAdd = true
				s.focusAddEpoch = sourceEpoch
				if focusRemove == (conditionKey{}) {
					s.addHandle.Focus(c)
				}
			}
		}
		o.OnChange(next)
	}
	chooseValue := func(f Field, row facetRow) {
		if next, ok := s.selectValue(conditions, f, row.id); ok {
			emit(next, f.Label+": "+row.label, conditionKey{})
		}
	}

	layoutWidth := root.LayoutBounds().W
	narrow := o.Stacked || (layoutWidth > 0 && layoutWidth < 520)
	if !o.Stacked {
		services := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if (r.W > 0 && r.W < 520) != narrow {
				services.Invalidate()
			}
		})
	}
	if narrow {
		root.Column().Gap(8).Padding(8, 10).AlignItems(ui.Stretch)
	} else {
		root.AlignItems(ui.Center)
	}
	var problems []*conditionIssue
	validateConditions(fields, conditions, func(index int, issue *conditionIssue) {
		if problems == nil {
			problems = make([]*conditionIssue, len(conditions))
		}
		problems[index] = issue
	})
	keepActionFocus := conditionsEdited && !s.focusAdd
	var add, focusAction ui.Element
	var cascadeMenu ui.MenuParts
	root.Children(func() {
		focusAction = renderFilterChips(c, s, conditions, fields, problems, l, tok, mutation, narrow, effectiveDisabled, o.OnChange != nil, keepActionFocus, o.ReduceMotion, emit)
		actions := ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0)
		if narrow {
			actions.FillWidth().Justify(ui.SpaceBetween).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
		} else if len(conditions) > 0 {
			// Keep actions beside the first 28 DIP chip row when chips wrap.
			actions.AlignSelf(ui.Start)
		}
		actions.Children(func() {
			c.Key("add")
			addOptions := button.Options{
				Style: button.Style{Size: button.Small, Variant: button.Neutral, Disabled: addDisabled},
				Icon:  icons.Plus(),
			}
			if cascade {
				cascadeMenu = ui.MenuBase(c, &s.open)
				add = button.StyleButton(c, cascadeMenu.Trigger, addOptions.Style).Label(l.Add)
				button.RenderContent(c, add, l.Add, addOptions)
			} else {
				add = button.Button(c, l.Add, addOptions)
			}
			add.Bind(&s.addHandle).Height(filterControlHeight).Padding(0, 10).PaddingStart(8).Gap(4).
				Radius(tok.Radius.Control).FontSize(tok.Typography.Label)
			if !addDisabled {
				bg, edge := ui.Transparent, tok.Border.Control
				if len(conditions) == 0 {
					bg = tok.Surface.Raised
				}
				switch {
				case s.open:
					bg, edge = tok.Selection.Surface, tok.Selection.Border
				case add.Pressed():
					bg, edge = tok.Surface.Pressed, tok.Border.Control
				case add.Hovered():
					bg, edge = tok.Surface.Hover, tok.Border.Control
				}
				add.Background(bg).Border(1, edge)
				if len(conditions) == 0 && !s.open {
					tok.Shadow.Subtle.Apply(add)
				}
			}
			if !cascade {
				add.HasPopup(ui.PopupMenu).Expanded(s.open).OnClick(func() {
					if s.open {
						s.open = false
					} else {
						s.begin(false)
					}
				}).OnShortcut(0, ui.KeyDown, func() { s.begin(false); s.keyboard = true }).OnShortcut(0, ui.KeyUp, func() { s.begin(true); s.keyboard = true })
			}
			if len(conditions) > 0 {
				c.Key(mutation)
				clearBtn := button.Button(c, l.Clear, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet, Disabled: effectiveDisabled || o.OnChange == nil}}).Height(filterControlHeight).Padding(0, 8).Radius(tok.Radius.Control).FontSize(tok.Typography.Caption)
				if keepActionFocus && actions.FocusWithin() && !add.Focused() {
					focusAction = clearBtn
				}
				if clearBtn.Hovered() && !clearBtn.IsDisabled() {
					clearBtn.TextColor(tok.Text.Primary)
				} else {
					clearBtn.TextColor(tok.Text.Muted)
				}
				clearBtn.OnClick(func() { emit(nil, l.Clear, conditionKey{}) })
			}
		})
	})
	var available func() bool
	if s.open {
		// MenuBase can close before dispatching a leaf. Check its anchor
		// independently of the open flag when the action runs.
		available = overlay.WatchAnchor(c, add, nil, s.discardMenu)
		add.Expanded(s.open)
	}
	if !s.open {
		s.field = ""
	}
	validFocusAdd := s.focusAdd && !sourceChanged && !addDisabled && !hidden &&
		(s.focusAddEpoch == s.sourceEpoch || (conditionsEdited && s.focusAddEpoch+1 == s.sourceEpoch))
	if focusAction.Valid() && !focusAction.IsDisabled() {
		focusAction.Focus()
	} else if (validFocusAdd || (keepActionFocus && root.FocusWithin() && !add.Focused())) && !addDisabled && !hidden {
		add.Focus()
	}
	s.focusAdd = false
	s.focusRemove = conditionKey{}
	if s.announcement != "" {
		c.Announce(s.announcement)
		s.announcement = ""
	}
	if cascade {
		if available != nil {
			cascadingPopup(c, tok, cascadeMenu, root, narrow, conditions, fields, effectiveDisabled, o.OnChange != nil, o.ReduceMotion, l, func(f Field, row facetRow) {
				if available() {
					chooseValue(f, row)
				}
			})
		}
		return root
	}

	renderClickMenu(c, s, root, add, conditions, fields, l, narrow, effectiveDisabled, o.OnChange != nil, o.ReduceMotion, available, chooseValue)
	return root
}

func fieldCondition(conditions []Condition, id string) (Condition, int) {
	var result Condition
	n := 0
	for _, v := range conditions {
		if v.Field == id {
			result = v
			n++
		}
	}
	return result, n
}
func fieldHint(c *ui.Context, f Field, conditions []Condition) (string, bool) {
	v, n := fieldCondition(conditions, f.ID)
	if n > 1 {
		return i18n.Text(c, "filterDuplicateField", nil), true
	}
	op, ok := primaryOperator(f)
	if f.Kind != Choice || !ok || op.Unary {
		return i18n.Text(c, "filterFiniteChoices", nil), true
	}
	if n == 1 && v.Operator != op.ID {
		return i18n.Text(c, "filterDifferentOperator", nil), true
	}
	if n == 1 {
		return valueSummary(f, v, localizedIssue(c, issueUnavailableValue)), false
	}
	return "", false
}

type facetRow struct {
	id, label, hint    string
	icon               *ui.SVG
	disabled, selected bool
}

func valueRow(v Option, current Condition, disabled bool) facetRow {
	return facetRow{
		id: v.ID, label: v.Label, hint: v.Hint, icon: v.Icon,
		selected: len(current.Values) == 1 && current.Values[0] == v.ID,
		disabled: disabled || v.Disabled,
	}
}
