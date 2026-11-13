package meter_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func usageMotionOptions() meterui.UsageMeterOptions {
	return meterui.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: 6, Limit: 10, Segments: []meterui.UsageSegment{{ID: "docs", Label: "Documents", Value: 4, Color: meterui.UsageColor(0)}, {ID: "cache", Label: "Cache", Value: 2, Color: meterui.UsageColor(1)}}}
}
func usagePixel(img image.Image, x, y float32) [4]uint32 {
	r, g, b, a := img.At(int(x), int(y)).RGBA()
	return [4]uint32{r, g, b, a}
}
func usageImageBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func usageEvidence(t *testing.T, name string, img image.Image) {
	t.Helper()
	if dir := os.Getenv("MILA_USAGE_MOTION_EVIDENCE"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, name+".png"), usageImageBytes(t, img), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUsageMeterGuttersHoverAndPaintOnlyMotion(t *testing.T) {
	for _, width := range []int{210, 460} {
		for _, dark := range []bool{false, true} {
			options := usageMotionOptions()
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(float32(width)).Padding(12).Children(func() { meterui.UsageMeter(c, options) })
			}, 700, 600)
			tt.Advance(time.Second)
			meter, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 60.0% · 剩余 4.0 GB")
			if !ok {
				t.Fatal("missing total meter metadata")
			}
			b := meter.Bounds
			boundary := b.X + b.W*.4
			y := b.Y + b.H/2
			before := tt.Image()
			if usagePixel(before, boundary-1, y) == usagePixel(before, boundary-4, y) {
				t.Fatal("two-pixel gutter is missing at the measured boundary")
			}
			legend, ok := tt.Find("Documents, 4.0 GB")
			if !ok {
				t.Fatal("missing native category inspection control")
			}
			tt.Move(legend.X+legend.W/2, legend.Y+legend.H/2)
			if !tt.HasText("Documents · 占额度 40.0%") || !tt.HasText("4.0 GB") {
				t.Fatal("legend hover did not switch the headline to its category")
			}
			beforePaint := builds
			tt.Advance(60 * time.Millisecond)
			middle := tt.Image()
			if builds != beforePaint {
				t.Fatal("paint-only inspection rebuilt the view")
			}
			tt.Advance(time.Second)
			after := tt.Image()
			if usagePixel(before, b.X+b.W*.5, y) == usagePixel(after, b.X+b.W*.5, y) {
				t.Fatal("unrelated category did not dim")
			}
			if usagePixel(before, b.X+b.W*.2, y) != usagePixel(after, b.X+b.W*.2, y) {
				t.Fatal("active category lost its actual color")
			}
			if bytes.Equal(usageImageBytes(t, middle), usageImageBytes(t, after)) {
				t.Fatal("hover has no intermediate animation frame")
			}
			if width == 460 && !dark {
				usageEvidence(t, "idle", before)
				usageEvidence(t, "hover-middle", middle)
				usageEvidence(t, "hover-settled", after)
			}
			tt.Move(b.X+b.W*.5, y)
			if !tt.HasText("Cache · 占额度 20.0%") {
				t.Fatal("track hover did not inspect its original category")
			}
			tt.Move(699, 599)
			tt.Advance(time.Second)
			if !tt.HasText("60.0% 已使用") {
				t.Fatal("leaving the unpinned meter did not restore total usage")
			}
			beforePaint = builds
			tt.Advance(time.Second)
			if builds != beforePaint || tt.FramePending() {
				t.Fatal("settled meter keeps scheduling frames")
			}
		}
	}
}

func TestUsageMeterPinNativeKeysAndStableID(t *testing.T) {
	o := usageMotionOptions()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(460).Children(func() { meterui.UsageMeter(c, o); ui.Button(c, "Outside") })
	}, 700, 600)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documents, 4.0 GB") {
		t.Fatal("legend is not the native group's first Tab stop")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Cache, 2.0 GB") || !tt.HasText("Cache · 占额度 20.0%") {
		t.Fatal("native focus does not preview its category")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.Move(699, 599)
	if !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pinned category was lost after mouse and focus left")
	}
	o.Segments[0], o.Segments[1] = o.Segments[1], o.Segments[0]
	tt.Frame()
	if !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pin followed row index instead of original ID")
	}
	if err := tt.Click("Documents, 4.0 GB"); err != nil {
		t.Fatal(err)
	}
	tt.Move(699, 599)
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("60.0% 已使用") {
		t.Fatal("Escape did not clear inspection while preserving native focus")
	}
	if err := tt.Click("Documents, 4.0 GB"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	o.Segments = o.Segments[:1]
	tt.Move(699, 599)
	tt.Frame()
	if !tt.HasText("60.0% 已使用") || tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("removed category retained a stale pin")
	}
}

func TestUsageMeterReducedMotionReflow(t *testing.T) {
	o := usageMotionOptions()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(400).Children(func() { meterui.UsageMeter(c, o) })
	}, 500, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(time.Second)
	o.Used = 8
	o.Segments[1].Value = 4
	tt.Frame()
	meter, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 80.0% · 剩余 2.0 GB")
	if !ok {
		t.Fatal("updated observed total is missing")
	}
	b := meter.Bounds
	r, g, bl, _ := tt.Image().At(int(b.X+b.W*.7), int(b.Y+b.H/2)).RGBA()
	want := meterui.UsageColor(1)
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(bl>>8) != want.B {
		t.Fatal("reduced-motion widths did not settle directly")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced-motion meter did not settle")
	}
}

func TestUsageMeterAmountReflowHasIntermediateGeometry(t *testing.T) {
	o := usageMotionOptions()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(400).Children(func() { meterui.UsageMeter(c, o) })
	}, 500, 400)
	tt.Advance(time.Second)
	node, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 60.0% · 剩余 4.0 GB")
	if !ok {
		t.Fatal("missing original meter")
	}
	b := node.Bounds
	x, y := b.X+b.W*.7, b.Y+b.H/2
	before := usagePixel(tt.Image(), x, y)
	o.Used = 8
	o.Segments[1].Value = 4
	tt.Frame()
	tt.Advance(25 * time.Millisecond)
	if usagePixel(tt.Image(), x, y) != before {
		t.Fatal("category width jumped to the final value without a transition")
	}
	tt.Advance(time.Second)
	if usagePixel(tt.Image(), x, y) == before {
		t.Fatal("category width never reached the new value")
	}
	if tt.FramePending() {
		t.Fatal("width spring never settled")
	}
}

func BenchmarkUsageMeterRebuild(b *testing.B) {
	o := meterui.UsageMeterOptions{Label: "Storage", Unit: "GB", Used: 12.4, Limit: 20, Segments: []meterui.UsageSegment{{ID: "docs", Label: "Documents", Value: 4.2}, {ID: "media", Label: "Media", Value: 6.1}, {ID: "backup", Label: "Backups", Value: 2.1}}}
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Width(460).Children(func() { meterui.UsageMeter(c, o) }) }, 600, 400)
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}
