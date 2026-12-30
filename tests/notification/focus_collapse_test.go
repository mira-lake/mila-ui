package notification_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestNotificationPointerKeepsInputFocus(t *testing.T) {
	const closeLabel = "Close notification"

	for _, stack := range []notification.StackMode{notification.StackExpanded, notification.StackCollapsible} {
		for _, native := range []bool{false, true} {
			name := fmt.Sprintf("stack=%d/native=%t", stack, native)
			t.Run(name, func(t *testing.T) {
				var state notification.State
				var ctx *ui.Context
				text := ui.NewSignal("")
				var resultBtn ui.Element
				var actions, closes int
				focusResult := false

				h := testkit.New(t, func() {
					ctx = ui.Current()
					ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
						ui.TextInput(text).Label("Filter").Style(s.Width(240))
						resultBtn = ui.Button("Result").OnClick(func() {})
					})
					notification.Viewport(&state, notification.ViewportOptions{Stack: stack})
				}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				showNotice := func(id, title, body, action string) {
					if native {
						ctx.AddToast(ui.Toast{
							ID:          id,
							Title:       title,
							Description: body,
							Action:      action,
							Timeout:     -1,
							OnAction: func() {
								actions++
								if focusResult {
									resultBtn.Focus()
								}
							},
							OnClose: func() { closes++ },
						})
					} else {
						state.Show(notification.Notice{
							ID:          id,
							Title:       title,
							Description: body,
							Tone:        notification.Success,
							Duration:    -1,
							Action:      action,
							OnAction: func() {
								actions++
								if focusResult {
									resultBtn.Focus()
								}
							},
							OnClose: func() { closes++ },
						})
					}
					h.Frame()
				}

				showNotice("n1", "Archive ready", "Export finished cleanly.", "View file")
				if err := h.Focus("Filter"); err != nil {
					t.Fatal(err)
				}
				h.Type("abc")
				if text.Peek() != "abc" || !h.Focused("Filter") {
					t.Fatalf("setup typing failed: text=%q focused=%v", text.Peek(), h.Focused("Filter"))
				}

				card := cardBoundsByTitle(t, h, "Archive ready")
				titleRect, ok := findTextBounds(h, "Archive ready")
				if !ok {
					t.Fatal("missing title bounds")
				}
				descRect, ok := findTextBounds(h, "Export finished cleanly.")
				if !ok {
					t.Fatal("missing description bounds")
				}
				actionInfo, ok := h.AccessByRole(ui.RoleButton, "View file")
				if !ok {
					t.Fatal("missing action button")
				}
				closeInfo, ok := h.AccessByRole(ui.RoleButton, closeLabel)
				if !ok {
					t.Fatal("missing close button")
				}

				// Clicking card padding, title, description, and blank space beside
				// the action button must leave text input focus undisturbed.
				blankPoints := []struct {
					label string
					pt    ui.Point
				}{
					{"top-left padding", ui.Point{X: card.X + 6, Y: card.Y + 6}},
					{"title", titleRect.Center()},
					{"description", descRect.Center()},
					{"beside action", ui.Point{X: card.X + card.W - 20, Y: actionInfo.Bounds.Center().Y}},
				}
				wantText := "abc"
				for i, bp := range blankPoints {
					h.ClickAt(bp.pt)
					if !h.Focused("Filter") {
						t.Fatalf("clicking %s stole focus from input", bp.label)
					}
					ch := string(rune('1' + i))
					h.Type(ch)
					wantText += ch
					if text.Peek() != wantText {
						t.Fatalf("typing after clicking %s: got %q, want %q", bp.label, text.Peek(), wantText)
					}
				}

				// Clicking the close button must dismiss the notice without stealing input focus.
				h.ClickAt(closeInfo.Bounds.Center())
				if closes != 1 || h.HasText("Archive ready") {
					t.Fatalf("close click did not dismiss notice: closes=%d texts=%v", closes, h.Texts())
				}
				if !h.Focused("Filter") {
					t.Fatal("clicking notification close stole focus from input")
				}
				h.Type("xyz")
				wantText += "xyz"
				if text.Peek() != wantText {
					t.Fatalf("typing after closing notification: got %q, want %q", text.Peek(), wantText)
				}

				// Clicking the gap between two cards in an expanded stack keeps input focus.
				if stack == notification.StackExpanded {
					showNotice("g1", "First notice", "Body one.", "")
					showNotice("g2", "Second notice", "Body two.", "")
					r1 := cardBoundsByTitle(t, h, "First notice")
					r2 := cardBoundsByTitle(t, h, "Second notice")
					gapPt := ui.Point{X: r1.Center().X, Y: (r1.Y + r1.H + r2.Y) / 2}
					h.ClickAt(gapPt)
					if !h.Focused("Filter") {
						t.Fatal("clicking inter-card gap stole focus from input")
					}
					if native {
						ctx.CloseToast("g1")
						ctx.CloseToast("g2")
					} else {
						state.DismissAll()
					}
					h.Frame()
				}

				// Action button preserves host-controlled focus: when OnAction moves
				// focus it takes effect, and when OnAction does not move focus the
				// action press still leaves the text input.
				focusResult = false
				showNotice("a1", "Action one", "Open file.", "View file")
				if err := h.Focus("Filter"); err != nil {
					t.Fatal(err)
				}
				if err := h.Click("View file"); err != nil {
					t.Fatal(err)
				}
				if actions != 1 || h.HasText("Action one") {
					t.Fatalf("action click failed: actions=%d", actions)
				}
				if h.Focused("Filter") {
					t.Fatal("action button click should not keep focus in unrelated text input")
				}

				focusResult = true
				showNotice("a2", "Action two", "Open file.", "View file")
				if err := h.Focus("Filter"); err != nil {
					t.Fatal(err)
				}
				if err := h.Click("View file"); err != nil {
					t.Fatal(err)
				}
				if actions != 2 || !h.Focused("Result") {
					t.Fatalf("host focus from OnAction failed: actions=%d resultFocused=%v", actions, h.Focused("Result"))
				}

				// Positive keyboard & fresh click check: Tab reaches Close and Enter dismisses.
				showNotice("k1", "Keyboard close", "", "")
				for range 6 {
					h.Key(0, ui.KeyTab)
					if h.Focused(closeLabel) {
						break
					}
				}
				if !h.Focused(closeLabel) {
					t.Fatal("Tab could not reach close button")
				}
				h.Key(0, ui.KeyEnter)
				if h.HasText("Keyboard close") {
					t.Fatal("Enter on focused close button did not dismiss")
				}
			})
		}
	}
}

