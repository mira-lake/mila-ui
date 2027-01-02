package diffviewer_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDiffStatsKeepFocusToolbarEscapePreservesEditorFocus(t *testing.T) {
	text := ui.NewSignal("draft")
	var trigger, editor ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Row().KeepFocus().Children(func() {
				trigger = diffviewer.DiffStats(
					diffviewer.DiffCounts{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete},
					diffviewer.DiffStatsOptions{Label: prop.Str("Diff stats"), Variant: diffviewer.StatsCompact},
				)
			})
			editor = ui.TextInput(text).Label("Editor").Style(s.Width(240), s.Height(32))
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	editor.Focus()
	h.Frame()
	if !editor.Focused() {
		t.Fatal("editor did not receive initial focus")
	}

	h.ClickAt(trigger.Bounds().Center())
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok {
		t.Fatal("detail popover did not open")
	}

	h.MustFocus("Copy exact counts")
	h.Key(0, ui.KeyEscape)
	h.Advance(100 * time.Millisecond)

	if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
		t.Fatal("detail popover stayed open after Escape")
	}
	if !editor.Focused() || trigger.Focused() {
		t.Fatalf("DiffStats Escape stole focus from KeepFocus editor: editorFocused=%t triggerFocused=%t",
			editor.Focused(), trigger.Focused())
	}
}

func TestDiffStatsEscapeRestoresTriggerWhenFocusedOrUnfocused(t *testing.T) {
	for _, tc := range []struct {
		name         string
		keepFocus    bool
		focusCopyBtn bool
	}{
		{name: "normal", keepFocus: false, focusCopyBtn: true},
		{name: "unfocused-keep-focus-from-copy", keepFocus: true, focusCopyBtn: true},
		{name: "unfocused-keep-focus-direct-escape", keepFocus: true, focusCopyBtn: false},
	} {
		for _, reduce := range []bool{false, true} {
			motionName := "motion"
			if reduce {
				motionName = "reduced"
			}
			t.Run(tc.name+"/"+motionName, func(t *testing.T) {
				var trigger ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						row := ui.Row()
						if tc.keepFocus {
							row.KeepFocus()
						}
						row.Children(func() {
							trigger = diffviewer.DiffStats(
								diffviewer.DiffCounts{Added: 8, Deleted: 2, Status: diffviewer.StatsComplete},
								diffviewer.DiffStatsOptions{Label: prop.Str("Diff stats"), Variant: diffviewer.StatsCompact},
							)
						})
					})
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(reduce))
				h.SetLocale("en")

				h.ClickAt(trigger.Bounds().Center())
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok {
					t.Fatal("detail popover did not open")
				}

				if tc.focusCopyBtn {
					h.MustFocus("Copy exact counts")
				}
				h.Key(0, ui.KeyEscape)
				h.Advance(100 * time.Millisecond)

				if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
					t.Fatal("detail popover stayed open after Escape")
				}
				if !trigger.Focused() {
					t.Fatalf("Escape did not restore trigger focus (%s/%s)", tc.name, motionName)
				}
			})
		}
	}
}

