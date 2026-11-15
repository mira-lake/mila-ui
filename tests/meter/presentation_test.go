package meter_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextUsageReservationRoundingAtWindow(t *testing.T) {
	for _, advanced := range []bool{false, true} {
		name := "panel"
		if advanced {
			name = "shared-window-budget"
		}
		t.Run(name, func(t *testing.T) {
			v := meterui.ContextSnapshot{
				Used:      meterui.ContextAmount{Known: true, Amount: .1, Text: "0.1"},
				Window:    meterui.ContextAmount{Known: true, Amount: .3, Text: "0.3"},
				Remaining: meterui.ContextAmount{Known: true},
			}
			buffer := meterui.ContextAmount{Known: true, Amount: .2, Text: "0.2"}
			tt := ui.NewTester(func(c *ui.Context) {
				o := meterui.ContextUsageOptions{Buffer: &buffer}
				if advanced {
					meterui.ContextWindow(c, v, meterui.ContextWindowOptions{Usage: o})
				} else {
					meterui.ContextUsagePanel(c, v, o)
				}
			}, 360, 600)
			if tt.HasText("留白不代表实际余量") {
				t.Fatal("rounding in a complete used/reserved partition made its budget unknown")
			}
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, "预留缓冲, 0.2, 66.7%"); !ok && !advanced {
				t.Fatal("known reservation was omitted from native inspection")
			}
			buffer.Amount = .21
			buffer.Text = "0.21"
			tt.Frame()
			if !tt.HasText("留白不代表实际余量") {
				t.Fatal("a genuinely overcommitted reservation was accepted")
			}
		})
	}
}

func TestUsageMeterNativeFocusFollowsCurrentCategory(t *testing.T) {
	o := usageMotionOptions()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(400).Children(func() {
			meterui.UsageMeter(c, o)
			ui.Button(c, "Outside")
		})
	}, 500, 500)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	o.Segments[0], o.Segments[1] = o.Segments[1], o.Segments[0]
	o.Segments[0].Label = "Current cache"
	o.Segments[0].Value = 3
	o.Used = 7
	tt.Frame()
	if !tt.Focused("Current cache, 3.0 GB") || !tt.HasText("Current cache · 占额度 30.0%") {
		t.Fatal("reordered native focus did not retain the category ID and current facts")
	}
	tt.Key(0, ui.KeySpace)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.Move(499, 499)
	if !tt.HasText("Current cache · 占额度 30.0%") {
		t.Fatal("native activation used a stale category callback")
	}
	o.Segments = o.Segments[1:]
	o.Used = 4
	tt.Frame()
	if !tt.HasText("40.0% 已使用") || tt.HasText("Current cache · 占额度 30.0%") {
		t.Fatal("removed category retained its pin despite a valid replacement decomposition")
	}
}

func TestContextUsageIndependentInvalidAmounts(t *testing.T) {
	for _, amount := range []float64{-1, math.NaN(), math.Inf(1)} {
		v := contextPanelSnapshot()
		v.Categories[0].Value.Amount = amount
		v.Categories[0].Value.Text = "stale category"
		v.Remaining.Amount = amount
		v.Remaining.Text = "stale remainder"
		buffer := meterui.ContextAmount{Known: true, Amount: amount, Text: "stale reservation"}
		tt := ui.NewTester(func(c *ui.Context) {
			meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Buffer: &buffer})
		}, 360, 600)
		if !tt.HasText("分类与总量未对齐") || !tt.HasText("留白不代表实际余量") || !tt.HasText("60 / 100") || !tt.HasText("20") {
			t.Fatal("invalid estimates corrupted the independent total or known category")
		}
		for _, stale := range []string{"stale category", "stale remainder", "stale reservation"} {
			if tt.HasText(stale) {
				t.Fatalf("invalid amount retained its apparently known formatting: %q", stale)
			}
		}
	}
}

func TestUsageMeterCompactOverageAndOverflowingSegments(t *testing.T) {
	o := usageMotionOptions()
	o.Compact, o.Used = true, 12
	o.Segments[0].Value, o.Segments[1].Value = 8, 4
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(400).Children(func() { meterui.UsageMeter(c, o) })
	}, 500, 400)
	node, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 120.0% · 超出额度 2.0 GB · 竖线为额度上限")
	if !ok || node.Min != 0 || node.Max != 12 || node.Now != 12 {
		t.Fatalf("overage lost its real value or produced an invalid native range: %+v", node)
	}
	for _, label := range []string{"Documents", "Cache"} {
		if _, ok := tt.Find(label); ok {
			t.Fatal("compact presentation built visible legends")
		}
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documents, 8.0 GB") {
		t.Fatal("compact track did not retain its native keyboard group")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Cache, 4.0 GB") || !tt.HasText("Cache · 占额度 40.0%") {
		t.Fatal("compact native inspection lost actual category quantities")
	}
	tt.Key(0, ui.KeyEscape)
	o.Segments[0].Value, o.Segments[1].Value = math.MaxFloat64, math.MaxFloat64
	tt.Frame()
	if !tt.HasText("分类合计与总用量不一致") || !tt.HasText("120.0% 已使用") {
		t.Fatal("an overflowing finite segment sum corrupted the real total")
	}
	node, ok = tt.AccessByRole(ui.RoleMeter, "Storage · 120.0% · 超出额度 2.0 GB · 竖线为额度上限")
	if !ok || node.Now != 12 || node.Max != 12 {
		t.Fatal("invalid categories escaped the actual-total fallback")
	}
}

