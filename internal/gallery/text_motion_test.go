package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
)

func TestTextMotionGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("TextMotion-01")
	if !ok || e.Legacy || e.Index != textMotionPage || e.NavigationGroup != "视觉与动效" || e.NavigationModule != "文本动效" ||
		e.Topic != "text-motion" || e.sections == nil {
		t.Fatalf("unexpected TextMotion-01 catalog metadata: %+v ok=%v", e, ok)
	}

	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.locale = "en"
	s.RestoreBrowserLocation("#components/TextMotion-01")
	tt := newGalleryTester(t, s.View, 1280, 1600)
	tt.SetLocale("en")

	// Preview shimmer defaults to false (quiescent overview) while detail starts live.
	if s.TextMotions.Previews[0].ShimmerActive.Peek() {
		t.Fatal("catalog preview shimmer should stay quiescent by default")
	}
	if !s.TextMotions.Forms[0].ShimmerActive.Peek() {
		t.Fatal("detail shimmer should start active")
	}

	// Interactive Replay, Next state, and +10 mutate only the detail model.
	beforeKey := s.TextMotions.Forms[0].BlurKey.Peek()
	mustClick(t, tt, "Replay")
	if s.TextMotions.Forms[0].BlurKey.Peek() != beforeKey+1 || s.TextMotions.Previews[0].BlurKey.Peek() != 0 {
		t.Fatal("Replay did not isolate detail BlurKey from preview")
	}

	mustClick(t, tt, "Next state")
	if s.TextMotions.Forms[0].SwapIndex.Peek() != 1 || s.TextMotions.Previews[0].SwapIndex.Peek() != 0 {
		t.Fatal("Next state did not isolate detail SwapIndex from preview")
	}

	mustClick(t, tt, "+10")
	if s.TextMotions.Forms[0].NumericValue.Peek() != 1294 || s.TextMotions.Previews[0].NumericValue.Peek() != 1284 {
		t.Fatal("+10 did not isolate detail NumericValue from preview")
	}

	// Enable ReduceMotion: checkbox click settles, then continuous shimmer and
	// freshly triggered motion schedule zero frames.
	mustClick(t, tt, "Reduce motion")
	if !s.TextMotions.Forms[0].Reduced.Peek() {
		t.Fatal("Reduce motion checkbox did not update form state")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("TextMotion-01 detail kept scheduling frames under Reduce motion")
	}
	mustClick(t, tt, "Replay")
	mustClick(t, tt, "Next state")
	mustClick(t, tt, "+10")
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("TextMotion-01 scheduled motion frames while Reduce motion was active")
	}

	// Verify static compiled source stays invariant across live settings.
	detail := s.textMotionSections()
	src := detail.resolveCode()
	if detail.BuildCode != nil || src != compiledExample("TextMotion-01") {
		t.Fatalf("TextMotion-01 code mismatch (dynamic=%v)", detail.BuildCode != nil)
	}
	for _, want := range []string{"motion.BlurOutUp", "motion.TextShimmer", "motion.TextSwap", "motion.NumericText"} {
		if !strings.Contains(src, want) {
			t.Fatalf("compiled snippet missing %q:\n%s", want, src)
		}
	}
}

func TestTextMotionGalleryNarrowAndBilingual(t *testing.T) {
	for _, tc := range []struct {
		name   string
		locale string
		width  int
	}{
		{"zh-narrow", "zh-Hans", 390},
		{"en-wide", "en", 1280},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.RestoreBrowserLocation("#components/TextMotion-01")
			tt := newGalleryTester(t, s.View, float32(tc.width), 1600)
			tt.SetLocale(tc.locale)
			if !tt.HasText("BlurOutUp") || !tt.HasText("TextShimmer") || !tt.HasText("TextSwap") || !tt.HasText("NumericText") {
				t.Fatalf("%s: missing expected text motion sections", tc.name)
			}
			// Navigating away hides detail and stops continuous shimmer frames.
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s: hidden TextMotion-01 detail kept scheduling frames on overview", tc.name)
			}
		})
	}
}

func TestTextMotionSwapCopyAndDistinctElapsed(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.locale = locale
			s.TextMotions.ensure().Forms[0].Reduced.Set(true)
			s.RestoreBrowserLocation("#components/TextMotion-01")
			tt := newGalleryTester(t, s.View, 1280, 1600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			wantElapsed := []string{"0.2s", "1.4s", "2.1s"}
			seen := make(map[string]bool, 3)
			for phase := range 3 {
				s.TextMotions.Forms[0].SwapIndex.Set(phase)
				tt.Frame()
				if !tt.HasText(wantElapsed[phase]) {
					t.Fatalf("%s phase %d: missing distinct elapsed readout %q", locale, phase, wantElapsed[phase])
				}
				seen[wantElapsed[phase]] = true
				if phase == 2 {
					status := textMotionCopy(locale, "SwapStatusReady")
					summary := textMotionCopy(locale, "SwapSummaryReady")
					if status == summary {
						t.Fatalf("%s ready phase duplicates status and summary (%q)", locale, status)
					}
					if !tt.HasText(status) || !tt.HasText(summary) {
						t.Fatalf("%s ready phase missing status %q or summary %q", locale, status, summary)
					}
				}
			}
			if len(seen) != 3 {
				t.Fatalf("%s: expected 3 distinct elapsed readouts, got %v", locale, seen)
			}
		})
	}
}

