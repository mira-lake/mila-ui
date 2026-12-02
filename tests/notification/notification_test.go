package notification_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNotificationCountdownHoverFocusAndIdle(t *testing.T) {
	for _, skip := range []bool{false, true} {
		t.Run(map[bool]string{false: "pause", true: "continue"}[skip], func(t *testing.T) {
			var state notification.State
			builds, closed := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(false))
				button.Button(c, "Show", button.Options{Style: button.Style{ReduceMotion: true}}).OnClick(func() {
					state.Show(c, notification.Options{Title: "Countdown", Duration: time.Second, ShowProgress: true, NoPauseOnHover: skip, OnClose: func() { closed++ }})
				})
				notification.NotificationViewport(c, &state)
			}, 640, 400)
			if err := tt.Click("Show"); err != nil {
				t.Fatal(err)
			}
			tt.Move(5, 350)
			before, frame := builds, bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if bytes.Equal(frame, tt.Image().Pix) || builds != before {
				t.Fatalf("countdown should paint without rebuilding: before=%d after=%d", before, builds)
			}
			r, _ := tt.Find("Countdown")
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Advance(2 * time.Second)
			if skip {
				if tt.HasText("Countdown") || closed != 1 {
					t.Fatal("hover-independent notice failed to expire")
				}
			} else {
				if !tt.HasText("Countdown") || closed != 0 {
					t.Fatal("hover failed to pause")
				}
				tt.Move(5, 350)
				tt.Advance(850 * time.Millisecond)
				if tt.HasText("Countdown") || closed != 1 {
					t.Fatal("leave failed to resume remaining time")
				}
			}
			tt.Advance(200 * time.Millisecond) // Let the card's finite exit finish.
			before = builds
			tt.Advance(time.Second)
			if builds != before || closed != 1 {
				t.Fatal("closed stack did not settle")
			}
		})
	}
}

func TestNotificationKeyboardActionAndEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		var state notification.State
		actions, closes := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			button.Button(c, "Show", button.Options{Style: button.Style{ReduceMotion: true}}).OnClick(func() {
				state.Show(c, notification.Options{Title: "Action notice", Duration: time.Second, NoPauseOnHover: true, Action: "View file", OnAction: func() { actions++ }, OnClose: func() { closes++ }})
			})
			notification.NotificationViewport(c, &state)
		}, 640, 400)
		_ = tt.Click("Show")
		tt.Move(4, 350)
		tt.Key(0, ui.KeyTab)
		if a, ok := tt.AccessByRole(ui.RoleButton, "View file"); !ok || !a.Focused {
			t.Fatal("notification stole focus or action is not Tab reachable")
		}
		tt.Advance(2 * time.Second)
		if !tt.HasText("Action notice") {
			t.Fatal("keyboard focus must pause even without hover pause")
		}
		tt.Key(0, key)
		if tt.HasText("Action notice") || closes != 1 {
			t.Fatal("native dismissal failed")
		}
		if key == ui.KeyEnter && actions != 1 || key == ui.KeyEscape && actions != 0 {
			t.Fatal("dismissal changed the wrong action")
		}
	}
}

func TestNotificationUpdateCapacityAndPersistent(t *testing.T) {
	var state notification.State
	closes := 0
	next, update, clearAll := false, false, false
	sequence := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if next {
			next = false
			sequence++
			state.Show(c, notification.Options{ID: string(rune('a' + sequence)), Title: string(rune('A' + sequence)), Duration: -1, OnClose: func() { closes++ }})
		}
		if update {
			update = false
			state.Show(c, notification.Options{ID: "e", Title: "Updated", Duration: time.Second})
		}
		if clearAll {
			clearAll = false
			state.DismissAll(c)
		}
		notification.NotificationViewport(c, &state)
	}, 640, 400)
	for i := 0; i < 4; i++ {
		next = true
		tt.Frame()
	}
	if tt.HasText("B") || !tt.HasText("C") || !tt.HasText("D") || !tt.HasText("E") || closes != 1 {
		t.Fatal("capacity should dismiss oldest and retain three")
	}
	tt.Move(0, 350)
	tt.Advance(time.Hour)
	if !tt.HasText("E") {
		t.Fatal("persistent notice expired")
	}
	update = true
	tt.Frame()
	if tt.HasText("E") || !tt.HasText("Updated") || closes != 1 {
		t.Fatal("same-ID update must replace without dismissal")
	}
	tt.Advance(time.Second)
	if tt.HasText("Updated") {
		t.Fatal("updated timeout did not restart")
	}
	clearAll = true
	tt.Frame()
	if tt.HasText("C") || tt.HasText("D") || closes != 3 {
		t.Fatalf("clear failed: closes=%d", closes)
	}
}

