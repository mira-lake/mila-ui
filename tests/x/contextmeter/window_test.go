package contextmeter_test

import (
	"bytes"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func updateState(t testing.TB, st *contextmeter.ContextCapacityState, fn func(*contextmeter.ContextSnapshot)) {
	t.Helper()
	next := st.Snapshot()
	ref := next.Ref
	fn(&next)
	if !st.Update(ref, next) {
		t.Fatalf("ContextCapacityState.Update rejected for ref %+v -> %+v", ref, next.Ref)
	}
}

func newWindowState(done, expanded bool) *contextmeter.ContextCapacityState {
	st := contextmeter.NewContextCapacityState(windowSnapshot(done))
	st.SetWindowExpanded(expanded)
	return st
}

func TestContextWindowModelTagKeepsReasoningAtNarrowWidths(t *testing.T) {
	for _, width := range []int{260, 380} {
		v := windowSnapshot(false)
		v.Model = "A model with a deliberately long name"
		v.Reasoning = "xhigh"
		v.ModelIcon = brands.OpenAI()
		st := contextmeter.NewContextCapacityState(v)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(float32(width))).Children(func() {
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
			})
		}, testkit.WithSize(float32(width), 900), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		name, ok := tt.Find(v.Model)
		if !ok {
			t.Fatal("missing model identity")
		}
		reasoning, ok := tt.Find("· xhigh")
		if !ok || reasoning.W < 35 || reasoning.X < name.X+name.W || reasoning.X+reasoning.W > float32(width)-12 {
			t.Fatalf("model displaced reasoning at width %d: model=%v reasoning=%v", width, name, reasoning)
		}
		updateState(t, st, func(s *contextmeter.ContextSnapshot) { s.Model = "" })
		tt.Frame()
		if tt.HasText("· xhigh") {
			t.Fatal("missing model left an orphan identity tag")
		}
	}
}

func TestContextWindowCompactionGlyphWithoutVisibleReceipt(t *testing.T) {
	st := newWindowState(false, true)
	calls := 0
	o := contextmeter.ContextWindowOptions{
		OnCompact: func() {
			calls++
			updateState(t, st, func(s *contextmeter.ContextSnapshot) {
				s.Compaction = contextmeter.ContextCompaction{ID: "request", Phase: contextmeter.ContextCompactionRunning}
			})
		},
	}
	h := windowTester(t, st, o)
	tt := h.Tester
	idle, _ := tt.AccessByRole(ui.RoleButton, "压缩上下文")
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	busy, ok := tt.AccessByRole(ui.RoleButton, "正在生成摘要")
	if !ok || !busy.Busy || !busy.Disabled || busy.Bounds != idle.Bounds {
		t.Fatalf("running changed geometry or lost native busy state: %+v", busy)
	}
	tt.ClickAt(ui.Point{X: busy.Bounds.X + busy.Bounds.W/2, Y: busy.Bounds.Y + busy.Bounds.H/2})
	if calls != 1 {
		t.Fatal("busy action emitted another intent")
	}
	tt.MoveTo(ui.Point{X: 490, Y: 890})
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
	for _, phase := range []contextmeter.ContextCompactionPhase{contextmeter.ContextCompactionDone, contextmeter.ContextCompactionFailed, contextmeter.ContextCompactionCancelled} {
		updateState(t, st, func(s *contextmeter.ContextSnapshot) {
			s.Compaction.Phase = phase
			s.Compaction.Detail = "Receipt detail"
		})
		tt.Frame()
		tt.Advance(time.Second)
		action, ok := tt.AccessByRole(ui.RoleButton, "压缩上下文")
		status, hasStatus := tt.AccessByRole(ui.RoleStatus, "")
		if !ok || action.Busy || action.Bounds != idle.Bounds || !hasStatus || status.Bounds.W != 0 || status.Bounds.H != 0 || testkit.HasPendingWork(tt) {
			t.Fatalf("phase %v added visible results, changed the action or kept animating", phase)
		}
	}
}

