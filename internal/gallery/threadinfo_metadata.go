package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func threadInfoCopy(c *ui.Context, label, value string) ui.Element {
	b := button.CopyButton(c, label, value, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Size(24, 24).Shrink(0)
	if !b.Hovered() && !b.FocusVisible() {
		b.TextColor(c.Theme().TextMuted)
	}
	return b
}

func threadInfoPath(c *ui.Context, value, label string) {
	row := ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center)
	row.Children(func() {
		code := *c.Theme()
		code.Font = theme.TokensOf(c).Typography.MonoFont
		ui.Themed(c, &code).Background(ui.Transparent).Grow(1).MinWidth(0).Children(func() {
			descriptions.PathValue(c, value, descriptions.PathValueOptions{Compact: true})
		})
		action := threadInfoCopy(c.Key("copy"), label, value)
		if !row.Hovered() && !row.FocusWithin() {
			// Unlike a navigation row, this read-only field has no keyboard
			// stop that can reveal the action first. Keep the button tabbable.
			action.Opacity(0)
		}
	})
}

// Both supplied refs resolve to the same revision; the panel does no Git I/O.
var threadInfoComparison = struct {
	Revision string
	Behind   int
}{Revision: "a71c9e2", Behind: 2}

func threadInfoComparisonLabel(language, ref string) string {
	return fmt.Sprintf(threadInfoText(language, "AheadBehind"), len(threadInfoCommits), threadInfoComparison.Behind, ref+" · "+threadInfoComparison.Revision)
}

func renderThreadInfoMetadata(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	items := []descriptions.DescriptionItem{
		{ID: "parent", Label: t("Parent"), SingleLine: true, Content: func() {
			field := picker.Select(c, &d.Parent, []picker.SelectOption{{ID: "none", Label: t("NoParent")}, {ID: "review", Label: t("ParentTitle")}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Parent"), Query: &d.ParentQuery}).MarginStart(selectMinimalLeadingInset)
			if d.Parent == "none" {
				field.TextColor(c.Theme().TextMuted)
			}
		}},
	}
	if d.Parent != "none" {
		items = append(items, descriptions.DescriptionItem{ID: "notify", Label: t("Notify"), SingleLine: true, Content: func() {
			picker.Select(c, &d.Notify, []picker.SelectOption{{ID: "changes", Label: t("OnChanges")}, {ID: "off", Label: t("Off")}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Notify")}).MarginStart(selectMinimalLeadingInset)
		}})
	}
	items = append(items,
		descriptions.DescriptionItem{ID: "project", Label: t("Project"), SingleLine: true, Value: "atlas-workspace"},
		descriptions.DescriptionItem{ID: "environment", Label: t("Environment"), SingleLine: true, Value: "Worktree"},
		descriptions.DescriptionItem{ID: "machine", Label: t("Machine"), SingleLine: true, Value: "Dev-01"},
		descriptions.DescriptionItem{ID: "directory", Label: t("Directory"), SingleLine: true, Content: func() { threadInfoPath(c, "/workspace/atlas/worktrees/review-markers", t("CopyDirectory")) }},
		descriptions.DescriptionItem{ID: "branch", Label: t("Branch"), SingleLine: true, Content: func() { threadInfoPath(c, "feature/review-markers", t("CopyBranch")) }},
		descriptions.DescriptionItem{ID: "base", Label: t("Base"), SingleLine: !strings.HasPrefix(c.Locale(), "en"), Content: func() {
			picker.Select(c, &d.Base, []picker.SelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Base"), Query: &d.BaseQuery}).Font(theme.TokensOf(c).Typography.MonoFont).MarginStart(selectMinimalLeadingInset)
		}},
		descriptions.DescriptionItem{ID: "git", Label: t("GitStatus"), SingleLine: true, Content: func() {
			ui.Text(c, fmt.Sprintf("↑ %d   ↓ %d", len(threadInfoCommits), threadInfoComparison.Behind)).FontSize(13).FontFeatures("tnum").Tooltip(threadInfoComparisonLabel(c.Locale(), d.Base)).Label(threadInfoComparisonLabel(c.Locale(), d.Base))
		}},
	)
	if d.Extras {
		items = append(items, descriptions.DescriptionItem{ID: "pr", Label: t("PullRequest"), SingleLine: true, Value: t("PRValue")})
	}
	labelWidth := float32(76)
	if strings.HasPrefix(c.Locale(), "en") {
		labelWidth = 132
	}
	descriptions.Descriptions(c, descriptions.Options{Label: t("Metadata"), Compact: true, LabelWidth: labelWidth, Items: items}).Padding(0, 12, 12).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.5))
}
