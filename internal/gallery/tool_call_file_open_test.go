package gallery

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallOverviewFileLinksAndDiffDrawer(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			var d toolCallDemo
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				palette := theme.Theme(true)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.Padding(16)).Children(func() { d.render() })
			}, 960, 720)
			tt.SetLocale(locale)
			text := func(k string) string { return galleryText(locale, k) }
			if locale == "zh-Hans" {
				shot(t, tt, "overview-files-dark-zh")
			}

			// 1. Read row: clickable filename opens Source mode, no trailing diff button.
			readPath := inventoryMaterials["callTraceRead"].Summary
			readBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenFile")+" · "+readPath)
			if !ok {
				t.Fatalf("missing clickable read filename %q", readPath)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+readPath); ok {
				t.Fatal("read row should not mount a trailing diff button")
			}
			tt.ClickAt(ui.Point{X: readBtn.Bounds.X + readBtn.Bounds.W/2, Y: readBtn.Bounds.Y + readBtn.Bounds.H/2})
			tt.Advance(time.Second)
			if !d.fileDrawer.open.Peek() || d.fileDrawer.target.Peek().Path != readPath || d.fileDrawer.mode.Peek() != string(toolCallFileViewSource) {
				t.Fatalf("read link did not open source drawer: open=%v path=%q mode=%q", d.fileDrawer.open.Peek(), d.fileDrawer.target.Peek().Path, d.fileDrawer.mode.Peek())
			}
			if d.replay["inventory/callTraceRead"].open.Peek() {
				t.Fatal("clicking filename should not expand the tool card")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if d.fileDrawer.open.Peek() {
				t.Fatal("Escape did not close the file drawer")
			}

			// 2. Edit row: inline +1 −1, clickable filename -> Source, trailing button -> Diff.
			editPath := inventoryMaterials["callHeadEdit"].Summary
			if !tt.HasText("+1") || !tt.HasText("−1") {
				t.Fatal("edit row did not render inline diff stats")
			}
			editLink, ok := tt.AccessByRole(ui.RoleButton, text("callOpenFile")+" · "+editPath)
			if !ok {
				t.Fatalf("missing clickable edit filename %q", editPath)
			}
			editDiffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+editPath)
			if !ok {
				t.Fatalf("missing permanent trailing diff button for %q", editPath)
			}
			if locale == "zh-Hans" {
				tt.MoveTo(ui.Point{X: editLink.Bounds.X + 20, Y: editLink.Bounds.Y + editLink.Bounds.H/2})
				tt.Frame()
				shot(t, tt, "overview-files-hover-link-zh")
				tt.MoveTo(ui.Point{X: editDiffBtn.Bounds.X + editDiffBtn.Bounds.W/2, Y: editDiffBtn.Bounds.Y + editDiffBtn.Bounds.H/2})
				tt.Frame()
				shot(t, tt, "overview-files-hover-diff-zh")
			}
			// Clicking trailing diff button opens directly in Diff mode.
			tt.ClickAt(ui.Point{X: editDiffBtn.Bounds.X + editDiffBtn.Bounds.W/2, Y: editDiffBtn.Bounds.Y + editDiffBtn.Bounds.H/2})
			tt.Advance(time.Second)
			if !d.fileDrawer.open.Peek() || d.fileDrawer.target.Peek().Path != editPath || d.fileDrawer.mode.Peek() != string(toolCallFileViewDiff) {
				t.Fatalf("trailing diff button did not open diff drawer: open=%v path=%q mode=%q", d.fileDrawer.open.Peek(), d.fileDrawer.target.Peek().Path, d.fileDrawer.mode.Peek())
			}
			if d.replay["inventory/callHeadEdit"].open.Peek() {
				t.Fatal("clicking trailing diff button should not expand the tool card")
			}
			if locale == "zh-Hans" {
				shot(t, tt, "overview-drawer-diff-zh")
			}
			d.fileDrawer.diffCode.Select(0, 7)
			diffSelection := d.fileDrawer.diffCode.SelectedSource()
			if diffSelection == "" {
				t.Fatal("could not select the edit patch")
			}
			// Switch drawer segmented control from Diff -> Source.
			srcTab, ok := tt.AccessByRole(ui.RoleRadio, text("callOpenSource"))
			if !ok {
				t.Fatal("drawer missing Source/Diff switcher")
			}
			tt.ClickAt(ui.Point{X: srcTab.Bounds.X + srcTab.Bounds.W/2, Y: srcTab.Bounds.Y + srcTab.Bounds.H/2})
			if d.fileDrawer.mode.Peek() != string(toolCallFileViewSource) {
				t.Fatalf("drawer mode stayed %q after selecting Source", d.fileDrawer.mode.Peek())
			}
			d.fileDrawer.sourceCode.Select(0, 7)
			selection := d.fileDrawer.sourceCode.SelectedSource()
			if selection == "" {
				t.Fatal("could not select the edited source")
			}
			mustClick(t, tt, text("callViewModeDiff"))
			if d.fileDrawer.diffCode.SelectedSource() != diffSelection {
				t.Fatal("switching mode lost the patch selection")
			}
			mustClick(t, tt, text("callOpenSource"))
			if d.fileDrawer.sourceCode.SelectedSource() != selection {
				t.Fatal("switching mode lost the source selection")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)

			// Clicking edit filename opens directly in Source mode.
			tt.ClickAt(ui.Point{X: editLink.Bounds.X + editLink.Bounds.W/2, Y: editLink.Bounds.Y + editLink.Bounds.H/2})
			tt.Advance(time.Second)
			if !d.fileDrawer.open.Peek() || d.fileDrawer.mode.Peek() != string(toolCallFileViewSource) {
				t.Fatalf("edit filename did not open source drawer: open=%v mode=%q", d.fileDrawer.open.Peek(), d.fileDrawer.mode.Peek())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)

			// 3. Write row: clickable filename + trailing diff button.
			writePath := inventoryMaterials["callHeadWrite"].Summary
			writeLink, ok := tt.AccessByRole(ui.RoleButton, text("callOpenFile")+" · "+writePath)
			if !ok {
				t.Fatalf("missing clickable write filename %q", writePath)
			}
			tt.ClickAt(ui.Point{X: writeLink.Bounds.X + writeLink.Bounds.W/2, Y: writeLink.Bounds.Y + writeLink.Bounds.H/2})
			tt.Advance(time.Second)
			_, body, ok := strings.Cut(inventoryMaterials["callHeadWrite"].Input, "\n")
			if !ok || body == "" || !d.fileDrawer.open.Peek() || d.fileDrawer.target.Peek().Path != writePath || d.fileDrawer.target.Peek().Source != body {
				t.Fatalf("write link did not open written file body: open=%v path=%q", d.fileDrawer.open.Peek(), d.fileDrawer.target.Peek().Path)
			}
			if got := d.fileDrawer.sourceCode.SelectedSource(); got != "" {
				t.Fatalf("another file inherited the source selection %q", got)
			}
		})
	}
}

