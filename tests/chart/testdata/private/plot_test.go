package chart

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPlotReleaseSources(t *testing.T) {
	var r plotRelease
	r.press()
	if !r.enabled {
		t.Error("accessibility press rejected without raw events")
	}
	r.pressed = true
	r.press()
	if r.enabled {
		t.Error("physical release without enabled observation accepted")
	}
	r.observe(ui.InputEvent{Kind: ui.InputPointerUp, Canceled: true})
	if r.enabled {
		t.Error("accepted canceled release")
	}
	r.pressed = true
	r.press()
	r.observe(ui.InputEvent{Kind: ui.InputPointerUp})
	if !r.enabled {
		t.Error("rejected enabled physical release")
	}
}

func TestPlotDisplayFrameWake(t *testing.T) {
	ui.TakeTurn(t)
	wakes := 0
	var wakeAt time.Time
	var guard *plotMotion
	tt := ui.NewTester(func() {
		area := ui.Box().Style(style.Size(100))
		guard = bindTrendMotion(area, ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(motion.FramePace{}), func() {})
		guard.onWake = func() { wakes++; wakeAt = guard.ctx.Now() }
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if wakes == 0 {
				guard.next(p)
				guard.next(p)
			} else if !wakeAt.IsZero() {
				if !wakeAt.Equal(p.Now()) {
					t.Errorf("woke %s before paint", p.Now().Sub(wakeAt))
				}
				wakeAt = time.Time{}
			}
		})
	}, 100, 100)
	defer tt.Close()
	for range 4 {
		tt.Frame()
	}
	if wakes != 1 || guard.pacer.Pending() {
		t.Fatalf("display-paced wakes %d, pending timer %t", wakes, guard.pacer.Pending())
	}
}

func trendPaintFixture(t testing.TB) (*lineChartPaint, *LineChartState) {
	d := LineChartSnapshot{Points: []LineChartPoint{{ID: "p"}}}
	for i := range 24 {
		d.Series = append(d.Series, LineChartSeries{ID: fmt.Sprint(i), Values: []float64{1}})
	}
	var s LineChartState
	if err := s.Replace(d); err != nil {
		t.Fatal(err)
	}
	var m lineChartPaint
	m.prepare(time.Unix(1, 0), &s, []float32{.5}, chartcore.NewLinear(0, 2), true, nil)
	for k, v := range m.core.Series {
		v.Hidden = k%2 != 0
	}
	return &m, &s
}

func TestTrendSkipsHiddenTones(t *testing.T) {
	m, s := trendPaintFixture(t)
	tok := theme.Resolve(theme.AppearanceDark, false)
	m.resolveColors(nil, tok, s, paintutil.TokenStamp(tok))
	for k, v := range m.visuals {
		if m.core.Series[k].Hidden && v.tone != (theme.Tone{}) {
			t.Fatalf("computed hidden tone %d", k)
		}
		if !m.core.Series[k].Hidden && v.tone != chartDataTone(tok, v.color) {
			t.Fatalf("missing tone %d", k)
		}
	}
}

func TestTrendToneInvalidation(t *testing.T) {
	m, s := trendPaintFixture(t)
	light := theme.Resolve(theme.AppearanceLight, false)
	dark := theme.Resolve(theme.AppearanceDark, false)
	s.seriesColors[0] = dark.Chart.Series[0]
	for _, tok := range []*theme.Tokens{light, dark} {
		stamp := paintutil.TokenStamp(tok)
		m.resolveColors(nil, tok, s, stamp)
		if m.visuals[0].tone != chartDataTone(tok, s.seriesColors[0]) {
			t.Error("theme switch kept a stale tone")
		}
		s.seriesColors[0] = tok.Chart.Series[1]
		m.resolveColors(nil, tok, s, 0)
		m.resolveColors(nil, tok, s, stamp)
		if m.visuals[0].tone != chartDataTone(tok, s.seriesColors[0]) {
			t.Error("color change between inspections kept a stale tone")
		}
	}
}

func BenchmarkTrendPaintTones(b *testing.B) {
	m, s := trendPaintFixture(b)
	tok := theme.Resolve(theme.AppearanceDark, false)
	stamp := paintutil.TokenStamp(tok)
	for b.Loop() {
		m.resolveColors(nil, tok, s, stamp)
	}
}

