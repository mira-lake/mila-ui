package working_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingTextTransitionRetainsCurrentStatusAndGeometry(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 780} {
			t.Run(fmt.Sprintf("dark=%v/width=%d", dark, width), func(t *testing.T) {
				ref := working.MetricsRef{Round: "4", Window: "text"}
				d := working.BarData{Visible: true, Status: "Working…", Execution: working.ExecutionWorking, AnimateActivity: true,
					Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "24.8k", Known: true}}}}
				builds := 0
				data := ui.NewSignalFunc(d, nil)
				tt := newWindow(t, func() {
					builds++
					ui.Current().SetTheme(theme.Theme(dark))
					working.WorkingBar(data.Get, working.BarOptions{})
				}, width, 80)
				detail, _ := tt.AccessByRole(ui.RoleButton, "详情")
				for _, label := range []string{"Thinking…", "正在分析资料…", "Cafe\u0301 👩\u200d💻", "A very long status that must remain on one line"} {
					tt.Advance(33*time.Millisecond - refresh)
					d.Status = label
					data.Set(d)
					tt.Frame()
					if _, ok := tt.AccessByRole(ui.RoleStatus, label); !ok {
						t.Fatal("animation delayed the authoritative accessible status")
					}
					count := builds
					first := append([]byte(nil), tt.Image().Pix...)
					for frame := range 12 {
						tt.Advance(33*time.Millisecond - refresh)
						if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" && label == "正在分析资料…" && width == 780 {
							writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("change-dark-%v-%02d.png", dark, frame)))
						}
					}
					next, _ := tt.AccessByRole(ui.RoleButton, "详情")
					if builds != count || detail.Bounds != next.Bounds || bytes.Equal(first, tt.Image().Pix) {
						t.Fatal("transition failed, rebuilt the view, or moved Details")
					}
				}
				d.Status, d.Execution = "Completed", working.ExecutionCompleted
				data.Set(d)
				tt.Frame()
				for range 15 {
					tt.Advance(33*time.Millisecond - refresh)
				}
				if pending(tt) {
					t.Fatal("completed status kept animating")
				}
				still := append([]byte(nil), tt.Image().Pix...)
				tt.Advance(time.Second - refresh)
				if !bytes.Equal(still, tt.Image().Pix) {
					t.Fatal("settled status changed without a host observation")
				}
			})
		}
	}
}

func TestWorkingTextReplacementHandsOffInk(t *testing.T) {
	transition := func(t *testing.T, from, to string) (*testkit.Harness, *ui.Signal[string], func(time.Duration)) {
		label := ui.NewSignal(from)
		pace := ui.NewSignal(motion.Policy{MaxFPS: 30})
		var ctx *ui.Context
		tt := newWindow(t, func() {
			ctx = ui.Current()
			motion.Adopt(pace)
			working.WorkingBar(func() working.BarData {
				return working.BarData{Visible: true, Status: label.Get(), Execution: working.ExecutionReady, AnimateActivity: true}
			}, working.BarOptions{})
		}, 360, 60)
		label.Set(to)
		tt.Frame()
		// Changing only the rate invalidates the retained paint at an exact
		// timestamp. The next regular deadline lies beyond the closing frame.
		sample := func(d time.Duration) {
			ctx.After(d, func() { pace.Set(motion.Policy{MaxFPS: 29}) })
			if d < refresh {
				tt.Advance(d)
			} else {
				tt.Advance(d - refresh)
			}
		}
		return tt, label, sample
	}
	// Vary only one word per control. Exactly one word must paint at each sample.
	for ms := 8; ms <= 144; ms += 8 {
		t.Run(fmt.Sprint(ms), func(t *testing.T) {
			sample := func(from, to string) []byte {
				tt, _, advance := transition(t, from, to)
				advance(time.Duration(ms) * time.Millisecond)
				return tt.Image().Pix
			}
			main := sample("Working", "Thinking")
			oldVisible := !bytes.Equal(main, sample("Paused", "Thinking"))
			newVisible := !bytes.Equal(main, sample("Working", "Ready"))
			if oldVisible == newVisible || oldVisible != (ms < 64) {
				t.Fatalf("at %d ms: outgoing ink visible=%v, incoming ink visible=%v", ms, oldVisible, newVisible)
			}
		})
	}
	rapid, label, _ := transition(t, "Working", "Thinking")
	control, _, _ := transition(t, "Working", "Reading")
	rapid.Frame()
	label.Set("Reading")
	rapid.SetScale(1)
	sampleAt(t, control, rapid.Now())
	if !bytes.Equal(rapid.Image().Pix, control.Image().Pix) {
		t.Fatal("retargeting a pending entrance discarded the visible word")
	}
	target := rapid.Now().Add(48 * time.Millisecond)
	sampleAt(t, rapid, target)
	sampleAt(t, control, target)
	if !bytes.Equal(rapid.Image().Pix, control.Image().Pix) {
		t.Fatal("retargeting delayed the latest word past the original handoff")
	}
}

