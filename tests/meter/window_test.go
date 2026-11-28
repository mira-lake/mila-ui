package meter_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestContextWindowModelTagKeepsReasoningAtNarrowWidths(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	o.Model, o.Reasoning, o.ModelIcon = "A model with a deliberately long name", "xhigh", brands.OpenAI()
	for _, width := range []int{260, 380} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(float32(width)).Children(func() { meterui.ContextWindow(c, v, o) })
		}, width, 900)
		name, ok := tt.Find(o.Model)
		if !ok {
			t.Fatal("missing model identity")
		}
		reasoning, ok := tt.Find("· xhigh")
		if !ok || reasoning.W < 35 || reasoning.X < name.X+name.W || reasoning.X+reasoning.W > float32(width)-12 {
			t.Fatalf("model displaced reasoning at width %d: model=%v reasoning=%v", width, name, reasoning)
		}
		o.Model = ""
		tt.Frame()
		if tt.HasText("· xhigh") {
			t.Fatal("missing model left an orphan identity tag")
		}
		o.Model = "A model with a deliberately long name"
	}
}

func TestContextWindowCompactionGlyphWithoutVisibleReceipt(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	calls := 0
	o.OnCompact = func() {
		calls++
		o.Compaction = meterui.ContextCompaction{ID: "request", Phase: meterui.ContextCompactionRunning}
	}
	tt := windowTester(&v, &o)
	idle, _ := tt.AccessByRole(ui.RoleButton, "压缩上下文")
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	busy, ok := tt.AccessByRole(ui.RoleButton, "正在生成摘要")
	if !ok || !busy.Busy || !busy.Disabled || busy.Bounds != idle.Bounds {
		t.Fatalf("running changed geometry or lost native busy state: %+v", busy)
	}
	tt.ClickAt(busy.Bounds.X+busy.Bounds.W/2, busy.Bounds.Y+busy.Bounds.H/2)
	if calls != 1 {
		t.Fatal("busy action emitted another intent")
	}
	tt.Move(490, 890)
	tt.Advance(time.Second)
	// The top strip excludes the glyph and label: changes here require face motion.
	faceStrip := func() []byte {
		img := tt.Image()
		var pixels []byte
		for y := int(busy.Bounds.Y) + 3; y < int(busy.Bounds.Y)+6; y++ {
			left := img.PixOffset(int(busy.Bounds.X)+5, y)
			right := img.PixOffset(int(busy.Bounds.X+busy.Bounds.W)-5, y)
			pixels = append(pixels, img.Pix[left:right]...)
		}
		return pixels
	}
	tt.Advance(4 * time.Second)
	before := faceStrip()
	for range 12 {
		tt.Advance(50 * time.Millisecond)
		if !bytes.Equal(before, faceStrip()) {
			break
		}
	}
	if bytes.Equal(before, faceStrip()) {
		t.Fatal("busy face stopped animating outside the summary glyph")
	}
	for _, phase := range []meterui.ContextCompactionPhase{meterui.ContextCompactionDone, meterui.ContextCompactionFailed, meterui.ContextCompactionCancelled} {
		o.Compaction.Phase = phase
		o.Compaction.Detail = "Receipt detail"
		tt.Frame()
		tt.Advance(time.Second)
		action, ok := tt.AccessByRole(ui.RoleButton, "压缩上下文")
		status, hasStatus := tt.AccessByRole(ui.RoleStatus, "")
		if !ok || action.Busy || action.Bounds != idle.Bounds || !hasStatus || status.Bounds.W != 0 || status.Bounds.H != 0 || tt.FramePending() {
			t.Fatalf("phase %v added visible results, changed the action or kept animating", phase)
		}
	}
}