func windowSnapshot(done bool) contextmeter.ContextSnapshot {
	used, summary, messages := 318400.0, 0.0, 257000.0
	if done {
		used, summary, messages = 122000, 18600, 42000
	}
	reserve := contextmeter.ContextAmount{Known: true, Amount: 28000}
	v := contextmeter.ContextSnapshot{
		Used:                 contextmeter.ContextAmount{Known: true, Amount: used},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 475000, Text: "475k"},
		Remaining:            contextmeter.ContextAmount{Known: true, Amount: 475000 - used - 28000},
		Buffer:               &reserve,
		Threshold:            .8,
		CategoriesComparable: true,
	}
	ids := []string{"system", "tools", "files", "skills", "summary", "messages"}
	names := []string{"System", "Tools", "Files", "Skills", "Summary", "Messages"}
	values := []float64{12000, 19000, 21200, 9200, summary, messages}
	for i, id := range ids {
		v.Categories = append(v.Categories, contextmeter.ContextCategory{
			ID: id, Name: names[i], Value: contextmeter.ContextAmount{Known: true, Amount: values[i]}, Color: meterui.UsageColor(nil, i),
		})
	}
	return v
}

func windowTester(t testing.TB, st *contextmeter.ContextCapacityState, o contextmeter.ContextWindowOptions) *testkit.Harness {
	t.Helper()
	return testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			contextmeter.ContextWindow(st, o)
		})
	}, testkit.WithSize(500, 900), testkit.WithMode(theme.AppearanceLight))
}

func TestFoldedContextWindowTrackHonorsReducedMotion(t *testing.T) {
	for _, mode := range []struct {
		name          string
		local, system bool
	}{
		{name: "normal"},
		{name: "scoped", local: true},
		{name: "system", system: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			initSnap := windowSnapshot(false)
			st := contextmeter.NewContextCapacityState(initSnap)
			st.SetWindowExpanded(false)
			ink := initSnap.Categories[len(initSnap.Categories)-1].Color
			localReduce := ui.NewSignal(mode.local)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360)).Children(func() {
					theme.WithReducedMotion(localReduce, func() {
						contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
					})
				})
			}, testkit.WithSize(500, 150), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(mode.system))
			tt := h.Tester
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
			if !st.Update(initSnap.Ref, windowSnapshot(true)) {
				t.Fatal("snapshot update rejected")
			}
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
			c := meterui.UsageColor(nil, i)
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
	st := newWindowState(false, true)
	calls := 0
	h := windowTester(t, st, contextmeter.ContextWindowOptions{
		OnCompact: func() { calls++ },
	})
	tt := h.Tester
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if calls != 1 || st.Snapshot().Compaction.Phase != contextmeter.ContextCompactionIdle || st.Snapshot().Used.Amount != 318400 {
		t.Fatal("view executed work or changed observations")
	}
	if err := tt.Click("Files, 21.2k, 4.5%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if row, ok := tt.AccessByRole(ui.RoleToggleButton, "Files, 21.2k, 4.5%"); !ok || !row.Checked {
		t.Fatal("category inspection did not pin")
	}
	updateState(t, st, func(s *contextmeter.ContextSnapshot) {
		s.Compaction = contextmeter.ContextCompaction{
			ID:      "request-1",
			Phase:   contextmeter.ContextCompactionRunning,
			Targets: []contextmeter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}},
		}
	})
	tt.Frame()
	if err := tt.Click("上下文"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if st.WindowExpanded() || !tt.HasText("318.4k") {
		t.Fatal("fold hid total")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "正在整理较早消息"); !ok {
		t.Fatal("fold hid an ongoing operation")
	}
	tt.Advance(3 * time.Second)
	if st.Snapshot().Compaction.Phase != contextmeter.ContextCompactionRunning || st.Snapshot().Used.Amount != 318400 {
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
	st := newWindowState(false, true)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
	done := windowSnapshot(true)
	done.Compaction = contextmeter.ContextCompaction{
		ID:                "success",
		Phase:             contextmeter.ContextCompactionDone,
		Released:          contextmeter.ContextAmount{Known: true, Amount: 1000},
		SummaryCategoryID: "summary",
	}
	if !st.Update(st.Snapshot().Ref, done) {
		t.Fatal("done snapshot update rejected")
	}
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	texts := tt.Texts()
	number := regexp.MustCompile(`^([0-9]+\.[0-9]+)k$`)
	available := regexp.MustCompile(`^([0-9]+\.[0-9]+)k 可用$`)
	used, free := -1.0, -1.0
	for _, txt := range texts {
		if m := number.FindStringSubmatch(txt); m != nil && used < 0 {
			used, _ = strconv.ParseFloat(m[1], 64)
		}
		if m := available.FindStringSubmatch(txt); m != nil {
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
	if info, ok := tt.AccessNamed("325.0k 可用"); !ok || info.Description != "上次压缩：已释放 1.0k" {
		t.Errorf("available capacity description = %q, want a single release receipt", info.Description)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已释放 1.0k"); !ok {
		t.Fatal("release was inferred from the total instead of the receipt")
	}
	updateState(t, st, func(s *contextmeter.ContextSnapshot) { s.Compaction.Released.Known = false })
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "上下文已整理"); !ok {
		t.Fatal("unknown release fabricated a saving")
	}
}

func TestContextWindowFailureCancelAndObjectIdentity(t *testing.T) {
	first := newWindowState(false, true)
	second := newWindowState(true, true)
	active := ui.NewSignal(first)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			ui.DynamicOn(active.Get, func(st *contextmeter.ContextCapacityState) {
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{
					OnCompact: func() { calls++ },
				})
			})
		})
	}, testkit.WithSize(500, 850), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	for _, phase := range []contextmeter.ContextCompactionPhase{contextmeter.ContextCompactionRunning, contextmeter.ContextCompactionFailed, contextmeter.ContextCompactionCancelled} {
		updateState(t, first, func(s *contextmeter.ContextSnapshot) {
			s.Compaction = contextmeter.ContextCompaction{ID: "original", Phase: phase}
		})
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText("318.4k") || first.Snapshot().Used.Amount != 318400 {
			t.Fatal("failed/cancelled operation shrank observations")
		}
	}
	if err := tt.Click("压缩上下文"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("retry did not emit an intent")
	}
	active.Set(second)
	tt.Frame()
	if !tt.HasText("122.0k") || tt.HasText("已取消整理") {
		t.Fatal("new original object inherited a former operation or tween")
	}
}

