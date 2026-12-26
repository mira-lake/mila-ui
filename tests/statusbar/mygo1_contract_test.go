package statusbar_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusBarDynamicThemedAndSymbolicColors(t *testing.T) {
	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	darkTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	blackTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	scopedTheme := ui.NewSignal(lightTheme)

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				statusbar.Bar([]statusbar.Segment{
					{ID: "s1", Status: "ok", Label: "API"},
					{ID: "s2", Status: "err", Label: "DB"},
				}, statusbar.Options{
					Label: prop.Str("Services"),
					Statuses: func() []statusbar.Status {
						return []statusbar.Status{
							{ID: "ok", Label: "Healthy", Color: s.Palette.Accent},
							{ID: "err", Label: "Down", Color: s.Palette.Danger},
						}
					},
					ShowLegend: true,
				})
			})
		})
	}, testkit.WithSize(460, 200))
	tt := h.Tester

	imgLight := tt.Image()
	scopedTheme.Set(darkTheme)
	tt.Frame()
	imgDark := tt.Image()
	if imgLight.Pix == nil || imgDark.Pix == nil {
		t.Fatal("missing rendered frames")
	}
	diffLightDark := 0
	for i := 0; i < len(imgLight.Pix) && i < len(imgDark.Pix); i += 4 {
		if imgLight.Pix[i] != imgDark.Pix[i] || imgLight.Pix[i+1] != imgDark.Pix[i+1] || imgLight.Pix[i+2] != imgDark.Pix[i+2] {
			diffLightDark++
		}
	}
	if diffLightDark == 0 {
		t.Fatal("dynamic ui.Themed switch from light to dark produced zero pixel changes")
	}

	scopedTheme.Set(blackTheme)
	tt.Frame()
	if !tt.HasText("Healthy") {
		t.Fatal("status bar legend missing after pure-black theme switch")
	}
}

func TestStatusBarStaticConstantClosures(t *testing.T) {
	insp := &statusbar.Inspection{}
	staticSegs := []statusbar.Segment{{ID: "a", Status: statusbar.Operational, Label: "Core"}}
	staticCounts := map[statusbar.StatusID]int{statusbar.Operational: 1}
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(4)).Children(func() {
				statusbar.Bar(func() []statusbar.Segment { return staticSegs }, statusbar.Options{
					Label:      prop.Str("Const bar"),
					Inspection: insp,
				})
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Counts:     func() map[statusbar.StatusID]int { return staticCounts },
					ShowCounts: true,
					Inspection: insp,
				})
			})
		})
	}, testkit.WithSize(460, 240))
	tt := h.Tester

	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Const bar"); !ok {
		t.Fatalf("expected constant-closure bar rendered, got access=%+v", tt.AccessAll())
	}
}

func TestStatusBarInPlaceSliceMutation(t *testing.T) {
	segsBacking := []statusbar.Segment{
		{ID: "seg-1", Status: statusbar.Operational, Label: "Alpha v1"},
	}
	segsSig := ui.NewSignalFunc(segsBacking, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			statusbar.Bar(segsSig, statusbar.Options{
				Label:      prop.Str("DynamicBar"),
				ShowLegend: true,
				ShowCounts: true,
			})
		})
	}, testkit.WithSize(420, 200))
	tt := h.Tester

	segsBacking[0].Status = statusbar.Outage
	segsBacking[0].Label = "Alpha v2"
	segsSig.Set(segsBacking)
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.HasText("Alpha v2") {
		t.Fatalf("in-place segment slice mutation did not propagate to Bar tooltip: %v", tt.Texts())
	}
}

