package meter_test

import (
	"github.com/egoist/mygo/ui"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"testing"
	"time"
)

var _ func(*ui.Context, meterui.ContextSnapshot, *bool) ui.Element = meterui.ContextUsage

func contextPanelSnapshot() meterui.ContextSnapshot {
	return meterui.ContextSnapshot{Used: meterui.ContextAmount{Known: true, Amount: 60, Text: "60"}, Window: meterui.ContextAmount{Known: true, Amount: 100, Text: "100"}, Remaining: meterui.ContextAmount{Known: true, Amount: 30, Text: "30"}, CategoriesComparable: true, Categories: []meterui.ContextCategory{
		{ID: "tools", Name: "系统工具的较长分类名称", Value: meterui.ContextAmount{Known: true, Amount: 40, Text: "40"}, Color: meterui.UsageColor(2)},
		{ID: "files", Name: "记忆文件", Value: meterui.ContextAmount{Known: true, Amount: 20, Text: "20"}, Color: meterui.UsageColor(4)},
	}}
}

func TestContextUsagePanelColumnsAndReserveGeometry(t *testing.T) {
	for _, width := range []int{220, 360} {
		for _, dark := range []bool{false, true} {
			v := contextPanelSnapshot()
			buffer := meterui.ContextAmount{Known: true, Amount: 10, Text: "10"}
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(float32(width)).Children(func() { meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Expanded: &open, Buffer: &buffer}) })
			}, 700, 600)
			meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
			if !ok {
				t.Fatal("buffer changed the observed usage percentage")
			}
			b := meter.Bounds
			if b.X < 12 || b.X+b.W > float32(width)-11 || b.H != 6 {
				t.Fatalf("compact track outside parent: %+v", b)
			}
			valueEnd, shareEnd := float32(-1), float32(-1)
			for _, pair := range [][2]string{{"40", "40.0%"}, {"20", "20.0%"}, {"10", "10.0%"}, {"30", "30.0%"}} {
				amount, ok := tt.Find(pair[0])
				if !ok {
					t.Fatalf("missing amount %s", pair[0])
				}
				share, ok := tt.Find(pair[1])
				if !ok {
					t.Fatalf("missing share %s", pair[1])
				}
				if valueEnd >= 0 && (amount.X+amount.W != valueEnd || share.X+share.W != shareEnd) {
					t.Fatal("numeric columns lost their common right edges")
				}
				valueEnd, shareEnd = amount.X+amount.W, share.X+share.W
				if shareEnd > float32(width)-11 {
					t.Fatal("percentage column escaped the parent")
				}
			}
			img := tt.Image()
			y := b.Y + b.H/2
			for _, sample := range []struct {
				x     float32
				color ui.Color
			}{{.2, meterui.UsageColor(2)}, {.5, meterui.UsageColor(4)}, {.65, theme.Theme(dark).Border}, {.85, theme.Theme(dark).Border}} {
				r, g, bl, _ := img.At(int(b.X+b.W*sample.x), int(y)).RGBA()
				if uint8(r>>8) != sample.color.R || uint8(g>>8) != sample.color.G || uint8(bl>>8) != sample.color.B {
					t.Fatalf("context partition is wrong at %.2f", sample.x)
				}
			}
			// Reservation lives at the window's end and has a textured neutral
			// treatment, rather than looking like another consumed category.
			free := theme.Theme(dark).Border
			muted := theme.Theme(dark).TextMuted
			textured := false
			for x := int(b.X + b.W*.92); x < int(b.X+b.W)-2; x++ {
				r, g, bl, _ := img.At(x, int(y)).RGBA()
				if uint8(r>>8) != free.R || uint8(g>>8) != free.G || uint8(bl>>8) != free.B {
					textured = true
				}
				if uint8(r>>8) == muted.R && uint8(g>>8) == muted.G && uint8(bl>>8) == muted.B {
					t.Fatal("reserved capacity was painted as solid consumed content")
				}
			}
			if !textured {
				t.Fatal("reserved capacity was indistinguishable from available space")
			}
		}
	}
}

