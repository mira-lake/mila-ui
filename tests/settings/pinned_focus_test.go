package settings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPinnedStageRefocusYieldsToHostAndOverlay(t *testing.T) {
	newStage := func(t *testing.T, onPinChange func(bool), setup func(pinned *ui.Signal[bool], dest *ui.Element, dialog *ui.Signal[bool], dialogBtn *ui.Element)) (*testkit.Harness, *ui.Signal[bool], *ui.Element, *ui.Signal[bool], *ui.Element) {
		t.Helper()
		pinned := ui.NewSignal(true)
		dialogOpen := ui.NewSignal(false)
		var dest, dialogBtn ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				dest = ui.Button("Destination")
				settings.PinnedStage(pinned, settings.PinnedStageOptions{
					Title:          prop.Str("Preview"),
					ViewportHeight: 380,
					OnPinChange:    onPinChange,
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(64)).Children(func() {
						ui.Text("Compact preview").Style(s.FontSize(12))
					})
				}, func() {
					for range 14 {
						ui.Box().Style(s.Width(s.Fill), s.Height(40)).Children(func() {
							ui.Text("Row").Style(s.FontSize(12))
						})
					}
				})
				ui.DialogBase(dialogOpen, func(_, _ ui.Element) {
					dialogBtn = ui.Button("Dialog action")
				})
			})
			if setup != nil {
				setup(pinned, &dest, dialogOpen, &dialogBtn)
			}
		}, testkit.WithSize(600, 460), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		h.MustFocus("Unpin preview")
		h.SettleFrames(1)
		if !h.Focused("Unpin preview") {
			t.Fatal("failed to focus Unpin preview")
		}
		return h, pinned, &dest, dialogOpen, &dialogBtn
	}

	t.Run("programmatic_unpin_then_focus_destination", func(t *testing.T) {
		h, pinned, dest, _, _ := newStage(t, nil, nil)
		pinned.Set(false)
		dest.Focus()
		h.SettleFrames(3)
		if !h.Focused("Destination") || h.Focused("Pin preview to top") {
			t.Fatalf("pinned stage stole focus: dest=%t pin=%t", h.Focused("Destination"), h.Focused("Pin preview to top"))
		}
	})

	t.Run("on_pin_change_flush_then_focus_destination", func(t *testing.T) {
		var destPtr *ui.Element
		h, _, dest, _, _ := newStage(t, func(bool) {
			ui.Flush()
			destPtr.Focus()
		}, nil)
		destPtr = dest
		h.MustClickRole(ui.RoleButton, "Unpin preview")
		h.SettleFrames(3)
		if !h.Focused("Destination") || h.Focused("Pin preview to top") {
			t.Fatalf("pinned stage stole focus after OnPinChange flush: dest=%t pin=%t", h.Focused("Destination"), h.Focused("Pin preview to top"))
		}
	})

	t.Run("derived_memo_watch_focus_destination", func(t *testing.T) {
		h, _, _, _, _ := newStage(t, nil, func(pinned *ui.Signal[bool], dest *ui.Element, _ *ui.Signal[bool], _ *ui.Element) {
			stage := ui.NewMemo(func() bool { return pinned.Get() })
			unpinned := ui.NewMemo(func() bool { return !stage.Get() })
			ui.Watch(unpinned.Get, func(now, prev bool) {
				if now && !prev && dest.Valid() {
					dest.Focus()
				}
			})
		})
		h.MustClickRole(ui.RoleButton, "Unpin preview")
		h.SettleFrames(3)
		if !h.Focused("Destination") || h.Focused("Pin preview to top") {
			t.Fatalf("pinned stage stole focus from derived memo watch: dest=%t pin=%t", h.Focused("Destination"), h.Focused("Pin preview to top"))
		}
	})

	t.Run("open_overlay_keeps_focus", func(t *testing.T) {
		h, pinned, _, dialogOpen, dialogBtn := newStage(t, nil, nil)
		pinned.Set(false)
		dialogOpen.Set(true)
		ui.Flush()
		dialogBtn.Focus()
		h.SettleFrames(3)
		if !h.Focused("Dialog action") || h.Focused("Pin preview to top") {
			t.Fatalf("pinned stage stole focus from overlay: dialog=%t pin=%t", h.Focused("Dialog action"), h.Focused("Pin preview to top"))
		}
	})

	t.Run("regular_click_toggle_preserves_focus", func(t *testing.T) {
		h, pinned, _, _, _ := newStage(t, nil, nil)
		h.MustClickRole(ui.RoleButton, "Unpin preview")
		h.SettleFrames(3)
		if pinned.Peek() {
			t.Fatal("expected unpinned state after clicking Unpin preview")
		}
		if !h.Focused("Pin preview to top") {
			t.Fatal("regular unpin click lost focus on pin toggle")
		}

		h.MustClickRole(ui.RoleButton, "Pin preview to top")
		h.SettleFrames(3)
		if !pinned.Peek() {
			t.Fatal("expected pinned state after clicking Pin preview to top")
		}
		if !h.Focused("Unpin preview") {
			t.Fatal("regular pin click lost focus on unpin toggle")
		}
	})
}
