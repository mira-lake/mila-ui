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
