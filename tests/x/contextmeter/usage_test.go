package contextmeter_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

var _ func(func() contextmeter.ContextSnapshot, *ui.Signal[bool]) ui.Element = contextmeter.ContextUsage

func contextPanelSnapshot() contextmeter.ContextSnapshot {
	return contextmeter.ContextSnapshot{
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 60, Text: "60"},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 100, Text: "100"},
		Remaining:            contextmeter.ContextAmount{Known: true, Amount: 30, Text: "30"},
		CategoriesComparable: true,
		Categories: []contextmeter.ContextCategory{
			{ID: "tools", Name: "系统工具的较长分类名称", Value: contextmeter.ContextAmount{Known: true, Amount: 40, Text: "40"}, Color: meterui.UsageColor(nil, 2)},
			{ID: "files", Name: "记忆文件", Value: contextmeter.ContextAmount{Known: true, Amount: 20, Text: "20"}, Color: meterui.UsageColor(nil, 4)},
		},
	}
}

func TestContextUsagePanelColumnsAndReserveGeometry(t *testing.T) {
	for _, width := range []int{220, 360} {
		for _, dark := range []bool{false, true} {
			mode := theme.AppearanceLight
			if dark {
				mode = theme.AppearanceDark
			}
			v := contextPanelSnapshot()
			buffer := contextmeter.ContextAmount{Known: true, Amount: 10, Text: "10"}
			v.Buffer = &buffer
			open := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(float32(width))).Children(func() {
					contextmeter.ContextUsage(snapConst(v), open)
				})
			}, testkit.WithSize(700, 600), testkit.WithMode(mode))
			tt := h.Tester
			m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
			if !ok {
				t.Fatal("buffer changed the observed usage percentage")
			}
			b := m.Bounds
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
				color s.Color
			}{{.2, meterui.UsageColor(nil, 2)}, {.5, meterui.UsageColor(nil, 4)}, {.65, theme.Theme(dark).Border}, {.85, theme.Theme(dark).Border}} {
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
	v := ui.NewSignalFunc(contextPanelSnapshot(), nil)
	buffer := ui.NewSignal(contextmeter.ContextAmount{Known: true, Amount: 10, Text: "10"})
	readSnap := func() contextmeter.ContextSnapshot {
		snap := v.Get()
		b := buffer.Get()
		snap.Buffer = &b
		return snap
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			contextmeter.ContextUsage(readSnap, nil)
		})
	}, testkit.WithSize(500, 500), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	next := v.Peek()
	next.Categories = append([]contextmeter.ContextCategory(nil), next.Categories...)
	next.Categories[0].Value = contextmeter.ContextAmount{Known: true, Amount: 35, Text: "35", Quality: "≈"}
	v.Set(next)
	tt.Frame()
	if !tt.HasText("分类与总量未对齐") || !tt.HasText("≈ 35") {
		t.Fatal("mismatch hid the estimate or stretched it to the observed total")
	}
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
	if !ok {
		t.Fatal("actual total changed with an estimate")
	}
	b := m.Bounds
	r, g, bl, _ := tt.Image().At(int(b.X+b.W*.5), int(b.Y+b.H/2)).RGBA()
	want := theme.Theme(false).Accent
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(bl>>8) != want.B {
		t.Fatal("mismatched categories were still charted as a decomposition")
	}
	next = v.Peek()
	next.Used.Known = false
	next.Remaining.Known = false
	v.Set(next)
	tt.Frame()
	if !tt.HasText("总量未知") || !tt.HasText("≈ 35") || !tt.HasText("— / 100") {
		t.Fatal("unknown totals erased independent known categories")
	}
	next = v.Peek()
	next.Used.Known = true
	next.Categories = append([]contextmeter.ContextCategory(nil), next.Categories...)
	next.Categories[0].Value = contextmeter.ContextAmount{Known: true, Amount: 40, Text: "40"}
	v.Set(next)
	tt.Frame()
	if !tt.HasText("留白不代表实际余量") {
		t.Fatal("missing remainder was inferred instead of disclosed")
	}
	m, ok = tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100")
	if !ok {
		t.Fatal("missing total during a partial budget")
	}
	b = m.Bounds
	r, g, bl, _ = tt.Image().At(int(b.X+b.W*.96), int(b.Y+b.H/2)).RGBA()
	bg := theme.Theme(false).Surface
	if uint8(r>>8) == bg.R && uint8(g>>8) == bg.G && uint8(bl>>8) == bg.B {
		t.Fatal("known reserve was lost or moved beside used content during a partial budget")
	}
	nb := buffer.Peek()
	nb.Known = false
	buffer.Set(nb)
	next = v.Peek()
	next.Remaining = contextmeter.ContextAmount{Known: true, Amount: 30, Text: "30"}
	v.Set(next)
	tt.Frame()
	if !tt.HasText("留白不代表实际余量") || !tt.HasText("30.0%") {
		t.Fatal("unknown reserve removed independent supplied remainder values")
	}
	next = v.Peek()
	next.Window.Amount = math.NaN()
	v.Set(next)
	tt.Frame()
	if !tt.HasText("总量未知") || tt.HasText("40.0%") {
		t.Fatal("nonfinite window produced category percentages")
	}
}

