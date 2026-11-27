package filter

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels localizes toolbar actions. Empty labels use library locale defaults.
// Apply, Cancel, Edit, Operator and Value remain for source compatibility with
// the former rule editor; the facet toolbar does not render those actions.
type Labels struct{ Add, Clear, Apply, Cancel, Remove, Edit, Field, Operator, Value, All, Empty, Invalid string }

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
	Scope             string
	Revision          uint64
	Stacked, Disabled bool
	MenuStyle         MenuStyle
	Labels            Labels
	OnChange          func([]Condition)
}

func labels(c *ui.Context, l Labels) Labels {
	defaults := []string{"Add condition", "Clear all", "Remove", "Field", "Match all conditions", "No conditions", "Needs attention"}
	ptrs := []*string{&l.Add, &l.Clear, &l.Remove, &l.Field, &l.All, &l.Empty, &l.Invalid}
	for i, p := range ptrs {
		if *p == "" {
			*p = i18n.Text(c, "filter"+defaults[i], nil)
		}
	}
	return l
}

func localizedIssue(c *ui.Context, issue *conditionIssue) string {
	return i18n.Text(c, issue.localeKey, nil)
}

type conditionKey struct {
	ID         string
	Occurrence int
}
type facetMenuKey struct {
	Owner *State
	Stage uint64
}
type facetMotionKey struct{ Owner *State }
type mutationKey struct {
	Owner *State
	Epoch uint64
}

