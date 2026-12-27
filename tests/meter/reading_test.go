package meter_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
				meter.CapacityBar(42.0, 100.0, meter.CapacityBarOptions{
					Unknown: prop.Flag(tc.unknown),
					Text:    prop.Str(tc.text),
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
					meter.CapacityBar(val, 100.0, meter.CapacityBarOptions{
						Reference: func() *float64 {
							r := ref.Get()
							return &r
						},
						Label: prop.Str("Quota"),
						Text:  prop.Str("remaining"),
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
			if s2 := tt.Stats(); s2.Made != idle.Made || s2.Painted != idle.Painted || testkit.HasPendingWork(tt) {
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
				meter.ReadingRow(val, 100.0, meter.ReadingRowOptions{
					Label:     prop.Str("较长的中文名称 Archive"),
					ValueText: prop.Str("112 / 100 GB"),
				})
				meter.ReadingRow(0.0, 100.0, meter.ReadingRowOptions{
					Label:     prop.Str("Zero"),
					ValueText: prop.Str("0% remaining"),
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
				meter.ReadingRow(62.0, 100.0, meter.ReadingRowOptions{
					Label:     prop.Str("Storage"),
					ValueText: prop.Str("62 / 100 GB"),
					Bar:       meter.CapacityBarOptions{Size: tc.size},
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
		meter.CapacityBar(val, 100.0, meter.CapacityBarOptions{
			Reference: func() *float64 {
				r := ref.Get()
				return &r
			},
			Label: prop.Str("Storage"),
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
	if after := tt.Stats(); after.Made != before.Made || after.Painted != before.Painted || testkit.HasPendingWork(tt) {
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
					meter.ReadingRow(39.0, 100.0, meter.ReadingRowOptions{
						Label:      prop.Str("Primary"),
						ValueLabel: prop.Str(qualifiers[0]),
						ValueText:  prop.Str("61%"),
						Bar:        meter.CapacityBarOptions{Unknown: mainUnknown.Get},
					})
					meter.ReadingRow(weeklyVal, 100.0, meter.ReadingRowOptions{
						Label:      prop.Str("Weekly"),
						ValueLabel: prop.Str(qualifiers[1]),
						ValueText:  weeklyText.Get,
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
			meter.ReadingRow(112.0, 100.0, meter.ReadingRowOptions{
				Label:     prop.Str(name),
				ValueText: prop.Str("112 / 100 GB"),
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
	if _, ok := tt.AccessByRole(ui.RoleTooltip, name); !ok {
		t.Fatal("native tooltip did not disclose the long label")
	}
	if info, ok := tt.AccessByRole(ui.RoleText, name); !ok || info.Description != "" {
		t.Fatal("single-line label must expose its complete name exactly once")
	}
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: 270, Y: 170})
	tt.Advance(time.Second)
	before = tt.Stats()
	tt.Advance(time.Second)
	if after := tt.Stats(); after.Made != before.Made || after.Painted != before.Painted || testkit.HasPendingWork(tt) {
		t.Fatal("hover/tooltip did not become idle after pointer leave")
	}
}

func TestCapacityBarReferenceGapAndScale(t *testing.T) {
	for _, zoom := range []float32{1, 1.25, 2} {
		ref := 30.0
		h := testkit.New(t, func() {
			meter.CapacityBar(95.8, 100.0, meter.CapacityBarOptions{
				Reference: func() *float64 { return &ref },
			})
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

func TestProjectionBelowAboveMissingAndIndependentMeta(t *testing.T) {
	forecast := ui.NewSignal(75.0)
	known := ui.NewSignal(true)
	meta := ui.NewSignal("4h left")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{Projection: func() *float64 {
				if !known.Get() {
					return nil
				}
				v := forecast.Get()
				return &v
			}, Text: prop.Str("40 observed")})
			meter.ReadingRow(40.0, 100.0, meter.ReadingRowOptions{Label: prop.Str("Main"), ValueText: prop.Str("60%"), Meta: meta.Get, MetaWidth: 110})
		})
	}, testkit.WithSize(400, 140))
	h.MoveTo(ui.Point{X: 0, Y: 120})
	h.Advance(time.Second)
	sample := func(x int) [4]uint32 { r, g, b, a := h.Image().At(x, 14).RGBA(); return [4]uint32{r, g, b, a} }
	observed, projection, empty := sample(40), sample(240), sample(360)
	if projection == observed || projection == empty || empty == observed {
		t.Fatal("expected three distinct track levels")
	}
	forecast.Set(20)
	h.Frame()
	if sample(80) == observed || sample(240) != empty || sample(120) != observed {
		t.Fatal("lower forecast obscured or changed observation")
	}
	for _, v := range []float64{math.NaN(), -1, math.Inf(1)} {
		forecast.Set(v)
		h.Frame()
		if sample(80) != observed || sample(240) != empty {
			t.Fatalf("invalid projection painted: %v", v)
		}
	}
	forecast.Set(80)
	known.Set(false)
	meta.Set("3h left")
	h.Frame()
	if sample(240) != empty || !h.HasText("3h left") {
		t.Fatal("missing forecast or updated meta not reflected")
	}
}

func TestProjectionComparesActualValuesPastFullScale(t *testing.T) {
	used := ui.NewSignal(110.0)
	projected := 120.0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			meter.CapacityBar(used, 100, meter.CapacityBarOptions{
				Projection: func() *float64 { return &projected },
			})
		})
	}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight))
	h.MoveTo(ui.Point{X: 0, Y: 80})
	h.Advance(time.Second)
	edge := func() bool {
		img := h.Image()
		return img.At(398, 14) != img.At(385, 14)
	}
	if edge() {
		t.Fatal("110 does not exceed a forecast of 120")
	}
	used.Set(130)
	h.Frame()
	if !edge() {
		t.Fatal("forecast crossing should repaint even when both values fill the track")
	}
	if m, ok := h.AccessByRole(ui.RoleMeter, ""); !ok || m.Now != 130 || m.Max != 130 {
		t.Fatalf("overage was clamped in the accessible meter: %+v", m)
	}
	used.Set(120)
	h.Frame()
	if edge() {
		t.Fatal("matched forecast left a stale notch")
	}
}

func TestProjectionDistinguishesZeroMissingAndUnobserved(t *testing.T) {
	value := ui.NewSignal(40.0)
	future := ui.NewSignal(0.0)
	missing := ui.NewSignal(false)
	unknown := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			meter.CapacityBar(value, 100, meter.CapacityBarOptions{
				Unknown: unknown.Get,
				Projection: func() *float64 {
					if missing.Get() {
						return nil
					}
					v := future.Get()
					return &v
				},
			})
		})
	}, testkit.WithSize(400, 80), testkit.WithMode(theme.AppearanceLight))
	h.MoveTo(ui.Point{X: 0, Y: 65})
	h.Advance(time.Second)
	sample := func(x int) [4]uint32 {
		r, g, b, a := h.Image().At(x, 14).RGBA()
		return [4]uint32{r, g, b, a}
	}
	mark, gap, used := sample(0), sample(1), sample(36)
	if mark == used || mark == gap || gap == used {
		t.Fatalf("zero forecast lacks a distinct endpoint: %v %v %v", mark, gap, used)
	}
	missing.Set(true)
	h.Advance(time.Second)
	if sample(1) == gap || sample(0) == mark {
		t.Fatal("missing forecast left a mark")
	}
	missing.Set(false)
	unknown.Set(true)
	future.Set(60)
	h.Advance(time.Second)
	forecast, paper := sample(36), sample(300)
	if forecast == used || forecast == paper || sample(180) != forecast {
		t.Fatal("unknown observation obscured its independent forecast")
	}
	if _, ok := h.AccessByRole(ui.RoleMeter, ""); ok {
		t.Fatal("forecast became an observation")
	}
	unknown.Set(false)
	value.Set(math.NaN())
	h.Advance(time.Second)
	if sample(36) != forecast || sample(300) != paper {
		t.Fatal("invalid observation did not use the unknown track")
	}
	missing.Set(true)
	h.Advance(time.Second)
	if sample(36) != paper {
		t.Fatal("missing observation and forecast retained a fill")
	}
}

func TestCapacityBarTransparentAndLightDarkColorFallback(t *testing.T) {
	red := s.RGB(220, 40, 40)
	cases := []struct {
		name      string
		color     s.Color
		darkIsRed bool
	}{
		{"transparent", s.Transparent, false},
		{"rgba-zero-alpha", s.RGBA(244, 55, 80, 0), false},
		{"lightdark-transparent-light", s.LightDark(s.Transparent, red), true},
		{"lightdark-rgba-zero-light", s.LightDark(s.RGBA(244, 55, 80, 0), red), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			proj := 75.0
			var legendEl ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
					meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{
						Label:      prop.Str("Bar"),
						Color:      func() s.Color { return tc.color },
						Projection: func() *float64 { return &proj },
					})
					meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{
						Label:      prop.Str("Cmp"),
						Comparison: true,
						Color:      func() s.Color { return tc.color },
						Projection: func() *float64 { return &proj },
					})
					legendEl = meter.CapacityLegend(meter.CapacityLegendOptions{
						Fill:  prop.Str("Used"),
						Color: func() s.Color { return tc.color },
					})
				})
			}, testkit.WithSize(340, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SettleFrames(3)

			checkMode := func(stage string, mode theme.AppearanceMode, expectRed bool) {
				t.Helper()
				h.SetMode(mode)
				h.SettleFrames(3)
				tok := theme.Resolve(mode, false)
				img := h.Image()

				bar := h.MustAccessByRole(ui.RoleMeter, "Bar · 40.0%")
				by := int(bar.Bounds.Y + bar.Bounds.H/2)
				obsPx := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W*.20), by)
				projPx := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W*.60), by)
				emptyPx := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W*.90), by)
				if obsPx == emptyPx {
					t.Fatalf("%s: CapacityBar actual fill vanished into empty rail (%v)", stage, obsPx)
				}
				if projPx == emptyPx || projPx == obsPx {
					t.Fatalf("%s: CapacityBar projection vanished or matched observed (obs=%v proj=%v empty=%v)", stage, obsPx, projPx, emptyPx)
				}
				wantBar := tok.Accent.Blue.Mark
				if expectRed {
					wantBar = red
				}
				if meterColorDist(obsPx, wantBar) > 4 {
					t.Fatalf("%s: CapacityBar observed pixel = %v, want %v", stage, obsPx, wantBar)
				}

				cmp := h.MustAccessByRole(ui.RoleImage, "Cmp · 40")
				cy := int(cmp.Bounds.Y + cmp.Bounds.H/2)
				cmpObs := img.RGBAAt(int(cmp.Bounds.X+cmp.Bounds.W*.20), cy)
				cmpEmpty := img.RGBAAt(int(cmp.Bounds.X+cmp.Bounds.W*.90), cy)
				if cmpObs == cmpEmpty {
					t.Fatalf("%s: Comparison actual fill vanished (%v)", stage, cmpObs)
				}
				wantCmp := tok.Accent.Blue.Text
				if expectRed {
					wantCmp = red
				}
				if meterColorDist(cmpObs, wantCmp) > 4 {
					t.Fatalf("%s: Comparison observed pixel = %v, want %v", stage, cmpObs, wantCmp)
				}
				hasProj := false
				for x := int(cmp.Bounds.X + cmp.Bounds.W*.50); x < int(cmp.Bounds.X+cmp.Bounds.W*.70); x++ {
					if px := img.RGBAAt(x, cy); px != cmpEmpty && px != cmpObs {
						hasProj = true
						break
					}
				}
				if !hasProj {
					t.Fatalf("%s: Comparison projection vanished", stage)
				}

				if !h.AreaHasColor(legendEl.Bounds(), wantBar, 6) {
					t.Fatalf("%s: CapacityLegend swatch missing expected color %v", stage, wantBar)
				}
			}

			checkMode("light", theme.AppearanceLight, false)
			checkMode("dark", theme.AppearanceDark, tc.darkIsRed)
		})
	}
}

