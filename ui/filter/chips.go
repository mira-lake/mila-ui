package filter

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type conditionKey struct {
	ID         string
	Occurrence int
}

func renderFilterChips(c *ui.Context, s *State, conditions []Condition, fields []Field, problems []*conditionIssue, l Labels, tok theme.Tokens, mutation mutationKey, narrow, effectiveDisabled, canChange, keepActionFocus bool, emit func([]Condition, string, conditionKey)) ui.Element {
	var focusAction ui.Element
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
				ui.Text(c, l.Empty).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted)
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
			chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(filterControlHeight).AlignItems(ui.Center).Gap(5).Padding(2, 4).PaddingStart(padStart).Radius(tok.Radius.Small).Border(1, tok.Border.Subtle).Background(tok.Surface.Raised).Tooltip(description)
			if !invalid {
				tok.Shadow.Subtle.Apply(chip)
			}
			if !motion.Reduced(c, false) {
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
				ui.RichText(c, ui.Span{Text: f.Label + " · ", Color: tok.Text.Muted, Weight: 400}, ui.Span{Text: value, Color: tok.Text.Primary, Weight: 500}).FontSize(tok.Typography.Label).MinWidth(0).Shrink(1).LineHeight(1.3)
				removeBtn := ui.ButtonBase(c.Key(mutation)).Label(l.Remove+" "+f.Label+": "+value).Description(description).Size(20, 20).Radius(tok.Radius.Small).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Disabled(effectiveDisabled || !canChange)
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
	return focusAction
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
