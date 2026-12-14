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

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func findTextBounds(h *testkit.Harness, label string) (ui.Rect, bool) {
	if n, ok := h.AccessByRole(ui.RoleText, label); ok {
		return n.Bounds, true
	}
	return h.Find(label)
}

func TestNotificationCountdownHoverFocusAndIdle(t *testing.T) {
	for _, skip := range []bool{false, true} {
		t.Run(map[bool]string{false: "pause", true: "continue"}[skip], func(t *testing.T) {
			var state notification.State
			closed := 0
			h := testkit.New(t, func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					button.Button("Show", button.Options{}).OnClick(func() {
						state.Show(notification.Notice{
							Title:          "Countdown",
							Duration:       time.Second,
							ShowProgress:   true,
							NoPauseOnHover: skip,
							OnClose:        func() { closed++ },
						})
					})
				})
				notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
			}, testkit.WithSize(640, 400))

			if err := h.Click("Show"); err != nil {
				t.Fatal(err)
			}
			h.MoveTo(ui.Point{X: 5, Y: 350})
			frame := bytes.Clone(h.Image().Pix)
			h.AssertBudget("countdown tick is pure paint", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(200 * time.Millisecond)
			})
			if bytes.Equal(frame, h.Image().Pix) {
				t.Fatal("countdown progress bar did not paint")
			}

			r, _ := h.Find("Countdown")
			h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			h.Advance(2 * time.Second)
			if skip {
				if h.HasText("Countdown") || closed != 1 {
					t.Fatal("hover-independent notice failed to expire")
				}
			} else {
				if !h.HasText("Countdown") || closed != 0 {
					t.Fatal("hover failed to pause")
				}
				if h.Timers() != 0 {
					t.Fatalf("paused countdown left %d active timers", h.Timers())
				}
				h.MoveTo(ui.Point{X: 5, Y: 350})
				h.Advance(850 * time.Millisecond)
				if h.HasText("Countdown") || closed != 1 {
					t.Fatal("leave failed to resume remaining time")
				}
			}
			h.Advance(200 * time.Millisecond) // Let the card's finite exit finish.
			if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
				t.Fatalf("closed stack did not settle: frame=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
			}
			before := h.Stats().Frames
			h.Advance(time.Second)
			if h.Stats().Frames != before || closed != 1 {
				t.Fatalf("closed stack rendered idle frames: %d -> %d, closed=%d", before, h.Stats().Frames, closed)
			}
		})
	}
}

func TestNotificationPauseOnWindowHidden(t *testing.T) {
	var state notification.State
	closed := 0
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	state.Show(notification.Notice{
		Title:        "Hidden pause",
		Duration:     time.Second,
		ShowProgress: true,
		OnClose:      func() { closed++ },
	})
	h.Frame()

	h.MoveTo(ui.Point{X: 4, Y: 390})
	h.Advance(200 * time.Millisecond)
	if closed != 0 || !h.HasText("Hidden pause") {
		t.Fatal("notice closed early")
	}

	h.SetWindowHidden(true)
	h.Frame()
	if h.Timers() != 0 || h.FrameRequested() || h.Animating() {
		t.Fatalf("hidden window kept timers/frames alive: timers=%d frame=%v anim=%v", h.Timers(), h.FrameRequested(), h.Animating())
	}
	h.Advance(3 * time.Second)
	if closed != 0 || !h.HasText("Hidden pause") {
		t.Fatal("hidden window failed to pause auto-dismiss timer")
	}

	h.SetWindowHidden(false)
	h.Frame()
	h.Advance(900 * time.Millisecond)
	if closed != 1 || h.HasText("Hidden pause") {
		t.Fatalf("unhiding window failed to resume countdown: closed=%d", closed)
	}
	if h.Timers() != 0 || h.FrameRequested() || h.Animating() {
		t.Fatalf("expired notice left residual activity: timers=%d frame=%v anim=%v", h.Timers(), h.FrameRequested(), h.Animating())
	}
}

