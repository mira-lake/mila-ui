package chart_test

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pieData() chart.PieChartSnapshot {
	return chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Label: "Alpha", Value: 10}, {ID: "b", Label: "Beta", Value: 30}, {ID: "z", Label: "Zero", Value: 0}}}
}
func TestPieChartAtomicDetachedSnapshotAndIdentity(t *testing.T) {
	var s chart.PieChartState
	data := pieData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	data.Items[0].Value = 999
	data.Items[0].ID = "changed"
	tt := newReducedPlotTester(t, func() { chart.PieChart(&s, chart.PieChartOptions{}) }, 500, 480)
	if !hasReadoutPair(tt, "Alpha", "10") || !tt.HasText("25.0%") {
		t.Fatal("snapshot aliases host data", tt.Texts())
	}
	for _, items := range [][]chart.PieChartItem{
		{{ID: "bad", Value: -1}}, {{ID: "bad", Value: math.Inf(1)}},
		{{ID: "same", Value: 1}, {ID: "same", Value: 2}}, {{Value: 1}},
		{{ID: "big", Value: math.MaxFloat64 / 8}, {ID: "extra", Value: math.MaxFloat64 / 8}},
	} {
		if err := s.Replace(chart.PieChartSnapshot{Items: items}); err == nil || s.InspectedID() != "a" {
			t.Fatal("invalid update adopted", items)
		}
	}
	data = pieData()
	data.Items[0], data.Items[1] = data.Items[1], data.Items[0]
	if err := s.Replace(data); err != nil || s.InspectedID() != "a" {
		t.Fatal("reordering lost original identity", err)
	}
	s.SetItemVisible("b", false)
	tt.Frame()
	if !tt.HasText("100.0%") || s.ItemVisible("b") {
		t.Fatal("hidden item remains in denominator", tt.Texts())
	}
	if err := s.Replace(chart.PieChartSnapshot{}); err != nil || s.InspectedID() != "" {
		t.Fatal("empty snapshot retained removed identity", err)
	}
}

func TestPieChartFilteredReadoutKeepsPlotStill(t *testing.T) {
	var s chart.PieChartState
	data := pieData()
	tt := newReducedPlotTester(t, func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center)).Children(func() {
			chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Usage"), Donut: true, HideLegend: true, Unit: prop.Str("kToken")})
		})
	}, 240, 420)
	for _, tc := range []struct {
		width               float32
		locale, name, share string
	}{
		{240, "zh-Hans", "Astra · 每日用量与生成速度", "占可见合计 25.0%"},
		{240, "en", "Astra · Generation speed", "25.0% of visible total"},
		{320, "en", "Astra · Generation speed", "25.0% of visible total"},
		{520, "en", "Astra · Generation speed", "25.0% of visible total"},
	} {
		data.Items[0].Label = tc.name
		if err := s.Replace(data); err != nil {
			t.Fatal(err)
		}
		s.SetItemVisible("z", false)
		s.Inspect("")
		tt.SetLocale(tc.locale)
		tt.Resize(tc.width, 420)
		tt.Frame()
		tt.Frame()
		before, _ := tt.AccessByRole(ui.RoleGroup, "Usage")
		total, _ := tt.Find("40 kToken")
		s.Inspect("a")
		tt.Frame()
		after, _ := tt.AccessByRole(ui.RoleGroup, "Usage")
		label, _ := tt.Find(tc.name)
		value, ok := tt.Find("10 kToken")
		share, found := tt.Find(tc.share)
		if !ok || !found || label.W <= 0 || value.H != total.H || share.X+share.W > tc.width ||
			before.Bounds != after.Bounds || !strings.Contains(after.Value, tc.name) {
			t.Errorf("%s width %g: plot %v -> %v, label %v, value %v, share %v, reading %q", tc.locale, tc.width, before.Bounds, after.Bounds, label, value, share, after.Value)
		}
	}
}

