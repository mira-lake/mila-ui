package composer_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

type dockImageFixture struct {
	state   *composer.State
	files   *dropzone.State
	viewer  *imageviewer.State
	svc     *ui.Context
	submits []composer.SubmitEvent
}

func setupDockImageFocusTest(t *testing.T, readOnly, reduceMotion bool) (*dockImageFixture, *testkit.Harness) {
	t.Helper()
	f := &dockImageFixture{
		state:  composer.NewState(),
		files:  dropzone.NewState(),
		viewer: &imageviewer.State{},
	}
	tt := testkit.NewDeferred(t, func() {
		f.svc = ui.Current()
		composer.Composer(f.state, composer.Options{
			ReadOnly:       prop.Flag(readOnly),
			SubmitShortcut: composer.SubmitEnter,
			Attachments: composer.AttachmentOptions{
				Enabled:     prop.True,
				Files:       f.files,
				ImageViewer: f.viewer,
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				f.submits = append(f.submits, ev)
			},
		})
	}, 800, 560, testkit.WithReduceMotion(reduceMotion))
	tt.SetLocale("en")
	tt.Frame()
	t.Cleanup(func() {
		f.state.Close()
		f.files.Close()
		f.viewer.Dismiss()
	})
	return f, tt
}

func TestDockImagePointerAndTouchReturnFocusToEditorAndEnterSubmits(t *testing.T) {
	for _, pointer := range []string{"mouse", "touch"} {
		for _, kind := range []string{"file", "draft"} {
			for _, dismiss := range []string{"escape", "close", "backdrop"} {
				t.Run(pointer+"/"+kind+"/"+dismiss, func(t *testing.T) {
					f, tt := setupDockImageFocusTest(t, false, false)
					pngBytes := makeTestPNG(t, 120, 80, color.RGBA{R: 36, G: 132, B: 214, A: 255})
					f.files.AddPNGBytes("shot.png", pngBytes)
					targetLabel := "Inspect image shot.png"
					if kind == "draft" {
						item := f.files.Summaries()[0]
						f.state.AddDraftAttachment(composer.QueuedAttachment{
							ID:   item.ID,
							Kind: "image",
							Name: "draft-shot.png",
						})
						targetLabel = "Inspect image draft-shot.png"
					}
					tt.Frame()

					if err := tt.Focus("Message composer"); err != nil {
						t.Fatalf("focus editor: %v", err)
					}
					tt.Type("hello world")
					tt.Frame()
					if !tt.Focused("Message composer") || !f.svc.FocusTakesText() {
						t.Fatalf("editor did not hold text focus before activation: focused=%v takesText=%v",
							tt.Focused("Message composer"), f.svc.FocusTakesText())
					}

					chipRect, ok := tt.Find(targetLabel)
					if !ok || chipRect.Empty() {
						t.Fatalf("missing image chip %q", targetLabel)
					}
					if pointer == "touch" {
						center := chipRect.Center()
						tt.FingerDown(center)
						tt.FingerUp(center)
						tt.Frame()
					} else {
						if err := tt.Click(targetLabel); err != nil {
							t.Fatalf("click %q: %v", targetLabel, err)
						}
					}
					if !f.viewer.IsOpen() {
						t.Fatalf("%s on %q did not open imageviewer", pointer, targetLabel)
					}
					opened := f.viewer.Current()
					if opened.Trigger == nil || !opened.Trigger.Valid() {
						t.Fatalf("opened trigger invalid: %+v", opened.Trigger)
					}
					gotBounds := opened.Trigger.Bounds()
					if gotBounds.Empty() ||
						math.Abs(float64(gotBounds.Center().X-chipRect.Center().X)) > 1 ||
						math.Abs(float64(gotBounds.Center().Y-chipRect.Center().Y)) > 1 ||
						math.Abs(float64(gotBounds.W-chipRect.W)) > 1 ||
						math.Abs(float64(gotBounds.H-chipRect.H)) > 1 {
						t.Fatalf("opened trigger bounds=%+v, want near %+v", gotBounds, chipRect)
					}
					// Confirm shared-bounds open flight animation runs.
					tt.Advance(60 * time.Millisecond)
					if !tt.Animating() && !tt.FrameRequested() {
						t.Fatal("expected shared-bounds open flight animation to be active")
					}
					tt.Advance(400 * time.Millisecond)
					tt.SettleFrames(3)

					switch dismiss {
					case "escape":
						tt.Key(0, ui.KeyEscape)
					case "close":
						if err := tt.Click("Close image viewer"); err != nil {
							t.Fatalf("click close: %v", err)
						}
					case "backdrop":
						dlg := tt.MustAccessByRole(ui.RoleDialog, opened.Title)
						tt.ClickAt(ui.Point{X: dlg.Bounds.X + 12, Y: dlg.Bounds.Y + dlg.Bounds.H/2})
					}
					tt.Advance(400 * time.Millisecond)
					tt.SettleFrames(3)

					if f.viewer.IsOpen() {
						t.Fatalf("imageviewer stayed open after %s", dismiss)
					}
					if !tt.Focused("Message composer") || !f.svc.FocusTakesText() {
						t.Fatalf("focus did not return to editor after %s/%s: editorFocused=%v takesText=%v chipFocused=%v",
							pointer, dismiss, tt.Focused("Message composer"), f.svc.FocusTakesText(), tt.Focused(targetLabel))
					}
					if tt.Focused(targetLabel) {
						t.Fatalf("image chip %q unexpectedly stole focus after %s/%s", targetLabel, pointer, dismiss)
					}

					tt.Key(0, ui.KeyEnter)
					tt.Frame()
					if f.viewer.IsOpen() {
						t.Fatal("Enter after closing imageviewer reopened the viewer instead of submitting")
					}
					if len(f.submits) != 1 || f.submits[0].Text != "hello world" {
						t.Fatalf("Enter did not submit draft: submits=%+v", f.submits)
					}
				})
			}
		}
	}
}

