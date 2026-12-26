package gallery

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	open       *ui.Signal[bool]
	target     *ui.Signal[*toolCallFileTarget]
	mode       *ui.Signal[string]
	scroll     *ui.ScrollState
	sourceCode *codeblock.State
	diffCode   *codeblock.State
}

func (d *toolCallFileDrawer) init() {
	if d.open == nil {
		d.open = ui.NewSignal(false)
		d.target = ui.NewSignalFunc(&toolCallFileTarget{}, func(a, b *toolCallFileTarget) bool { return *a == *b })
		d.mode = ui.NewSignal("")
		d.scroll = ui.NewScrollState()
	}
}
func (d *toolCallFileDrawer) openTarget(t toolCallFileTarget) {
	d.init()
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
	previous := *d.target.Peek()
	if d.sourceCode == nil || previous.Path != t.Path || previous.Language != t.Language ||
		previous.Source != t.Source || previous.Diff != t.Diff {
		// A revision keeps independent reading positions for its two modes.
		d.sourceCode, d.diffCode = &codeblock.State{}, &codeblock.State{}
		d.sourceCode.SetLineNumbers(true)
		d.diffCode.SetLineNumbers(true)
		d.scroll.ScrollTo(0, 0)
	}
	d.target.Set(new(t))
	d.mode.Set(string(mode))
	d.open.Set(true)
}

func (d *toolCallFileDrawer) render() {
	c := ui.Current()
	d.init()
	modeLabel := func() string {
		if d.mode.Get() == string(toolCallFileViewDiff) {
			return galleryText(c.Locale(), "callViewModeDiff")
		}
		return galleryText(c.Locale(), "callOpenSource")
	}
	surface.Drawer(d.open, surface.DrawerOptions{
		Title:       func() string { return d.target.Get().Path },
		Description: modeLabel,
		Side:        surface.DrawerRight, Width: 600,
	}, func() {
		mount.KeyedAny(func() any { return *d.target.Get() }, func(raw any) {
			target, _ := raw.(toolCallFileTarget)
			hasSource := target.Source != ""
			hasDiff := target.Diff != ""
			ui.Row().Key("bar").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10), s.Align(s.Center)).Children(func() {
				if hasSource && hasDiff {
					segmented.Segmented(d.mode, func() []segmented.SegmentOption {
						locale := c.Locale()
						return []segmented.SegmentOption{
							{ID: string(toolCallFileViewSource), Label: galleryText(locale, "callOpenSource")},
							{ID: string(toolCallFileViewDiff), Label: galleryText(locale, "callViewModeDiff")},
						}
					}, segmented.Options{Size: button.Small, Label: liveGallery("callFileDrawerView")})
				} else {
					ui.Text(modeLabel).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
				}
				if st := target.Stats; st != nil && (st.Added > 0 || st.Deleted > 0) {
					ui.Row().Key("stats").Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						if st.Added > 0 {
							ui.Text("+"+strconv.Itoa(st.Added)).Style(s.FontSize(12), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(s.Palette.Success), s.SingleLine(true))
						}
						if st.Deleted > 0 {
							ui.Text("−"+strconv.Itoa(st.Deleted)).Style(s.FontSize(12), s.FontWeight(500), s.FontFeatures("tnum"), s.TextColor(s.Palette.Danger), s.SingleLine(true))
						}
					})
				}
			})
			sourceCode, diffCode := d.sourceCode, d.diffCode
			ui.DynamicOn(d.mode.Get, func(mode string) {
				if mode == string(toolCallFileViewDiff) && hasDiff {
					codeblock.CodeBlock(diffCode, target.Diff, codeblock.Options{
						Title: prop.Str(target.Path), Language: prop.Str("diff"), Controls: true, Copy: true, MaxHeight: 560,
					})
				} else if hasSource {
					codeblock.CodeBlock(sourceCode, target.Source, codeblock.Options{
						Title: prop.Str(target.Path), Language: prop.Str(target.Language), Controls: true, Copy: true, MaxHeight: 560,
					})
				}
			})
		})
	}, nil, d.scroll)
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

func hasDiffFileHeader(diff string) bool {
	for line := range strings.SplitSeq(diff, "\n") {
		if strings.HasPrefix(line, "@@") {
			break
		}
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") ||
			strings.HasPrefix(line, "*** Update File: ") || strings.HasPrefix(line, "*** Add File: ") || strings.HasPrefix(line, "*** Delete File: ") {
			return true
		}
	}
	return false
}

func combinedItemDiff(i *sessionItem) string {
	if i == nil || len(i.Changes) == 0 {
		return ""
	}
	paths := i.sortedChangePaths()
	var b strings.Builder
	for idx, path := range paths {
		change := i.Changes[path]
		if idx > 0 {
			b.WriteString("\n\n")
		}
		if change.Diff != "" {
			if len(paths) > 1 && !hasDiffFileHeader(change.Diff) {
				from, to := path, path
				if change.MovePath != "" {
					to = change.MovePath
				}
				switch change.Type {
				case "add":
					from = "/dev/null"
				case "delete":
					to = "/dev/null"
				}
				b.WriteString("--- " + from + "\n+++ " + to + "\n")
			}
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

func fileCodeBlockActions(openFile func(toolCallFileTarget), target toolCallFileTarget) func() {
	c := ui.Current()
	if openFile == nil {
		return nil
	}
	return func() {
		if target.Source != "" {
			label := func() string { return galleryText(c.Locale(), "callOpenFile") + " · " + target.Path }
			src := target
			src.Mode = toolCallFileViewSource
			button.IconButton(label, icons.FileText(), button.Style{
				Variant: button.Quiet, Size: button.Small,
			}).Style(s.Width(24), s.Height(24)).Tooltip(liveGallery("callOpenFile")).OnClick(func() { openFile(src) })
		}
		if target.Diff != "" {
			label := func() string { return galleryText(c.Locale(), "callOpenDiff") + " · " + target.Path }
			diff := target
			diff.Mode = toolCallFileViewDiff
			button.IconButton(label, icons.FileDiff(), button.Style{
				Variant: button.Quiet, Size: button.Small,
			}).Style(s.Width(24), s.Height(24)).Tooltip(liveGallery("callOpenDiff")).OnClick(func() { openFile(diff) })
		}
	}
}
