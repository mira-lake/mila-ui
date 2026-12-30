package gallery

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPieChartGalleryFormsAndNativeLayouts(t *testing.T) {
	dir := os.Getenv("MILA_PIE_CAPTURE")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []int{390, 1280} {
			for index := range pieChartIDs {
				s := New()
				s.ComponentsOnly = true
				s.selectAppearance(mode)
				s.RestoreBrowserLocation(fmt.Sprintf("#components/PieChart-%02d", index+1))
				tt := newGalleryTester(t, s.View, float32(width), 1100)
				tt.Advance(400 * time.Millisecond)
				plot, ok := tt.AccessByRole(ui.RoleGroup, pieCopy("zh-Hans", "ChartLabel"))
				if !ok || plot.Bounds.W < 200 || plot.Bounds.H < 250 {
					t.Fatal("native pie squeezed", index, width, plot)
				}
				formCode := fmt.Sprintf("PieChart-%02d", index+1)
				if detail := s.pieChartSections(index); detail.BuildCode != nil || detail.resolveCode() != compiledExample(formCode) {
					t.Fatalf("%s expected static compiled example, dynamic=%v", formCode, detail.BuildCode != nil)
				}
				keys := "Keys"
				if index == 3 {
					keys = "LinkKeys"
				}
				description := pieCopy("zh-Hans", keys)
				if _, visible := tt.Find(description); !visible || plot.Description != description {
					t.Fatalf("%s %d, form %d: keyboard description not visible and accessible", mode, width, index+1)
				}
				if dir != "" {
					captureBar(t, tt, dir, fmt.Sprintf("pie-%02d-%s-%d", index+1, mode, width))
				}
				if index == 2 || index == 3 {
					r := plot.Bounds
					tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
					tt.Key(0, ui.KeyHome)
					d := &s.PieCharts.Forms[index]
					if d.SelectedID.Peek() != "" || !tt.HasText("42.0%") {
						t.Fatal("reading selected a category or share missing", tt.Texts())
					}
					if index == 3 {
						tt.Key(0, ui.KeyEnter)
						if d.SelectedID.Peek() != "model-0" || tt.HasText("28 kToken") {
							t.Fatal("category details not filtered", tt.Texts())
						}
					}
					if dir != "" {
						captureBar(t, tt, dir, fmt.Sprintf("read-%02d-%s-%d", index+1, mode, width))
					}
					d.Reversed.Set(true)
					tt.Frame()
					if d.Chart.InspectedID() != "model-0" || (index == 3 && d.SelectedID.Peek() != "model-0") {
						t.Fatal("reordering replaced original identity")
					}
				}
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestPieChartUnknownZeroFailedRefreshSamples(t *testing.T) {
	dir := os.Getenv("MILA_PIE_CAPTURE")
	for _, test := range []struct {
		name          string
		missing, zero bool
		mode          int
		expected      string
	}{
		{"missing", true, false, 0, "组成比例未知"},
		{"zero", false, true, 0, "总量为 0"},
		{"failed", false, false, 2, "刷新失败"},
		{"loading", false, false, 1, "正在读取数据"},
	} {
		s := New()
		s.ComponentsOnly, s.Dark = true, true
		s.RestoreBrowserLocation("#components/PieChart-03")
		d := &s.PieCharts.Forms[2]
		d.init()
		d.Missing.Set(test.missing)
		d.Zero.Set(test.zero)
		d.Mode.Set(test.mode)
		tt := newGalleryTester(t, s.View, 390, 1100)
		tt.Advance(400 * time.Millisecond)
		if !tt.HasText(test.expected) {
			t.Fatal(test.name, tt.Texts())
		}
		if dir != "" {
			captureBar(t, tt, dir, test.name)
		}
		tt.Close()
		s.Close()
	}
}

func TestPieChartSourceMatchesConfiguration(t *testing.T) {
	s := New()
	defer s.Close()
	for i := range pieChartIDs {
		code := fmt.Sprintf("PieChart-%02d", i+1)
		detail := s.pieChartSections(i)
		source := detail.resolveCode()
		want := compiledExample(code)
		if detail.BuildCode != nil || source != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if !strings.Contains(source, fmt.Sprintf("Donut:       %t,", i > 0)) ||
			!strings.Contains(source, fmt.Sprintf("ShowTotal:   %t,", i >= 2)) ||
			strings.Contains(source, "OnActivate:") != (i == 3) {
			t.Fatalf("usage does not match form %s:\n%s", code, source)
		}
		d := &s.PieCharts.Forms[i]
		d.Missing.Set(true)
		d.Reduced.Set(true)
		d.Reversed.Set(true)
		d.Mode.Set(3)
		if got := s.pieChartSections(i); got.BuildCode != nil || got.resolveCode() != want {
			t.Fatalf("%s compiled example drifted after settings change", code)
		}
	}
}

func TestPieChart03HideReadoutToggle(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/PieChart-03")
			tt := newGalleryTester(t, s.View, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			d := &s.PieCharts.Forms[2]
			if d.HideReadout.Peek() {
				t.Fatal("PieChart-03 HideReadout should default to false")
			}
			if !tt.HasText("100 kToken") {
				t.Fatalf("PieChart-03 bottom readout missing by default: %v", tt.Texts())
			}
			want := compiledExample("PieChart-03")
			if !strings.Contains(want, "HideReadout: false,") {
				t.Fatalf("PieChart-03 default compiled example missing HideReadout: false:\n%s", want)
			}

			hide := chartControl(t, tt, pieCopy(locale, "HideReadout"))
			tt.ClickAt(hide.Bounds.Center())
			tt.Frame()
			if !d.HideReadout.Peek() {
				t.Fatal("clicking HideReadout checkbox did not set d.HideReadout=true")
			}
			if tt.HasText("100 kToken") {
				t.Fatalf("PieChart-03 still rendered bottom readout after enabling HideReadout: %v", tt.Texts())
			}
			if detail := s.pieChartSections(2); detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("PieChart-03 compiled example drifted after toggling HideReadout")
			}
			if after := chartControl(t, tt, hide.Name); after.Bounds != hide.Bounds || !tt.HasExactText("100") {
				t.Fatalf("hiding the strip moved the switch or lost the center total: %+v", after)
			}
			tt.ClickAt(hide.Bounds.Center())
			tt.Frame()
			if d.HideReadout.Peek() || d.Disabled.Peek() || !tt.HasText("100 kToken") {
				t.Fatal("repeating the toggle did not restore the readout with interaction enabled")
			}
		})
	}
}

