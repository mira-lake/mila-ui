package notification_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func notificationBounds(t *testing.T, h *testkit.Harness) ui.Rect {
	t.Helper()
	card, ok := h.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing notification")
	}
	return card.Bounds
}

func cropRectPixels(img *image.RGBA, r ui.Rect) []byte {
	b := img.Bounds()
	x0 := max(b.Min.X, int(r.X))
	y0 := max(b.Min.Y, int(r.Y))
	x1 := min(b.Max.X, int(r.X+r.W))
	y1 := min(b.Max.Y, int(r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

var appearanceStacks = map[string]notification.NotificationStackMode{
	"expanded":    notification.NotificationStackExpanded,
	"collapsible": notification.NotificationStackCollapsible,
}

func TestNotificationIgnoresSubtreeAppearanceAndLiveSwitchesWindowTheme(t *testing.T) {
	for name, stack := range appearanceStacks {
		for _, tc := range []struct {
			host, foreign theme.AppearanceMode
			tone          notification.Tone
		}{
			{theme.AppearanceDark, theme.AppearanceLight, notification.NotificationInfo},
			{theme.AppearanceLight, theme.AppearanceDark, notification.NotificationSuccess},
			{theme.AppearanceBlack, theme.AppearanceLight, notification.NotificationWarning},
			{theme.AppearanceDark, theme.AppearanceDark, notification.NotificationError},
		} {
			t.Run(name+"/"+string(tc.host)+"-with-"+string(tc.foreign), func(t *testing.T) {
				host := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.host})
				foreign := theme.NewAppearance(theme.AppearanceOptions{
					Mode:          tc.foreign,
					PanelMaterial: theme.PanelTranslucent,
					HighContrast:  true,
				})
				appSig := ui.NewSignal(host)
				subtreeSig := ui.NewSignal[*theme.Appearance](nil)
				var state notification.State
				h := testkit.New(t, func() {
					theme.AdoptAppearance(appSig)
					ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(120, 160, 200))).Children(func() {
						theme.WithAppearance(subtreeSig, func() {
							ui.Box().Style(s.Size(16, 16))
						})
					})
					notification.NotificationViewportWithOptions(&state, notification.NotificationViewportOptions{
						Stack: stack,
					})
				}, testkit.WithSize(480, 240), testkit.WithoutTheme())
				for _, tone := range []notification.Tone{
					notification.NotificationPlain,
					notification.NotificationWarning,
					tc.tone,
				} {
					state.Show(notification.Options{Title: "Update", Tone: tone, Duration: -1})
				}
				h.Frame()
				h.Advance(time.Second)

				r := notificationBounds(t, h)
				img := h.Image()
				assertNotificationPixel(t, img, int(r.X+r.W/2), int(r.Y)+5, theme.TokensFor(host.Theme).Surface.Overlay, "window surface")
				wantCard := cropRectPixels(img, r)

				// Scoped foreign subtree appearance must not affect window notifications.
				subtreeSig.Set(foreign)
				h.Frame()
				h.Advance(time.Second)
				if !bytes.Equal(cropRectPixels(h.Image(), r), wantCard) {
					t.Fatal("foreign subtree appearance changed the window's notification pixels")
				}

				// Adopting the foreign appearance at the window root updates notifications.
				appSig.Set(foreign)
				h.Frame()
				h.Advance(time.Second)
				adoptedCard := cropRectPixels(h.Image(), r)
				if bytes.Equal(adoptedCard, wantCard) {
					t.Fatal("adopting the appearance did not change the notification pixels")
				}

				// Switching back and forth snaps live notification colors on Frame 1.
				appSig.Set(host)
				h.Frame()
				if !bytes.Equal(cropRectPixels(h.Image(), r), wantCard) {
					t.Fatal("live notifications did not return to the window appearance on the first frame")
				}
				appSig.Set(foreign)
				h.Frame()
				if !bytes.Equal(cropRectPixels(h.Image(), r), adoptedCard) {
					t.Fatal("live notifications did not restore the adopted appearance on the first frame")
				}
			})
		}
	}
}

func TestNotificationOverlayTint(t *testing.T) {
	tint := s.RGB(65, 98, 120)
	for name, stack := range appearanceStacks {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				host := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				app := &theme.Appearance{Theme: host.Theme, Overlay: tint}
				var state notification.State
				h := testkit.New(t, func() {
					theme.AdoptAppearance(app)
					ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(120, 160, 200)))
					notification.NotificationViewportWithOptions(&state, notification.NotificationViewportOptions{
						Stack: stack,
					})
				}, testkit.WithSize(480, 240), testkit.WithoutTheme())
				state.Show(notification.Options{
					Title:    "Update",
					Tone:     notification.NotificationSuccess,
					Duration: -1,
				})
				h.Frame()
				h.Advance(time.Second)
				want := tint
				if mode == theme.AppearanceBlack {
					want = s.RGB(0, 0, 0)
				}
				r := notificationBounds(t, h)
				img := h.Image()
				assertNotificationPixel(t, img, int(r.X+r.W/2), int(r.Y)+5, want, "card surface")
				success := theme.TokensFor(host.Theme).Status.Success
				assertNotificationPixel(t, img, int(r.X)+20, int(r.Y)+28, theme.Composite(success.Surface, want), "window status well")
			})
		}
	}
}