func TestContextWindowUnknownMismatchAndInvalidData(t *testing.T) {
	initSnap := windowSnapshot(false)
	initSnap.Used.Known = false
	initSnap.Remaining.Known = false
	st := contextmeter.NewContextCapacityState(initSnap)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
	if !tt.HasText("总量未知") || !tt.HasText("21.2k") || !tt.HasText("— 可用") {
		t.Fatal("unknown amount became zero or erased independent categories")
	}
	next := windowSnapshot(false)
	next.Categories[1].Value.Amount -= 500
	next.Categories[1].Value.Quality = "≈"
	if !st.Update(initSnap.Ref, next) {
		t.Fatal("mismatch update rejected")
	}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("318.4k") || !tt.HasText("≈ 18.5k") || !tt.HasText("分类与总量未对齐") {
		t.Fatal("mismatched estimates replaced observed usage")
	}
	updateState(t, st, func(s *contextmeter.ContextSnapshot) { s.Window.Amount = math.NaN() })
	tt.Frame()
	if !tt.HasText("分布未知") {
		t.Fatal("invalid window generated a grid scale")
	}
	over := windowSnapshot(false)
	over.Used.Amount = 500000
	if !st.Update(st.Snapshot().Ref, over) {
		t.Fatal("overage update rejected")
	}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("105.3%") || !tt.HasText("已超过上下文窗口") {
		t.Fatal("over-limit total was clipped out of the reading")
	}
}

func TestContextWindowInspectionAndPaintLifecycle(t *testing.T) {
	st := newWindowState(false, true)
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Hidden(hidden.Get).Children(func() {
			contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
		})
	}, testkit.WithSize(500, 900), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing native capacity metadata")
	}
	// Inspection never replaces the overall total.
	cell := windowGridRow(t, tt, m.Bounds, 1)[0]
	tt.MoveTo(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("318.4k") || !tt.HasText("System · 12.0k") {
		t.Fatal("grid hover did not inspect its original category")
	}
	tt.ClickAt(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2})
	tt.MoveTo(ui.Point{X: 480, Y: 880})
	tt.Key(0, ui.KeyEscape)
	if !st.WindowExpanded() {
		t.Fatal("clearing pinned inspection folded the card")
	}
	updateState(t, st, func(s *contextmeter.ContextSnapshot) {
		s.Compaction = contextmeter.ContextCompaction{
			ID:      "running",
			Phase:   contextmeter.ContextCompactionRunning,
			Targets: []contextmeter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}},
		}
	})
	tt.Frame()
	tt.Advance(time.Second)
	before := tt.Stats()
	tt.Advance(time.Second)
	if after := tt.Stats(); after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("paint-only running effect rebuilt/measured: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if testkit.HasPendingWork(tt) {
		t.Fatal("reduced motion kept scheduling frames")
	}
	tt.SetPreferences(ui.Preferences{})
	hidden.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	before = tt.Stats()
	tt.Advance(time.Second)
	if after := tt.Stats(); after.Made != before.Made || after.Painted != before.Painted || testkit.HasPendingWork(tt) {
		t.Fatal("hidden compaction kept running a view/paint loop")
	}
}

