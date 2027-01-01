package composer_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerOverviewEscape(t *testing.T) {
	const trigger = "Manage queue and batch merge"
	for _, mode := range []composer.EscapeStopMode{composer.EscapeStopSingle, composer.EscapeStopDouble} {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.EnqueueBlock("next", nil, nil)
		stops := 0
		h := testkit.NewDeferred(t, func() {
			composer.Composer(st, composer.Options{
				Status:        statusVal(composer.StatusStreaming),
				EscapeStop:    mode,
				OnStop:        func() { stops++ },
				Orchestration: composer.OrchestrationOptions{Enabled: true},
			})
		}, 720, 520, testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		click(t, h, "Message composer")
		click(t, h, trigger)
		if !h.HasText("Merge selected") {
			t.Fatal("overview not open")
		}
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if stops != 0 || st.EscapeStopArmed(h.Now()) || !h.Focused(trigger) || h.HasText("Merge selected") {
			t.Errorf("mode %v stops %d armed %v trigger focused %v open %v", mode, stops, st.EscapeStopArmed(h.Now()), h.Focused(trigger), h.HasText("Merge selected"))
		}
	}
}

func TestComposerPausedQueue(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.EnqueueBlock("next", nil, nil)
	paused := ui.NewSignal(true)
	h := testkit.NewDeferred(t, func() {
		composer.Composer(st, composer.Options{
			SubmitShortcut:     composer.SubmitEnter,
			SendModeVisibility: composer.SendModeHidden,
			OnSubmit:           func(composer.SubmitEvent) {},
			Orchestration:      composer.OrchestrationOptions{Enabled: true, Paused: paused.Get},
		})
	}, 720, 520, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	click(t, h, "Message composer")
	h.Type("more")
	for locale, label := range map[string]string{"en": "Queue (paused)", "zh-Hans": "排队（已暂停）"} {
		h.SetLocale(locale)
		h.Frame()
		count := 0
		for _, text := range h.Texts() {
			if text == label {
				count++
			}
		}
		if b, ok := h.AccessByRole(ui.RoleButton, label); !ok || count != 2 || !strings.Contains(b.Description, label) || !strings.Contains(b.Description, "Enter") {
			t.Errorf("missing %s button or hint in %v", label, h.Texts())
		}
	}
	paused.Set(false)
	h.SetLocale("en")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Send"); !ok {
		t.Error("idle state did not restore Send")
	}
}

func TestComposerWithdrawFromOutside(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.EnqueueBlock("draft", nil, nil)
	h := testkit.NewDeferred(t, func() {
		ui.Column().Children(func() {
			button.Button("Outside", button.Options{})
			composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	}, 720, 520, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Outside")
	h.MoveTo(h.MustFind("#1 draft").Center())
	click(t, h, "Withdraw to edit")
	h.Type("!")
	if st.Text != "draft!" || !h.Focused("Message composer") {
		t.Fatalf("after withdraw text %q focused %v", st.Text, h.Focused("Message composer"))
	}
	h.Key(0, ui.KeyEscape)
	if st.HasActiveCheckout() {
		t.Error("Escape did not cancel checkout")
	}
}

func TestComposerOverviewScroll(t *testing.T) {
	_, h := setupOrchestration(t, 760, 520, func(f *orchFixture) {
		for range 15 {
			f.state.EnqueueBlock("next", nil, nil)
		}
	})
	click(t, h, "Manage queue and batch merge")
	footer := h.MustAccessByRole(ui.RoleButton, "Merge selected")
	if footer.Offscreen || footer.Bounds.H != footer.UnclippedBounds.H {
		t.Errorf("footer clipped %v", footer.Bounds)
	}
	h.Scroll(h.MustAccessByRole(ui.RoleCheckBox, "#1 next").Bounds.Center(), 0, 160)
	h.Advance(200 * time.Millisecond)
	for _, want := range []bool{true, false} {
		before := h.MustAccessByRole(ui.RoleCheckBox, "#7 next")
		if before.Offscreen {
			t.Fatal("scroll did not reveal row")
		}
		h.ClickAt(before.Bounds.Center())
		h.Frame()
		after := h.MustAccessByRole(ui.RoleCheckBox, "#7 next")
		if after.Checked != want || after.Bounds != before.Bounds || h.MustAccessByRole(ui.RoleButton, "Merge selected").Bounds != footer.Bounds {
			t.Fatalf("row %v -> %v checked %t", before.Bounds, after.Bounds, after.Checked)
		}
	}

	h.Key(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	if !h.Focused("Manage queue and batch merge") || h.HasText("Merge selected") {
		t.Error("lost Escape return focus after changing selection")
	}
}

func TestComposerPausedHintLayout(t *testing.T) {
	for _, width := range []int{390, 420, 720} {
		st := composer.NewState()
		t.Cleanup(st.Close)
		st.EnqueueBlock("next", nil, nil)
		paused := ui.NewSignal(true)
		var card ui.Element
		h := testkit.NewDeferred(t, func() {
			card = composer.Composer(st, composer.Options{
				SubmitShortcut: composer.SubmitEnter, SendModeVisibility: composer.SendModeHidden,
				OnSubmit:      func(composer.SubmitEvent) {},
				Orchestration: composer.OrchestrationOptions{Enabled: true, Paused: paused.Get},
			})
		}, float32(width), 520, testkit.WithReduceMotion(true))
		st.ReplaceDraft(strings.Repeat("notes ", 13))
		for locale, label := range map[string]string{"en": "Queue (paused)", "zh-Hans": "排队（已暂停）"} {
			h.SetLocale(locale)
			h.SettleFrames(3)
			box, bounds := h.MustFind(label), card.Bounds()
			if box.Empty() || box.X <= bounds.X || box.X+box.W >= bounds.X+bounds.W {
				t.Errorf("%s at %d hint %v outside %v", locale, width, box, bounds)
			}
		}
		h.SetLocale("en")
		h.SettleFrames(3)
		before := h.MustFind("Message composer")
		paused.Set(false)
		h.SettleFrames(3)
		if after := h.MustFind("Message composer"); after.H != before.H {
			t.Errorf("width %d changed editor height %g to %g", width, before.H, after.H)
		}
	}
}

func TestComposerOverviewKeyboard(t *testing.T) {
	_, h := setupOrchestration(t, 760, 520, func(f *orchFixture) {
		f.state.EnqueueBlock("item", nil, nil)
		f.state.EnqueueBlock("more", nil, nil)
	})
	const trigger = "Manage queue and batch merge"
	click(t, h, trigger)
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("#1 item") {
		t.Fatal("Tab did not reach first item")
	}
	h.Key(0, ui.KeySpace)
	h.Frame()
	if !h.Focused("#1 item") || !h.MustAccessByRole(ui.RoleCheckBox, "#1 item").Checked || !h.HasText("1 selected") {
		t.Errorf("selection lost focus or count, focused %t, %v", h.Focused("#1 item"), h.Texts())
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	if !h.Focused(trigger) || h.HasText("Merge selected") {
		t.Error("Escape did not restore trigger focus")
	}
}

func TestComposerOverviewRemoveScrolled(t *testing.T) {
	f, h := setupOrchestration(t, 760, 520, func(f *orchFixture) {
		for range 15 {
			f.state.EnqueueBlock("next", nil, nil)
		}
	})
	click(t, h, "Manage queue and batch merge")
	h.Scroll(h.MustAccessByRole(ui.RoleCheckBox, "#1 next").Bounds.Center(), 0, 160)
	h.Advance(200 * time.Millisecond)
	click(t, h, "Remove #7 next")
	if n := f.state.OrchestrationTurnCount(); n != 14 {
		t.Errorf("after removal %d turns", n)
	}
}

func TestComposerOverviewReopen(t *testing.T) {
	const trigger = "Manage queue and batch merge"
	populate := func(f *orchFixture) {
		for range 15 {
			f.state.EnqueueBlock("next", nil, nil)
		}
	}
	for _, action := range []string{"escape", "clear", "remount"} {
		t.Run(action, func(t *testing.T) {
			f, h := setupOrchestration(t, 760, 520, populate)
			click(t, h, trigger)
			first := func() ui.Rect { return h.MustAccessByRole(ui.RoleCheckBox, "#1 next").Bounds }
			initial := first()
			h.Scroll(initial.Center(), 0, 160)
			h.Advance(200 * time.Millisecond)
			if first() == initial {
				t.Fatal("no scroll")
			}
			switch action {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "clear":
				f.state.ClearOrchestration()
				h.Frame()
				populate(f)
			case "remount":
				original := f.state
				f.state = composer.NewState()
				t.Cleanup(f.state.Close)
				f.update()
				h.Frame()
				f.state = original
				f.update()
			}
			h.Advance(250 * time.Millisecond)
			click(t, h, trigger)
			if first() != initial {
				t.Errorf("reopened at %v, want %v", first(), initial)
			}
		})
	}
}

func TestComposerWithdrawRefused(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	files := dropzone.NewState()
	st.EnqueueBlock("draft", nil, nil)
	h := testkit.NewDeferred(t, func() {
		ui.Column().Children(func() {
			button.Button("Outside", button.Options{})
			composer.Composer(st, composer.Options{
				Attachments:   composer.AttachmentOptions{Enabled: prop.True, Files: files},
				Orchestration: composer.OrchestrationOptions{Enabled: true},
			})
		})
	}, 720, 520, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	files.Close()
	h.MustFocus("Outside")
	h.MoveTo(h.MustFind("#1 draft").Center())
	click(t, h, "Withdraw to edit")
	if st.HasActiveCheckout() || !h.Focused("Outside") {
		t.Errorf("checkout %t, outside focused %t", st.HasActiveCheckout(), h.Focused("Outside"))
	}
}