func TestToolCallFileDrawerSeparatesRevisions(t *testing.T) {
	var d toolCallFileDrawer
	tt := newGalleryTester(t, d.render, 740, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	const path = "tests/x/messagenav/navigation_test.go"
	var previous string
	for _, entry := range directorySession {
		patch := entry.Item.Changes[path].Diff
		if patch == "" || patch == previous {
			continue
		}
		d.openTarget(toolCallFileTarget{Path: path, Diff: patch, Mode: toolCallFileViewDiff})
		tt.Frame()
		if got := d.diffCode.Source(); got != patch {
			t.Fatalf("drawer showed the wrong revision of %s", path)
		}
		if previous != "" {
			if got := d.diffCode.SelectedSource(); got != "" {
				t.Fatalf("a different revision inherited the selection %q", got)
			}
			return
		}
		d.diffCode.Select(0, 7)
		if d.diffCode.SelectedSource() != patch[:7] {
			t.Fatal("could not select the first patch")
		}
		previous = patch
	}
	t.Fatal("missing distinct patches for the same file")
}

func TestToolCallFileActionsAppearancesAndNarrow(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	for _, tc := range []struct {
		name  string
		mode  theme.AppearanceMode
		width int
	}{
		{"light-wide", theme.AppearanceLight, 820},
		{"oled-wide", theme.AppearanceBlack, 820},
		{"dark-narrow-390", theme.AppearanceDark, 390},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d toolCallDemo
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			app.Theme.Font = galleryfont.Family
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(app.Theme)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(app.Theme.Background), s.Padding(12)).Children(func() { d.render() })
			}, float32(tc.width), 640)
			tt.SetLocale("zh-Hans")
			editPath := inventoryMaterials["callHeadEdit"].Summary
			link, ok := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "callOpenFile")+" · "+editPath)
			diff, ok2 := tt.AccessByRole(ui.RoleButton, galleryText("zh-Hans", "callOpenDiff")+" · "+editPath)
			if !ok || !ok2 {
				t.Fatalf("%s missing interactive targets: link=%v diff=%v", tc.name, ok, ok2)
			}
			if diff.Bounds.X+diff.Bounds.W > float32(tc.width) || link.Bounds.X+link.Bounds.W > diff.Bounds.X {
				t.Fatalf("%s layout overlap/overflow: link=%v diff=%v width=%d", tc.name, link.Bounds, diff.Bounds, tc.width)
			}
			shot(t, tt, "overview-files-"+tc.name)
		})
	}
}

