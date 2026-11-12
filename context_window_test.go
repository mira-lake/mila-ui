package mila_test

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func windowSnapshot(done bool) mila.ContextSnapshot {
	used, summary, messages := 318400.0, 0.0, 257000.0
	if done {
		used, summary, messages = 122000, 18600, 42000
	}
	v := mila.ContextSnapshot{Used: mila.ContextAmount{Known: true, Amount: used}, Window: mila.ContextAmount{Known: true, Amount: 475000, Text: "475k"}, Remaining: mila.ContextAmount{Known: true, Amount: 475000 - used - 28000}, CategoriesComparable: true}
	ids := []string{"system", "tools", "files", "skills", "summary", "messages"}
	names := []string{"System", "Tools", "Files", "Skills", "Summary", "Messages"}
	values := []float64{12000, 19000, 21200, 9200, summary, messages}
	for i, id := range ids {
		v.Categories = append(v.Categories, mila.ContextCategory{ID: id, Name: names[i], Value: mila.ContextAmount{Known: true, Amount: values[i]}, Color: mila.UsageColor(i)})
	}
	return v
}
func windowOptions(open, files *bool) mila.ContextWindowOptions {
	reserve := mila.ContextAmount{Known: true, Amount: 28000}
	return mila.ContextWindowOptions{Usage: mila.ContextUsageOptions{Expanded: open, Buffer: &reserve, FilesExpanded: files, Files: []mila.ContextUsageFile{{ID: "agents", Name: "AGENTS.md", Value: mila.ContextAmount{Known: true, Amount: 3400}}}}, FilesCategoryID: "files", Threshold: .8}
}
func windowTester(v *mila.ContextSnapshot, o *mila.ContextWindowOptions) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		ui.Column(c).Width(360).Children(func() { mila.ContextWindow(c, *v, *o) })
	}, 500, 900)
}

func TestContextWindowIntentFilesAndRetainedStatus(t *testing.T) {
	v := windowSnapshot(false)
	open, files, calls := true, false, 0
	o := windowOptions(&open, &files)
	o.OnCompact = func() { calls++ }
	tt := windowTester(&v, &o)
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if calls != 1 || o.Compaction.Phase != mila.ContextCompactionIdle || v.Used.Amount != 318400 {
		t.Fatal("view executed work or changed observations")
	}
	if err := tt.Click("Files, 21.2k, 4.5%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !files || !tt.HasText("AGENTS.md") {
		t.Fatal("inline file disclosure did not open")
	}
	o.Compaction = mila.ContextCompaction{ID: "request-1", Phase: mila.ContextCompactionRunning, Targets: []mila.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
	tt.Frame()
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if open || !files || tt.HasText("AGENTS.md") || !tt.HasText("318.4k") {
		t.Fatal("fold lost file preference or hid total")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "正在整理较早消息"); !ok {
		t.Fatal("fold hid an ongoing operation")
	}
	tt.Advance(3 * time.Second)
	if o.Compaction.Phase != mila.ContextCompactionRunning || v.Used.Amount != 318400 {
		t.Fatal("animation invented a successful compaction")
	}
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !files || !tt.HasText("AGENTS.md") {
		t.Fatal("reopening lost file details")
	}
}

func TestContextWindowReceiptAndConservedReadouts(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil, nil)
	tt := windowTester(&v, &o)
	v = windowSnapshot(true)
	o.Compaction = mila.ContextCompaction{ID: "success", Phase: mila.ContextCompactionDone, Released: mila.ContextAmount{Known: true, Amount: 1000}, SummaryCategoryID: "summary"}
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
	o := windowOptions(nil, nil)
	object := "first"
	calls := 0
	o.OnCompact = func() { calls++ }
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() { c.Key(object); mila.ContextWindow(c, v, o) })
	}, 500, 850)
	for _, phase := range []mila.ContextCompactionPhase{mila.ContextCompactionRunning, mila.ContextCompactionFailed, mila.ContextCompactionCancelled} {
		o.Compaction = mila.ContextCompaction{ID: "original", Phase: phase}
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
	o.Compaction = mila.ContextCompaction{}
	tt.Frame()
	if !tt.HasText("122.0k") || tt.HasText("已取消整理") {
		t.Fatal("new original object inherited a former operation or tween")
	}
}