func windowSnapshot(done bool) meterui.ContextSnapshot {
	used, summary, messages := 318400.0, 0.0, 257000.0
	if done {
		used, summary, messages = 122000, 18600, 42000
	}
	v := meterui.ContextSnapshot{Used: meterui.ContextAmount{Known: true, Amount: used}, Window: meterui.ContextAmount{Known: true, Amount: 475000, Text: "475k"}, Remaining: meterui.ContextAmount{Known: true, Amount: 475000 - used - 28000}, CategoriesComparable: true}
	ids := []string{"system", "tools", "files", "skills", "summary", "messages"}
	names := []string{"System", "Tools", "Files", "Skills", "Summary", "Messages"}
	values := []float64{12000, 19000, 21200, 9200, summary, messages}
	for i, id := range ids {
		v.Categories = append(v.Categories, meterui.ContextCategory{ID: id, Name: names[i], Value: meterui.ContextAmount{Known: true, Amount: values[i]}, Color: meterui.UsageColor(i)})
	}
	return v
}
func windowOptions(open *bool) meterui.ContextWindowOptions {
	reserve := meterui.ContextAmount{Known: true, Amount: 28000}
	return meterui.ContextWindowOptions{Usage: meterui.ContextUsageOptions{Expanded: open, Buffer: &reserve}, Threshold: .8}
}
func windowTester(v *meterui.ContextSnapshot, o *meterui.ContextWindowOptions) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(360).Children(func() { meterui.ContextWindow(c, *v, *o) })
	}, 500, 900)
}

func TestFoldedContextWindowTrackHonorsReducedMotion(t *testing.T) {
	for _, mode := range []struct {
		name          string
		local, system bool
	}{
		{name: "normal"},
		{name: "instance", local: true},
		{name: "system", system: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			v := windowSnapshot(false)
			open := false
			o := windowOptions(&open)
			o.ReduceMotion = mode.local
			ink := v.Categories[len(v.Categories)-1].Color
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(360).Children(func() { meterui.ContextWindow(c, v, o) })
			}, 500, 150, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
			trackPixels := func() int {
				img := tt.Image()
				count := 0
				for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
					for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
						p := img.RGBAAt(x, y)
						if p.R == ink.R && p.G == ink.G && p.B == ink.B {
							count++
						}
					}
				}
				return count
			}
			tt.Advance(time.Second)
			before := trackPixels()
			v = windowSnapshot(true)
			tt.Frame()
			first := trackPixels()
			tt.Advance(2 * time.Second)
			settled := trackPixels()
			if settled == 0 || settled >= before {
				t.Fatalf("fixture did not shrink the painted Messages span: %d -> %d", before, settled)
			}
			if mode.local || mode.system {
				if first != settled {
					t.Fatalf("reduced track painted %d pixels before reaching %d", first, settled)
				}
			} else if first <= settled {
				t.Fatalf("normal track skipped its width transition: %d -> %d", first, settled)
			}
		})
	}
}

// Find the known-category cells in the actual first painted row, independently
// of the component's sizing formula or the amount of unused edge space.
func windowGridRow(t *testing.T, tt *ui.Tester, b ui.Rect, scale float32) []ui.Rect {
	t.Helper()
	img := tt.Image()
	colored := func(x, y int) bool {
		r, g, bl, _ := img.At(x, y).RGBA()
		for i := 0; i < 6; i++ {
			c := meterui.UsageColor(i)
			if uint8(r>>8) == c.R && uint8(g>>8) == c.G && uint8(bl>>8) == c.B {
				return true
			}
		}
		return false
	}
	left, top := -1, -1
	for y := int(b.Y * scale); y < int((b.Y+b.H)*scale) && top < 0; y++ {
		for x := int(b.X * scale); x < int((b.X+b.W)*scale); x++ {
			if colored(x, y) {
				left, top = x, y
				break
			}
		}
	}
	if top < 0 {
		t.Fatal("missing painted category cells")
	}
	right := left
	for colored(right+1, top) {
		right++
	}
	x, bottom := (left+right)/2, top
	for colored(x, bottom+1) {
		bottom++
	}
	y := (top + bottom) / 2
	var cells []ui.Rect
	for x := int(b.X * scale); x < int((b.X+b.W)*scale); x++ {
		if !colored(x, y) {
			continue
		}
		start := x
		for colored(x+1, y) {
			x++
		}
		cells = append(cells, ui.Rect{X: float32(start) / scale, Y: float32(top) / scale, W: float32(x-start+1) / scale, H: float32(bottom-top+1) / scale})
	}
	if len(cells) != 20 {
		t.Fatalf("expected 20 painted cells, got %d", len(cells))
	}
	return cells
}