func TestPlotReleaseAfterChildPress(t *testing.T) {
	ui.TakeTurn(t)
	var r plotRelease
	var childPress, plotPress bool
	tt := ui.NewTester(func() {
		area := ui.Box().Style(style.Size(100))
		r.bind(area)
		area.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				r.press()
				plotPress = true
			}
		})
		area.Children(func() {
			ui.Box().Style(style.Size(50)).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					childPress = true
				}
			})
		})
	}, 200, 200)
	defer tt.Close()
	tt.Frame()
	tt.Press(ui.Point{X: 25, Y: 25}, 0)
	tt.Release(ui.Point{X: 150, Y: 150})
	if !childPress || plotPress {
		t.Fatalf("child=%t plot=%t", childPress, plotPress)
	}
	// A subsequent accessibility press has no raw input events.
	r.press()
	if !r.enabled {
		t.Error("child press poisoned the next accessibility action")
	}
	tt.Press(ui.Point{X: 75, Y: 75}, 0)
	if !plotPress || r.enabled {
		t.Error("physical press bypassed release observation")
	}
	tt.Release(ui.Point{X: 75, Y: 75})
	if !r.enabled {
		t.Error("valid release was dropped")
	}
}

func TestTrendDisplayFrameReadout(t *testing.T) {
	ui.TakeTurn(t)
	var s LineChartState
	data := LineChartSnapshot{
		Points: []LineChartPoint{{ID: "a"}, {ID: "b", X: 1}, {ID: "c", X: 10}},
		Series: []LineChartSeries{{ID: "series", Label: "Metric", Values: []float64{50, 50, 50}}},
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	tt := ui.NewTester(func() {
		trendChart(&s, LineChartOptions{
			Label: prop.Str("Motion"), HideLegend: true,
			Range: func() *LineChartRange { return &LineChartRange{Max: 100} },
		}, nil, ui.NewSignal(motion.FramePace{}))
	}, 800, 340)
	defer tt.Close()
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Motion")
	if !ok {
		t.Fatal("missing plot")
	}
	before, _ := s.core.XPositions()
	from := before[1]
	data.Points[1].X = 9
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	start := tt.Now()
	tt.Frame()
	box, found := tt.AccessByRole(ui.RoleScroll, "")
	progress := chartcore.EaseOutCubic(start, tt.Now(), lineMotionDuration)
	xs, _ := s.core.XPositions()
	x := plot.Bounds.X + plot.Bounds.W*(from+(xs[1]-from)*progress)
	if !found || box.Bounds.X <= x && x <= box.Bounds.X+box.Bounds.W {
		t.Errorf("readout %v overlaps moving marker x=%g at q=%g", box.Bounds, x, progress)
	}
	s.Inspect("")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("dismissal stopped the data transition")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Error("settled readout kept scheduling frames")
	}
	s.Inspect("c")
	tt.Frame()
	s.Inspect("b")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("readout did not start")
	}
	s.Inspect("")
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatal("dismissed readout kept scheduling frames")
	}
}

func TestTrendReadoutMotionAllocations(t *testing.T) {
	var m lineReadoutMotion
	avail := chartcore.Rect{X: 4, Y: 4, W: 800, H: 240}
	now := time.Unix(1, 0)
	anchors := []float32{20, 60, 180}
	step := 0
	if n := testing.AllocsPerRun(100, func() {
		step = 1 - step
		now = now.Add(theme.DurationPress / 3)
		m.place(now, step, avail, 184, 112, 320+float32(step)*70, anchors, false)
	}); n != 0 {
		t.Fatalf("retargeting allocated %g times per step", n)
	}
}