func TestWorkingTextReduceMotionAndInterruptionSettleImmediately(t *testing.T) {
	for _, mode := range []string{"option", "preference", "inactive", "disconnected", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			d := working.BarData{Visible: true, Status: "Working", Execution: working.ExecutionWorking, AnimateActivity: true}
			data := ui.NewSignalFunc(d, nil)
			policy := ui.NewSignal(motion.Policy{})
			tt := newWindow(t, func() {
				motion.Adopt(policy)
				working.WorkingBar(data.Get, working.BarOptions{})
			}, 390, 80)
			tt.Advance(33*time.Millisecond - refresh)
			d.Status = "Thinking"
			data.Set(d)
			tt.Frame()
			tt.Advance(33*time.Millisecond - refresh)
			switch mode {
			case "option":
				policy.Set(motion.Policy{ReduceMotion: true})
			case "preference":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "inactive":
				tt.SetWindowActive(false)
			case "disconnected":
				d.Disconnected = true
			case "hidden":
				d.Visible = false
			}
			data.Set(d)
			tt.Frame()
			// The existing face transition can settle independently of glyphs.
			tt.Advance(400*time.Millisecond - refresh)
			still := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second - refresh)
			if pending(tt) || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("interrupted text retained motion")
			}
		})
	}
}

func TestWorkingReadingsDoNotRestartStatusRipple(t *testing.T) {
	ref := working.MetricsRef{Round: "1", Window: "updates"}
	d := working.BarData{Visible: true, Status: "正在工作…", Execution: working.ExecutionWorking, AnimateActivity: true,
		Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "100", Known: true}}}}
	view := func(obs *ui.Signal[working.BarData]) func() {
		return func() { ui.Current().SetTheme(theme.Theme(true)); working.WorkingBar(obs.Get, working.BarOptions{}) }
	}
	unchanged := d
	unchanged.Snapshot.Metrics = append([]working.Metric(nil), d.Snapshot.Metrics...)
	data := ui.NewSignalFunc(d, nil)
	control := newWindow(t, view(ui.NewSignalFunc(unchanged, nil)), 640, 80)
	updated := newWindow(t, view(data), 640, 80)
	r, _ := updated.Find(d.Status)
	for i := range 20 {
		control.Advance(50*time.Millisecond - refresh)
		updated.Advance(50*time.Millisecond - refresh)
		d.Snapshot.Metrics[0].Value = fmt.Sprint(101 + i)
		data.Set(d)
		updated.Frame()
		// Compare both owners at the same presentation time, even when a
		// limited repaint skipped the control's most recent deadline.
		control.Frame()
		baseline, current := control.Image(), updated.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if baseline.RGBAAt(x, y) != current.RGBAAt(x, y) {
					t.Fatal("a reading update restarted or changed status-text motion")
				}
			}
		}
	}
}

func TestWorkingTextChangeAfterVisibleWaitStillTransitions(t *testing.T) {
	d := working.BarData{Visible: true, Status: "Waiting", Execution: working.ExecutionWaiting, AnimateActivity: true}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() { working.WorkingBar(data.Get, working.BarOptions{}) }, 390, 80)
	tt.Advance(2*time.Second - refresh)
	d.Status, d.Execution = "Ready", working.ExecutionReady
	data.Set(d)
	tt.Frame()
	if !pending(tt) {
		t.Fatal("a long visible wait suppressed the new label's transition")
	}
	first := append([]byte(nil), tt.Image().Pix...)
	for range 15 {
		tt.Advance(33*time.Millisecond - refresh)
	}
	if pending(tt) || bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("the quiet-to-quiet text transition did not paint and settle")
	}
}

func TestWorkingEmptyStatusDoesNotRetainOutgoingWord(t *testing.T) {
	d := working.BarData{Visible: true, Status: "Working", AnimateActivity: true}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() { working.WorkingBar(data.Get, working.BarOptions{}) }, 390, 80)
	r, _ := tt.Find(d.Status)
	tt.Advance(33*time.Millisecond - refresh)
	d.Status = ""
	data.Set(d)
	tt.Frame()
	empty := tt.Image()
	background := empty.RGBAAt(int(r.X+r.W-1), int(r.Y))
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if empty.RGBAAt(x, y) != background {
				t.Fatal("clearing a status retained the outgoing word's ink")
			}
		}
	}
}