func TestPieChartMissingZeroAndVisibilityAreDistinct(t *testing.T) {
	var s chart.PieChartState
	data := pieData()
	data.Items[1].Value = math.NaN()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{Donut: true, ShowTotal: true})
	}, 500, 480)
	if !tt.HasText("比例未知") || tt.HasText("100.0%") {
		t.Fatal("unknown category became zero", tt.Texts())
	}
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if s.ItemVisible("b") || !tt.HasText("100.0%") {
		t.Fatal("native legend did not restore known composition", tt.Texts())
	}
	s.Inspect("z")
	tt.Frame()
	if !hasReadoutPair(tt, "Zero", "0") || !tt.HasText("0.0%") {
		t.Fatal("known zero lost", tt.Texts())
	}
	data.Items[0].Value = 0
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("总量为 0") || !slices.Contains(tt.Texts(), "0") || tt.HasText("0.0%") || tt.HasText("100.0%") {
		t.Fatal("zero denominator acquired a share", tt.Texts())
	}
	s.SetItemVisible("a", false)
	s.SetItemVisible("z", false)
	tt.Frame()
	if !tt.HasText("所有序列已隐藏") {
		t.Fatal("all-hidden state missing", tt.Texts())
	}
	if !slices.Contains(tt.Texts(), "缺测") || slices.Contains(tt.Texts(), "0") {
		t.Fatal("all-hidden donut center did not show a missing total", tt.Texts())
	}
}

func TestPieChartSubnormalValuesKeepDrawableShares(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Label: "A", Value: math.SmallestNonzeroFloat64}, {ID: "b", Label: "B", Value: math.SmallestNonzeroFloat64}}}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() { chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Tiny")}) }, 500, 480)
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Tiny")
	r := plot.Bounds
	outer := min(r.W, r.H)/2 - 8
	tt.ClickAt(ui.Point{X: r.X + r.W/2 - outer*.6, Y: r.Y + r.H/2 + outer*.3})
	if s.InspectedID() != "b" || !tt.HasText("50.0%") {
		t.Fatal("native pie reciprocal overflowed a subnormal total", s.InspectedID(), tt.Texts())
	}
}

func TestPieChartNativeReadingActivationAndHoleHit(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	loading := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	failure := ui.NewSignal("")
	selected := ui.NewSignal("")
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Composition"), Donut: true, Loading: loading.Get, Error: failure.Get, SelectedID: selected.Get, OnActivate: func(id string) { selected.Set(id) }}).Disabled(disabled)
	}, 500, 480)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		t.Fatal("native reading group absent")
	}
	r := plot.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if s.InspectedID() != "" || selected.Peek() != "" {
		t.Fatal("hole activated a category")
	}
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "a" || selected.Peek() != "" {
		t.Fatal("reading applied a filter")
	}
	loading.Set(true)
	failure.Set("Refresh failed")
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if s.InspectedID() != "b" || selected.Peek() != "" {
		t.Fatal("status insertion lost focus or pointer stole reading", s.InspectedID())
	}
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" {
		t.Fatal("activation lost original ID", selected)
	}
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Composition")
	r = plot.Bounds
	selected.Set("")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if selected.Peek() != "" || s.InspectedID() != "" {
		t.Fatal("click in hole reused keyboard category")
	}
	// Native SliceAt identifies the angular band; Sector.Contains excludes its gap.
	outer := min(r.W, r.H)/2 - 8
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 - outer*.85})
	if selected.Peek() != "" || s.InspectedID() != "" {
		t.Fatal("slice padding is an invisible hit target")
	}
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "z" {
		t.Fatal("zero category cannot be read")
	}
	tt.Key(0, ui.KeyEscape)
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "" {
		t.Fatal("disabled plot accepted keyboard input")
	}
}