func TestContextWindowIntentAndRetainedStatus(t *testing.T) {
	v := windowSnapshot(false)
	open, calls := true, 0
	o := windowOptions(&open)
	o.OnCompact = func() { calls++ }
	tt := windowTester(&v, &o)
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if calls != 1 || o.Compaction.Phase != meterui.ContextCompactionIdle || v.Used.Amount != 318400 {
		t.Fatal("view executed work or changed observations")
	}
	if err := tt.Click("Files, 21.2k, 4.5%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if row, ok := tt.AccessByRole(ui.RoleToggleButton, "Files, 21.2k, 4.5%"); !ok || !row.Checked {
		t.Fatal("category inspection did not pin")
	}
	o.Compaction = meterui.ContextCompaction{ID: "request-1", Phase: meterui.ContextCompactionRunning, Targets: []meterui.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
	tt.Frame()
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if open || !tt.HasText("318.4k") {
		t.Fatal("fold hid total")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "正在整理较早消息"); !ok {
		t.Fatal("fold hid an ongoing operation")
	}
	tt.Advance(3 * time.Second)
	if o.Compaction.Phase != meterui.ContextCompactionRunning || v.Used.Amount != 318400 {
		t.Fatal("animation invented a successful compaction")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if row, ok := tt.AccessByRole(ui.RoleToggleButton, "Files, 21.2k, 4.5%"); !ok || !row.Checked {
		t.Fatal("reopening lost pinned inspection")
	}
}

func TestContextWindowReceiptAndConservedReadouts(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	tt := windowTester(&v, &o)
	v = windowSnapshot(true)
	o.Compaction = meterui.ContextCompaction{ID: "success", Phase: meterui.ContextCompactionDone, Released: meterui.ContextAmount{Known: true, Amount: 1000}, SummaryCategoryID: "summary"}
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	texts := tt.Texts()
	number := regexp.MustCompile(`^([0-9]+\.[0-9]+)k$`)
	available := regexp.MustCompile(`^([0-9]+\.[0-9]+)k 可用$`)
	used, free := -1.0, -1.0
	for _, s := range texts {
		if m := number.FindStringSubmatch(s); m != nil && used < 0 {
			used, _ = strconv.ParseFloat(m[1], 64)
		}
		if m := available.FindStringSubmatch(s); m != nil {
			free, _ = strconv.ParseFloat(m[1], 64)
		}
	}
	if used <= 122 || used >= 318.4 || free < 0 || math.Abs(used+free+28-475) > .15 {
		t.Fatalf("readouts lost a common transition: used=%v free=%v texts=%v", used, free, texts)
	}
	tt.Advance(time.Second)
	if !tt.HasText("122.0k") || !tt.HasText("325.0k 可用") {
		t.Fatal("receipt did not update actual snapshot")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已释放 1.0k"); !ok {
		t.Fatal("release was inferred from the total instead of the receipt")
	}
	o.Compaction.Released.Known = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "上下文已整理"); !ok {
		t.Fatal("unknown release fabricated a saving")
	}
}

func TestContextWindowFailureCancelAndObjectIdentity(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	object := "first"
	calls := 0
	o.OnCompact = func() { calls++ }
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() { c.Key(object); meterui.ContextWindow(c, v, o) })
	}, 500, 850)
	for _, phase := range []meterui.ContextCompactionPhase{meterui.ContextCompactionRunning, meterui.ContextCompactionFailed, meterui.ContextCompactionCancelled} {
		o.Compaction = meterui.ContextCompaction{ID: "original", Phase: phase}
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText("318.4k") || v.Used.Amount != 318400 {
			t.Fatal("failed/cancelled operation shrank observations")
		}
	}
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("retry did not emit an intent")
	}
	object = "second"
	v = windowSnapshot(true)
	o.Compaction = meterui.ContextCompaction{}
	tt.Frame()
	if !tt.HasText("122.0k") || tt.HasText("已取消整理") {
		t.Fatal("new original object inherited a former operation or tween")
	}
}

