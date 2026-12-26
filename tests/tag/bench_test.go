package tag_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func BenchmarkOutlineTagsFrame(b *testing.B) {
	b.Run("32", func(b *testing.B) {
		const n = 32
		labels := make([]string, n)
		tones := []tag.Tone{
			tag.Neutral,
			tag.Brand,
			tag.Processing,
			tag.Success,
			tag.Warning,
			tag.Danger,
		}
		for i := range n {
			labels[i] = fmt.Sprintf("Label %02d", i+1)
		}
		tt := testkit.New(b, func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Padding(12), s.Gap(6)).Children(func() {
				for i := range n {
					tag.Tag(labels[i], tag.Options{
						Tone:    tagTone(tones[i%len(tones)]),
						Variant: tag.Outline,
					})
				}
			})
		}, testkit.WithSize(720, 260), testkit.WithReduceMotion(true))
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}

func BenchmarkAnimatedTagsSingleTransfer(b *testing.B) {
	for _, n := range []int{100, 1000} {
		b.Run(fmt.Sprintf("%d", n), func(b *testing.B) {
			items := make([]tag.AnimatedItem, n)
			for i := range n {
				items[i] = tag.AnimatedItem{
					ID:    fmt.Sprintf("item-%04d", i),
					Label: fmt.Sprintf("Item %04d", i),
				}
			}
			selected := ui.NewSignalFunc([]string{"item-0000"}, slices.Equal)
			tt := testkit.New(b, func() {
				tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{})
			}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			toggle := false
			for b.Loop() {
				toggle = !toggle
				if toggle {
					selected.Set([]string{"item-0000", "item-0001"})
				} else {
					selected.Set([]string{"item-0000"})
				}
				tt.Frame()
			}
		})
	}
}
