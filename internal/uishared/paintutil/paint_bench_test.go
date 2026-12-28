package paintutil

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkOpaqueNativeTokens(b *testing.B) {
	native := ui.LightTheme()
	prefs := ui.Preferences{ReduceTransparency: true}
	for b.Loop() {
		NativeTokens(native, prefs)
	}
}

func BenchmarkOpaqueDialogStyle(b *testing.B) {
	native := ui.LightTheme()
	prefs := ui.Preferences{ReduceTransparency: true}
	for b.Loop() {
		NativeTokens(native, prefs).DialogStyle()
	}
}

func BenchmarkScrollEdgeMask(b *testing.B) {
	var el ui.Element
	tt := ui.NewTester(func() { el = ui.Box() }, 64, 64)
	defer tt.Close()
	ink := ui.LightTheme().Text
	for b.Loop() {
		ScrollEdgeMask(el, ink, 100, 300, .15, .85, 90)
	}
}

func BenchmarkSecondaryCaption(b *testing.B) {
	dark, light := theme.Resolve(theme.AppearanceDark, false), theme.Resolve(theme.AppearanceLight, false)
	source := ui.NewSignal(light)
	tt := ui.NewTester(func() { ui.Text("text").Style(SecondaryCaption(source)) }, 64, 64)
	defer tt.Close()
	for b.Loop() {
		source.Set(dark)
		ui.Flush()
		dark, light = light, dark
	}
}

func TestScrollEdgeMaskReusesGradient(t *testing.T) {
	ui.TakeTurn(t)
	var el ui.Element
	tt := ui.NewTester(func() { el = ui.Box() }, 64, 64)
	defer tt.Close()
	ink := ui.LightTheme().Text
	offset := float32(10)
	allocs := testing.AllocsPerRun(50, func() {
		offset++
		ScrollEdgeMask(el, ink, offset, 300, .15, .85, 90)
	})
	// Element.Mask copies the layer list and allocates its own state.
	if allocs > 2 {
		t.Fatalf("unchanged gradient: %v allocations", allocs)
	}
}

func BenchmarkDisabledProbeUnmount(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			ui.TakeTurn(b)
			shown := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ui.Show(shown, func() {
					for range n {
						EffectiveDisabled(ui.Box())
					}
				})
			}, 100, 100)
			defer tt.Close()
			for b.Loop() {
				b.StopTimer()
				shown.Set(true)
				ui.Flush()
				b.StartTimer()
				shown.Set(false)
				ui.Flush()
			}
		})
	}
}
