package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTranslationLabelsFloatWithoutReflow(t *testing.T) {
	var d speechBubbleTranslationDemo
	var row ui.Element
	tt := newGalleryTester(t, func() {
		row = ui.Column().Children(func() { d.preview(760) })
	}, 760, 960)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	bounds := func(name string) ui.Rect {
		t.Helper()
		n, ok := tt.AccessNamed(name)
		if !ok {
			t.Fatalf("missing %q", name)
		}
		return n.Bounds
	}
	neighbors := []string{
		galleryText("en", "translationDemoUserNative"),
		galleryText("en", "translationDemoUserMetaNative"),
		galleryText("en", "bubbleCopy"),
		roundMetricsCopy("en", "ActionCopy"),
		roundMetricsCopy("en", "ActionFork"),
	}
	completed := workCopy("en", "Completed")
	for _, tc := range []struct {
		action  string
		reduced bool
	}{
		{galleryText("en", "translationDemoViewSentEN"), false},
		{"Show original", false},
		{galleryText("en", "translationDemoViewSentEN"), true},
		{"Show original", true},
	} {
		name := tc.action
		if tc.reduced {
			name += "/reduced"
		}
		t.Run(name, func(t *testing.T) {
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.reduced})
			tt.Frame()
			toggle := func() ui.Rect {
				b, ok := tt.AccessByRole(ui.RoleToggleButton, tc.action)
				if !ok {
					t.Fatalf("missing toggle %q", tc.action)
				}
				return b.Bounds
			}
			before := make(map[string]ui.Rect)
			for _, name := range neighbors {
				before[name] = bounds(name)
			}
			checkNeighbors := func(expected map[string]ui.Rect) {
				t.Helper()
				for name, want := range expected {
					if got := bounds(name); got != want {
						t.Fatalf("%q moved from %+v to %+v", name, want, got)
					}
				}
			}
			// The round footer is the last child. Its top stays anchored
			// to the copy button while the bottom follows the preview.
			height := func() float32 {
				r := row.Bounds()
				return r.Y + r.H - bounds(roundMetricsCopy("en", "ActionCopy")).Y
			}
			button, reading, rest := toggle(), bounds(completed), height()
			tt.MoveTo(button.Center())
			tt.Advance(time.Second)
			tip, ok := tt.AccessByRole(ui.RoleTooltip, tc.action)
			if !ok || tip.Offscreen || tip.Bounds.Empty() || tip.Bounds != tip.UnclippedBounds || !tip.Bounds.Intersect(button).Empty() {
				t.Fatalf("missing or clipped caption %q: %+v", tc.action, tip)
			}
			for range 16 {
				checkNeighbors(before)
				tt.Frame()
				if toggle() != button || bounds(completed) != reading || height() != rest {
					t.Fatal("layout shifted under a stationary pointer")
				}
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(2 * theme.DurationNormal)
			for frame := 1; frame <= 2; frame++ {
				tt.Frame()
				checkNeighbors(before)
				if toggle() != button || bounds(completed) != reading || height() != rest {
					t.Fatalf("layout not restored on frame %d: toggle=%v reading=%v height=%v", frame, toggle(), bounds(completed), height())
				}
			}
		})
	}
}

func TestThinkingTranslationPresentation(t *testing.T) {
	var d toolCallThinkingDemo
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		d.render(false)
	}, 760, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	for _, label := range []string{"翻译中", "已翻译", "翻译失败"} {
		found := false
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleDisclosure && strings.Contains(node.Name, label) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing header status %q", label)
		}
	}
	body, ok := tt.Find("核对布局宽度预算")
	if !ok {
		t.Fatal("missing translated detail")
	}
	img := tt.Image()
	x, y := int(body.X), int(body.Y+body.H/2)
	if img.RGBAAt(x-4, y) != img.RGBAAt(int(body.X+body.W)-4, y) {
		t.Error("detail has a separate background inside the card")
	}
}

func TestTranslationCachePolicyFollowsLocale(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 760, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for _, tc := range []struct{ locale, trigger, compact, warm string }{
		{"zh-Hans", "选择缓存策略", "自动压缩", "缓存保活"},
		{"en", "Choose cache policy", "Auto compact", "Keep warm"},
	} {
		tt.SetLocale(tc.locale)
		tt.Frame()
		mustClick(t, tt, tc.trigger)
		if !tt.HasText(tc.compact) || !tt.HasText(tc.warm) {
			t.Fatalf("%s: missing cache policy options %q and %q", tc.locale, tc.compact, tc.warm)
		}
		mustClick(t, tt, tc.compact)
	}
}
