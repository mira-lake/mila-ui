package gallery

import (
	"fmt"
	"math"
	"path"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func threadInfoTimestamp(c *ui.Context, d *threadInfoModel, minutes int) {
	timer.RelativeTime(c, timer.RelativeTimeOptions{Time: d.Now.Add(-time.Duration(minutes) * time.Minute), Now: d.Now, Label: threadInfoText(c.Locale(), "Updated")})
}

// Match RelativeTime's 12-DIP medium tabular label, four-DIP button insets,
// and one-DIP border on each side (transparent in the quiet face).
// Measure before constructing the list so every timestamp shares one right edge.
func threadInfoTimestampWidth(c *ui.Context, d *threadInfoModel, minutes int) float32 {
	value := timer.FormatRelativeTime(d.Now.Add(-time.Duration(minutes)*time.Minute), d.Now, c.Locale())
	width, _ := c.MeasureText(0, ui.Span{Text: value, Font: c.Theme().Font, Size: theme.FontCaption, Weight: 500, Features: "tnum"})
	return float32(math.Ceil(float64(width))) + 10
}

func renderThreadInfoForks(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	title := t("Forks")
	items := []list.Item{{ID: "comparison", Title: t("ForkTitle"), Icon: icons.GitFork(), Trailing: func(c *ui.Context) { threadInfoTimestamp(c, d, 4) }}}
	d.section(c, "forks", title, len(items), nil, func() { d.rows(c, "forks", title, items, false, threadInfoTimestampWidth(c, d, 4)) })
}

func renderThreadInfoCommits(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	items := make([]list.Item, 0, len(threadInfoCommits))
	timeWidth := float32(0)
	for _, commit := range threadInfoCommits {
		timeWidth = max(timeWidth, threadInfoTimestampWidth(c, d, commit.Minutes))
		items = append(items, list.Item{ID: commit.SHA, Title: t(commit.Title), Trailing: func(c *ui.Context) { threadInfoTimestamp(c, d, commit.Minutes) }, Actions: func(c *ui.Context) { threadInfoCopy(c, t("CopySHA"), commit.SHA) }})
	}
	d.section(c, "commits", t("Commits"), len(items), nil, func() {
		d.rows(c, "commits", t("Commits"), items, true, timeWidth)
		added, deleted := threadInfoFileTotals(threadInfoCommittedFiles)
		files := ui.Column(c).FillWidth().MinWidth(0).Gap(4).Margin(8, 0, 0).MarginStart(7).PaddingStart(12).
			BorderWidth(0, 0, 0, 1).BorderColor(c.Theme().Border)
		if c.Direction() == ui.RightToLeft {
			files.BorderWidth(0, 1, 0, 0)
		}
		files.Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Height(28).PaddingStart(20).AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Text(c, fmt.Sprintf("%s %d", t("FilesChanged"), len(threadInfoCommittedFiles))).FontSize(12).FontWeight(500).TextColor(c.Theme().TextMuted).Grow(1).MinWidth(0).SingleLine()
				threadInfoFileStats(c, added, deleted, t("CommittedStats"), false)
			})
			renderThreadInfoFiles(c, d, "files", threadInfoCommittedFiles)
		})
	})
}

func renderThreadInfoFiles(c *ui.Context, d *threadInfoModel, id string, files []threadInfoFile) {
	items := make([]list.Item, 0, len(files))
	for _, file := range files {
		items = append(items, list.Item{ID: file.Path, Title: path.Base(file.Path), Context: path.Dir(file.Path) + "/", Icon: icons.File(), Trailing: func(c *ui.Context) {
			threadInfoFileStats(c, file.Added, file.Deleted, file.Path, true)
		}})
	}
	d.rows(c, id, threadInfoText(c.Locale(), "FilesChanged"), items, false, 76)
}

func threadInfoFileStats(c *ui.Context, added, deleted uint64, label string, interactive bool) {
	variant := diffviewer.StatsNumbers
	if interactive {
		variant = diffviewer.StatsCompact
	}
	diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
		Added: added, Deleted: deleted, Status: diffviewer.StatsComplete,
		Variant: variant, Label: label, CountWidth: 32,
	}).Padding(0, 4).BorderWidth(0).Height(24)
}

func renderThreadInfoUncommitted(c *ui.Context, d *threadInfoModel) {
	d.section(c, "uncommitted", threadInfoText(c.Locale(), "Uncommitted"), len(threadInfoWorkingFiles), nil, func() {
		added, deleted := threadInfoFileTotals(threadInfoWorkingFiles)
		ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
			threadInfoFileStats(c, added, deleted, threadInfoText(c.Locale(), "WorkingStats"), false)
		})
		renderThreadInfoFiles(c, d, "working-files", threadInfoWorkingFiles)
	})
}

func renderThreadInfoAutomations(c *ui.Context, d *threadInfoModel) {
	label := threadInfoText(c.Locale(), "Automations")
	d.section(c, "automations", label, 1, nil, func() {
		d.rows(c, "automations", label, []list.Item{{ID: "nightly-review", Title: threadInfoText(c.Locale(), "AutomationTitle"), Context: threadInfoText(c.Locale(), "AutomationNext"), Icon: icons.Clock()}}, false, 0)
	})
}