func TestStatusBarSubtreeRTLAndZeroIdleFrames(t *testing.T) {
	reduceSig := ui.NewSignal(false)
	disSig := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().
			Direction(ui.RightToLeft).
			Disabled(disSig).
			Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).
			Children(func() {
				theme.WithReducedMotion(reduceSig, func() {
					statusbar.Bar([]statusbar.Segment{
						{ID: "1", Status: statusbar.Operational},
						{ID: "2", Status: statusbar.Degraded},
					}, statusbar.Options{
						Label: prop.Str("History"),
					})
				})
			})
	}, testkit.WithSize(420, 160))
	tt := h.Tester

	reduceSig.Set(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("ReduceMotion left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	reduceSig.Set(false)
	disSig.Set(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("Disabled ancestor left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	disSig.Set(false)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("WindowHidden left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	tt.SetWindowHidden(false)
	tt.SetWindowActive(false)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("inactive window left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestBarLegendDynamicOnInspectionSwapCancelsInFlightPress(t *testing.T) {
	inspA := &statusbar.Inspection{}
	inspB := &statusbar.Inspection{}
	inspSig := ui.NewSignal(inspA)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.DynamicOn(inspSig.Get, func(insp *statusbar.Inspection) {
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Inspection: insp,
				})
			})
		})
	}, testkit.WithSize(460, 140))
	tt := h.Tester

	lbl := statusbar.DefaultStatuses()[0].Label
	r, ok := tt.Find(lbl)
	if !ok {
		t.Fatalf("legend pill %q not found", lbl)
	}
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	// Pointer press under A -> remount to B via DynamicOn -> release: must not pin B or A.
	tt.MoveTo(pt)
	tt.Press(pt, 0)
	inspSig.Set(inspB)
	tt.Frame()
	tt.Release(pt)
	if inspA.Pinned() != "" || inspB.Pinned() != "" {
		t.Fatalf("A->B remount leaked press: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}

	// Fresh independent click under B pins B cleanly.
	if err := tt.Click(lbl); err != nil {
		t.Fatal(err)
	}
	if inspA.Pinned() != "" || inspB.Pinned() != statusbar.Operational {
		t.Fatalf("fresh click after remount failed: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}
}

func TestStatusBarDisabledContracts(t *testing.T) {
	t.Run("Legend", func(t *testing.T) {
		insp := &statusbar.Inspection{}
		lbl := statusbar.DefaultStatuses()[0].Label
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Inspection: insp,
				})
			},
			Trigger: func(h *testkit.Harness) {
				prev := insp.Pinned()
				if r, ok := h.Find(lbl); ok {
					h.ClickRect(r)
				}
				if insp.Pinned() != prev {
					fires++
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Bar", func(t *testing.T) {
		segs := []statusbar.Segment{
			{ID: "p1", Status: statusbar.Operational, Label: "Period One"},
			{ID: "p2", Status: statusbar.Degraded, Label: "Period Two"},
		}
		opened := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return statusbar.Bar(segs, statusbar.Options{Label: prop.Str("ContractBar")})
			},
			Trigger: func(h *testkit.Harness) {
				for _, n := range h.AccessAll() {
					if n.Role == ui.RoleGroup && len(n.Name) >= len("ContractBar") && n.Name[:len("ContractBar")] == "ContractBar" {
						h.MoveTo(ui.Point{X: n.Bounds.X + n.Bounds.W*0.75, Y: n.Bounds.Y + n.Bounds.H/2})
						h.Frame()
						if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
							opened++
						}
						h.MoveTo(ui.Point{X: 2, Y: 2})
						h.Advance(250 * time.Millisecond)
						h.Frame()
						return
					}
				}
			},
			Fires: func() int { return opened },
		})
	})
}

func TestStatusBarQueriesOutsideWindowAndLocalizedInsideWindow(t *testing.T) {
	if tone := statusbar.ResolveTone(nil, statusbar.Status{ID: statusbar.Outage, Tone: statusbar.ToneDanger}); tone.Mark.A == 0 {
		t.Fatalf("ResolveTone(nil) outside window returned transparent mark: %+v", tone)
	}
	outBarDefs := statusbar.DefaultStatuses()
	if len(outBarDefs) != 5 || outBarDefs[0].Label == "" {
		t.Fatalf("DefaultStatuses outside window = %+v", outBarDefs)
	}

	var winBarLabel string
	h := testkit.New(t, func() {
		ui.Button("ReadLocale").OnClick(func() {
			winBarLabel = statusbar.DefaultStatuses()[0].Label
		})
	}, testkit.WithSize(200, 120))
	h.Tester.SetLocale("en")
	if err := h.Tester.Click("ReadLocale"); err != nil {
		t.Fatal(err)
	}
	if winBarLabel != "Operational" || winBarLabel == outBarDefs[0].Label {
		t.Fatalf("en DefaultStatuses()[0].Label = %q (outside=%q), want %q", winBarLabel, outBarDefs[0].Label, "Operational")
	}
}

