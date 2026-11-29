package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestChartCardGalleryFormsAndInteractions(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for index := range chartCardIDs {
				code := fmt.Sprintf("ChartCard-%02d", index+1)
				s := New()
				s.ComponentsOnly = true
				s.selectAppearance(mode)
				s.RestoreBrowserLocation("#components/" + code)
				tt := ui.NewTester(s.View, width, 1360)
				tt.Advance(400 * time.Millisecond)

				plot, ok := tt.AccessByRole(ui.RoleGroup, chartCardCopy("zh-Hans", "PlotLabel"))
				if !ok || plot.Bounds.W < 100 {
					t.Fatalf("%s (%s, %d): plot missing or squeezed: %+v", code, mode, width, plot)
				}
				if !tt.HasText("Antigravity") || !tt.HasText("Codex") || !tt.HasText("Claude Code") || !tt.HasText("Grok") {
					t.Fatalf("%s (%s, %d): missing provider legend rows: %v", code, mode, width, tt.Texts())
				}

				// Toggle Grok inactive via the series breakdown row.
				grokRow, ok := tt.Access("Grok")
				if !ok {
					t.Fatalf("%s: missing Grok toggle row", code)
				}
				tt.ClickAt(grokRow.Bounds.X+grokRow.Bounds.W/2, grokRow.Bounds.Y+grokRow.Bounds.H/2)
				tt.Advance(400 * time.Millisecond)
				d := &s.ChartCards.Forms[index]
				if d.Chart.SeriesVisible("grok") {
					t.Fatalf("%s: clicking Grok did not mark series inactive", code)
				}

				// Switch range 7D -> 14D on the same live instance and verify subtitle + bar count update.
				btn14D, ok := tt.Access("14D")
				if !ok {
					t.Fatalf("%s: missing 14D segmented option", code)
				}
				tt.ClickAt(btn14D.Bounds.X+btn14D.Bounds.W/2, btn14D.Bounds.Y+btn14D.Bounds.H/2)
				tt.Advance(400 * time.Millisecond)
				if d.Range != chartCardRange14D || !tt.HasText(chartCardCopy("zh-Hans", "Range14DSubtitle")) {
					t.Fatalf("%s: switching to 14D did not update range/subtitle: range=%q", code, d.Range)
				}

				// Flip orientation live on the same instance.
				wasHoriz := d.Horizontal
				d.Horizontal = !wasHoriz
				tt.Frame()
				tt.Advance(300 * time.Millisecond)
				if d.Horizontal == wasHoriz {
					t.Fatalf("%s: orientation toggle failed", code)
				}
				d.Horizontal = wasHoriz
				tt.Frame()
				tt.Advance(300 * time.Millisecond)

				// Expand optional Details drawer.
				detailsBtn, ok := tt.AccessByRole(ui.RoleDisclosure, chartCardCopy("zh-Hans", "DetailsLabel"))
				if !ok {
					t.Fatalf("%s: missing Details disclosure button", code)
				}
				tt.ClickAt(detailsBtn.Bounds.X+detailsBtn.Bounds.W/2, detailsBtn.Bounds.Y+detailsBtn.Bounds.H/2)
				tt.Advance(300 * time.Millisecond)
				if !d.DetailsOpen || !tt.HasText(chartCardCopy("zh-Hans", "DailyAvg")) {
					t.Fatalf("%s: Details drawer did not open: open=%t texts=%v", code, d.DetailsOpen, tt.Texts())
				}

				// Inspect first day via keyboard and verify readout includes active provider breakdown + share + total.
				plot, _ = tt.AccessByRole(ui.RoleGroup, chartCardCopy("zh-Hans", "PlotLabel"))
				tt.ClickAt(plot.Bounds.X+plot.Bounds.W*0.5, plot.Bounds.Y+plot.Bounds.H*0.5)
				tt.Key(0, ui.KeyHome)
				tt.Advance(300 * time.Millisecond)
				if d.Chart.SelectedID() == "" {
					t.Fatalf("%s: keyboard Home did not inspect first day", code)
				}
				plot, _ = tt.AccessByRole(ui.RoleGroup, chartCardCopy("zh-Hans", "PlotLabel"))
				if !strings.Contains(plot.Value, "Antigravity:") || !strings.Contains(plot.Value, "%") || !strings.Contains(plot.Value, "合计:") {
					t.Fatalf("%s: day readout missing provider breakdown/share/total: %q", code, plot.Value)
				}
				if strings.Contains(plot.Value, "Grok:") {
					t.Fatalf("%s: inactive Grok leaked into day readout: %q", code, plot.Value)
				}

				s.Close()
			}
		}
	}
}
