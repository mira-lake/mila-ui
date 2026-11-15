package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"time"
)

// Labels localizes toolbar actions. Empty labels use library locale defaults.
// Apply, Cancel, Edit, Operator and Value remain for source compatibility with
// the former rule editor; the facet toolbar does not render those actions.
type Labels struct{ Add, Clear, Apply, Cancel, Remove, Edit, Field, Operator, Value, All, Empty, Invalid string }

// Options configures a controlled, flat AND facet toolbar. Scope identifies the
// dataset; Revision advances on explicit host replacement, even for equal data.
// OnChange receives a detached full snapshot on value selection, removal or clear.
// The host accepts it synchronously. Opening, navigation, dismissal and external
// updates never emit. Stacked forces the narrow composition; width also adapts.
type Options struct {
	Scope             string
	Revision          uint64
	Stacked, Disabled bool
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

type conditionKey struct {
	ID         string
	Occurrence int
}
type facetMenuKey struct {
	Owner *State
	Stage uint64
}
type facetMotionKey struct{ Owner *State }

// choose a value. Choosing immediately adds/replaces that field and closes the
// menu. On a hover-capable fine pointer, moving over a field also enters its
// values without committing. Modify through Add again; chip bodies are summaries
// with separate remove buttons. Back, Escape and outside dismissal never change
// conditions. Fields use finite Choice options and a host-selected fixed operator. Legacy text,
// date and multi-value conditions remain visible/removable without conversion.
// Key before calling; keep one stable State per mounted instance.
func Editor(c *ui.Context, s *State, conditions []Condition, fields []Field, o Options) ui.Element {
	s.sync(o.Scope, o.Revision, conditions)
	l := labels(c, o.Labels)
	emit := func(next []Condition) {
		s.open = false
		s.field = ""
		s.hoverField = ""
		s.focusAdd = true
		if o.OnChange != nil {
			o.OnChange(copyConditions(next))
		}
	}
	root := ui.Row(c).FillWidth().MinWidth(0).Gap(12).Padding(12, 16).Radius(18).Background(c.Theme().Surface).Border(1, c.Theme().Border).Role(ui.RoleGroup).Label(l.All).Disabled(o.Disabled).Clip()
	narrow := o.Stacked || (root.Bounds().W > 0 && root.Bounds().W < 520)
	if narrow {
		root.Column().AlignItems(ui.Stretch)
	} else {
		root.AlignItems(ui.Center)
	}
	problems := map[int]string{}
	for _, p := range Validate(fields, conditions) {
		problems[p.Index] = p.Message
	}
	nextHandles := make(map[conditionKey]*ui.Handle, len(conditions))
	var add ui.Element
	root.Children(func() {
		chips := ui.Row(c).Wrap().MinWidth(0).Gap(6).AlignItems(ui.Center)
		if narrow {
			chips.FillWidth()
		} else {
			chips.Grow(1).Basis(0)
		}
		chips.Children(func() {
			if len(conditions) == 0 {
				ui.Text(c, l.Empty).FontSize(13).TextColor(c.Theme().TextMuted)
			}
			seen := map[string]int{}
			for i, v := range conditions {
				seen[v.ID]++
				key := conditionKey{v.ID, seen[v.ID]}
				c.Key(key)
				handle := s.removers[key]
				if handle == nil {
					handle = &ui.Handle{}
				}
				nextHandles[key] = handle
				f, ok := findField(fields, v.Field)
				if !ok {
					f.Label = v.Field
				}
				description := summary(fields, v)
				if problem := problems[i]; problem != "" {
					description = i18n.Text(c, "filter"+problem, nil) + ": " + description
				}
				chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).AlignItems(ui.Center).Gap(6).Padding(3, 4, 3, 12).Radius(16).Border(1, c.Theme().Border).Background(theme.Colors(c.Theme().Dark).Inset).Tooltip(description)
				if !c.Preferences().ReduceMotion {
					chip.Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Position: true, Enter: &ui.Motion{Opacity: 0, Collapse: true}, Exit: &ui.Motion{Opacity: 0, Collapse: true}})
				}
				if problems[i] != "" {
					chip.BorderColor(c.Theme().Danger.Alpha(.5))
				}
				chip.Children(func() {
					if problems[i] != "" {
						ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(c.Theme().Danger).AccessHidden(true)
					}
					ui.RichText(c, ui.Span{Text: f.Label + " · ", Color: c.Theme().TextMuted, Weight: 400}, ui.Span{Text: valueSummary(f, v), Color: c.Theme().Text, Weight: 500}).FontSize(13).MinWidth(0).Shrink(1).LineHeight(1.4)
					button.IconButton(c, l.Remove+" "+f.Label+": "+valueSummary(f, v), icons.X(), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled || o.OnChange == nil, ReduceMotion: true}).Size(24, 24).Radius(12).Bind(handle).OnClick(func() {
						out := copyConditions(conditions)
						out = append(out[:i], out[i+1:]...)
						emit(out)
						if i+1 < len(conditions) {
							s.focusRemove = keyAt(conditions, i+1)
							s.focusAdd = false
						} else if i > 0 {
							s.focusRemove = keyAt(conditions, i-1)
							s.focusAdd = false
						}
						s.announcement = l.Remove + ": " + f.Label
					})
				})
			}
		})
		actions := ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0)
		if narrow {
			actions.AlignSelf(ui.End)
		}
		actions.Children(func() {
			c.Key("add")
			add = button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Size: button.Small, Variant: button.Neutral, Disabled: o.Disabled || len(fields) == 0}).Label(l.Add).Radius(16).MinHeight(30).Bind(&s.add).Children(func() { ui.Icon(c, icons.Plus()).Size(14, 14).AccessHidden(true); ui.Text(c, l.Add).FontSize(13) })
			add.HasPopup(ui.PopupMenu).Expanded(s.open).OnClick(func() {
				if s.open {
					s.open = false
				} else {
					s.begin(false)
				}
			}).OnShortcut(0, ui.KeyDown, func() { s.begin(false); s.keyboard = true }).OnShortcut(0, ui.KeyUp, func() { s.begin(true); s.keyboard = true })
			if len(conditions) > 0 {
				button.StyleButton(c, ui.Button(c, l.Clear), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled || o.OnChange == nil}).FontSize(13).TextColor(c.Theme().TextMuted).OnClick(func() { emit(nil); s.announcement = l.Clear })
			}
		})
	})
	s.removers = nextHandles
	if !s.open {
		s.field = ""
	}
	if s.focusAdd {
		s.add.Focus(c)
		s.focusAdd = false
	} else if h := s.removers[s.focusRemove]; h != nil {
		h.Focus(c)
		s.focusRemove = conditionKey{}
	}
	if s.announcement != "" {
		c.Announce(s.announcement)
		s.announcement = ""
	}
	c.Key(facetMotionKey{s})
	ui.PopoverBase(c, add, &s.open, func(panel ui.Element) {
		w, h := c.Size()
		width := min(float32(256), w-24)
		surface.StylePopover(c, panel).Width(width).Padding(8).Gap(4).Radius(16).Clip().AttachedOrigin().Role(ui.RoleDialog).Label(l.Add).Disabled(o.Disabled)
		if narrow {
			panel.AttachTo(root, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		} else if add.Bounds().X+add.Bounds().W-width >= root.Bounds().X {
			panel.AttachTo(add, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		if !c.Preferences().ReduceMotion {
			panel.Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, ExitDuration: 100 * time.Millisecond, Position: true, Size: true, Enter: &ui.Motion{Opacity: 0, Scale: .97}, Exit: &ui.Motion{Opacity: 0, Scale: .98}})
		} else {
			panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		}
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			s.open = false
			s.focusAdd = true
			return
		}
		rows := []facetRow{}
		title := l.Field
		listState, active := &s.fieldsList, &s.fieldIndex
		if s.field == "" {
			ui.Text(c, l.Add).FontSize(13).TextColor(c.Theme().TextMuted).Padding(6, 8)
			for _, f := range fields {
				hint, disabled := fieldHint(c, f, conditions)
				rows = append(rows, facetRow{id: f.ID, label: f.Label, hint: hint, icon: f.Icon, disabled: disabled})
			}
		} else {
			f, ok := findField(fields, s.field)
			if !ok {
				s.back()
				c.After(0)
				return
			}
			title = f.Label
			listState, active = &s.valuesList, &s.valueIndex
			button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).FillWidth().Justify(ui.Start).Radius(8).Label(i18n.Text(c, "filterBackFields", nil)).Children(func() {
				ui.Icon(c, icons.ChevronLeft()).Size(14, 14).AccessHidden(true)
				ui.Text(c, f.Label).FontSize(13).FontWeight(500)
			}).OnClick(s.back)
			_, disabled := fieldHint(c, f, conditions)
			current, _ := fieldCondition(conditions, f.ID)
			for _, v := range f.Options {
				rows = append(rows, facetRow{id: v.ID, label: v.Label, hint: v.Hint, icon: v.Icon, selected: len(current.Values) == 1 && current.Values[0] == v.ID, disabled: disabled || v.Disabled || o.Disabled || o.OnChange == nil})
			}
		}
		choose := func(index int) {
			if index < 0 || index >= len(rows) || rows[index].disabled {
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
			op, ok := primaryOperator(f)
			if !ok {
				return
			}
			next := Condition{Field: f.ID, Operator: op.ID, Values: []string{r.id}}
			out := copyConditions(conditions)
			at := -1
			for i, v := range out {
				if v.Field == f.ID {
					at = i
					break
				}
			}
			if at >= 0 {
				next.ID = out[at].ID
				out[at] = next
			} else {
				next.ID = f.ID
				for _, v := range out {
					if v.ID == next.ID {
						next.ID = s.nextID(out)
						break
					}
				}
				out = append(out, next)
			}
			if issue(fields, next) != "" {
				return
			}
			emit(out)
			s.announcement = f.Label + ": " + r.label
		}
		reconcileActive(rows, active)
		if s.lastItem {
			*active = lastEnabled(rows)
			s.lastItem = false
		}
		if len(rows) == 0 {
			ui.Text(c, i18n.Text(c, "filterNoValues", nil)).FontSize(13).TextColor(c.Theme().TextMuted).Padding(8)
			return
		}
		x, y, inside := c.Root().PointerPosition()
		moved := inside && (!s.pointerKnown || x != s.pointerX || y != s.pointerY)
		s.pointerX, s.pointerY, s.pointerKnown = x, y, inside
		if moved {
			s.keyboard = false
		}
		listState.Selected = active
		listState.Label = func(i int) string {
			if rows[i].disabled {
				return ""
			}
			return rows[i].label
		}
		// Native List paints its chosen row with Accent. Use the existing menu
		// hover token locally so facet focus stays neutral in both themes.
		menuTheme := *c.Theme()
		menuTheme.Accent, menuTheme.AccentText = menuTheme.SurfaceHover, menuTheme.Text
		c.Key(facetMenuKey{s, s.stage})
		ui.Themed(c, &menuTheme).FillWidth().MinHeight(0).Background(ui.Transparent).Children(func() {
			list := ui.List(c, listState, len(rows)).Role(ui.RoleMenu).Label(title).Height(min(float32(len(rows))*32, min(float32(320), h*.55))).MinHeight(0).FillWidth().FocusRing(false).ItemKey(func(i int) any { return rows[i].id }).OnChange(func() { s.keyboard = true; s.hoverField = ""; reconcileActive(rows, active) })
			// Register every key on the list itself before Rows builds native list
			// input. This preserves native typeahead while owning facet navigation.
			down, up := list.Shortcut(0, ui.KeyDown), list.Shortcut(0, ui.KeyUp)
			home, end := list.Shortcut(0, ui.KeyHome), list.Shortcut(0, ui.KeyEnd)
			right, left := list.Shortcut(0, ui.KeyRight), list.Shortcut(0, ui.KeyLeft)
			enter, space := list.Shortcut(0, ui.KeyEnter), list.Shortcut(0, ui.KeySpace)
			tab, shiftTab := list.Shortcut(0, ui.KeyTab), list.Shortcut(ui.Shift, ui.KeyTab)
			if down || up || home || end || right || left || enter || space || tab || shiftTab {
				s.hoverField = ""
			}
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
			case right:
				if s.field == "" {
					choose(*active)
				}
				return
			case left:
				if s.field != "" {
					s.back()
				}
				return
			case enter || space:
				choose(*active)
				return
			case tab || shiftTab:
				s.open = false
				s.focusAdd = true
				return
			}
			if s.scrollStage != s.stage || s.scrollIndex != *active {
				listState.ScrollIntoView(*active)
				s.scrollStage, s.scrollIndex = s.stage, *active
			}
			hoverField, hoverIndex := "", -1
			list.Rows(func(r ui.ListRow) {
				index := r.Index
				data := rows[index]
				c.Key(data.id)
				role := ui.RoleMenuItem
				if s.field != "" {
					role = ui.RoleMenuItemRadio
				}
				row := ui.ButtonBase(c).Role(role).Label(data.label).Description(data.id).FillWidth().MinWidth(0).Height(32).Padding(7, 10).Gap(8).Radius(8).Disabled(data.disabled).KeepFocus().TabStop(false).FocusRing(false)
				if s.field != "" {
					row.Checked(data.selected)
				}
				// Use an actual unpressed mouse move, not a row revealed under
				// a stationary pointer after Back, keyboard input or layout.
				if s.field == "" && !data.disabled && !o.Disabled && c.Preferences().Hover() && c.Preferences().Pointer == ui.PointerFine {
					stage := s.stage
					row.HandleInput(func(ev ui.InputEvent) bool {
						if ev.Kind != ui.InputPointerMove || ev.Pointer != ui.PointerMouse || ev.Pressure != 0 || !s.open || s.stage != stage || s.field != "" {
							return false
						}
						if s.hoverField != data.id || s.hoverStage != stage {
							s.hoverField, s.hoverStage, s.hoverAt = data.id, stage, ev.Time
						}
						s.keyboard = false
						return true
					})
				}
				if s.hoverField == data.id && s.hoverStage == s.stage {
					if s.field == "" && !data.disabled && !o.Disabled && !s.keyboard && row.Hovered() && !row.Pressed() && c.Preferences().Hover() && c.Preferences().Pointer == ui.PointerFine {
						// Let a pointer cross upper rows to reach a lower field.
						// Only redraw is scheduled; no delayed callback commits.
						if remaining := 100*time.Millisecond - c.Now().Sub(s.hoverAt); remaining > 0 {
							c.After(remaining)
						} else {
							hoverField, hoverIndex = data.id, index
						}
					} else {
						s.hoverField = ""
					}
				}
				if !s.keyboard && moved && row.Hovered() && !data.disabled {
					*active = r.Index
					c.After(0)
				}
				if *active == r.Index && !data.disabled {
					row.Background(c.Theme().SurfaceHover)
					list.ActiveDescendant(row)
				}
				row.Children(func() {
					if data.icon != nil {
						ui.Icon(c, data.icon).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
					}
					ui.Text(c, data.label).FontSize(13).Grow(1).MinWidth(0).SingleLine()
					if data.hint != "" {
						ui.Text(c, data.hint).FontSize(12).TextColor(c.Theme().TextMuted).MaxWidth(104).MinWidth(0).SingleLine()
					}
					if s.field == "" {
						ui.Icon(c, icons.ChevronRight()).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
					} else if data.selected {
						ui.Icon(c, icons.Check()).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
					} else {
						ui.Box(c).Size(14, 14)
					}
				}).OnClick(func() { *active = index; choose(index) })
			})
			if hoverField != "" {
				s.fieldIndex = hoverIndex
				s.enter(hoverField)
				c.After(0)
				return
			}
			if s.focusList {
				list.Focus()
				s.focusList = false
			}
		})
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
		return valueSummary(f, v), false
	}
	return "", false
}
func valueSummary(f Field, v Condition) string {
	parts := []string{}
	if v.Text != "" {
		parts = append(parts, v.Text)
	}
	for _, id := range v.Values {
		label := id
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
func summary(fields []Field, v Condition) string {
	f, ok := findField(fields, v.Field)
	if !ok {
		f.Label = v.Field
	}
	return f.Label + " · " + valueSummary(f, v)
}

type facetRow struct {
	id, label, hint    string
	icon               *ui.SVG
	disabled, selected bool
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

func keyAt(conditions []Condition, index int) conditionKey {
	key := conditionKey{ID: conditions[index].ID}
	for _, v := range conditions[:index+1] {
		if v.ID == key.ID {
			key.Occurrence++
		}
	}
	return key
}
