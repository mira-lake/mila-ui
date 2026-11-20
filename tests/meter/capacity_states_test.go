package meter_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextCapacityTrackKnownZeroOverageAndUnknown(t *testing.T) {
	skin := theme.Theme(false)
	for _, tc := range []struct {
		name         string
		used, window float64
		known        bool
		want         ui.Color
		notice       string
	}{
		{"zero", 0, 100, true, skin.Border, ""},
		{"normal", 60, 100, true, skin.Success, ""},
		{"warning", 80, 100, true, skin.Warning, ""},
		{"full", 100, 100, true, skin.Danger, ""},
		{"over", 110, 100, true, skin.Danger, "已超过窗口；填充在窗口边界饱和。"},
		{"missing", 67, 100, false, skin.Border, "占用比例未知"},
		{"invalid", math.NaN(), 100, true, skin.Border, "占用比例未知"},
		{"invalid range", 67, 0, true, skin.Border, "占用比例未知"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: tc.known, Amount: tc.used}, Window: meter.ContextAmount{Known: true, Amount: tc.window}}
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(skin); meter.ContextCapacityTrack(c, v) }, 100, 80)
			tt.Move(99, 79)
			tt.Advance(time.Second)
			img := tt.Image()
			r, g, b, _ := img.At(50, 4).RGBA()
			if uint8(r>>8) != tc.want.R || uint8(g>>8) != tc.want.G || uint8(b>>8) != tc.want.B {
				t.Fatalf("rail color = (%d,%d,%d), want (%d,%d,%d)", r>>8, g>>8, b>>8, tc.want.R, tc.want.G, tc.want.B)
			}
			if tc.notice != "" && !tt.HasText(tc.notice) {
				t.Fatalf("missing specific notice: %v", tt.Texts())
			}
			if tt.HasText("容量比例未知或超出窗口") {
				t.Fatal("known overage and unavailable data were conflated")
			}
		})
	}
	v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: true, Amount: 50}, Window: meter.ContextAmount{Known: true, Amount: 100}, CategoriesComparable: true, Categories: []meter.ContextCategory{{ID: "bad", Value: meter.ContextAmount{Known: true, Amount: 101}}}}
	tt := ui.NewTester(func(c *ui.Context) { meter.ContextCapacityTrack(c, v) }, 300, 80)
	if !tt.HasText("分类组成不可用") {
		t.Fatal("invalid comparable composition silently clamped")
	}
}

func TestContextCapacityPopupLocaleTruthToneAndUpdates(t *testing.T) {
	v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: true, Amount: 95, Text: "95.0"}, Window: meter.ContextAmount{Known: true, Amount: 100, Text: "100"}, Remaining: meter.ContextAmount{Known: true, Amount: 5, Text: "5.0"}}
	s := meter.NewContextCapacityState(v)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(12).Children(func() { meter.ContextCapacity(c, s, nil) })
	}, 390, 500)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 95.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	for _, label := range []string{"Context", "95.0 / 100", "Details"} {
		if !tt.HasText(label) {
			t.Fatalf("library chrome failed to localize %q in %v", label, tt.Texts())
		}
	}
	if tt.HasText("View full context") {
		t.Fatal("nil Read callback should not render a disabled View full context button")
	}
	value, ok := tt.Find("95.0%")
	if !ok {
		t.Fatal("hero occupancy percentage missing")
	}
	found := false
	img := tt.Image()
	ink := theme.Theme(false).Danger
	for y := int(value.Y); y < int(value.Y+value.H); y++ {
		for x := int(value.X); x < int(value.X+value.W); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			found = found || uint8(r>>8) == ink.R && uint8(g>>8) == ink.G && uint8(b>>8) == ink.B
		}
	}
	if !found {
		t.Fatal("hero occupancy percentage lost shared Danger tone")
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Remaining") || !tt.HasText("5.0") {
		t.Fatalf("expanded details missing localized Remaining row: %v", tt.Texts())
	}
	for _, used := range []float64{110, 0} {
		next := s.Snapshot()
		next.Used.Amount = used
		next.Used.Text = fmt.Sprintf("%.1f", used)
		next.Remaining.Amount = max(0, 100-used)
		next.Remaining.Text = fmt.Sprintf("%.1f", next.Remaining.Amount)
		if !s.Update(next.Ref, next) {
			t.Fatal("host update rejected")
		}
		tt.Frame()
		if !tt.HasText(next.Used.Text+" / 100") || !s.Open() {
			t.Fatalf("update lost actual overage/zero or closed popup: %v", tt.Texts())
		}
		if used > 100 && !tt.HasText("Over limit") {
			t.Fatalf("overflow missing Over limit badge: %v", tt.Texts())
		}
	}
	next := s.Snapshot()
	next.Used.Known = false
	next.Remaining.Known = false
	s.Update(next.Ref, next)
	tt.Frame()
	if !tt.HasText("—") || !tt.HasText("Occupancy unavailable") || tt.HasText("0.0 / 100") {
		t.Fatalf("unknown presented as zero: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open() {
		t.Fatal("Escape did not dismiss updated popup")
	}
}

