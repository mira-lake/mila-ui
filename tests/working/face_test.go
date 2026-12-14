package working_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingFaceTransitionRetainsGeometryAndDetails(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var handle ui.Element
		ref := working.MetricsRef{Round: "1", Window: "face"}
		d := working.BarData{Visible: true, Status: "Working", AnimateActivity: true, Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "42", Known: true}}}}
		data := ui.NewSignalFunc(d, nil)
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(dark))
			working.WorkingBar(data.Get, working.BarOptions{}).Ref(&handle)
		}, 390, 72)
		button, ok := tt.AccessByRole(ui.RoleButton, "详情")
		if !ok {
			t.Fatal("missing detail")
		}
		bounds := button.Bounds
		active := tt.Image().RGBAAt(0, 18)
		d.AnimateActivity = false
		d.Status = "上一轮"
		d.Snapshot.Terminal = true
		data.Set(d)
		tt.Frame()
		if tt.Image().RGBAAt(0, 18) != active {
			t.Fatal("face snapped instead of transitioning")
		}
		tt.Advance(150*time.Millisecond - refresh)
		middle := tt.Image().RGBAAt(0, 18)
		tt.Advance(250*time.Millisecond - refresh)
		quiet := tt.Image().RGBAAt(0, 18)
		if quiet == active || middle == active || middle == quiet {
			t.Fatal("active-to-quiet border did not progress continuously")
		}
		next, _ := tt.AccessByRole(ui.RoleButton, "详情")
		if next.Bounds != bounds || pending(tt) {
			t.Fatal("quiet transition moved detail or failed to settle")
		}
		tt.ClickAt(ui.Point{X: next.Bounds.X + next.Bounds.W/2, Y: next.Bounds.Y + next.Bounds.H/2})
		if !tt.HasText("42") {
			t.Fatal("quiet face lost the original details")
		}
	}
}

func TestWorkingStatesDistinguishFailedAndWaitingAndSoftOverflowEdges(t *testing.T) {
	for _, dark := range []bool{false, true} {
		renderState := func(exec working.ExecutionState, disconnected bool, status string) ([]byte, ui.Rect, [4]uint8) {
			d := working.BarData{Visible: true, Execution: exec, Disconnected: disconnected, Status: status}
			tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(dark)); working.WorkingBar(barData(d), working.BarOptions{}) }, 390, 60, testkit.WithReduceMotion(true))
			label := status
			if disconnected {
				label = "连接中断"
			}
			node, ok := tt.AccessByRole(ui.RoleStatus, label)
			if !ok {
				t.Fatalf("missing status %q", label)
			}
			r := node.Bounds
			out := make([]byte, 0, int(r.W*r.H*4))
			img := tt.Image()
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				for x := int(r.X); x < int(r.X+r.W); x++ {
					i := img.PixOffset(x, y)
					out = append(out, img.Pix[i:i+4]...)
				}
			}
			b := img.RGBAAt(0, 18)
			return out, r, [4]uint8{b.R, b.G, b.B, b.A}
		}
		completed, _, completedBorder := renderState(working.ExecutionCompleted, false, "Status")
		failed, _, failedBorder := renderState(working.ExecutionFailed, false, "Status")
		waiting, _, waitingBorder := renderState(working.ExecutionWaiting, false, "Status")
		_, _, activeBorder := renderState(working.ExecutionWorking, false, "Status")
		_, _, disconnectedBorder := renderState(working.ExecutionWorking, true, "Status")
		_, longSlot, _ := renderState(working.ExecutionWorking, false, "Connection interrupted")
		if longSlot.W < 140 {
			t.Fatalf("long status did not expand to its natural width: %v", longSlot.W)
		}
		if string(completed) == string(failed) {
			t.Fatalf("dark=%v: failed status ink did not distinguish from completed", dark)
		}
		if string(completed) != string(waiting) {
			t.Fatalf("dark=%v: waiting status ink should use quiet neutral ink like completed", dark)
		}
		if completedBorder == failedBorder || completedBorder == disconnectedBorder || failedBorder == disconnectedBorder {
			t.Fatalf("dark=%v: semantic borders did not distinguish states: completed=%v failed=%v disconnected=%v",
				dark, completedBorder, failedBorder, disconnectedBorder)
		}
		if waitingBorder != completedBorder {
			t.Fatalf("dark=%v: waiting border should use quiet neutral border %v, got %v", dark, completedBorder, waitingBorder)
		}
		if waitingBorder == activeBorder {
			t.Fatalf("dark=%v: waiting border matched active Working border instead of staying subtler: %v", dark, waitingBorder)
		}
	}

	// Wide bars keep long status labels intact alongside full readings.
	ref := working.MetricsRef{Round: "4", Window: "wide-status"}
	snap := working.MetricsSnapshot{
		Ref: ref,
		Metrics: []working.Metric{
			{ID: "elapsed", Label: "耗时", Value: "1m 24s", Known: true},
			{ID: "total", Label: "总计", Value: "24.8k", Unit: "Token", Known: true},
			{ID: "speed", Label: "输出速度", Value: "≈ 42", Unit: "Token/s", Known: true},
		},
	}
	d := working.BarData{
		Visible: true, Status: "Connection interrupted", Execution: working.ExecutionWorking,
		Snapshot: snap, Slot: ref,
	}
	tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)); working.WorkingBar(barData(d), working.BarOptions{}) }, 780, 60, testkit.WithReduceMotion(true))
	statusNode, ok := tt.AccessByRole(ui.RoleStatus, "Connection interrupted")
	if !ok || statusNode.Bounds.W < 140 {
		t.Fatalf("wide bar truncated long status beside metrics: ok=%v bounds=%v", ok, statusNode.Bounds)
	}
	for _, label := range []string{"耗时", "总计", "输出速度"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("wide bar lost metric %s beside long status", label)
		}
	}
}

