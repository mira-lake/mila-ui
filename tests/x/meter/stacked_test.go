package meter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

func TestStackedReadingKeepsScaleAndUpdatesInPlace(t *testing.T) {
	unknown := ui.NewSignal(false)
	meta := ui.NewSignal("6h")
	ref := 42.0
	h := testkit.New(t, func() {
		tokens := theme.TokensOf()
		for _, label := range []string{"Storage", "Archive across all regions"} {
			meter.ReadingRow(0, 100, meter.ReadingRowOptions{
				Stacked: true, Label: prop.Str(label), Meta: meta.Get, MetaTooltip: prop.Str("At midnight"),
				Status:     func() { ui.Show(unknown.Get, func() { ui.Text("Paused") }) },
				ValueLabel: prop.Str("Left"), ValueWidth: 120, ValueText: prop.Str("100%"),
				ValueColor:  func() s.Color { return tokens.Get().Accent.Teal.Text },
				UnknownText: prop.Str("N/A"),
				Bar: meter.CapacityBarOptions{Unknown: unknown.Get, Size: meter.CapacityBarCompact,
					Reference: func() *float64 { return &ref }, Text: prop.Str("Elapsed 42%")},
			})
		}
	}, testkit.WithSize(520, 280))
	for _, width := range []float32{520, 330, 640} {
		h.Resize(width, 280)
		h.SettleFrames(3)
		first := h.MustAccessByRole(ui.RoleMeter, "Storage · 0.0% · Elapsed 42%")
		last := h.MustAccessByRole(ui.RoleMeter, "Archive across all regions · 0.0% · Elapsed 42%")
		if first.Now != 0 || first.Bounds.W < width/2 || first.Bounds.W != last.Bounds.W || first.Bounds.X != last.Bounds.X {
			t.Fatalf("misaligned rails: %v, %v", first.Bounds, last.Bounds)
		}
		heading, time, value := h.MustFind("Storage"), h.MustFind("6h"), h.MustFind("Left 100%")
		if heading.Y+heading.H > first.Bounds.Y || time.X+time.W > value.X || value.X+value.W > width {
			t.Fatalf("heading and time must share the space above the rail: %v %v %v", heading, time, value)
		}
	}
	meta.Set("5h")
	unknown.Set(true)
	h.SettleFrames(3)
	if !h.HasExactText("Left N/A") || !h.HasExactText("Paused") || !h.HasExactText("5h") || h.HasExactText("Left 100%") {
		t.Fatal(h.Texts())
	}
	for _, node := range h.Access().Nodes {
		if node.Role == ui.RoleMeter {
			t.Fatal("missing observation reported as measured zero")
		}
	}
	unknown.Set(false)
	h.SettleFrames(3)
	if !h.HasExactText("Left 100%") || h.HasExactText("Paused") {
		t.Fatal("missing state survived a new observation")
	}
	h.AssertZeroIdleRepaints(100)
}

func TestCapacityLegendTracksItsLabels(t *testing.T) {
	fill, tick := ui.NewSignal("Used"), ui.NewSignal("Elapsed")
	h := testkit.New(t, func() {
		meter.CapacityLegend(meter.CapacityLegendOptions{Fill: fill.Get, Reference: tick.Get})
	}, testkit.WithSize(300, 120))
	used, elapsed := h.MustFind("Used"), h.MustFind("Elapsed")
	if used.Y != elapsed.Y || used.X+used.W >= elapsed.X {
		t.Fatal("legend labels do not fit", used, elapsed)
	}
	fill.Set("")
	tick.Set("Target")
	h.SettleFrames(4)
	if h.MustFind("Target").X >= elapsed.X || h.HasExactText("Elapsed") {
		t.Fatal("hiding a legend item left a gap")
	}
	h.AssertZeroIdleRepaints(100)
}

func checkReadingTip(t *testing.T, h *testkit.Harness, used float64, label string) {
	t.Helper()
	h.SettleFrames(2)
	n := h.MustAccessByRole(ui.RoleMeter, label)
	if n.Now != used || n.Max != 100 {
		t.Errorf("unexpected native reading %v/%v", n.Now, n.Max)
	}
	h.MoveTo(ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2})
	h.Advance(time.Second)
	// The meter and the tooltip have separate nodes. Checking the
	// accessible meter alone misses a stale tooltip after an update.
	if _, ok := h.AccessByRole(ui.RoleText, label); !ok {
		t.Errorf("hover over %q shows %v", label, h.Texts())
	}
}