func TestNotificationNarrowThemesAndRendering(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []float32{320, 1280} {
			var state notification.State
			show := true
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				if show {
					show = false
					state.Show(c, notification.Options{Title: "导出已完成", Description: "会话记录已准备好，可以继续当前工作。", Tone: notification.NotificationSuccess, Duration: 8 * time.Second, ShowProgress: true, Action: "查看文件"})
				}
				notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{})
			}, int(width), 500)
			tt.Move(1, 490)
			tt.Advance(time.Second)
			for _, label := range []string{"导出已完成", "会话记录已准备好，可以继续当前工作。", "查看文件"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > width || r.Y+r.H > 500 {
					t.Fatalf("content outside viewport (%s): %s %+v", mode, label, r)
				}
			}
			if dir := os.Getenv("MILA_NOTIFICATION_EVIDENCE"); dir != "" {
				name := string(mode)
				if width == 320 {
					name += "-narrow"
				}
				f, err := os.Create(filepath.Join(dir, name+".png"))
				if err != nil {
					t.Fatal(err)
				}
				if err := png.Encode(f, tt.Image()); err != nil {
					t.Fatal(err)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestNotificationSemanticColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, highContrast), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{
					Mode: mode, HighContrast: highContrast, PanelMaterial: theme.PanelTranslucent,
				})
				tok := app.Tokens()
				var state notification.State
				var next *notification.Options
				backdrop := ui.RGB(190, 212, 232)
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					ui.Box(c).Fill().Background(backdrop)
					if next != nil {
						state.Show(c, *next)
						next = nil
					}
					notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{})
				}, 600, 400)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: mode != theme.AppearanceBlack})
				face := tok.Surface.Overlay
				face.A = 255
				edge := tok.Border.Floating
				if mode == theme.AppearanceBlack {
					edge = tok.OLEDCornerSpec(true, theme.CornerBracketRest).MidBorder
				} else if highContrast {
					edge = tok.Border.Strong
				}
				for _, tc := range []struct {
					kind notification.Tone
					tone theme.Tone
				}{
					{notification.NotificationPlain, tok.Status.Neutral},
					{notification.NotificationInfo, tok.Status.Info},
					{notification.NotificationSuccess, tok.Status.Success},
					{notification.NotificationWarning, tok.Status.Warning},
					{notification.NotificationError, tok.Status.Danger},
				} {
					next = &notification.Options{
						ID: "notice", Title: "An update", Tone: tc.kind, Duration: time.Minute, ShowProgress: true,
					}
					tt.Frame()
					card, ok := tt.AccessByRole(ui.RoleStatus, "")
					if !ok {
						t.Fatal("missing native toast")
					}
					r := card.Bounds
					x, y := int(r.X), int(r.Y)
					mid := int(r.X + r.W/2)
					img := tt.Image()
					assertNotificationPixel(t, img, mid, y+5, face, "card surface")
					assertNotificationPixel(t, img, mid, y, theme.Composite(edge, face), "card perimeter")
					assertNotificationPixel(t, img, mid, int(r.Y+r.H)-2, tc.tone.Mark, "countdown fill")
					if tc.kind != notification.NotificationPlain {
						assertNotificationPixel(t, img, x+20, y+28, theme.Composite(tc.tone.Surface, face), "status well")
					}
					if mode == theme.AppearanceBlack {
						assertNotificationPixel(t, img, mid, y+2, ui.RGB(0, 0, 0), "OLED inside edge")
						assertNotificationPixel(t, img, mid, y-2, backdrop, "OLED outside edge")
					}
				}
			})
		}
	}
}