func TestWorkingStateToStateCrossfadeHasNoQuietLeakAndStaysContinuous(t *testing.T) {
	rgba := func(c color.RGBA) [3]float64 { return [3]float64{float64(c.R), float64(c.G), float64(c.B)} }
	segmentResidual := func(mid, from, to color.RGBA) (float64, float64) {
		m, a, b := rgba(mid), rgba(from), rgba(to)
		var dot, len2 float64
		for i := range 3 {
			d := b[i] - a[i]
			dot += (m[i] - a[i]) * d
			len2 += d * d
		}
		if len2 == 0 {
			return 0, 0
		}
		u := max(0.0, min(1.0, dot/len2))
		var worst float64
		for i := range 3 {
			pred := a[i] + u*(b[i]-a[i])
			if diff := math.Abs(m[i] - pred); diff > worst {
				worst = diff
			}
		}
		return u, worst
	}
	sampleDot := func(img *image.RGBA) color.RGBA {
		// Activity slot starts at x=10..38, y=0..36; status dot is centered at (24, 18).
		return img.RGBAAt(24, 18)
	}

	for _, dark := range []bool{false, true} {
		steady := func(exec working.ExecutionState, disconnected bool) (border, dot color.RGBA) {
			d := working.BarData{
				Visible: true, Execution: exec, Disconnected: disconnected,
				AnimateActivity: false,
			}
			tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(dark)); working.WorkingBar(barData(d), working.BarOptions{}) }, 390, 60, testkit.WithReduceMotion(true))
			return tt.Image().RGBAAt(0, 18), sampleDot(tt.Image())
		}
		activeBorder, activeDot := steady(working.ExecutionWorking, false)
		failedBorder, failedDot := steady(working.ExecutionFailed, false)
		warnBorder, warnDot := steady(working.ExecutionWorking, true)

		pairs := []struct {
			name        string
			fromExec    working.ExecutionState
			fromDisconn bool
			toExec      working.ExecutionState
			toDisconn   bool
			fromBorder  color.RGBA
			toBorder    color.RGBA
			fromDot     color.RGBA
			toDot       color.RGBA
		}{
			{"WorkingToFailed", working.ExecutionWorking, false, working.ExecutionFailed, false, activeBorder, failedBorder, activeDot, failedDot},
			{"FailedToWorking", working.ExecutionFailed, false, working.ExecutionWorking, false, failedBorder, activeBorder, failedDot, activeDot},
			{"WorkingToDisconnected", working.ExecutionWorking, false, working.ExecutionWorking, true, activeBorder, warnBorder, activeDot, warnDot},
			{"DisconnectedToWorking", working.ExecutionWorking, true, working.ExecutionWorking, false, warnBorder, activeBorder, warnDot, activeDot},
		}

		var fwdMidBorder, revMidBorder color.RGBA
		var fwdMidDot, revMidDot color.RGBA
		for _, tc := range pairs {
			d := working.BarData{
				Visible: true, Execution: tc.fromExec, Disconnected: tc.fromDisconn,
				AnimateActivity: false,
			}
			data := ui.NewSignalFunc(d, nil)
			tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(dark)); working.WorkingBar(data.Get, working.BarOptions{}) }, 390, 60)
			startBorder := tt.Image().RGBAAt(0, 18)
			if startBorder != tc.fromBorder {
				t.Fatalf("dark=%v %s: start border %v != steady %v", dark, tc.name, startBorder, tc.fromBorder)
			}
			d.Execution, d.Disconnected = tc.toExec, tc.toDisconn
			data.Set(d)
			tt.Frame()
			if got := tt.Image().RGBAAt(0, 18); got != tc.fromBorder {
				t.Fatalf("dark=%v %s: frame-0 border snapped to %v, want %v", dark, tc.name, got, tc.fromBorder)
			}
			tt.Advance(150*time.Millisecond - refresh)
			midBorder := tt.Image().RGBAAt(0, 18)
			midDot := sampleDot(tt.Image())
			uB, errB := segmentResidual(midBorder, tc.fromBorder, tc.toBorder)
			if uB <= 0.1 || uB >= 0.9 || errB > 2.5 {
				t.Fatalf("dark=%v %s: midpoint border %v strayed off [%v -> %v] (u=%.2f err=%.2f)", dark, tc.name, midBorder, tc.fromBorder, tc.toBorder, uB, errB)
			}
			uD, errD := segmentResidual(midDot, tc.fromDot, tc.toDot)
			if uD <= 0.1 || uD >= 0.9 || errD > 3.5 {
				t.Fatalf("dark=%v %s: midpoint status dot %v strayed off [%v -> %v] (u=%.2f err=%.2f)", dark, tc.name, midDot, tc.fromDot, tc.toDot, uD, errD)
			}
			if tc.name == "WorkingToFailed" {
				fwdMidBorder, fwdMidDot = midBorder, midDot
			}
			if tc.name == "FailedToWorking" {
				revMidBorder, revMidDot = midBorder, midDot
			}
			tt.Advance(250*time.Millisecond - refresh)
			if got := tt.Image().RGBAAt(0, 18); got != tc.toBorder || pending(tt) {
				t.Fatalf("dark=%v %s: failed to settle to %v (got %v pending=%v)", dark, tc.name, tc.toBorder, got, pending(tt))
			}
		}
		// Forward + reverse midpoint sums must equal active + failed (zero quiet-ink bias).
		for _, pair := range []struct {
			label string
			a, b  color.RGBA
			f, r  color.RGBA
		}{
			{"border", activeBorder, failedBorder, fwdMidBorder, revMidBorder},
			{"dot", activeDot, failedDot, fwdMidDot, revMidDot},
		} {
			for ch, diff := range []float64{
				math.Abs(float64(pair.f.R) + float64(pair.r.R) - float64(pair.a.R) - float64(pair.b.R)),
				math.Abs(float64(pair.f.G) + float64(pair.r.G) - float64(pair.a.G) - float64(pair.b.G)),
				math.Abs(float64(pair.f.B) + float64(pair.r.B) - float64(pair.a.B) - float64(pair.b.B)),
			} {
				if diff > 4 {
					t.Fatalf("dark=%v %s: forward+reverse midpoints biased toward quiet (ch=%d diff=%.1f fwd=%v rev=%v active=%v failed=%v)",
						dark, pair.label, ch, diff, pair.f, pair.r, pair.a, pair.b)
				}
			}
		}

		// Rapid retargeting mid-transition must stay continuous without snapping.
		d := working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: false}
		data := ui.NewSignalFunc(d, nil)
		tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(dark)); working.WorkingBar(data.Get, working.BarOptions{}) }, 390, 60)
		d.Execution = working.ExecutionFailed
		data.Set(d)
		tt.Frame()
		tt.Advance(100*time.Millisecond - refresh)
		at100Border := tt.Image().RGBAAt(0, 18)
		at100Dot := sampleDot(tt.Image())
		d.Disconnected = true
		data.Set(d)
		tt.Frame()
		if got := tt.Image().RGBAAt(0, 18); got != at100Border {
			t.Fatalf("dark=%v: rapid retarget border snapped from %v to %v", dark, at100Border, got)
		}
		if got := sampleDot(tt.Image()); got != at100Dot {
			t.Fatalf("dark=%v: rapid retarget dot snapped from %v to %v", dark, at100Dot, got)
		}
		tt.Advance(150*time.Millisecond - refresh)
		midRetarget := tt.Image().RGBAAt(0, 18)
		uR, errR := segmentResidual(midRetarget, at100Border, warnBorder)
		if uR <= 0.1 || uR >= 0.9 || errR > 2.5 {
			t.Fatalf("dark=%v: rapid retarget midpoint %v strayed off [%v -> %v] (u=%.2f err=%.2f)", dark, midRetarget, at100Border, warnBorder, uR, errR)
		}
		tt.Advance(250*time.Millisecond - refresh)
		if got := tt.Image().RGBAAt(0, 18); got != warnBorder || pending(tt) {
			t.Fatalf("dark=%v: rapid retarget did not settle to warnBorder %v (got %v pending=%v)", dark, warnBorder, got, pending(tt))
		}

		// Same-mode theme palette change mid-fade must also retarget continuously without snapping.
		custom := *theme.Theme(dark)
		dTheme := working.BarData{Visible: true, Execution: working.ExecutionWorking, AnimateActivity: false}
		palette := ui.NewSignal(custom)
		themeData := ui.NewSignalFunc(dTheme, nil)
		ttTheme := newWindow(t, func() {
			ctx := ui.Current()
			ui.Watch(palette.Get, func(t, _ ui.Theme) { ctx.SetTheme(&t) })

			working.WorkingBar(themeData.Get, working.BarOptions{})
		}, 390, 60)
		dTheme.Execution = working.ExecutionFailed
		themeData.Set(dTheme)
		ttTheme.Frame()
		ttTheme.Advance(100*time.Millisecond - refresh)
		beforeThemeBorder := ttTheme.Image().RGBAAt(0, 18)
		beforeThemeDot := sampleDot(ttTheme.Image())
		custom.Danger = st.RGB(20, 200, 90)
		palette.Set(custom)
		ttTheme.Frame()
		if got := ttTheme.Image().RGBAAt(0, 18); got != beforeThemeBorder {
			t.Fatalf("dark=%v: same-mode theme change snapped border from %v to %v", dark, beforeThemeBorder, got)
		}
		if got := sampleDot(ttTheme.Image()); got != beforeThemeDot {
			t.Fatalf("dark=%v: same-mode theme change snapped dot from %v to %v", dark, beforeThemeDot, got)
		}
		ttTheme.Advance(400*time.Millisecond - refresh)
		if pending(ttTheme) {
			t.Fatalf("dark=%v: same-mode theme retarget did not settle", dark)
		}
	}
}