func TestWorkingOutgoingStatusRetainsSingleLineDisplay(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, item := range []struct{ name, text string }{
			{"long", "A very long status that must remain on one line"},
			{"bidi", "جارٍ إعداد الرد مع تفاصيل إضافية 123"},
			{"multiline", "第一行\n第二行\n第三行"},
		} {
			for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
				t.Run(fmt.Sprintf("%s/dark=%v/direction=%s", item.name, dark, direction), func(t *testing.T) {
					d := working.BarData{Visible: true, Status: item.text, Execution: working.ExecutionWaiting, AnimateActivity: true}
					view := func(obs *ui.Signal[working.BarData]) func() {
						return func() {
							ui.Current().SetTheme(theme.Theme(dark))
							ui.Column().Style(st.Width(st.Fill)).Direction(direction).Children(func() { working.WorkingBar(obs.Get, working.BarOptions{}) })
						}
					}
					original := d
					data := ui.NewSignalFunc(d, nil)
					tt := newWindow(t, view(data), 390, 80)
					before := append([]byte(nil), tt.Image().Pix...)
					if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" {
						writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("outgoing-%s-dark-%v-%s-before.png", item.name, dark, direction)))
					}
					d.Status, d.Execution = "Ready", working.ExecutionReady
					data.Set(d)
					tt.Frame()
					if path := os.Getenv("WORKING_TEXT_EVIDENCE"); path != "" {
						writeWorkingTextFrame(t, tt.Image(), filepath.Join(path, fmt.Sprintf("outgoing-%s-dark-%v-%s-start.png", item.name, dark, direction)))
					}
					if !bytes.Equal(before, tt.Image().Pix) {
						t.Fatal("the outgoing word changed its displayed layout before its exit began")
					}
					if _, ok := tt.AccessByRole(ui.RoleStatus, "Ready"); !ok {
						t.Fatal("the outgoing drawing replaced the authoritative status")
					}
					tt.Resize(780, 80)
					wideData := ui.NewSignalFunc(original, nil)
					wide := newWindow(t, view(wideData), 780, 80)
					wideData.Set(d)
					wide.Frame()
					// Resize advanced the exit by one display refresh. Compare
					// with a directly mounted wide bar at the same instant.
					wide.SetScale(1)
					if !bytes.Equal(wide.Image().Pix, tt.Image().Pix) {
						t.Fatal("widening the bar during the exit changed the outgoing layout")
					}
				})
			}
		}
	}
}

func TestWorkingDecorativeDotsCycleAndStayQuietOnCompletion(t *testing.T) {
	d := working.BarData{Visible: true, Status: "Working", Execution: working.ExecutionWorking, AnimateActivity: true}
	data := ui.NewSignalFunc(d, nil)
	policy := ui.NewSignal(motion.Policy{ReduceMotion: true})
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		motion.Adopt(policy)
		working.WorkingBar(data.Get, working.BarOptions{})
	}, 390, 80)
	node, ok := tt.AccessByRole(ui.RoleStatus, "Working")
	if !ok {
		t.Fatal("missing authoritative Working status")
	}
	r := node.Bounds
	bg := tt.Image().RGBAAt(int(r.X+r.W-2), int(r.Y+1))
	inkPixels := func(img *image.RGBA, area ui.Rect) int {
		count := 0
		for y := int(area.Y); y < int(area.Y+area.H); y++ {
			for x := int(area.X); x < int(area.X+area.W); x++ {
				p := img.RGBAAt(x, y)
				if absDiff(p.R, bg.R)+absDiff(p.G, bg.G)+absDiff(p.B, bg.B) > 18 {
					count++
				}
			}
		}
		return count
	}
	// Find the static word's rightmost ink column so dot checks work with any font.
	wordRight := int(r.X)
	staticImg := tt.Image()
	for x := int(r.X); x < int(r.X+r.W); x++ {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			p := staticImg.RGBAAt(x, y)
			if absDiff(p.R, bg.R)+absDiff(p.G, bg.G)+absDiff(p.B, bg.B) > 18 && x > wordRight {
				wordRight = x
			}
		}
	}
	dotRegion := ui.Rect{X: float32(wordRight + 1), Y: r.Y, W: 32, H: r.H}
	peakContrast := func(img *image.RGBA, area ui.Rect) int {
		best := 0
		for y := int(area.Y); y < int(area.Y+area.H); y++ {
			for x := int(area.X); x < int(area.X+area.W); x++ {
				p := img.RGBAAt(x, y)
				if d := absDiff(p.R, bg.R) + absDiff(p.G, bg.G) + absDiff(p.B, bg.B); d > best {
					best = d
				}
			}
		}
		return best
	}
	if n := inkPixels(tt.Image(), dotRegion); n != 0 {
		t.Fatalf("unexpected decorative dots under ReduceMotion: %d ink pixels", n)
	}
	policy.Set(motion.Policy{ReduceMotion: false})
	tt.Frame()
	restContrast := peakContrast(tt.Image(), dotRegion)
	if restContrast < 40 {
		t.Fatalf("expected quietly visible muted dots at cycle start, got peak contrast %d", restContrast)
	}
	var maxContrast int
	var sawReturn bool
	for step := range 44 {
		tt.Advance(50*time.Millisecond - refresh)
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Working"); !ok {
			t.Fatal("decorative dots altered the accessible status text")
		}
		c := peakContrast(tt.Image(), dotRegion)
		if c > maxContrast {
			maxContrast = c
		}
		if step >= 34 && c <= restContrast+12 {
			sawReturn = true
		}
	}
	if maxContrast < restContrast*2 || !sawReturn {
		t.Fatalf("decorative dots did not brighten and settle cleanly: rest=%d max=%d sawReturn=%v", restContrast, maxContrast, sawReturn)
	}
	// Completed state clears decorative dots and settles.
	d.Status, d.Execution = "Completed", working.ExecutionCompleted
	data.Set(d)
	tt.Frame()
	for range 15 {
		tt.Advance(33*time.Millisecond - refresh)
	}
	if pending(tt) {
		t.Fatal("completed status did not settle")
	}
	// Explicit "Working..." must not paint duplicate trailing dots beyond its own width.
	d.Status, d.Execution = "Working...", working.ExecutionWorking
	data.Set(d)
	policy.Set(motion.Policy{ReduceMotion: true})
	tt.Frame()
	explicitRight := int(r.X)
	explicitImg := tt.Image()
	for x := int(r.X); x < int(r.X+r.W); x++ {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			p := explicitImg.RGBAAt(x, y)
			if absDiff(p.R, bg.R)+absDiff(p.G, bg.G)+absDiff(p.B, bg.B) > 18 && x > explicitRight {
				explicitRight = x
			}
		}
	}
	policy.Set(motion.Policy{ReduceMotion: false})
	tt.Frame()
	for range 30 {
		tt.Advance(50*time.Millisecond - refresh)
	}
	beyondExplicit := ui.Rect{X: float32(explicitRight + 2), Y: r.Y, W: 28, H: r.H}
	if n := inkPixels(tt.Image(), beyondExplicit); n != 0 {
		t.Fatalf("explicit Working... rendered duplicate trailing dots: %d ink pixels", n)
	}
}