func TestSparklineSameFrameFollowUpInputPreservesConfirmedActivation(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name      string
		followUp  func(ctrl *plotController, p ui.Point)
		wantCount int
		wantIDs   []string
	}{
		{
			name: "double-space-without-frame",
			followUp: func(ctrl *plotController, _ ui.Point) {
				ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
			},
			wantIDs: []string{"p0"},
		},
		{
			name: "space-then-new-press-without-frame",
			followUp: func(ctrl *plotController, p ui.Point) {
				ctrl.onPointer(ui.PointerEvent{Kind: ui.PointerPress, Window: p, Button: 0, Pointer: ui.PointerTouch})
			},
			wantIDs: []string{"p0"},
		},
		{
			name: "space-then-right-then-space-same-frame",
			followUp: func(ctrl *plotController, _ ui.Point) {
				ctrl.onKey(ui.KeyEvent{Key: ui.KeyRight})
				ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
			},
			wantIDs: []string{"p0", "p0"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s SparklineState
			if err := s.Replace(SparklineSnapshot{
				Points: []SparklinePoint{
					{ID: "p0", Value: 10},
					{ID: "p1", Value: 25},
					{ID: "p2", Value: 18},
				},
			}); err != nil {
				t.Fatal(err)
			}

			var inspected, activated []string
			var ctrl *plotController
			var area ui.Element
			var layout uint64
			unordered := false
			xs := []float32{0, 0.5, 1}

			tt := ui.NewTester(func() {
				root := ui.Box().Style(style.Size(240, 80))
				effDis := paintutil.EffectiveDisabled(root)
				s.updates.bind(&s, nil)
				root.Children(func() {
					area = ui.Box().Style(style.Size(240, 80))
					layout = s.layoutRevision()
					ctrl = bindSparklineInput(area, &s, SparklineOptions{
						Label:      prop.Str("Trend"),
						OnInspect:  func(id string) { inspected = append(inspected, id) },
						OnActivate: func(id string) { activated = append(activated, id) },
					}, effDis, &layout, func(bool) []float32 { return xs }, &unordered, func() string { return "" })
				})
			}, 260, 120)
			defer tt.Close()
			tt.Frame()

			b := area.LayoutBounds()
			p0 := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
			tt.UsePointer(ui.PointerTouch, 0.5)
			tt.Press(p0, 0)
			if s.InspectedID() != "p0" {
				t.Fatalf("touch press did not inspect p0: got %q", s.InspectedID())
			}

			// First non-repeat Space activates p0 and clears touch inspection;
			// follow-up input arrives in the exact same frame before any Frame().
			if !ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace}) {
				t.Fatal("first Space was not handled")
			}
			tc.followUp(ctrl, p0)

			if len(activated) != 0 {
				t.Fatalf("expected deferred activation before frame, got %v", activated)
			}
			tt.Frame()
			if len(activated) != 1 || activated[0] != tc.wantIDs[0] {
				t.Fatalf("frame-1 activation mismatch: got %v want [%s] (inspected=%v)", activated, tc.wantIDs[0], inspected)
			}
			if len(tc.wantIDs) > 1 {
				tt.Frame()
			}
			if len(activated) != len(tc.wantIDs) {
				t.Fatalf("same-frame activation mismatch: got %v want %v (inspected=%v)", activated, tc.wantIDs, inspected)
			}
			for i, want := range tc.wantIDs {
				if activated[i] != want {
					t.Fatalf("activation[%d] = %q, want %q (all=%v)", i, activated[i], want, activated)
				}
			}
			// Must remain settled without duplicate activations or idle frame requests.
			for range 10 {
				tt.Frame()
			}
			if len(activated) != len(tc.wantIDs) || tt.FrameRequested() {
				t.Fatalf("post-frame instability: activated=%v frameRequested=%t", activated, tt.FrameRequested())
			}
		})
	}
}