func TestContextCapacityCompositionKeepsSmallAmountsAndSharedColors(t *testing.T) {
	v := meter.ContextSnapshot{Window: meter.ContextAmount{Known: true, Amount: 100}, CategoriesComparable: true, Categories: []meter.ContextCategory{
		{ID: "tiny", Value: meter.ContextAmount{Known: true, Amount: .4}},
		{ID: "main", Value: meter.ContextAmount{Known: true, Amount: 40}},
	}}

	for _, width := range []int{306, 1000} {
		for _, scale := range []float32{1, 1.25, 2} {
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(false)); meter.ContextCapacityTrack(c, v) }, width, 100)
			tt.SetScale(scale)
			img := tt.Image()
			y := int(4 * scale)
			for _, tc := range []struct {
				x     int
				color ui.Color
			}{{int(float32(width) * .1 * scale), meter.UsageColor(1)}, {int(float32(width) * .8 * scale), theme.Theme(false).Border}} {
				r, g, b, _ := img.At(tc.x, y).RGBA()
				if uint8(r>>8) != tc.color.R || uint8(g>>8) != tc.color.G || uint8(b>>8) != tc.color.B {
					t.Fatal("category stretched or assigned a different palette")
				}
			}
			// A0.4% category occupies1.22DIP at the real popup width; it must
			// survive without adding a fabricated minimum span or a hard gutter.
			r, g, b, _ := img.At(0, y).RGBA()
			distance := func(c ui.Color) float64 {
				return math.Abs(float64(int(r>>8)-int(c.R))) + math.Abs(float64(int(g>>8)-int(c.G))) + math.Abs(float64(int(b>>8)-int(c.B)))
			}
			if distance(meter.UsageColor(0)) >= distance(theme.Theme(false).Border) {
				t.Fatalf("tiny category erased at width%d scale%g", width, scale)
			}
		}
	}
}

func TestContextCapacityDefaultAmountsPreserveFractions(t *testing.T) {
	v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: true, Amount: .2}, Window: meter.ContextAmount{Known: true, Amount: 1}, Remaining: meter.ContextAmount{Known: true, Amount: .8}, CategoriesComparable: true, Categories: []meter.ContextCategory{{ID: "trace", Name: "Trace", Value: meter.ContextAmount{Known: true, Amount: .2}}}}
	state := meter.NewContextCapacityState(v)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).Children(func() { meter.ContextCapacity(c, state, nil) })
	}, 390, 600)
	tt.SetLocale("en")
	if err := tt.Click("Context capacity 20.0%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("0.2 / 1") {
		t.Fatalf("unformatted fractions were lost: %v", tt.Texts())
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Trace") || !tt.HasText("0.2") || !tt.HasText("0.8") {
		t.Fatalf("unformatted category/remaining fraction was rounded to zero: %v", tt.Texts())
	}
	next := state.Snapshot()
	next.Used.Text = "≈0.20"
	state.Update(next.Ref, next)
	tt.Frame()
	if !tt.HasText("≈0.20 / 1") {
		t.Fatalf("host amount formatting was not preserved: %v", tt.Texts())
	}
}