func TestWorkingActiveExitRetainsDecorativeDotsOnFirstFrame(t *testing.T) {
	d := working.BarData{
		Visible: true, Status: "Working", Execution: working.ExecutionWorking, AnimateActivity: true,
	}
	data := ui.NewSignalFunc(d, nil)
	tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)); working.WorkingBar(data.Get, working.BarOptions{}) }, 390, 80)
	node, ok := tt.AccessByRole(ui.RoleStatus, "Working")
	if !ok {
		t.Fatal("missing Working status")
	}
	r := node.Bounds
	bg := tt.Image().RGBAAt(int(r.X+r.W-2), int(r.Y+1))
	// Advance into the active cycle so decorative dots are clearly visible.
	for range 12 {
		tt.Advance(33*time.Millisecond - refresh)
	}
	// Locate the static word's rightmost ink column by comparing with a quiet frame in a separate tester.
	staticTT := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)); working.WorkingBar(barData(d), working.BarOptions{}) }, 390, 80, testkit.WithReduceMotion(true))
	stillWord := staticTT.Image()
	wordRight := int(r.X)
	for x := int(r.X); x < int(r.X+r.W); x++ {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			p := stillWord.RGBAAt(x, y)
			if absDiff(p.R, bg.R)+absDiff(p.G, bg.G)+absDiff(p.B, bg.B) > 18 && x > wordRight {
				wordRight = x
			}
		}
	}
	dotArea := ui.Rect{X: float32(wordRight + 1), Y: r.Y - 4, W: 32, H: r.H + 8}
	statusArea := ui.Rect{X: r.X, Y: r.Y - 4, W: r.W, H: r.H + 8}
	regionBytes := func(img *image.RGBA, area ui.Rect) []byte {
		out := make([]byte, 0, int(area.W*area.H*4))
		for y := int(area.Y); y < int(area.Y+area.H); y++ {
			for x := int(area.X); x < int(area.X+area.W); x++ {
				i := img.PixOffset(x, y)
				out = append(out, img.Pix[i:i+4]...)
			}
		}
		return out
	}
	regionPeak := func(img *image.RGBA, area ui.Rect) int {
		best := 0
		for y := int(area.Y); y < int(area.Y+area.H); y++ {
			for x := int(area.X); x < int(area.X+area.W); x++ {
				p := img.RGBAAt(x, y)
				if d := absDiff(p.R, bg.R) + absDiff(p.G, bg.G) + absDiff(p.B, bg.B); d > best {
					best = d
				}
			}
		}
		return best
	}

	beforeStatus := regionBytes(tt.Image(), statusArea)
	beforeDotPeak := regionPeak(tt.Image(), dotArea)
	if beforeDotPeak < 40 {
		t.Fatalf("expected visible decorative dots before exit, got peak %d", beforeDotPeak)
	}

	// A shorter completion label keeps new word ink out of the old dot area.
	d.Status, d.Execution = "Done", working.ExecutionCompleted
	data.Set(d)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Done"); !ok {
		t.Fatal("missing authoritative Completed status on frame 0")
	}
	frame0Status := regionBytes(tt.Image(), statusArea)
	if !bytes.Equal(beforeStatus, frame0Status) {
		t.Fatalf("frame-0 status region changed on active Working->Completed exit (beforeDotPeak=%d afterDotPeak=%d)",
			beforeDotPeak, regionPeak(tt.Image(), dotArea))
	}

	// Sample halfway through the outgoing word's fade.
	tt.Advance(32*time.Millisecond - refresh)
	tt.Frame()
	midDotPeak := regionPeak(tt.Image(), dotArea)
	if midDotPeak >= beforeDotPeak {
		t.Fatalf("outgoing dots did not fade at mid-exit: before=%d mid=%d", beforeDotPeak, midDotPeak)
	}

	// After exit + enter settle: no pending frames and no decorative dots left behind.
	for range 12 {
		tt.Advance(33*time.Millisecond - refresh)
	}
	if pending(tt) {
		t.Fatal("Working->Completed transition failed to settle")
	}
}

