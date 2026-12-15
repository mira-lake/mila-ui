package diffviewer_test

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEscapeFromToolPanelPadding(t *testing.T) {
	const old, updated = "original text\n", "updated text\n"
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(updated), Editable: true}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 240})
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
			tt.ClickAt(ui.Point{X: side.Bounds.X + 80, Y: panel.Bounds.Y + panel.Bounds.H + 10})
			tt.Key(ui.Ctrl, ui.KeyHome)
			start := d.Cursor()
			tt.Key(0, ui.KeyEnd)
			side, _ = tt.AccessByRole(ui.RoleTextField, name)
			if !side.Focused || d.Cursor() == start {
				t.Fatalf("End outside %s did not navigate %s", tool.name, name)
			}
			tt.Key(0, ui.KeyHome)
			before := d.Cursor()
			tt.ClickAt(ui.Point{X: panel.Bounds.X + 3, Y: panel.Bounds.Y + panel.Bounds.H/2})
			tt.Key(0, ui.KeyEnd)
			tt.Type("marker")
			if d.Cursor() != before || d.Old.String() != old || d.New.String() != updated {
				t.Fatalf("%s padding on %s changed the cursor or a buffer", tool.name, name)
			}
			tt.Key(0, ui.KeyEscape)
			// Unified split Find is owned by the New side; Go to line stays per-side.
			wantSide := name
			if tool.key == ui.KeyF {
				wantSide = "New text"
			}
			side, _ = tt.AccessByRole(ui.RoleTextField, wantSide)
			if _, open := tt.AccessByRole(ui.RoleToolbar, tool.name); open || !side.Focused {
				t.Fatalf("Escape from %s padding: open=%t, %s focused=%t", tool.name, open, wantSide, side.Focused)
			}
			if wantSide != name {
				focusNativeCode(t, tt, name)
			}
		}
	}
}

func TestStatisticsEnterOwnsActivationInsideNativeList(t *testing.T) {
	selected, submitted := 0, 0
	sel := ui.NewSignal(selected)
	focus := true
	tt := tester(t, func() {
		ui.List(func() []int { return []int{0} }, func(i int) int { return i }, func(int, ui.ListRow) {
			action := diffviewer.DiffStats(diffviewer.DiffCounts{
				Added: 12, Deleted: 3, Status: diffviewer.StatsComplete,
			}, diffviewer.DiffStatsOptions{
				Variant: diffviewer.StatsCompact, Label: prop.Str("File statistics"),
			})
			if focus {
				action.AutoFocus()
				focus = false
			}
		}).Style(st.Height(80)).Select(sel).OnActivate(func(int) { submitted++ })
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
			scroll := ui.NewScrollState()
			disabled := ui.NewSignal(false)
			tt := tester(t, func() {
				ui.ScrollView().Style(st.Size(st.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					ui.Column().Style(st.Width(st.Fill)).Style(st.Shrink(0)).Children(func() {
						diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 200})
					}).Disabled(disabled)
					ui.Box().Style(st.Height(640)).Style(st.Shrink(0))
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
					scroll.ScrollTo(0, scroll.MaxY())
				} else {
					closeButton, ok := tt.AccessByRole(ui.RoleButton, "Close find")
					if !ok {
						t.Fatal("missing panel close button")
					}
					x, y := closeButton.Bounds.X+closeButton.Bounds.W/2, closeButton.Bounds.Y+closeButton.Bounds.H/2
					tt.Press(ui.Point{X: x, Y: y}, 0)
					disabled.Set(true)
					tt.Release(ui.Point{X: x, Y: y})
				}
				for range 3 {
					tt.Frame()
					if _, ok := tt.AccessByRole(ui.RoleTextField, tool.field); ok {
						t.Fatalf("%s left the tool field mounted", cause)
					}
				}
				scroll.ScrollTo(0, 0)
				disabled.Set(false)
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || field.Value != tool.query {
					t.Fatalf("return after %s lost query %q: %+v", cause, tool.query, field)
				}
			}
			if tool.key == ui.KeyF {
				option, ok := tt.AccessNamed("Match case")
				if !ok {
					t.Fatal("missing search option")
				}
				x, y := option.Bounds.X+option.Bounds.W/2, option.Bounds.Y+option.Bounds.H/2
				tt.Press(ui.Point{X: x, Y: y}, 0)
				disabled.Set(true)
				tt.Release(ui.Point{X: x, Y: y})
				disabled.Set(false)
				tt.Frame()
				if field, ok := tt.AccessByRole(ui.RoleTextField, tool.field); !ok || field.Value != tool.query {
					t.Fatal("transient disable lost the active query")
				}
				if current, ok := tt.AccessNamed("Match case"); !ok || current.Checked != option.Checked {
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
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Actions: func() {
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