func TestNotificationKeyboardActionAndEscape(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		var state notification.State
		actions, closes := 0, 0
		h := testkit.New(t, func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				button.Button("Show", button.Options{}).OnClick(func() {
					state.Show(notification.Notice{
						Title:          "Action notice",
						Duration:       time.Second,
						NoPauseOnHover: true,
						Action:         "View file",
						OnAction:       func() { actions++ },
						OnClose:        func() { closes++ },
					})
				})
			})
			notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
		}, testkit.WithSize(640, 400))

		if err := h.Click("Show"); err != nil {
			t.Fatal(err)
		}
		h.MoveTo(ui.Point{X: 4, Y: 350})
		h.Key(0, ui.KeyTab)
		if a, ok := h.AccessByRole(ui.RoleButton, "View file"); !ok || !a.Focused {
			t.Fatal("notification stole focus or action is not Tab reachable")
		}
		h.Advance(2 * time.Second)
		if !h.HasText("Action notice") {
			t.Fatal("keyboard focus must pause even without hover pause")
		}
		h.Key(0, key)
		if h.HasText("Action notice") || closes != 1 {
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
	sequence := 0
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400))

	for i := 0; i < 4; i++ {
		sequence++
		state.Show(notification.Notice{
			ID:       string(rune('a' + sequence)),
			Title:    string(rune('A' + sequence)),
			Duration: -1,
			OnClose:  func() { closes++ },
		})
		h.Frame()
	}
	if h.HasText("B") || !h.HasText("C") || !h.HasText("D") || !h.HasText("E") || closes != 1 {
		t.Fatal("capacity should dismiss oldest and retain three")
	}
	h.MoveTo(ui.Point{X: 0, Y: 350})
	h.Advance(time.Hour)
	if !h.HasText("E") {
		t.Fatal("persistent notice expired")
	}
	state.Show(notification.Notice{ID: "e", Title: "Updated", Duration: time.Second})
	h.Frame()
	if h.HasText("E") || !h.HasText("Updated") || closes != 1 {
		t.Fatal("same-ID update must replace without dismissal")
	}
	h.Advance(time.Second)
	if h.HasText("Updated") {
		t.Fatal("updated timeout did not restart")
	}
	state.DismissAll()
	h.Frame()
	if h.HasText("C") || h.HasText("D") || closes != 3 {
		t.Fatalf("clear failed: closes=%d", closes)
	}
}

func TestNotificationNarrowThemesAndRendering(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, width := range []float32{320, 1280} {
			var state notification.State
			h := testkit.New(t, func() {
				notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
			}, testkit.WithSize(width, 500), testkit.WithMode(mode))
			state.Show(notification.Notice{
				Title:        "导出已完成",
				Description:  "会话记录已准备好，可以继续当前工作。",
				Tone:         notification.NotificationSuccess,
				Duration:     8 * time.Second,
				ShowProgress: true,
				Action:       "查看文件",
			})
			h.Frame()
			h.MoveTo(ui.Point{X: 1, Y: 490})
			h.Advance(time.Second)
			for _, label := range []string{"导出已完成", "会话记录已准备好，可以继续当前工作。", "查看文件"} {
				r, ok := h.Find(label)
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
				if err := png.Encode(f, h.Image()); err != nil {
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
					Mode:          mode,
					HighContrast:  highContrast,
					PanelMaterial: theme.PanelTranslucent,
				})
				tok := app.Tokens()
				var state notification.State
				backdrop := s.RGB(190, 212, 232)
				h := testkit.New(t, func() {
					theme.AdoptAppearance(app)
					ui.Box().Style(s.Size(s.Fill), s.Background(backdrop))
					notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
				}, testkit.WithSize(600, 400), testkit.WithoutTheme(), testkit.WithPreferences(ui.Preferences{
					ReduceMotion:       true,
					ReduceTransparency: mode != theme.AppearanceBlack,
				}))

				face := theme.WithAlpha8(tok.Surface.Overlay, 255)
				edge := tok.Border.Floating
				if mode == theme.AppearanceBlack {
					edge = tok.OLEDFrameBorder(theme.OLEDFrameRest)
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
					state.Show(notification.Notice{
						ID:           "notice",
						Title:        "An update",
						Tone:         tc.kind,
						Duration:     time.Minute,
						ShowProgress: true,
					})
					h.Frame()
					card, ok := h.AccessByRole(ui.RoleStatus, "")
					if !ok {
						t.Fatal("missing native toast")
					}
					r := card.Bounds
					x, y := int(r.X), int(r.Y)
					mid := int(r.X + r.W/2)
					img := h.Image()
					assertNotificationPixel(t, img, mid, y+5, face, "card surface")
					assertNotificationPixel(t, img, mid, y, theme.Composite(edge, face), "card perimeter")
					assertNotificationPixel(t, img, mid, int(r.Y+r.H)-2, tc.tone.Mark, "countdown fill")
					if tc.kind != notification.NotificationPlain {
						assertNotificationPixel(t, img, x+20, y+28, theme.Composite(tc.tone.Surface, face), "status well")
					}
					if mode == theme.AppearanceBlack {
						assertNotificationPixel(t, img, mid, y+2, s.RGB(0, 0, 0), "OLED inside edge")
						assertNotificationPixel(t, img, mid, y-2, backdrop, "OLED outside edge")
					}
				}
			})
		}
	}
}

