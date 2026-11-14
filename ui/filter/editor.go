package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
)

// Labels localizes component actions. Empty labels use library locale defaults.
type Labels struct{ Add, Clear, Apply, Cancel, Remove, Edit, Field, Operator, Value, All, Empty, Invalid string }

// Options configures a controlled editor. Scope identifies the host dataset;
// Revision must advance on explicit host replacement even when values are equal.
// OnChange receives a detached full snapshot only for Apply, Remove and Clear.
// The host must accept it into conditions synchronously. Rendering, external
// changes, field refreshes and draft editing never call OnChange.
type Options struct {
	Scope             string
	Revision          uint64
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

// Editor builds a keyed native condition editor. Key before calling and keep
// state stable. Committed rows remain visible even if their vocabulary expires.
// A draft is never included in conditions until explicit valid Apply.
func Editor(c *ui.Context, s *State, conditions []Condition, fields []Field, o Options) ui.Element {
	s.sync(o.Scope, o.Revision, conditions)
	l := labels(c, o.Labels)
	emit := func(v []Condition) {
		s.editing = false
		if o.OnChange != nil {
			o.OnChange(copyConditions(v))
		}
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12).Disabled(o.Disabled)
	root.Children(func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, l.All).FontSize(theme.FontBody).FontWeight(600).Grow(1)
			action(c, l.Add, button.ButtonStyle{Size: button.Small, Variant: button.Neutral, Disabled: o.Disabled || len(fields) == 0}).OnClick(func() { s.start(Condition{}) })
			action(c, l.Clear, button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled || (len(conditions) == 0 && !s.editing)}).OnClick(func() { emit(nil) })
		})
		if len(conditions) == 0 {
			ui.Text(c, l.Empty).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
		}
		occurrences := map[string]int{}
		for i, v := range conditions {
			occurrences[v.ID]++
			c.Key(struct {
				ID         string
				Occurrence int
			}{v.ID, occurrences[v.ID]})
			ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
				text := summary(fields, v)
				if issue(fields, v) != "" {
					text = l.Invalid + " · " + text
				}
				ui.Text(c, text).Grow(1).MinWidth(0).FontSize(theme.FontBody).LineHeight(1.5)
				action(c, l.Edit, button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).Label(l.Edit + " " + v.ID).OnClick(func() { s.start(v) })
				action(c, "×", button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).Label(l.Remove + " " + v.ID).OnClick(func() { out := copyConditions(conditions); out = append(out[:i], out[i+1:]...); emit(out) })
			})
		}
		if !s.editing {
			return
		}
		c.Key(struct {
			Name  string
			Epoch uint64
		}{"draft", s.epoch})
		ui.Column(c).FillWidth().MinWidth(0).Padding(12).Gap(12).Background(c.Theme().Surface).Border(1, c.Theme().Border).Radius(c.Theme().Radius).Children(func() {
			c.OnShortcut(0, ui.KeyEscape, func() { s.editing = false })
			controls := func() {
				fieldOptions := make([]picker.SelectOption, 0, len(fields))
				for _, f := range fields {
					fieldOptions = append(fieldOptions, picker.SelectOption{ID: f.ID, Label: f.Label})
				}
				group := func(key, label string, body func()) {
					c.Key(key)
					col := ui.Column(c).MinWidth(0).Gap(6)
					if o.Stacked {
						col.FillWidth()
					} else {
						col.Grow(1).Basis(150)
					}
					col.Children(func() { ui.Text(c, label).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted); body() })
				}
				group("field", l.Field, func() {
					picker.Select(c, &s.draft.Field, fieldOptions, picker.SelectOptions{Label: l.Field, OnChange: func() { s.draft.Operator = ""; s.draft.Text = ""; s.draft.Values = nil; s.single = "" }})
				})
				f, _ := findField(fields, s.draft.Field)
				ops := []picker.SelectOption{}
				for _, op := range f.Operators {
					ops = append(ops, picker.SelectOption{ID: op.ID, Label: op.Label})
				}
				group("operator", l.Operator, func() {
					picker.Select(c, &s.draft.Operator, ops, picker.SelectOptions{Label: l.Operator, Disabled: s.draft.Field == "", OnChange: func() { s.draft.Text = ""; s.draft.Values = nil; s.single = "" }})
				})
				op, _ := findOperator(f, s.draft.Operator)
				if !op.Unary {
					group("value", l.Value, func() {
						choices := []picker.SelectOption{}
						for _, v := range f.Options {
							choices = append(choices, picker.SelectOption{ID: v.ID, Label: v.Label, Disabled: v.Disabled})
						}
						switch f.Kind {
						case Choice:
							picker.Select(c, &s.single, choices, picker.SelectOptions{Label: l.Value, OnChange: func() { s.draft.Text = ""; s.draft.Values = []string{s.single} }})
						case Multiple:
							picker.MultiSelect(c, &s.draft.Values, choices, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Label: l.Value, OnChange: func() { s.draft.Text = "" }}, Removable: true})
						default:
							placeholder := ""
							if f.Kind == Date {
								placeholder = "YYYY-MM-DD"
							}
							input.Input(c, &s.draft.Text, input.InputOptions{Label: l.Value, Placeholder: placeholder, Disabled: s.draft.Operator == ""}).OnChange(func() { s.draft.Values = nil })
						}
					})
				}
			}
			if o.Stacked {
				ui.Column(c).FillWidth().Gap(10).Children(controls)
			} else {
				ui.Row(c).FillWidth().Wrap().Gap(12).Children(controls)
			}
			problem := issue(fields, s.draft)
			if problem != "" {
				ui.Text(c, i18n.Text(c, "filter"+problem, nil)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}
			ui.Row(c).Wrap().Gap(8).Children(func() {
				action(c, l.Apply, button.ButtonStyle{Size: button.Small, Variant: button.Primary, Disabled: o.Disabled || problem != ""}).OnClick(func() {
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
				action(c, l.Cancel, button.ButtonStyle{Size: button.Small, Variant: button.Quiet, Disabled: o.Disabled}).OnClick(func() { s.editing = false })
			})
		})
	})
	return root
}
func summary(fields []Field, v Condition) string {
	f, ok := findField(fields, v.Field)
	if !ok {
		f.Label = v.Field
	}
	op, ok := findOperator(f, v.Operator)
	if !ok {
		op.Label = v.Operator
	}
	parts := []string{f.Label, op.Label}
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
	return strings.Join(parts, " · ")
}

func action(c *ui.Context, label string, style button.ButtonStyle) ui.Element {
	return button.StyleButton(c, ui.Button(c, label), style)
}
