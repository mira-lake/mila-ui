package filter

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderFilterChips(c *ui.Context, env *filterFrame, tok theme.Tokens, mutation string, narrow, canChange, keepActionFocus, reduceMotion bool) ui.Element {
	var focusAction ui.Element
	chips := ui.Row(c).Wrap().MinWidth(0).Gap(6).AlignItems(ui.Center)
	if narrow {
		chips.FillWidth()
	} else {
		chips.Grow(1).Basis(0)
	}
	projected := filtercore.ProjectChips(&env.fields, &env.conditions, localizedIssue(c, filtercore.IssueUnavailableValue), &env.s.core.Scratch)
	chips.Children(func() {
		if len(projected) == 0 {
			ui.Row(c).MinHeight(filterControlHeight).AlignItems(ui.Center).Gap(6).Padding(0, 4).Children(func() {
				ui.Icon(c, icons.ListFilter()).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, env.labels.Empty).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted)
			})
		}
		for i := range projected {
			chipData := &projected[i]
			key := chipData.Key
			c.Key("cond:" + key.ID + ":" + strconv.Itoa(key.Occurrence))
			var fieldIcon *ui.SVG
			if chipData.FieldIndex >= 0 {
				fieldIcon = env.fields[chipData.FieldIndex].Icon
			}
			fieldLabel := chipData.FieldLabel
			description := fieldLabel + " · " + chipData.RawSummary
			value := chipData.DisplaySummary
			invalid := chipData.Issue != nil
			if invalid {
				description = localizedIssue(c, chipData.Issue) + ": " + description
			}
			hasLeadingGlyph := invalid || fieldIcon != nil
			padStart := float32(10)
			if hasLeadingGlyph {
				padStart = 8
			}
			chip := ui.Row(c).MaxWidthPercent(100).MinWidth(0).MinHeight(filterControlHeight).AlignItems(ui.Center).Gap(5).Padding(2, 4).PaddingStart(padStart).Radius(tok.Radius.Small).Border(1, tok.Border.Subtle).Background(tok.Surface.Raised).Tooltip(description)
			if !invalid {
				tok.Shadow.Subtle.Apply(chip)
			}
			if !motion.Reduced(c, reduceMotion) {
				chip.Transition(ui.ElementTransition{Duration: theme.DurationNormal, Position: true, Enter: &ui.Motion{Opacity: 0, Collapse: true}, Exit: &ui.Motion{Opacity: 0, Collapse: true}})
			} else {
				chip.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
			}
			if invalid {
				chip.Background(tok.Status.Danger.Surface).BorderColor(tok.Status.Danger.Border)
			} else if chip.Hovered() && !env.effectiveDisabled {
				chip.BorderColor(tok.Border.Control)
			}
			chip.Children(func() {
				if invalid {
					ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(tok.Status.Danger.Mark).Shrink(0).AccessHidden(true)
				} else if fieldIcon != nil {
					ui.Icon(c, fieldIcon).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				}
				ui.RichText(c, ui.Span{Text: fieldLabel + " · ", Color: tok.Text.Muted, Weight: 400}, ui.Span{Text: value, Color: tok.Text.Primary, Weight: 500}).FontSize(tok.Typography.Label).MinWidth(0).Shrink(1).LineHeight(1.3)
				removeBtn := button.IconButton(c.Key(mutation), env.labels.Remove+" "+fieldLabel+": "+value, icons.X(), button.Style{
					Variant: button.Quiet, Size: button.Mini, Disabled: env.effectiveDisabled || !canChange,
				}).Description(description)
				if key == env.s.core.FocusRemove || (keepActionFocus && chip.FocusWithin()) {
					focusAction = removeBtn
				}
				removeBtn.OnClick(func() {
					env.removeCondition(c, key, fieldLabel)
				})
			})
		}
	})
	return focusAction
}