func assertNotificationPixel(t *testing.T, img *image.RGBA, x, y int, want s.Color, role string) {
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
		h := testkit.New(t, func() {
			ui.Button("Show").OnClick(func() {
				state.Show(notification.Notice{
					Title:       title,
					Description: description,
					Tone:        notification.NotificationInfo,
					Duration:    -1,
					Action:      "View details",
				})
			})
			notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
		}, testkit.WithSize(640, 400), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")
		h.SetDirection(direction)
		if err := h.Click("Show"); err != nil {
			t.Fatal(err)
		}
		h.MoveTo(ui.Point{X: 4, Y: 350})
		h.Advance(time.Second)

		head, headOK := findTextBounds(h, title)
		body, bodyOK := findTextBounds(h, description)
		closeR, closeOK := h.Find(closeLabel)
		if !headOK || !bodyOK || !closeOK {
			t.Fatalf("direction %v: missing card content", direction)
		}
		overlaps := func(r ui.Rect) bool { return r.X < closeR.X+closeR.W && r.X+r.W > closeR.X }
		if overlaps(head) || !overlaps(body) || body.Y < closeR.Y+closeR.H {
			t.Fatalf("direction %v: title must clear the close button and description must extend below it. title=%+v description=%+v close=%+v", direction, head, body, closeR)
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("View details") {
			t.Fatal("first Tab did not focus the notification action")
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused(closeLabel) {
			t.Fatal("second Tab did not focus the notification close button")
		}
		h.Key(0, ui.KeySpace)
		if h.HasText(title) {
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
		actions, closes := 0, 0
		h := testkit.New(t, func() {
			notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
		}, testkit.WithSize(132, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SetDirection(direction)
		state.Show(notification.Notice{
			Title:       title,
			Description: description,
			Tone:        notification.NotificationSuccess,
			Duration:    -1,
			Action:      action,
			OnAction:    func() { actions++ },
			OnClose:     func() { closes++ },
		})
		h.Frame()

		head, headOK := findTextBounds(h, title)
		body, bodyOK := findTextBounds(h, description)
		closeR, closeOK := h.Find(closeLabel)
		if !headOK || !bodyOK || !closeOK || head.W < 60 || body.W < 60 || head.Y < closeR.Y+closeR.H {
			t.Fatalf("direction %v: title/body need usable width below the header: title=%+v body=%+v close=%+v", direction, head, body, closeR)
		}
		if err := h.Click(action); err != nil {
			t.Fatal(err)
		}
		if actions != 1 || closes != 1 || h.HasText(title) {
			t.Fatalf("action did not run and dismiss once: actions=%d closes=%d", actions, closes)
		}
	}
}

func TestNotificationIndependentHoverPoliciesAndReset(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400))
	state.Show(notification.Notice{ID: "paused", Title: "Paused", Duration: time.Second, ShowProgress: true})
	state.Show(notification.Notice{ID: "running", Title: "Running", Duration: time.Second, ShowProgress: true, NoPauseOnHover: true})
	h.Frame()

	r, _ := h.Find("Paused")
	h.MoveTo(r.Center())
	h.Advance(2 * time.Second)
	if !h.HasText("Paused") || h.HasText("Running") {
		t.Fatal("one hover policy affected the other notification")
	}
	h.MoveTo(ui.Point{X: 1, Y: 390})
	h.Advance(800 * time.Millisecond)
	state.Show(notification.Notice{ID: "paused", Title: "Reset", Duration: time.Second, ShowProgress: true})
	h.Frame()
	h.Advance(800 * time.Millisecond)
	if !h.HasText("Reset") {
		t.Fatal("same-ID update retained old elapsed time")
	}
	h.Advance(250 * time.Millisecond)
	if h.HasText("Reset") {
		t.Fatal("reset countdown failed to expire")
	}
}

func TestNotificationCloseCallbackReplacementSurvivesOldExpiry(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400))
	state.Show(notification.Notice{
		ID:       "first",
		Title:    "First",
		Duration: time.Second,
		OnClose: func() {
			state.Show(notification.Notice{ID: "second", Title: "Replacement", Duration: -1})
		},
	})
	state.Show(notification.Notice{ID: "second", Title: "Second", Duration: time.Second})
	h.Frame()

	h.MoveTo(ui.Point{X: 1, Y: 390})
	h.Advance(2 * time.Second)
	if !h.HasText("Replacement") || h.HasText("First") || h.HasText("Second") {
		t.Fatal("expiry of an old notice closed its callback's fresh replacement")
	}
}

func TestNotificationClosePreservesNativeToastFocus(t *testing.T) {
	var state notification.State
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400))
	state.Show(notification.Notice{ID: "first", Title: "First", Action: "First action", Duration: -1})
	state.Show(notification.Notice{ID: "second", Title: "Second", Action: "Second action", Duration: -1})
	ctx.AddToast(ui.Toast{ID: "native", Title: "Native", Action: "Native action", Timeout: -1})
	h.Frame()

	for i := 0; i < 5; i++ {
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Native action") {
		t.Fatal("expected Tab to move from the managed notice to the native toast")
	}
	state.Dismiss("second")
	h.Frame()
	if h.HasText("Second") || !h.Focused("Native action") {
		t.Fatal("closing the previous notice stole focus from the native toast")
	}
}

