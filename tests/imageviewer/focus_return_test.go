package imageviewer_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func TestTouchTapNormalTriggerAndThumbnailReturnFocusToTrigger(t *testing.T) {
	for _, kind := range []string{"button", "thumbnail"} {
		for _, mode := range []string{"direct_escape", "direct_close", "direct_backdrop", "switch_to_b_escape", "apply_then_escape", "same_batch_dismiss_open_b"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				var state imageviewer.State
				var trigA, trigB imageviewer.Trigger
				var ctx *ui.Context
				text := ui.NewSignal("draft")
				imgA := solidBitmap(80, 60)
				imgB := solidBitmap(120, 90)
				originA := imageviewer.Origin{Window: "w", Source: "touch", Item: "a"}
				originB := imageviewer.Origin{Window: "w", Source: "touch", Item: "b"}
				itemA := imageviewer.Item{
					Origin:  originA,
					Image:   imgA,
					Trigger: &trigA,
					Title:   "Image A",
				}
				itemB := imageviewer.Item{
					Origin:  originB,
					Image:   imgB,
					Trigger: &trigB,
					Title:   "Image B",
				}

				h := testkit.New(t, func() {
					ctx = ui.Current()
					ui.Column().Style(s.Gap(12), s.Padding(16)).Children(func() {
						ui.TextInput(text).Label("Draft").Style(s.Width(200))
						ui.Row().Style(s.Gap(8)).Children(func() {
							if kind == "thumbnail" {
								imageviewer.Thumbnail(&state, itemA, imageviewer.ThumbnailOptions{
									Width: 80, Height: 60,
								}).Key("thumb-a")
								imageviewer.Thumbnail(&state, itemB, imageviewer.ThumbnailOptions{
									Width: 80, Height: 60,
								}).Key("thumb-b")
							} else {
								trigA.Bind(ui.Button("Trigger A").OnClick(func() {
									state.Open(itemA)
								}))
								trigB.Bind(ui.Button("Trigger B").OnClick(func() {
									state.Open(itemB)
								}))
							}
						})
					})
					imageviewer.Viewer(&state, imageviewer.Options{})
				}, testkit.WithSize(720, 480), testkit.WithReduceMotion(false))
				h.SetLocale("en")

				labelA := "Trigger A"
				labelB := "Trigger B"
				if kind == "thumbnail" {
					labelA = "Inspect image: Image A"
					labelB = "Inspect image: Image B"
				}

				h.MustFocus("Draft")
				if !h.Focused("Draft") || !ctx.FocusTakesText() {
					t.Fatal("Draft did not take focus")
				}

				rectA := h.MustFind(labelA)
				centerA := rectA.Center()
				h.FingerDown(centerA)
				h.FingerUp(centerA)
				h.Frame()
				if !state.IsOpen() {
					t.Fatalf("touch tap on %q did not open viewer", labelA)
				}
				if got := state.Current().Trigger; got == nil || !got.Valid() || got.Bounds() != rectA {
					t.Fatalf("opened trigger bounds=%+v valid=%v, want %+v", got.Bounds(), got.Valid(), rectA)
				}
				h.Advance(60 * time.Millisecond)
				if !h.Animating() && !h.FrameRequested() {
					t.Fatal("expected shared-bounds open flight animation to be active")
				}
				h.Advance(400 * time.Millisecond)

				wantFocus := labelA
				switch mode {
				case "direct_escape":
					h.Key(0, ui.KeyEscape)
				case "direct_close":
					h.MustClick("Close image viewer")
				case "direct_backdrop":
					dlg := h.MustAccessByRole(ui.RoleDialog, "Image A")
					h.ClickAt(ui.Point{X: dlg.Bounds.X + 12, Y: dlg.Bounds.Y + dlg.Bounds.H/2})
				case "switch_to_b_escape":
					state.Open(itemB)
					h.Frame()
					wantFocus = labelB
					h.Key(0, ui.KeyEscape)
				case "apply_then_escape":
					req := state.Request()
					if !state.Apply(req, imageviewer.Item{
						Origin:  originA,
						Image:   imgB,
						Trigger: &trigA,
						Title:   "Image A HD",
					}) {
						t.Fatal("Apply upgrade rejected")
					}
					h.Frame()
					h.Key(0, ui.KeyEscape)
				case "same_batch_dismiss_open_b":
					ctx.Post(func() {
						state.Dismiss()
						state.Open(itemB)
					})
					h.Frame()
					wantFocus = labelB
					h.Key(0, ui.KeyEscape)
				}
				h.Advance(400 * time.Millisecond)
				h.SettleFrames(3)

				if state.IsOpen() {
					t.Fatalf("viewer stayed open after %s", mode)
				}
				if !h.Focused(wantFocus) {
					t.Fatalf("after touch tap + %s: want focus on %q, draftFocused=%v aFocused=%v bFocused=%v",
						mode, wantFocus, h.Focused("Draft"), h.Focused(labelA), h.Focused(labelB))
				}
				if got := h.Untracked(); len(got) != 0 {
					t.Fatalf("unexpected untracked reads after %s: %v", mode, got)
				}
				if got := h.OwnedWrites(); len(got) != 0 {
					t.Fatalf("unexpected owned writes after %s: %v", mode, got)
				}
			})
		}
	}
}

func TestNormalTriggerMouseAndKeyboardReturnFocusToTrigger(t *testing.T) {
	for _, input := range []string{"mouse", "keyboard"} {
		for _, switchToB := range []bool{false, true} {
			name := input + "/direct"
			if switchToB {
				name = input + "/switch_b"
			}
			t.Run(name, func(t *testing.T) {
				var state imageviewer.State
				var trigA, trigB imageviewer.Trigger
				text := ui.NewSignal("draft")
				imgA := solidBitmap(80, 60)
				imgB := solidBitmap(120, 90)
				itemA := imageviewer.Item{
					Origin:  imageviewer.Origin{Window: "w", Source: "normal", Item: "a"},
					Image:   imgA,
					Trigger: &trigA,
					Title:   "Normal A",
				}
				itemB := imageviewer.Item{
					Origin:  imageviewer.Origin{Window: "w", Source: "normal", Item: "b"},
					Image:   imgB,
					Trigger: &trigB,
					Title:   "Normal B",
				}

				h := testkit.New(t, func() {
					ui.Column().Style(s.Gap(12), s.Padding(16)).Children(func() {
						ui.TextInput(text).Label("Draft").Style(s.Width(200))
						ui.Row().Style(s.Gap(8)).Children(func() {
							trigA.Bind(ui.Button("Open A").OnClick(func() { state.Open(itemA) }))
							trigB.Bind(ui.Button("Open B").OnClick(func() { state.Open(itemB) }))
						})
					})
					imageviewer.Viewer(&state, imageviewer.Options{})
				}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				if input == "mouse" {
					h.MustFocus("Draft")
					h.MustClick("Open A")
				} else {
					h.MustFocus("Open A")
					h.Key(0, ui.KeyEnter)
				}
				h.SettleFrames(2)
				if !state.IsOpen() {
					t.Fatal("viewer did not open")
				}

				want := "Open A"
				if switchToB {
					state.Open(itemB)
					h.Frame()
					want = "Open B"
				}
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(3)

				if state.IsOpen() || !h.Focused(want) {
					t.Fatalf("after %s: open=%v want=%q draftFocused=%v aFocused=%v bFocused=%v",
						name, state.IsOpen(), want, h.Focused("Draft"), h.Focused("Open A"), h.Focused("Open B"))
				}
			})
		}
	}
}