func TestContextWindowInspectionCrossesInternalGaps(t *testing.T) {
	st := newWindowState(false, true)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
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
	tt.MoveTo(ui.Point{X: first.X + 5*dx + first.W/2, Y: first.Y + 2*dy + first.H/2})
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
		tt.MoveTo(ui.Point{X: first.X + p[0], Y: first.Y + p[1]})
		if !tt.HasText("Messages · 257.0k") || colors() != want {
			t.Fatalf("category inspection flashed inside its own region at %v", p)
		}
	}
	tt.MoveTo(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2})
	if !tt.HasText("System · 12.0k") || colors() == want {
		t.Fatal("crossing a category boundary did not update inspection")
	}
	tt.MoveTo(ui.Point{X: 480, Y: 880})
	if tt.HasText("System · 12.0k") || tt.HasText("Messages · 257.0k") {
		t.Fatal("leaving the map kept hover inspection")
	}
}

// BenchmarkContextWindowWarmFrame measures steady-state warm frames for
// ContextWindow under idle and reduced-motion running snapshots.
func BenchmarkContextWindowWarmFrame(b *testing.B) {
	for _, running := range []bool{false, true} {
		name := "idle"
		if running {
			name = "running-static"
		}
		b.Run(name, func(b *testing.B) {
			snap := windowSnapshot(false)
			if running {
				snap.Compaction = contextmeter.ContextCompaction{
					ID:      "benchmark",
					Phase:   contextmeter.ContextCompactionRunning,
					Targets: []contextmeter.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}},
				}
			}
			st := contextmeter.NewContextCapacityState(snap)
			h := windowTester(b, st, contextmeter.ContextWindowOptions{})
			tt := h.Tester
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Advance(time.Second)
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// Keep the public shared footer available after native details have folded.
func TestExpandableCardPersistentFooter(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title:  prop.Str("Card"),
				Footer: func() { ui.Text("Operation status") },
			}, func() { ui.Text("Details") })
		})
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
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
			st := contextmeter.NewContextCapacityState(v)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(float32(width))).Children(func() {
					contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
				})
			}, testkit.WithSize(600, 900), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetScale(scale)
			m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
			if !ok {
				t.Fatal("missing grid")
			}
			b := m.Bounds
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
	st := newWindowState(false, true)
	width := ui.NewSignal(float32(360))
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) })).Children(func() {
			contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
		})
	}, testkit.WithSize(500, 900), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	for _, cfg := range []struct{ width, scale float32 }{{360, 1}, {280, 1.25}, {390, 2}, {220, 1}} {
		tt.MoveTo(ui.Point{X: 480, Y: 880})
		width.Set(cfg.width)
		tt.SetScale(cfg.scale)
		tt.Frame()
		m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
		if !ok {
			t.Fatal("missing resized grid")
		}
		row := windowGridRow(t, tt, m.Bounds, cfg.scale)
		cell := row[0]
		tt.ClickAt(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2})
		tt.MoveTo(ui.Point{X: 480, Y: 880})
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
	initSnap := windowSnapshot(true)
	initSnap.Compaction = contextmeter.ContextCompaction{ID: "finished", Phase: contextmeter.ContextCompactionDone, SummaryCategoryID: "summary"}
	st := contextmeter.NewContextCapacityState(initSnap)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 122.0k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	row := windowGridRow(t, tt, m.Bounds, 1)
	x, y := int(row[7].X+row[7].W/2), int(row[7].Y+row[1].X-row[0].X+row[7].H/2)
	beforeR, beforeG, beforeB, _ := tt.Image().At(x, y).RGBA()
	updateState(t, st, func(s *contextmeter.ContextSnapshot) {
		s.Used.Amount += 1000
		s.Remaining.Amount -= 1000
		s.Categories[5].Value.Amount += 1000
	})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	r, g, b, _ := tt.Image().At(x, y).RGBA()
	if r != beforeR || g != beforeG || b != beforeB {
		t.Fatal("unrelated snapshot replayed an old summary completion")
	}
}