func TestPieChartPointerUsesPaintedSectorRadius(t *testing.T) {
	for _, tc := range []struct {
		name  string
		donut bool
	}{{"solid", false}, {"donut", true}} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.PieChartState
			if err := s.Replace(pieData()); err != nil {
				t.Fatal(err)
			}
			var activations []string
			selected := ui.NewSignal("")
			tt := newReducedPlotTester(t, func() {
				chart.PieChart(&s, chart.PieChartOptions{
					Label: prop.Str("Composition"), HideLegend: true, Donut: tc.donut,
					SelectedID: selected.Get, OnActivate: func(id string) { activations = append(activations, id) },
				})
			}, 500, 480)
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
			if !ok {
				t.Fatal("missing native plot")
			}
			r := plot.Bounds
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			outer := min(r.W, r.H)/2 - 10
			alpha := func(radius float32) ui.Point {
				return ui.Point{X: cx + radius/math.Sqrt2, Y: cy - radius/math.Sqrt2}
			}
			beta := func(radius float32) ui.Point {
				return ui.Point{X: cx - radius/math.Sqrt2, Y: cy + radius/math.Sqrt2}
			}
			check := func(step, inspected string, want ...string) {
				t.Helper()
				if s.InspectedID() != inspected || !slices.Equal(activations, want) {
					t.Errorf("%s: inspection %q, activations %v, want %q and %v", step, s.InspectedID(), activations, inspected, want)
				}
			}

			tt.MoveTo(alpha(outer + 3))
			check("hover over unpainted rim", "")
			tt.ClickAt(alpha(outer + 3))
			check("click unpainted rim", "")
			tt.MoveTo(alpha(outer - 3))
			check("enter filled sector", "a")
			tt.MoveTo(alpha(outer + 3))
			check("hover over lifted rim", "a")
			tt.ClickAt(alpha(outer + 3))
			check("click lifted rim", "a", "a")
			tt.MoveTo(beta(outer + 3))
			check("move from highlight to unpainted neighbor", "", "a")
			tt.ClickAt(beta(outer + 3))
			check("click unpainted neighbor", "", "a")

			selected.Set("b")
			tt.Frame()
			tt.ClickAt(beta(outer + 3))
			check("click selected rim", "b", "a", "b")
			tt.Key(0, ui.KeyHome)
			check("keyboard takes over stationary pointer", "a", "a", "b")
			tt.ClickAt(beta(outer + 3))
			check("selected rim remains clickable under keyboard highlight", "b", "a", "b", "b")
			tt.MoveTo(ui.Point{X: cx, Y: r.Y - 1})
			check("exit plot", "", "a", "b", "b")
			tt.MoveTo(alpha(outer - 3))
			check("reenter plot", "a", "a", "b", "b")
			if tc.donut {
				tt.ClickAt(alpha(outer*.63 - 2))
				check("lift keeps inner hole", "", "a", "b", "b")
				tt.MoveTo(alpha(outer - 3))
				tt.ClickAt(ui.Point{X: cx, Y: cy - outer*.85})
				check("lift keeps gap between wedges", "", "a", "b", "b")
			}
		})
	}
}

func TestPieChartDescriptionRemainsVisible(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	const description = "Use the arrows to read a category."
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{
			Label: prop.Str("Composition"), Description: prop.Str(description), HideReadout: true,
		})
	}, 500, 480)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok || plot.Description != description {
		t.Fatalf("plot description = %q, want %q", plot.Description, description)
	}
	if _, ok := tt.Find(description); !ok {
		t.Fatalf("visible description missing: %v", tt.Texts())
	}
}

func TestPieChartMotionSettlesAndActivationMayReplaceSnapshot(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	builds, activated := 0, ""
	reduced := ui.NewSignal(false)
	tt := newPlotTester(t, func() {
		builds++
		theme.WithReducedMotion(reduced, func() {
			chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Composition"), HideLegend: true, OnActivate: func(id string) {
				activated = id
				if err := s.Replace(chart.PieChartSnapshot{}); err != nil {
					t.Fatal(err)
				}
			}})
		})
	}, 500, 480)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("finite entrance keeps rebuilding")
	}
	for n := range 2 {
		data := pieData()
		data.Items[0].Value = 20 + float64(n)*10
		if err := s.Replace(data); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(60 * time.Millisecond)
	}
	reduced.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if pending(tt) {
		t.Fatal("reduced transition did not settle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if activated != "a" || s.InspectedID() != "" {
		t.Fatal("activation cannot safely replace its snapshot", activated)
	}
}

func TestPieChartClickDuringMotionUsesLastPaintedAngles(t *testing.T) {
	var s chart.PieChartState
	data := pieData()
	data.Items[0].Color = style.RGB(231, 30, 47)
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	var activated string
	tt := newPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{
			Label: prop.Str("Composition"), HideLegend: true, Donut: true,
			OnActivate: func(id string) { activated = id },
		})
	}, 500, 480)
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		t.Fatal("missing native plot")
	}
	r := plot.Bounds
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := (min(r.W, r.H)/2 - 10) * .8
	angle := 53 * math.Pi / 180
	x, y := cx+radius*float32(math.Sin(angle)), cy-radius*float32(math.Cos(angle))
	tt.Press(ui.Point{X: x, Y: y}, 0)
	data.Items[0].Value = 1
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// Stop between refreshes, as the moving boundary is about to cross the pointer.
	tt.Advance(34 * time.Millisecond)
	pixel := tt.Image().RGBAAt(int(x), int(y))
	if pixel.R != 231 || pixel.G != 30 || pixel.B != 47 {
		t.Fatalf("fixture needs Alpha painted at release, got %v", pixel)
	}
	tt.Release(ui.Point{X: x, Y: y})
	if activated != "a" {
		t.Fatalf("while Alpha was still painted, release activated %q", activated)
	}
	tt.Advance(time.Second)
	tt.ClickAt(ui.Point{X: x, Y: y})
	if activated != "b" {
		t.Fatalf("settled sector activated %q, want b", activated)
	}
}

