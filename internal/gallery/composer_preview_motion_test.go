package gallery

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleGalleryRect(tt *ui.Tester, bounds ui.Rect) []uint8 {
	img := tt.Image()
	if img == nil {
		return nil
	}
	var out []uint8
	x0 := max(0, int(bounds.X)+6)
	x1 := min(img.Bounds().Dx(), int(bounds.X+bounds.W)-18)
	y0 := max(0, int(bounds.Y)+8)
	y1 := min(img.Bounds().Dy(), int(bounds.Y+bounds.H)-8)
	for y := y0; y < y1; y += 2 {
		for x := x0; x < x1; x += 4 {
			p := img.RGBAAt(x, y)
			out = append(out, p.R, p.G, p.B)
		}
	}
	return out
}

func TestComposerCardPreviewIdleWithoutFrames(t *testing.T) {
	for _, code := range []string{"Composer-07", "Composer-05"} {
		t.Run(code, func(t *testing.T) {
			entry, ok := LookupCatalogCode(code)
			if !ok {
				t.Fatalf("missing catalog entry %s", code)
			}
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Mode = true, "catalog"

			builds := 0
			tt := newGalleryTester(t, func() {
				builds++
				theme.AdoptAppearance(s.Appearance)
				ui.Column().Style(
					style.Width(302),
					style.Height(184),
					style.Overflow(style.Clip),
					style.Padding(catalogPreviewInset),
					style.Align(style.Center),
					style.Justify(style.Center),
				).Children(func() {
					s.browserPreview(entry)
				})
			}, 340, 220)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			before := builds
			tt.Advance(250 * time.Millisecond)
			tt.Advance(250 * time.Millisecond)
			if builds != before || tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
				t.Fatalf("%s card preview stayed active while idle: builds=%d->%d frameRequested=%v animating=%v timers=%d",
					code, before, builds, tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
		})
	}
}

func TestComposerCardPreviewExecutionPopoverAnimates(t *testing.T) {
	for _, code := range []string{"Composer-07", "Composer-05"} {
		t.Run(code, func(t *testing.T) {
			entry, ok := LookupCatalogCode(code)
			if !ok {
				t.Fatalf("missing catalog entry %s", code)
			}
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Mode = true, "catalog"

			const cardTop float32 = 440
			const cardHeight float32 = 184
			tt := newGalleryTester(t, func() {
				theme.AdoptAppearance(s.Appearance)
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					ui.Column().Key("clipped-card-preview").Style(
						style.Position(style.Absolute),
						style.Left(120),
						style.Top(cardTop),
						style.Width(340),
						style.Height(cardHeight),
						style.Overflow(style.Clip),
						style.Padding(catalogPreviewInset),
						style.Align(style.Center),
						style.Justify(style.Center),
					).Children(func() {
						s.browserPreview(entry)
					})
				})
			}, 960, 700)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			var trigger ui.AccessInfo
			foundTrigger := false
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleButton && strings.Contains(node.Name, "GPT-6.2 Sol") {
					trigger = node
					foundTrigger = true
					break
				}
			}
			if !foundTrigger {
				t.Fatalf("%s card preview missing execution picker trigger", code)
			}
			tt.ClickAt(ui.Point{
				X: trigger.Bounds.X + trigger.Bounds.W/2,
				Y: trigger.Bounds.Y + trigger.Bounds.H/2,
			})
			tt.Frame()

			ultraBtn, ok := tt.AccessByRole(ui.RoleButton, "ultra")
			if !ok {
				t.Fatalf("%s execution popover missing ultra stop button", code)
			}
			tt.ClickAt(ui.Point{
				X: ultraBtn.Bounds.X + ultraBtn.Bounds.W/2,
				Y: ultraBtn.Bounds.Y + ultraBtn.Bounds.H/2,
			})
			tt.Frame()

			var ultrafastBtn ui.AccessInfo
			foundUltrafast := false
			for _, node := range tt.AccessAll() {
				if (node.Role == ui.RoleButton || node.Role == ui.RoleSwitch || node.Role == ui.RoleToggleButton) &&
					strings.Contains(node.Name, "Ultrafast") {
					ultrafastBtn = node
					foundUltrafast = true
					break
				}
			}
			if !foundUltrafast {
				t.Fatalf("%s execution popover missing Ultrafast button", code)
			}
			tt.ClickAt(ui.Point{
				X: ultrafastBtn.Bounds.X + ultrafastBtn.Bounds.W/2,
				Y: ultrafastBtn.Bounds.Y + ultrafastBtn.Bounds.H/2,
			})
			tt.Frame()
			tt.Advance(250 * time.Millisecond)

			sliderNode, ok := tt.AccessByRole(ui.RoleSlider, "Reasoning effort")
			if !ok || sliderNode.Offscreen {
				t.Fatalf("%s execution popover missing visible Reasoning effort slider: ok=%v node=%+v", code, ok, sliderNode)
			}
			if sliderNode.Bounds.Y+sliderNode.Bounds.H > cardTop {
				t.Fatalf("%s popover slider overlapped clipped card: slider=%+v cardTop=%.1f", code, sliderNode.Bounds, cardTop)
			}

			first := sampleGalleryRect(tt, sliderNode.Bounds)
			if len(first) == 0 {
				t.Fatalf("%s captured empty slider sample", code)
			}
			tt.Advance(200 * time.Millisecond)
			second := sampleGalleryRect(tt, sliderNode.Bounds)
			if bytes.Equal(first, second) {
				t.Fatalf("%s execution popover reasoning slider did not animate under ultra + Ultrafast (frameRequested=%v animating=%v timers=%d)",
					code, tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
			if !tt.FrameRequested() && !tt.Animating() && tt.Timers() == 0 {
				t.Fatalf("%s execution popover stopped requesting frames while visible", code)
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
				t.Fatalf("%s card preview stayed active after dismissing popover: frameRequested=%v animating=%v timers=%d",
					code, tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
		})
	}
}