func TestSparklineRetirementAndDataReplaceCancelPendingActivation(t *testing.T) {
	ui.TakeTurn(t)
	for _, action := range []string{"unmount", "disable", "hide", "replace-data", "dialog"} {
		t.Run(action, func(t *testing.T) {
			var s SparklineState
			if err := s.Replace(SparklineSnapshot{
				Points: []SparklinePoint{
					{ID: "p0", Value: 10},
					{ID: "p1", Value: 25},
				},
			}); err != nil {
				t.Fatal(err)
			}

			show := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			dialogOpen := ui.NewSignal(false)
			var activated []string
			var ctrl *plotController
			var area ui.Element
			var layout uint64
			unordered := false
			xs := []float32{0, 1}
			armed := false

			tt := ui.NewTester(func() {
				ui.Column().Style(style.Size(240, 120)).Hidden(hidden).Children(func() {
					ui.Show(show.Get, func() {
						root := ui.Box().Style(style.Size(240, 80)).Disabled(disabled)
						effDis := paintutil.EffectiveDisabled(root)
						s.updates.bind(&s, nil)
						root.Children(func() {
							area = ui.Box().Style(style.Size(240, 80))
							layout = s.layoutRevision()
							ctrl = bindSparklineInput(area, &s, SparklineOptions{
								Label: prop.Str("Trend"),
								OnInspect: func(id string) {
									if !armed || id != "" {
										return
									}
									switch action {
									case "unmount":
										show.Set(false)
									case "disable":
										disabled.Set(true)
									case "hide":
										hidden.Set(true)
									case "dialog":
										dialogOpen.Set(true)
									}
								},
								OnActivate: func(id string) { activated = append(activated, id) },
							}, effDis, &layout, func(bool) []float32 { return xs }, &unordered, func() string { return "" })
						})
					})
				})
				ui.DialogBase(dialogOpen, func(_, panel ui.Element) {
					panel.Children(func() { ui.Button("Confirm") })
				})
			}, 260, 160)
			defer tt.Close()
			tt.Frame()

			b := area.LayoutBounds()
			p0 := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
			tt.UsePointer(ui.PointerTouch, 0.5)
			tt.Press(p0, 0)
			armed = true
			ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
			if action == "replace-data" {
				if err := s.Replace(SparklineSnapshot{Points: []SparklinePoint{{ID: "p0", Value: 99}}}); err != nil {
					t.Fatal(err)
				}
			}
			tt.Frame()
			if len(activated) != 0 {
				t.Fatalf("%s: OnActivate fired after cancellation: %v", action, activated)
			}
		})
	}
}

func TestSparklineMultiStepSameFrameRetirementAndSourceReplace(t *testing.T) {
	ui.TakeTurn(t)
	cases := []string{"normal", "unmount", "disable", "dialog", "replace-fresh"}
	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			var s SparklineState
			if err := s.Replace(SparklineSnapshot{
				Points: []SparklinePoint{
					{ID: "p0", Value: 10},
					{ID: "p1", Value: 25},
					{ID: "p2", Value: 18},
					{ID: "p3", Value: 30},
				},
			}); err != nil {
				t.Fatal(err)
			}

			show := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			dialogOpen := ui.NewSignal(false)
			var activated []string
			var ctrl *plotController
			var area ui.Element
			var layout uint64
			unordered := false
			xs := []float32{0, 0.33, 0.66, 1}

			tt := ui.NewTester(func() {
				ui.Show(show.Get, func() {
					root := ui.Box().Style(style.Size(240, 80)).Disabled(disabled)
					effDis := paintutil.EffectiveDisabled(root)
					s.updates.bind(&s, nil)
					root.Children(func() {
						area = ui.Box().Style(style.Size(240, 80))
						layout = s.layoutRevision()
						ctrl = bindSparklineInput(area, &s, SparklineOptions{
							Label:     prop.Str("Trend"),
							OnInspect: func(string) {},
							OnActivate: func(id string) {
								activated = append(activated, id)
								if len(activated) == 1 {
									switch tc {
									case "unmount":
										show.Set(false)
									case "disable":
										disabled.Set(true)
									case "dialog":
										dialogOpen.Set(true)
									}
								}
							},
						}, effDis, &layout, func(bool) []float32 { return xs }, &unordered, func() string { return "" })
					})
				})
				ui.DialogBase(dialogOpen, func(_, panel ui.Element) {
					panel.Children(func() { ui.Button("Confirm") })
				})
			}, 260, 160)
			defer tt.Close()
			tt.Frame()

			b := area.LayoutBounds()
			p0 := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
			tt.UsePointer(ui.PointerTouch, 0.5)
			tt.Press(p0, 0)
			if s.InspectedID() != "p0" {
				t.Fatalf("touch press did not inspect p0: got %q", s.InspectedID())
			}

			// First Space queues p0; optionally replace snapshot so p0 becomes stale
			// and the last point becomes "fresh", then End + second Space in the same frame.
			ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
			if tc == "replace-fresh" {
				if err := s.Replace(SparklineSnapshot{
					Points: []SparklinePoint{
						{ID: "p0", Value: 10},
						{ID: "p1", Value: 25},
						{ID: "p2", Value: 18},
						{ID: "fresh", Value: 30},
					},
				}); err != nil {
					t.Fatal(err)
				}
			}
			ctrl.onKey(ui.KeyEvent{Key: ui.KeyEnd})
			if tc == "replace-fresh" && s.InspectedID() != "fresh" {
				t.Fatalf("End after Replace did not inspect fresh: got %q", s.InspectedID())
			}
			ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})

			tt.Frame()
			wantFirst := "p0"
			if tc == "replace-fresh" {
				wantFirst = "fresh"
			}
			if len(activated) != 1 || activated[0] != wantFirst {
				t.Fatalf("%s: frame-1 activated=%v want [%s]", tc, activated, wantFirst)
			}
			if tc == "normal" {
				tt.Frame()
			}
			var want []string
			switch tc {
			case "normal":
				want = []string{"p0", "p3"}
			case "replace-fresh":
				want = []string{"fresh"}
			default:
				want = []string{"p0"}
			}
			if len(activated) != len(want) {
				t.Fatalf("%s: settled activated=%v want %v", tc, activated, want)
			}
			for i := range want {
				if activated[i] != want[i] {
					t.Fatalf("%s: activated[%d]=%q want %q (all=%v)", tc, i, activated[i], want[i], activated)
				}
			}
			for range 100 {
				tt.Frame()
			}
			if len(activated) != len(want) {
				t.Fatalf("%s: after 100 frames activated=%v want %v", tc, activated, want)
			}
			if (tc == "normal" || tc == "replace-fresh") && tt.FrameRequested() {
				t.Fatalf("%s: FrameRequested stayed true after settling", tc)
			}
		})
	}
}

