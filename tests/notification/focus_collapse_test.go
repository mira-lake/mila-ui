package notification_test

import (
	"fmt"
	"testing"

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
