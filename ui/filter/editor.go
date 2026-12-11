package filter

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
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

func localizedIssue(c *ui.Context, issue *filtercore.Issue) string {
	return i18n.Text(c, issue.LocaleKey, nil)
}

func fieldHintText(c *ui.Context, h filtercore.FieldHint) string {
	if h.LocaleKey != "" {
		return i18n.Text(c, h.LocaleKey, nil)
	}
	return h.Summary
}

func rowHintText(c *ui.Context, r filtercore.Row) string {
	if r.HintLocaleKey != "" {
		return i18n.Text(c, r.HintLocaleKey, nil)
	}
	return r.Hint
}

type filterFrame struct {
	s                 *State
	fields            fieldCatalog
	conditions        conditionCatalog
	labels            Labels
	onChange          func([]Condition)
	sourceEpoch       uint64
	effectiveDisabled bool
	addDisabled       bool
	hidden            bool
}

// Mutation actions supply detached snapshots. Finish the editor's response
// before handing ownership to the host, which can reuse or edit the slice.
func (env *filterFrame) emit(c *ui.Context, next []Condition, announcement string, focusRemove filtercore.ConditionKey) {
	if env.onChange == nil || !env.s.core.CanEmit(env.sourceEpoch, env.effectiveDisabled, c.WindowHidden()) {
		return
	}
	addFocusable := false
	if !env.addDisabled && !env.hidden {
		addEl := c.Resolve(env.s.addHandle)
		addFocusable = addEl.Valid() && !addEl.IsDisabled()
	}
	if env.s.core.CommitEmit(env.sourceEpoch, announcement, focusRemove, addFocusable) {
		env.s.addHandle.Focus(c)
	}
	env.onChange(next)
}

func (env *filterFrame) chooseValueByID(c *ui.Context, fieldID, optionID string) {
	next, fieldLabel, optLabel, ok := env.s.core.SelectValueByID(&env.conditions, &env.fields, fieldID, optionID)
	if !ok {
		return
	}
	env.emit(c, fromCoreConditions(next), fieldLabel+": "+optLabel, filtercore.ConditionKey{})
}

