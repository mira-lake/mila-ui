package gallery

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
)

type toolCallFileViewMode string

const (
	toolCallFileViewSource toolCallFileViewMode = "source"
	toolCallFileViewDiff   toolCallFileViewMode = "diff"
)

type toolCallFileTarget struct {
	Path     string
	Language string
	Source   string
	Diff     string
	Stats    *card.ToolCallDiffStats
	Mode     toolCallFileViewMode
}

type toolCallFileDrawer struct {
	open       bool
	target     toolCallFileTarget
	mode       string
	scroll     ui.ScrollState
	sourceCode codeblock.CodeBlockState
	diffCode   codeblock.CodeBlockState
}

func (d *toolCallFileDrawer) openTarget(t toolCallFileTarget) {
	if t.Language == "" {
		t.Language = fileLanguageForPath(t.Path)
	}
	mode := t.Mode
	if mode == toolCallFileViewDiff && t.Diff == "" && t.Source != "" {
		mode = toolCallFileViewSource
	}
	if mode == toolCallFileViewSource && t.Source == "" && t.Diff != "" {
		mode = toolCallFileViewDiff
	}
	if mode == "" {
		mode = toolCallFileViewSource
	}
	d.target = t
	d.mode = string(mode)
	d.sourceCode.LineNumbers = true
	d.diffCode.LineNumbers = true
	d.open = true
}

func (d *toolCallFileDrawer) render(c *ui.Context) {
	locale := c.Locale()
	text := func(k string) string { return galleryText(locale, k) }
	t := c.Theme()
	modeLabel := text("callOpenSource")
	if d.mode == string(toolCallFileViewDiff) {
		modeLabel = text("callViewModeDiff")
	}
	surface.Drawer(c.Key("tool-file-drawer"), &d.open, surface.DrawerOptions{
		Title:       d.target.Path,
		Description: modeLabel,
		Side:        surface.DrawerRight,
		Width:       600,
	}, func() {
		hasSource := d.target.Source != ""
		hasDiff := d.target.Diff != ""
		ui.Row(c.Key("bar")).FillWidth().MinWidth(0).Gap(10).AlignItems(ui.Center).Children(func() {
			if hasSource && hasDiff {
				segmented.Segmented(c.Key("mode"), &d.mode, []segmented.SegmentOption{
					{ID: string(toolCallFileViewSource), Label: text("callOpenSource")},
					{ID: string(toolCallFileViewDiff), Label: text("callViewModeDiff")},
				}, segmented.SegmentedOptions{Size: button.Small, Label: text("callFileDrawerView")})
			} else {
				ui.Text(c, modeLabel).FontSize(12).FontWeight(500).TextColor(t.TextMuted)
			}
			if st := d.target.Stats; st != nil && (st.Added > 0 || st.Deleted > 0) {
				ui.Row(c.Key("stats")).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
					if st.Added > 0 {
						ui.Text(c, "+"+strconv.Itoa(st.Added)).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.Success).SingleLine()
					}
					if st.Deleted > 0 {
						ui.Text(c, "−"+strconv.Itoa(st.Deleted)).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(t.Danger).SingleLine()
					}
				})
			}
		})
		if d.mode == string(toolCallFileViewDiff) && hasDiff {
			codeblock.CodeBlock(c.Key("diff-view"), &d.diffCode, d.target.Diff, codeblock.CodeBlockOptions{
				Title: d.target.Path, Language: "diff", Controls: true, Copy: true, MaxHeight: 560,
			})
		} else if hasSource {
			codeblock.CodeBlock(c.Key("source-view"), &d.sourceCode, d.target.Source, codeblock.CodeBlockOptions{
				Title: d.target.Path, Language: d.target.Language, Controls: true, Copy: true, MaxHeight: 560,
			})
		}
	}, nil, &d.scroll)
}

func fileLanguageForPath(path string) string {
	if l := editor.LanguageFor(path); l != nil {
		return l.Name
	}
	return ""
}

func countTextLines(content string) int {
	if content == "" {
		return 0
	}
	trimmed := strings.TrimSuffix(content, "\n")
	if trimmed == "" {
		return 0
	}
	return 1 + strings.Count(trimmed, "\n")
}