func TestPieChart04DetailSourceAndPaletteOrder(t *testing.T) {
	src := compiledExample("PieChart-04")
	for _, want := range []string{
		"dotColor := theme.Color(func(tok *theme.Tokens) style.Color",
		"ui.For(ids.Get,",
		"return tok.Chart.Series[r.slot%len(tok.Chart.Series)]",
		"ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Background(dotColor)",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("PieChart-04 compiled example missing %q:\n%s", want, src)
		}
	}
	if strings.Index(src, `"model-0"`) > strings.Index(src, `"model-3"`) {
		t.Fatalf("expected canonical order to place model-0 before model-3:\n%s", src)
	}
}

func TestPieChartDetailRowsFollowSource(t *testing.T) {
	tok := theme.TokensPtrFor(ui.LightTheme())
	items := []chart.PieChartItem{
		{ID: "model-11", Label: "Wrapped", Value: 20},
		{ID: "external", Label: "Missing", Value: math.NaN()},
		{ID: "model--1", Label: "Negative", Value: 0},
	}
	slots := map[string]int{"model-11": len(tok.Chart.Series) + 3}
	for i, item := range items {
		wantSlot := []int{3, 1, 2}[i]
		rows := pieDetailRows(items, slots, item.ID, "en")
		if len(rows) != 1 || rows[0].label != item.Label || rows[0].color(tok) != tok.Chart.Series[wantSlot] {
			t.Fatalf("%s: detail color or source index changed under selection: %+v", item.ID, rows)
		}
		if i == 1 && rows[0].value != pieCopy("en", "MissingValue") {
			t.Fatal("missing value lost its placeholder")
		}
	}

	var d pieChartDemo
	d.init()
	tt := newGalleryTester(t, func() { d.details() }, 680, 480)
	tt.SetLocale("en")
	check := func(name string, want bool) {
		t.Helper()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleGroup, name); ok != want {
			t.Fatalf("row %q present = %t, want %t", name, ok, want)
		}
	}
	check("Sol · 42 kToken", true)
	d.Update.Set(1)
	d.Reversed.Set(true)
	check("Sol · 48 kToken", true)
	check("Sol · 42 kToken", false)
	d.SelectedID.Set("model-1")
	check("Sol · 48 kToken", false)
	check("Astra · 22 kToken", true)
	d.SelectedID.Set("")
	check("Sol · 48 kToken", true)
}

