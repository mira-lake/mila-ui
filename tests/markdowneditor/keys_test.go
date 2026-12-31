package markdowneditor_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func BenchmarkRichExportKeys(b *testing.B) {
	const line = "Ordinary prose with **bold** and [one link](/docs). "
	for _, size := range []struct {
		name string
		kib  int
	}{{"25KiB", 25}, {"100KiB", 100}, {"1024KiB", 1024}, {"1024KiB-note", 1024}} {
		raw := strings.Repeat(line+strings.Repeat("a", 126-len(line))+"\n\n", size.kib*8)
		if size.name == "1024KiB-note" {
			const first, last = "First[^1].", "[^1]: Citation."
			raw = first + raw[len(first):len(raw)-128] + last + strings.Repeat("x", 128-len(last))
		}
		for _, mode := range []string{"full", "splice"} {
			b.Run(size.name+"/"+mode, func(b *testing.B) {
				durations := map[string][]time.Duration{}
				for range b.N {
					var s markdowneditor.State
					s.SetMarkdown(raw)
					d := s.Document()
					_, end := d.Text().ParagraphRange(d.Text().Len() / 2)
					d.SetSelection(end, end)
					for _, group := range []struct{ name, keys string }{{"words", " a quick brown fox jumps"}, {"spaces", "   "}, {"enter", "\n"}} {
						for _, ch := range group.keys {
							d.InsertText(string(ch))
							start := b.Elapsed()
							if mode == "full" {
								_ = d.Text().Markdown()
							} else {
								_ = s.Markdown()
							}
							durations[group.name] = append(durations[group.name], b.Elapsed()-start)
						}
					}
				}
				for group, samples := range durations {
					slices.Sort(samples)
					mid := len(samples) / 2
					b.ReportMetric(float64(samples[mid]+samples[(len(samples)-1)/2])/2e6, group+"-median-ms")
					b.ReportMetric(float64(samples[len(samples)-1])/1e6, group+"-max-ms")
				}
			})
		}
	}
}
