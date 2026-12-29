package statusbar_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInspectionKeyboardOverridesHover(t *testing.T) {
	var insp statusbar.Inspection
	host := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).OnShortcut(0, ui.KeyEscape, func() { host++ }).Children(func() {
			statusbar.Bar(sampleBarSegments(), statusbar.Options{Label: prop.Str("History"), Inspection: &insp, ShowLegend: true})
		})
	}, testkit.WithSize(600, 180), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.SettleFrames(2)
	plot := tt.MustAccessByRole(ui.RoleGroup, "History").Bounds
	mid := ui.Point{X: plot.X + plot.W/2, Y: plot.Y + plot.H/2}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.SettleFrames(2)
	tt.MustAccessByRole(ui.RoleTooltip, "")
	first := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(mid)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyLeft)
	tt.SettleFrames(2)
	if tip := tt.MustAccessByRole(ui.RoleTooltip, ""); !strings.Contains(tip.Name, "10:30") {
		t.Fatal(tip.Name)
	}
	row := int(plot.Y+plot.H) * tt.Image().Stride
	if !bytes.Equal(first[row:], tt.Image().Pix[row:]) {
		t.Error("legend disagrees with keyboard inspection")
	}
	insp.SetPinned(statusbar.Outage)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	mid.X++
	tt.MoveTo(mid)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok || insp.Pinned() != statusbar.Outage || host != 0 {
		t.Fatalf("dismiss inspection: %q pin=%q host=%d", tip.Name, insp.Pinned(), host)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if insp.Pinned() != "" || host != 0 {
		t.Fatalf("dismiss pin: pin=%q host=%d", insp.Pinned(), host)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if host != 1 {
		t.Fatal("host escape lost")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	tt.MustAccessByRole(ui.RoleTooltip, "")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	mid.X += plot.W / 4
	tt.MoveTo(mid)
	tt.Frame()
	tt.MustAccessByRole(ui.RoleTooltip, "")
}

func TestInspectionSourceLifetime(t *testing.T) {
	for _, mode := range []string{"empty", "drag", "overlay", "duplicate", "fade", "viewport"} {
		t.Run(mode, func(t *testing.T) {
			data := sampleBarSegments()
			if mode == "viewport" {
				data[2].Description = strings.Repeat("Service ", 20)
			}
			segs := ui.NewSignalFunc(data, nil)
			host := 0
			tt := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { host++ })
				statusbar.Bar(segs, statusbar.Options{Label: prop.Str("History")})
			}, testkit.WithSize(160, 140), testkit.WithReduceMotion(mode != "fade"))
			tt.MoveTo(ui.Point{X: 1, Y: 120})
			tt.SettleFrames(2)
			plot := tt.MustAccessByRole(ui.RoleGroup, "History").Bounds
			mid := ui.Point{X: plot.X + plot.W/2, Y: plot.Y + plot.H/2}
			tt.MoveTo(mid)
			tt.SettleFrames(2)
			tip := tt.MustAccessByRole(ui.RoleTooltip, "")
			if mode == "viewport" {
				if tip.Bounds.X+tip.Bounds.W > 160-theme.SpaceTight {
					t.Fatalf("outside viewport: %v", tip.Bounds)
				}
				return
			}
			if mode == "overlay" {
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				mid.X++
				tt.MoveTo(mid)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok || host != 0 {
					t.Fatal("overlay dismissal did not suppress the hovered segment")
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if host != 1 {
					t.Fatal("dismissed overlay blocked host")
				}
				return
			}
			if mode == "drag" {
				tt.Press(mid, 0)
				tt.Frame()
			}
			if mode == "empty" || mode == "drag" {
				segs.Set(nil)
				tt.Frame()
			}
			tt.MoveTo(ui.Point{X: 1, Y: 120})
			tt.Frame()
			if mode == "drag" {
				tt.Release(ui.Point{X: 1, Y: 120})
				tt.Frame()
			}
			if mode == "fade" {
				tt.Advance(90 * time.Millisecond)
				tt.MustAccessByRole(ui.RoleTooltip, "")
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if host != 1 {
					t.Fatal("fading tooltip intercepted Escape")
				}
				return
			}
			next := sampleBarSegments()
			if mode == "duplicate" {
				next[3] = next[2]
				next[2].Description = "Replacement"
			}
			segs.Set(next)
			tt.SettleFrames(2)
			if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatalf("stale tooltip %q", tip.Name)
			}
		})
	}
}