func TestWorkingMetricGroupsYieldWholeOnColdMountAndResize(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			ref := working.MetricsRef{Round: "4", Window: "fit-sync"}
			snap := working.MetricsSnapshot{
				Ref: ref,
				Metrics: []working.Metric{
					{ID: "elapsed", Label: "耗时", Value: "1m 24s", Known: true, Group: "本轮读数"},
					{ID: "total", Label: "总计", Value: "24.8k", Unit: "Token", Known: true, Group: "本轮读数"},
					{ID: "speed", Label: "速度", Value: "≈ 42", Unit: "Token/s", Known: true, Group: "本轮读数"},
				},
			}
			barWidth := float32(316)
			status := "已完成"
			d := working.BarData{
				Visible: true, Status: status, Execution: working.ExecutionCompleted,
				Snapshot: snap, Slot: ref,
			}
			builds := 0
			data := ui.NewSignalFunc(d, nil)
			barWidthValue := ui.NewSignal(barWidth)
			tt := newWindow(t, func() {
				builds++
				ui.Current().SetTheme(theme.Theme(true))
				ui.Column().Style(st.Width(barWidthValue)).Direction(dir).Children(func() {
					working.WorkingBar(data.Get, working.BarOptions{})
				})
			}, 780, 60, testkit.WithReduceMotion(true))

			// Cold mount at 316 DIP: settles in <=2 builds, shows complete first group, hides overflowing groups whole.
			if pending(tt) {
				t.Fatal("idle bar kept frames pending after cold mount")
			}
			if builds > 2 {
				t.Fatalf("expected at most 1 follow-up build on cold mount, got %d builds", builds)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "耗时 1m 24s"); !ok {
				t.Fatal("316-DIP card dropped the first complete group")
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "速度 ≈ 42 Token/s"); ok {
				t.Fatal("316-DIP card kept an overflowing trailing group")
			}

			// Long status in 316-DIP card: status keeps full natural width while readings yield to zero.
			builds = 0
			status = "Connection interrupted"
			d.Status = status
			data.Set(d)
			tt.Frame()
			if pending(tt) || builds > 2 {
				t.Fatalf("long status did not settle cleanly: pending=%v builds=%d", pending(tt), builds)
			}
			st, ok := tt.AccessByRole(ui.RoleStatus, status)
			if !ok || st.Bounds.W < 140 {
				t.Fatalf("long status was truncated before readings yielded: ok=%v bounds=%v", ok, st.Bounds)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "耗时 1m 24s"); ok {
				t.Fatal("readings did not yield whole beside long status in 316-DIP card")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "详情"); !ok {
				t.Fatal("Details disappeared when all readings yielded")
			}

			// Resize to 780 DIP: all three groups return cleanly alongside the full long status.
			builds = 0
			barWidth = 780
			barWidthValue.Set(barWidth)
			tt.Frame()
			tt.Frame()
			if pending(tt) || builds > 2 {
				t.Fatalf("resize to wide did not settle cleanly: pending=%v builds=%d", pending(tt), builds)
			}
			for _, summary := range []string{"耗时 1m 24s", "总计 24.8k Token", "速度 ≈ 42 Token/s"} {
				if _, ok := tt.AccessByRole(ui.RoleGroup, summary); !ok {
					t.Fatalf("wide bar did not restore group %q", summary)
				}
			}

			// Resize back to 316 DIP: groups yield again cleanly without pending frames.
			builds = 0
			barWidth = 316
			barWidthValue.Set(barWidth)
			tt.Frame()
			tt.Frame()
			if pending(tt) || builds > 2 {
				t.Fatalf("resize back to narrow did not settle: pending=%v builds=%d", pending(tt), builds)
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, "耗时 1m 24s"); ok {
				t.Fatal("narrow resize kept readings beside long status")
			}
		})
	}
}