func TestContextWindowUnknownMismatchAndInvalidData(t *testing.T) {
	v := windowSnapshot(false)
	o := windowOptions(nil, nil)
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
	o := windowOptions(&open, nil)
	hidden := false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(mila.Theme(false))
		ui.Column(c).Width(360).Hidden(hidden).Children(func() { mila.ContextWindow(c, v, o) })
	}, 500, 900)
	meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing native capacity metadata")
	}
	// Inspection never replaces the overall total.
	tt.Move(meter.Bounds.X+5, meter.Bounds.Y+5)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("318.4k") || !tt.HasText("System · 12.0k") {
		t.Fatal("grid hover did not inspect its original category")
	}
	tt.ClickAt(meter.Bounds.X+5, meter.Bounds.Y+5)
	tt.Move(480, 880)
	tt.Key(0, ui.KeyEscape)
	if !open {
		t.Fatal("clearing pinned inspection folded the card")
	}
	o.Compaction = mila.ContextCompaction{ID: "running", Phase: mila.ContextCompactionRunning, Targets: []mila.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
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
	o := windowOptions(nil, nil)
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	b := m.Bounds
	dx, dy := (b.W+2.5)/20, (b.H+2.5)/10
	colors := func() (out [200][4]uint32) {
		img := tt.Image()
		for i := range out {
			x := int(b.X + (float32(i%20)+.5)*dx - 1.25)
			y := int(b.Y + (float32(i/20)+.5)*dy - 1.25)
			out[i][0], out[i][1], out[i][2], out[i][3] = img.At(x, y).RGBA()
		}
		return out
	}
	tt.Move(b.X+5.5*dx-1.25, b.Y+2.5*dy-1.25)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Messages · 257.0k") {
		t.Fatal("missing initial category inspection")
	}
	want := colors()
	for _, p := range [][2]float32{
		{6*dx - 1.25, 2.5*dy - 1.25}, // Horizontal gap.
		{6.5*dx - 1.25, 2.5*dy - 1.25},
		{6.5*dx - 1.25, 3*dy - 1.25}, // Vertical gap.
		{7*dx - 1.25, 3*dy - 1.25},   // Gap intersection.
		{7.5*dx - 1.25, 3.5*dy - 1.25},
	} {
		tt.Move(b.X+p[0], b.Y+p[1])
		if !tt.HasText("Messages · 257.0k") || colors() != want {
			t.Fatalf("category inspection flashed inside its own region at %v", p)
		}
	}
	tt.Move(b.X+dx/2-1.25, b.Y+dy/2-1.25)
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
			o := windowOptions(nil, nil)
			if running {
				o.Compaction = mila.ContextCompaction{ID: "benchmark", Phase: mila.ContextCompactionRunning, Targets: []mila.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}}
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
			mila.ExpandableCard(c, &open, mila.ExpandableCardOptions{Title: "Card", Footer: func() { ui.Text(c, "Operation status") }}, func() { ui.Text(c, "Details") })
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
			o := windowOptions(nil, nil)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(false))
				ui.Column(c).Width(float32(width)).Children(func() { mila.ContextWindow(c, v, o) })
			}, 600, 900)
			tt.SetScale(scale)
			meter, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
			if !ok {
				t.Fatal("missing grid")
			}
			b := meter.Bounds
			img := tt.Image()
			side := (b.W+2.5)/20 - 2.5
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
			for col := 0; col < 20; col++ {
				x := int((b.X + (float32(col)+.5)*(b.W+2.5)/20 - 1.25) * scale)
				top, end := -1, -1
				for y := int(b.Y*scale) - 2; y < int((b.Y+side)*scale)+2; y++ {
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
			}
		}
	}
}

func TestContextWindowOmittedFileCategoryRemainsIndependent(t *testing.T) {
	v := windowSnapshot(false)
	v.Categories = []mila.ContextCategory{{ID: "", Name: "Uncategorized", Value: v.Used}}
	files := false
	o := windowOptions(nil, &files)
	o.FilesCategoryID = ""
	tt := windowTester(&v, &o)
	if err := tt.Click("Uncategorized, 318.4k, 67.0%"); err != nil {
		t.Fatal(err)
	}
	if files || tt.HasText("AGENTS.md") {
		t.Fatal("an omitted category binding implicitly attached files")
	}
	if err := tt.Click("已加载文件 · 1"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !files || !tt.HasText("AGENTS.md") {
		t.Fatal("independent file disclosure was missing")
	}
}

func TestContextWindowLaterSnapshotDoesNotReplaySummaryArrival(t *testing.T) {
	v := windowSnapshot(true)
	o := windowOptions(nil, nil)
	o.Compaction = mila.ContextCompaction{ID: "finished", Phase: mila.ContextCompactionDone, SummaryCategoryID: "summary"}
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 122.0k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	step := (m.Bounds.W + 2.5) / 20
	x, y := int(m.Bounds.X+7.5*step-1.25), int(m.Bounds.Y+1.5*step-1.25)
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
	o := windowOptions(&open, nil)
	tt := windowTester(&v, &o)
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	tt.ClickAt(m.Bounds.X+5, m.Bounds.Y+5)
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