func TestContextUsagePanelViewingOnlyAndRetainedDisclosure(t *testing.T) {
	buffer := contextmeter.ContextAmount{Known: true, Amount: 10, Text: "10"}
	initSnap := contextPanelSnapshot()
	initSnap.Buffer = &buffer
	v := ui.NewSignalFunc(initSnap, nil)
	expanded := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			contextmeter.ContextUsage(v.Get, expanded)
		})
	}, testkit.WithSize(500, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	if err := tt.Click("系统工具的较长分类名称, 40, 40.0%"); err != nil {
		t.Fatal(err)
	}
	cur := v.Peek()
	if cur.Used.Amount != 60 || cur.Categories[0].Value.Amount != 40 || buffer.Amount != 10 {
		t.Fatal("inspection mutated host observations")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if expanded.Peek() {
		t.Fatal("outer disclosure did not fold")
	}
	if !tt.HasText("60.0") || !tt.HasText("60 / 100") {
		t.Fatal("folding hid the actual summary")
	}
	next := v.Peek()
	next.Used.Amount = 50
	next.Used.Text = "50"
	v.Set(next)
	tt.Frame()
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !expanded.Peek() || !tt.HasText("50.0%") {
		t.Fatal("snapshot update lost disclosure preferences or the actual total")
	}
}

func TestContextUsageInspectionEscapeBeforeFolding(t *testing.T) {
	v := contextPanelSnapshot()
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			contextmeter.ContextUsage(snapConst(v), open)
		})
	}, testkit.WithSize(500, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	const category = "系统工具的较长分类名称, 40, 40.0%"
	if err := tt.Click(category); err != nil {
		t.Fatal(err)
	}
	if !h.MustAccessByRole(ui.RoleToggleButton, category).Checked {
		t.Fatal("category was not pinned")
	}
	tt.KeyPress(0, ui.KeyEscape)
	if h.MustAccessByRole(ui.RoleToggleButton, category).Checked {
		t.Fatal("Escape left category pinned")
	}
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("clearing pinned inspection folded the panel")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() || !tt.Focused("上下文") {
		t.Fatal("second Escape did not fold and restore header focus")
	}
}

func TestContextUsageSummaryStripHoverLinksAndFoldedInput(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		v := contextPanelSnapshot()
		buffer := contextmeter.ContextAmount{Known: true, Amount: 10}
		v.Buffer = &buffer
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360)).Children(func() {
				contextmeter.ContextUsage(snapConst(v), open)
			})
		}, testkit.WithSize(400, 500), testkit.WithMode(mode))
		tt := h.Tester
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
		stripIdle := testkit.UsagePixel(tt.Image(), sx, sy)
		tt.MoveTo(ui.Point{X: header.Bounds.X + header.Bounds.W/2, Y: header.Bounds.Y + header.Bounds.H/2})
		tt.Advance(time.Second)
		if testkit.UsagePixel(tt.Image(), sx, sy) != stripIdle {
			t.Fatal("header hover painted the independent summary strip")
		}
		tools, ok := tt.AccessByRole(ui.RoleToggleButton, "系统工具的较长分类名称, 40, 40.0%")
		if !ok {
			t.Fatal("missing category row")
		}
		rx, ry := tools.Bounds.X+tools.Bounds.W/2, tools.Bounds.Y+2
		rowIdle := testkit.UsagePixel(tt.Image(), rx, ry)
		toolX, toolY := b.X+b.W*.2, b.Y+b.H/2
		toolIdle := testkit.UsagePixel(tt.Image(), toolX, toolY)
		tt.MoveTo(ui.Point{X: toolX, Y: toolY})
		tt.Advance(time.Second)
		if testkit.UsagePixel(tt.Image(), rx, ry) == rowIdle {
			t.Fatal("summary span hover did not highlight its category row")
		}
		files, ok := tt.AccessByRole(ui.RoleToggleButton, "记忆文件, 20, 20.0%")
		if !ok {
			t.Fatal("missing file category")
		}
		tt.MoveTo(ui.Point{X: files.Bounds.X + files.Bounds.W/2, Y: files.Bounds.Y + files.Bounds.H/2})
		tt.Advance(time.Second)
		if testkit.UsagePixel(tt.Image(), toolX, toolY) == toolIdle {
			t.Fatal("category hover did not dim unrelated summary spans")
		}
		if _, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 60.0% · 60 / 100"); !ok {
			t.Fatal("inspection replaced the observed total with a category amount")
		}
		if err := tt.Click("上下文"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if err := tt.Click("记忆文件, 20"); err != nil {
			t.Fatal(err)
		}
		if !tt.Focused("记忆文件, 20") || open.Peek() {
			t.Fatal("folded summary lost independent native inspection input")
		}
		tt.Key(0, ui.KeyEscape)
		if open.Peek() || v.Used.Amount != 60 || v.Categories[1].Value.Amount != 20 {
			t.Fatal("summary Escape toggled disclosure or changed observed data")
		}
	}
}