func TestWorkingNarrowHostPreservesDetailsInLTRAndRTL(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []int{230, 190} {
			t.Run(dir.String()+"/"+strconv.Itoa(width), func(t *testing.T) {
				ref := working.MetricsRef{Round: "7", Window: "narrow"}
				snap := working.MetricsSnapshot{
					Ref: ref,
					Metrics: []working.Metric{
						{ID: "elapsed", Label: "耗时", Value: "12.4s", Known: true},
						{ID: "total", Label: "Total", Value: "42,100", Known: true},
						{ID: "speed", Label: "速度", Value: "64", Unit: "Token/s", Known: true},
					},
				}
				d := working.BarData{
					Visible: true, Status: "Working on a very long status", Execution: working.ExecutionWorking,
					AnimateActivity: true, Snapshot: snap, Slot: ref,
				}
				tt := newWindow(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					ui.Column().Style(st.Width(st.Fill)).Direction(dir).Children(func() {
						working.WorkingBar(barData(d), working.BarOptions{})
					})
				}, width, 260, testkit.WithReduceMotion(true))

				detail, ok := tt.AccessByRole(ui.RoleButton, "详情")
				if !ok {
					t.Fatal("missing Details button")
				}
				if detail.Bounds.W < 23.5 || detail.Bounds.W > 28 {
					t.Fatalf("narrow Details button should compress to compact icon button: %v", detail.Bounds)
				}
				if detail.Bounds.X < 0 || detail.Bounds.X+detail.Bounds.W > float32(width)+0.5 {
					t.Fatalf("Details button escaped %d-DIP host: %v", width, detail.Bounds)
				}
				status, ok := tt.AccessByRole(ui.RoleStatus, d.Status)
				if !ok {
					t.Fatal("missing status element")
				}
				if status.Bounds.W >= 145 {
					t.Fatalf("status slot did not yield width in %d-DIP host: %v", width, status.Bounds)
				}
				// Status and Details must not overlap horizontally.
				if status.Bounds.X < detail.Bounds.X+detail.Bounds.W && detail.Bounds.X < status.Bounds.X+status.Bounds.W {
					t.Fatalf("status %v overlapped Details %v", status.Bounds, detail.Bounds)
				}
				// Metrics yield whole without horizontal scrolling in narrow hosts, leaving full data in Details.
				if _, hasScroll := tt.AccessByRole(ui.RoleScroll, ""); hasScroll {
					t.Fatal("narrow host unexpectedly mounted horizontal scroll container")
				}
				if _, ok := tt.AccessByRole(ui.RoleGroup, "耗时 12.4s"); ok {
					t.Fatalf("narrow %d-DIP host showed clipped metrics beside long status", width)
				}
				// Details must remain operable via click.
				tt.ClickAt(ui.Point{X: detail.Bounds.X + detail.Bounds.W/2, Y: detail.Bounds.Y + detail.Bounds.H/2})
				if !tt.HasText("42,100") {
					t.Fatal("narrow-host Details button did not open exact metrics popover")
				}
			})
		}
	}
}