func TestToolCallSessionFileLinksAndMultiFileActions(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var d toolCallDemo
	d.page = "index"
	d.selectedCase = "directory"
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.Padding(16)).Children(func() {
			d.fileDrawer.render()
			d.renderCases(true)
		})
	}, 900, 1400)
	const locale = "en"
	tt.SetLocale(locale)
	text := func(k string) string { return galleryText(locale, k) }
	shot(t, tt, "session-directory-folded")

	// Single-file Edit in directory session: trailing diff button opens Diff directly.
	const targetPath = "x/messagenav/directory.go"
	diffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+targetPath)
	if !ok {
		t.Fatal("missing in-place trailing diff button on directory session single-file edit")
	}
	tt.ClickAt(ui.Point{X: diffBtn.Bounds.X + diffBtn.Bounds.W/2, Y: diffBtn.Bounds.Y + diffBtn.Bounds.H/2})
	tt.Advance(time.Second)
	if !d.fileDrawer.open.Peek() || d.fileDrawer.target.Peek().Path != targetPath || d.fileDrawer.mode.Peek() != string(toolCallFileViewDiff) {
		t.Fatalf("session trailing diff button failed: open=%v path=%q mode=%q", d.fileDrawer.open.Peek(), d.fileDrawer.target.Peek().Path, d.fileDrawer.mode.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// Multi-file FileChange (line 1456): trailing combined-diff button + expanded per-file actions.
	var multi sessionEntry
	for _, e := range directorySession {
		if e.Line == 1456 {
			multi = e
			break
		}
	}
	o := multi.header(locale)
	summary := prop.ReadText(o.Summary)
	combinedBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+summary)
	if !ok {
		t.Fatalf("missing trailing combined diff button for multi-file change %q", summary)
	}
	tt.ClickAt(ui.Point{X: combinedBtn.Bounds.X + combinedBtn.Bounds.W/2, Y: combinedBtn.Bounds.Y + combinedBtn.Bounds.H/2})
	tt.Advance(time.Second)
	if !d.fileDrawer.open.Peek() || d.fileDrawer.mode.Peek() != string(toolCallFileViewDiff) || !strings.Contains(d.fileDrawer.target.Peek().Diff, "@@") {
		t.Fatalf("multi-file trailing diff button did not open combined diff: open=%v mode=%q", d.fileDrawer.open.Peek(), d.fileDrawer.mode.Peek())
	}
	var segments []string
	for _, path := range []string{"tests/x/messagenav/navigation_test.go", "x/messagenav/directory.go", "x/messagenav/doc.go"} {
		patch := multi.Item.Changes[path].Diff
		if !strings.HasPrefix(patch, "@@") {
			t.Fatalf("missing recorded hunk for %s", path)
		}
		segments = append(segments, "--- "+path+"\n+++ "+path+"\n"+patch)
	}
	want := strings.Join(segments, "\n\n")
	if d.fileDrawer.target.Peek().Diff != want || d.fileDrawer.diffCode.Source() != want {
		t.Error("combined diff lost a file header or changed the corresponding hunk")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// Expand multi-file FileChange and verify per-file CodeBlock Open diff action.
	rowLabel := strings.TrimSpace(strings.Join([]string{prop.ReadText(o.Name), summary, prop.ReadText(o.Status), prop.ReadText(o.Elapsed)}, " "))
	rowBounds, ok := tt.Find(rowLabel)
	if !ok {
		t.Fatalf("missing multi-file disclosure %q", rowLabel)
	}
	tt.ClickAt(ui.Point{X: rowBounds.X + 24, Y: rowBounds.Y + rowBounds.H/2})
	if !d.replay[multi.Item.ID].open.Peek() {
		t.Fatal("multi-file disclosure did not expand")
	}
	shot(t, tt, "session-multifile-expanded")
	const childPath = "tests/x/messagenav/navigation_test.go"
	childDiffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+childPath)
	if !ok {
		t.Fatalf("expanded multi-file CodeBlock missing per-file Open diff button for %q", childPath)
	}
	tt.ClickAt(ui.Point{X: childDiffBtn.Bounds.X + childDiffBtn.Bounds.W/2, Y: childDiffBtn.Bounds.Y + childDiffBtn.Bounds.H/2})
	tt.Advance(time.Second)
	if !d.fileDrawer.open.Peek() || d.fileDrawer.target.Peek().Path != childPath || d.fileDrawer.mode.Peek() != string(toolCallFileViewDiff) {
		t.Fatalf("per-file CodeBlock diff button failed: open=%v path=%q mode=%q", d.fileDrawer.open.Peek(), d.fileDrawer.target.Peek().Path, d.fileDrawer.mode.Peek())
	}
	if d.fileDrawer.target.Peek().Diff != multi.Item.Changes[childPath].Diff {
		t.Fatal("per-file action opened a different revision of the patch")
	}
}