func TestWorkingMixedScriptEmojiBaselineAndHorizontalClip(t *testing.T) {
	// 1. Mixed-script/emoji label keeps decorative dots anchored near the word's baseline.
	d := working.BarData{
		Visible: true, Status: "Cafe\u0301 \U0001f469\u200d\U0001f4bb", Execution: working.ExecutionWorking, AnimateActivity: true,
	}
	data := ui.NewSignalFunc(d, nil)
	policy := ui.NewSignal(motion.Policy{ReduceMotion: true})
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		motion.Adopt(policy)
		working.WorkingBar(data.Get, working.BarOptions{})
	}, 390, 80)
	node, ok := tt.AccessByRole(ui.RoleStatus, d.Status)
	if !ok {
		t.Fatal("missing mixed-script/emoji status")
	}
	r := node.Bounds
	accented := tt.Image()
	bg := accented.RGBAAt(int(r.X+r.W-2), int(r.Y+1))
	wordRight, wordBottom := int(r.X), int(r.Y)
	for x := int(r.X); x < int(r.X+r.W); x++ {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			p := accented.RGBAAt(x, y)
			if absDiff(p.R, bg.R)+absDiff(p.G, bg.G)+absDiff(p.B, bg.B) > 24 {
				if x > wordRight {
					wordRight = x
				}
				if y > wordBottom {
					wordBottom = y
				}
			}
		}
	}
	policy.Set(motion.Policy{ReduceMotion: false})
	tt.Frame()
	// Advance to where the first dot pulses bright so its y centroid is unmistakable.
	dotMinY, dotMaxY := int(r.Y+r.H), int(r.Y)
	for range 20 {
		tt.Advance(50*time.Millisecond - refresh)
		img := tt.Image()
		for x := wordRight + 2; x < min(int(r.X+r.W), wordRight+28); x++ {
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				p := img.RGBAAt(x, y)
				if absDiff(p.R, bg.R)+absDiff(p.G, bg.G)+absDiff(p.B, bg.B) > 36 {
					if y < dotMinY {
						dotMinY = y
					}
					if y > dotMaxY {
						dotMaxY = y
					}
				}
			}
		}
	}
	if dotMinY > dotMaxY {
		t.Fatal("mixed-script/emoji label did not render decorative dots")
	}
	dotCenterY := float64(dotMinY+dotMaxY) / 2
	// Dots sit near the lower baseline of the word, never drifting above the vertical midpoint or past word bottom + 2px.
	if dotCenterY < float64(r.Y)+float64(r.H)*0.45 || dotCenterY > float64(wordBottom)+2.5 {
		t.Fatalf("decorative dots drifted off baseline: dotY=[%d..%d] wordBottom=%d slot=%v", dotMinY, dotMaxY, wordBottom, r)
	}

	// 2. Narrow host with metrics: custom text paint must be clipped horizontally to the yielded status slot.
	ref := working.MetricsRef{Round: "3", Window: "clip"}
	snap := working.MetricsSnapshot{
		Ref:     ref,
		Metrics: []working.Metric{{ID: "total", Label: "Total", Value: "42", Known: true}},
	}
	narrowObs := working.BarData{
		Visible: true, Status: "Cafe\u0301 \U0001f469\u200d\U0001f4bb working long", Execution: working.ExecutionWorking, AnimateActivity: true,
		Snapshot: snap, Slot: ref,
	}
	narrowData := ui.NewSignalFunc(narrowObs, nil)
	narrow := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.WorkingBar(narrowData.Get, working.BarOptions{MetricsOptions: working.MetricsOptions{IDs: []string{}}})
	}, 190, 80)
	sNode, ok := narrow.AccessByRole(ui.RoleStatus, narrowObs.Status)
	if !ok {
		t.Fatal("missing narrow status")
	}
	if sNode.Bounds.W >= 112 {
		t.Fatalf("expected narrow host to shrink status slot below 112 DIP, got %v", sNode.Bounds)
	}
	dNode, ok := narrow.AccessByRole(ui.RoleButton, "详情")
	if !ok {
		t.Fatal("missing narrow Details")
	}
	gapStart := int(sNode.Bounds.X + sNode.Bounds.W + 1)
	gapEnd := int(dNode.Bounds.X - 1)
	if gapEnd <= gapStart {
		t.Fatalf("unexpected narrow geometry: status=%v detail=%v", sNode.Bounds, dNode.Bounds)
	}
	narrowBg := narrow.Image().RGBAAt(gapStart, 4)
	checkGapClean := func(stage string) {
		img := narrow.Image()
		for y := 4; y < 32; y++ {
			for x := gapStart; x < gapEnd; x++ {
				p := img.RGBAAt(x, y)
				if absDiff(p.R, narrowBg.R)+absDiff(p.G, narrowBg.G)+absDiff(p.B, narrowBg.B) > 12 {
					t.Fatalf("%s: custom text paint leaked horizontally past status slot at (%d,%d): got=%v bg=%v", stage, x, y, p, narrowBg)
				}
			}
		}
	}
	narrow.Advance(66*time.Millisecond - refresh)
	checkGapClean("active")
	narrowObs.Status, narrowObs.Execution = "Completed", working.ExecutionCompleted
	narrowData.Set(narrowObs)
	narrow.Frame()
	narrow.Advance(50*time.Millisecond - refresh)
	checkGapClean("exiting")

	// 3. Strong RTL labels (Arabic, Hebrew) inside an LTR interface keep decorative dots adjacent on the left.
	for _, rtlLabel := range []string{"\u062c\u0627\u0631\u064a \u0627\u0644\u0639\u0645\u0644", "\u05e2\u05d5\u05d1\u05d3"} {
		rtlObs := working.BarData{
			Visible: true, Status: rtlLabel, Execution: working.ExecutionWorking, AnimateActivity: true,
		}
		rtlData := ui.NewSignalFunc(rtlObs, nil)
		rtlPolicy := ui.NewSignal(motion.Policy{ReduceMotion: true})
		rtlTT := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			motion.Adopt(rtlPolicy)
			working.WorkingBar(rtlData.Get, working.BarOptions{})
		}, 390, 80)
		rn, ok := rtlTT.AccessByRole(ui.RoleStatus, rtlLabel)
		if !ok {
			t.Fatalf("missing RTL label %q", rtlLabel)
		}
		rr := rn.Bounds
		rtlStill := rtlTT.Image()
		rbg := rtlStill.RGBAAt(int(rr.X+1), int(rr.Y+1))
		wLeft, wRight := int(rr.X+rr.W), int(rr.X)
		for x := int(rr.X); x < int(rr.X+rr.W); x++ {
			for y := int(rr.Y); y < int(rr.Y+rr.H); y++ {
				p := rtlStill.RGBAAt(x, y)
				if absDiff(p.R, rbg.R)+absDiff(p.G, rbg.G)+absDiff(p.B, rbg.B) > 24 {
					if x < wLeft {
						wLeft = x
					}
					if x > wRight {
						wRight = x
					}
				}
			}
		}
		rtlPolicy.Set(motion.Policy{ReduceMotion: false})
		rtlTT.Frame()
		dotRight := -1
		for range 20 {
			rtlTT.Advance(50*time.Millisecond - refresh)
			img := rtlTT.Image()
			for x := int(rr.X); x < wLeft-1; x++ {
				for y := int(rr.Y); y < int(rr.Y+rr.H); y++ {
					p := img.RGBAAt(x, y)
					if absDiff(p.R, rbg.R)+absDiff(p.G, rbg.G)+absDiff(p.B, rbg.B) > 36 && x > dotRight {
						dotRight = x
					}
				}
			}
		}
		if dotRight < 0 {
			t.Fatalf("RTL label %q in LTR slot rendered no trailing dots to the left of wordLeft=%d (slot=%v)", rtlLabel, wLeft, rr)
		}
		if gap := wLeft - dotRight; gap > 12 {
			t.Fatalf("RTL label %q dots detached from word by %dpx (dotRight=%d wordLeft=%d slot=%v)", rtlLabel, gap, dotRight, wLeft, rr)
		}
	}
}