func TestNotificationHiddenHandoffDoesNotPauseCountdown(t *testing.T) {
	var state notification.State
	var ctx *ui.Context
	closed := 0
	h := testkit.New(t, func() {
		ctx = ui.Current()
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{
			Stack: notification.NotificationStackCollapsible,
		})
	}, testkit.WithSize(640, 400))
	state.Show(notification.Notice{ID: "older", Title: "Hidden under native toasts", Duration: -1})
	for _, id := range []string{"native-a", "native-b", "native-c"} {
		ctx.AddToast(ui.Toast{ID: id, Title: id, Timeout: -1})
	}
	state.Show(notification.Notice{
		ID:       "front",
		Title:    "Front",
		Action:   "Front action",
		Duration: -1,
		OnClose: func() {
			state.Show(notification.Notice{Title: "Follow-up", Duration: time.Second, OnClose: func() { closed++ }})
		},
	})
	h.Frame()

	h.MoveTo(ui.Point{X: 2, Y: 390})
	h.Advance(300 * time.Millisecond)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Front action") {
		t.Fatal("front notice did not receive keyboard focus")
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(300 * time.Millisecond)
	if h.HasText("Front") || !h.HasText("Follow-up") {
		t.Fatal("Escape did not replace the front notice with its follow-up")
	}
	h.Advance(2 * time.Second)
	if h.HasText("Follow-up") || closed != 1 {
		t.Fatalf("handoff to an invisible notice paused the follow-up: closes=%d", closed)
	}
}

