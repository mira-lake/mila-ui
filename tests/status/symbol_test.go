package status_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSymbolOwnedContent(t *testing.T) {
	visible := ui.NewSignal(false)
	var marker ui.Element
	reads := 0
	tt := testkit.New(t, func() {
		ui.Row().Children(func() {
			marker = ui.Row()
			ui.Show(visible, func() {
				status.Symbol(marker, func() status.State { reads++; return status.Done }, status.SymbolOptions{Size: 16, Color: func() s.Color { return s.RGB(0, 0, 0) }})
			})
		})
	}, testkit.WithSize(120, 60))
	tt.SettleFrames(2)
	empty := bytes.Clone(tt.Image().Pix)
	for range 4 {
		visible.Set(true)
		tt.SettleFrames(2)
		if marker.Bounds().W != 16 || bytes.Equal(empty, tt.Image().Pix) {
			t.Fatalf("symbol mount %v", marker.Bounds())
		}
		visible.Set(false)
		tt.SettleFrames(2)
		if marker.Bounds().W != 0 || !bytes.Equal(empty, tt.Image().Pix) {
			t.Fatalf("symbol remains %v", marker.Bounds())
		}
	}
	reads = 0
	tt.SetScale(2)
	tt.Frame()
	if reads != 0 {
		t.Fatal("removed callback ran")
	}
}

func TestSymbolDefaultAndText(t *testing.T) {
	for _, mode := range []string{"default", "symbol", "task"} {
		t.Run(mode, func(t *testing.T) {
			var marker ui.Element
			glyphs := 0
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Padding(30, 60)).Children(func() {
					if mode == "task" {
						marker = status.TaskMarker(nil, status.TaskMarkerOptions{Text: prop.Str("123456789")})
						return
					}
					marker = ui.Row().Style(s.Size(24), s.Align(s.Center), s.Justify(s.Center))
					var opts status.SymbolOptions
					if mode == "symbol" {
						opts = status.SymbolOptions{Size: 24, Color: func() s.Color { return s.RGB(0, 0, 0) }, Text: prop.Str("123456789"), Glyph: func() *ui.SVG { glyphs++; return nil }}
					}
					status.Symbol(marker, func() status.State { return status.Done }, opts)
				})
			}, testkit.WithSize(150, 90))
			tt.SettleFrames(2)
			if glyphs != 0 {
				t.Error("text read unused glyph")
			}
			img := tt.Image()
			r := marker.Bounds()
			ink := 0
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if img.RGBAAt(x, y) == img.RGBAAt(0, 0) {
						continue
					}
					ink++
					if float32(x) < r.X || float32(x) >= r.X+r.W || float32(y) < r.Y || float32(y) >= r.Y+r.H {
						t.Fatalf("ink at %d,%d outside %v", x, y, r)
					}
				}
			}
			if ink == 0 {
				t.Error("invisible symbol")
			}
		})
	}
}

func TestSaveFeedbackInvalid(t *testing.T) {
	st := ui.NewSignal(status.SaveUnknown)
	tt := testkit.New(t, func() { status.SaveFeedback(st.Get, "") }, testkit.WithSize(250, 80))
	tt.SettleFrames(2)
	want := bytes.Clone(tt.Image().Pix)
	for _, invalid := range []status.SaveState{-1, 99} {
		st.Set(invalid)
		tt.Frame()
		if !bytes.Equal(want, tt.Image().Pix) {
			t.Errorf("state %d should show unknown", invalid)
		}
	}
}

func BenchmarkStatusPaint(b *testing.B) {
	calls := 0
	tt := testkit.New(b, func() {
		ui.Column().Children(func() {
			for range 12 {
				status.Indicator(func() status.State { calls++; return status.Done }, status.StatusIndicatorOptions{})
			}
		})
	}, testkit.WithSize(240, 320))
	tt.SettleFrames(2)
	calls = 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.SetMode([]theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark}[i%2])
		tt.Frame()
	}
	b.ReportMetric(float64(calls)/float64(b.N), "reads/op")
}

func TestSymbolDefaultTaskIconIgnoresPalette(t *testing.T) {
	reads := 0
	tt := testkit.New(t, func() {
		status.TaskMarker(func() status.State { return status.Done }, status.TaskMarkerOptions{Icon: func() *ui.SVG { reads++; return status.Done.Glyph() }})
	}, testkit.WithSize(60, 60))
	tt.SettleFrames(2)
	reads = 0
	tt.SetMode(theme.AppearanceDark)
	tt.SettleFrames(2)
	if reads != 0 {
		t.Fatalf("re-read icon %d times on palette change", reads)
	}
}
