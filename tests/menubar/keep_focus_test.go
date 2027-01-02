package menubar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuBarKeepFocusHoverSwitchPreservesEditorFocus(t *testing.T) {
	for _, mode := range []string{"click-only", "click-then-hover-switch"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal("")
			checked := ui.NewSignal(false)
			menus := ui.NewSignalFunc(barMenus(checked), nil)
			text := ui.NewSignal("draft")
			var editor ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.Row().KeepFocus().Children(func() {
						menubar.MenuBar(open, menus, menubar.Options{
							Label:    prop.Str("Application"),
							OnAction: func(string) {},
						})
					})
					editor = ui.TextInput(text).Label("Editor").Style(s.Width(240), s.Height(32))
				})
			}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
			tt := h.Tester

			editor.Focus()
			tt.Frame()
			if !editor.Focused() {
				t.Fatal("editor did not receive initial focus")
			}

			menuClick(t, tt, "File")
			if open.Peek() != "file" {
				t.Fatalf("expected file menu open, got %q", open.Peek())
			}

			if mode == "click-then-hover-switch" {
				b := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
				tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
				tt.Advance(20 * time.Millisecond)
				if open.Peek() != "edit" {
					t.Fatalf("hover switch did not open edit menu: got %q", open.Peek())
				}
			}

			tt.Key(0, ui.KeyEscape)
			tt.Advance(100 * time.Millisecond)

			if open.Peek() != "" {
				t.Fatalf("Escape did not close menu: %q", open.Peek())
			}
			if !editor.Focused() || tt.Focused("Edit") || tt.Focused("File") {
				t.Fatalf("KeepFocus editor lost focus (%s): editorFocused=%t editFocused=%t fileFocused=%t",
					mode, editor.Focused(), tt.Focused("Edit"), tt.Focused("File"))
			}
		})
	}
}

func TestMenuBarNormalHoverSwitchEscapeRestoresActiveTrigger(t *testing.T) {
	open := ui.NewSignal("")
	checked := ui.NewSignal(false)
	menus := ui.NewSignalFunc(barMenus(checked), nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{
				Label:    prop.Str("Application"),
				OnAction: func(string) {},
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "File")
	if open.Peek() != "file" {
		t.Fatalf("expected file menu open, got %q", open.Peek())
	}

	b := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(20 * time.Millisecond)
	if open.Peek() != "edit" {
		t.Fatalf("hover switch did not open edit menu: got %q", open.Peek())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)

	if open.Peek() != "" || !tt.Focused("Edit") || tt.Focused("File") {
		t.Fatalf("normal hover switch Escape did not return focus to Edit trigger: open=%q editFocused=%t fileFocused=%t",
			open.Peek(), tt.Focused("Edit"), tt.Focused("File"))
	}
}

func TestMenuBarKeepFocusHoverSwitchRespectsHostOpenOverride(t *testing.T) {
	for _, tc := range []struct {
		name     string
		override string
	}{
		{name: "clear-open", override: ""},
		{name: "switch-to-view", override: "view"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal("")
			checked := ui.NewSignal(false)
			list := append(barMenus(checked), menubar.MenuBarMenu{
				ID:    "view",
				Label: "View",
				Groups: []menu.MenuGroup{{
					ID:    "view-group",
					Items: []menu.Entry{{ID: "zoom", Label: "Zoom"}},
				}},
			})
			menus := ui.NewSignalFunc(list, nil)
			text := ui.NewSignal("draft")
			var editor ui.Element
			armed := false

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.Row().KeepFocus().Children(func() {
						menubar.MenuBar(open, menus, menubar.Options{
							Label:    prop.Str("Application"),
							OnAction: func(string) {},
						})
					})
					editor = ui.TextInput(text).Label("Editor").Style(s.Width(240), s.Height(32))
					editor.OnFocus(func(on bool) {
						if !on || !armed {
							return
						}
						armed = false
						open.Set(tc.override)
						ui.Flush()
					})
				})
			}, testkit.WithSize(560, 400), testkit.WithReduceMotion(true))
			tt := h.Tester

			editor.Focus()
			tt.Frame()
			if !editor.Focused() {
				t.Fatal("editor did not receive initial focus")
			}

			menuClick(t, tt, "File")
			if open.Peek() != "file" {
				t.Fatalf("expected file menu open, got %q", open.Peek())
			}
			armed = true

			b := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
			tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			tt.Advance(20 * time.Millisecond)

			if open.Peek() != tc.override {
				t.Fatalf("hover switch clobbered host open override %q with %q", tc.override, open.Peek())
			}
			if tt.HasText("Copy") {
				t.Fatal("stale Edit popup opened despite host override")
			}
			if tc.override == "" {
				if !editor.Focused() {
					t.Fatal("editor lost focus after clearing open on hover switch")
				}
			} else if !tt.HasText("Zoom") {
				t.Fatalf("host-selected %q popup did not open", tc.override)
			}
		})
	}
}