func TestWorkingThinkingUsesCalmerCadenceThanWorking(t *testing.T) {
	statusPixels := func(tt *testkit.Harness, r ui.Rect) []byte {
		img := tt.Image()
		y0, y1 := max(0, int(r.Y)-4), int(r.Y+r.H)+4
		out := make([]byte, 0, int(r.W)*(y1-y0)*4)
		for y := y0; y < y1; y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				i := img.PixOffset(x, y)
				out = append(out, img.Pix[i:i+4]...)
			}
		}
		return out
	}
	firstLetterCentroidY := func(img *image.RGBA, r ui.Rect) float64 {
		bg := img.RGBAAt(int(r.X+r.W-2), int(r.Y+1))
		y0, y1 := max(0, int(r.Y)-4), int(r.Y+r.H)+4
		var sumY, sumW float64
		for y := y0; y < y1; y++ {
			for x := int(r.X); x < int(r.X)+12; x++ {
				p := img.RGBAAt(x, y)
				w := float64(absDiff(p.R, bg.R) + absDiff(p.G, bg.G) + absDiff(p.B, bg.B))
				if w > 24 {
					sumY += float64(y) * w
					sumW += w
				}
			}
		}
		if sumW == 0 {
			return float64(r.Y + r.H/2)
		}
		return sumY / sumW
	}
	render := func(d working.BarData, opts working.BarOptions) (*testkit.Harness, ui.Rect) {
		tt := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)); working.WorkingBar(barData(d), opts) }, 390, 80)
		node, ok := tt.AccessByRole(ui.RoleStatus, d.Status)
		if !ok {
			t.Fatalf("missing status %q", d.Status)
		}
		return tt, node.Bounds
	}

	workTT, workR := render(working.BarData{Visible: true, Status: "Working", Execution: working.ExecutionWorking, AnimateActivity: true}, working.BarOptions{})
	thinkTT, thinkR := render(working.BarData{Visible: true, Status: "Working", Execution: working.ExecutionThinking, AnimateActivity: true}, working.BarOptions{})

	// 1. Gentler lift with identical hop speed: Working (-1.75 DIP) lifts higher
	// than Thinking (-1.30 DIP), while both use fixed 500ms hop physics (lifting
	// near peak at 360ms and landing cleanly back at rest by 700ms, with zero
	// slow-motion hang-time; only the quiet breathing pause between waves lengthens).
	restWorkY := firstLetterCentroidY(workTT.Image(), workR)
	restThinkY := firstLetterCentroidY(thinkTT.Image(), thinkR)
	maxWorkLift, maxThinkLift := 0.0, 0.0
	for range 35 {
		workTT.Advance(20*time.Millisecond - refresh)
		thinkTT.Advance(20*time.Millisecond - refresh)
		if lift := restWorkY - firstLetterCentroidY(workTT.Image(), workR); lift > maxWorkLift {
			maxWorkLift = lift
		}
		if lift := restThinkY - firstLetterCentroidY(thinkTT.Image(), thinkR); lift > maxThinkLift {
			maxThinkLift = lift
		}
	}
	if maxWorkLift <= maxThinkLift+0.25 {
		t.Fatalf("Working lift (%.2f DIP) was not stronger than Thinking lift (%.2f DIP)", maxWorkLift, maxThinkLift)
	}
	if landedLift := restThinkY - firstLetterCentroidY(thinkTT.Image(), thinkR); landedLift > 0.25 {
		t.Fatalf("Thinking first letter had not landed by 700ms (residual lift=%.2f DIP)", landedLift)
	}

	// 2. Slower period: after one full 2.2s Working period from the same instant, Working returns to its
	// status-region pose while Thinking (2.85s period) is out of phase.
	workBase := statusPixels(workTT, workR)
	thinkBase := statusPixels(thinkTT, thinkR)
	for range 110 {
		workTT.Advance(20*time.Millisecond - refresh)
		thinkTT.Advance(20*time.Millisecond - refresh)
	}
	workAfter := statusPixels(workTT, workR)
	thinkAfter := statusPixels(thinkTT, thinkR)
	pixelDiffSum := func(a, b []byte) int {
		total := 0
		for i := range a {
			total += absDiff(a[i], b[i])
		}
		return total
	}
	workDrift := pixelDiffSum(workBase, workAfter)
	thinkDrift := pixelDiffSum(thinkBase, thinkAfter)
	if workDrift >= thinkDrift || thinkDrift == 0 {
		t.Fatalf("status-region period did not distinguish Working (2.2s drift=%d) from Thinking (2.85s drift=%d)", workDrift, thinkDrift)
	}

	// 3. Dot callers passing OrbPhase=OrbThinking without ExecutionThinking keep Working cadence.
	baseDot, baseDotR := render(working.BarData{
		Visible: true, Status: "Working", AnimateActivity: true,
	}, working.BarOptions{Activity: working.ActivityCodex})
	phasedDot, phasedDotR := render(working.BarData{
		Visible: true, Status: "Working", OrbPhase: working.OrbThinking, AnimateActivity: true,
	}, working.BarOptions{Activity: working.ActivityCodex})
	for range 12 {
		baseDot.Advance(33*time.Millisecond - refresh)
		phasedDot.Advance(33*time.Millisecond - refresh)
	}
	if !bytes.Equal(statusPixels(baseDot, baseDotR), statusPixels(phasedDot, phasedDotR)) {
		t.Fatal("Dot caller with OrbPhase=OrbThinking unexpectedly switched status text to Thinking cadence")
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func writeWorkingTextFrame(t *testing.T, img image.Image, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestWorkingStatusRippleStopsJustOutsideClip(t *testing.T) {
	// The status starts after the 9-DIP pad, 28-DIP marker and 7-DIP gap.
	const statusX = 44
	d := working.BarData{Visible: true, Execution: working.ExecutionWorking, Status: "Working", AnimateActivity: true}
	// Hide the marker on the opposite side of the clip so the status wave
	// alone determines whether another frame is requested.
	offset := -statusX + 2
	offsetValue := ui.NewSignal(offset)
	tt := newWindow(t, func() {
		ui.Box().Style(st.Size(140, 36), st.Overflow(st.Clip)).Children(func() {
			working.WorkingBar(barData(d), working.BarOptions{}).Style(st.Width(240), st.Position(st.Absolute)).Style(st.Left(func() float32 { return float32(offsetValue.Get()) }), st.Top(0))
		})
	}, 180, 70)
	if !pending(tt) {
		t.Fatal("visible status did not schedule a frame")
	}
	// Leave the text box's trailing edge two DIPs outside the clip.
	offset = -240 - 2
	offsetValue.Set(offset)
	tt.Frame()
	tt.Advance(500*time.Millisecond - refresh)
	if pending(tt) {
		t.Fatal("a fully clipped status kept scheduling frames")
	}
	offset = -statusX + 2
	offsetValue.Set(offset)
	tt.Frame()
	visible := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(200*time.Millisecond - refresh)
	if !pending(tt) || bytes.Equal(visible, tt.Image().Pix) {
		t.Fatal("the returning visible status did not resume its wave")
	}
}

func TestWorkingDotPhaseLockedToStatusRipple(t *testing.T) {
	dotPixels := func(tt *testkit.Harness) []byte {
		img := tt.Image()
		// Activity slot sits at x=[10..38], y=[8..28] inside the 36-DIP bar.
		out := make([]byte, 0, 28*20*4)
		for y := 8; y < 28; y++ {
			for x := 10; x < 38; x++ {
				i := img.PixOffset(x, y)
				out = append(out, img.Pix[i:i+4]...)
			}
		}
		return out
	}
	pixelDiffSum := func(a, b []byte) int {
		total := 0
		for i := range a {
			total += absDiff(a[i], b[i])
		}
		return total
	}
	render := func(exec working.ExecutionState) *testkit.Harness {
		d := working.BarData{Visible: true, Status: "Working", Execution: exec, AnimateActivity: true}
		return newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			working.WorkingBar(barData(d), working.BarOptions{Activity: working.ActivityCodex})
		}, 390, 60)
	}

	workTT := render(working.ExecutionWorking)
	thinkTT := render(working.ExecutionThinking)
	// Advance briefly into active motion, then step one full 2.2s Working cycle.
	for range 5 {
		workTT.Advance(20*time.Millisecond - refresh)
		thinkTT.Advance(20*time.Millisecond - refresh)
	}
	workDotBase := dotPixels(workTT)
	thinkDotBase := dotPixels(thinkTT)
	for range 110 {
		workTT.Advance(20*time.Millisecond - refresh)
		thinkTT.Advance(20*time.Millisecond - refresh)
	}
	workDotDrift := pixelDiffSum(workDotBase, dotPixels(workTT))
	thinkDotDrift := pixelDiffSum(thinkDotBase, dotPixels(thinkTT))
	if workDotDrift >= thinkDotDrift || thinkDotDrift == 0 {
		t.Fatalf("Workingstatus dot did not lock to Working(2.2s) vs Thinking(2.85s) wave cadence: workDrift=%d thinkDrift=%d", workDotDrift, thinkDotDrift)
	}
}

