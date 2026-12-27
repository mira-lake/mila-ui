package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTranslationHoverPreservesLayout(t *testing.T) {
	var d speechBubbleTranslationDemo
	var row ui.Element
	tt := newGalleryTester(t, func() {
		row = ui.Column().Children(func() { d.preview(760) })
	}, 760, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	for _, tc := range []struct {
		action    string
		neighbors []string
	}{
		{galleryText("en", "translationDemoViewSentEN"), []string{galleryText("en", "translationDemoUserNative"), galleryText("en", "translationDemoUserMetaNative"), galleryText("en", "bubbleCopy")}},
		{"Show original", []string{roundMetricsCopy("en", "ActionCopy"), roundMetricsCopy("en", "ActionFork"), workCopy("en", "Completed")}},
	} {
		t.Run(tc.action, func(t *testing.T) {
			before := make(map[string]ui.Rect)
			for _, name := range tc.neighbors {
				before[name] = bounds(name)
			}
			height := row.Bounds().H
			toggle := func() ui.Rect {
				b, ok := tt.AccessByRole(ui.RoleToggleButton, tc.action)
				if !ok {
					t.Fatalf("missing toggle %q", tc.action)
				}
				return b.Bounds
			}
			button := toggle()
			tt.MoveTo(button.Center())
			tt.Advance(time.Second)
			if got := toggle(); got.W <= button.W || got.H != button.H {
				t.Errorf("expected horizontal expansion from %+v, got %+v", button, got)
			}
			if got := row.Bounds().H; got != height {
				t.Errorf("height changed from %v to %v", height, got)
			}
			for name, want := range before {
				if got := bounds(name); got != want {
					t.Errorf("%q moved from %+v to %+v", name, want, got)
				}
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(time.Second)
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