func TestStackedReadingKeepsOneBarDescription(t *testing.T) {
	used, note := ui.NewSignal(32.0), ui.NewSignal("Elapsed 42%")
	h := testkit.New(t, func() {
		meter.ReadingRow(used, 100, meter.ReadingRowOptions{
			Stacked: true, Label: prop.Str("Weekly"), ValueText: prop.Str("available"),
			Bar: meter.CapacityBarOptions{Text: note.Get},
		})
	}, testkit.WithSize(460, 160))
	checkReadingTip(t, h, 32, "Weekly · 32.0% · Elapsed 42%")
	used.Set(47)
	checkReadingTip(t, h, 47, "Weekly · 47.0% · Elapsed 42%")
	note.Set("")
	checkReadingTip(t, h, 47, "Weekly · 47.0% · available")
}

func TestReadingBarUsesHostValueOnlyOnce(t *testing.T) {
	note := ui.NewSignal("Used 32% · Elapsed 42%")
	h := testkit.New(t, func() {
		meter.ReadingRow(32, 100, meter.ReadingRowOptions{
			Stacked: true, Label: prop.Str("Weekly"), ValueText: prop.Str("68% left"),
			Bar: meter.CapacityBarOptions{Text: note.Get, TextIncludesValue: true},
		})
	}, testkit.WithSize(460, 160))
	checkReadingTip(t, h, 32, "Weekly · Used 32% · Elapsed 42%")
	note.Set("Used 32% · Elapsed 43%")
	checkReadingTip(t, h, 32, "Weekly · Used 32% · Elapsed 43%")
	note.Set("")
	checkReadingTip(t, h, 32, "Weekly · 32.0%")
}

func TestStackedReadingProtectsTimeAndDefaultValueWidth(t *testing.T) {
	h := testkit.New(t, func() {
		meter.ReadingRow(53.5, 100, meter.ReadingRowOptions{
			Stacked: true, Label: prop.Str("Archive across all regions"), Meta: prop.Str("14d 9h left"),
			ValueLabel: prop.Str("Left"), ValueText: prop.Str("46.5%"),
			Bar: meter.CapacityBarOptions{Size: meter.CapacityBarCompact},
		})
	}, testkit.WithSize(680, 200))
	wide := h.MustFind("14d 9h left")
	h.Resize(330, 200)
	h.SettleFrames(3)
	narrow, value := h.MustFind("14d 9h left"), h.MustFind("Left 46.5%")
	if narrow.W < wide.W || narrow.X+narrow.W > value.X || value.W < 120 {
		t.Errorf("lost time or value before heading could wrap: %v -> %v, value %v", wide, narrow, value)
	}
}

func TestReadingValueInkFallsBackToPrimary(t *testing.T) {
	color := ui.NewSignal(s.Transparent)
	var primary, accent s.Color
	h := testkit.New(t, func() {
		tok := theme.TokensOf().Peek()
		primary, accent = tok.Text.Primary, tok.Accent.Blue.Text
		ui.Column().Style(s.Width(s.Fill), s.TextColor(tok.Text.Secondary)).Children(func() {
			for i, value := range []string{"88 GB", "88%"} {
				meter.ReadingRow(88, 100, meter.ReadingRowOptions{
					Stacked: i == 1, Label: prop.Str("Usage"), ValueText: prop.Str(value), ValueColor: color.Get,
				})
			}
		})
	}, testkit.WithSize(480, 210))
	for _, ink := range []s.Color{s.Transparent, {}, accent} {
		color.Set(ink)
		h.SettleFrames(3)
		want := primary
		if ink == accent {
			want = accent
		}
		for _, value := range []string{"88 GB", "88%"} {
			if !h.AreaHasColor(h.MustFind(value), want, 5) {
				t.Errorf("%q with %v lost its ink", value, ink)
			}
		}
	}
}
