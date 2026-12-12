package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestNumberInputPostedBlur(t *testing.T) {
	for _, action := range []string{"commit", "rebind", "read only", "new value"} {
		t.Run(action, func(t *testing.T) {
			value := ui.NewSignal("5")
			h := newNumberHost(t, value, input.NumberOptions{Max: "10", ClampOnBlur: true})
			h.draft(t, "17")
			// A programmatic focus change has neither a Tab nor an outside
			// press. The disabled probe posts the commit during paint.
			h.view.MustFocus("Done")
			h.want(t, "5")
			switch action {
			case "rebind":
				h.owner.Set(ui.NewSignal("5"))
			case "read only":
				h.readOnly.Set(true)
				h.readOnly.Set(false)
			case "new value":
				value.Set("8")
			}
			h.view.Frame()
			h.view.Frame()
			switch action {
			case "commit":
				h.want(t, "10", "10")
			case "new value":
				h.want(t, "8")
			default:
				h.want(t, "5")
				if value.Peek() != "5" {
					t.Fatalf("retired draft changed original value to %q", value.Peek())
				}
			}
			if !h.view.Focused("Done") {
				t.Fatal("blur took focus back from Done")
			}
		})
	}
}

func TestNumberInputPostedBlurAfterRemount(t *testing.T) {
	value := ui.NewSignal("5")
	show := ui.NewSignal(true)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Show(show, func() {
				input.NumberInput(value, input.NumberOptions{
					Label: "Quantity", ReduceMotion: true,
					OnChange: func(string) { changes++ },
				})
			})
			ui.Button("Done")
		})
	}, testkit.WithSize(320, 140))
	h.MustClick("Quantity")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("17")
	if draft := h.MustAccessByRole(ui.RoleTextField, "Quantity"); draft.Value != "17" || !draft.Focused {
		t.Fatalf("expected focused draft before blur, got %+v", draft)
	}
	h.MustFocus("Done")
	show.Set(false)
	show.Set(true)
	h.Frame()
	field := h.MustAccessByRole(ui.RoleTextField, "Quantity")
	if field.Value != "5" || value.Peek() != "5" || changes != 0 || !h.Focused("Done") {
		t.Fatalf("remount with pending blur: field=%q value=%q changes=%d focused=%t", field.Value, value.Peek(), changes, h.Focused("Done"))
	}
}

func TestNumberInputRejectedCommit(t *testing.T) {
	for _, end := range []string{"enter", "tab", "outside press", "posted blur"} {
		t.Run(end, func(t *testing.T) {
			value := ui.NewSignal("5")
			h := newNumberHost(t, value, input.NumberOptions{
				Min: "0", Max: "8",
				OnChange: func(v string) {
					if v == "8" {
						value.Set("5")
					}
				},
			})
			h.draft(t, "8")
			wantFocus := "Done"
			switch end {
			case "enter":
				h.view.Key(0, ui.KeyEnter)
				wantFocus = "Quantity"
			case "tab":
				h.view.Key(0, ui.KeyTab)
				wantFocus = "Decrease"
			case "outside press":
				h.view.MustClick("Done")
			case "posted blur":
				h.view.MustFocus("Done")
				h.view.Frame()
			}
			h.want(t, "5", "8")
			h.view.Frame()
			field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity")
			if field.Value != "5" || field.Now != 5 || field.Invalid {
				t.Errorf("after rejection: value=%q now=%v invalid=%v, want valid 5", field.Value, field.Now, field.Invalid)
			}
			if !h.view.HasExactText("5") {
				t.Errorf("after rejection: displayed %q, want 5", h.view.Texts())
			}
			if !h.view.Focused(wantFocus) {
				t.Errorf("after rejection: expected focus on %q", wantFocus)
			}
			if h.view.MustAccessByRole(ui.RoleButton, "Increase").Disabled {
				t.Error("Increase stayed disabled after the host rejected the maximum")
			}
			h.view.MustClick("Increase")
			h.view.Frame()
			h.want(t, "6", "8", "6")
			if !h.view.HasExactText("6") {
				t.Errorf("accepted next step displayed %q, want 6", h.view.Texts())
			}
		})
	}
}