func TestWorkingLightThemeUnitAndQualityMeetContrast(t *testing.T) {
	relLum := func(c color.RGBA) float64 {
		lin := func(v uint8) float64 {
			s := float64(v) / 255.0
			if s <= 0.03928 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
	}
	contrastRatio := func(a, b color.RGBA) float64 {
		la, lb := relLum(a), relLum(b)
		if la < lb {
			la, lb = lb, la
		}
		return (la + 0.05) / (lb + 0.05)
	}

	ref := working.MetricsRef{Round: "9", Window: "contrast"}
	snap := working.MetricsSnapshot{
		Ref: ref,
		Metrics: []working.Metric{
			{ID: "speed", Label: "速度", Value: "64", Unit: "MMMM", Quality: "MMMM", Known: true},
		},
	}
	d := working.BarData{
		Visible: true, Execution: working.ExecutionCompleted,
		Snapshot: snap, Slot: ref,
	}
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		working.WorkingBar(barData(d), working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: []string{"speed"}}})
	}, 480, 60, testkit.WithReduceMotion(true))

	still := tt.Image()
	bg := still.RGBAAt(4, 18)
	for _, needle := range []string{"MMMM", "· MMMM"} {
		r, ok := tt.Find(needle)
		if !ok {
			t.Fatalf("missing %q in light-theme MetricStrip", needle)
		}
		// Pick the darkest glyph pixel inside the text bounds to measure rendered ink contrast.
		darkest := bg
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				p := still.RGBAAt(x, y)
				if relLum(p) < relLum(darkest) {
					darkest = p
				}
			}
		}
		if ratio := contrastRatio(darkest, bg); ratio < 4.5 {
			t.Fatalf("light-theme %q contrast %.2f:1 below WCAG AA 4.5:1 (ink=%v bg=%v)", needle, ratio, darkest, bg)
		}
	}
}