func TestContextLegendKeepsFocusAndOrderAcrossSources(t *testing.T) {
	for _, form := range []string{"panel", "window"} {
		t.Run(form, func(t *testing.T) {
			initial := contextPanelSnapshot()
			initial.Categories[0].Name = "Tools"
			initial.Categories[1].Name = "Files"
			next := contextPanelSnapshot()
			next.Categories[0], next.Categories[1] = next.Categories[1], next.Categories[0]
			next.Categories[0].Name = "Files"
			next.Categories[1].Name = "Tools"
			next.Categories[1].Value.Text = "40.000"
			next.Categories[1].Value.Quality = "≈"

			first := ui.NewSignalFunc(initial, nil)
			second := ui.NewSignalFunc(next, nil)
			current := ui.NewSignal(first)
			st := contextmeter.NewContextCapacityState(initial)
			visible := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(visible, func() {
					if form == "window" {
						contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
					} else {
						contextmeter.ContextUsage(func() contextmeter.ContextSnapshot { return current.Get().Get() }, nil)
					}
				})
			}, testkit.WithSize(480, 800), testkit.WithReduceMotion(true))
			tt := h.Tester
			if err := tt.Focus("Tools, 40, 40.0%"); err != nil {
				t.Fatal(err)
			}
			if form == "window" {
				if !st.Update(initial.Ref, next) {
					t.Fatal("reorder update rejected")
				}
			} else {
				current.Set(second)
			}
			tt.Frame()
			const updated = "Tools, ≈ 40.000, 40.0%"
			tools, ok := tt.AccessByRole(ui.RoleToggleButton, updated)
			files, found := tt.AccessByRole(ui.RoleToggleButton, "Files, 20, 20.0%")
			if !ok || !found || tools.Bounds.Y <= files.Bounds.Y || !tt.Focused(updated) {
				t.Fatalf("reorder lost row order, precision or focus: %v", tt.Texts())
			}
			made := tt.Stats().Made
			rename := next
			rename.Categories = append([]contextmeter.ContextCategory(nil), next.Categories...)
			rename.Categories[0].Name = "Data"
			if form == "window" {
				if !st.Update(next.Ref, rename) {
					t.Fatal("rename update rejected")
				}
			} else {
				first.Set(contextmeter.ContextSnapshot{})
				second.Set(rename)
			}
			tt.Frame()
			if !tt.HasText("Data, 20, 20.0%") || !tt.Focused(updated) || tt.Stats().Made != made {
				t.Fatalf("single row update rebuilt elements or lost focus: made %d -> %d", made, tt.Stats().Made)
			}
			visible.Set(false)
			tt.Frame()
			if form == "window" {
				st.Update(rename.Ref, contextmeter.ContextSnapshot{})
			} else {
				second.Set(contextmeter.ContextSnapshot{})
			}
			tt.Frame()
			if tt.HasText(updated) || testkit.HasPendingWork(tt) {
				t.Fatal("removed legend retained a row or pending work")
			}
		})
	}
}
