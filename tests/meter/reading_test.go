package meter_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCapacityBarWithoutLabel(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
		unknown          bool
		role             ui.Role
	}{
		{name: "known", want: "42.0%", role: ui.RoleMeter},
		{name: "unknown", unknown: true, want: "—", role: ui.RoleGroup},
		{name: "with text", text: "used", want: "42.0% · used", role: ui.RoleMeter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				meter.CapacityBar(c, meter.CapacityBarOptions{
					Value: 42, Capacity: 100, Unknown: tc.unknown, Text: tc.text,
				})
			}, 160, 60)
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
			ref := 30.0
			o := meter.CapacityBarOptions{Value: v, Capacity: 100, Reference: &ref, Label: "Quota", Text: "remaining"}
			views := 0
			tt := ui.NewTester(func(c *ui.Context) {
				views++
				c.SetTheme(theme.Theme(false))
				ui.Column(c).FillWidth().Children(func() { meter.CapacityBar(c, o) })
			}, width, 200)
			tt.Move(0, 180)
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
			o.Value = 10
			tt.Frame()
			before := views
			tt.Advance(50 * time.Millisecond)
			current := append([]byte(nil), tt.Image().Pix...)
			if views != before {
				t.Fatal("paint motion rebuilt View")
			}
			o.Value = 80
			tt.Frame()
			if !bytes.Equal(current, tt.Image().Pix) {
				t.Fatal("retarget jumped from current pose")
			}
			before = views
			tt.Advance(time.Second)
			if views != before {
				t.Fatal("retargeted paint motion rebuilt View")
			}

			idle := views
			tt.Advance(time.Second)
			if views != idle {
				t.Fatal("idle rebuild loop")
			}
			for _, edge := range []float64{0, 100} {
				ref = edge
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
		o := meter.CapacityBarOptions{Capacity: 100, Value: 112}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(float32(width)).Children(func() {
				meter.ReadingRow(c, meter.ReadingRowOptions{Label: "较长的中文名称 Archive", ValueText: "112 / 100 GB", Bar: o})
				meter.ReadingRow(c, meter.ReadingRowOptions{Label: "Zero", ValueText: "0% remaining", Bar: meter.CapacityBarOptions{Capacity: 100}})
			})
		}, 500, 160)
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
			o.Value = value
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
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(tc.width).Children(func() {
				meter.ReadingRow(c, meter.ReadingRowOptions{
					Label: "Storage", ValueText: "62 / 100 GB",
					Bar: meter.CapacityBarOptions{Value: 62, Capacity: 100, Size: tc.size},
				})
			})
		}, 400, 100)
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
	ref := math.NaN()
	o := meter.CapacityBarOptions{Value: 20, Capacity: 100, Reference: &ref, Label: "Storage"}
	views := 0
	tt := ui.NewTester(func(c *ui.Context) { views++; c.SetTheme(theme.Theme(false)); meter.CapacityBar(c, o) }, 100, 40)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.SetZoom(1.25)
	tt.Move(99, 39)
	o.Value = 80
	tt.Frame()
	before := views
	tt.Advance(time.Second)
	if views != before || tt.FramePending() {
		t.Fatal("reduced motion scheduled work")
	}
	// Invalid reference cannot appear at zero; the top lane stays unpainted.
	ink := theme.Theme(false).Text
	for _, bad := range []float64{math.NaN(), math.Inf(1), -1, 101} {
		ref = bad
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
			main := meter.ReadingRowOptions{Label: "Primary", ValueLabel: qualifiers[0], ValueText: "61%", Bar: meter.CapacityBarOptions{Value: 39, Capacity: 100}}
			weekly := meter.ReadingRowOptions{Label: "Weekly", ValueLabel: qualifiers[1], ValueText: "4.2%", Bar: meter.CapacityBarOptions{Value: 95.8, Capacity: 100}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(float32(width)).Children(func() {
					meter.ReadingRow(c, main)
					meter.ReadingRow(c, weekly)
				})
			}, 500, 120)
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
			weekly.ValueText, weekly.Bar.Value = "1.8%", 98.2
			tt.Frame()
			changed, _ := tt.Find("1.8%")
			if changed != b {
				t.Fatal("value update moved the reading slot")
			}
			main.Bar.Unknown = true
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
	views := 0
	tt := ui.NewTester(func(c *ui.Context) {
		views++
		c.SetTheme(theme.Theme(true))
		bodySize = theme.TokensOf(c).Typography.Body
		ui.Column(c).Padding(24).Children(func() {
			meter.ReadingRow(c, meter.ReadingRowOptions{Label: name, ValueText: "112 / 100 GB", Bar: meter.CapacityBarOptions{Value: 112, Capacity: 100}})
		})
	}, 280, 180)
	tt.Move(270, 170)
	tt.Advance(time.Second)
	label, _ := tt.Find(name)
	value, _ := tt.Find("112 / 100 GB")
	if label.H != value.H || label.H > bodySize*theme.LineHeightCaption {
		t.Fatal("long label wrapped instead of staying on one line")
	}
	tt.Move(label.X+4, label.Y+label.H/2)
	before := views
	tt.Advance(160 * time.Millisecond)
	if views != before {
		t.Fatal("hover animation rebuilt View")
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
	tt.Move(270, 170)
	tt.Advance(time.Second)
	before = views
	tt.Advance(time.Second)
	if views != before || tt.FramePending() {
		t.Fatal("hover/tooltip did not become idle after pointer leave")
	}
}

func TestCapacityBarReferenceGapAndScale(t *testing.T) {
	for _, zoom := range []float32{1, 1.25, 2} {
		ref := 30.0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			meter.CapacityBar(c, meter.CapacityBarOptions{Value: 95.8, Capacity: 100, Reference: &ref})
		}, 100, 40)
		tt.Move(99, 39)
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
			// The bar fills the zoomed viewport: its coordinate remains 30% of100px.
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