func TestSparklineNestedDialogBlocksSecondActivationAtAnyDepth(t *testing.T) {
	ui.TakeTurn(t)
	for _, depth := range []int{0, 1, 2, 3, 4} {
		t.Run(fmt.Sprintf("depth-%d", depth), func(t *testing.T) {
			var s SparklineState
			if err := s.Replace(SparklineSnapshot{
				Points: []SparklinePoint{
					{ID: "p0", Value: 10},
					{ID: "p1", Value: 25},
					{ID: "p2", Value: 18},
					{ID: "p3", Value: 30},
				},
			}); err != nil {
				t.Fatal(err)
			}

			show := ui.NewSignal(true)
			dialogOpen := ui.NewSignal(false)
			alwaysOn := ui.NewSignal(true)
			var activated []string
			var ctrl *plotController
			var area ui.Element
			var layout uint64
			unordered := false
			xs := []float32{0, 0.33, 0.66, 1}

			var mountDialog func(int)
			mountDialog = func(rem int) {
				if rem <= 0 {
					ui.DialogBase(dialogOpen, func(_, panel ui.Element) {
						panel.Children(func() { ui.Button("Confirm") })
					})
					return
				}
				ui.Show(alwaysOn.Get, func() { mountDialog(rem - 1) })
			}

			tt := ui.NewTester(func() {
				ui.Show(show.Get, func() {
					root := ui.Box().Style(style.Size(240, 80))
					effDis := paintutil.EffectiveDisabled(root)
					s.updates.bind(&s, nil)
					root.Children(func() {
						area = ui.Box().Style(style.Size(240, 80))
						layout = s.layoutRevision()
						ctrl = bindSparklineInput(area, &s, SparklineOptions{
							Label:     prop.Str("Trend"),
							OnInspect: func(string) {},
							OnActivate: func(id string) {
								activated = append(activated, id)
								if len(activated) == 1 {
									dialogOpen.Set(true)
								}
							},
						}, effDis, &layout, func(bool) []float32 { return xs }, &unordered, func() string { return "" })
					})
				})
				mountDialog(depth)
			}, 260, 160)
			defer tt.Close()
			tt.Frame()

			b := area.LayoutBounds()
			p0 := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
			tt.UsePointer(ui.PointerTouch, 0.5)
			tt.Press(p0, 0)
			if s.InspectedID() != "p0" {
				t.Fatalf("touch press did not inspect p0: got %q", s.InspectedID())
			}

			ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
			ctrl.onKey(ui.KeyEvent{Key: ui.KeyEnd})
			ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})

			tt.Frame()
			if len(activated) != 1 || activated[0] != "p0" {
				t.Fatalf("depth=%d: frame-1 expected [p0], got %v", depth, activated)
			}
			tt.Frame()
			for range 100 {
				tt.Frame()
			}
			if len(activated) != 1 || activated[0] != "p0" {
				t.Fatalf("depth=%d: expected only [p0], got %v", depth, activated)
			}
			if tt.FrameRequested() {
				t.Fatalf("depth=%d: FrameRequested stayed true after settling", depth)
			}
		})
	}
}