func TestPieChartKeyboardAndPointerActivateTheirOwnCategory(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	var activations []string
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{
			Label: prop.Str("Composition"), HideLegend: true, Donut: true,
			OnActivate: func(id string) { activations = append(activations, id) },
		})
	}, 500, 480)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		t.Fatal("missing native plot")
	}
	r := plot.Bounds
	outer := min(r.W, r.H)/2 - 8
	x, y := r.X+r.W/2+outer*.60, r.Y+r.H/2-outer*.60 // Alpha, clockwise from twelve.
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !slices.Equal(activations, []string{"a"}) {
		t.Fatalf("first sector click activated %v, want [a]", activations)
	}
	tt.Key(0, ui.KeyEnd)
	if got := s.InspectedID(); got != "z" {
		t.Fatalf("End inspected %q, want z", got)
	}
	tt.Key(0, ui.KeySpace)
	if !slices.Equal(activations, []string{"a"}) || s.InspectedID() != "z" {
		t.Errorf("Space changed inspection or activated: inspection %q, activations %v", s.InspectedID(), activations)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if got := activations[len(activations)-1]; got != "z" || s.InspectedID() != "z" {
		t.Errorf("Enter used the stationary pointer: inspection %q, activated %q, want z", s.InspectedID(), got)
	}
	count := len(activations)
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !slices.Equal(activations[count:], []string{"a"}) || s.InspectedID() != "a" {
		t.Errorf("fresh pointer click did not retake inspection: inspection %q, new activations %v", s.InspectedID(), activations[count:])
	}
	tt.Key(0, ui.KeyEnd)
	tt.MoveTo(ui.Point{X: x, Y: r.Y - 1})
	if s.InspectedID() != "z" {
		t.Fatalf("leaving the plot cleared keyboard inspection: %q", s.InspectedID())
	}
	tt.MoveTo(ui.Point{X: x, Y: y})
	if s.InspectedID() != "a" {
		t.Errorf("reentering at the same point did not restore hover inspection: %q", s.InspectedID())
	}
}

func TestPieChartReplacingStateAtTheSameKey(t *testing.T) {
	var first, second, empty chart.PieChartState
	if err := first.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	if err := second.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "new", Label: "New category", Value: 1}}}); err != nil {
		t.Fatal(err)
	}
	state := &first
	owner := ui.NewSignal(state)
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(owner.Get, func(s *chart.PieChartState) {
			chart.PieChart(s, chart.PieChartOptions{Label: prop.Str("Composition"), HideLegend: true})
		})
	}, 500, 480)
	state = &second
	owner.Set(state)
	tt.Frame()
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		t.Fatal("missing replacement plot")
	}
	r := plot.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + r.H/2 + 40})
	if state.InspectedID() != "new" || !tt.HasText("100.0%") {
		t.Fatal("replacement geometry does not match replacement snapshot", state.InspectedID(), tt.Texts())
	}
	state = &empty
	owner.Set(state)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Composition"); ok {
		t.Fatal("empty snapshot retained a native plot")
	}
	state = &second
	owner.Set(state)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("100.0%") || second.InspectedID() != "new" {
		t.Fatal("remount discarded the caller-retained inspection", tt.Texts())
	}
}

func TestPieChartSumLimitRegardlessOfItemOrder(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		var s chart.PieChartState
		if err := s.Replace(pieData()); err != nil {
			t.Fatal(err)
		}
		s.Inspect("a")
		items := []chart.PieChartItem{{ID: "tiny", Value: 1}, {ID: "limit", Value: math.MaxFloat64 / 8}}
		if reverse {
			slices.Reverse(items)
		}
		if err := s.Replace(chart.PieChartSnapshot{Items: items}); err == nil || s.InspectedID() != "a" {
			t.Errorf("reverse=%t: above-limit sum did not preserve accepted snapshot, error %v, inspected %q", reverse, err, s.InspectedID())
		}
		items[0].Value = math.MaxFloat64/8 - math.Nextafter(math.MaxFloat64/8, 0)
		items[1].Value = math.Nextafter(math.MaxFloat64/8, 0)
		if reverse {
			slices.Reverse(items)
		}
		if err := s.Replace(chart.PieChartSnapshot{Items: items}); err != nil {
			t.Errorf("reverse=%t: exact limit rejected: %v", reverse, err)
		}
	}
}

