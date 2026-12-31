package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBarSegmentedGalleryFormsAndInteractions(t *testing.T) {
	forms := []struct {
		route string
		code  string
	}{
		{"#components/BarChart-08", "BarChart-08"},
		{"#components/BarChart-09", "BarChart-09"},
	}

	for _, f := range forms {
		t.Run(f.code, func(t *testing.T) {
			for _, width := range []int{390, 1280} {
				t.Run(fmt.Sprint(width), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.RestoreBrowserLocation(f.route)
					tt := newGalleryTester(t, s.View, float32(width), 1280)
					if !tt.HasText(f.code) || !tt.HasText("Antigravity") || !tt.HasText("Codex") {
						t.Fatalf("%s missing expected copy at width=%d", f.code, width)
					}
					tt.SetLocale("en")
					tt.Frame()
					if !tt.HasText("Token spend") || !tt.HasText("Other") {
						t.Fatalf("%s missing English copy at width=%d", f.code, width)
					}

					if width == 1280 {
						// Toggle 14D range and verify live total + date labels update.
						mustClick(t, tt, "14D")
						tt.Frame()
						if !tt.HasText("3.56M") {
							t.Fatalf("%s switching to 14D did not update period total: %v", f.code, tt.Texts())
						}
						// Toggle series inactive and confirm total updates cleanly and its
						// right-hand value dims/strikes through visibly.
						seriesValBefore, okBefore := tt.Find("388K")
						if !okBefore {
							t.Fatalf("%s missing 14D series value 388K", f.code)
						}
						imgBefore := tt.Image()
						mustClick(t, tt, "Grok")
						tt.Frame()
						if tt.HasText("3.56M") {
							t.Fatalf("%s toggling series inactive did not recalculate period total", f.code)
						}
						seriesValAfter, okAfter := tt.Find("388K")
						if !okAfter {
							t.Fatalf("%s missing inactive series value 388K", f.code)
						}
						imgAfter := tt.Image()
						changedPixels := 0
						for y := int(seriesValBefore.Y); y < int(seriesValBefore.Y+seriesValBefore.H); y++ {
							for x := int(seriesValBefore.X); x < int(seriesValBefore.X+seriesValBefore.W); x++ {
								if imgBefore.RGBAAt(x, y) != imgAfter.RGBAAt(x, y) {
									changedPixels++
								}
							}
						}
						if changedPixels == 0 || seriesValBefore.W != seriesValAfter.W {
							t.Fatalf("%s inactive series value 388K did not visibly dim/strikethrough with tabular width: changed=%d before=%+v after=%+v",
								f.code, changedPixels, seriesValBefore, seriesValAfter)
						}
						// Switch back to 7D and re-enable Grok.
						mustClick(t, tt, "Grok")
						mustClick(t, tt, "7D")
						tt.Frame()
						if !tt.HasText("1.93M") {
							t.Fatalf("%s returning to 7D did not restore total: %v", f.code, tt.Texts())
						}
						// Verify orientation checkbox flips live state while compiled source stays static.
						idx := 0
						if f.code == "BarChart-09" {
							idx = 1
						}
						beforeHoriz := s.BarSegmented.Forms[idx].Horizontal.Peek()
						mustClick(t, tt, "Horizontal bars")
						tt.Frame()
						if s.BarSegmented.Forms[idx].Horizontal.Peek() == beforeHoriz {
							t.Fatalf("%s orientation checkbox did not toggle Horizontal", f.code)
						}
						detail := s.barSegmentedSections(idx)
						src := detail.resolveCode()
						if detail.BuildCode != nil || src != compiledExample(f.code) {
							t.Fatalf("%s expected static compiled example, dynamic=%v", f.code, detail.BuildCode != nil)
						}
						for _, want := range []string{
							"Segmented:          true",
							"HideLabel:          true",
							"HideLegend:         true",
							"HighlightSeriesID:  highlighted",
							"strings.TrimRight",
							"formatTokens(subtotal)",
							`FontFeatures("tnum")`,
							"style.TextColor(tok.Text.Muted), style.Strikethrough(true)",
						} {
							if !strings.Contains(src, want) {
								t.Fatalf("%s copyable source missing %q:\n%s", f.code, want, src)
							}
						}

						// Verify hovering a series row dims non-highlighted bars on the very first frame.
						s.BarSegmented.Forms[idx].Horizontal.Set(f.code == "BarChart-09")
						s.BarSegmented.Forms[idx].Reduced.Set(true)
						tt.Frame()
						tt.Frame()
						antMark, okAnt := tt.AccessNamed("Thu, Antigravity: 148K")
						codexRow, okRow := tt.AccessByRole(ui.RoleToggleButton, "Codex")
						if !okAnt || !okRow {
							t.Fatalf("%s missing Thu Antigravity mark (%v) or Codex toggle (%v)", f.code, okAnt, okRow)
						}
						beforeColor := tt.Image().RGBAAt(int(antMark.Bounds.X+antMark.Bounds.W/2), int(antMark.Bounds.Y+antMark.Bounds.H/2))
						tt.MoveTo(ui.Point{X: codexRow.Bounds.X + codexRow.Bounds.W/2, Y: codexRow.Bounds.Y + codexRow.Bounds.H/2})
						// MoveTo already paints the first frame after pointer entry.
						afterColor := tt.Image().RGBAAt(int(antMark.Bounds.X+antMark.Bounds.W/2), int(antMark.Bounds.Y+antMark.Bounds.H/2))
						if beforeColor == afterColor {
							t.Fatalf("%s hovering Codex series row did not dim Antigravity bar on first frame: color=%v", f.code, beforeColor)
						}
					}
				})
			}
		})
	}
}

