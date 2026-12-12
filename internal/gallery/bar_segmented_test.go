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
						// Verify orientation checkbox flips live state and copyable source.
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
						src := s.BarSegmented.Forms[idx].source(idx, "en")
						for _, want := range []string{
							"Segmented: true",
							"HideLabel: true",
							"HideLegend: true",
							"HighlightSeriesIDFunc: highlighted",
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
	"strings"
	"testing"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/style"
)
func TestCopiedBarSegmentedUsage(t *testing.T) {
`)
	for i := range barSegmentedIDs {
		var d barSegmentedDemo
		src := d.source(i, "en")
		if strings.Contains(src, ", }}") {
			t.Fatalf("%s single-line Values slice kept trailing comma-space:\n%s", barSegmentedIDs[i], src)
		}
		setup, view, ok := strings.Cut(src, "\n\n// View (")
		if !ok {
			t.Fatalf("%s snippet missing setup/view split:\n%s", barSegmentedIDs[i], src)
		}
		fmt.Fprintf(&source, "\tt.Run(%q, func(t *testing.T) {\n", barSegmentedIDs[i])
		source.WriteString("\t\tvar model struct { Chart chart.BarChartState }\n")
		source.WriteString("\t\tif err := func() error {\n")
		source.WriteString(setup + "\n")
		source.WriteString("\t\t\ttt := ui.NewTester(func() {\n")
		source.WriteString("// View (" + view + "\n")
		source.WriteString("\t\t\t}, 640, 420)\n\t\t\ttt.Frame()\n\t\t\ttt.Close()\n")
		source.WriteString("\t\t\treturn nil\n\t\t}(); err != nil { t.Fatal(err) }\n\t})\n")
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