func TestContextWindowDirectGridPressPinsWithoutPriorHover(t *testing.T) {
	st := newWindowState(false, true)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	cell := windowGridRow(t, tt, m.Bounds, 1)[0]
	tt.ClickAt(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2})
	tt.MoveTo(ui.Point{X: 480, Y: 880})
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("System · 12.0k") {
		t.Fatal("first grid press required an earlier hover frame")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if !st.WindowExpanded() || tt.HasText("System · 12.0k") {
		t.Fatal("Escape did not clear pinned inspection first")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.WindowExpanded() || !tt.Focused("上下文") {
		t.Fatal("following Escape did not fold and focus the header")
	}
}

func TestContextWindowThresholdIsHostPolicy(t *testing.T) {
	initSnap := windowSnapshot(false)
	initSnap.Used.Amount = 450000 // Already beyond the supplied threshold.
	st := contextmeter.NewContextCapacityState(initSnap)
	calls := 0
	h := windowTester(t, st, contextmeter.ContextWindowOptions{
		OnCompact: func() { calls++ },
	})
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()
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
	if calls != 1 || st.Snapshot().Used.Amount != 450000 {
		t.Fatal("explicit host intent changed snapshot or callback count")
	}
}

func TestContextWindowGridDragAcrossCellsAndReorderDoesNotPinStaleCell(t *testing.T) {
	st := newWindowState(false, true)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
	tt := h.Tester
	m, ok := tt.AccessByRole(ui.RoleMeter, "上下文 · 318.4k / 475k")
	if !ok {
		t.Fatal("missing grid")
	}
	row1 := windowGridRow(t, tt, m.Bounds, 1)
	// Cell 0 is System (12.0k); cell 12 is Files/Tools (different category); y=85% left is free space.
	cellA := ui.Point{X: row1[0].X + row1[0].W/2, Y: row1[0].Y + row1[0].H/2}
	cellB := ui.Point{X: row1[12].X + row1[12].W/2, Y: row1[12].Y + row1[12].H/2}
	freeCell := ui.Point{X: row1[0].X + row1[0].W/2, Y: m.Bounds.Y + m.Bounds.H*0.85}
	offGrid := ui.Point{X: 480, Y: 880}

	// Verify cellA hovers System and cellB hovers a distinct category.
	tt.MoveTo(cellA)
	tt.Frame()
	if !tt.HasText("System · 12.0k") {
		t.Fatalf("cellA did not hover System: %v", tt.Texts())
	}
	tt.MoveTo(cellB)
	tt.Frame()
	if tt.HasText("System · 12.0k") {
		t.Fatalf("cellB unexpectedly hovered System: %v", tt.Texts())
	}
	tt.MoveTo(offGrid)
	tt.Frame()

	// 1. Press cell A, drag to cell B, release on cell B -> must NOT pin A or B.
	tt.MoveTo(cellA)
	tt.Press(cellA, 0)
	tt.MoveTo(cellB)
	tt.Release(cellB)
	tt.MoveTo(offGrid)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("System · 12.0k") || tt.HasText("Tools · 19.0k") || tt.HasText("Files · 21.2k") {
		t.Fatalf("drag across grid cells pinned stale cell: %v", tt.Texts())
	}

	// 2. Press cell A, drag to free cell, release -> must NOT pin A.
	tt.MoveTo(cellA)
	tt.Press(cellA, 0)
	tt.MoveTo(freeCell)
	tt.Release(freeCell)
	tt.MoveTo(offGrid)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("System · 12.0k") {
		t.Fatalf("drag from category cell to free cell pinned stale cell: %v", tt.Texts())
	}

	// 3. Press cell A (index 0 = System), reorder categories so index 0 becomes Messages (257k), release at cell A -> must NOT pin.
	tt.MoveTo(cellA)
	tt.Press(cellA, 0)
	reordered := st.Snapshot()
	if len(reordered.Categories) < 6 {
		t.Fatalf("expected >=6 categories, got %d", len(reordered.Categories))
	}
	reordered.Categories[0], reordered.Categories[5] = reordered.Categories[5], reordered.Categories[0]
	if !st.Update(reordered.Ref, reordered) {
		t.Fatal("category reorder Update failed")
	}
	tt.Release(cellA)
	tt.MoveTo(offGrid)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("System · 12.0k") || tt.HasText("Messages · 257.0k") {
		t.Fatalf("category reorder during press pinned stale/reused index: %v", tt.Texts())
	}

	// 4. Fresh click on cell A now pins the reordered first category (Messages).
	tt.ClickAt(cellA)
	tt.MoveTo(offGrid)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Messages · 257.0k") {
		t.Fatalf("fresh click after reorder did not pin Messages: %v", tt.Texts())
	}
}