func TestInspectionPlotLeavesView(t *testing.T) {
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
			statusbar.Bar(sampleBarSegments(), statusbar.Options{ShowLegend: true})
			ui.Box().Style(s.Height(400))
		})
	}, testkit.WithSize(540, 160), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 1, Y: 140})
	tt.SettleFrames(2)
	tt.Key(0, ui.KeyTab)
	tt.SettleFrames(2)
	tt.MustAccessByRole(ui.RoleTooltip, "")
	scroll.ScrollTo(0, 32)
	tt.SettleFrames(2)
	if scroll.Y() < 28 {
		t.Fatalf("plot did not scroll out: offset %v", scroll.Y())
	}
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("offscreen plot retained %q", tip.Name)
	}
}

func TestInspectionIndependentLegend(t *testing.T) {
	var insp statusbar.Inspection
	segs := ui.NewSignalFunc(sampleBarSegments(), nil)
	dict := ui.NewSignalFunc([]statusbar.Status{{ID: "canary", Label: "Canary"}}, nil)
	reads, filters := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			statusbar.Bar(segs, statusbar.Options{Label: prop.Str("History"), Inspection: &insp, ShowLegend: true})
			statusbar.Legend(dict, statusbar.LegendOptions{Inspection: &insp, Counts: func() map[statusbar.StatusID]int { reads++; return nil }})
			ui.Effect(func() { insp.ActiveStatus(); insp.Pinned(); filters++ })
		})
	}, testkit.WithSize(600, 180))
	tt.MoveTo(ui.Point{X: 1, Y: 160})
	tt.SettleFrames(2)
	before := filters
	tt.MoveTo(ui.Point{X: 80, Y: 12})
	tt.Frame()
	tt.MustAccessByRole(ui.RoleTooltip, "")
	if filters != before {
		t.Error("reverse highlight invalidated filters")
	}
	if reads != 0 {
		t.Error("unused counts evaluated")
	}
	tt.MustClick("Canary")
	tt.Frame()
	next := sampleBarSegments()
	next[0].Status = statusbar.Degraded
	segs.Set(next)
	tt.Frame()
	if insp.Pinned() != "canary" {
		t.Fatal("data refresh cleared another legend's pin")
	}
	dict.Set(nil)
	tt.Frame()
	if insp.Pinned() != "" {
		t.Fatal("removed status stayed pinned")
	}
}

func TestInspectionReconcilesPinAfterLegendRemount(t *testing.T) {
	var insp statusbar.Inspection
	visible := ui.NewSignal(true)
	statuses := []statusbar.Status{{ID: "canary", Label: "Canary"}}
	tt := testkit.New(t, func() {
		ui.Show(visible, func() {
			statusbar.Legend(statuses, statusbar.LegendOptions{Inspection: &insp})
		})
	}, testkit.WithSize(320, 100))
	tt.SettleFrames(2)
	tt.MustClick("Canary")
	tt.Frame()
	if got := insp.Pinned(); got != "canary" {
		t.Fatalf("pin after click = %q, want canary", got)
	}

	visible.Set(false)
	tt.Frame()
	if got := insp.Pinned(); got != "canary" {
		t.Fatalf("unmount changed pin to %q before reconciliation", got)
	}

	statuses = []statusbar.Status{{ID: "stable", Label: "Stable"}}
	visible.Set(true)
	tt.SettleFrames(2)
	tt.MustAccessByRole(ui.RoleToggleButton, "Stable")
	if got := insp.Pinned(); got != "" {
		t.Fatalf("replacement legend retained missing status %q", got)
	}
}

func BenchmarkHistory(b *testing.B) {
	for _, mode := range []string{"hover", "refresh", "reduced"} {
		b.Run(mode, func(b *testing.B) {
			var insp statusbar.Inspection
			segs := make([]statusbar.Segment, 512)
			for i := range segs {
				segs[i] = sampleBarSegments()[i%5]
				segs[i].ID = fmt.Sprint(i)
			}
			sig := ui.NewSignalFunc(segs, nil)
			var root ui.Element
			tt := testkit.New(b, func() {
				root = ui.Column().Style(s.Width(s.Fill)).Children(func() {
					for range 8 {
						statusbar.Bar(sig, statusbar.Options{Inspection: &insp})
					}
				})
			}, testkit.WithSize(540, 260), testkit.WithReduceMotion(mode == "reduced"))
			tt.SettleFrames(2)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch mode {
				case "hover":
					tt.MoveTo(ui.Point{X: float32(30 + i%2*101), Y: 12})
				case "refresh":
					segs[0].Status = segs[1+i%2].Status
					sig.Set(segs)
				default:
					root.Repaint()
				}
				tt.Frame()
			}
		})
	}
}