func TestNotificationAdoptedAppearance(t *testing.T) {
	for name, stack := range appearanceStacks {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{
					Mode:          mode,
					PanelMaterial: theme.PanelTranslucent,
					HighContrast:  true,
				})
				// A host can customize its scrollbar without changing its contrast preference.
				app.Theme.Scrollbar = s.RGB(110, 120, 130)
				solid := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				appSig := ui.NewSignal(app)
				var state notification.State
				h := testkit.New(t, func() {
					theme.AdoptAppearance(appSig)
					ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(120, 160, 200)))
					notification.NotificationViewportWithOptions(&state, notification.NotificationViewportOptions{
						Stack: stack,
					})
				}, testkit.WithSize(480, 240), testkit.WithoutTheme())
				state.Show(notification.Options{
					Title:    "Update",
					Tone:     notification.NotificationInfo,
					Duration: -1,
				})
				h.Frame()
				h.Advance(time.Second)

				r := notificationBounds(t, h)
				x, y := int(r.X+r.W/2), int(r.Y)
				img := h.Image()
				glass := img.RGBAAt(x, y+5)
				adopted := bytes.Clone(img.Pix)

				appSig.Set(solid)
				h.Frame()
				window := theme.TokensFor(solid.Theme)
				img = h.Image()
				assertNotificationPixel(t, img, x, y+5, window.Surface.Overlay, "window surface")
				assertNotificationPixel(t, img, x, y, theme.Composite(window.Border.Floating, window.Surface.Overlay), "window perimeter")

				appSig.Set(app)
				h.Frame()
				if !bytes.Equal(h.Image().Pix, adopted) {
					t.Fatal("adopting an appearance on the same window did not restore its material immediately")
				}

				h.SetPreferences(ui.Preferences{ReduceTransparency: true})
				img = h.Image()
				if opaque := img.RGBAAt(x, y+5); (opaque == glass) != (app.Overlay.A == 255) {
					t.Fatalf("overlay alpha %d: original pixel %v, reduced-transparency pixel %v", app.Overlay.A, glass, opaque)
				}
				face := theme.WithAlpha8(app.Overlay, 255)
				assertNotificationPixel(t, img, x, y+5, face, "opaque fallback")
				edge := app.Tokens().Border.Strong
				assertNotificationPixel(t, img, x, y, theme.Composite(edge, face), "high-contrast perimeter")
			})
		}
	}
}

type rearCardFrame struct {
	y      float32
	fill   color.RGBA
	pixels []byte
}

func sampleRearCard(t *testing.T, h *testkit.Harness) rearCardFrame {
	t.Helper()
	var rear ui.Rect
	count := 0
	for _, item := range h.AccessAll() {
		if item.Role == ui.RoleStatus {
			count++
			if item.Bounds.Y > rear.Y {
				rear = item.Bounds
			}
		}
	}
	if count != 2 {
		t.Fatalf("got %d notification cards, want two", count)
	}
	img := h.Image()
	// The lower strip of the rear card remains visible while the stack opens.
	fill := img.RGBAAt(int(rear.X+rear.W/2), int(rear.Y+rear.H)-6)
	return rearCardFrame{y: rear.Y, fill: fill, pixels: bytes.Clone(img.Pix)}
}

func TestNotificationEquivalentThemeKeepsFoldAnimation(t *testing.T) {
	cycle := func(rebuild bool) [][]byte {
		options := theme.AppearanceOptions{Mode: theme.AppearanceLight}
		appSig := ui.NewSignal(theme.NewAppearance(options))
		var state notification.State
		h := testkit.New(t, func() {
			theme.AdoptAppearance(appSig)
			ui.Box().Style(s.Size(s.Fill), s.Background(s.RGB(120, 160, 200)))
			notification.NotificationViewportWithOptions(&state, notification.NotificationViewportOptions{
				Stack: notification.NotificationStackCollapsible,
			})
		}, testkit.WithSize(480, 240), testkit.WithoutTheme())
		state.Show(notification.Options{Title: "Update", Tone: notification.NotificationInfo, Duration: -1})
		state.Show(notification.Options{Title: "Update", Tone: notification.NotificationWarning, Duration: -1})
		h.Frame()
		h.Advance(time.Second)

		folded := sampleRearCard(t, h)
		r := notificationBounds(t, h)
		if rebuild {
			appSig.Set(theme.NewAppearance(options))
		}
		h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + 10})
		h.Advance(110 * time.Millisecond)
		opening := sampleRearCard(t, h)
		h.Advance(time.Second)
		open := sampleRearCard(t, h)
		if rebuild {
			appSig.Set(theme.NewAppearance(options))
		}
		h.MoveTo(ui.Point{X: 4, Y: 230})
		h.Advance(110 * time.Millisecond)
		closing := sampleRearCard(t, h)
		h.Advance(time.Second)
		closed := sampleRearCard(t, h)

		if !(folded.y < opening.y && opening.y < open.y && closed.y < closing.y && closing.y < open.y) {
			t.Fatalf("rear card jumped during fold cycle: y = %v, %v, %v, %v, %v", folded.y, opening.y, open.y, closing.y, closed.y)
		}
		if opening.fill == open.fill || opening.fill == folded.fill {
			t.Fatalf("rear card fill did not interpolate: %v, %v, %v", folded.fill, opening.fill, open.fill)
		}
		if !bytes.Equal(folded.pixels, closed.pixels) {
			t.Fatal("moving away did not restore the folded stack")
		}
		return [][]byte{opening.pixels, open.pixels, closing.pixels, closed.pixels}
	}
	stable, rebuilt := cycle(false), cycle(true)
	for i := range stable {
		if !bytes.Equal(stable[i], rebuilt[i]) {
			t.Fatalf("equivalent window palette changed fold cycle frame %d", i)
		}
	}
}