func TestSparklineLargeBurstLinearCursorQueue(t *testing.T) {
	ui.TakeTurn(t)
	var s SparklineState
	if err := s.Replace(SparklineSnapshot{
		Points: []SparklinePoint{
			{ID: "p0", Value: 10},
			{ID: "p1", Value: 25},
			{ID: "p2", Value: 18},
			{ID: "p3", Value: 30},
		},
	}); err != nil {
		t.Fatal(err)
	}

	var activated []string
	var ctrl *plotController
	var area ui.Element
	var layout uint64
	unordered := false
	xs := []float32{0, 0.33, 0.66, 1}

	tt := ui.NewTester(func() {
		root := ui.Box().Style(style.Size(240, 80))
		effDis := paintutil.EffectiveDisabled(root)
		s.updates.bind(&s, nil)
		root.Children(func() {
			area = ui.Box().Style(style.Size(240, 80))
			layout = s.layoutRevision()
			ctrl = bindSparklineInput(area, &s, SparklineOptions{
				Label:      prop.Str("Trend"),
				OnInspect:  func(string) {},
				OnActivate: func(id string) { activated = append(activated, id) },
			}, effDis, &layout, func(bool) []float32 { return xs }, &unordered, func() string { return "" })
		})
	}, 260, 120)
	defer tt.Close()
	tt.Frame()

	b := area.LayoutBounds()
	p0 := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.Press(p0, 0)

	const total = 102
	want := make([]string, 0, total)
	ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
	want = append(want, "p0")
	for i := 1; i < total; i++ {
		if i%2 == 1 {
			ctrl.onKey(ui.KeyEvent{Key: ui.KeyEnd})
			want = append(want, "p3")
		} else {
			ctrl.onKey(ui.KeyEvent{Key: ui.KeyHome})
			want = append(want, "p0")
		}
		ctrl.onKey(ui.KeyEvent{Key: ui.KeySpace})
	}

	if len(ctrl.pending) != total || ctrl.pendingHead != 0 {
		t.Fatalf("burst queue state before drain: len=%d head=%d want %d/0", len(ctrl.pending), ctrl.pendingHead, total)
	}

	for i := 1; i <= total; i++ {
		tt.Frame()
		if len(activated) != i {
			t.Fatalf("frame %d: activated=%d want %d", i, len(activated), i)
		}
		if i < total {
			// Cursor advances in place without shifting remaining elements.
			if len(ctrl.pending) != total || ctrl.pendingHead != i {
				t.Fatalf("frame %d: cursor shifted slice unexpectedly: len=%d head=%d", i, len(ctrl.pending), ctrl.pendingHead)
			}
		}
	}

	if ctrl.pendingHead != 0 || len(ctrl.pending) != 0 || cap(ctrl.pending) != 0 {
		t.Fatalf("exhausted large queue did not release backing slice: head=%d len=%d cap=%d", ctrl.pendingHead, len(ctrl.pending), cap(ctrl.pending))
	}
	for i, w := range want {
		if activated[i] != w {
			t.Fatalf("activated[%d]=%q want %q", i, activated[i], w)
		}
	}
	for range 10 {
		tt.Frame()
	}
	if len(activated) != total || tt.FrameRequested() {
		t.Fatalf("post-drain instability: len=%d frameRequested=%t", len(activated), tt.FrameRequested())
	}
}
