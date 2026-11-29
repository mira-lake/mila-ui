package gallery

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func renderThreadInfoGit(c *ui.Context, d *threadInfoModel) {
	ui.Column(c.Key("git")).FillWidth().MinWidth(0).
		Role(ui.RoleGroup).Label("Git").
		BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Mix(c.Theme().Surface, .45)).
		Children(func() {
			ui.Text(c, "Git").FontSize(12).FontWeight(500).TextColor(c.Theme().TextMuted).Padding(10, 12, 0)
			if d.Extras {
				renderThreadInfoForks(c, d)
			}
			renderThreadInfoCommits(c, d)
			renderThreadInfoFileSection(c, d, "files", threadInfoText(c.Locale(), "FilesChanged"), threadInfoText(c.Locale(), "CommittedStats"), threadInfoCommittedFiles)
			if d.Extras {
				renderThreadInfoUncommitted(c, d)
			}
		})
}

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
	d.section(c, "forks", title, len(items), nil, func() { d.rows(c, "forks", title, items, false, threadInfoTimestampWidth(c, d, 4)) }).BorderWidth(0)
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
	}).BorderWidth(0)
}

func renderThreadInfoFileSection(c *ui.Context, d *threadInfoModel, id, title, statsLabel string, files []threadInfoFile) {
	added, deleted := threadInfoFileTotals(files)
	d.section(c, id, title, len(files), func() {
		// Align the header totals with the shared R - 47 right column edge
		// (header 4 + card actions 8 + row 31 + stats 4 = 47) and center on the title row.
		ui.Row(c).AlignItems(ui.Center).PaddingEnd(31).Children(func() { threadInfoFileStats(c, added, deleted, statsLabel, false) })
	}, func() {
		renderThreadInfoFiles(c, d, id, files)
	}).BorderWidth(0)
}

func threadInfoFileStats(c *ui.Context, added, deleted uint64, label string, interactive bool) {
	variant := diffviewer.StatsNumbers
	if interactive {
		variant = diffviewer.StatsCompact
	}
	stats := diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
		Added: added, Deleted: deleted, Status: diffviewer.StatsComplete,
		Variant: variant, Label: label, CountWidth: 32,
	}).Padding(0, 4).BorderWidth(0)
	if interactive {
		stats.Height(24)
	}
}

func renderThreadInfoUncommitted(c *ui.Context, d *threadInfoModel) {
	renderThreadInfoFileSection(c, d, "uncommitted", threadInfoText(c.Locale(), "Uncommitted"), threadInfoText(c.Locale(), "WorkingStats"), threadInfoWorkingFiles)
}

func renderThreadInfoAutomations(c *ui.Context, d *threadInfoModel) {
	label := threadInfoText(c.Locale(), "Automations")
	d.section(c, "automations", label, 1, nil, func() {
		d.rows(c, "automations", label, []list.Item{{ID: "nightly-review", Title: threadInfoText(c.Locale(), "AutomationTitle"), Context: threadInfoText(c.Locale(), "AutomationNext"), Icon: icons.Clock()}}, false, 0)
	})
}