func TestNotificationHeldEnterAndEscapeDoNotFireNextNotice(t *testing.T) {
	const closeLabel = "Close notification"

	t.Run("managed_held_enter_next_has_action", func(t *testing.T) {
		var state notification.State
		bActions, cActions := 0, 0
		h := testkit.New(t, func() {
			notification.Viewport(&state, notification.ViewportOptions{})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(false))
		h.SetLocale("en")

		state.Show(notification.Notice{ID: "a", Title: "First", Duration: -1})
		state.Show(notification.Notice{ID: "b", Title: "Second", Action: "Retry", Duration: -1, OnAction: func() { bActions++ }})
		state.Show(notification.Notice{ID: "c", Title: "Third", Action: "Inspect", Duration: -1, OnAction: func() { cActions++ }})
		h.Frame()
		h.Advance(300 * time.Millisecond)

		// Tab to First's close button and hold Enter.
		h.Key(0, ui.KeyTab)
		if !h.Focused(closeLabel) {
			t.Fatal("failed to focus First close button")
		}
		h.KeyPress(0, ui.KeyEnter)
		h.SettleFrames(2)
		if h.HasText("First") {
			t.Fatal("Enter did not dismiss First")
		}
		if !h.Focused("Retry") {
			t.Fatal("managed handoff did not move focus to Second action button")
		}

		// Repeated Enter while still held (including after 500ms) must not invoke Second's action.
		h.KeyRepeat(0, ui.KeyEnter)
		h.SettleFrames(2)
		h.Advance(500 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEnter)
		h.SettleFrames(2)
		if !h.HasText("Second") || bActions != 0 || cActions != 0 {
			t.Fatalf("held Enter activated next notice action: hasSecond=%v bActions=%d cActions=%d", h.HasText("Second"), bActions, cActions)
		}
		if !h.Focused("Retry") {
			t.Fatal("focus left Second action button during ignored repeat")
		}

		// Releasing and sending two independent Enter presses fires Second, then Third once each.
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if h.HasText("Second") || bActions != 1 || !h.HasText("Third") || cActions != 0 {
			t.Fatalf("first fresh Enter did not fire Second only: hasSecond=%v bActions=%d hasThird=%v cActions=%d",
				h.HasText("Second"), bActions, h.HasText("Third"), cActions)
		}
		if !h.Focused("Inspect") {
			t.Fatal("handoff after Second did not move focus to Third action button")
		}
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if h.HasText("Third") || cActions != 1 {
			t.Fatalf("second fresh Enter did not fire Third: hasThird=%v cActions=%d", h.HasText("Third"), cActions)
		}
	})

	t.Run("managed_held_escape_next_stays_open", func(t *testing.T) {
		var state notification.State
		bActions := 0
		h := testkit.New(t, func() {
			notification.Viewport(&state, notification.ViewportOptions{})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		state.Show(notification.Notice{ID: "a", Title: "Alpha", Duration: -1})
		state.Show(notification.Notice{ID: "b", Title: "Beta", Action: "Open", Duration: -1, OnAction: func() { bActions++ }})
		h.Frame()

		h.Key(0, ui.KeyTab)
		h.KeyPress(0, ui.KeyEscape)
		h.SettleFrames(2)
		h.KeyRepeat(0, ui.KeyEscape)
		h.SettleFrames(2)
		h.KeyRelease(0, ui.KeyEscape)
		h.Frame()
		if h.HasText("Alpha") || !h.HasText("Beta") || bActions != 0 {
			t.Fatalf("held Escape dismissed Beta too: hasAlpha=%v hasBeta=%v bActions=%d", h.HasText("Alpha"), h.HasText("Beta"), bActions)
		}
		if !h.Focused("Open") {
			t.Fatal("Escape handoff did not keep focus on Beta action")
		}

		// Fresh Escape closes Beta cleanly without invoking its action.
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(2)
		if h.HasText("Beta") || bActions != 0 {
			t.Fatalf("fresh Escape failed on Beta: hasBeta=%v bActions=%d", h.HasText("Beta"), bActions)
		}
	})

	t.Run("native_held_enter_next_has_action", func(t *testing.T) {
		var ctx *ui.Context
		bActions, cActions := 0, 0
		h := testkit.New(t, func() {
			ctx = ui.Current()
			notification.Viewport(nil, notification.ViewportOptions{})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		ctx.AddToast(ui.Toast{ID: "n1", Title: "First", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "n2", Title: "Second", Action: "Retry", Timeout: -1, OnAction: func() { bActions++ }})
		ctx.AddToast(ui.Toast{ID: "n3", Title: "Third", Action: "Inspect", Timeout: -1, OnAction: func() { cActions++ }})
		h.Frame()

		// Focus First's close button and hold Enter; First closes.
		h.Key(0, ui.KeyTab)
		if !h.Focused(closeLabel) {
			t.Fatal("failed to focus native First close button")
		}
		h.KeyPress(0, ui.KeyEnter)
		h.SettleFrames(2)
		if h.HasText("First") {
			t.Fatal("Enter did not dismiss native First")
		}

		// While Enter is still held and focus reaches Second's action button, repeat must be ignored.
		if err := h.Focus("Retry"); err != nil {
			t.Fatal(err)
		}
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeySpace)
		h.KeyRepeat(0, ui.KeyEscape)
		h.SettleFrames(2)
		if !h.HasText("Second") || bActions != 0 || cActions != 0 {
			t.Fatalf("held repeat fired native Second: hasSecond=%v bActions=%d cActions=%d", h.HasText("Second"), bActions, cActions)
		}

		// Release and press independent Enter on Second, then independent Enter on Third.
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if h.HasText("Second") || bActions != 1 || !h.HasText("Third") || cActions != 0 {
			t.Fatalf("first fresh Enter on native Second failed: hasSecond=%v bActions=%d hasThird=%v cActions=%d",
				h.HasText("Second"), bActions, h.HasText("Third"), cActions)
		}

		if err := h.Focus("Inspect"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if h.HasText("Third") || cActions != 1 {
			t.Fatalf("second fresh Enter on native Third failed: hasThird=%v cActions=%d", h.HasText("Third"), cActions)
		}
	})
}
