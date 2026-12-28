package tabs_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkTabsWarmFrame(b *testing.B) {
	b.Run("24", func(b *testing.B) {
		const n = 24
		selected := ui.NewSignal("tab-00")
		items := make([]tabs.Item, n)
		for i := range n {
			id := fmt.Sprintf("tab-%02d", i)
			label := fmt.Sprintf("Document %02d", i+1)
			body := label
			items[i] = tabs.Item{
				ID:       id,
				Label:    label,
				Closable: true,
				Content:  func() { ui.Text(body) },
			}
		}
		mode := ui.NewSignal(theme.AppearanceLight)
		tt := ui.NewTester(func() {
			theme.Adopt(mode)
			motion.Adopt(motion.Policy{ReduceMotion: true})
			tabs.Tabs(selected, items, tabs.Options{})
		}, 900, 260)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}

func BenchmarkTabsNonReorderableMount(b *testing.B) {
	const n = 200
	items := make([]tabs.Item, n)
	for i := range n {
		items[i] = tabs.Item{
			ID:       fmt.Sprintf("tab-%03d", i),
			Label:    fmt.Sprintf("Document %03d", i+1),
			Closable: true,
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		selected := ui.NewSignal("tab-000")
		mode := ui.NewSignal(theme.AppearanceLight)
		tt := ui.NewTester(func() {
			theme.Adopt(mode)
			motion.Adopt(motion.Policy{ReduceMotion: true})
			tabs.Tabs(selected, items, tabs.Options{})
		}, 900, 260)
		tt.Frame()
		tt.Close()
	}
}

func BenchmarkTabsNonReorderableCutoff(b *testing.B) {
	const n = 200
	selected := ui.NewSignal("tab-000")
	items := make([]tabs.Item, n)
	for i := range n {
		items[i] = tabs.Item{
			ID:       fmt.Sprintf("tab-%03d", i),
			Label:    fmt.Sprintf("Document %03d", i+1),
			Closable: true,
		}
	}
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		motion.Adopt(motion.Policy{ReduceMotion: true})
		tabs.Tabs(selected, items, tabs.Options{})
	}, 900, 260)
	defer tt.Close()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.SetWindowActive(false)
		tt.Frame()
		tt.SetWindowActive(true)
		tt.Frame()
	}
}

func BenchmarkTabsMetadataUpdatePanelFocused(b *testing.B) {
	const n = 200
	selected := ui.NewSignal("tab-000")
	draft := ui.NewSignal("")
	badge := ui.NewSignal(false)
	base := make([]tabs.Item, n)
	for i := range n {
		base[i] = tabs.Item{
			ID:       fmt.Sprintf("tab-%03d", i),
			Label:    fmt.Sprintf("Document %03d", i+1),
			Closable: true,
		}
	}
	base[0].Content = func() {
		input.Input(draft, input.Options{Label: prop.Str("Editor")})
	}
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		motion.Adopt(motion.Policy{ReduceMotion: true})
		tabs.Tabs(selected, func() []tabs.Item {
			out := make([]tabs.Item, len(base))
			copy(out, base)
			if badge.Get() {
				out[n-1].Attention = "Updated"
			}
			return out
		}, tabs.Options{MountActiveOnly: true})
	}, 900, 260)
	defer tt.Close()
	tt.Frame()
	if err := tt.Click("Editor"); err != nil {
		b.Fatal(err)
	}
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	toggle := false
	for b.Loop() {
		toggle = !toggle
		badge.Set(toggle)
		tt.Frame()
	}
}
