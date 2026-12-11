package meter_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCapacityBarWithoutLabel(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
		unknown          bool
		role             ui.AccessRole
	}{
		{name: "known", want: "42.0%", role: ui.RoleMeter},
		{name: "unknown", unknown: true, want: "—", role: ui.RoleGroup},
		{name: "with text", text: "used", want: "42.0% · used", role: ui.RoleMeter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				meter.CapacityBar(meter.CapacityBarOptions{
					Value: 42, Capacity: 100, Unknown: tc.unknown, Text: tc.text,
				})
			}, testkit.WithSize(160, 60), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			got, ok := tt.AccessByRole(tc.role, "")
			if !ok || got.Name != tc.want {
				t.Fatalf("capacity bar name = %q (found %t), want %q", got.Name, ok, tc.want)
			}
		})
	}
}

func TestCapacityBarCoordinatesAndTruth(t *testing.T) {
	for _, width := range []int{32, 100, 237} {
		for _, v := range []float64{0, 30, 95.8, 100, 112} {
			val := ui.NewSignal(v)
			ref := ui.NewSignal(30.0)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					meter.CapacityBar(meter.CapacityBarOptions{
						ValueFunc: val.Get,
						Capacity:  100,
						ReferenceFunc: func() *float64 {
							r := ref.Get()
							return &r
						},
						Label: "Quota",
						Text:  "remaining",
					})
				})
			}, testkit.WithSize(float32(width), 200), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.MoveTo(ui.Point{X: 0, Y: 180})
			tt.Advance(time.Second)
			img := tt.Image()
			accent := theme.Theme(false).Accent
			for _, x := range []int{width / 5, width * 4 / 5} {
				r, g, b, _ := img.At(x, 7).RGBA()
				filled := uint8(r>>8) == accent.R && uint8(g>>8) == accent.G && uint8(b>>8) == accent.B
				if filled != (float64(x)+.5 < float64(width)*math.Min(1, v/100)) {
					t.Fatalf("width %d value %g: wrong fill at %d", width, v, x)
				}
			}
			filledCols := func() int {
				im := tt.Image()
				n := 0
				for x := 0; x < width; x++ {
					r, g, b, _ := im.At(x, 7).RGBA()
					if uint8(r>>8) == accent.R && uint8(g>>8) == accent.G && uint8(b>>8) == accent.B {
						n++
					}
				}
				return n
			}
			val.Set(10)
			tt.Frame()
			before := tt.Stats()
			tt.Advance(50 * time.Millisecond)
			curCols := filledCols()
			after := tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured {
				t.Fatalf("paint motion rebuilt/measured: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
			}
			val.Set(80)
			tt.Frame()
			// One 16ms frame into a 220ms retarget advances smoothly from the current
			// pose without jumping to either the old (10%) or new (80%) endpoint.
			retargetCols := filledCols()
			maxStep := max(3, int(math.Ceil(float64(width)*0.15)))
			if diff := retargetCols - curCols; diff < -maxStep || diff > maxStep {
				t.Fatalf("width %d value %g: retarget jumped from %d to %d filled cols (max 1-frame step %d)", width, v, curCols, retargetCols, maxStep)
			}
			before = tt.Stats()
			tt.Advance(time.Second)
			after = tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured {
				t.Fatalf("retargeted paint motion rebuilt/measured: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
			}

			idle := tt.Stats()
			tt.Advance(time.Second)
			if s2 := tt.Stats(); s2.Made != idle.Made || s2.Painted != idle.Painted || hasPendingWork(tt) {
				t.Fatal("idle rebuild or paint loop")
			}
			for _, edge := range []float64{0, 100} {
				ref.Set(edge)
				tt.Frame()
				im := tt.Image()
				x := 0
				if edge == 100 {
					x = width - 1
				}
				r, g, b, _ := im.At(x, 2).RGBA()
				ink := theme.Theme(false).Text
				if uint8(r>>8) != ink.R || uint8(g>>8) != ink.G || uint8(b>>8) != ink.B {
					t.Fatal("reference missing at boundary")
				}
			}
		}
	}
}