func TestContextUsagePanelUnknownMismatchAndNoFabricatedRemainder(t *testing.T) {
	v := contextPanelSnapshot()
	buffer := meterui.ContextAmount{Known: true, Amount: 10, Text: "10"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(360).Children(func() { meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Buffer: &buffer}) })
	}, 500, 500)
	v.Categories[0].Value = meterui.ContextAmount{Known: true, Amount: 35, Text: "35", Quality: "≈"}
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("≈ 35") {
		t.Fatal("mismatch hid the estimate or stretched it to the observed total")
	}
	meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
	if !ok {
		t.Fatal("actual total changed with an estimate")
	}
	b := meter.Bounds
	r, g, bl, _ := tt.Image().At(int(b.X+b.W*.5), int(b.Y+b.H/2)).RGBA()
	want := theme.Theme(false).Accent
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(bl>>8) != want.B {
		t.Fatal("mismatched categories were still charted as a decomposition")
	}
	v.Used.Known = false
	v.Remaining.Known = false
	tt.Frame()
	if !tt.HasText("总量未知") || !tt.HasText("≈ 35") || !tt.HasText("— / 100") {
		t.Fatal("unknown totals erased independent known categories")
	}
	v.Used.Known = true
	v.Categories[0].Value = meterui.ContextAmount{Known: true, Amount: 40, Text: "40"}
	tt.Frame()
	if !tt.HasText("留白不代表实际余量") {
		t.Fatal("missing remainder was inferred instead of disclosed")
	}
	meter, ok = tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
	if !ok {
		t.Fatal("missing total during a partial budget")
	}
	b = meter.Bounds
	r, g, bl, _ = tt.Image().At(int(b.X+b.W*.96), int(b.Y+b.H/2)).RGBA()
	bg := theme.Theme(false).Surface
	if uint8(r>>8) == bg.R && uint8(g>>8) == bg.G && uint8(bl>>8) == bg.B {
		t.Fatal("known reserve was lost or moved beside used content during a partial budget")
	}
	buffer.Known = false
	v.Remaining = meterui.ContextAmount{Known: true, Amount: 30, Text: "30"}
	tt.Frame()
	if !tt.HasText("留白不代表实际余量") || !tt.HasText("30.0%") {
		t.Fatal("unknown reserve removed independent supplied remainder values")
	}
	v.Window.Amount = math.NaN()
	tt.Frame()
	if !tt.HasText("总量未知") || tt.HasText("40.0%") {
		t.Fatal("nonfinite window produced category percentages")
	}
}

func TestContextUsagePanelFileDisclosureAndViewingOnly(t *testing.T) {
	v := contextPanelSnapshot()
	buffer := meterui.ContextAmount{Known: true, Amount: 10, Text: "10"}
	expanded, filesOpen := true, false
	files := []meterui.ContextUsageFile{{ID: "agents", Name: "AGENTS.md", Value: meterui.ContextAmount{Known: true, Amount: 15, Text: "15"}}, {ID: "memory", Name: "project-memory.md", Value: meterui.ContextAmount{Known: true, Amount: 5, Text: "5"}}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() {
			meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Expanded: &expanded, Buffer: &buffer, Files: files, FilesExpanded: &filesOpen})
		})
	}, 500, 600)
	if tt.HasText("AGENTS.md") {
		t.Fatal("file details start expanded")
	}
	if err := tt.Click("已加载文件 · 2"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !filesOpen || !tt.HasText("AGENTS.md") || !tt.HasText("15.0%") {
		t.Fatal("native file disclosure did not show caller metadata")
	}
	if err := tt.Click("系统工具的较长分类名称, 40, 40.0%"); err != nil {
		t.Fatal(err)
	}
	if v.Used.Amount != 60 || v.Categories[0].Value.Amount != 40 || buffer.Amount != 10 {
		t.Fatal("inspection mutated host observations")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if expanded || !filesOpen || tt.HasText("AGENTS.md") {
		t.Fatal("outer disclosure replaced the independent file preference")
	}
	if !tt.HasText("60.0") || !tt.HasText("60 / 100") {
		t.Fatal("folding hid the actual summary")
	}
	v.Used.Amount = 50
	v.Used.Text = "50"
	tt.Frame()
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !expanded || !filesOpen || !tt.HasText("AGENTS.md") || !tt.HasText("50.0%") {
		t.Fatal("snapshot update lost disclosure preferences or the actual total")
	}
}

func TestContextUsageInspectionEscapeBeforeFolding(t *testing.T) {
	v, open := contextPanelSnapshot(), true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() { meterui.ContextUsage(c, v, &open) })
	}, 500, 600)
	if err := tt.Click("系统工具的较长分类名称, 40, 40.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("clearing pinned inspection folded the panel")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open || !tt.Focused("上下文") {
		t.Fatal("second Escape did not fold and restore header focus")
	}
}