func TestDockImageKeyboardTabActivationReturnsFocusToChip(t *testing.T) {
	for _, kind := range []string{"file", "draft"} {
		for _, activate := range []struct {
			name string
			key  ui.Key
		}{
			{name: "enter", key: ui.KeyEnter},
			{name: "space", key: ui.KeySpace},
		} {
			for _, dismiss := range []string{"escape", "close"} {
				t.Run(kind+"/"+activate.name+"/"+dismiss, func(t *testing.T) {
					f, tt := setupDockImageFocusTest(t, false, true)
					pngBytes := makeTestPNG(t, 96, 64, color.RGBA{R: 80, G: 170, B: 110, A: 255})
					f.files.AddPNGBytes("shot.png", pngBytes)
					targetLabel := "Inspect image shot.png"
					if kind == "draft" {
						item := f.files.Summaries()[0]
						f.state.AddDraftAttachment(composer.QueuedAttachment{
							ID:   item.ID,
							Kind: "image",
							Name: "draft-shot.png",
						})
						targetLabel = "Inspect image draft-shot.png"
					}
					tt.Frame()

					if err := tt.Focus("Message composer"); err != nil {
						t.Fatalf("focus editor: %v", err)
					}
					foundChip := false
					for range 24 {
						tt.Key(0, ui.KeyTab)
						if tt.Focused(targetLabel) {
							foundChip = true
							break
						}
					}
					if !foundChip {
						t.Fatalf("Tab navigation never reached %q", targetLabel)
					}

					tt.Key(0, activate.key)
					tt.SettleFrames(3)
					if !f.viewer.IsOpen() {
						t.Fatalf("%s on focused chip %q did not open imageviewer", activate.name, targetLabel)
					}

					switch dismiss {
					case "escape":
						tt.Key(0, ui.KeyEscape)
					case "close":
						if err := tt.Click("Close image viewer"); err != nil {
							t.Fatalf("click close: %v", err)
						}
					}
					tt.Advance(400 * time.Millisecond)
					tt.SettleFrames(3)

					if f.viewer.IsOpen() {
						t.Fatalf("imageviewer stayed open after %s", dismiss)
					}
					if !tt.Focused(targetLabel) {
						t.Fatalf("focus did not return to keyboard-activated chip %q (editorFocused=%v)",
							targetLabel, tt.Focused("Message composer"))
					}
				})
			}
		}
	}
}