func TestNumberInputRejectedStep(t *testing.T) {
	for _, step := range []string{"button", "display key", "editor key", "scrub"} {
		t.Run(step, func(t *testing.T) {
			value := ui.NewSignal("5")
			h := newNumberHost(t, value, input.NumberOptions{
				Min: "5", Max: "6", Scrub: true,
				OnChange: func(string) { value.Set("5") },
			})
			switch step {
			case "button":
				h.view.MustClick("Increase")
			case "display key":
				h.view.Key(0, ui.KeyTab)
				h.view.Key(0, ui.KeyUp)
			case "editor key":
				h.draft(t, "5")
				h.view.Key(0, ui.KeyUp)
			case "scrub":
				pt := h.point(t, ui.RoleTextField, "Quantity")
				h.view.Press(pt, 0)
				pt.X += 8
				h.view.MoveTo(pt)
				if !h.view.HasExactText("5") {
					t.Errorf("rejected scrub displayed %q, want 5", h.view.Texts())
				}
				pt.X += 8
				h.view.MoveTo(pt)
				h.view.Release(pt)
			}
			h.want(t, "5", "6")
			field := h.view.MustAccessByRole(ui.RoleTextField, "Quantity")
			if field.Value != "5" || field.Now != 5 || !h.view.HasExactText("5") {
				t.Fatalf("after rejection: value=%q now=%v texts=%q, want 5", field.Value, field.Now, h.view.Texts())
			}
			if !h.view.MustAccessByRole(ui.RoleButton, "Decrease").Disabled || h.view.MustAccessByRole(ui.RoleButton, "Increase").Disabled {
				t.Error("expected only Decrease to be disabled at the accepted minimum")
			}
		})
	}
}

func TestNumberInputRejectedDraftDuringReplacement(t *testing.T) {
	for _, replacement := range []string{"rebind", "remount"} {
		t.Run(replacement, func(t *testing.T) {
			first, second := ui.NewSignal("5"), ui.NewSignal("7")
			owner := ui.NewSignal(first)
			show := ui.NewSignal(true)
			var changes []string
			mounts, cleanups := 0, 0
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					mounts++
					ui.OnCleanup(func() { cleanups++ })
					input.NumberInput(nil, input.NumberOptions{
						Label: "Quantity", ReduceMotion: true, ValueFunc: owner.Get,
						OnChange: func(v string) {
							changes = append(changes, v)
							if v != "8" {
								return
							}
							first.Set("5")
							if replacement == "remount" {
								show.Set(false)
							}
							owner.Set(second)
							ui.Flush()
							if replacement == "remount" {
								show.Set(true)
								ui.Flush()
							}
						},
					})
				})
			}, testkit.WithSize(320, 140))
			h.MustClick("Quantity")
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("8")
			// Up offers the draft to the host before attempting its step.
			h.Key(0, ui.KeyUp)
			h.Frame()
			wantMounts := 1
			if replacement == "remount" {
				wantMounts = 2
			}
			if mounts != wantMounts || cleanups != wantMounts-1 {
				t.Fatalf("mounts=%d cleanups=%d, want %d and %d", mounts, cleanups, wantMounts, wantMounts-1)
			}
			field := h.MustAccessByRole(ui.RoleTextField, "Quantity")
			if first.Peek() != "5" || second.Peek() != "7" || field.Value != "7" || !h.HasExactText("7") || len(changes) != 1 || changes[0] != "8" {
				t.Fatalf("after replacement: first=%q second=%q field=%q changes=%q, want 5, 7, 7 and one draft 8", first.Peek(), second.Peek(), field.Value, changes)
			}
		})
	}
}