func TestBarChartSegmentedCopiedUsage(t *testing.T) {
	var source strings.Builder
	source.WriteString(`package input_test
import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/style"
)
func TestCopiedBarSegmentedUsage(t *testing.T) {
	_ = slices.Equal[[]string]
`)
	for i := range barSegmentedIDs {
		code := fmt.Sprintf("BarChart-%02d", 8+i)
		src := compiledExample(code)
		if strings.Contains(src, ", }}") {
			t.Fatalf("%s single-line Values slice kept trailing comma-space:\n%s", barSegmentedIDs[i], src)
		}
		fmt.Fprintf(&source, "\tt.Run(%q, func(t *testing.T) {\n", barSegmentedIDs[i])
		if i == 0 {
			source.WriteString("\t\tvar model struct { Publish func(chart.BarChartSnapshot) error; SetSeriesVisible func(string, bool) bool }\n")
		} else {
			source.WriteString("\t\tvar model struct { Chart chart.BarChartState; Initialized bool }\n")
		}
		source.WriteString("\t\ttt := ui.NewTester(func() {\n")
		source.WriteString(src + "\n")
		source.WriteString("\t\t}, 640, 420)\n\t\ttt.Frame()\n")
		if i == 0 {
			source.WriteString("\t\tif err := model.Publish(chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: \"day-07\", Label: \"Mon\"}}, Series: []chart.BarChartSeries{{ID: \"grok\", Label: \"Grok\", Values: []float64{2000}}}}); err != nil { t.Fatal(err) }\n\t\ttt.Frame()\n\t\tif !tt.HasText(\"2K\") { t.Fatalf(\"copied BarChart-08 did not sync legend: %v\", tt.Texts()) }\n")
		}
		source.WriteString("\t\ttt.Close()\n\t})\n")
	}
	source.WriteString("}\n")
	testCopiedUsage(t, source.String(), "TestCopiedBarSegmentedUsage")
}

