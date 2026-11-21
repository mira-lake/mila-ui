package meter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCapacityBarRegularProportionAndProtrudingMark(t *testing.T) {
	ref := 80.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		meter.CapacityBar(c, meter.CapacityBarOptions{Value: 49, Capacity: 100, Reference: &ref, Size: meter.CapacityBarRegular, Label: "Storage"})
	}, 300, 100)
	tt.Move(299, 90)
	tt.Advance(time.Second)
	reading, _ := tt.AccessByRole(ui.RoleMeter, "Storage · 49.0%")
	if reading.Bounds.H != 28 {
		t.Fatal("regular track did not reserve marker clearance")
	}
	for _, sample := range []struct {
		x, y int
		want ui.Color
	}{
		{140, 14, theme.Theme(false).Accent},
		{150, 14, theme.Theme(false).Border},
		{240, 3, theme.Theme(false).Text},
		{240, 14, theme.Theme(false).Text},
		{240, 24, theme.Theme(false).Text},
		{239, 14, theme.Theme(false).Background},
		{241, 14, theme.Theme(false).Background},
	} {
		r, g, b, _ := tt.Image().At(sample.x, sample.y).RGBA()
		if uint8(r>>8) != sample.want.R || uint8(g>>8) != sample.want.G || uint8(b>>8) != sample.want.B {
			t.Fatalf("regular fill, projecting reference or side gap wrong at%d,%d", sample.x, sample.y)
		}
	}
	for _, edge := range []float64{0, 100} {
		ref = edge
		tt.Frame()
		x := 0
		if edge == 100 {
			x = 299
		}
		r, g, b, _ := tt.Image().At(x, 14).RGBA()
		ink := theme.Theme(false).Text
		if uint8(r>>8) != ink.R || uint8(g>>8) != ink.G || uint8(b>>8) != ink.B {
			t.Fatal("regular reference lost its shared-coordinate boundary")
		}
	}
}

func TestCapacityReadingHeaderTrackAndTruth(t *testing.T) {
	for _, width := range []int{220, 600} {
		const label = "Monthly storage and archived media"
		o := meter.CapacityReadingOptions{Label: label, ValueText: "49 / 100 GB", Bar: meter.CapacityBarOptions{Value: 49, Capacity: 100}}
		views := 0
		tt := ui.NewTester(func(c *ui.Context) {
			views++
			ui.Column(c).Width(float32(width)).Children(func() { meter.CapacityReading(c, o) })
		}, 650, 160)
		tt.Move(649, 159)
		title, _ := tt.Find(label)
		value, _ := tt.Find(o.ValueText)
		bar, ok := tt.AccessByRole(ui.RoleMeter, label+" · 49.0% · 49 / 100 GB")
		if !ok || bar.Bounds.X != title.X || bar.Bounds.W != float32(width) || bar.Bounds.H != 28 || value.X+value.W != bar.Bounds.X+bar.Bounds.W || bar.Bounds.Y < title.Y+title.H+8 {
			t.Fatal("header and full-width track lost the reference proportions")
		}
		if title.H > 24 || title.X+title.W > value.X {
			t.Fatal("long heading wrapped or overlapped its reading")
		}
		o.Bar.Value, o.ValueText = 112, "112 / 100 GB"
		tt.Frame()
		before := views
		tt.Advance(time.Second)
		if views != before {
			t.Fatal("regular fill animation rebuilt the host View")
		}
		if over, ok := tt.AccessByRole(ui.RoleMeter, label+" · 112.0% · 112 / 100 GB"); !ok || over.Now != 112 {
			t.Fatal("full-width reading lost actual overage")
		}
		o.Bar.Unknown, o.ValueLabel = true, "Left"
		tt.Frame()
		if !tt.HasText("Left") || tt.HasText("112 / 100 GB") {
			t.Fatal("unknown heading retained a stale numeric value")
		}
		if _, ok := tt.AccessByRole(ui.RoleGroup, label+" · — · Left —"); !ok {
			t.Fatal("unknown full-width reading invented a numeric meter")
		}
		o.Bar.Unknown, o.Bar.Value, o.ValueText = false, 0, "0 / 100 GB"
		o.Bar.Size = meter.CapacityBarCompact
		tt.Frame()
		zero, ok := tt.AccessByRole(ui.RoleMeter, label+" · 0.0% · Left 0 / 100 GB")
		if !ok || zero.Now != 0 || zero.Bounds.H != 14 {
			t.Fatal("known zero or explicit compact-size choice was lost")
		}
	}
}