func TestReadingRowValueLabelPreservesTrackAlignment(t *testing.T) {
	qualifier := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(460)).Children(func() {
			meter.ReadingRow(40.0, 100.0, meter.ReadingRowOptions{
				Label:     prop.Str("Plain"),
				ValueText: prop.Str("40%"),
			})
			meter.ReadingRow(40.0, 100.0, meter.ReadingRowOptions{
				Label:      prop.Str("Qualified"),
				ValueLabel: prop.Str("Free"),
				ValueText:  prop.Str("60%"),
			})
			meter.ReadingRow(40.0, 100.0, meter.ReadingRowOptions{
				Label:      prop.Str("Dynamic"),
				ValueLabel: qualifier.Get,
				ValueText:  prop.Str("60%"),
			})
		})
	}, testkit.WithSize(500, 180), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	plain := h.MustAccessByRole(ui.RoleMeter, "Plain · 40.0% · 40%")
	qual := h.MustAccessByRole(ui.RoleMeter, "Qualified · 40.0% · Free 60%")
	dynEmpty := h.MustAccessByRole(ui.RoleMeter, "Dynamic · 40.0% · 60%")
	if plain.Bounds.X != qual.Bounds.X || plain.Bounds.W != qual.Bounds.W {
		t.Fatalf("ValueLabel changed track alignment: plain=%+v qualified=%+v", plain.Bounds, qual.Bounds)
	}
	if dynEmpty.Bounds.X != plain.Bounds.X || dynEmpty.Bounds.W != plain.Bounds.W {
		t.Fatalf("empty dynamic ValueLabel misaligned: plain=%+v dynamic=%+v", plain.Bounds, dynEmpty.Bounds)
	}

	qualifier.Set("Free")
	h.SettleFrames(2)
	dynSet := h.MustAccessByRole(ui.RoleMeter, "Dynamic · 40.0% · Free 60%")
	if dynSet.Bounds.X != plain.Bounds.X || dynSet.Bounds.W != plain.Bounds.W {
		t.Fatalf("toggling ValueLabel shifted track: plain=%+v dynamic=%+v", plain.Bounds, dynSet.Bounds)
	}
}