func TestContextUsageSummaryStripHoverLinksAndFoldedInput(t *testing.T) {
	for _, dark := range []bool{false, true} {
		v, open := contextPanelSnapshot(), true
		buffer := meterui.ContextAmount{Known: true, Amount: 10}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(360).Children(func() {
				meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Expanded: &open, Buffer: &buffer})
			})
		}, 400, 500)
		tt.Advance(time.Second)
		header, ok := tt.AccessByRole(ui.RoleDisclosure, "上下文")
		if !ok {
			t.Fatal("missing disclosure")
		}
		track, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
		if !ok {
			t.Fatal("missing actual observed total")
		}
		b := track.Bounds
		sx, sy := b.X+2, b.Y-3
		stripIdle := usagePixel(tt.Image(), sx, sy)
		tt.Move(header.Bounds.X+header.Bounds.W/2, header.Bounds.Y+header.Bounds.H/2)
		tt.Advance(time.Second)
		if usagePixel(tt.Image(), sx, sy) != stripIdle {
			t.Fatal("header hover painted the independent summary strip")
		}
		tools, ok := tt.AccessByRole(ui.RoleToggleButton, "系统工具的较长分类名称, 40, 40.0%")
		if !ok {
			t.Fatal("missing category row")
		}
		rx, ry := tools.Bounds.X+tools.Bounds.W/2, tools.Bounds.Y+2
		rowIdle := usagePixel(tt.Image(), rx, ry)
		toolX, toolY := b.X+b.W*.2, b.Y+b.H/2
		toolIdle := usagePixel(tt.Image(), toolX, toolY)
		tt.Move(toolX, toolY)
		tt.Advance(time.Second)
		if usagePixel(tt.Image(), rx, ry) == rowIdle {
			t.Fatal("summary span hover did not highlight its category row")
		}
		files, ok := tt.AccessByRole(ui.RoleToggleButton, "记忆文件, 20, 20.0%")
		if !ok {
			t.Fatal("missing file category")
		}
		tt.Move(files.Bounds.X+files.Bounds.W/2, files.Bounds.Y+files.Bounds.H/2)
		tt.Advance(time.Second)
		if usagePixel(tt.Image(), toolX, toolY) == toolIdle {
			t.Fatal("category hover did not dim unrelated summary spans")
		}
		if _, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100"); !ok {
			t.Fatal("inspection replaced the observed total with a category amount")
		}
		if err := tt.Click("上下文"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if err := tt.Click("记忆文件, 20.0"); err != nil {
			t.Fatal(err)
		}
		if !tt.Focused("记忆文件, 20.0") || open {
			t.Fatal("folded summary lost independent native inspection input")
		}
		tt.Key(0, ui.KeyEscape)
		if open || v.Used.Amount != 60 || v.Categories[1].Value.Amount != 20 {
			t.Fatal("summary Escape toggled disclosure or changed observed data")
		}
	}
}