func assertNotificationPixel(t *testing.T, img *image.RGBA, x, y int, want ui.Color, role string) {
	t.Helper()
	got := img.RGBAAt(x, y)
	for _, delta := range []int{int(got.R) - int(want.R), int(got.G) - int(want.G), int(got.B) - int(want.B)} {
		if delta < -1 || delta > 1 {
			t.Fatalf("%s at (%d, %d) = %v, want %v", role, x, y, got, want)
		}
	}
}

func TestNotificationDescriptionUsesSpaceBelowClose(t *testing.T) {
	const title = "New notification"
	const description = "最多显示三条，新通知到来时关闭最早的一条。"
	const closeLabel = "Close notification"
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var state notification.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Button(c, "Show").OnClick(func() {
				state.Show(c, notification.Options{
					Title: title, Description: description, Tone: notification.NotificationInfo,
					Duration: -1, Action: "View details",
				})
			})
			notification.NotificationViewport(c, &state)
		}, 640, 400)
		tt.SetLocale("en")
		tt.SetDirection(direction)
		if err := tt.Click("Show"); err != nil {
			t.Fatal(err)
		}
		tt.Move(4, 350)
		tt.Advance(time.Second)
		head, headOK := tt.Find(title)
		body, bodyOK := tt.Find(description)
		close, closeOK := tt.Find(closeLabel)
		if !headOK || !bodyOK || !closeOK {
			t.Fatalf("direction %v: missing card content", direction)
		}
		overlaps := func(r ui.Rect) bool { return r.X < close.X+close.W && r.X+r.W > close.X }
		if overlaps(head) || !overlaps(body) || body.Y < close.Y+close.H {
			t.Fatalf("direction %v: title must clear the close button and description must extend below it. title=%+v description=%+v close=%+v", direction, head, body, close)
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("View details") {
			t.Fatal("first Tab did not focus the notification action")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(closeLabel) {
			t.Fatal("second Tab did not focus the notification close button")
		}
		tt.Key(0, ui.KeySpace)
		if tt.HasText(title) {
			t.Fatal("Space did not close the notification")
		}
	}
}

func TestNotificationCompactCardRetainsTextAndControls(t *testing.T) {
	const title = "Export ready"
	const description = "The files are available."
	const action = "View files"
	const closeLabel = "Close notification"
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var state notification.State
		show := true
		actions, closes := 0, 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			if show {
				show = false
				state.Show(c, notification.Options{
					Title: title, Description: description, Tone: notification.NotificationSuccess,
					Duration: -1, Action: action, OnAction: func() { actions++ }, OnClose: func() { closes++ },
				})
			}
			notification.NotificationViewport(c, &state)
		}, 132, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.SetDirection(direction)
		head, headOK := tt.Find(title)
		body, bodyOK := tt.Find(description)
		close, closeOK := tt.Find(closeLabel)
		if !headOK || !bodyOK || !closeOK || head.W < 60 || body.W < 60 || head.Y < close.Y+close.H {
			t.Fatalf("direction %v: title/body need usable width below the header: title=%+v body=%+v close=%+v", direction, head, body, close)
		}
		if err := tt.Click(action); err != nil {
			t.Fatal(err)
		}
		if actions != 1 || closes != 1 || tt.HasText(title) {
			t.Fatalf("action did not run and dismiss once: actions=%d closes=%d", actions, closes)
		}
	}
}

func TestNotificationIndependentHoverPoliciesAndReset(t *testing.T) {
	var state notification.State
	open, update := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		if open {
			open = false
			state.Show(c, notification.Options{ID: "paused", Title: "Paused", Duration: time.Second, ShowProgress: true})
			state.Show(c, notification.Options{ID: "running", Title: "Running", Duration: time.Second, ShowProgress: true, NoPauseOnHover: true})
		}
		if update {
			update = false
			state.Show(c, notification.Options{ID: "paused", Title: "Reset", Duration: time.Second, ShowProgress: true})
		}
		notification.NotificationViewport(c, &state)
	}, 640, 400)
	r, _ := tt.Find("Paused")
	tt.Move(r.X+2, r.Y+2)
	tt.Advance(2 * time.Second)
	if !tt.HasText("Paused") || tt.HasText("Running") {
		t.Fatal("one hover policy affected the other notification")
	}
	tt.Move(1, 390)
	tt.Advance(800 * time.Millisecond)
	update = true
	tt.Frame()
	tt.Advance(800 * time.Millisecond)
	if !tt.HasText("Reset") {
		t.Fatal("same-ID update retained old elapsed time")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("Reset") {
		t.Fatal("reset countdown failed to expire")
	}
}