// Legend and details share the slots of the first snapshot even after
// reordering. Test both possible starting orders in the same live view.
func TestPieChartSlotsMatchLegend(t *testing.T) {
	for _, reversed := range []bool{false, true} {
		t.Run(fmt.Sprintf("reversed=%t", reversed), func(t *testing.T) {
			var d pieChartDemo
			d.init()
			d.Reversed.Set(reversed)
			d.Reduced.Set(true)
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill)).Children(func() { renderPieChart(3, &d, false) })
			}, 700, 720)
			initial := pieFixture(0, false, false, reversed)
			palette := theme.TokensPtrFor(ui.LightTheme()).Chart.Series
			for _, order := range []bool{reversed, !reversed} {
				d.Reversed.Set(order)
				tt.Frame()
				img := tt.Image()
				for slot, item := range initial.Items {
					tone := palette[slot]
					want := color.RGBA{tone.R, tone.G, tone.B, tone.A}
					legend, ok := tt.AccessByRole(ui.RoleToggleButton, item.Label)
					if !ok {
						t.Fatalf("missing legend for %s", item.Label)
					}
					row, ok := tt.AccessByRole(ui.RoleGroup, fmt.Sprintf("%s · %.0f kToken", item.Label, item.Value))
					if !ok {
						t.Fatalf("missing row for %s", item.Label)
					}
					for name, b := range map[string]ui.Rect{"legend": legend.Bounds, "detail": row.Bounds} {
						matches := 0
						for x := int(b.X); x < int(b.X+min(b.W, 22)); x++ {
							if img.RGBAAt(x, int(b.Y+b.H/2)) == want {
								matches++
							}
						}
						if matches < 4 {
							t.Errorf("%s for %s, reversed=%t: expected slot %d, found %d pixels of %v in %v", name, item.Label, order, slot, matches, want, b)
						}
					}
				}
			}
		})
	}
}