func TestContextWindowUnknownMismatchAndInvalidData(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	v.Used.Known = false
	v.Remaining.Known = false
	tt := windowTester(&v, &o)
	if !tt.HasText("总量未知") || !tt.HasText("21.2k") || !tt.HasText("— 可用") {
		t.Fatal("unknown amount became zero or erased independent categories")
	}
	v = windowSnapshot(false)
	v.Categories[1].Value.Amount -= 500
	v.Categories[1].Value.Quality = "≈"
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("318.4k") || !tt.HasText("≈ 18.5k") || !tt.HasText("分类与总量未对齐") {
		t.Fatal("mismatched estimates replaced observed usage")
	}
	v.Window.Amount = math.NaN()
	tt.Frame()
	if !tt.HasText("分布未知") {
		t.Fatal("invalid window generated a grid scale")
	}
	v = windowSnapshot(false)
	v.Used.Amount = 500000
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("105.3%") || !tt.HasText("已超过上下文窗口") {
		t.Fatal("over-limit total was clipped out of the reading")
	}
}

func TestContextWindowInspectionAndPaintLifecycle(t *testing.T) {
	v := windowSnapshot(false)
	open := true
	o := windowOptions(&open)
	hidden := false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(360).Hidden(hidden).Children(func() { meterui.ContextWindow(c, v, o) })
	}, 500, 900)
	meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing native capacity metadata")
	}
	// Inspection never replaces the overall total.
	cell := windowGridRow(t, tt, meter.Bounds, 1)[0]
	tt.Move(cell.X+cell.W/2, cell.Y+cell.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("318.4k") || !tt.HasText("System · 12.0k") {
		t.Fatal("grid hover did not inspect its original category")
	}
	tt.ClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
	tt.Move(480, 880)
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("clearing pinned inspection folded the card")
	}
	o.Compaction = meterui.ContextCompaction{ID: "running", Phase: meterui.ContextCompactionRunning, Targets: []meterui.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatal("paint-only running effect rebuilt the view")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced motion kept scheduling frames")
	}
	tt.SetPreferences(ui.Preferences{})
	hidden = true
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden compaction kept running a view/paint loop")
	}
}

func TestContextWindowInspectionCrossesInternalGaps(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	b := m.Bounds
	row := windowGridRow(t, tt, b, 1)
	first := row[0]
	dx, dy, gap := row[1].X-first.X, row[1].X-first.X, row[1].X-first.X-first.W
	colors := func() (out [200][4]uint32) {
		img := tt.Image()
		for i := range out {
			x := int(first.X + float32(i%20)*dx + first.W/2)
			y := int(first.Y + float32(i/20)*dy + first.H/2)
			out[i][0], out[i][1], out[i][2], out[i][3] = img.At(x, y).RGBA()
		}
		return out
	}
	tt.Move(first.X+5*dx+first.W/2, first.Y+2*dy+first.H/2)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Messages · 257.0k") {
		t.Fatal("missing initial category inspection")
	}
	want := colors()
	for _, p := range [][2]float32{
		{6*dx - gap/2, 2*dy + first.H/2}, // Horizontal gap.
		{6*dx + first.W/2, 2*dy + first.H/2},
		{6*dx + first.W/2, 3*dy - gap/2}, // Vertical gap.
		{7*dx - gap/2, 3*dy - gap/2},     // Gap intersection.
		{7*dx + first.W/2, 3*dy + first.H/2},
	} {
		tt.Move(first.X+p[0], first.Y+p[1])
		if !tt.HasText("Messages · 257.0k") || colors() != want {
			t.Fatalf("category inspection flashed inside its own region at %v", p)
		}
	}
	tt.Move(first.X+first.W/2, first.Y+first.H/2)
	if !tt.HasText("System · 12.0k") || colors() == want {
		t.Fatal("crossing a category boundary did not update inspection")
	}
	tt.Move(480, 880)
	if tt.HasText("System · 12.0k") || tt.HasText("Messages · 257.0k") {
		t.Fatal("leaving the map kept hover inspection")
	}
}