// Editor renders controlled finite facets with click-through or cascading menus.
// ClickMenu follows Add, field, value; CascadingMenu keeps both levels visible.
// Choosing immediately adds/replaces that field and closes the menu. Modify
// through Add again; chip bodies are summaries with separate remove buttons. Back, Escape and outside dismissal never change conditions. Fields
// use finite Choice options and a host-selected fixed operator. Legacy text,
// date and multi-value conditions remain visible/removable without conversion.
// Key before calling; keep one stable State per mounted instance.
func Editor(c *ui.Context, s *State, conditions []Condition, fields []Field, o Options) ui.Element {
	wasOpen := s.open
	conditionsEdited := s.sync(o.Scope, o.Revision, conditions)
	mutation := mutationKey{s, s.sourceEpoch}
	width, _ := c.Size()
	menuStyle := o.MenuStyle
	if menuStyle != CascadingMenu || width < 800 {
		menuStyle = ClickMenu
	}
	if s.menuStyle != menuStyle {
		s.open, s.field, s.menuStyle = false, "", menuStyle
		s.focusAdd = s.focusAdd || wasOpen
	}
	cascade := menuStyle == CascadingMenu
	l := labels(c, o.Labels)
	// Mutation actions supply detached snapshots. Finish the editor's response
	// before handing ownership to the host, which can reuse or edit the slice.
	emit := func(next []Condition, announcement string, focusRemove conditionKey) {
		if s.sourceEpoch != mutation.Epoch {
			return
		}
		s.open = false
		s.field = ""
		s.focusRemove = focusRemove
		s.focusAdd = true
		s.announcement = announcement
		o.OnChange(next)
	}
	chooseValue := func(f Field, row facetRow) {
		if next, ok := s.selectValue(conditions, f, row.id); ok {
			emit(next, f.Label+": "+row.label, conditionKey{})
		}
	}
	t := c.Theme()
	tok := theme.TokensFor(t)
	root := ui.Row(c).FillWidth().MinWidth(0).Gap(8).Padding(6, 8).Radius(theme.RadiusPanel).Background(tok.Surface.Base).Border(1, tok.Border.Subtle).Role(ui.RoleGroup).Label(l.All).Disabled(o.Disabled).Clip()
	mount.Bind(c, root, "filter-mount", s, func(s *State) { *s = State{sourceEpoch: s.sourceEpoch + 1} })
	effectiveDisabled := root.IsDisabled()
	addDisabled := effectiveDisabled || len(fields) == 0
	if addDisabled || c.WindowHidden() {
		s.discardMenu()
	}

	layoutWidth := root.LayoutBounds().W
	narrow := o.Stacked || (layoutWidth > 0 && layoutWidth < 520)
	if !o.Stacked {
		services := c.Services()
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W != layoutWidth {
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
		chips := ui.Row(c).Wrap().MinWidth(0).Gap(6).AlignItems(ui.Center)
		if narrow {
			chips.FillWidth()
		} else {
			chips.Grow(1).Basis(0)
		}
		chips.Children(func() {
			if len(conditions) == 0 {
				ui.Row(c).MinHeight(filterControlHeight).AlignItems(ui.Center).Gap(6).Padding(0, 4).Children(func() {
					ui.Icon(c, icons.ListFilter()).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					ui.Text(c, l.Empty).FontSize(theme.FontLabel).TextColor(tok.Text.Muted)
				})
			}
			seen := map[string]int{}
			for i, v := range conditions {
				seen[v.ID]++
				key := conditionKey{v.ID, seen[v.ID]}
				c.Key(key)
				f, ok := findField(fields, v.Field)
				if !ok {
					f.Label = v.Field
				}
				description := f.Label + " · " + valueSummary(f, v, "")
				value := valueSummary(f, v, localizedIssue(c, issueUnavailableValue))
				var problem *conditionIssue
				if problems != nil {
					problem = problems[i]
				}
				invalid := problem != nil
				if invalid {
					description = localizedIssue(c, problem) + ": " + description
				}
				hasLeadingGlyph := invalid || f.Icon != nil
				padStart := float32(10)
				if hasLeadingGlyph {
					padStart = 8
				}
				chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(filterControlHeight).AlignItems(ui.Center).Gap(5).Padding(2, 4).PaddingStart(padStart).Radius(filterChipRadius).Border(1, tok.Border.Subtle).Background(tok.Surface.Raised).Tooltip(description)
				if !invalid {
					tok.Shadow.Subtle.Apply(chip)
				}
				if !c.Preferences().ReduceMotion {
					chip.Transition(ui.ElementTransition{Duration: theme.DurationNormal, Position: true, Enter: &ui.Motion{Opacity: 0, Collapse: true}, Exit: &ui.Motion{Opacity: 0, Collapse: true}})
				}
				if invalid {
					chip.Background(tok.Status.Danger.Surface).BorderColor(tok.Status.Danger.Border)
				} else if chip.Hovered() && !effectiveDisabled {
					chip.BorderColor(tok.Border.Control)
				}
				chip.Children(func() {
					if invalid {
						ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(tok.Status.Danger.Mark).Shrink(0).AccessHidden(true)
					} else if f.Icon != nil {
						ui.Icon(c, f.Icon).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					}
					ui.RichText(c, ui.Span{Text: f.Label + " · ", Color: tok.Text.Muted, Weight: 400}, ui.Span{Text: value, Color: tok.Text.Primary, Weight: 500}).FontSize(theme.FontLabel).MinWidth(0).Shrink(1).LineHeight(1.3)
					removeBtn := ui.ButtonBase(c.Key(mutation)).Label(l.Remove+" "+f.Label+": "+value).Description(description).Size(20, 20).Radius(filterRemoveRadius).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Disabled(effectiveDisabled || o.OnChange == nil)
					if key == s.focusRemove || (keepActionFocus && chip.FocusWithin()) {
						focusAction = removeBtn
					}
					removeInk := tok.Text.Muted
					tok.ConfigureFocusRing(removeBtn, false)
					switch {
					case removeBtn.IsDisabled():
						removeInk = tok.Disabled.Icon
					case removeBtn.Pressed():
						removeBtn.Background(tok.Surface.Pressed)
						removeInk = tok.Text.Primary
					case removeBtn.Hovered():
						removeBtn.Background(tok.Surface.Hover)
						removeInk = tok.Text.Primary
					}
					removeBtn.Children(func() {
						ui.Icon(c, icons.X()).Size(12, 12).TextColor(removeInk).AccessHidden(true)
					}).OnClick(func() {
						index := key.indexIn(conditions)
						if index < 0 {
							return
						}
						out := slices.Delete(copyConditions(conditions), index, index+1)
						var neighbor conditionKey
						if len(out) > 0 {
							neighbor = keyAt(out, min(index, len(out)-1))
						}
						emit(out, l.Remove+": "+f.Label, neighbor)
					})
				})
			}
		})
		actions := ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0)
		if narrow {
			actions.FillWidth().Justify(ui.SpaceBetween).Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
		} else if len(conditions) > 0 {
			// Keep actions beside the first 28 DIP chip row when chips wrap.
			actions.AlignSelf(ui.Start)
		}
		actions.Children(func() {
			c.Key("add")
			if cascade {
				cascadeMenu = ui.MenuBase(c, &s.open)
				add = cascadeMenu.Trigger
			} else {
				add = ui.ButtonBase(c)
			}
			add = button.StyleButton(c, add, button.Style{Size: button.Small, Variant: button.Neutral, Disabled: addDisabled}).Label(l.Add).Height(filterControlHeight).Padding(0, 10).PaddingStart(8).Gap(5).Radius(theme.RadiusControl)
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
			add.Children(func() {
				plusInk := tok.Text.Muted
				if s.open || (!addDisabled && add.Hovered()) {
					plusInk = tok.Text.Primary
				}
				ui.Icon(c, icons.Plus()).Size(13, 13).TextColor(plusInk).AccessHidden(true)
				ui.Text(c, l.Add).FontSize(theme.FontLabel).FontWeight(500)
			})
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
				clearBtn := button.StyleButton(c, ui.Button(c.Key(mutation), l.Clear), button.Style{Size: button.Small, Variant: button.Quiet, Disabled: effectiveDisabled || o.OnChange == nil}).Height(filterControlHeight).Padding(0, 8).Radius(theme.RadiusControl).FontSize(theme.FontCaption)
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
	if focusAction.Valid() && !focusAction.IsDisabled() {
		focusAction.Focus()
	} else if s.focusAdd && !addDisabled {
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
			cascadingPopup(c, tok, cascadeMenu, root, narrow, conditions, fields, effectiveDisabled, o.OnChange != nil, l, func(f Field, row facetRow) {
				if available() {
					chooseValue(f, row)
				}
			})
		}
		return root
	}

	if available != nil {
		s.keepLayer = true
	}
	if !s.keepLayer || !add.InView() {
		return root
	}
	layer := overlay.Owner(c, facetMotionKey{s})
	if !s.open {
		if layer.FocusWithin() {
			add.Focus()
		}
		return root
	}
	buildPanel := func(panel ui.Element) {
		w, h := c.Size()
		width := min(float32(248), max(0, w-24))
		surface.StylePopover(c, panel).Width(width).Padding(filterPopoverPad).Gap(2).Radius(theme.RadiusPanel).Clip().AttachedOrigin().Role(ui.RoleDialog).Label(l.Add).Disabled(effectiveDisabled)
		if narrow {
			panel.AttachTo(root, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else {
			anchor, bar := add.Bounds(), root.Bounds()
			room := anchor.X + anchor.W - bar.X
			if c.Direction() == ui.RightToLeft {
				room = bar.X + bar.W - anchor.X
			}
			if room >= width {
				panel.AttachTo(add, ui.AnchorBottomEnd, ui.AnchorTopEnd)
			}
		}
		if !c.Preferences().ReduceMotion {
			panel.Transition(ui.ElementTransition{Duration: theme.DurationNormal, ExitDuration: overlay.ExitDuration, ExitEase: ui.EaseIn, Position: true, Size: true, Enter: &ui.Motion{Opacity: 0, Scale: .97}, Exit: &ui.Motion{Opacity: 0, Scale: .98}})
		} else {
			panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		}
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			s.open = false
			s.focusAdd = true
			return
		}
		var rows []facetRow
		title := l.Field
		active := &s.fieldIndex
		if s.field == "" {
			facetMenuHeader(c, tok, l.Add)
			rows = make([]facetRow, 0, len(fields))
			for _, f := range fields {
				hint, disabled := fieldHint(c, f, conditions)
				rows = append(rows, facetRow{id: f.ID, label: f.Label, hint: hint, icon: f.Icon, disabled: disabled || effectiveDisabled})
			}
		} else {
			f, ok := findField(fields, s.field)
			if !ok {
				s.back()
				c.After(0)
				return
			}
			title = f.Label
			active = &s.valueIndex
			ui.Row(c).FillWidth().Padding(0, 0, 4, 0).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
				button.StyleButton(c, ui.ButtonBase(c), button.Style{Size: button.Small, Variant: button.Quiet, Disabled: effectiveDisabled}).FillWidth().Height(28).Justify(ui.Start).Padding(0, 6).Gap(5).Radius(filterRowRadius).Label(i18n.Text(c, "filterBackFields", nil)).Children(func() {
					backIcon := icons.ChevronLeft()
					if c.Direction() == ui.RightToLeft {
						backIcon = icons.ChevronRight()
					}
					ui.Icon(c, backIcon).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
					if f.Icon != nil {
						ui.Icon(c, f.Icon).Size(13, 13).TextColor(tok.Text.Muted).AccessHidden(true)
					}
					ui.Text(c, f.Label).FontSize(theme.FontLabel).FontWeight(500)
				}).OnClick(func() {
					if available() {
						s.back()
					}
				})
			})
			_, disabled := fieldHint(c, f, conditions)
			current, _ := fieldCondition(conditions, f.ID)
			rows = make([]facetRow, 0, len(f.Options))
			for _, v := range f.Options {
				rows = append(rows, valueRow(v, current, disabled || effectiveDisabled || o.OnChange == nil))
			}
		}
		choose := func(index int) {
			if index < 0 || index >= len(rows) || rows[index].disabled || !available() {
				return
			}
			r := rows[index]
			if s.field == "" {
				s.enter(r.id)
				return
			}
			f, ok := findField(fields, s.field)
			if !ok {
				return
			}
			chooseValue(f, r)
		}
		reconcileActive(rows, active)
		if s.lastItem {
			*active = lastEnabled(rows)
			s.lastItem = false
		}
		if len(rows) == 0 {
			ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(theme.FontLabel).TextColor(tok.Text.Muted).Padding(8)
			// Keep the list in place as the keyboard target even when empty.
		}
		x, y, inside := c.Root().PointerPosition()
		moved := inside && (!s.pointerKnown || overlay.PointerMoved(x, y, s.pointerX, s.pointerY, 0))
		s.pointerX, s.pointerY, s.pointerKnown = x, y, inside
		if moved {
			s.keyboard = false
		}
		// Native List paints its own unrounded selection and hover faces. Keep
		// them transparent here so each rounded row owns one clean highlight.
		menuTheme := *t
		menuTheme.Accent, menuTheme.AccentText = ui.Transparent, menuTheme.Text
		menuTheme.SurfaceHover, menuTheme.SurfacePressed = ui.Transparent, ui.Transparent
		c.Key(facetMenuKey{s, s.stage})
		stage := ui.Themed(c, &menuTheme).FillWidth().MinHeight(0).Background(ui.Transparent)
		// Keep the field cursor for Back. A value page owns its list only
		// until the user leaves that field.
		owner := panel
		if s.field != "" {
			owner = stage
		}
		listState := nativeFacetList(c, owner)
		listState.Selected = active
		listState.Label = func(i int) string {
			if rows[i].disabled {
				return ""
			}
			return rows[i].label
		}
		stage.Children(func() {
			list := ui.List(c, listState, len(rows)).Role(ui.RoleMenu).Label(title).Height(min(float32(len(rows))*filterRowHeight, min(float32(320), h*.55))).MinHeight(0).FillWidth().FocusRing(false).ItemKey(func(i int) any { return rows[i].id }).OnChange(func() { s.keyboard = true; reconcileActive(rows, active) })
			activate := func() { choose(*active) }
			list.OnSubmit(activate).OnShortcut(0, ui.KeySpace, activate)
			if len(rows) == 0 {
				// Native list submission takes Enter only when there are rows.
				list.Shortcut(0, ui.KeyEnter)
			}
			// Handle facet navigation before Rows runs native list input.
			// The list delivers Enter through OnSubmit after construction.
			down, up := list.Shortcut(0, ui.KeyDown), list.Shortcut(0, ui.KeyUp)
			home, end := list.Shortcut(0, ui.KeyHome), list.Shortcut(0, ui.KeyEnd)
			into, back := ui.KeyRight, ui.KeyLeft
			if c.Direction() == ui.RightToLeft {
				into, back = back, into
			}
			forward, backward := list.Shortcut(0, into), list.Shortcut(0, back)
			tab, shiftTab := list.Shortcut(0, ui.KeyTab), list.Shortcut(ui.Shift, ui.KeyTab)
			switch {
			case down:
				moveActive(rows, active, 1)
				s.keyboard = true
			case up:
				moveActive(rows, active, -1)
				s.keyboard = true
			case home:
				*active = firstEnabled(rows)
				s.keyboard = true
			case end:
				*active = lastEnabled(rows)
				s.keyboard = true
			case forward:
				if s.field == "" {
					choose(*active)
				}
				return
			case backward:
				if s.field != "" {
					s.back()
				}
				return
			case tab || shiftTab:
				s.open = false
				s.focusAdd = true
				return
			}
			if s.scrollStage != s.stage || s.scrollIndex != *active {
				if *active >= 0 {
					listState.ScrollIntoView(*active)
				}
				s.scrollStage, s.scrollIndex = s.stage, *active
			}
			list.Rows(func(r ui.ListRow) {
				data := rows[r.Index]
				c.Key(data.id)
				role := ui.RoleMenuItem
				if s.field != "" {
					role = ui.RoleMenuItemRadio
				}
				row := ui.ButtonBase(c).Role(role).Label(data.label).Description(data.id).FillWidth().MinWidth(0).Height(filterRowHeight).Padding(0, 8).Gap(8).Radius(filterRowRadius).AlignItems(ui.Center).Disabled(data.disabled).KeepFocus().TabStop(false).FocusRing(false)
				if s.field != "" {
					row.Checked(data.selected)
				}
				if !s.keyboard && moved && row.Hovered() && !data.disabled && *active != r.Index {
					*active = r.Index
					c.Invalidate()
				}
				highlighted := *active == r.Index && !data.disabled
				styleFilterRow(tok, row, data.selected, highlighted, data.disabled)
				if highlighted {
					list.ActiveDescendant(row)
				}
				row.Children(func() {
					facetRowChildren(c, tok, data.label, data.hint, data.icon, s.field == "", data.selected, data.disabled)
				}).OnClick(func() { *active = r.Index; choose(r.Index) })
			})
			if s.focusList {
				list.Focus()
				s.focusList = false
			}
		})
	}
	layer.Children(func() {
		panel := ui.Box(c.Key("panel")).Role(ui.RolePopup).
			AttachTo(add, ui.AnchorBottomStart, ui.AnchorTopStart)
		_ = panel.Clicked()
		panel.Children(func() { buildPanel(panel) })
		if panel.PressedOutside() {
			s.open = false
		}
	})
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

// valueSummary keeps raw IDs for diagnostics when unavailable is empty.
func valueSummary(f Field, v Condition, unavailable string) string {
	parts := []string{}
	if v.Text != "" {
		parts = append(parts, v.Text)
	}
	for _, id := range v.Values {
		label := unavailable
		if label == "" {
			label = id
		}
		for _, o := range f.Options {
			if o.ID == id {
				label = o.Label
			}
		}
		parts = append(parts, label)
	}
	op, _ := findOperator(f, v.Operator)
	value := strings.Join(parts, ", ")
	primary, _ := primaryOperator(f)
	if op.ID != primary.ID && op.Label != "" {
		value = op.Label + " " + value
	}
	return value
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

func facetMenuHeader(c *ui.Context, tok theme.Tokens, text string) {
	ui.Row(c).FillWidth().Padding(4, 8, 6, 8).Margin(0, 0, 2, 0).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Secondary).SingleLine()
	})
}