func TestCapacityBarColorCallbackNotRepeatedInDraw(t *testing.T) {
	val := ui.NewSignal(20.0)
	colSig := ui.NewSignal(s.RGB(20, 120, 220))
	proj := 70.0
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			meter.CapacityBar(val, 100.0, meter.CapacityBarOptions{
				Label:      prop.Str("Counted"),
				Projection: func() *float64 { return &proj },
				Color: func() s.Color {
					calls++
					return colSig.Get()
				},
			})
		})
	}, testkit.WithSize(340, 100), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	calls = 0

	bar := h.MustAccessByRole(ui.RoleMeter, "Counted · 20.0%")
	val.Set(80)
	h.MoveTo(bar.Bounds.Center())
	for range 6 {
		h.Advance(32 * time.Millisecond)
	}
	if calls != 0 {
		t.Fatalf("host Color callback was invoked %d times during animation repaints without color change, want 0", calls)
	}

	colSig.Set(s.RGB(200, 50, 50))
	h.Frame()
	if calls != 1 {
		t.Fatalf("host Color callback was invoked %d times on color change, want 1", calls)
	}
}

func BenchmarkCapacityBarDataUpdate(b *testing.B) {
	val := ui.NewSignal(25.0)
	ref := ui.NewSignal(50.0)
	proj := ui.NewSignal(75.0)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			meter.CapacityBar(val, 100.0, meter.CapacityBarOptions{
				Label: prop.Str("Storage"),
				Reference: func() *float64 {
					v := ref.Get()
					return &v
				},
				Projection: func() *float64 {
					v := proj.Get()
					return &v
				},
			})
		})
	}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()
	b.ReportAllocs()
	var i int
	for b.Loop() {
		v := float64(20 + (i % 60))
		val.Set(v)
		ref.Set(v + 5)
		proj.Set(v + 15)
		h.Frame()
		i++
	}
}