func TestPieChartCopiedDetails(t *testing.T) {
	testCopiedUsage(t, `package input_test
import (
	"fmt"
	"math"
	"slices"
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedPieDetails(t *testing.T){
	_ = slices.Equal[[]string]
	model := struct {
		Selected *ui.Signal[string]
		Publish  func(chart.PieChartSnapshot) error
	}{Selected: ui.NewSignal("")}
	tt:=ui.NewTester(func(){
		ui.Column().Style(style.Width(style.Fill)).Children(func(){
			`+compiledExample("PieChart-04")+`
		})
	},700,720)
	defer tt.Close()
	tt.Frame()
	checkColor := func(label, val string, want style.Color) {
		t.Helper()
		legend, ok := tt.AccessByRole(ui.RoleToggleButton, label)
		if !ok { t.Fatalf("missing %s legend", label) }
		value, ok := tt.Find(val)
		if !ok { t.Fatalf("missing %s value", val) }
		for _, pt := range []ui.Point{{X: legend.Bounds.X+12, Y: legend.Bounds.Y+legend.Bounds.H/2}, {X: 4, Y: value.Y+value.H/2}} {
			p := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
			if p.R != want.R || p.G != want.G || p.B != want.B || p.A != want.A {
				t.Errorf("%s color mismatch at %v: got %v want %v", label, pt, p, want)
			}
		}
	}
	palette := theme.TokensPtrFor(ui.LightTheme()).Chart.Series
	checkColor("Sol", "42 kToken", palette[0])
	if err := model.Publish(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "model-1", Label: "Astra", Value: 28}, {ID: "model-0", Label: "Sol", Value: 84}}}); err != nil { t.Fatal(err) }
	tt.Frame()
	checkColor("Astra", "28 kToken", palette[1])
	explicit := style.Hex("#7c3aed")
	if err := model.Publish(chart.PieChartSnapshot{Items: []chart.PieChartItem{{ID: "model-1", Label: "Astra", Value: 35, Color: explicit}}}); err != nil { t.Fatal(err) }
	tt.Frame()
	checkColor("Astra", "35 kToken", explicit)
}
`, "TestCopiedPieDetails")
}