func TestInspectionRehitsStationaryPointer(t *testing.T) {
	offset := ui.NewSignal(float32(10))
	h := testkit.New(t, func() {
		ui.Row().Children(func() {
			ui.Box().Style(s.Width(offset))
			ui.Box().Style(s.Width(400)).Children(func() {
				statusbar.Bar(sampleBarSegments(), statusbar.Options{Label: prop.Str("History")})
			})
		})
	}, testkit.WithSize(640, 160), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	plot := h.MustAccessByRole(ui.RoleGroup, "History").Bounds
	h.MoveTo(ui.Point{X: plot.X + plot.W/2, Y: plot.Y + plot.H/2})
	h.SettleFrames(2)
	if tip := h.MustAccessByRole(ui.RoleTooltip, ""); !strings.Contains(tip.Name, "10:20") {
		t.Fatal(tip.Name)
	}
	offset.Set(170)
	h.SettleFrames(4)
	if tip := h.MustAccessByRole(ui.RoleTooltip, ""); !strings.Contains(tip.Name, "10:00") {
		t.Fatalf("after plot shifted: %s", tip.Name)
	}
}

func TestInspectionSharedLegendPin(t *testing.T) {
	var insp statusbar.Inspection
	red := ui.NewSignalFunc([]statusbar.Status{{ID: "red", Label: "Red"}}, nil)
	blue := ui.NewSignalFunc([]statusbar.Status{{ID: "blue", Label: "Blue"}}, nil)
	h := testkit.New(t, func() {
		statusbar.Legend(red, statusbar.LegendOptions{Inspection: &insp})
		statusbar.Legend(blue, statusbar.LegendOptions{Inspection: &insp})
	})
	insp.SetPinned("blue")
	red.Set([]statusbar.Status{{ID: "red", Label: "New Red"}})
	h.Frame()
	if got := insp.Pinned(); got != "blue" {
		t.Fatalf("unrelated legend changed pin to %q", got)
	}
	blue.Set([]statusbar.Status{{ID: "green", Label: "Green"}})
	h.Frame()
	if got := insp.Pinned(); got != "" {
		t.Fatalf("retained removed pin %q", got)
	}
}

func TestInspectionSharedKeyboardDismiss(t *testing.T) {
	var insp statusbar.Inspection
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(20)).Children(func() {
			statusbar.Bar(sampleBarSegments()[2:3], statusbar.Options{Label: prop.Str("First"), Inspection: &insp})
			statusbar.Bar(sampleBarSegments()[:1], statusbar.Options{Label: prop.Str("Second"), Inspection: &insp})
			statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{Inspection: &insp})
		})
	}, testkit.WithSize(600, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	plot := h.MustAccessByRole(ui.RoleGroup, "First").Bounds
	h.MoveTo(ui.Point{X: plot.X + plot.W/2, Y: plot.Y + plot.H/2})
	h.SettleFrames(2)
	h.Key(0, ui.KeyTab)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.SettleFrames(2)
	if tip := h.MustAccessByRole(ui.RoleTooltip, ""); !strings.Contains(tip.Name, "10:00") {
		t.Fatal(tip.Name)
	}
	if _, ok := h.AccessByRole(ui.RoleGroup, "First"); !ok {
		t.Error("previous hover still owns the first bar's accessible segment")
	}
	insp.SetPinned(statusbar.Degraded)
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)
	if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); ok || insp.Pinned() != statusbar.Degraded {
		t.Fatalf("dismissed keyboard inspection: %s, pin %q", tip.Name, insp.Pinned())
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if insp.Pinned() != "" {
		t.Fatal("second Escape did not clear the pin")
	}
	h.MoveTo(ui.Point{X: plot.Center().X + 2, Y: plot.Center().Y})
	h.SettleFrames(2)
	if tip := h.MustAccessByRole(ui.RoleTooltip, ""); !strings.Contains(tip.Name, "10:20") {
		t.Fatalf("pointer did not resume inspection: %s", tip.Name)
	}
}

func TestInspectionSharedPinAcrossMounts(t *testing.T) {
	var insp statusbar.Inspection
	insp.SetPinned("blue")
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible, func() {
			statusbar.Legend([]statusbar.Status{{ID: "red", Label: "Red"}}, statusbar.LegendOptions{Inspection: &insp})
			statusbar.Legend([]statusbar.Status{{ID: "blue", Label: "Blue"}}, statusbar.LegendOptions{Inspection: &insp})
		})
	}, testkit.WithSize(320, 120))
	h.SettleFrames(2)
	if got := insp.Pinned(); got != "blue" {
		t.Errorf("lost initial pin: %q", got)
	}
	insp.Clear()
	h.Frame()
	h.MustClick("Blue")
	if got := insp.Pinned(); got != "blue" {
		t.Fatalf("click did not pin Blue: %q", got)
	}
	visible.Set(false)
	h.Frame()
	visible.Set(true)
	h.SettleFrames(2)
	if got := insp.Pinned(); got != "blue" {
		t.Errorf("lost remounted pin: %q", got)
	}
}