func TestDiffStatsPendingDisablesFocusedCopyWithoutDroppingFocus(t *testing.T) {
	counts := ui.NewSignal(diffviewer.DiffCounts{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete})
	var ctx *ui.Context
	var trigger ui.Element

	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Padding(16)).Children(func() {
			trigger = diffviewer.DiffStats(counts.Get, diffviewer.DiffStatsOptions{
				Label:   prop.Str("Diff stats"),
				Variant: diffviewer.StatsCompact,
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.ClickAt(trigger.Bounds().Center())
	h.Frame()
	h.MustFocus("Copy exact counts")

	counts.Set(diffviewer.DiffCounts{Status: diffviewer.StatsPending})
	h.Frame()

	copyBtn, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts")
	if !ok || !copyBtn.Disabled {
		t.Fatalf("copy button did not disable on StatsPending: ok=%t btn=%+v", ok, copyBtn)
	}
	if !ctx.FocusInOverlay() && !ctx.Root().FocusWithin() {
		t.Fatal("switching to StatsPending while copy button held focus dropped window focus to nil")
	}

	h.Key(0, ui.KeyEscape)
	h.Advance(100 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
		t.Fatal("Escape did not close detail popover after StatsPending handoff")
	}
	if !trigger.Focused() {
		t.Fatal("Escape after StatsPending handoff did not restore trigger focus")
	}
}

func TestDiffStatsEscapeRepeatGuardAndDisabledPassthrough(t *testing.T) {
	t.Run("repeat-guarded-inside-dialog", func(t *testing.T) {
		outer := ui.NewSignal(true)
		var trigger ui.Element
		h := testkit.New(t, func() {
			ui.Dialog(outer, func(ui.Element) {
				trigger = diffviewer.DiffStats(
					diffviewer.DiffCounts{Added: 4, Deleted: 1, Status: diffviewer.StatsComplete},
					diffviewer.DiffStatsOptions{Label: prop.Str("Diff stats"), Variant: diffviewer.StatsCompact},
				)
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		trigger.Focus()
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok {
			t.Fatal("detail popover did not open")
		}

		h.KeyPress(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		h.Advance(100 * time.Millisecond)

		if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
			t.Fatal("first Escape did not dismiss detail popover")
		}
		if !outer.Peek() {
			t.Fatal("held Escape repeat closed parent dialog")
		}

		h.Key(0, ui.KeyEscape)
		if outer.Peek() {
			t.Fatal("fresh Escape did not reach parent dialog")
		}
	})

	for _, focusCopy := range []bool{false, true} {
		for _, reduce := range []bool{false, true} {
			mode := "direct-escape"
			if focusCopy {
				mode = "from-copy-button"
			}
			motionName := "motion"
			if reduce {
				motionName = "reduced"
			}
			t.Run("keep-focus-sibling-repeat-guarded/"+mode+"/"+motionName, func(t *testing.T) {
				outer := ui.NewSignal(true)
				var sibling, trigger ui.Element
				h := testkit.New(t, func() {
					ui.Dialog(outer, func(ui.Element) {
						ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
							sibling = ui.Button("Sibling")
							ui.Row().KeepFocus().Children(func() {
								trigger = diffviewer.DiffStats(
									diffviewer.DiffCounts{Added: 4, Deleted: 1, Status: diffviewer.StatsComplete},
									diffviewer.DiffStatsOptions{Label: prop.Str("Diff stats"), Variant: diffviewer.StatsCompact},
								)
							})
						})
					})
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(reduce))
				h.SetLocale("en")

				sibling.Focus()
				h.Frame()
				if !sibling.Focused() {
					t.Fatal("sibling button did not receive initial focus")
				}

				h.ClickAt(trigger.Bounds().Center())
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok {
					t.Fatal("detail popover did not open")
				}
				if focusCopy {
					h.MustFocus("Copy exact counts")
				}

				h.KeyPress(0, ui.KeyEscape)
				if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
					t.Fatal("first Escape did not dismiss detail popover")
				}
				if !outer.Peek() {
					t.Fatal("first Escape closed parent dialog")
				}

				h.KeyRepeat(0, ui.KeyEscape)
				if !outer.Peek() {
					t.Fatal("held Escape repeat closed parent dialog when focus returned to sibling")
				}
				h.KeyRelease(0, ui.KeyEscape)
				h.Advance(100 * time.Millisecond)

				if !outer.Peek() || !sibling.Focused() {
					t.Fatalf("post-release state wrong: outer=%t siblingFocused=%t", outer.Peek(), sibling.Focused())
				}

				h.Key(0, ui.KeyEscape)
				if outer.Peek() {
					t.Fatal("fresh Escape after release did not reach parent dialog")
				}
			})
		}
	}

	t.Run("disabled-passthrough-inside-dialog", func(t *testing.T) {
		outer := ui.NewSignal(true)
		disabled := ui.NewSignal(false)
		var trigger ui.Element
		h := testkit.New(t, func() {
			ui.Dialog(outer, func(ui.Element) {
				trigger = diffviewer.DiffStats(
					diffviewer.DiffCounts{Added: 4, Deleted: 1, Status: diffviewer.StatsComplete},
					diffviewer.DiffStatsOptions{Label: prop.Str("Diff stats"), Variant: diffviewer.StatsCompact},
				).Disabled(disabled)
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.ClickAt(trigger.Bounds().Center())
		h.Frame()
		h.MustFocus("Copy exact counts")

		disabled.Set(true)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
			t.Fatal("disabling DiffStats did not close detail popover")
		}

		h.Key(0, ui.KeyEscape)
		if outer.Peek() {
			t.Fatal("disabled DiffStats swallowed fresh Escape instead of letting parent dialog close")
		}
	})
}