func TestPieChart04FilteredReadoutFollowsSelectionAndRestores(t *testing.T) {
	for _, tc := range []struct {
		locale string
		mode   theme.AppearanceMode
	}{
		{"zh-Hans", theme.AppearanceLight},
		{"en", theme.AppearanceDark},
		{"en", theme.AppearanceBlack},
	} {
		t.Run(fmt.Sprintf("%s/%s", tc.locale, tc.mode), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.selectAppearance(tc.mode)
			s.RestoreBrowserLocation("#components/PieChart-04")
			tt := newGalleryTester(t, s.View, 1280, 1100, reducedMotionTesterOptions)
			tt.SetLocale(tc.locale)
			tt.Frame()

			d := &s.PieCharts.Forms[3]
			plot, ok := tt.AccessByRole(ui.RoleGroup, pieCopy(tc.locale, "ChartLabel"))
			if !ok {
				t.Fatalf("missing plot in %s", tc.locale)
			}
			// The native center is the only inspection and visible-total readout.
			solLegend, ok := tt.AccessByRole(ui.RoleToggleButton, "Sol")
			if !ok || !tt.HasExactText("100") || tt.HasExactText("100 kToken") {
				t.Fatalf("unexpected unselected readings: %v", tt.Texts())
			}
			tt.MoveTo(solLegend.Bounds.Center())
			tt.Frame()
			if !tt.HasExactText("42") || tt.HasExactText(pieCopy(tc.locale, "Filtered")) {
				t.Fatalf("legend hover must only inspect Sol: %v", tt.Texts())
			}
			for _, total := range []string{"58", "100"} {
				tt.ClickAt(solLegend.Bounds.Center())
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				tt.Frame()
				if !tt.HasExactText(total) || d.SelectedID.Peek() != "" || tt.HasExactText(total+" kToken") {
					t.Fatalf("expected visible total %q after leaving legend: %v", total, tt.Texts())
				}
			}

			// Select Terra via keyboard on the plot, keeping keyboard focus intact.
			missing := chartControl(t, tt, lineCopy(tc.locale, "Missing"))
			r := plot.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if d.SelectedID.Peek() != "model-2" {
				t.Fatalf("selected = %q, want model-2", d.SelectedID.Peek())
			}
			if after := chartControl(t, tt, missing.Name); after.Bounds != missing.Bounds {
				t.Fatalf("filter moved settings from %v to %v", missing.Bounds, after.Bounds)
			}

			// Move pointer over Sol (3 o'clock on the donut ring) while Terra remains selected:
			// ring center follows hover, while bottom readout stays pinned on filtered Terra.
			solPt := ui.Point{X: r.X + r.W/2 + min(r.W, r.H)*0.36, Y: r.Y + r.H/2}
			tt.MoveTo(solPt)
			tt.Frame()
			if d.Chart.InspectedID() != "model-0" {
				t.Fatalf("pointer hover did not inspect Sol while Terra selected: inspected=%q", d.Chart.InspectedID())
			}
			if !tt.HasExactText("42") || !tt.HasText("42.0%") {
				t.Fatalf("donut center did not follow Sol hover: %v", tt.Texts())
			}
			if tt.HasText("42 kToken") {
				t.Fatalf("bottom readout duplicated hovered Sol instead of keeping filtered Terra: %v", tt.Texts())
			}
			// Keyboard navigation on the plot must still work without re-clicking.
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			if d.Chart.InspectedID() != "model-0" {
				t.Fatalf("plot lost keyboard focus after selection: inspected=%q", d.Chart.InspectedID())
			}

			filtered := pieCopy(tc.locale, "Filtered")
			statusLabel := "Terra · 18 kToken"
			status, ok := tt.AccessByRole(ui.RoleGroup, statusLabel)
			hint, found := tt.AccessByRole(ui.RoleStatus, filtered)
			if !found || hint.Bounds.Y < status.Bounds.Y || hint.Bounds.Y+hint.Bounds.H > status.Bounds.Y+status.Bounds.H {
				t.Fatalf("filter label is not in the selected detail row: %+v %+v", hint, status)
			}
			if !ok || status.Bounds.W <= 0 || status.Bounds.H <= 0 || status.Bounds.X < 0 || status.Bounds.X+status.Bounds.W > 1281 {
				t.Fatalf("missing or clipped filtered readout %q: %+v (texts=%v)", statusLabel, status, tt.Texts())
			}
			// Verify the filtered dot uses Terra's stable palette color (slot 2).
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}).Tokens()
			terraTone := tok.Chart.Series[2]
			wantDot := color.RGBA{terraTone.R, terraTone.G, terraTone.B, terraTone.A}
			dotMatches := 0
			img := tt.Image()
			for x := int(status.Bounds.X); x < int(status.Bounds.X+status.Bounds.W); x++ {
				if img.RGBAAt(x, int(status.Bounds.Y+status.Bounds.H/2)) == wantDot {
					dotMatches++
				}
			}
			if dotMatches < 4 {
				t.Fatalf("filtered readout missing Terra series dot %v in %+v (matches=%d)", wantDot, status.Bounds, dotMatches)
			}

			// Clear selection, then use Escape to return to the visible total.
			mustClick(t, tt, pieCopy(tc.locale, "Clear"))
			tt.Frame()
			if d.SelectedID.Peek() != "" {
				t.Fatalf("Clear did not reset SelectedID: %q", d.SelectedID.Peek())
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, filtered); ok {
				t.Fatalf("filtered readout lingered after clearing selection")
			}
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Key(0, ui.KeyHome)
			if d.Chart.InspectedID() == "" {
				t.Fatal("Home should begin inspection before Escape")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if d.Chart.InspectedID() != "" || !tt.HasExactText("100") || !tt.HasText("42 kToken") || !tt.HasText("28 kToken") {
				t.Fatalf("clearing selection did not restore total and full rows: %v", tt.Texts())
			}
		})
	}
}

