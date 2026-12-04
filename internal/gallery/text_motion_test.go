package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTextMotionGalleryFormAndIsolation(t *testing.T) {
	e, ok := LookupCatalogCode("TextMotion-01")
	if !ok || e.Legacy || e.Index != textMotionPage || e.NavigationGroup != "视觉与动效" || e.NavigationModule != "文本动效" ||
		e.Topic != "text-motion" || e.sections == nil {
		t.Fatalf("unexpected TextMotion-01 catalog metadata: %+v ok=%v", e, ok)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.locale = "en"
	s.RestoreBrowserLocation("#components/TextMotion-01")
	tt := ui.NewTester(s.View, 1280, 1600)
	tt.SetLocale("en")

	// Preview shimmer defaults to false (quiescent overview) while detail starts live.
	if s.TextMotions.Previews[0].ShimmerActive {
		t.Fatal("catalog preview shimmer should stay quiescent by default")
	}
	if !s.TextMotions.Forms[0].ShimmerActive {
		t.Fatal("detail shimmer should start active")
	}

	// Interactive Replay, Next state, and +10 mutate only the detail model.
	beforeKey := s.TextMotions.Forms[0].BlurKey
	mustClick(t, tt, "Replay")
	if s.TextMotions.Forms[0].BlurKey != beforeKey+1 || s.TextMotions.Previews[0].BlurKey != 0 {
		t.Fatal("Replay did not isolate detail BlurKey from preview")
	}

	mustClick(t, tt, "Next state")
	if s.TextMotions.Forms[0].SwapIndex != 1 || s.TextMotions.Previews[0].SwapIndex != 0 {
		t.Fatal("Next state did not isolate detail SwapIndex from preview")
	}

	mustClick(t, tt, "+10")
	if s.TextMotions.Forms[0].NumericValue != 1294 || s.TextMotions.Previews[0].NumericValue != 1284 {
		t.Fatal("+10 did not isolate detail NumericValue from preview")
	}

	// Enable ReduceMotion: checkbox click settles, then continuous shimmer and
	// freshly triggered motion schedule zero frames.
	mustClick(t, tt, "Reduce motion")
	if !s.TextMotions.Forms[0].Reduced {
		t.Fatal("Reduce motion checkbox did not update form state")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("TextMotion-01 detail kept scheduling frames under Reduce motion")
	}
	mustClick(t, tt, "Replay")
	mustClick(t, tt, "Next state")
	mustClick(t, tt, "+10")
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("TextMotion-01 scheduled motion frames while Reduce motion was active")
	}

	// Verify copied source reflects active configuration.
	src := s.TextMotions.Forms[0].source()
	for _, want := range []string{"motion.BlurOutUp", "motion.TextShimmer", "motion.TextSwap", "motion.NumericText"} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated snippet missing %q:\n%s", want, src)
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
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = tc.locale
			s.RestoreBrowserLocation("#components/TextMotion-01")
			tt := ui.NewTester(s.View, tc.width, 1600)
			tt.SetLocale(tc.locale)
			if !tt.HasText("BlurOutUp") || !tt.HasText("TextShimmer") || !tt.HasText("TextSwap") || !tt.HasText("NumericText") {
				t.Fatalf("%s: missing expected text motion sections", tc.name)
			}
			// Navigating away hides detail and stops continuous shimmer frames.
			s.browserNavigate(-1, "~")
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatalf("%s: hidden TextMotion-01 detail kept scheduling frames on overview", tc.name)
			}
		})
	}
}

func TestTextMotionSwapCopyAndDistinctElapsed(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.locale = locale
			s.TextMotions.Forms[0].Reduced = true
			s.RestoreBrowserLocation("#components/TextMotion-01")
			tt := ui.NewTesterWith(s.View, 1280, 1600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			wantElapsed := []string{"0.2 s", "1.4 s", "2.1 s"}
			seen := make(map[string]bool, 3)
			for phase := range 3 {
				s.TextMotions.Forms[0].SwapIndex = phase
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
