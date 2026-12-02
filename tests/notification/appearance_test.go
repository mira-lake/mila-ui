package notification_test

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearanceView struct {
	appearance *theme.Appearance
	host       *ui.Theme
	viewport   notification.NotificationViewportOptions
}

func newAppearanceTester(view func() appearanceView, tones ...notification.Tone) *ui.Tester {
	var state notification.State
	return ui.NewTester(func(c *ui.Context) {
		v := view()
		theme.Adopt(c, v.appearance)
		c.SetTheme(v.host)
		ui.Box(c).Fill().Background(ui.RGB(120, 160, 200))
		for _, tone := range tones {
			state.Show(c, notification.Options{Title: "Update", Tone: tone, Duration: -1})
		}
		tones = nil
		notification.NotificationViewportWithOptions(c, &state, v.viewport)
	}, 480, 240)
}

func notificationBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	card, ok := tt.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing notification")
	}
	return card.Bounds
}

var appearanceStacks = map[string]notification.NotificationStackMode{
	"expanded":    notification.NotificationStackExpanded,
	"collapsible": notification.NotificationStackCollapsible,
}

func TestNotificationIgnoresForeignAppearance(t *testing.T) {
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
				foreign := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.foreign, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
				v := appearanceView{host: host.Theme, viewport: notification.NotificationViewportOptions{Stack: stack}}
				tt := newAppearanceTester(func() appearanceView { return v }, notification.NotificationPlain, notification.NotificationWarning, tc.tone)
				tt.Advance(time.Second)
				r := notificationBounds(t, tt)
				img := tt.Image()
				assertNotificationPixel(t, img, int(r.X+r.W/2), int(r.Y)+5, theme.TokensFor(host.Theme).Surface.Overlay, "window surface")
				want := bytes.Clone(img.Pix)
				v.appearance = foreign
				tt.Frame()
				tt.Advance(time.Second)
				if !bytes.Equal(tt.Image().Pix, want) {
					t.Fatal("foreign appearance changed the window's notification pixels")
				}

				v.host = foreign.Theme
				tt.Frame()
				tt.Advance(time.Second)
				adopted := bytes.Clone(tt.Image().Pix)
				if bytes.Equal(adopted, want) {
					t.Fatal("adopting the appearance did not change the notification pixels")
				}
				v.host = host.Theme
				tt.Frame()
				if !bytes.Equal(tt.Image().Pix, want) {
					t.Fatal("live notifications did not return to the window appearance on the first frame")
				}
				v.host = foreign.Theme
				tt.Frame()
				if !bytes.Equal(tt.Image().Pix, adopted) {
					t.Fatal("live notifications did not restore the adopted appearance on the first frame")
				}
			})
		}
	}
}

func TestNotificationOverlayTint(t *testing.T) {
	tint := ui.RGB(65, 98, 120)
	for name, stack := range appearanceStacks {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(name+"/"+string(mode), func(t *testing.T) {
				host := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				v := appearanceView{host: host.Theme, appearance: &theme.Appearance{Theme: host.Theme, Overlay: tint}, viewport: notification.NotificationViewportOptions{
					Stack: stack,
				}}
				tt := newAppearanceTester(func() appearanceView { return v }, notification.NotificationSuccess)
				tt.Advance(time.Second)
				want := tint
				if mode == theme.AppearanceBlack {
					want = ui.RGB(0, 0, 0)
				}
				r := notificationBounds(t, tt)
				img := tt.Image()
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
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, PanelMaterial: theme.PanelTranslucent, HighContrast: true})
				// A host can customize its scrollbar without changing its contrast preference.
				app.Theme.Scrollbar = ui.RGB(110, 120, 130)
				v := appearanceView{host: app.Theme, appearance: app, viewport: notification.NotificationViewportOptions{Stack: stack}}
				tt := newAppearanceTester(func() appearanceView { return v }, notification.NotificationInfo)
				tt.Advance(time.Second)
				r := notificationBounds(t, tt)
				x, y := int(r.X+r.W/2), int(r.Y)
				img := tt.Image()
				glass := img.RGBAAt(x, y+5)
				adopted := bytes.Clone(img.Pix)
				v.appearance = nil
				tt.Frame()
				window := theme.TokensFor(app.Theme)
				img = tt.Image()
				assertNotificationPixel(t, img, x, y+5, window.Surface.Overlay, "window surface")
				assertNotificationPixel(t, img, x, y, theme.Composite(window.Border.Floating, window.Surface.Overlay), "window perimeter")
				v.appearance = app
				tt.Frame()
				if !bytes.Equal(tt.Image().Pix, adopted) {
					t.Fatal("adopting an appearance on the same window did not restore its material immediately")
				}
				tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
				img = tt.Image()
				if opaque := img.RGBAAt(x, y+5); (opaque == glass) != (app.Overlay.A == 255) {
					t.Fatalf("overlay alpha %d: original pixel %v, reduced-transparency pixel %v", app.Overlay.A, glass, opaque)
				}
				face := app.Overlay
				face.A = 255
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

func sampleRearCard(t *testing.T, tt *ui.Tester) rearCardFrame {
	t.Helper()
	var rear ui.Rect
	count := 0
	for _, item := range tt.AccessAll() {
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
	img := tt.Image()
	// The lower strip of the rear card remains visible while the stack opens.
	fill := img.RGBAAt(int(rear.X+rear.W/2), int(rear.Y+rear.H)-6)
	return rearCardFrame{y: rear.Y, fill: fill, pixels: bytes.Clone(img.Pix)}
}

func TestNotificationEquivalentThemeKeepsFoldAnimation(t *testing.T) {
	cycle := func(rebuild bool) [][]byte {
		options := theme.AppearanceOptions{Mode: theme.AppearanceLight}
		app := theme.NewAppearance(options)
		tt := newAppearanceTester(func() appearanceView {
			if rebuild {
				app = theme.NewAppearance(options)
			}
			return appearanceView{host: app.Theme, viewport: notification.NotificationViewportOptions{
				Stack: notification.NotificationStackCollapsible,
			}}
		}, notification.NotificationInfo, notification.NotificationWarning)
		tt.Advance(time.Second)
		folded := sampleRearCard(t, tt)
		r := notificationBounds(t, tt)
		tt.Move(r.X+r.W/2, r.Y+10)
		tt.Advance(110 * time.Millisecond)
		opening := sampleRearCard(t, tt)
		tt.Advance(time.Second)
		open := sampleRearCard(t, tt)
		tt.Move(4, 230)
		tt.Advance(110 * time.Millisecond)
		closing := sampleRearCard(t, tt)
		tt.Advance(time.Second)
		closed := sampleRearCard(t, tt)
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