func TestReadingRowsAlignmentUnknownAndOverage(t *testing.T) {
	for _, width := range []int{220, 460} {
		val := ui.NewSignal(112.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(float32(width))).Children(func() {
				meter.ReadingRow(meter.ReadingRowOptions{
					Label:     "较长的中文名称 Archive",
					ValueText: "112 / 100 GB",
					Bar:       meter.CapacityBarOptions{Capacity: 100, ValueFunc: val.Get},
				})
				meter.ReadingRow(meter.ReadingRowOptions{
					Label:     "Zero",
					ValueText: "0% remaining",
					Bar:       meter.CapacityBarOptions{Capacity: 100},
				})
			})
		}, testkit.WithSize(500, 160), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		a, _ := tt.Find("112 / 100 GB")
		b, _ := tt.Find("0% remaining")
		if a.X+a.W != b.X+b.W || a.X+a.W > float32(width) {
			t.Fatal("tail columns not aligned")
		}
		label, _ := tt.Find("较长的中文名称 Archive")
		zeroLabel, _ := tt.Find("Zero")
		if label.H != zeroLabel.H || label.Y != a.Y || zeroLabel.Y != b.Y {
			t.Fatal("long label changed single-line height or reading alignment")
		}
		overage, ok := tt.AccessByRole(ui.RoleMeter, "较长的中文名称 Archive · 112.0% · 112 / 100 GB")
		if !ok {
			t.Fatal("overage truth lost")
		}
		zero, ok := tt.AccessByRole(ui.RoleMeter, "Zero · 0.0% · 0% remaining")
		if !ok || overage.Bounds.Y-label.Y != zero.Bounds.Y-zeroLabel.Y {
			t.Fatal("long label moved the bar away from the reading line")
		}
		for _, value := range []float64{math.NaN(), math.Inf(1), -1} {
			val.Set(value)
			tt.Frame()
			if tt.HasText("112 / 100 GB") || !tt.HasText("—") {
				t.Fatal("invalid reading pretended known")
			}
		}
	}
}

func TestReadingRowKeepsRailAtConstrainedWidth(t *testing.T) {
	for _, tc := range []struct {
		width float32
		size  meter.CapacityBarSize
	}{{208, meter.CapacityBarDefault}, {96, meter.CapacityBarCompact}} {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(tc.width)).Children(func() {
				meter.ReadingRow(meter.ReadingRowOptions{
					Label:     "Storage",
					ValueText: "62 / 100 GB",
					Bar:       meter.CapacityBarOptions{Value: 62, Capacity: 100, Size: tc.size},
				})
			})
		}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		rail, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 62.0% · 62 / 100 GB")
		label, _ := tt.Find("Storage")
		value, _ := tt.Find("62 / 100 GB")
		if !ok || rail.Bounds.W < 4 || label.X+label.W > rail.Bounds.X ||
			rail.Bounds.X+rail.Bounds.W > value.X || value.X+value.W > tc.width+.5 {
			t.Fatalf("width %v lost the three reading regions: label=%+v rail=%+v value=%+v", tc.width, label, rail.Bounds, value)
		}
	}
}

func TestCapacityBarReducedMotionAndInvalidReference(t *testing.T) {
	val := ui.NewSignal(20.0)
	ref := ui.NewSignal(math.NaN())
	h := testkit.New(t, func() {
		meter.CapacityBar(meter.CapacityBarOptions{
			ValueFunc: val.Get,
			Capacity:  100,
			ReferenceFunc: func() *float64 {
				r := ref.Get()
				return &r
			},
			Label: "Storage",
		})
	}, testkit.WithSize(100, 40), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.SetZoom(1.25)
	tt.MoveTo(ui.Point{X: 99, Y: 39})
	val.Set(80)
	tt.Frame()
	before := tt.Stats()
	tt.Advance(time.Second)
	if after := tt.Stats(); after.Made != before.Made || after.Painted != before.Painted || hasPendingWork(tt) {
		t.Fatal("reduced motion scheduled work")
	}
	// Invalid reference cannot appear at zero; the top lane stays unpainted.
	ink := theme.Theme(false).Text
	for _, bad := range []float64{math.NaN(), math.Inf(1), -1, 101} {
		ref.Set(bad)
		tt.Frame()
		r, g, b, _ := tt.Image().At(0, 2).RGBA()
		if uint8(r>>8) == ink.R && uint8(g>>8) == ink.G && uint8(b>>8) == ink.B {
			t.Fatal("invalid reference invented a zero mark")
		}
	}
}

func TestReadingRowQualifiedValueAlignment(t *testing.T) {
	for _, width := range []int{220, 460} {
		for _, qualifiers := range [][2]string{{"Left", "Free"}, {"剩余", "可用"}} {
			mainUnknown := ui.NewSignal(false)
			weeklyVal := ui.NewSignal(95.8)
			weeklyText := ui.NewSignal("4.2%")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(float32(width))).Children(func() {
					meter.ReadingRow(meter.ReadingRowOptions{
						Label:      "Primary",
						ValueLabel: qualifiers[0],
						ValueText:  "61%",
						Bar:        meter.CapacityBarOptions{Value: 39, Capacity: 100, UnknownFunc: mainUnknown.Get},
					})
					meter.ReadingRow(meter.ReadingRowOptions{
						Label:         "Weekly",
						ValueLabel:    qualifiers[1],
						ValueTextFunc: weeklyText.Get,
						Bar:           meter.CapacityBarOptions{ValueFunc: weeklyVal.Get, Capacity: 100},
					})
				})
			}, testkit.WithSize(500, 120), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			qa, _ := tt.Find(qualifiers[0])
			qb, _ := tt.Find(qualifiers[1])
			a, _ := tt.Find("61%")
			b, _ := tt.Find("4.2%")
			if qa.X != qb.X || a.X+a.W != b.X+b.W || a.X+a.W > float32(width) || qa.X+qa.W >= a.X {
				t.Fatal("qualified readings lost independent leading/trailing anchors or spacing")
			}
			if _, ok := tt.AccessByRole(ui.RoleMeter, "Primary · 39.0% · "+qualifiers[0]+" 61%"); !ok {
				t.Fatal("qualifier omitted from native reading")
			}
			weeklyText.Set("1.8%")
			weeklyVal.Set(98.2)
			tt.Frame()
			changed, _ := tt.Find("1.8%")
			if changed != b {
				t.Fatal("value update moved the reading slot")
			}
			mainUnknown.Set(true)
			tt.Frame()
			if tt.HasText("61%") || !tt.HasText(qualifiers[0]) {
				t.Fatal("unknown reading lost its qualifier or retained the old number")
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "Primary · — · "+qualifiers[0]+" —"); !ok {
				t.Fatal("unknown qualified reading invented a numeric value")
			}
		}
	}
}