func TestToolCallSettingsLivePreviewFileDrawer(t *testing.T) {
	if !withGalleryTypeface(t) {
		return
	}
	var cfg toolCallIconSettings
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.Padding(12)).Children(func() { cfg.render() })
	}, 860, 720)
	const locale = "zh-Hans"
	tt.SetLocale(locale)
	text := func(k string) string { return galleryText(locale, k) }
	shot(t, tt, "settings-preview-dark-zh")

	if !tt.HasText("+18") || !tt.HasText("−4") {
		t.Fatal("ToolCall-07 live preview edit row missing +18 −4 diff stats")
	}
	diffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · x/toolcall/toolcall.go")
	if !ok {
		t.Fatal("ToolCall-07 live preview edit row missing in-place trailing diff button")
	}
	tt.ClickAt(ui.Point{X: diffBtn.Bounds.X + diffBtn.Bounds.W/2, Y: diffBtn.Bounds.Y + diffBtn.Bounds.H/2})
	tt.Advance(time.Second)
	if !cfg.fileDrawer.open.Peek() || cfg.fileDrawer.target.Peek().Path != "x/toolcall/toolcall.go" || cfg.fileDrawer.mode.Peek() != string(toolCallFileViewDiff) {
		t.Fatalf("ToolCall-07 trailing diff button failed: open=%v path=%q mode=%q", cfg.fileDrawer.open.Peek(), cfg.fileDrawer.target.Peek().Path, cfg.fileDrawer.mode.Peek())
	}
}

func TestToolCallCombinedDiffPreservesHeaders(t *testing.T) {
	records := readSession([]byte(`[{"item":{"changes":{
		"existing.go":{"type":"update","unified_diff":"--- a/existing.go\n+++ b/existing.go\n@@ -1 +1 @@\n-old\n+new\n"},
		"moved.go":{"type":"update","move_path":"dest.go","unified_diff":"@@ -1 +1 @@\n-before\n+after\n"}
	}}}]`))
	item := &records[0].Item
	original := item.Changes["moved.go"].Diff
	want := item.Changes["existing.go"].Diff + "\n\n--- moved.go\n+++ dest.go\n" + original
	if got := combinedItemDiff(item); got != want {
		t.Fatalf("combined diff changed an existing header or lost the destination: %q", got)
	}
	delete(item.Changes, "existing.go")
	if got := combinedItemDiff(item); got != original {
		t.Fatalf("single-file patch changed: %q", got)
	}
}