func TestNotificationCloseCallbackReplacementSurvivesOldExpiry(t *testing.T) {
	var state notification.State
	first := true
	tt := ui.NewTester(func(c *ui.Context) {
		if first {
			first = false
			state.Show(c, notification.Options{ID: "first", Title: "First", Duration: time.Second, OnClose: func() {
				state.Show(c, notification.Options{ID: "second", Title: "Replacement", Duration: -1})
			}})
			state.Show(c, notification.Options{ID: "second", Title: "Second", Duration: time.Second})
		}
		notification.NotificationViewport(c, &state)
	}, 640, 400)
	tt.Move(1, 390)
	tt.Advance(2 * time.Second)
	if !tt.HasText("Replacement") || tt.HasText("First") || tt.HasText("Second") {
		t.Fatal("expiry of an old notice closed its callback's fresh replacement")
	}
}

func TestNotificationClosePreservesNativeToastFocus(t *testing.T) {
	var state notification.State
	seed, closeManaged := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		if seed {
			seed = false
			state.Show(c, notification.Options{ID: "first", Title: "First", Action: "First action", Duration: -1})
			state.Show(c, notification.Options{ID: "second", Title: "Second", Action: "Second action", Duration: -1})
			c.AddToast(ui.Toast{ID: "native", Title: "Native", Action: "Native action", Timeout: -1})
		}
		if closeManaged {
			closeManaged = false
			state.Dismiss(c, "second")
		}
		notification.NotificationViewport(c, &state)
	}, 640, 400)
	for i := 0; i < 5; i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Native action") {
		t.Fatal("expected Tab to move from the managed notice to the native toast")
	}
	closeManaged = true
	tt.Frame()
	if tt.HasText("Second") || !tt.Focused("Native action") {
		t.Fatal("closing the previous notice stole focus from the native toast")
	}
}

func TestNotificationHiddenHandoffDoesNotPauseCountdown(t *testing.T) {
	var state notification.State
	seed := true
	closed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if seed {
			seed = false
			state.Show(c, notification.Options{ID: "older", Title: "Hidden under native toasts", Duration: -1})
			for _, id := range []string{"native-a", "native-b", "native-c"} {
				c.AddToast(ui.Toast{ID: id, Title: id, Timeout: -1})
			}
			state.Show(c, notification.Options{ID: "front", Title: "Front", Action: "Front action", Duration: -1, OnClose: func() {
				state.Show(c, notification.Options{Title: "Follow-up", Duration: time.Second, OnClose: func() { closed++ }})
			}})
		}
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{Stack: notification.NotificationStackCollapsible})
	}, 640, 400)
	tt.Move(2, 390)
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Front action") {
		t.Fatal("front notice did not receive keyboard focus")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("Front") || !tt.HasText("Follow-up") {
		t.Fatal("Escape did not replace the front notice with its follow-up")
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Follow-up") || closed != 1 {
		t.Fatalf("handoff to an invisible notice paused the follow-up: closes=%d", closed)
	}
}

func TestNotificationSameIDRemovedActionHandsOffToClose(t *testing.T) {
	var state notification.State
	seed, replace := true, false
	closed := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if seed {
			seed = false
			state.Show(c, notification.Options{ID: "notice", Title: "Before", Action: "Inspect", Duration: -1, OnClose: func() { t.Error("replacement dismissed old notice") }})
		}
		if replace {
			replace = false
			state.Show(c, notification.Options{ID: "notice", Title: "After", Duration: time.Second, OnClose: func() { closed++ }})
		}
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{Stack: notification.NotificationStackCollapsible})
	}, 640, 400)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Move(2, 390)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inspect") {
		t.Fatal("action did not receive keyboard focus")
	}
	replace = true
	tt.Frame()
	tt.Advance(2 * time.Second)
	if !tt.HasText("After") || tt.HasText("Inspect") || closed != 0 {
		t.Fatal("replacement should pause with its close control focused")
	}
	tt.Key(0, ui.KeySpace)
	if closed != 1 || tt.HasText("After") {
		t.Fatal("Space did not dismiss the replacement through its close control")
	}
}

