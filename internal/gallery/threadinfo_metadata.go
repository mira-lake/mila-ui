package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func threadInfoCopy(c *ui.Context, label, value string) {
	button.CopyButton(c, label, value, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: true}}).Size(24, 24).Shrink(0)
}

func threadInfoPath(c *ui.Context, value, label string) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
		descriptions.PathValue(c, value, descriptions.PathValueOptions{Compact: true}).Grow(1)
		threadInfoCopy(c.Key("copy"), label, value)
	})
}

func renderThreadInfoMetadata(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	items := []descriptions.DescriptionItem{
		{ID: "parent", Label: t("Parent"), Icon: icons.User(), SingleLine: true, Content: func() {
			picker.Select(c, &d.Parent, []picker.SelectOption{{ID: "none", Label: t("NoParent")}, {ID: "review", Label: t("ParentTitle")}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Parent"), Query: &d.ParentQuery})
		}},
	}
	if d.Parent != "none" {
		items = append(items, descriptions.DescriptionItem{ID: "notify", Label: t("Notify"), Icon: icons.Bell(), SingleLine: true, Content: func() {
			picker.Select(c, &d.Notify, []picker.SelectOption{{ID: "changes", Label: t("OnChanges")}, {ID: "off", Label: t("Off")}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Notify")})
		}})
	}
	items = append(items,
		descriptions.DescriptionItem{ID: "project", Label: t("Project"), Icon: icons.Folder(), SingleLine: true, Value: "atlas-workspace"},
		descriptions.DescriptionItem{ID: "environment", Label: t("Environment"), Icon: icons.GitFork(), SingleLine: true, Value: "Worktree"},
		descriptions.DescriptionItem{ID: "machine", Label: t("Machine"), Icon: icons.Laptop(), SingleLine: true, Value: "Dev-01"},
		descriptions.DescriptionItem{ID: "directory", Label: t("Directory"), Icon: icons.FolderOpen(), SingleLine: true, Content: func() { threadInfoPath(c, "/workspace/atlas/worktrees/review-markers", t("CopyDirectory")) }},
		descriptions.DescriptionItem{ID: "branch", Label: t("Branch"), Icon: icons.GitBranch(), SingleLine: true, Content: func() { threadInfoPath(c, "feature/review-markers", t("CopyBranch")) }},
		descriptions.DescriptionItem{ID: "base", Label: t("Base"), Icon: icons.GitMerge(), SingleLine: true, Content: func() {
			picker.Select(c, &d.Base, []picker.SelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}}, picker.SelectOptions{Variant: picker.SelectMinimal, Label: t("Base"), Query: &d.BaseQuery})
		}},
		descriptions.DescriptionItem{ID: "git", Label: t("GitStatus"), Icon: icons.GitCommit(), SingleLine: true, Value: fmt.Sprintf(t("AheadBehind"), len(threadInfoCommits), 2, d.Base)},
	)
	if d.Extras {
		items = append(items, descriptions.DescriptionItem{ID: "pr", Label: t("PullRequest"), Icon: icons.GitPullRequest(), SingleLine: true, Value: t("PRValue")})
	}
	labelWidth := float32(88)
	if strings.HasPrefix(c.Locale(), "en") {
		labelWidth = 120
	}
	descriptions.Descriptions(c, descriptions.DescriptionsOptions{Label: t("Metadata"), Compact: true, LabelWidth: labelWidth, Items: items}).Padding(0, 6, 10).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.6))
}