func BenchmarkContextWindowRebuild(b *testing.B) {
	for _, running := range []bool{false, true} {
		name := "idle"
		if running {
			name = "running-static"
		}
		b.Run(name, func(b *testing.B) {
			v := windowSnapshot(false)
			o := windowOptions(nil)
			if running {
				o.Compaction = meterui.ContextCompaction{ID: "benchmark", Phase: meterui.ContextCompactionRunning, Targets: []meterui.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
			}
			tt := windowTester(&v, &o)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// Keep the public shared footer available after native details have folded.
func TestExpandableCardPersistentFooter(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(320).Children(func() {
			card.ExpandableCard(c, &open, card.ExpandableCardOptions{Title: "Card", Footer: func() { ui.Text(c, "Operation status") }}, func() { ui.Text(c, "Details") })
		})
	}, 400, 300)
	if !tt.HasText("Operation status") || tt.HasText("Details") {
		t.Fatal("footer shares the hidden body lifetime")
	}
	if strings.Contains(strings.Join(tt.Texts(), " "), "Details") {
		t.Fatal("folded details remained visible")
	}
}

func TestContextWindowMixedSquaresSharePhysicalRowEdges(t *testing.T) {
	for _, width := range []int{220, 390} {
		for _, scale := range []float32{1, 1.25, 2} {
			v := windowSnapshot(false)
			o := windowOptions(nil)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Width(float32(width)).Children(func() { meterui.ContextWindow(c, v, o) })
			}, 600, 900)
			tt.SetScale(scale)
			meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
			if !ok {
				t.Fatal("missing grid")
			}
			b := meter.Bounds
			img := tt.Image()
			cells := windowGridRow(t, tt, b, scale)
			colored := func(x, y int) bool {
				r, g, bl, _ := img.At(x, y).RGBA()
				for _, cat := range v.Categories {
					cl := cat.Color
					if uint8(r>>8) == cl.R && uint8(g>>8) == cl.G && uint8(bl>>8) == cl.B {
						return true
					}
				}
				return false
			}
			rowTop, rowEnd := -1, -1
			gap := float32(-1)
			for col, cell := range cells {
				x := int((cell.X + cell.W/2) * scale)
				top, end := -1, -1
				for y := int(b.Y*scale) - 2; y < int((cell.Y+cell.H)*scale)+2; y++ {
					if colored(x, y) {
						if top < 0 {
							top = y
						}
						end = y
					} else if top >= 0 {
						break
					}
				}
				if top < 0 {
					t.Fatalf("missing visible cell width%d scale%v col%d", width, scale, col)
				}
				left, right := x, x
				y := (top + end) / 2
				for colored(left-1, y) {
					left--
				}
				for colored(right+1, y) {
					right++
				}
				if right-left != end-top {
					t.Fatalf("non-square cell width%d scale%v col%d: %dx%d", width, scale, col, right-left+1, end-top+1)
				}
				if col == 0 {
					rowTop, rowEnd = top, end
				} else if top != rowTop || end != rowEnd {
					t.Fatalf("uneven physical row width%d scale%v col%d: %d..%d vs %d..%d", width, scale, col, top, end, rowTop, rowEnd)
				}
				if col > 0 {
					previous := cells[col-1]
					got := float32(math.Round(float64((cell.X - previous.X - previous.W) * scale)))
					if gap < 0 {
						gap = got
					} else if got != gap {
						t.Fatalf("uneven physical gap width%d scale%v col%d: %v vs %v", width, scale, col, got, gap)
					}
				}
			}
		}
	}
}

func TestContextWindowGridInspectionAfterScaleAndResize(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil)
	width := float32(360)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(width).Children(func() { meterui.ContextWindow(c, v, o) })
	}, 500, 900)
	for _, cfg := range []struct{ width, scale float32 }{{360, 1}, {280, 1.25}, {390, 2}, {220, 1}} {
		tt.Move(480, 880)
		width = cfg.width
		tt.SetScale(cfg.scale)
		tt.Frame()
		meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
		if !ok {
			t.Fatal("missing resized grid")
		}
		row := windowGridRow(t, tt, meter.Bounds, cfg.scale)
		cell := row[0]
		tt.ClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
		tt.Move(480, 880)
		if !tt.HasText("System · 12.0k") {
			t.Fatalf("painted cell and input disagreed after width%v scale%v", cfg.width, cfg.scale)
		}
		tt.Key(0, ui.KeyEscape)
		if tt.HasText("System · 12.0k") {
			t.Fatal("resized grid did not clear pinned inspection")
		}
	}
}