func TestNotificationSameIDRemovedActionHandsOffToClose(t *testing.T) {
	var state notification.State
	closed := 0
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{
			Stack: notification.NotificationStackCollapsible,
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	state.Show(notification.Notice{
		ID:       "notice",
		Title:    "Before",
		Action:   "Inspect",
		Duration: -1,
		OnClose:  func() { t.Error("replacement dismissed old notice") },
	})
	h.Frame()

	h.MoveTo(ui.Point{X: 2, Y: 390})
	h.Key(0, ui.KeyTab)
	if !h.Focused("Inspect") {
		t.Fatal("action did not receive keyboard focus")
	}
	state.Show(notification.Notice{
		ID:       "notice",
		Title:    "After",
		Duration: time.Second,
		OnClose:  func() { closed++ },
	})
	h.Frame()
	h.Advance(2 * time.Second)
	if !h.HasText("After") || h.HasText("Inspect") || closed != 0 {
		t.Fatal("replacement should pause with its close control focused")
	}
	h.Key(0, ui.KeySpace)
	if closed != 1 || h.HasText("After") {
		t.Fatal("Space did not dismiss the replacement through its close control")
	}
}

func TestNotificationSameIDToneChangeKeepsActionFocus(t *testing.T) {
	var state notification.State
	var acted []notification.Tone
	showTone := func(tone notification.Tone) {
		current := tone
		state.Show(notification.Notice{
			ID:       "export",
			Title:    "Export ready",
			Tone:     current,
			Action:   "View files",
			Duration: -1,
			OnAction: func() { acted = append(acted, current) },
		})
	}
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400))
	showTone(notification.NotificationPlain)
	h.Frame()

	h.Key(0, ui.KeyTab)
	if !h.Focused("View files") {
		t.Fatal("action did not receive keyboard focus")
	}
	h.AssertBudget("same-ID update mounts zero elements", testkit.Budget{
		Made: testkit.Zero,
	}, func() {
		showTone(notification.NotificationSuccess)
		h.Frame()
	})
	for _, width := range []float32{640, 132} {
		h.Resize(width, 400)
		if !h.Focused("View files") {
			t.Fatalf("same-ID action lost focus after a tone change at %v DIP", width)
		}
	}
	h.Key(0, ui.KeyEnter)
	if len(acted) != 1 || acted[0] != notification.NotificationSuccess || h.HasText("Export ready") {
		t.Fatalf("focused action must only run the replacement callback and dismiss: acted=%v", acted)
	}
}

func TestDismissPreservesUnknownIDsAndReentrantNotices(t *testing.T) {
	var state notification.State
	var firstClosed, secondClosed, newClosed int
	h := testkit.New(t, func() {
		notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
	}, testkit.WithSize(640, 400))

	state.Show(notification.Notice{
		ID:       "first",
		Title:    "First",
		Duration: -1,
		OnClose: func() {
			firstClosed++
			for _, id := range []string{"first", "second"} {
				state.Show(notification.Notice{
					ID:       id,
					Title:    "New " + id,
					Duration: -1,
					OnClose:  func() { newClosed++ },
				})
			}
		},
	})
	state.Show(notification.Notice{
		ID:       "second",
		Title:    "Second",
		Duration: -1,
		OnClose:  func() { secondClosed++ },
	})
	h.Frame()

	for _, id := range []string{"", "unknown"} {
		state.Dismiss(id)
		h.Frame()
		if !h.HasText("First") || !h.HasText("Second") || firstClosed != 0 || secondClosed != 0 {
			t.Fatalf("Dismiss(%q) changed active notices", id)
		}
	}
	state.DismissAll()
	h.Frame()
	if !h.HasText("New first") || !h.HasText("New second") || firstClosed != 1 || secondClosed != 0 || newClosed != 0 {
		t.Fatalf("reentrant dismissal counts = %d, %d, %d", firstClosed, secondClosed, newClosed)
	}
	state.DismissAll()
	h.Frame()
	if firstClosed != 1 || secondClosed != 0 || newClosed != 2 {
		t.Fatalf("final dismissal counts = %d, %d, %d", firstClosed, secondClosed, newClosed)
	}
}

