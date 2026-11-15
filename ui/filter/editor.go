package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"time"
)

// Labels localizes component actions. Empty labels use library locale defaults.
type Labels struct{ Add, Clear, Apply, Cancel, Remove, Edit, Field, Operator, Value, All, Empty, Invalid string }

// Options configures a controlled editor. Scope identifies the host dataset;
// Revision must advance on explicit host replacement even when values are equal.
// OnChange receives a detached full snapshot only for Apply, Remove and Clear.
// The host must accept it into conditions synchronously. Rendering, external
// changes, field refreshes and draft editing never call OnChange.
type Options struct {
	Scope    string
	Revision uint64
	// Stacked gives the toolbar a narrower, vertically flowing composition.
	Stacked, Disabled bool
	Labels            Labels
	OnChange          func([]Condition)
}

func labels(c *ui.Context, l Labels) Labels {
	defaults := []string{"Add condition", "Clear all", "Apply", "Cancel", "Remove", "Edit", "Field", "Operator", "Value", "Match all conditions", "No conditions", "Needs attention"}
	p := []*string{&l.Add, &l.Clear, &l.Apply, &l.Cancel, &l.Remove, &l.Edit, &l.Field, &l.Operator, &l.Value, &l.All, &l.Empty, &l.Invalid}
	for i, v := range p {
		if *v == "" {
			*v = i18n.Text(c, "filter"+defaults[i], nil)
		}
	}
	return l
}