func TestContextWindowLaterSnapshotDoesNotReplaySummaryArrival(t *testing.T) {
	v := windowSnapshot(true)
	o := windowOptions(nil)
	o.Compaction = meterui.ContextCompaction{ID: "finished", Phase: meterui.ContextCompactionDone, SummaryCategoryID: "summary"}
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 122.0k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	row := windowGridRow(t, tt, m.Bounds, 1)
	x, y := int(row[7].X+row[7].W/2), int(row[7].Y+row[1].X-row[0].X+row[7].H/2)
	beforeR, beforeG, beforeB, _ := tt.Image().At(x, y).RGBA()
	v.Used.Amount += 1000
	v.Remaining.Amount -= 1000
	v.Categories[5].Value.Amount += 1000
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	r, g, b, _ := tt.Image().At(x, y).RGBA()
	if r != beforeR || g != beforeG || b != beforeB {
		t.Fatal("unrelated snapshot replayed an old summary completion")
	}
}

func TestContextWindowDirectGridPressPinsWithoutPriorHover(t *testing.T) {
	v := windowSnapshot(false)
	open := true
	o := windowOptions(&open)
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	cell := windowGridRow(t, tt, m.Bounds, 1)[0]
	tt.ClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
	tt.Move(480, 880)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("System · 12.0k") {
		t.Fatal("first grid press required an earlier hover frame")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if !open || tt.HasText("System · 12.0k") {
		t.Fatal("Escape did not clear pinned inspection first")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open || !tt.Focused("上下文") {
		t.Fatal("following Escape did not fold and focus the header")
	}
}

func TestContextWindowThresholdIsHostPolicy(t *testing.T) {
	v := windowSnapshot(false)
	v.Used.Amount = 450000 // Already beyond the supplied threshold.
	open, calls := true, 0
	o := windowOptions(&open)
	o.OnCompact = func() { calls++ }
	tt := windowTester(&v, &o)
	tt.SetLocale("en")
	if !tt.HasText("Compaction threshold: 80%") {
		t.Fatal("missing host threshold caption", tt.Texts())
	}
	tt.Advance(time.Second)
	if calls != 0 {
		t.Fatal("crossing threshold executed compaction")
	}
	if err := tt.Click("Compact context"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || v.Used.Amount != 450000 {
		t.Fatal("explicit host intent changed snapshot or callback count")
	}
}
