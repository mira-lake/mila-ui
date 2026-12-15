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

			mustClick(t, tt, pieCopy(locale, "HideReadout"))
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
		})
	}
}

func TestPieChart04DetailSourceAndPaletteOrder(t *testing.T) {
	src := compiledExample("PieChart-04")
	for _, want := range []string{
		"dotColor := theme.Color(func(tok *theme.Tokens) style.Color",
		"for slot, item := range snapshot.Items",
		"return tok.Chart.Series[slot%len(tok.Chart.Series)]",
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
	tt := newGalleryTester(t, func() { d.details("en") }, 680, 480)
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
							if tt.Image().RGBAAt(x, int(b.Y+b.H/2)) == want {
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
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedPieDetails(t *testing.T){
	model := struct {
		Chart       chart.PieChartState
		Selected    *ui.Signal[string]
		Initialized bool
	}{Selected: ui.NewSignal("")}
	tt:=ui.NewTester(func(){
		ui.Column().Style(style.Width(style.Fill)).Children(func(){
			`+compiledExample("PieChart-04")+`
		})
	},700,720)
	defer tt.Close()
	tt.Frame()
	legend,ok:=tt.AccessByRole(ui.RoleToggleButton,"Sol")
	if !ok {t.Fatal("missing Sol legend")}
	value,ok:=tt.Find("42 kToken")
	if !ok {t.Fatal("missing Sol value")}
	token:=theme.TokensPtrFor(ui.LightTheme()).Chart.Series[0]
	for _,pt:=range []ui.Point{{X:legend.Bounds.X+12,Y:legend.Bounds.Y+legend.Bounds.H/2},{X:4,Y:value.Y+value.H/2}} {
		p:=tt.Image().RGBAAt(int(pt.X),int(pt.Y))
		if p.R!=token.R || p.G!=token.G || p.B!=token.B || p.A!=token.A{t.Errorf("missing first palette color at %v, got %v",pt,p)}
	}
}
`, "TestCopiedPieDetails")
}