func TestBarCustomAccentTextThemeUpdateRefreshesBarAndLegendPixels(t *testing.T) {
	base := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	t1 := base
	t1.AccentText = s.RGB(20, 180, 90)
	t2 := base
	t2.AccentText = s.RGB(210, 40, 180)
	scoped := ui.NewSignal(&t1)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
					statusbar.Bar([]statusbar.Segment{
						{ID: "s1", Status: "custom", Label: "Slot 1"},
					}, statusbar.Options{
						Label: prop.Str("CustomPaletteBar"),
						Statuses: func() []statusbar.Status {
							return []statusbar.Status{
								{ID: "custom", Label: "CustomTone", Color: s.Palette.AccentText},
							}
						},
						ShowLegend: true,
					})
				})
			})
		})
	}, testkit.WithSize(360, 140))
	tt := h.Tester

	plot, ok := tt.AccessByRole(ui.RoleGroup, "CustomPaletteBar")
	if !ok {
		t.Fatal("bar plot missing")
	}
	pillRect, ok := tt.Find("CustomTone")
	if !ok {
		t.Fatal("legend pill missing")
	}
	barPt := ui.Point{X: plot.Bounds.X + plot.Bounds.W/2, Y: plot.Bounds.Y + plot.Bounds.H/2}

	sampleSwatch := func() [3]uint8 {
		img := tt.Image()
		// Find the most chromatic pixel inside the swatch area on the left of the legend pill.
		bestSat := -1
		var best [3]uint8
		for y := int(pillRect.Y) + 2; y < int(pillRect.Y+pillRect.H)-2; y++ {
			for x := int(pillRect.X) + 2; x < int(pillRect.X)+24; x++ {
				p := img.RGBAAt(x, y)
				mx := max(int(p.R), max(int(p.G), int(p.B)))
				mn := min(int(p.R), min(int(p.G), int(p.B)))
				if mx-mn > bestSat {
					bestSat = mx - mn
					best = [3]uint8{p.R, p.G, p.B}
				}
			}
		}
		return best
	}

	barBefore := tt.Image().RGBAAt(int(barPt.X), int(barPt.Y))
	swatchBefore := sampleSwatch()

	// Change ONLY AccentText while keeping mode, high-contrast, and all five status marks identical.
	scoped.Set(&t2)
	tt.Frame()
	tt.Frame()

	barAfter := tt.Image().RGBAAt(int(barPt.X), int(barPt.Y))
	swatchAfter := sampleSwatch()
	if barBefore == barAfter {
		t.Fatalf("bar segment pixel stayed stale after AccentText-only update: %v", barAfter)
	}
	if swatchBefore == swatchAfter {
		t.Fatalf("legend swatch pixel stayed stale after AccentText-only update: %v", swatchAfter)
	}
}

func TestBarTooltipFollowsPureVerticalMovement(t *testing.T) {
	spacerH := ui.NewSignal[float32](20)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
					return s.Height(spacerH.Get())
				}))
				statusbar.Bar([]statusbar.Segment{
					{ID: "p1", Status: statusbar.Operational, Label: "Period Alpha"},
					{ID: "p2", Status: statusbar.Degraded, Label: "Period Beta"},
				}, statusbar.Options{
					Label: prop.Str("VerticalTrackBar"),
				})
			})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	findBarPlot := func() ui.Rect {
		t.Helper()
		for _, n := range tt.Access().Nodes {
			if n.Role == ui.RoleGroup && len(n.Label) >= len("VerticalTrackBar") && n.Label[:len("VerticalTrackBar")] == "VerticalTrackBar" {
				return ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
			}
		}
		t.Fatal("bar plot missing")
		return ui.Rect{}
	}

	// Open period tooltip via keyboard focus (opens on latest segment "Period Beta").
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	plotBefore := findBarPlot()
	tipBefore, ok := tt.Find("Period Beta")
	if !ok {
		t.Fatal("period tooltip did not open on keyboard focus")
	}

	// Move bar strictly vertically (+90 DIP) without changing X, W, or H.
	spacerH.Set(110)
	tt.Frame()
	tt.Frame()

	plotAfter := findBarPlot()
	tipAfter, ok := tt.Find("Period Beta")
	if !ok {
		t.Fatal("period tooltip disappeared after vertical move")
	}
	dyPlot := plotAfter.Y - plotBefore.Y
	dyTip := tipAfter.Y - tipBefore.Y
	if math.Abs(float64(dyPlot-90)) > 1 {
		t.Fatalf("plot vertical delta = %.1f, want 90", dyPlot)
	}
	if math.Abs(float64(dyTip-dyPlot)) > 2 {
		t.Fatalf("tooltip did not follow pure vertical movement: plot dY=%.1f tooltip dY=%.1f (before=%+v after=%+v)", dyPlot, dyTip, tipBefore, tipAfter)
	}
}
