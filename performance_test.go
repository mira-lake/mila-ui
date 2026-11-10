package mila

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// These are synthetic CPU/software-rendering probes, not GPU frame budgets or
// claims about a production catalog limit. Setup is outside the measured loop.
func benchmarkJSON(size int) string {
	item := `"original 中文 value",`
	return `{"values":[` + strings.Repeat(item, size/len(item)) + `"end"]}`
}

func benchmarkView(view func(*ui.Context)) *ui.Tester {
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		view(c)
	}, 600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(time.Second)
	return tt
}

func BenchmarkFormatJSON(b *testing.B) {
	for _, size := range []int{16 << 10, 256 << 10} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			source := benchmarkJSON(size)
			b.ReportAllocs()
			b.SetBytes(int64(len(source)))
			b.ResetTimer()
			for range b.N {
				if _, err := FormatJSON(source); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkActivityJSONRebuild(b *testing.B) {
	for _, size := range []int{16 << 10, 256 << 10} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			s, o := activityFixture()
			s.Detail = ActivityDetail{Complete: true, Result: ActivityText{Text: benchmarkJSON(size), Language: "json", Coverage: ActivityComplete}}
			tt := benchmarkView(func(c *ui.Context) { ActivityCard(c, s, o) })
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkApprovalJSONRebuild(b *testing.B) {
	for _, size := range []int{16 << 10, 256 << 10} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			ref := ApprovalRef{Session: "s", Thread: "t", Round: "r", Request: "q", Version: "v", Window: "w"}
			r := ApprovalRequest{Ref: ref, NativeType: "synthetic-command"}
			s := ApprovalDetails{Ref: ref, Open: true, Raw: benchmarkJSON(size), Coverage: ApprovalComplete}
			tt := benchmarkView(func(c *ui.Context) { ApprovalRequestDetails(c, &s, r, ref, nil) })
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkProjectNavigation(b *testing.B) {
	for _, size := range []int{64, 256, 1024} {
		for _, expanded := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/expanded=%v", size, expanded), func(b *testing.B) {
				rows := []SessionRow{{ID: "root", Title: "Root"}}
				for i := 1; i < size; i++ {
					rows = append(rows, SessionRow{ID: fmt.Sprint(i), ParentID: "root", Title: fmt.Sprint("Session ", i)})
				}
				s := ProjectNavigationState{Expanded: map[string]*bool{"root": &expanded}}
				o := ProjectNavigationOptions{Name: "Synthetic", Rows: rows, Children: true}
				tt := benchmarkView(func(c *ui.Context) { ProjectNavigation(c, &s, o) })
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					tt.Frame()
				}
			})
		}
	}
}

func BenchmarkSearchSelect(b *testing.B) {
	for _, size := range []int{64, 256, 1024} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			options := make([]SearchOption, size)
			for i := range options {
				options[i] = SearchOption{ID: fmt.Sprint(i), Label: fmt.Sprintf("候选 Candidate %d", i)}
			}
			options[size-1].Label += " needle"
			query := ""
			tt := benchmarkView(func(c *ui.Context) { SearchSelect(c, &query, "", options, SearchOptions{Label: "Search"}) })
			if err := tt.Click("Search"); err != nil {
				b.Fatal(err)
			}
			tt.Type("needle")
			if !tt.HasText(options[size-1].Label) || tt.HasText(options[0].Label) {
				b.Fatal("benchmark did not enter the filtering path")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkActivityPartReaders(b *testing.B) {
	s, o := activityFixture()
	s.Detail = ActivityDetail{Complete: true, Parts: []ActivityPart{{ID: "0", Text: ActivityText{Text: "original", Coverage: ActivityComplete}}}}
	tt := benchmarkView(func(c *ui.Context) { ActivityCard(c, s, o) })
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		// Bound the probe itself; production retention policy is a separate
		// lifecycle decision. The old view contains just one current part.
		s.Detail.Parts[0].ID = fmt.Sprint(i % 4096)
		tt.Frame()
	}
	b.StopTimer()
	b.ReportMetric(float64(len(s.partReaders)), "retained-readers")
}

func BenchmarkActivityRemovedPartReaders(b *testing.B) {
	s, o := activityFixture()
	s.Detail = ActivityDetail{Complete: true, Parts: []ActivityPart{{ID: "0", Text: ActivityText{Text: "original", Coverage: ActivityComplete}}}}
	tt := benchmarkView(func(c *ui.Context) { ActivityCard(c, s, o) })
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		old := s.Detail.Parts[0].ID
		s.Detail.Parts[0].ID = fmt.Sprint(i % 4096)
		// This fixture explicitly declares the old part permanently removed.
		s.ForgetParts(old)
		tt.Frame()
	}
	b.StopTimer()
	b.ReportMetric(float64(len(s.partReaders)), "retained-readers")
}

func BenchmarkSelectFiltering(b *testing.B) {
	for _, size := range []int{64, 256, 1024} {
		choices := make([]SelectOption, size)
		for i := range choices {
			choices[i] = SelectOption{ID: fmt.Sprint(i), Label: fmt.Sprintf("候选 Candidate %d", i), Description: "A finite provider catalog"}
		}
		choices[size-1].Label += " NEEDLE"
		for _, query := range []string{"", " NEEDLE "} {
			b.Run(fmt.Sprintf("%d/query=%q", size, query), func(b *testing.B) {
				b.ReportAllocs()
				for range b.N {
					needle := strings.ToLower(strings.TrimSpace(query))
					matches := 0
					for _, choice := range choices {
						if selectMatch(choice, needle) {
							matches++
						}
					}
					if matches == 0 {
						b.Fatal("no matching choice")
					}
				}
			})
		}
	}
}

func BenchmarkTextAreaRebuild(b *testing.B) {
	for _, size := range []int{1024, 64 << 10} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			value := strings.Repeat("中文 draft line\n", size/len("中文 draft line\n"))
			tt := benchmarkView(func(c *ui.Context) {
				TextArea(c, &value, TextAreaOptions{Label: "Draft", MinLines: 3, MaxLines: 8}).FillWidth()
			})
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
