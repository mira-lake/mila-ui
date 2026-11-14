package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func threadInfoCopy(c *ui.Context, label, value string) {
	b := button.CopyButton(c, label, value, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Size(24, 24).Shrink(0)
	if !b.Hovered() && !b.FocusVisible() {
		b.TextColor(c.Theme().TextMuted)
	}
}

func threadInfoPath(c *ui.Context, value, label string) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
		code := *c.Theme()
		code.Font = "monospace"
		ui.Themed(c, &code).Background(ui.Transparent).Grow(1).MinWidth(0).Children(func() {
			descriptions.PathValue(c, value, descriptions.PathValueOptions{Compact: true})
		})
		threadInfoCopy(c.Key("copy"), label, value)
	})
}

func renderThreadInfoMetadata(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	items := []descriptions.DescriptionItem{
		{ID: "parent", Label: t("Parent"), SingleLine: true, Content: func() {
			field := picker.Select(c, &d.Parent, []picker.SelectOption{{ID: "none", Label: t("NoParent")}, {ID: "review", Label: t("ParentTitle")}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Parent"), Query: &d.ParentQuery})
			if d.Parent == "none" {
				field.TextColor(c.Theme().TextMuted)
			}
		}},
	}
	if d.Parent != "none" {
		items = append(items, descriptions.DescriptionItem{ID: "notify", Label: t("Notify"), SingleLine: true, Content: func() {
			picker.Select(c, &d.Notify, []picker.SelectOption{{ID: "changes", Label: t("OnChanges")}, {ID: "off", Label: t("Off")}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Notify")})
		}})
	}
	items = append(items,
		descriptions.DescriptionItem{ID: "project", Label: t("Project"), SingleLine: true, Value: "atlas-workspace"},
		descriptions.DescriptionItem{ID: "environment", Label: t("Environment"), SingleLine: true, Value: "Worktree"},
		descriptions.DescriptionItem{ID: "machine", Label: t("Machine"), SingleLine: true, Value: "Dev-01"},
		descriptions.DescriptionItem{ID: "directory", Label: t("Directory"), SingleLine: true, Content: func() { threadInfoPath(c, "/workspace/atlas/worktrees/review-markers", t("CopyDirectory")) }},
		descriptions.DescriptionItem{ID: "branch", Label: t("Branch"), SingleLine: true, Content: func() { threadInfoPath(c, "feature/review-markers", t("CopyBranch")) }},
		descriptions.DescriptionItem{ID: "base", Label: t("Base"), SingleLine: true, Content: func() {
			picker.Select(c, &d.Base, []picker.SelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Base"), Query: &d.BaseQuery}).Font("monospace")
		}},
		descriptions.DescriptionItem{ID: "git", Label: t("GitStatus"), SingleLine: true, Content: func() {
			ui.Text(c, fmt.Sprintf("↑ %d   ↓ %d", len(threadInfoCommits), 2)).FontSize(13).FontFeatures("tnum").Tooltip(fmt.Sprintf(t("AheadBehind"), len(threadInfoCommits), 2, d.Base)).Label(fmt.Sprintf(t("AheadBehind"), len(threadInfoCommits), 2, d.Base))
		}},
	)
	if d.Extras {
		items = append(items, descriptions.DescriptionItem{ID: "pr", Label: t("PullRequest"), SingleLine: true, Value: t("PRValue")})
	}
	labelWidth := float32(76)
	if strings.HasPrefix(c.Locale(), "en") {
		labelWidth = 98
	}
	descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: t("Metadata"), Compact: true, LabelWidth: labelWidth, Items: items}).Padding(0, 12, 12).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.5))
}
