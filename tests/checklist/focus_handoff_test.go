package checklist_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	statusui "github.com/mira-lake/mila-ui/ui/status"
)

func TestChecklistActionHeldEnterDoesNotRepeat(t *testing.T) {
	items := ui.NewSignalFunc([]checklist.Item{
		{ID: "a", Title: "Alpha", ActionLabel: "Retry", State: statusui.Failed},
	}, nil)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360)).Children(func() {
			checklist.Checklist(items, checklist.Options{
				OnAction: func(string) { calls++ },
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	h.MustFocus("Retry: Alpha")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	if calls != 1 {
		t.Fatalf("held Enter on Checklist action fired OnAction %d times, want 1", calls)
	}
}

func TestChecklistActionCompletionOrRemovalHandsOffFocus(t *testing.T) {
	for _, mode := range []string{"clear-action-label", "remove-item"} {
		t.Run(mode, func(t *testing.T) {
			items := ui.NewSignalFunc([]checklist.Item{
				{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
				{ID: "b", Title: "Beta", ActionLabel: "Retry", State: statusui.Failed},
			}, nil)
			var calls []string
			var c *ui.Context

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Width(360)).Children(func() {
					checklist.Checklist(items, checklist.Options{
						OnAction: func(id string) {
							calls = append(calls, id)
							if id != "a" {
								return
							}
							if mode == "clear-action-label" {
								items.Set([]checklist.Item{
									{ID: "a", Title: "Alpha", State: statusui.Done},
									{ID: "b", Title: "Beta", ActionLabel: "Retry", State: statusui.Failed},
								})
							} else {
								items.Set([]checklist.Item{
									{ID: "b", Title: "Beta", ActionLabel: "Retry", State: statusui.Failed},
								})
							}
						},
					})
				})
			}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Run: Alpha")
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			h.Frame()

			if !slices.Equal(calls, []string{"a"}) {
				t.Fatalf("calls=%v, want [a] (inherited repeat must not fire Beta)", calls)
			}
			if !ui.Untrack(c.Root().FocusWithin) {
				t.Fatalf("%s dropped window focus completely", mode)
			}
			if mode == "remove-item" {
				if !h.Focused("Retry: Beta") {
					t.Fatalf("remove-item did not hand off focus to sibling action Beta")
				}
			} else {
				// Row stays mounted: focus remains on the row anchor so accidental Enter
				// does not fire a different task, while Tab advances directly to Beta.
				h.Key(0, ui.KeyEnter)
				if !slices.Equal(calls, []string{"a"}) {
					t.Fatalf("Enter on completed row anchor triggered another task: %v", calls)
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Retry: Beta") {
					t.Fatal("Tab from completed row anchor did not advance to sibling action Beta")
				}
			}
		})
	}

	t.Run("last-action-cleared-keeps-tab-order", func(t *testing.T) {
		items := ui.NewSignalFunc([]checklist.Item{
			{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
		}, nil)

		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
				ui.Button("Before")
				checklist.Checklist(items, checklist.Options{
					OnAction: func(string) {
						items.Set([]checklist.Item{
							{ID: "a", Title: "Alpha", State: statusui.Done},
						})
					},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Run: Alpha")
		h.Key(0, ui.KeyEnter)
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) {
			t.Fatal("completing last checklist action dropped focus completely")
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("Tab after completing last checklist action did not reach After")
		}

		// Restore action, complete again, and verify Shift+Tab reaches Before.
		items.Set([]checklist.Item{
			{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
		})
		h.Frame()
		h.MustFocus("Run: Alpha")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		h.Key(ui.Shift, ui.KeyTab)
		if !h.Focused("Before") {
			t.Fatal("Shift+Tab after completing last checklist action did not reach Before")
		}
	})

	t.Run("unfocused-removal-does-not-steal-focus", func(t *testing.T) {
		items := ui.NewSignalFunc([]checklist.Item{
			{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
		}, nil)
		text := ui.NewSignal("notes")
		var editor ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
				editor = ui.TextInputBase(text).Label("Editor").Style(s.Width(240), s.Height(36))
				checklist.Checklist(items, checklist.Options{
					OnAction: func(string) {},
				})
			})
		}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		editor.Focus()
		h.Frame()
		items.Set(nil)
		h.Frame()

		if !editor.Focused() {
			t.Fatal("removing unfocused checklist action stole editor focus")
		}
	})
}

func TestChecklistClearLabelThenRemoveRowOrClearListPreservesFocus(t *testing.T) {
	t.Run("clear-label-then-remove-row", func(t *testing.T) {
		items := ui.NewSignalFunc([]checklist.Item{
			{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
			{ID: "b", Title: "Beta", ActionLabel: "Run", State: statusui.Pending},
			{ID: "d", Title: "Delta", ActionLabel: "Retry", State: statusui.Failed},
		}, nil)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
				ui.Button("Before")
				checklist.Checklist(items, checklist.Options{
					OnAction: func(id string) {
						if id == "b" {
							items.Set([]checklist.Item{
								{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
								{ID: "b", Title: "Beta", State: statusui.Done},
								{ID: "d", Title: "Delta", ActionLabel: "Retry", State: statusui.Failed},
							})
						}
					},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(400, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Run: Beta")
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if !ui.Untrack(c.Root().FocusWithin) {
			t.Fatal("stage 1 (clear label) dropped focus")
		}

		// Stage 2: delete the row whose anchor currently holds focus.
		items.Set([]checklist.Item{
			{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
			{ID: "d", Title: "Delta", ActionLabel: "Retry", State: statusui.Failed},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Retry: Delta") {
			t.Fatalf("stage 2 (remove row) did not hand off from row anchor to Delta: rootFocusWithin=%v delta=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Retry: Delta"))
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("Tab from Delta did not reach After")
		}
		h.Key(ui.Shift, ui.KeyTab)
		h.Key(ui.Shift, ui.KeyTab)
		if !h.Focused("Run: Alpha") {
			t.Fatal("Shift+Tab from Delta did not reach Alpha")
		}
	})

	t.Run("clear-label-then-clear-list", func(t *testing.T) {
		for _, reverse := range []bool{false, true} {
			items := ui.NewSignalFunc([]checklist.Item{
				{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
				{ID: "b", Title: "Beta", ActionLabel: "Run", State: statusui.Pending},
				{ID: "d", Title: "Delta", ActionLabel: "Retry", State: statusui.Failed},
			}, nil)
			var c *ui.Context

			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
					ui.Button("Before")
					checklist.Checklist(items, checklist.Options{
						OnAction: func(id string) {
							if id == "b" {
								items.Set([]checklist.Item{
									{ID: "a", Title: "Alpha", ActionLabel: "Run", State: statusui.Pending},
									{ID: "b", Title: "Beta", State: statusui.Done},
									{ID: "d", Title: "Delta", ActionLabel: "Retry", State: statusui.Failed},
								})
							}
						},
					})
					ui.Button("After")
				})
			}, testkit.WithSize(400, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Run: Beta")
			h.Key(0, ui.KeyEnter)
			h.Frame()

			// Stage 2: clear entire list while Beta's row anchor holds focus.
			items.Set(nil)
			h.Frame()
			if !ui.Untrack(c.Root().FocusWithin) {
				t.Fatalf("reverse=%v: clearing list while row anchor focused dropped window focus", reverse)
			}
			if reverse {
				h.Key(ui.Shift, ui.KeyTab)
				if !h.Focused("Before") {
					t.Fatal("Shift+Tab after clearing list did not reach Before")
				}
			} else {
				h.Key(0, ui.KeyTab)
				if !h.Focused("After") {
					t.Fatal("Tab after clearing list did not reach After")
				}
			}
		}
	})
}