func TestPaintWakeupsRespectWindowPace(t *testing.T) {
	for _, fps := range []float32{2, 30, 60} {
		t.Run(fmt.Sprintf("fps=%v", fps), func(t *testing.T) {
			var state notification.State
			var closed int
			h := testkit.New(t, func() {
				motion.Adopt(motion.Policy{MaxFPS: fps})
				notification.NotificationViewport(&state, notification.NotificationViewportOptions{})
			}, testkit.WithSize(400, 250))
			state.Show(notification.Notice{
				Title:          "Count",
				Duration:       5050 * time.Millisecond,
				ShowProgress:   true,
				NoPauseOnHover: true,
				OnClose:        func() { closed++ },
			})
			h.Frame()

			h.Advance(time.Second)
			before := h.Stats().Frames
			h.Advance(time.Second)
			// Advance(1s) triggers scheduled pace frames plus the final Advance Frame().
			want := 30
			if fps == 2 {
				want = 2
			}
			got := h.Stats().Frames - before
			if got < want || got > want+2 {
				t.Errorf("MaxFPS=%v: got %d frames in one second, want ~%d", fps, got, want)
			}
			// Account for the 16ms frame step each Frame()/Advance() call adds.
			h.Advance(2950 * time.Millisecond)
			if closed != 0 {
				t.Fatal("notification closed early")
			}
			h.Advance(100 * time.Millisecond)
			if closed != 1 {
				t.Fatal("notification missed its deadline")
			}
		})
	}
}

func TestSameIDCountdownTracksDurationChanges(t *testing.T) {
	for name, stack := range appearanceStacks {
		t.Run(name, func(t *testing.T) {
			var state notification.State
			closed := 0
			h := testkit.New(t, func() {
				notification.NotificationViewport(&state, notification.NotificationViewportOptions{Stack: stack})
			}, testkit.WithSize(640, 440))
			show := func(duration time.Duration) {
				state.Show(notification.Notice{
					ID: "sync", Title: "Sync", ShowProgress: true, Duration: duration,
					NoPauseOnHover: true, OnClose: func() { closed++ },
				})
				h.Frame()
			}
			// Read two strips along the bottom edge, clear of the rounded corners.
			sample := func() (left, right []byte) {
				t.Helper()
				r := notificationBounds(t, h)
				if r.W < 80 || r.H < 8 {
					t.Fatalf("invalid card bounds %+v", r)
				}
				frame := h.Image()
				strip := func(part float32) []byte {
					return cropRectPixels(frame, ui.Rect{X: r.X + part*r.W, Y: r.Y + r.H - 6, W: 8, H: 6})
				}
				return strip(.25), strip(.75)
			}
			show(-1)
			h.Advance(time.Second)
			baseL, baseR := sample()
			for i := range 2 {
				show(4 * time.Second)
				h.Advance(800 * time.Millisecond)
				left, right := sample()
				if bytes.Equal(left, baseL) || bytes.Equal(right, baseR) {
					t.Fatalf("update %d did not paint a countdown", i)
				}
				h.Advance(1500 * time.Millisecond)
				midL, midR := sample()
				if !bytes.Equal(left, midL) || bytes.Equal(right, midR) {
					t.Fatalf("update %d did not shrink the countdown from the end", i)
				}
				if i == 0 {
					show(-1)
					h.Advance(4 * time.Second)
					stickyL, stickyR := sample()
					if !bytes.Equal(baseL, stickyL) || !bytes.Equal(baseR, stickyR) || closed != 0 || h.Timers() != 0 {
						t.Fatal("persistent replacement kept the countdown")
					}
				}
			}
			h.Advance(4 * time.Second)
			if closed != 1 || h.HasText("Sync") || h.Timers() != 0 {
				t.Fatalf("replacement did not expire cleanly: closed=%d timers=%d", closed, h.Timers())
			}
		})
	}
}