func TestContextUsagePreservesIndependentFormattingAndZero(t *testing.T) {
	v := contextPanelSnapshot()
	v.Used.Quality, v.Window.Quality = "≈", "≤"
	v.Categories[0].Value.Text, v.Categories[0].Value.Quality = "forty", "≈"
	v.Categories[0].Percent = "40%"
	buffer := meterui.ContextAmount{Known: true, Amount: 10, Text: "ten", Quality: "≤"}
	tt := ui.NewTester(func(c *ui.Context) {
		meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Buffer: &buffer})
	}, 360, 600)
	for _, text := range []string{"≈ 60 / ≤ 100", "≈ forty", "40%", "≤ ten"} {
		if !tt.HasText(text) {
			t.Fatalf("lost caller formatting or precision: %q", text)
		}
	}
	v.CategoriesComparable = false
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || tt.HasText("40%") || !tt.HasText("≈ forty") {
		t.Fatal("independently scoped estimates acquired a common-window share")
	}
	v = meterui.ContextSnapshot{
		Used: meterui.ContextAmount{Known: true}, Window: meterui.ContextAmount{Known: true, Amount: 100},
		Remaining: meterui.ContextAmount{Known: true, Amount: 100}, CategoriesComparable: true,
		Categories: []meterui.ContextCategory{{ID: "zero", Name: "Zero category", Value: meterui.ContextAmount{Known: true}}},
	}
	buffer = meterui.ContextAmount{Known: true}
	tt.Frame()
	if !tt.HasText("0 / 100") {
		t.Fatal("explicit zero total became unknown")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Zero category, 0, 0.0%"); !ok {
		t.Fatal("explicit zero category became unknown")
	}
	v.Categories[0].Value.Known = false
	v.Categories[0].Value.Text = "stale"
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("0 / 100") || tt.HasText("stale") {
		t.Fatal("unavailable category became zero or erased known total")
	}
}

func TestContextUsageLocalFilesBelongToKeyedPanel(t *testing.T) {
	v, object := contextPanelSnapshot(), "first"
	open := true
	files := []meterui.ContextUsageFile{
		{ID: "one", Name: "first.md", Value: meterui.ContextAmount{Known: true, Amount: 15}},
		{ID: "two", Name: "second.md", Value: meterui.ContextAmount{Known: true, Amount: 5}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key(object)
		meterui.ContextUsagePanel(c, v, meterui.ContextUsageOptions{Expanded: &open, Files: files})
	}, 360, 600)
	if err := tt.Click("已加载文件 · 2"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	files[0], files[1] = files[1], files[0]
	files[1].Name = "renamed.md"
	files[1].Value = meterui.ContextAmount{Known: true, Amount: 10, Text: "ten", Quality: "≈"}
	v.Categories = v.Categories[1:]
	tt.Frame()
	if !tt.HasText("renamed.md") || !tt.HasText("≈ ten") || !tt.HasText("10.0%") {
		t.Fatal("independent file disclosure lost preference or current metadata")
	}
	open = false
	tt.Frame()
	tt.Advance(time.Second)
	open = true
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("renamed.md") {
		t.Fatal("outer folding reset the local file preference")
	}
	object = "second"
	tt.Frame()
	if tt.HasText("renamed.md") {
		t.Fatal("another keyed object inherited the original file preference")
	}
}

func BenchmarkContextUsagePresentation(b *testing.B) {
	for _, expanded := range []bool{true, false} {
		name := "open"
		if !expanded {
			name = "folded"
		}
		b.Run(name, func(b *testing.B) {
			v := contextPanelSnapshot()
			buffer := meterui.ContextAmount{Known: true, Amount: 10}
			filesOpen := true
			o := meterui.ContextUsageOptions{Expanded: &expanded, Buffer: &buffer, FilesExpanded: &filesOpen, Files: []meterui.ContextUsageFile{
				{ID: "instructions", Name: "AGENTS.md", Value: meterui.ContextAmount{Known: true, Amount: 10}},
				{ID: "notes", Name: "project-notes.md", Value: meterui.ContextAmount{Known: true, Amount: 10}},
			}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(360).Children(func() { meterui.ContextUsagePanel(c, v, o) })
			}, 500, 600)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func BenchmarkUsageMeterCompactRebuild(b *testing.B) {
	o := usageMotionOptions()
	o.Compact = true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(400).Children(func() { meterui.UsageMeter(c, o) })
	}, 500, 400)
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}