func TestNotificationSameIDToneChangeKeepsActionFocus(t *testing.T) {
	var state notification.State
	show, tone := true, notification.NotificationPlain
	var acted []notification.Tone
	tt := ui.NewTester(func(c *ui.Context) {
		if show {
			show = false
			current := tone
			state.Show(c, notification.Options{
				ID: "export", Title: "Export ready", Tone: current, Action: "View files", Duration: -1,
				OnAction: func() { acted = append(acted, current) },
			})
		}
		notification.NotificationViewport(c, &state)
	}, 640, 400)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("View files") {
		t.Fatal("action did not receive keyboard focus")
	}
	show, tone = true, notification.NotificationSuccess
	tt.Frame()
	for _, width := range []int{640, 132} {
		tt.SetSize(width, 400)
		if !tt.Focused("View files") {
			t.Fatalf("same-ID action lost focus after a tone change at %d DIP", width)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if len(acted) != 1 || acted[0] != notification.NotificationSuccess || tt.HasText("Export ready") {
		t.Fatalf("focused action must only run the replacement callback and dismiss: acted=%v", acted)
	}
}

func TestDismissPreservesUnknownIDsAndReentrantNotices(t *testing.T) {
	var state notification.State
	var firstClosed, secondClosed, newClosed int
	var act func(*ui.Context)
	tt := ui.NewTester(func(c *ui.Context) {
		if act != nil {
			run := act
			act = nil
			run(c)
		}
		notification.NotificationViewport(c, &state)
	}, 640, 400)
	act = func(c *ui.Context) {
		state.Show(c, notification.Options{ID: "first", Title: "First", Duration: -1, OnClose: func() {
			firstClosed++
			for _, id := range []string{"first", "second"} {
				state.Show(c, notification.Options{ID: id, Title: "New " + id, Duration: -1, OnClose: func() { newClosed++ }})
			}
		}})
		state.Show(c, notification.Options{ID: "second", Title: "Second", Duration: -1, OnClose: func() { secondClosed++ }})
	}
	tt.Frame()
	for _, id := range []string{"", "unknown"} {
		act = func(c *ui.Context) { state.Dismiss(c, id) }
		tt.Frame()
		if !tt.HasText("First") || !tt.HasText("Second") || firstClosed != 0 || secondClosed != 0 {
			t.Fatalf("Dismiss(%q) changed active notices", id)
		}
	}
	act = state.DismissAll
	tt.Frame()
	if !tt.HasText("New first") || !tt.HasText("New second") || firstClosed != 1 || secondClosed != 0 || newClosed != 0 {
		t.Fatalf("reentrant dismissal counts = %d, %d, %d", firstClosed, secondClosed, newClosed)
	}
	act = state.DismissAll
	tt.Frame()
	if firstClosed != 1 || secondClosed != 0 || newClosed != 2 {
		t.Fatalf("final dismissal counts = %d, %d, %d", firstClosed, secondClosed, newClosed)
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		var state notification.State
		var shown bool
		var closed int
		paints := 0
		tt := ui.NewTester(func(c *ui.Context) {
			motion.Adopt(c, motion.Policy{MaxFPS: fps})
			ui.Box(c).Fill().Children(func() {
				if !shown {
					shown = true
					state.Show(c, notification.Options{Title: "Count", Duration: 5050 * time.Millisecond, ShowProgress: true, NoPauseOnHover: true, OnClose: func() { closed++ }})
				}
				notification.NotificationViewport(c, &state)
			}).DrawOver(func(p *ui.Painter, _ ui.Rect) {
				paints++
				p.After(time.Hour)
			})
		}, 400, 250)
		tt.Advance(time.Second)
		before := paints
		tt.Advance(time.Second)
		want := 30
		if fps == 2 {
			want = 2
		}
		if got := paints - before; got != want {
			t.Errorf("MaxFPS=%v: got %d paints in one second, want %d", fps, got, want)
		}
		tt.Advance(3049 * time.Millisecond)
		if closed != 0 {
			t.Fatal("notification closed early")
		}
		tt.Advance(time.Millisecond)
		if closed != 1 {
			t.Fatal("notification missed its deadline")
		}
	}
}