// Editor builds a compact AND toolbar with editable condition chips and a native
// anchored, progressively disclosed editor. Key before calling; retain State per
// instance. Drafts never become conditions until explicit valid Apply. Escape or
// outside dismissal cancels; unavailable committed values remain visible.
func Editor(c *ui.Context, s *State, conditions []Condition, fields []Field, o Options) ui.Element {
	s.sync(o.Scope, o.Revision, conditions)
	l := labels(c, o.Labels)
	emit := func(next []Condition) {
		s.editing = false
		if o.OnChange != nil {
			o.OnChange(copyConditions(next))
		}
	}
	root := ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(8).Padding(12).Radius(16).Background(c.Theme().Surface).Border(1, c.Theme().Border).Disabled(o.Disabled).Role(ui.RoleGroup).Label(l.All)
	root.Children(func() {
		chips := ui.Row(c).Wrap().MinWidth(0).Gap(6).Grow(1).Basis(200).AlignItems(ui.Center)
		if o.Stacked {
			chips.FillWidth().Basis(260)
		}
		chips.Children(func() {
			if len(conditions) == 0 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Filter()).Size(14, 14).TextColor(c.Theme().TextMuted)
					ui.Text(c, l.Empty).FontSize(13).TextColor(c.Theme().TextMuted)
				})
			}
			seen := map[string]int{}
			for i, v := range conditions {
				seen[v.ID]++
				c.Key(struct {
					ID         string
					Occurrence int
				}{v.ID, seen[v.ID]})
				f, ok := findField(fields, v.Field)
				if !ok {
					f.Label = v.Field
				}
				op, _ := findOperator(f, v.Operator)
				invalid := issue(fields, v) != ""
				description := summary(fields, v)
				if invalid {
					description = i18n.Text(c, "filter"+issue(fields, v), nil) + ": " + description
				}
				chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).AlignItems(ui.Center).Gap(0).Radius(16).Border(1, c.Theme().Border).Background(theme.Colors(c.Theme().Dark).Inset)
				if !c.Preferences().ReduceMotion {
					chip.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Position: true})
				}
				if invalid {
					chip.BorderColor(c.Theme().Danger.Alpha(.5))
				}
				chip.Children(func() {
					main := button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).Label(l.Edit+" "+v.ID).Tooltip(description).Description(description).MinWidth(0).Shrink(1).MinHeight(30).Padding(5, 10).Gap(5).Radius(15)
					if s.target == v.ID && s.editing {
						main.Bind(&s.anchor)
					}
					main.Children(func() {
						if invalid {
							ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(c.Theme().Danger).AccessHidden(true)
						}
						ui.Text(c, f.Label).FontSize(13).TextColor(c.Theme().TextMuted).MinWidth(0).MaxWidth(110).SingleLine().Shrink(0).AccessHidden(true)
						ui.Text(c, "·").FontSize(12).TextColor(c.Theme().TextMuted).AccessHidden(true)
						text := valueSummary(f, v)
						if op.Unary {
							text = op.Label
						}
						ui.Text(c, text).FontSize(13).FontWeight(500).MinWidth(0).Shrink(1).LineHeight(1.4).AccessHidden(true)
					}).OnClick(func() { s.start(v) })
					button.IconButton(c, l.Remove+" "+v.ID, icons.X(), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled, ReduceMotion: true}).Size(26, 28).Radius(14).MarginEnd(3).OnClick(func() { out := copyConditions(conditions); out = append(out[:i], out[i+1:]...); emit(out) })
				})
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			add := button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Size: button.Small, Variant: button.Neutral, Disabled: o.Disabled || len(fields) == 0}).Label(l.Add).Radius(16).MinHeight(30)
			add.Children(func() { ui.Icon(c, icons.Plus()).Size(14, 14); ui.Text(c, l.Add).FontSize(13) })
			if s.target == "" || !s.editing {
				add.Bind(&s.anchor)
			}
			add.OnClick(func() { s.start(Condition{}) })
			if len(conditions) > 0 {
				action(c, l.Clear, button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).FontSize(13).TextColor(c.Theme().TextMuted).OnClick(func() { emit(nil) })
			}
		})
	})
	anchor := c.Resolve(s.anchor)
	if anchor.Valid() {
		c.Key(struct {
			Owner *State
			Epoch uint64
		}{s, s.epoch})
		ui.PopoverBase(c, anchor, &s.editing, func(panel ui.Element) {
			w, _ := c.Size()
			panelWidth := min(float32(300), w-24)
			surface.StylePopover(c, panel).Clip().Width(panelWidth).Padding(8).Gap(8).Radius(16).AttachedOrigin().Label(l.Edit).Disabled(o.Disabled)
			if s.target == "" && anchor.Bounds().X+anchor.Bounds().W-panelWidth >= root.Bounds().X {
				panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
			}
			if !c.Preferences().ReduceMotion {
				panel.Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, ExitDuration: 100 * time.Millisecond, Enter: &ui.Motion{Opacity: 0, Scale: .97}, Exit: &ui.Motion{Opacity: 0, Scale: .98}})
			} else {
				panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
			}
			c.OnShortcut(0, ui.KeyEscape, func() { s.editing = false })
			if s.fieldStage {
				input.Input(c, &s.query, input.InputOptions{Label: l.Field, Placeholder: i18n.Text(c, "filterSearchFields", nil), Icon: icons.Search(), Size: button.Small}).Bind(&s.focus).OnSubmit(func() {
					for _, f := range fields {
						if strings.Contains(strings.ToLower(f.Label), strings.ToLower(s.query)) {
							s.chooseField(f)
							break
						}
					}
				})
				if s.focusPending {
					s.focus.Focus(c)
					s.focusPending = false
				}
				ui.Scroll(c).MaxHeight(240).MinHeight(0).Children(func() {
					ui.Column(c).FillWidth().Gap(2).Children(func() {
						matches := 0
						for _, f := range fields {
							if !strings.Contains(strings.ToLower(f.Label), strings.ToLower(s.query)) {
								continue
							}
							matches++
							c.Key(f.ID)
							button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).FillWidth().Justify(ui.Start).MinHeight(34).Radius(9).Label(l.Field + " " + f.ID).Description(f.Label).Children(func() {
								ui.Icon(c, icons.SlidersHorizontal()).Size(14, 14).TextColor(c.Theme().TextMuted)
								ui.Text(c, f.Label).FontSize(13).Grow(1).MinWidth(0)
								ui.Icon(c, icons.ChevronRight()).Size(14, 14).TextColor(c.Theme().TextMuted)
							}).OnClick(func() {
								s.chooseField(f)
							})
						}
						if matches == 0 {
							ui.Text(c, i18n.Text(c, "filterNoMatchingFields", nil)).FontSize(13).TextColor(c.Theme().TextMuted).Padding(8)
						}
					})
				})
				ui.Row(c).FillWidth().Gap(6).Children(func() {
					if len(conditions) == 0 {
						action(c, l.Clear, button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).Grow(1).OnClick(func() { emit(nil) })
					} else {
						ui.Box(c).Grow(1)
					}
					action(c, l.Cancel, button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() { s.editing = false })
				})
				return
			}
			var clear func()
			if len(conditions) == 0 {
				clear = func() { emit(nil) }
			}
			renderValueEditor(c, s, fields, o, l, clear, func() {
				out := copyConditions(conditions)
				v := clone(s.draft)
				if s.target == "" {
					v.ID = s.nextID(out)
					out = append(out, v)
				} else {
					for i := range out {
						if out[i].ID == s.target {
							out[i] = v
						}
					}
				}
				emit(out)
			})
		})
	}
	return root
}
func renderValueEditor(c *ui.Context, s *State, fields []Field, o Options, l Labels, clear, apply func()) {
	f, found := findField(fields, s.draft.Field)
	if !found {
		f.Label = s.draft.Field
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
		button.IconButton(c, l.Field, icons.ChevronLeft(), button.ButtonStyle{Size: button.Small, Variant: button.Quiet}).OnClick(func() { s.fieldStage = true; s.query = ""; s.focusPending = true })
		ui.Text(c, f.Label).FontSize(13).FontWeight(600).Grow(1).MinWidth(0)
	})
	ops := []picker.SelectOption{}
	for _, op := range f.Operators {
		ops = append(ops, picker.SelectOption{ID: op.ID, Label: op.Label})
	}
	c.Key("operator")
	picker.Select(c, &s.draft.Operator, ops, picker.SelectOptions{Variant: picker.SelectMinimal, Label: l.Operator, Placeholder: l.Operator, OnChange: func() { s.draft.Text = ""; s.draft.Values = nil; s.single = "" }})
	op, _ := findOperator(f, s.draft.Operator)
	if !op.Unary && s.draft.Operator != "" {
		c.Key("value")
		switch f.Kind {
		case Choice:
			ui.Scroll(c).MaxHeight(220).Children(func() {
				ui.RadioGroup(c, func() {
					for _, v := range f.Options {
						c.Key(v.ID)
						row := ui.RadioBase(c, &s.single, v.ID).FillWidth().MinHeight(34).Padding(7, 10).Radius(9).Label(l.Value + " " + v.ID).Description(v.Label).Disabled(o.Disabled || v.Disabled || s.draft.Operator == "").OnChange(func() { s.draft.Text = ""; s.draft.Values = []string{s.single} })
						if row.Hovered() || s.single == v.ID {
							row.Background(c.Theme().SurfaceHover)
						}
						row.Children(func() {
							ui.Text(c, v.Label).FontSize(13).Grow(1).MinWidth(0)
							if s.single == v.ID {
								ui.Icon(c, icons.Check()).Size(14, 14).TextColor(c.Theme().Accent)
							}
						})
					}
				})
			})
		case Multiple:
			choices := []picker.SelectOption{}
			for _, v := range f.Options {
				choices = append(choices, picker.SelectOption{ID: v.ID, Label: v.Label, Disabled: v.Disabled})
			}
			picker.MultiSelect(c, &s.draft.Values, choices, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Label: l.Value, Disabled: s.draft.Operator == "", OnChange: func() { s.draft.Text = "" }}, Removable: true})
		default:
			placeholder := l.Value
			if f.Kind == Date {
				placeholder = "YYYY-MM-DD"
			}
			input.Input(c, &s.draft.Text, input.InputOptions{Label: l.Value, Placeholder: placeholder, Size: button.Small, Disabled: s.draft.Operator == ""}).Bind(&s.focus).OnChange(func() { s.draft.Values = nil }).OnSubmit(func() {
				if issue(fields, s.draft) == "" {
					apply()
				}
			})
			if s.focusPending && s.draft.Operator != "" {
				s.focus.Focus(c)
				s.focusPending = false
			}
		}
	}
	problem := issue(fields, s.draft)
	if s.draft.Operator != "" && problem != "" {
		ui.Text(c, i18n.Text(c, "filter"+problem, nil)).FontSize(12).TextColor(c.Theme().TextMuted).Padding(2, 6)
	}
	ui.Row(c).FillWidth().Justify(ui.End).Gap(6).Padding(6, 0, 0, 0).Children(func() {
		if clear != nil {
			action(c, l.Clear, button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).FontSize(12).Grow(1).Radius(9).OnClick(clear)
		} else {
			ui.Box(c).Grow(1)
		}
		action(c, l.Cancel, button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).Radius(9).OnClick(func() { s.editing = false })
		action(c, l.Apply, button.ButtonStyle{Size: button.Small, Variant: button.Primary, Disabled: o.Disabled || problem != ""}).Radius(9).OnClick(apply)
	})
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
	if len(f.Operators) > 1 && op.ID != f.Operators[0].ID && op.Label != "" {
		value = op.Label + " " + value
	}
	return value
}
func summary(fields []Field, v Condition) string {
	f, ok := findField(fields, v.Field)
	if !ok {
		f.Label = v.Field
	}
	op, _ := findOperator(f, v.Operator)
	return f.Label + " · " + op.Label + " · " + valueSummary(f, v)
}
func action(c *ui.Context, label string, style button.ButtonStyle) ui.Element {
	return button.StyleButton(c, ui.Button(c, label), style)
}
