package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallOverviewFileLinksAndDiffDrawer(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			var d toolCallDemo
			tt := ui.NewTester(func(c *ui.Context) {
				palette := theme.Theme(true)
				palette.Font = galleryfont.Family
				c.SetTheme(palette)
				ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() { d.render(c) })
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
			tt.ClickAt(readBtn.Bounds.X+readBtn.Bounds.W/2, readBtn.Bounds.Y+readBtn.Bounds.H/2)
			tt.Advance(time.Second)
			if !d.fileDrawer.open || d.fileDrawer.target.Path != readPath || d.fileDrawer.mode != string(toolCallFileViewSource) {
				t.Fatalf("read link did not open source drawer: open=%v path=%q mode=%q", d.fileDrawer.open, d.fileDrawer.target.Path, d.fileDrawer.mode)
			}
			if d.replay["inventory/callTraceRead"].open {
				t.Fatal("clicking filename should not expand the tool card")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if d.fileDrawer.open {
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
				tt.Move(editLink.Bounds.X+20, editLink.Bounds.Y+editLink.Bounds.H/2)
				tt.Frame()
				shot(t, tt, "overview-files-hover-link-zh")
				tt.Move(editDiffBtn.Bounds.X+editDiffBtn.Bounds.W/2, editDiffBtn.Bounds.Y+editDiffBtn.Bounds.H/2)
				tt.Frame()
				shot(t, tt, "overview-files-hover-diff-zh")
			}
			// Clicking trailing diff button opens directly in Diff mode.
			tt.ClickAt(editDiffBtn.Bounds.X+editDiffBtn.Bounds.W/2, editDiffBtn.Bounds.Y+editDiffBtn.Bounds.H/2)
			tt.Advance(time.Second)
			if !d.fileDrawer.open || d.fileDrawer.target.Path != editPath || d.fileDrawer.mode != string(toolCallFileViewDiff) {
				t.Fatalf("trailing diff button did not open diff drawer: open=%v path=%q mode=%q", d.fileDrawer.open, d.fileDrawer.target.Path, d.fileDrawer.mode)
			}
			if d.replay["inventory/callHeadEdit"].open {
				t.Fatal("clicking trailing diff button should not expand the tool card")
			}
			if locale == "zh-Hans" {
				shot(t, tt, "overview-drawer-diff-zh")
			}
			// Switch drawer segmented control from Diff -> Source.
			srcTab, ok := tt.AccessByRole(ui.RoleRadio, text("callOpenSource"))
			if !ok {
				t.Fatal("drawer missing Source/Diff switcher")
			}
			tt.ClickAt(srcTab.Bounds.X+srcTab.Bounds.W/2, srcTab.Bounds.Y+srcTab.Bounds.H/2)
			if d.fileDrawer.mode != string(toolCallFileViewSource) {
				t.Fatalf("drawer mode stayed %q after selecting Source", d.fileDrawer.mode)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)

			// Clicking edit filename opens directly in Source mode.
			tt.ClickAt(editLink.Bounds.X+editLink.Bounds.W/2, editLink.Bounds.Y+editLink.Bounds.H/2)
			tt.Advance(time.Second)
			if !d.fileDrawer.open || d.fileDrawer.mode != string(toolCallFileViewSource) {
				t.Fatalf("edit filename did not open source drawer: open=%v mode=%q", d.fileDrawer.open, d.fileDrawer.mode)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)

			// 3. Write row: clickable filename + trailing diff button.
			writePath := inventoryMaterials["callHeadWrite"].Summary
			writeLink, ok := tt.AccessByRole(ui.RoleButton, text("callOpenFile")+" · "+writePath)
			if !ok {
				t.Fatalf("missing clickable write filename %q", writePath)
			}
			tt.ClickAt(writeLink.Bounds.X+writeLink.Bounds.W/2, writeLink.Bounds.Y+writeLink.Bounds.H/2)
			tt.Advance(time.Second)
			if !d.fileDrawer.open || d.fileDrawer.target.Path != writePath || !strings.HasPrefix(d.fileDrawer.target.Source, "# Tool run maintenance") {
				t.Fatalf("write link did not open written file body: open=%v path=%q", d.fileDrawer.open, d.fileDrawer.target.Path)
			}
		})
	}
}