func TestReadingRowSingleLineTooltipAndFiniteHover(t *testing.T) {
	const name = "图片与影音资料库 Archive and media"
	bodySize := float32(0)
	h := testkit.New(t, func() {
		bodySize = theme.TokensOf().Peek().Typography.Body
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			meter.ReadingRow(meter.ReadingRowOptions{
				Label:     name,
				ValueText: "112 / 100 GB",
				Bar:       meter.CapacityBarOptions{Value: 112, Capacity: 100},
			})
		})
	}, testkit.WithSize(280, 180), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester
	tt.MoveTo(ui.Point{X: 270, Y: 170})
	tt.Advance(time.Second)
	label, _ := tt.Find(name)
	value, _ := tt.Find("112 / 100 GB")
	if label.H != value.H || label.H > bodySize*theme.LineHeightCaption {
		t.Fatal("long label wrapped instead of staying on one line")
	}
	tt.MoveTo(ui.Point{X: label.X + 4, Y: label.Y + label.H/2})
	before := tt.Stats()
	tt.Advance(160 * time.Millisecond)
	if after := tt.Stats(); after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("hover animation rebuilt/measured: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}
	// The hover material belongs behind the reading, preserving foreground ink.
	ink := theme.Theme(true).Text
	hasInk := false
	for y := int(value.Y); y < int(value.Y+value.H); y++ {
		for x := int(value.X); x < int(value.X+value.W); x++ {
			r, g, b, _ := tt.Image().At(x, y).RGBA()
			hasInk = hasInk || uint8(r>>8) == ink.R && uint8(g>>8) == ink.G && uint8(b>>8) == ink.B
		}
	}
	if !hasInk {
		t.Fatal("hover background dimmed the reading foreground")
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("native tooltip did not disclose the long label")
	}
	if info, ok := tt.AccessByRole(ui.RoleText, name); !ok || info.Description != name {
		t.Fatal("single-line label lost its complete native description")
	}
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: 270, Y: 170})
	tt.Advance(time.Second)
	before = tt.Stats()
	tt.Advance(time.Second)
	if after := tt.Stats(); after.Made != before.Made || after.Painted != before.Painted || hasPendingWork(tt) {
		t.Fatal("hover/tooltip did not become idle after pointer leave")
	}
}

func TestCapacityBarReferenceGapAndScale(t *testing.T) {
	for _, zoom := range []float32{1, 1.25, 2} {
		ref := 30.0
		h := testkit.New(t, func() {
			meter.CapacityBar(meter.CapacityBarOptions{Value: 95.8, Capacity: 100, Reference: &ref})
		}, testkit.WithSize(100, 40), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		tt.MoveTo(ui.Point{X: 99, Y: 39})
		tt.SetZoom(zoom)
		tt.Advance(time.Second)
		img := tt.Image()
		ink := theme.Theme(false).Text
		first, last := -1, -1
		y := int(3 * zoom)
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if uint8(r>>8) == ink.R && uint8(g>>8) == ink.G && uint8(b>>8) == ink.B {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		if first < 0 || last-first+1 != max(1, int(math.Round(float64(zoom)))) || math.Abs(float64(first+last+1)/2-30) > 1 {
			// The bar fills the zoomed viewport: its coordinate remains 30% of 100px.
			t.Fatalf("zoom %g: reference is not crisp on the shared coordinate: %d..%d", zoom, first, last)
		}
		for _, x := range []int{first - 1, last + 1} {
			r, g, b, _ := img.At(x, int(7*zoom)).RGBA()
			bg := theme.Theme(false).Background
			if uint8(r>>8) != bg.R || uint8(g>>8) != bg.G || uint8(b>>8) != bg.B {
				t.Fatal("reference has no neutral gap beside the fill")
			}
		}
	}
}
