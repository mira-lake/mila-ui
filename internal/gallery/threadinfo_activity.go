package gallery

import (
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
		threadInfoFileStats(c, added, deleted, statsLabel, false)
	}, func() {
		ink := c.Theme().Border
		ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Stretch).Children(func() {
			ui.Box(c).Width(14).Shrink(0).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + r.W/2 - .5, Y: r.Y, W: 1, H: r.H}, ink, 0)
			})
			ui.Column(c).Grow(1).MinWidth(0).Children(func() { renderThreadInfoFiles(c, d, id, files) })
		})
	}).BorderWidth(0)
}

type threadInfoFileGroup struct {
	directory string
	files     []threadInfoFile
}

type threadInfoFileList struct {
	native ui.ListState
	cursor int
}

type threadInfoFileRow struct {
	directory string
	file      threadInfoFile
}

// Keep supplied directory and file order while showing each directory once.
func threadInfoFileGroups(files []threadInfoFile) []threadInfoFileGroup {
	var groups []threadInfoFileGroup
	indices := make(map[string]int)
	for _, file := range files {
		directory := path.Dir(file.Path)
		index, exists := indices[directory]
		if !exists {
			index = len(groups)
			indices[directory] = index
			groups = append(groups, threadInfoFileGroup{directory: directory})
		}
		groups[index].files = append(groups[index].files, file)
	}
	return groups
}

func renderThreadInfoFiles(c *ui.Context, d *threadInfoModel, id string, files []threadInfoFile) {
	state := d.FileLists[id]
	if state == nil {
		state = &threadInfoFileList{}
		d.FileLists[id] = state
	}
	groups := threadInfoFileGroups(files)
	rows := make([]threadInfoFileRow, 0, len(files)+len(groups))
	state.cursor = -1
	for _, group := range groups {
		rows = append(rows, threadInfoFileRow{directory: group.directory})
		for _, file := range group.files {
			if file.Path == d.Selected[id] {
				state.cursor = len(rows)
			}
			rows = append(rows, threadInfoFileRow{file: file})
		}
	}
	state.native.Selected = &state.cursor
	state.native.Header = func(i int) bool { return rows[i].directory != "" }
	state.native.Label = func(i int) string {
		if rows[i].directory != "" {
			return rows[i].directory + "/"
		}
		return path.Base(rows[i].file.Path)
	}
	t := c.Theme()
	quiet := *t
	quiet.Accent, quiet.AccentText = t.Surface.Mix(t.Accent, .14), t.Text
	quiet.InactiveAccent = t.SurfaceHover
	// One native list keeps arrow-key movement continuous across directory
	// headers, which are skipped by selection and introduce no extra Tab stops.
	ui.Themed(c.Key(id), &quiet).Background(ui.Transparent).FillWidth().MinWidth(0).
		Height(float32(len(files)*28 + len(groups)*24)).Children(func() {
		native := ui.List(c, &state.native, len(rows)).Fill().MinWidth(0).
			Label(threadInfoText(c.Locale(), "FilesChanged")).
			ItemKey(func(i int) any {
				if rows[i].directory != "" {
					return "directory:" + rows[i].directory
				}
				return rows[i].file.Path
			})
		native.Rows(func(r ui.ListRow) {
			entry := rows[r.Index]
			if entry.directory != "" {
				ui.Row(r.Context).Height(24).FillWidth().MinWidth(0).PaddingStart(20).AlignItems(ui.Center).Children(func() {
					ui.Text(r.Context, entry.directory+"/").Font("monospace").FontSize(12).TextColor(t.TextMuted).
						FillWidth().MinWidth(0).SingleLine().Ellipsis("…").Tooltip(entry.directory + "/")
				})
				return
			}
			file := entry.file
			ui.Themed(r.Context, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
				list.Row(r.Context, list.Item{ID: file.Path, Title: path.Base(file.Path), Icon: icons.File(), Trailing: func(c *ui.Context) {
					threadInfoFileStats(c, file.Added, file.Deleted, file.Path, true)
				}}, list.RowOptions{Flush: true, Selected: r.Selected(), TrailingWidth: 76})
			})
		})
		native.OnChange(func() {
			if state.cursor >= 0 && state.cursor < len(rows) && rows[state.cursor].directory == "" {
				d.Selected[id] = rows[state.cursor].file.Path
			}
		})
	})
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
	renderThreadInfoFileSection(c, d, "uncommitted", threadInfoText(c.Locale(), "Uncommitted"), threadInfoText(c.Locale(), "WorkingStats"), threadInfoWorkingFiles)
}

func renderThreadInfoAutomations(c *ui.Context, d *threadInfoModel) {
	label := threadInfoText(c.Locale(), "Automations")
	d.section(c, "automations", label, 1, nil, func() {
		d.rows(c, "automations", label, []list.Item{{ID: "nightly-review", Title: threadInfoText(c.Locale(), "AutomationTitle"), Context: threadInfoText(c.Locale(), "AutomationNext"), Icon: icons.Clock()}}, false, 0)
	})
}