func TestPieChart04ResizeFilteredDetails(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/PieChart-04")
	tt := newGalleryTester(t, s.View, 1440, 1130, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, pieCopy("en", "ChartLabel"))
	if !ok {
		t.Fatal("missing chart plot")
	}
	tt.ClickAt(plot.Bounds.Center())
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Resize(912, 1130)
	tt.Frame()
	d := &s.PieCharts.Forms[3]
	selected, ok := tt.AccessByRole(ui.RoleGroup, "Terra · 18 kToken")
	badge, shown := tt.AccessByRole(ui.RoleStatus, pieCopy("en", "Filtered"))
	if !ok || !shown || !selected.Bounds.Contains(badge.Bounds.Center()) || d.SelectedID.Peek() != "model-2" || tt.HasExactText("42 kToken") {
		t.Fatalf("lost category filter after resize: %+v, %+v", selected, badge)
	}
	target := chartControl(t, tt, lineCopy("en", "Mode2"))
	tt.ClickAt(chartControl(t, tt, pieCopy("en", "Clear")).Bounds.Center())
	tt.Frame()
	row := func(label string) ui.Rect {
		t.Helper()
		node, ok := tt.AccessByRole(ui.RoleGroup, label)
		if !ok || node.Offscreen {
			t.Fatalf("missing category row %q", label)
		}
		return node.Bounds
	}
	first, last := row("Sol · 42 kToken"), row("Luna · 12 kToken")
	if last.Y < first.Y+first.H || target.Bounds != chartControl(t, tt, target.Name).Bounds {
		t.Fatalf("restoring the second row changed the layout: %v %v", first, last)
	}
	checkChartTargets(t, tt, "en", 2, 2, 0)
	tt.ClickAt(chartControl(t, tt, barCopy("en", "Reverse")).Bounds.Center())
	tt.Frame()
	if row("Luna · 12 kToken") != first || row("Sol · 42 kToken") != last {
		t.Fatal("reversing the chart did not reorder the detail rows")
	}
}

func TestPieChart04DetailTracks(t *testing.T) {
	for _, tc := range []struct {
		lang        string
		base, width float32
	}{
		{"en", 14, 956},
		{"zh-Hans", 12, 616},
		{"en", 16, 592},
	} {
		t.Run(fmt.Sprintf("%s/%g", tc.lang, tc.base), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.setTypographyOptions(func(o *theme.TypographyOptions) { o.BaseSize = tc.base })
			s.RestoreBrowserLocation("#components/PieChart-04")
			var stage ui.Element
			var ctx *ui.Context
			s.Browser.documentStageProbe = func(id string, el ui.Element) {
				if id == "usage" {
					stage, ctx = el, ui.Current()
				}
			}
			tt := newGalleryTester(t, s.View, tc.width, 1130, reducedMotionTesterOptions)
			tt.SetLocale(tc.lang)
			tt.Frame()
			d := &s.PieCharts.Forms[3]
			typ := theme.TokensPtrFor(s.Appearance.Theme).Typography
			font := style.Of(style.Font(typ.UIFont), style.FontSize(typ.Body), style.FontFeatures("tnum"))
			for _, missing := range []bool{false, true} {
				d.Missing.Set(missing)
				tt.Frame()
				var first ui.Rect
				nodes := tt.AccessAll()
				for i, detail := range pieDetailRows(pieFixture(0, missing, false, false).Items, d.slots, "", tc.lang) {
					row, ok := tt.AccessByRole(ui.RoleGroup, detail.label+" · "+detail.value)
					r := row.Bounds
					var v ui.Rect
					for _, node := range nodes {
						if node.Role == ui.RoleText && node.Name == detail.value && r.Contains(node.Bounds.Center()) {
							v = node.Bounds
						}
					}
					if !ok || v.Empty() || v.X+v.W > r.X+r.W+0.1 || v.H > ctx.ShapeText(detail.value, font, 0).Height+0.1 {
						t.Fatalf("detail %q does not fit on one line: %v in %v", detail.value, v, r)
					}
					if i == 0 {
						first = r
					}
					if tc.base <= 14 && r.Y != first.Y || r.Y+r.H > stage.Bounds().Y+stage.Bounds().H {
						t.Fatalf("unexpected detail layout for %q: %v in %v", detail.label, r, stage.Bounds())
					}
				}
			}
		})
	}
}