func countDiffStats(diffText string) *card.ToolCallDiffStats {
	var added, deleted int
	for line := range strings.SplitSeq(diffText, "\n") {
		switch {
		case strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---") || strings.HasPrefix(line, "@@"):
			continue
		case strings.HasPrefix(line, "+"):
			added++
		case strings.HasPrefix(line, "-"):
			deleted++
		}
	}
	if added == 0 && deleted == 0 {
		return nil
	}
	return &card.ToolCallDiffStats{Added: added, Deleted: deleted}
}

func changeDiffStats(changeType, diffText, content string) *card.ToolCallDiffStats {
	switch changeType {
	case "add":
		if n := countTextLines(content); n > 0 {
			return &card.ToolCallDiffStats{Added: n}
		}
	case "delete":
		if n := countTextLines(content); n > 0 {
			return &card.ToolCallDiffStats{Deleted: n}
		}
	}
	return countDiffStats(diffText)
}

func itemDiffStats(i *sessionItem) *card.ToolCallDiffStats {
	if i == nil || i.Type != "FileChange" || len(i.Changes) == 0 {
		return nil
	}
	var total card.ToolCallDiffStats
	for _, change := range i.Changes {
		if st := changeDiffStats(change.Type, change.Diff, change.Content); st != nil {
			total.Added += st.Added
			total.Deleted += st.Deleted
		}
	}
	if total.Added == 0 && total.Deleted == 0 {
		return nil
	}
	return &total
}

func reconstructSourceFromDiff(diffText string) string {
	var b strings.Builder
	started := false
	for line := range strings.SplitSeq(diffText, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") ||
			strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++") ||
			strings.HasPrefix(line, "*** "):
			continue
		case strings.HasPrefix(line, "@@"):
			started = true
			continue
		case !started:
			continue
		case strings.HasPrefix(line, "-"):
			continue
		case strings.HasPrefix(line, "+") || strings.HasPrefix(line, " "):
			b.WriteString(line[1:])
			b.WriteByte('\n')
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func combinedItemDiff(i *sessionItem) string {
	if i == nil || len(i.Changes) == 0 {
		return ""
	}
	paths := slices.Sorted(maps.Keys(i.Changes))
	var b strings.Builder
	for idx, path := range paths {
		change := i.Changes[path]
		if idx > 0 {
			b.WriteString("\n\n")
		}
		if change.Diff != "" {
			b.WriteString(change.Diff)
		} else if change.Type == "add" && change.Content != "" {
			b.WriteString("+++ " + path + "\n")
			for line := range strings.SplitSeq(strings.TrimSuffix(change.Content, "\n"), "\n") {
				b.WriteString("+" + line + "\n")
			}
		} else if change.Type == "delete" && change.Content != "" {
			b.WriteString("--- " + path + "\n")
			for line := range strings.SplitSeq(strings.TrimSuffix(change.Content, "\n"), "\n") {
				b.WriteString("-" + line + "\n")
			}
		}
	}
	return b.String()
}

func makeFileDiffAction(locale, path string, onOpen func()) *card.ToolCallAction {
	if onOpen == nil {
		return nil
	}
	label := galleryText(locale, "callOpenDiff")
	if path != "" {
		label += " · " + path
	}
	return &card.ToolCallAction{
		Icon:    icons.FileDiff(),
		Label:   label,
		Tooltip: galleryText(locale, "callOpenDiff"),
		OnClick: onOpen,
	}
}

func fileCodeBlockActions(openFile func(toolCallFileTarget), target toolCallFileTarget) func(*ui.Context) {
	if openFile == nil {
		return nil
	}
	return func(c *ui.Context) {
		locale := c.Locale()
		if target.Source != "" {
			label := galleryText(locale, "callOpenFile") + " · " + target.Path
			src := target
			src.Mode = toolCallFileViewSource
			button.IconButton(c.Key("open-file"), label, icons.FileText(), button.ButtonStyle{
				Variant: button.Quiet, Size: button.Small,
			}).Size(24, 24).Tooltip(galleryText(locale, "callOpenFile")).OnClick(func() { openFile(src) })
		}
		if target.Diff != "" {
			label := galleryText(locale, "callOpenDiff") + " · " + target.Path
			diff := target
			diff.Mode = toolCallFileViewDiff
			button.IconButton(c.Key("open-diff"), label, icons.FileDiff(), button.ButtonStyle{
				Variant: button.Quiet, Size: button.Small,
			}).Size(24, 24).Tooltip(galleryText(locale, "callOpenDiff")).OnClick(func() { openFile(diff) })
		}
	}
}
