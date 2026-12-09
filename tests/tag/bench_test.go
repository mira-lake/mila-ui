package tag_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkOutlineTagsFrame(b *testing.B) {
	b.Run("32", func(b *testing.B) {
		const n = 32
		labels := make([]string, n)
		keys := make([]string, n)
		tones := []tag.Tone{
			tag.TagNeutral,
			tag.TagBrand,
			tag.TagProcessing,
			tag.TagSuccess,
			tag.TagWarning,
			tag.TagDanger,
		}
		for i := range n {
			labels[i] = fmt.Sprintf("Label %02d", i+1)
			keys[i] = fmt.Sprintf("tag-%02d", i)
		}
		app := theme.NewAppearance(theme.AppearanceOptions{})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Row(c).FillWidth().Wrap().Padding(12).Gap(6).Children(func() {
				for i := range n {
					c.Key(keys[i])
					tag.Tag(c, labels[i], tag.Options{
						Tone:         tones[i%len(tones)],
						Variant:      tag.Outline,
						ReduceMotion: true,
					})
				}
			})
		}, 720, 260)
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