func TestTextMotionShimmerStageStopsImmediately(t *testing.T) {
	d := new(textMotionFamily).ensure().Forms[0]
	tt := newGalleryTester(t, func() { renderTextMotionShimmerStage(&d) }, 540, 150)
	moving := func() {
		t.Helper()
		before := tt.Stats()
		tt.Advance(100 * time.Millisecond)
		if tt.Stats().Painted == before.Painted || (tt.Timers() == 0 && !tt.FrameRequested()) {
			t.Fatal("the visible shimmer sample did not animate")
		}
	}
	stopped := func(reason string) {
		t.Helper()
		if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
			t.Fatalf("%s shimmer scheduled work: timers=%d frame=%t animating=%t", reason, tt.Timers(), tt.FrameRequested(), tt.Animating())
		}
	}
	moving()
	d.ShimmerActive.Set(false)
	tt.Frame()
	stopped("paused")
	d.ShimmerActive.Set(true)
	tt.Frame()
	moving()
	tt.SetWindowHidden(true)
	stopped("hidden")
	tt.SetWindowHidden(false)
	moving()
}

func TestTextMotionShimmerBusyAndIsolation(t *testing.T) {
	f := new(textMotionFamily).ensure()
	d := &f.Forms[0]
	visible := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(visible, func() { renderTextMotion(d) }) }, 980, 1420)
	check := func(busy bool) {
		t.Helper()
		status, ok := tt.AccessByRole(ui.RoleStatus, "")
		if !ok || status.Busy != busy {
			t.Fatalf("shimmer status=%+v found=%t want busy=%t", status, ok, busy)
		}
	}
	check(true)
	tt.Advance(time.Second)
	stats := tt.Stats()
	tt.Advance(100 * time.Millisecond)
	if stats.Made != tt.Stats().Made || stats.Arranged != tt.Stats().Arranged || stats.Painted == tt.Stats().Painted {
		t.Fatalf("shimmer should only repaint: %+v -> %+v", stats, tt.Stats())
	}

	// The active checkbox retracts its check mark while the shimmer is already still.
	checked := ui.NewSignal(true)
	control := newGalleryTester(t, func() {
		checkbox.Checkbox(checked, checkbox.Options{Label: func() string { return textMotionCopy(ui.Current().Locale(), "ShimmerActive") }})
	}, 320, 60)
	d.ShimmerActive.Set(false)
	checked.Set(false)
	for frame := 1; ; frame++ {
		tt.Frame()
		control.Frame()
		check(false)
		if frame == 1 && (!control.Animating() || !control.FrameRequested()) {
			t.Fatal("expected the checkbox to animate on deselection")
		}
		if tt.Timers() != 0 || control.Timers() != 0 || tt.FrameRequested() != control.FrameRequested() || tt.Animating() != control.Animating() {
			t.Fatalf("pause frame %d: page timers=%d frame=%t animating=%t, checkbox timers=%d frame=%t animating=%t",
				frame, tt.Timers(), tt.FrameRequested(), tt.Animating(), control.Timers(), control.FrameRequested(), control.Animating())
		}
		if !control.Animating() && !control.FrameRequested() {
			break
		}
		if frame >= 60 {
			t.Fatal("checkbox feedback did not settle")
		}
	}
	settled := tt.Stats().Frames
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() || tt.Stats().Frames != settled {
		t.Fatal("paused page kept drawing after checkbox feedback ended")
	}
	d.ShimmerPhrase.Set("en-compile")
	d.ShimmerCadence.Set("fast")
	tt.Frame()
	if !tt.HasText("Compiling workspace…") {
		t.Fatal("new shimmer configuration missing")
	}
	check(false)
	d.ShimmerActive.Set(true)
	tt.Frame()
	check(true)
	visible.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || tt.FrameRequested() || tt.Animating() {
		t.Errorf("hidden shimmer kept work: timers=%d frame=%t animating=%t", tt.Timers(), tt.FrameRequested(), tt.Animating())
	}
	visible.Set(true)
	tt.Frame()
	check(true)
	if !tt.HasText("Compiling workspace…") || f.Modules[0].ShimmerPhrase.Peek() != "zh-think" {
		t.Fatal("lost or shared shimmer selection")
	}
}

func TestTextMotionCopiedUsage(t *testing.T) {
	testCopiedUsage(t, `package input_test
import (
	"strconv"
	"testing"
	"time"
	"github.com/egoist/mygo/ui"
)
func TestCopiedNumericMotion(t *testing.T) {
	model := &struct {
		ReplayCount *ui.Signal[int]
		Busy        *ui.Signal[bool]
		StatusLabel *ui.Signal[string]
		Count       *ui.Signal[int]
	}{
		ReplayCount: ui.NewSignal(0),
		Busy:        ui.NewSignal(false),
		StatusLabel: ui.NewSignal("Ready"),
		Count:       ui.NewSignal(1284),
	}
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
`+compiledExample("TextMotion-01")+`
		})
	}, 760, 400)
	defer tt.Close()
	tt.Frame()
	tt.Advance(2*time.Second)
	start := model.Count.Peek()
	for _, next := range []int{start+10, start} {
		model.Count.Set(next)
		tt.Frame()
		tt.Advance(50*time.Millisecond)
		if !tt.FrameRequested() && tt.Timers() == 0 { t.Fatal("number did not animate") }
		tt.Advance(2*time.Second)
		if !tt.HasText(strconv.Itoa(next)) || tt.FrameRequested() || tt.Timers() != 0 { t.Fatalf("number did not settle at %v", next) }
	}
}
`, "TestCopiedNumericMotion")
}