func TestToolCallFileActionsAppearancesAndNarrow(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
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
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Background(app.Theme.Background).Padding(12).Children(func() { d.render(c) })
			}, tc.width, 640)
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
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	var d toolCallDemo
	d.page = "index"
	d.selectedCase = "directory"
	tt := ui.NewTester(func(c *ui.Context) {
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column(c).Fill().Background(palette.Background).Padding(16).Children(func() {
			d.fileDrawer.render(c)
			d.renderCases(c, true)
		})
	}, 900, 1400)
	const locale = "en"
	tt.SetLocale(locale)
	text := func(k string) string { return galleryText(locale, k) }
	shot(t, tt, "session-directory-folded")

	// Single-file Edit in directory session: trailing diff button opens Diff directly.
	const targetPath = "ui/messagenav/directory.go"
	diffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+targetPath)
	if !ok {
		t.Fatal("missing permanent trailing diff button on directory session single-file edit")
	}
	tt.ClickAt(diffBtn.Bounds.X+diffBtn.Bounds.W/2, diffBtn.Bounds.Y+diffBtn.Bounds.H/2)
	tt.Advance(time.Second)
	if !d.fileDrawer.open || d.fileDrawer.target.Path != targetPath || d.fileDrawer.mode != string(toolCallFileViewDiff) {
		t.Fatalf("session trailing diff button failed: open=%v path=%q mode=%q", d.fileDrawer.open, d.fileDrawer.target.Path, d.fileDrawer.mode)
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
	combinedBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+o.Summary)
	if !ok {
		t.Fatalf("missing trailing combined diff button for multi-file change %q", o.Summary)
	}
	tt.ClickAt(combinedBtn.Bounds.X+combinedBtn.Bounds.W/2, combinedBtn.Bounds.Y+combinedBtn.Bounds.H/2)
	tt.Advance(time.Second)
	if !d.fileDrawer.open || d.fileDrawer.mode != string(toolCallFileViewDiff) || !strings.Contains(d.fileDrawer.target.Diff, "@@") {
		t.Fatalf("multi-file trailing diff button did not open combined diff: open=%v mode=%q", d.fileDrawer.open, d.fileDrawer.mode)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)

	// Expand multi-file FileChange and verify per-file CodeBlock Open diff action.
	rowLabel := strings.TrimSpace(strings.Join([]string{o.Name, o.Summary, o.Status, o.Elapsed}, " "))
	rowBounds, ok := tt.Find(rowLabel)
	if !ok {
		t.Fatalf("missing multi-file disclosure %q", rowLabel)
	}
	tt.ClickAt(rowBounds.X+24, rowBounds.Y+rowBounds.H/2)
	if !d.replay[multi.Item.ID].open {
		t.Fatal("multi-file disclosure did not expand")
	}
	shot(t, tt, "session-multifile-expanded")
	const childPath = "tests/messagenav/navigation_test.go"
	childDiffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · "+childPath)
	if !ok {
		t.Fatalf("expanded multi-file CodeBlock missing per-file Open diff button for %q", childPath)
	}
	tt.ClickAt(childDiffBtn.Bounds.X+childDiffBtn.Bounds.W/2, childDiffBtn.Bounds.Y+childDiffBtn.Bounds.H/2)
	tt.Advance(time.Second)
	if !d.fileDrawer.open || d.fileDrawer.target.Path != childPath || d.fileDrawer.mode != string(toolCallFileViewDiff) {
		t.Fatalf("per-file CodeBlock diff button failed: open=%v path=%q mode=%q", d.fileDrawer.open, d.fileDrawer.target.Path, d.fileDrawer.mode)
	}
}

func TestToolCallSettingsLivePreviewFileDrawer(t *testing.T) {
	if err := galleryfont.Register(); err != nil {
		t.Fatal(err)
	}
	var cfg toolCallIconSettings
	tt := ui.NewTester(func(c *ui.Context) {
		palette := theme.Theme(true)
		palette.Font = galleryfont.Family
		c.SetTheme(palette)
		ui.Column(c).Fill().Background(palette.Background).Padding(12).Children(func() { cfg.render(c) })
	}, 860, 720)
	const locale = "zh-Hans"
	tt.SetLocale(locale)
	text := func(k string) string { return galleryText(locale, k) }
	shot(t, tt, "settings-preview-dark-zh")

	if !tt.HasText("+18") || !tt.HasText("−4") {
		t.Fatal("ToolCall-06 live preview edit row missing +18 −4 diff stats")
	}
	diffBtn, ok := tt.AccessByRole(ui.RoleButton, text("callOpenDiff")+" · ui/card/tool_call.go")
	if !ok {
		t.Fatal("ToolCall-06 live preview edit row missing permanent trailing diff button")
	}
	tt.ClickAt(diffBtn.Bounds.X+diffBtn.Bounds.W/2, diffBtn.Bounds.Y+diffBtn.Bounds.H/2)
	tt.Advance(time.Second)
	if !cfg.fileDrawer.open || cfg.fileDrawer.target.Path != "ui/card/tool_call.go" || cfg.fileDrawer.mode != string(toolCallFileViewDiff) {
		t.Fatalf("ToolCall-06 trailing diff button failed: open=%v path=%q mode=%q", cfg.fileDrawer.open, cfg.fileDrawer.target.Path, cfg.fileDrawer.mode)
	}
}