func firstEnabled(rows []facetRow) int {
	for i, r := range rows {
		if !r.disabled {
			return i
		}
	}
	return -1
}
func lastEnabled(rows []facetRow) int {
	for i := len(rows) - 1; i >= 0; i-- {
		if !rows[i].disabled {
			return i
		}
	}
	return -1
}
func reconcileActive(rows []facetRow, active *int) {
	if *active < 0 || *active >= len(rows) || rows[*active].disabled {
		*active = firstEnabled(rows)
	}
}
func moveActive(rows []facetRow, active *int, direction int) {
	if len(rows) == 0 {
		return
	}
	for n := 0; n < len(rows); n++ {
		*active = (*active + direction + len(rows)) % len(rows)
		if !rows[*active].disabled {
			return
		}
	}
	*active = -1
}

// indexIn resolves the chip's ID and occurrence after any in-place host edits.
func (key conditionKey) indexIn(conditions []Condition) int {
	occurrence := 0
	for i, v := range conditions {
		if v.ID == key.ID {
			occurrence++
			if occurrence == key.Occurrence {
				return i
			}
		}
	}
	return -1
}

func keyAt(conditions []Condition, index int) conditionKey {
	key := conditionKey{ID: conditions[index].ID}
	for _, v := range conditions[:index+1] {
		if v.ID == key.ID {
			key.Occurrence++
		}
	}
	return key
}