func TestWorkingBrailleActivityCenteredInSlot(t *testing.T) {
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.WorkingBar(barData(working.BarData{
			Visible: true, Status: "Working", Execution: working.ExecutionWorking,
			AnimateActivity: true,
		}), working.BarOptions{Activity: working.ActivityGemini})
	}, 240, 60)

	// Activity slot sits at x=[10..38] (center 24.0), y=[8..28] (center 18.0) inside the 36-DIP bar.
	bg := tt.Image().RGBAAt(11, 9)
	minX, maxX := 38, 10
	minY, maxY := 28, 8
	for range 10 {
		img := tt.Image()
		for y := 8; y < 28; y++ {
			for x := 10; x < 38; x++ {
				p := img.RGBAAt(x, y)
				diff := math.Abs(float64(p.R)-float64(bg.R)) + math.Abs(float64(p.G)-float64(bg.G)) + math.Abs(float64(p.B)-float64(bg.B))
				if diff > 40 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		tt.Advance(80*time.Millisecond - refresh)
	}
	if minX > maxX || minY > maxY {
		t.Fatal("WorkingBraille rendered no visible dots")
	}
	cx := float64(minX+maxX+1) / 2.0
	cy := float64(minY+maxY+1) / 2.0
	if math.Abs(cx-24.0) > 1.0 || math.Abs(cy-18.0) > 1.0 {
		t.Fatalf("WorkingBraille dot grid off-center: bounds=[%d..%d, %d..%d] center=(%.2f, %.2f) want (24.0, 18.0)",
			minX, maxX, minY, maxY, cx, cy)
	}
}

func TestWorkingMoonLunarPhasesAndShading(t *testing.T) {
	avgLum := func(img *image.RGBA, x0, y0, x1, y1 int) float64 {
		sum, count := 0.0, 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := img.RGBAAt(x, y)
				sum += 0.2126*float64(p.R) + 0.7152*float64(p.G) + 0.0722*float64(p.B)
				count++
			}
		}
		return sum / float64(count)
	}

	for _, dark := range []bool{true, false} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			active := true
			observe := func() working.BarData {
				return working.BarData{
					Visible: true, Status: "Working", Execution: working.ExecutionWorking,
					AnimateActivity: active,
				}
			}
			data := ui.NewSignalFunc(observe(), nil)
			tt := newWindow(t, func() {
				ui.Current().SetTheme(theme.Theme(dark))
				working.WorkingBar(data.Get, working.BarOptions{Activity: working.ActivityKimi})
			}, 240, 60)

			// Sweep one full 3200ms orbit (independent of wall-clock start phase)
			// and verify waxing quarter, textured full moon, and waning quarter.
			var sawWaxing, sawFull, sawWaning bool
			var bestWaxing, bestWaning, bestFullSpread float64
			for step := range 16 {
				if step > 0 {
					tt.Advance(200*time.Millisecond - refresh)
				}
				img := tt.Image()
				left := avgLum(img, 17, 14, 22, 22)
				right := avgLum(img, 26, 14, 31, 22)
				if diff := right - left; diff > bestWaxing {
					bestWaxing = diff
				}
				if diff := left - right; diff > bestWaning {
					bestWaning = diff
				}
				if right-left >= 70 {
					sawWaxing = true
				}
				if left-right >= 70 {
					sawWaning = true
				}
				if left >= 140 && right >= 140 {
					minL, maxL := 255.0, 0.0
					for y := 13; y <= 23; y++ {
						for x := 19; x <= 29; x++ {
							p := img.RGBAAt(x, y)
							l := 0.2126*float64(p.R) + 0.7152*float64(p.G) + 0.0722*float64(p.B)
							minL = min(minL, l)
							maxL = max(maxL, l)
						}
					}
					if spread := maxL - minL; spread > bestFullSpread {
						bestFullSpread = spread
					}
					if maxL-minL >= 35 {
						sawFull = true
					}
				}
			}
			if !sawWaxing {
				t.Fatalf("cycle never reached crisp waxing quarter: max(right-left)=%.1f", bestWaxing)
			}
			if !sawWaning {
				t.Fatalf("cycle never reached crisp waning quarter: max(left-right)=%.1f", bestWaning)
			}
			if !sawFull {
				t.Fatalf("cycle never reached textured full moon: max interior spread=%.1f", bestFullSpread)
			}

			// Resting state settles immediately to the full moon with no pending frames.
			active = false
			data.Set(observe())
			tt.Frame()
			tt.Advance(400*time.Millisecond - refresh)
			if pending(tt) {
				t.Fatal("static WorkingMoon kept scheduling frames")
			}
			resting := tt.Image()
			if restCenter := avgLum(resting, 21, 16, 27, 20); restCenter < 160 {
				t.Fatalf("static WorkingMoon lost bright resting moon: center=%.1f", restCenter)
			}
		})
	}
}