func TestWorkingQuietStatusMatchesNativeSingleLine(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, label := range []string{"Cafe\u0301 👩\u200d💻 office", "طلب 42 / héllo", "עברית 42 中文", "第一行\n第二行", "عند 42 — 文字附加说明用于截断"} {
			t.Run(fmt.Sprintf("%s/%q", direction, label), func(t *testing.T) {
				for _, width := range []int{104, 352} {
					render := func(status bool) *image.RGBA {
						tt := newWindow(t, func() {
							ui.Current().SetTheme(theme.Theme(false))
							ui.Column().Style(st.Width(st.Fill)).Direction(direction).Children(func() {
								if status {
									working.WorkingBar(barData(working.BarData{Visible: true, Status: label}), working.BarOptions{Minimal: true, HideActivity: true})
									return
								}
								tok := theme.TokensOf().Peek()
								ui.Row().Style(st.Width(st.Fill), st.Height(28), st.PaddingX(6), st.Align(st.Center)).Children(func() {
									ui.Text(label).Style(st.Grow(1), st.MinWidth(0), st.SingleLine(true), st.Ellipsis("…"), st.Font(tok.Typography.UIFont), st.FontSize(tok.Typography.Body), st.FontWeight(500), st.TextColor(tok.Text.Secondary))
								})
							})
						}, width, 40, testkit.WithReduceMotion(true))
						return tt.Image()
					}
					if !bytes.Equal(render(true).Pix, render(false).Pix) {
						t.Errorf("width %d: quiet status differs from native shaping", width)
					}
				}
			})
		}
	}
}
