package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
)

func TestEscapeFromToolPanelPadding(t *testing.T) {
	const old, updated = "original text\n", "updated text\n"
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(updated), Editable: true}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.Options{Controls: true, Height: 240})
	}, 700, 420)
	tt.SetLocale("en")
	tools := []struct {
		name string
		key  ui.Key
	}{
		{"Find in code", ui.KeyF},
		{"Go to line", ui.KeyG},
	}
	for _, name := range []string{"Old text", "New text"} {
		focusNativeCode(t, tt, name)
		for _, tool := range tools {
			tt.Key(ui.Ctrl, tool.key)
			panel, ok := tt.AccessByRole(ui.RoleToolbar, tool.name)
			if !ok {
				t.Fatalf("missing %q panel on %s", tool.name, name)
			}
			side, _ := tt.AccessByRole(ui.RoleTextField, name)
			tt.ClickAt(side.Bounds.X+80, panel.Bounds.Y+panel.Bounds.H+10)
			tt.Key(ui.Ctrl, ui.KeyHome)
			start := d.Cursor()
			tt.Key(0, ui.KeyEnd)
			side, _ = tt.AccessByRole(ui.RoleTextField, name)
			if !side.Focused || d.Cursor() == start {
				t.Fatalf("End outside %s did not navigate %s", tool.name, name)
			}
			tt.Key(0, ui.KeyHome)
			before := d.Cursor()
			tt.ClickAt(panel.Bounds.X+3, panel.Bounds.Y+panel.Bounds.H/2)
			tt.Key(0, ui.KeyEnd)
			tt.Type("marker")
			if d.Cursor() != before || d.Old.String() != old || d.New.String() != updated {
				t.Fatalf("%s padding on %s changed the cursor or a buffer", tool.name, name)
			}
			tt.Key(0, ui.KeyEscape)
			side, _ = tt.AccessByRole(ui.RoleTextField, name)
			if _, open := tt.AccessByRole(ui.RoleToolbar, tool.name); open || !side.Focused {
				t.Fatalf("Escape from %s padding: open=%t, %s focused=%t", tool.name, open, name, side.Focused)
			}
		}
	}
}

func TestStatisticsEnterOwnsActivationInsideNativeList(t *testing.T) {
	selected, submitted := 0, 0
	state := ui.ListState{Selected: &selected}
	focus := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.List(c, &state, 1, func(int) {
			action := diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
				Added: 12, Deleted: 3, Status: diffviewer.StatsComplete,
				Variant: diffviewer.StatsCompact, Label: "File statistics",
			})
			if focus {
				action.Focus()
				focus = false
			}
		}).Height(80).OnSubmit(func() { submitted++ })
	}, 320, 120)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok || submitted != 0 {
		t.Fatalf("Enter escaped the statistics action: parent submissions=%d", submitted)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != "+12 −3" || submitted != 0 {
		t.Fatal("popup copying inherited the containing list's Enter action")
	}
	tt.Key(0, ui.KeyEscape)
	trigger, _ := tt.AccessByRole(ui.RoleButton, "File statistics")
	if !trigger.Focused {
		t.Fatal("keyboard dismissal did not return to the statistics trigger")
	}
}

func TestDefaultToolPanelsFollowTheirAnchor(t *testing.T) {
	for _, tool := range []struct {
		name, field, query string
		key                ui.Key
	}{
		{"Find in code", "Find text", "old", ui.KeyF},
		{"Go to line", "Go to line", "2", ui.KeyG},
	} {
		t.Run(tool.name, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("old\nend"), New: editor.NewBuffer("new\nend")}
			var scroll ui.ScrollState
			var disabled, restoreBeforePaint bool
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Scroll(c).Fill().Scrollbars(false).TrackScroll(&scroll).Children(func() {
					parent := ui.Column(c).FillWidth().Shrink(0).Children(func() {
						diffviewer.DiffViewer(c, &d, diffviewer.Options{Controls: true, Height: 200})
					}).Disabled(disabled)
					if restoreBeforePaint {
						ui.Box(c).SetChanged().OnChange(func() {
							parent.Disabled(false)
							disabled, restoreBeforePaint = false, false
						})
					}
					ui.Box(c).Height(640).Shrink(0)
				})
			}, 600, 350)
			tt.SetLocale("en")
			focusNativeCode(t, tt, "Old text")
			tt.Key(ui.Ctrl, tool.key)
			field, ok := tt.AccessByRole(ui.RoleTextField, tool.field)
			if !ok || !field.Focused {
				t.Fatalf("missing focused %s field", tool.name)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type(tool.query)
			for _, cause := range []string{"scroll", "late disable"} {
				if cause == "scroll" {
					scroll.Y = scroll.MaxY
				} else {
					closeButton, ok := tt.AccessByRole(ui.RoleButton, "Close find")
					if !ok {
						t.Fatal("missing panel close button")
					}
					x, y := closeButton.Bounds.X+closeButton.Bounds.W/2, closeButton.Bounds.Y+closeButton.Bounds.H/2
					tt.Press(x, y)
					disabled = true
					tt.Release(x, y)
				}
				for range 3 {
					tt.Frame()
					if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
						t.Fatalf("%s left the tool field mounted", cause)
					}
				}
				scroll.Y, disabled = 0, false
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || field.Value != tool.query {
					t.Fatalf("return after %s lost query %q: %+v", cause, tool.query, field)
				}
			}
			if tool.key == ui.KeyF {
				option, ok := tt.Access("Match case")
				if !ok {
					t.Fatal("missing search option")
				}
				x, y := option.Bounds.X+option.Bounds.W/2, option.Bounds.Y+option.Bounds.H/2
				tt.Press(x, y)
				disabled, restoreBeforePaint = true, true
				tt.Release(x, y)
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || field.Value != tool.query {
					t.Fatal("transient disable lost the active query")
				}
				if current, ok := tt.Access("Match case"); !ok || current.Checked != option.Checked {
					t.Fatal("release on a disabled document changed a search option")
				}
			}
			if err := tt.Click(tool.name); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
				t.Fatal("toolbar did not close the restored native panel")
			}
		})
	}
}

func TestDefaultDiffPanelComposition(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\nend"), New: editor.NewBuffer("new\nend")}
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.Options{Controls: true, Actions: func(*ui.Context) {
			// The host can restore the default renderers before the editors build.
			d.RenderFindBar, d.RenderGoToLine = nil, nil
		}})
	}, 600, 480)
	tt.SetLocale("en")
	for _, tool := range []struct{ trigger, field string }{
		{"Find in code", "Find text"}, {"Go to line", "Go to line"},
	} {
		if err := tt.Click(tool.trigger); err != nil {
			t.Fatal(err)
		}
		tt.Compose("pin", 3)
		tt.Key(0, ui.KeyEscape)
		if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || !field.Focused {
			t.Fatalf("IME Escape closed %s", tool.trigger)
		}
		tt.Compose("", 0)
		tt.Key(0, ui.KeyEscape)
		if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
			t.Fatalf("ordinary Escape left %s open", tool.trigger)
		}
	}
}