func TestBarSegmentedLiveLegendAndRange(t *testing.T) {
	for i := range barSegmentedIDs {
		t.Run(barSegmentedIDs[i], func(t *testing.T) {
			var d barSegmentedDemo
			tt := newGalleryTester(t, func() { renderBarSegmented(i, &d, false) }, 760, 880, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			click("14D")
			if !tt.HasText("3.56M") || !tt.HasText("388K") {
				t.Fatalf("14D readings: %v", tt.Texts())
			}
			click("Grok")
			if d.Chart.SeriesVisible("grok") || tt.HasText("3.56M") {
				t.Fatalf("series visibility: %v", tt.Texts())
			}
			click("7D")
			if d.Chart.SeriesVisible("grok") || tt.HasText("1.93M") {
				t.Fatal("period change lost series visibility")
			}
			click("Grok")
			if !tt.HasText("1.93M") {
				t.Fatalf("7D readings: %v", tt.Texts())
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			mark, ok := tt.AccessNamed("Thu, Antigravity: 148K")
			if !ok || mark.Offscreen || mark.Bounds.W <= 0 || mark.Bounds.H <= 0 {
				t.Fatalf("missing visible mark: %+v", mark)
			}
			p := mark.Bounds.Center()
			before := tt.Image().RGBAAt(int(p.X), int(p.Y))
			if err := tt.Hover("Codex"); err != nil {
				t.Fatal(err)
			}
			if tt.Image().RGBAAt(int(p.X), int(p.Y)) == before {
				t.Fatal("highlight missing on pointer entry")
			}
		})
	}
}

func TestBarSegmentedSeriesTotalDuringMotion(t *testing.T) {
	for i := range barSegmentedIDs {
		t.Run(barSegmentedIDs[i], func(t *testing.T) {
			var d barSegmentedDemo
			tt := newGalleryTester(t, func() { renderBarSegmented(i, &d, false) }, 760, 880)
			mustClick(t, tt, "14D")
			mustClick(t, tt, "Grok")
			if d.Chart.SeriesVisible("grok") || !tt.HasExactText("3.17M") || tt.HasText("3.56M") {
				t.Fatalf("unexpected reading after hiding a series: %v", tt.Texts())
			}
			mustClick(t, tt, "Grok")
			if !d.Chart.SeriesVisible("grok") || !tt.HasExactText("3.56M") || tt.HasText("3.17M") {
				t.Fatalf("unexpected reading after restoring a series: %v", tt.Texts())
			}
		})
	}
}

func TestBarSegmentedFilteredScopeSummary(t *testing.T) {
	for _, tc := range []struct {
		route string
		code  string
	}{
		{"#components/BarChart-08", "BarChart-08"},
		{"#components/BarChart-09", "BarChart-09"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			for _, width := range []float32{390, 1280} {
				t.Run(fmt.Sprintf("%.0f", width), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.RestoreBrowserLocation(tc.route)
					tt := newGalleryTester(t, s.View, width, 1280, ui.TesterOptions{ReduceMotion: true})
					tt.SetLocale("en")
					tt.Frame()

					enTotal := barCopy("en", "SegmentedTotal")
					enFive := galleryText("en", "barSegmentedSelectedScope", map[string]any{"count": 5, "total": 5})
					enFour := galleryText("en", "barSegmentedSelectedScope", map[string]any{"count": 4, "total": 5})
					enThree := galleryText("en", "barSegmentedSelectedScope", map[string]any{"count": 3, "total": 5})
					if tt.HasText(enTotal) || tt.HasText(enFive) || tt.HasText(enFour) {
						t.Fatalf("unfiltered state must not show filtered scope tags: %v", tt.Texts())
					}

					mustClick(t, tt, "14D")
					tt.Frame()
					codexBefore, okBefore := tt.AccessByRole(ui.RoleToggleButton, "Codex")
					if !okBefore {
						t.Fatal("missing Codex series toggle")
					}

					mustClick(t, tt, "Codex")
					tt.Frame()
					if !tt.HasText("2.52M") || !tt.HasText(enTotal) || !tt.HasText(enFour) {
						t.Fatalf("filtered state missing selected total/count tags: %v", tt.Texts())
					}
					codexAfter, okAfter := tt.AccessByRole(ui.RoleToggleButton, "Codex")
					totalBounds, okTotal := tt.Find(enTotal)
					countBounds, okCount := tt.Find(enFour)
					metricBounds, okMetric := tt.Find("2.52M")
					_, totalVisible := tt.AccessNamed(enTotal)
					_, countVisible := tt.AccessNamed(enFour)
					if !okAfter || !okTotal || !okCount || !okMetric || !codexBefore.Checked || codexAfter.Checked || !totalVisible || !countVisible {
						t.Fatalf("missing bounds after filter: codex=%v total=%v count=%v metric=%v", okAfter, okTotal, okCount, okMetric)
					}
					if totalBounds.W <= 0 || countBounds.W <= 0 || totalBounds.X+totalBounds.W > countBounds.X && totalBounds.Y+totalBounds.H > countBounds.Y {
						t.Fatalf("filtered tags degenerate or overlapping: total=%+v count=%+v", totalBounds, countBounds)
					}
					if totalBounds.X+totalBounds.W > width || countBounds.X+countBounds.W > width {
						t.Fatalf("filtered tags overflowed viewport width=%.0f: total=%+v count=%+v", width, totalBounds, countBounds)
					}
					if totalBounds.Y+totalBounds.H > codexAfter.Bounds.Y || metricBounds.Y+metricBounds.H > codexAfter.Bounds.Y {
						t.Fatalf("filtered tags expected in metric header above series list: total=%+v codex=%+v", totalBounds, codexAfter.Bounds)
					}
					if width >= 1280 && codexBefore.Bounds.Y != codexAfter.Bounds.Y {
						t.Fatalf("filtered tags shifted series list vertically at desktop width: before=%+v after=%+v", codexBefore.Bounds, codexAfter.Bounds)
					}

					tt.SetLocale("zh-Hans")
					tt.Frame()
					zhTotal := barCopy("zh-Hans", "SegmentedTotal")
					zhFour := galleryText("zh-Hans", "barSegmentedSelectedScope", map[string]any{"count": 4, "total": 5})
					if !tt.HasText(zhTotal) || !tt.HasText(zhFour) {
						t.Fatalf("zh-Hans filtered state missing scope tags: %v", tt.Texts())
					}

					tt.SetLocale("en")
					tt.Frame()
					mustClick(t, tt, "Grok")
					tt.Frame()
					if !tt.HasText(enTotal) || !tt.HasText(enThree) {
						t.Fatalf("filtering second series did not update count: %v", tt.Texts())
					}
					mustClick(t, tt, "7D")
					tt.Frame()
					if !tt.HasText(enTotal) || !tt.HasText(enThree) {
						t.Fatalf("range switch lost filtered scope summary: %v", tt.Texts())
					}

					mustClick(t, tt, "Codex")
					mustClick(t, tt, "Grok")
					tt.Frame()
					restored, ok := tt.AccessByRole(ui.RoleToggleButton, "Codex")
					_, totalRemains := tt.AccessNamed(enTotal)
					_, countRemains := tt.AccessNamed(enThree)
					if !ok || !restored.Checked || totalRemains || countRemains || tt.HasText(enTotal) || tt.HasText(enFive) || tt.HasText(enThree) {
						t.Fatalf("restoring all series did not hide filtered tags: %v", tt.Texts())
					}
				})
			}
		})
	}
}

