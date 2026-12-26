package appearance_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type countingSettingsReader struct {
	src   *ui.Signal[appearance.SettingsValue]
	reads int
}

func (r *countingSettingsReader) Get() appearance.SettingsValue {
	r.reads++
	return r.src.Get()
}

func (r *countingSettingsReader) Peek() appearance.SettingsValue {
	return r.src.Peek()
}

func makeAccents(n int) []appearance.AccentChoice {
	out := make([]appearance.AccentChoice, 0, n)
	for i := range n {
		out = append(out, appearance.AccentChoice{
			ID:    fmt.Sprintf("c-%d", i),
			Label: fmt.Sprintf("Color %d", i),
			Color: s.RGB(uint8((i*37+17)%251+1), uint8((i*73+41)%251+1), uint8((i*113+83)%251+1)),
		})
	}
	return out
}

func BenchmarkAccentSwatchesUnrelatedUpdate(b *testing.B) {
	for _, count := range []int{6, 106} {
		b.Run(fmt.Sprintf("swatches=%d", count), func(b *testing.B) {
			accents := makeAccents(count)
			st := appearance.NewSettingsState()
			sig := ui.NewSignal(appearance.SettingsValue{
				Theme: theme.AppearanceOptions{Mode: theme.AppearanceDark},
				Zoom:  1,
			})
			reader := &countingSettingsReader{src: sig}
			tt := testkit.New(b, func() {
				appearance.SettingsPanel(&st, reader, appearance.SettingsOptions{
					HidePreview: true,
					Accents:     func() []appearance.AccentChoice { return accents },
				})
			}, testkit.WithSize(900, 2600), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			b.ReportAllocs()
			reader.reads = 0
			b.ResetTimer()
			for i := range b.N {
				cur := sig.Peek()
				if i%2 == 0 {
					cur.Zoom = 1.25
				} else {
					cur.Zoom = 1.0
				}
				sig.Set(cur)
				ui.Flush()
			}
			b.StopTimer()
			b.ReportMetric(float64(reader.reads)/float64(max(1, b.N)), "reads/op")
		})
	}
}

func BenchmarkThemePickerTintOnlyUpdate(b *testing.B) {
	for _, hidePreview := range []bool{true, false} {
		name := "collapsed-preview"
		if hidePreview {
			name = "hide-preview"
		}
		b.Run(name, func(b *testing.B) {
			var st appearance.ThemePickerState
			sig := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			tt := testkit.New(b, func() {
				appearance.ThemePicker(&st, sig, appearance.ThemePickerOptions{
					HidePreview: hidePreview,
				})
			}, testkit.WithSize(840, 760), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				cur := sig.Peek()
				cur.Tint = theme.TintPercent(float32(10 + (i % 80)))
				sig.Set(cur)
				ui.Flush()
			}
		})
	}
}

func BenchmarkSymbolicAccentMiniaturePaint(b *testing.B) {
	native := ui.NewSignal(theme.Theme(false))
	sig := ui.NewSignal(theme.AppearanceOptions{
		Mode:   theme.AppearanceDark,
		Accent: s.Palette.Accent,
	})
	var st appearance.ThemePickerState
	tt := testkit.New(b, func() {
		ui.Themed(native).Style(s.Width(s.Fill)).Children(func() {
			appearance.ThemePicker(&st, sig, appearance.ThemePickerOptions{HidePreview: true})
		})
	}, testkit.WithSize(840, 760), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	colors := []s.Color{s.Hex("#2563EB"), s.Hex("#E11D48"), s.Hex("#2F7A52"), s.Hex("#C25928")}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		next := theme.Theme(false)
		next.Accent = colors[i%len(colors)]
		native.Set(next)
		tt.Frame()
	}
}