func TestDockImageEdgeCasesFocusReturnAndGuards(t *testing.T) {
	t.Run("read_only_mouse_click_returns_focus_to_editor", func(t *testing.T) {
		f, tt := setupDockImageFocusTest(t, true, true)
		f.state.ReplaceDraft("read only draft")
		f.files.AddPNGBytes("ro.png", makeTestPNG(t, 64, 48, color.RGBA{R: 120, G: 120, B: 200, A: 255}))
		tt.Frame()

		if err := tt.Focus("Message composer"); err != nil {
			t.Fatalf("focus read-only editor: %v", err)
		}
		if err := tt.Click("Inspect image ro.png"); err != nil {
			t.Fatalf("click image chip in read-only mode: %v", err)
		}
		tt.SettleFrames(2)
		if !f.viewer.IsOpen() {
			t.Fatal("read-only image chip did not open viewer")
		}
		tt.Key(0, ui.KeyEscape)
		tt.SettleFrames(2)
		if f.viewer.IsOpen() || !tt.Focused("Message composer") {
			t.Fatalf("read-only close failed: open=%v editorFocused=%v chipFocused=%v",
				f.viewer.IsOpen(), tt.Focused("Message composer"), tt.Focused("Inspect image ro.png"))
		}
	})

	t.Run("no_prior_window_focus_returns_to_chip", func(t *testing.T) {
		f, tt := setupDockImageFocusTest(t, false, true)
		f.files.AddPNGBytes("unfocused.png", makeTestPNG(t, 64, 48, color.RGBA{R: 100, G: 150, B: 220, A: 255}))
		tt.Frame()

		if tt.Focused("Message composer") {
			t.Fatal("editor should not start focused")
		}
		if err := tt.Click("Inspect image unfocused.png"); err != nil {
			t.Fatalf("click chip with no prior focus: %v", err)
		}
		tt.SettleFrames(2)
		if !f.viewer.IsOpen() {
			t.Fatal("viewer did not open")
		}
		tt.Key(0, ui.KeyEscape)
		tt.SettleFrames(2)
		if f.viewer.IsOpen() || !tt.Focused("Inspect image unfocused.png") {
			t.Fatalf("expected chip focus when window had no prior focus: open=%v chipFocused=%v editorFocused=%v",
				f.viewer.IsOpen(), tt.Focused("Inspect image unfocused.png"), tt.Focused("Message composer"))
		}
	})

	t.Run("reopen_during_exit_flight_preserves_editor_focus", func(t *testing.T) {
		f, tt := setupDockImageFocusTest(t, false, false)
		f.files.AddPNGBytes("first.png", makeTestPNG(t, 80, 60, color.RGBA{R: 60, G: 130, B: 210, A: 255}))
		f.files.AddPNGBytes("second.png", makeTestPNG(t, 80, 60, color.RGBA{R: 210, G: 130, B: 60, A: 255}))
		tt.Frame()

		if err := tt.Focus("Message composer"); err != nil {
			t.Fatalf("focus editor: %v", err)
		}
		tt.Type("still typing")
		tt.Frame()

		if err := tt.Click("Inspect image first.png"); err != nil {
			t.Fatalf("click first.png: %v", err)
		}
		tt.Advance(350 * time.Millisecond)
		tt.Key(0, ui.KeyEscape)
		tt.Advance(40 * time.Millisecond)
		if !tt.Focused("Message composer") {
			t.Fatal("editor did not hold focus mid-exit flight")
		}
		if err := tt.Click("Inspect image second.png"); err != nil {
			t.Fatalf("click second.png during exit flight: %v", err)
		}
		if !f.viewer.IsOpen() {
			t.Fatal("viewer did not reopen during exit flight")
		}
		tt.Advance(350 * time.Millisecond)
		tt.Key(0, ui.KeyEscape)
		tt.Advance(350 * time.Millisecond)
		tt.SettleFrames(3)

		if f.viewer.IsOpen() || !tt.Focused("Message composer") || !f.svc.FocusTakesText() {
			t.Fatalf("after reopen close: open=%v editorFocused=%v takesText=%v",
				f.viewer.IsOpen(), tt.Focused("Message composer"), f.svc.FocusTakesText())
		}
	})

	t.Run("apply_and_switch_while_open_preserve_editor_focus", func(t *testing.T) {
		for _, op := range []string{"apply", "switch", "same_batch_reset"} {
			t.Run(op, func(t *testing.T) {
				f, tt := setupDockImageFocusTest(t, false, true)
				f.files.AddPNGBytes("a.png", makeTestPNG(t, 80, 60, color.RGBA{R: 50, G: 140, B: 200, A: 255}))
				f.files.AddPNGBytes("b.png", makeTestPNG(t, 96, 72, color.RGBA{R: 200, G: 100, B: 50, A: 255}))
				tt.Frame()

				if err := tt.Focus("Message composer"); err != nil {
					t.Fatalf("focus editor: %v", err)
				}
				if err := tt.Click("Inspect image a.png"); err != nil {
					t.Fatalf("click a.png: %v", err)
				}
				tt.SettleFrames(2)
				if !f.viewer.IsOpen() {
					t.Fatal("viewer did not open")
				}

				cur := f.viewer.Current()
				req := f.viewer.Request()
				switch op {
				case "apply":
					cur.Title = "a-hd.png"
					if !f.viewer.Apply(req, cur) {
						t.Fatal("Apply rejected")
					}
				case "switch":
					next := cur
					next.Origin.Item = "b"
					next.Title = "b.png"
					f.viewer.Open(next)
				case "same_batch_reset":
					next := cur
					next.Origin.Item = "b"
					next.Title = "b.png"
					f.svc.Post(func() {
						f.viewer.Dismiss()
						f.viewer.Open(next)
					})
				}
				tt.Frame()
				tt.Key(0, ui.KeyEscape)
				tt.SettleFrames(3)

				if f.viewer.IsOpen() || !tt.Focused("Message composer") || !f.svc.FocusTakesText() {
					t.Fatalf("after %s + Escape: open=%v editorFocused=%v takesText=%v",
						op, f.viewer.IsOpen(), tt.Focused("Message composer"), f.svc.FocusTakesText())
				}
			})
		}
	})

	t.Run("press_guard_blocks_open_after_draft_switch", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		files := dropzone.NewState()
		t.Cleanup(files.Close)
		var viewer imageviewer.State
		t.Cleanup(viewer.Dismiss)

		tt := testkit.NewDeferred(t, func() {
			composer.Composer(state, composer.Options{
				DraftBox: composer.DraftBoxOptions{Slots: 2},
				Attachments: composer.AttachmentOptions{
					Enabled:     prop.True,
					Files:       files,
					ImageViewer: &viewer,
				},
			})
		}, 760, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		files.AddPNGBytes("slot0.png", makeTestPNG(t, 64, 48, color.RGBA{R: 200, G: 80, B: 80, A: 255}))
		tt.Frame()
		rect, ok := tt.Find("Inspect image slot0.png")
		if !ok {
			t.Fatal("missing image chip in slot 0")
		}
		center := rect.Center()
		tt.Press(center, 0)
		if !state.SelectDraftSlot(1) {
			t.Fatal("SelectDraftSlot(1) failed")
		}
		tt.Frame()
		tt.Release(center)
		tt.Frame()
		if viewer.IsOpen() {
			t.Fatal("release after switching draft slots unexpectedly opened imageviewer")
		}
	})

	t.Run("unmount_composer_while_viewer_open", func(t *testing.T) {
		state := composer.NewState()
		t.Cleanup(state.Close)
		files := dropzone.NewState()
		t.Cleanup(files.Close)
		var viewer imageviewer.State
		t.Cleanup(viewer.Dismiss)

		showComposer := ui.NewSignal(true)
		tt := testkit.NewDeferred(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				ui.Show(showComposer.Get, func() {
					composer.Composer(state, composer.Options{
						Attachments: composer.AttachmentOptions{
							Enabled:     prop.True,
							Files:       files,
							ImageViewer: &viewer,
						},
					})
				})
				imageviewer.Viewer(&viewer, imageviewer.Options{})
			})
		}, 760, 480, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		files.AddPNGBytes("mounted.png", makeTestPNG(t, 64, 48, color.RGBA{R: 60, G: 160, B: 200, A: 255}))
		tt.Frame()
		if err := tt.Focus("Message composer"); err != nil {
			t.Fatalf("focus editor: %v", err)
		}
		if err := tt.Click("Inspect image mounted.png"); err != nil {
			t.Fatalf("click chip: %v", err)
		}
		tt.SettleFrames(2)
		if !viewer.IsOpen() {
			t.Fatal("viewer did not open")
		}

		showComposer.Set(false)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.SettleFrames(2)
		if viewer.IsOpen() {
			t.Fatal("viewer stayed open after Escape when composer unmounted")
		}
	})

	t.Run("ime_composition_and_submit_after_viewer_close", func(t *testing.T) {
		f, tt := setupDockImageFocusTest(t, false, true)
		f.files.AddPNGBytes("ime.png", makeTestPNG(t, 80, 60, color.RGBA{R: 90, G: 180, B: 140, A: 255}))
		tt.Frame()

		if err := tt.Focus("Message composer"); err != nil {
			t.Fatalf("focus editor: %v", err)
		}
		tt.Type("draft ")
		tt.Compose("ni", 2)
		tt.Frame()

		if err := tt.Click("Inspect image ime.png"); err != nil {
			t.Fatalf("click image chip during IME: %v", err)
		}
		tt.SettleFrames(2)
		if !f.viewer.IsOpen() {
			t.Fatal("viewer did not open")
		}

		tt.Key(0, ui.KeyEscape)
		tt.Advance(400 * time.Millisecond)
		tt.SettleFrames(2)
		if f.viewer.IsOpen() || !tt.Focused("Message composer") || !f.svc.FocusTakesText() {
			t.Fatalf("focus lost after closing viewer from IME state: open=%v focused=%v takesText=%v",
				f.viewer.IsOpen(), tt.Focused("Message composer"), f.svc.FocusTakesText())
		}

		tt.Compose("hao", 3)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(f.submits) != 0 {
			t.Fatalf("Enter during active IME composition submitted prematurely: %+v", f.submits)
		}
		tt.Type("你好")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(f.submits) != 1 {
			t.Fatalf("Enter after committing IME text did not submit: submits=%+v", f.submits)
		}
	})
}