func (env *filterFrame) removeCondition(c *ui.Context, key filtercore.ConditionKey, fieldLabel string) {
	next, neighbor, ok := filtercore.RemoveCondition(&env.conditions, key)
	if !ok {
		return
	}
	env.emit(c, fromCoreConditions(next), env.labels.Remove+": "+fieldLabel, neighbor)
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
	wasOpen := s.core.Open
	cc := conditionCatalog(conditions)
	conditionsEdited, sourceChanged := s.core.Sync(o.Scope, o.Revision, &cc)
	sourceEpoch := s.core.SourceEpoch
	mutation := "mut-" + s.keyID() + "-" + strconv.FormatUint(sourceEpoch, 10)
	width, _ := c.Size()
	menuStyle := s.core.SyncMenuStyle(filtercore.MenuStyle(o.MenuStyle), width, wasOpen)
	cascade := menuStyle == filtercore.CascadingMenu
	l := labels(c, o.Labels)
	tok := theme.TokensOf(c)
	root := ui.Row(c).FillWidth().MinWidth(0).Gap(8).Padding(6, 8).Radius(tok.Radius.Panel).Background(tok.Surface.Base).Border(1, tok.Border.Subtle).Role(ui.RoleGroup).Label(l.All).Disabled(o.Disabled).Clip()
	pool := handlepool.For(c)
	mount.Bind(c, root, "filter-mount", s, func(s *State) {
		pool.Put(s.addHandle)
		s.id = 0
		s.addHandle = ui.Handle{}
		s.core.ResetOnUnmount()
	})
	pool = handlepool.For(c)
	if s.addHandle == (ui.Handle{}) {
		s.addHandle = pool.Take()
	}
	lateDisabled := ui.Local(root, "filter-disabled", func() bool { return false })
	watch := paintutil.BindDisabledWatch(c, root)
	root.Draw(func(_ *ui.Painter, _ ui.Rect) {
		if disabled, changed := watch.Sample(c, lateDisabled); disabled {
			s.core.FocusAdd = false
			s.addHandle.CancelFocus(c)
			if changed {
				s.core.DiscardMenu()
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
		s.core.FocusAdd = false
		s.addHandle.CancelFocus(c)
	}
	if addDisabled || hidden {
		s.core.DiscardMenu()
	}

	env := &filterFrame{
		s:                 s,
		fields:            fieldCatalog(fields),
		conditions:        cc,
		labels:            l,
		onChange:          o.OnChange,
		sourceEpoch:       sourceEpoch,
		effectiveDisabled: effectiveDisabled,
		addDisabled:       addDisabled,
		hidden:            hidden,
	}

	narrow := filtercore.IsNarrow(o.Stacked, root.LayoutBounds().W)
	if !o.Stacked {
		services := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if filtercore.IsNarrow(false, r.W) != narrow {
				services.Invalidate()
			}
		})
	}
	if narrow {
		root.Column().Gap(8).Padding(8, 10).AlignItems(ui.Stretch)
	} else {
		root.AlignItems(ui.Center)
	}
	keepActionFocus := s.core.KeepActionFocus(conditionsEdited)
	var add, focusAction ui.Element
	var cascadeMenu ui.MenuParts
	root.Children(func() {
		focusAction = renderFilterChips(c, env, tok, mutation, narrow, o.OnChange != nil, keepActionFocus, o.ReduceMotion)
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
				cascadeMenu = ui.MenuBase(c, &s.core.Open)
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
				case s.core.Open:
					bg, edge = tok.Selection.Surface, tok.Selection.Border
				case add.Pressed():
					bg, edge = tok.Surface.Pressed, tok.Border.Control
				case add.Hovered():
					bg, edge = tok.Surface.Hover, tok.Border.Control
				}
				add.Background(bg).Border(1, edge)
				if len(conditions) == 0 && !s.core.Open {
					tok.Shadow.Subtle.Apply(add)
				}
			}
			if !cascade {
				add.HasPopup(ui.PopupMenu).Expanded(s.core.Open).OnClick(func() {
					if s.core.Open {
						s.core.Open = false
					} else {
						s.core.Begin(false)
					}
				}).OnShortcut(0, ui.KeyDown, func() { s.core.Begin(false); s.core.Keyboard = true }).OnShortcut(0, ui.KeyUp, func() { s.core.Begin(true); s.core.Keyboard = true })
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
				clearBtn.OnClick(func() { env.emit(c, nil, l.Clear, filtercore.ConditionKey{}) })
			}
		})
	})
	var available func() bool
	if s.core.Open {
		// MenuBase can close before dispatching a leaf. Check its anchor
		// independently of the open flag when the action runs.
		available = overlay.WatchAnchor(c, add, nil, s.core.DiscardMenu)
		add.Expanded(s.core.Open)
	}
	if !s.core.Open {
		s.core.Field = ""
		s.core.ReleaseMenuRows()
	}
	shouldFocusAction, shouldFocusAdd := s.core.ConsumeFocusRecovery(
		conditionsEdited, sourceChanged, addDisabled, hidden,
		focusAction.Valid() && !focusAction.IsDisabled(),
		keepActionFocus, root.FocusWithin(), add.Focused(),
	)
	if shouldFocusAction {
		focusAction.Focus()
	} else if shouldFocusAdd {
		add.Focus()
	}
	if announcement := s.core.TakeAnnouncement(); announcement != "" {
		c.Announce(announcement)
	}
	if cascade {
		if available != nil {
			cascadingPopup(c, env, tok, cascadeMenu, root, narrow, o.OnChange != nil, o.ReduceMotion, available)
		}
		return root
	}

	renderClickMenu(c, env, root, add, narrow, o.OnChange != nil, o.ReduceMotion, available)
	return root
}