func TestWorkingVisualHierarchyAndDetailsGrouping(t *testing.T) {
	// Verify visual hierarchy: Working status ink outshines subdued reading values and quiet idle Details.
	for _, dark := range []bool{true, false} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			ref := working.MetricsRef{Round: "5", Window: "hier"}
			snap := working.MetricsSnapshot{
				Ref: ref,
				Metrics: []working.Metric{
					{ID: "model", Label: "模型", Value: "Pro", Known: true, Group: "本轮身份"},
					{ID: "elapsed", Label: "耗时", Value: "1m 24s", Known: true, Group: "本轮读数"},
					{ID: "total", Label: "总计", Value: "24.8k", Unit: "Token", Known: true, Group: "本轮读数"},
					{ID: "speed", Label: "输出速度", Value: "≈ 42", Unit: "Token/s", Known: true, Group: "本轮读数"},
					{ID: "hit", Label: "缓存命中", Value: "85.7", Unit: "%", Known: true, Group: "质量"},
				},
			}
			d := working.BarData{
				Visible: true, Status: "Working", Execution: working.ExecutionWorking,
				AnimateActivity: true, Snapshot: snap, Slot: ref,
			}
			tt := newWindow(t, func() {
				ui.Current().SetTheme(theme.Theme(dark))
				working.WorkingBar(barData(d), working.BarOptions{})
			}, 780, 420, testkit.WithReduceMotion(true))

			img := tt.Image()
			bg := img.RGBAAt(4, 18)
			peakContrast := func(r ui.Rect) int {
				best := 0
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						p := img.RGBAAt(x, y)
						d := absInt(int(p.R)-int(bg.R)) + absInt(int(p.G)-int(bg.G)) + absInt(int(p.B)-int(bg.B))
						if d > best {
							best = d
						}
					}
				}
				return best
			}
			statusNode, ok := tt.AccessByRole(ui.RoleStatus, "Working")
			if !ok {
				t.Fatal("missing Working status")
			}
			valRect, ok := tt.Find("1m 24s")
			if !ok {
				t.Fatal("missing elapsed reading value")
			}
			detailNode, ok := tt.AccessByRole(ui.RoleButton, "详情")
			if !ok {
				t.Fatal("missing Details button")
			}
			statusContrast := peakContrast(statusNode.Bounds)
			valueContrast := peakContrast(valRect)
			detailContrast := peakContrast(detailNode.Bounds)
			if statusContrast <= valueContrast {
				t.Fatalf("dark=%v: status (%d) must have stronger contrast than reading value (%d)", dark, statusContrast, valueContrast)
			}
			if statusContrast <= detailContrast {
				t.Fatalf("dark=%v: status (%d) must have stronger contrast than idle Details (%d)", dark, statusContrast, detailContrast)
			}

			// Open Details popover: verify grouped headers and clean formatted values.
			tt.ClickAt(ui.Point{X: detailNode.Bounds.X + detailNode.Bounds.W/2, Y: detailNode.Bounds.Y + detailNode.Bounds.H/2})
			for _, want := range []string{"第 5 轮", "本轮身份", "本轮读数", "质量", "Pro", "1m 24s", "85.7 %"} {
				if !tt.HasText(want) {
					t.Fatalf("grouped details popover missing %q", want)
				}
			}
		})
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