func TestPieChartVisibilitySnapsAnActiveValueTransition(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(pieData()); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{HideLegend: true, HideReadout: true})
	}, 500, 480)
	tt.Advance(time.Second)
	data := pieData()
	data.Items[0].Value = 30
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !pending(tt) {
		t.Fatal("value change did not animate")
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame() // Sample at the same fake-clock instant as the replacement.
	interrupted := tt.Image().Pix
	data.Items[0].Value = 40
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !bytes.Equal(interrupted, tt.Image().Pix) {
		t.Fatal("replacement jumped away from the currently painted angles")
	}
	// Zero has no path, but a change in visibility must still snap the plot.
	s.SetItemVisible("z", false)
	tt.Frame()
	if pending(tt) {
		t.Fatal("visibility change restarted a transition instead of snapping")
	}
}

func TestPieChartPathsFollowPlotBoundsAndDonutHole(t *testing.T) {
	var s chart.PieChartState
	ink := style.RGB(231, 30, 47)
	if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "a", Value: 1, Color: ink}}}); err != nil {
		t.Fatal(err)
	}
	loading := ui.NewSignal(false)
	donut := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(donut.Get, func(round bool) {
			chart.PieChart(&s, chart.PieChartOptions{Label: prop.Str("Composition"), HideLegend: true, Loading: loading.Get, Donut: round})
		})
	}, 400, 480)
	for _, step := range []struct {
		width          int
		loading, donut bool
	}{{400, false, false}, {580, true, false}, {580, true, true}, {580, true, false}} {
		loading.Set(step.loading)
		donut.Set(step.donut)
		tt.Resize(float32(step.width), float32(480))
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
		if !ok {
			t.Fatal("missing native plot")
		}
		r := plot.Bounds
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		outer := min(r.W, r.H)/2 - 8
		img := tt.Image()
		isInk := func(x float32) bool {
			pixel := img.RGBAAt(int(x), int(cy))
			return pixel.R == 231 && pixel.G == 30 && pixel.B == 47
		}
		if !isInk(cx+outer*.8) || isInk(cx+outer*.2) == step.donut {
			t.Errorf("width=%d loading=%t donut=%t: stale painted sector at %v", step.width, step.loading, step.donut, r)
		}
	}
}