func TestSegmentedLastLegendStaysInPlace(t *testing.T) {
	var d barSegmentedDemo
	tt := newGalleryTester(t, func() { renderBarSegmented(1, &d, false) }, 760, 880, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	for _, series := range barSegmentedFixture(barSegmentedRange7D, false, false, "zh-Hans").Series[1:] {
		label := series.Label
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	label := barSegmentedSeeds[0].label
	before, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	after, ok := tt.AccessByRole(ui.RoleToggleButton, label)
	if !ok || before.Bounds.Y != after.Bounds.Y {
		t.Fatalf("last legend shifted from %v to %v", before, after)
	}
}

func TestSegmentedMiddleReadingKeepsLegendStill(t *testing.T) {
	var d barSegmentedDemo
	tt := newGalleryTester(t, func() { renderBarSegmented(1, &d, false) }, 760, 880, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	before, ok := tt.AccessByRole(ui.RoleToggleButton, barSegmentedSeeds[1].label)
	if !ok {
		t.Fatal(tt.Texts())
	}
	mark, ok := tt.AccessNamed("周四, " + barSegmentedSeeds[1].label + ": 118K")
	if !ok {
		t.Fatal("missing middle bar")
	}
	tt.MoveTo(mark.Bounds.Center())
	tt.Frame()
	after, ok := tt.AccessByRole(ui.RoleToggleButton, barSegmentedSeeds[1].label)
	if !ok || before.Bounds.Y != after.Bounds.Y {
		t.Fatalf("inspecting middle category moved legend from %v to %v", before, after)
	}
}

func TestSegmentedLegendFollowsLanguage(t *testing.T) {
	var d barSegmentedDemo
	tt := newGalleryTester(t, func() { renderBarSegmented(1, &d, false) }, 760, 880, ui.TesterOptions{ReduceMotion: true})
	tt.Frame()
	tt.SetLocale("en")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, barSegmentedCopy("en", "Other")); !ok {
		t.Fatal(tt.Texts())
	}
}