func TestCapacityBarUnknownDashedDistinctFromZero(t *testing.T) {
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarRegular, meter.CapacityBarCompact} {
		for _, dark := range []bool{false, true} {
			skin := theme.Theme(dark)
			o := meter.CapacityBarOptions{Capacity: 100, Unknown: true, Size: size, Label: "Storage"}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(skin)
				ui.Column(c).Padding(12).Children(func() { meter.CapacityBar(c, o) })
			}, 240, 80)
			group, ok := tt.AccessByRole(ui.RoleGroup, "Storage · —")
			if !ok {
				t.Fatalf("size=%d dark=%t: missing unknown group", size, dark)
			}
			trackH := theme.CapacityTrackHeight
			if size == meter.CapacityBarCompact {
				trackH = theme.CapacityTrackCompactHeight
			}
			top := int(group.Bounds.Y + (group.Bounds.H-trackH)/2)
			mid := int(group.Bounds.Y + group.Bounds.H/2)
			img := tt.Image()
			bg := img.RGBAAt(0, 0)
			var dashes, gaps int
			for x := 22; x < 210; x++ {
				if img.RGBAAt(x, top) == bg {
					gaps++
				} else {
					dashes++
				}
			}
			if dashes == 0 || gaps == 0 || img.RGBAAt(110, mid) != bg {
				t.Fatalf("size=%d dark=%t: unknown bar should draw a hollow dashed rail (dashes=%d gaps=%d)", size, dark, dashes, gaps)
			}
			// A known reference still has its own coordinate while use is unknown.
			ref := 75.0
			o.Reference = &ref
			tt.Frame()
			x := int(group.Bounds.X + group.Bounds.W*.75)
			pixel := tt.Image().RGBAAt(x, mid)
			if pixel.R != skin.Text.R || pixel.G != skin.Text.G || pixel.B != skin.Text.B {
				t.Fatalf("size=%d dark=%t: unknown use hid its known reference: %v", size, dark, pixel)
			}
			o.Unknown = false
			tt.Frame()
			meterNode, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 0.0%")
			if !ok {
				t.Fatalf("size=%d dark=%t: known zero lost meter role", size, dark)
			}
			px := tt.Image().RGBAAt(110, int(meterNode.Bounds.Y+meterNode.Bounds.H/2))
			if px.R != skin.Border.R || px.G != skin.Border.G || px.B != skin.Border.B {
				t.Fatalf("size=%d dark=%t: known zero should keep continuous neutral rail, got %v", size, dark, px)
			}
		}
	}
}

func TestCapacityReadingFooterDetailMetaAndCompactDensity(t *testing.T) {
	elapsed := 30.0
	o := meter.CapacityReadingOptions{
		Label: "Weekly", ValueLabel: "Left", ValueText: "4.2%",
		Detail: "30% of 7-day cycle elapsed", Meta: "Resets in 4.9 days",
		Bar: meter.CapacityBarOptions{Value: 95.8, Capacity: 100, Reference: &elapsed, Size: meter.CapacityBarCompact},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(360).Children(func() { meter.CapacityReading(c, o) })
	}, 400, 120)
	bar, ok := tt.AccessByRole(ui.RoleMeter, "Weekly · 95.8% · Left 4.2%")
	if !ok || bar.Bounds.H != 14 {
		t.Fatalf("compact cycle reading lost slim lane height: %+v", bar)
	}
	qual, okQ := tt.Find("Left")
	val, okV := tt.Find("4.2%")
	detail, okD := tt.Find("30% of 7-day cycle elapsed")
	meta, okM := tt.Find("Resets in 4.9 days")
	if !okQ || !okV || !okD || !okM {
		t.Fatal("missing compact header or footer captions")
	}
	if val.X-(qual.X+qual.W) > theme.SpaceInline+2 {
		t.Fatalf("qualifier and value have an excessive gap: qual=%+v val=%+v", qual, val)
	}
	if detail.X != bar.Bounds.X || meta.X+meta.W != bar.Bounds.X+bar.Bounds.W || detail.Y < bar.Bounds.Y+bar.Bounds.H {
		t.Fatalf("footer captions misaligned with slim bar: bar=%+v detail=%+v meta=%+v", bar.Bounds, detail, meta)
	}
}

func TestCapacityReadingVeryNarrowKeepsTextInItsLane(t *testing.T) {
	for _, size := range []meter.CapacityBarSize{meter.CapacityBarRegular, meter.CapacityBarCompact} {
		o := meter.CapacityReadingOptions{
			Label: "Weekly storage", ValueLabel: "Remaining", ValueText: "123,456,789.0 GB",
			Detail: "30% of 7-day cycle elapsed", Meta: "Resets in 4.9 days",
			Bar: meter.CapacityBarOptions{Value: 65, Capacity: 100, Size: size},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(96).Children(func() { meter.CapacityReading(c, o) })
		}, 400, 140)
		bar, ok := tt.AccessByRole(ui.RoleMeter, "Weekly storage · 65.0% · Remaining 123,456,789.0 GB")
		if !ok || bar.Bounds.W != 96 {
			t.Fatalf("size %d lost full native meter at constrained width: %+v", size, bar)
		}
		for _, value := range []string{o.Label, o.ValueText, o.Detail, o.Meta} {
			box, ok := tt.Find(value)
			if !ok || box.W <= 0 || box.X < bar.Bounds.X || box.X+box.W > bar.Bounds.X+bar.Bounds.W+.5 {
				t.Errorf("size %d text %q outside the rail width: text=%+v rail=%+v", size, value, box, bar.Bounds)
			}
		}
	}
}