func TestPieChartDonutCenterFollowsSelectionAndInspection(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{
		{ID: "sol", Label: "Sol", Value: 42},
		{ID: "orion", Label: "Orion", Value: 28},
		{ID: "terra", Label: "Terra", Value: 18},
		{ID: "luna", Label: "Luna", Value: 12},
	}}); err != nil {
		t.Fatal(err)
	}
	selected := ui.NewSignal("")
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{
			Label:       prop.Str("Model share"),
			Unit:        prop.Str("kToken"),
			Donut:       true,
			ShowTotal:   true,
			CenterLabel: prop.Str("Visible total"),
			SelectedID:  selected.Get,
			OnActivate: func(id string) {
				if selected.Peek() == id {
					selected.Set("")
				} else {
					selected.Set(id)
				}
			},
		})
	}, 520, 480)
	tt.SetLocale("en")

	// Default state: center shows visible total.
	if !tt.HasText("Visible total") || !tt.HasText("100") {
		t.Fatalf("default donut center missing total: %v", tt.Texts())
	}

	// Host selection without active inspection updates center, readout strip, and accessible value.
	selected.Set("sol")
	tt.Frame()
	if tt.HasText("Visible total") || !tt.HasText("42") || !tt.HasText("kToken · 42.0%") {
		t.Fatalf("selected donut center did not switch to Sol: %v", tt.Texts())
	}
	if !hasReadoutPair(tt, "Sol", "42 kToken") {
		t.Fatalf("readout strip did not stay aligned with selection: %v", tt.Texts())
	}
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Model share")
	if !ok || !strings.Contains(plot.Value, "Sol") || !strings.Contains(plot.Value, "42 kToken") || !strings.Contains(plot.Value, "42.0%") {
		t.Fatalf("accessible reading did not match selected category: %+v", plot)
	}

	// Inspecting another category temporarily takes precedence over SelectedID.
	s.Inspect("orion")
	tt.Frame()
	if !tt.HasText("28") || !tt.HasText("kToken · 28.0%") {
		t.Fatalf("inspected category did not override selected center: %v", tt.Texts())
	}
	s.SetItemVisible("terra", false)
	tt.Frame()
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Model share")
	if !tt.HasText("34.1% of visible total") || !hasReadoutPair(tt, "Orion", "28 kToken") ||
		!strings.Contains(plot.Value, "34.1%") || !strings.Contains(plot.Value, "Visible total 82 kToken") {
		t.Fatalf("filtered share lost its denominator: %v, %q", tt.Texts(), plot.Value)
	}
	s.SetItemVisible("terra", true)
	tt.Frame()
	if tt.HasText("of visible total") || !tt.HasText("28.0%") {
		t.Fatalf("restoring the category left a filtered share: %v", tt.Texts())
	}
	// Clearing inspection falls back to the active SelectedID.
	s.Inspect("")
	tt.Frame()
	if !tt.HasText("42") || !tt.HasText("kToken · 42.0%") {
		t.Fatalf("clearing inspection did not restore selected center: %v", tt.Texts())
	}

	// Hiding the selected category via legend restores visible total of remaining categories (58).
	s.SetItemVisible("sol", false)
	tt.Frame()
	if !tt.HasText("Visible total") || !tt.HasText("58") {
		t.Fatalf("hiding selected category did not restore visible total: %v", tt.Texts())
	}

	// Restoring visibility brings back the selected category; clearing selection restores total (100).
	s.SetItemVisible("sol", true)
	tt.Frame()
	if !tt.HasText("kToken · 42.0%") {
		t.Fatalf("restoring selected category did not restore center reading: %v", tt.Texts())
	}
	selected.Set("")
	tt.Frame()
	if !tt.HasText("Visible total") || !tt.HasText("100") {
		t.Fatalf("deselecting did not restore visible total: %v", tt.Texts())
	}

	// Hiding every category shows missing total cleanly; empty snapshot clears cleanly.
	for _, id := range []string{"sol", "orion", "terra", "luna"} {
		s.SetItemVisible(id, false)
	}
	tt.Frame()
	if !tt.HasText("Visible total") || !tt.HasText("Missing") {
		t.Fatalf("all-hidden donut center did not show missing total: %v", tt.Texts())
	}
	if err := s.Replace(chart.PieChartSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Model share"); ok {
		t.Fatal("empty pie snapshot should not render a plot")
	}
}

func pieBenchmarkState(b *testing.B) *chart.PieChartState {
	b.Helper()
	s := new(chart.PieChartState)
	data := chart.PieChartSnapshot{}
	for i, name := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
		data.Items = append(data.Items, chart.PieChartItem{ID: name, Label: name, Value: float64(i + 1)})
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	return s
}

func BenchmarkPieChartEightCategories(b *testing.B) {
	s := pieBenchmarkState(b)
	tt := newReducedPlotTester(b, func() {
		chart.PieChart(s, chart.PieChartOptions{Donut: true, ShowTotal: true})
	}, 640, 480)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func BenchmarkPieChartEightCategoriesPointer(b *testing.B) {
	s := pieBenchmarkState(b)
	tt := newReducedPlotTester(b, func() {
		chart.PieChart(s, chart.PieChartOptions{Label: prop.Str("Composition"), Donut: true, ShowTotal: true})
	}, 640, 480)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		b.Fatal("missing native plot")
	}
	r := plot.Bounds
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	// All samples stay inside the plot so both blank positions exercise picking.
	for _, sample := range []struct {
		name, id string
		x, y     float32
	}{
		{"Wedge", "A", cx + 9, cy - 95},
		{"Hole", "", cx, cy},
		{"Outside", "", cx + 130, cy - 80},
	} {
		b.Run(sample.name, func(b *testing.B) {
			tt.MoveTo(ui.Point{X: sample.x, Y: sample.y})
			if s.InspectedID() != sample.id {
				b.Fatalf("unexpected inspection at probe point: %q", s.InspectedID())
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				tt.MoveTo(ui.Point{X: sample.x + float32((i+1)%2), Y: sample.y})
			}
		})
	}
}
