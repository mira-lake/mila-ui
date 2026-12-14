package pathpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFolderDraftAcceptsInputOnFirstVisibleFrame(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	var created string
	opts := pathpicker.Options{
		OnLoadDirectory:   newFakeFS().load(state),
		OnCreateDirectory: func(r pathpicker.CreateRequest) { created = r.Name },
	}
	tt := newEnTester(t, func() { pathpicker.Browser(state, opts) }, 780, 540)
	state.BeginCreateFolder("")
	tt.Frame()
	tt.Type("a")
	tt.Key(0, ui.KeyEnter)
	if created != "a" {
		t.Fatalf("first edit in the new folder row produced %q", created)
	}
}

func TestBrowserRetiresFolderDraft(t *testing.T) {
	for _, cause := range []string{"hidden", "offscreen", "disabled", "ancestor", "unmount", "window"} {
		t.Run(cause, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			unavailable := ui.NewSignal(false)
			var request pathpicker.CreateRequest
			opts := pathpicker.Options{
				OnLoadDirectory:   newFakeFS().load(state),
				OnCreateDirectory: func(r pathpicker.CreateRequest) { request = r },
			}
			tt := newEnTester(t, func() {
				ui.Show(func() bool { return !unavailable.Get() || cause != "unmount" }, func() {
					route := ui.Column().Style(s.Size(s.Fill)).Hidden(func() bool { return unavailable.Get() && cause == "hidden" }).
						Disabled(func() bool { return unavailable.Get() && cause == "ancestor" })
					route.Style(s.When(func() bool { return unavailable.Get() && cause == "offscreen" }, s.Translate(0, 600)))
					route.Children(func() {
						pathpicker.Browser(state, opts).Disabled(func() bool { return unavailable.Get() && cause == "disabled" })
					})
				})
			}, 780, 540)
			if err := tt.Click("New Folder"); err != nil {
				t.Fatal(err)
			}
			tt.Type("archive")
			tt.Key(0, ui.KeyEnter)
			if request.FullPath != "~/workspaces/archive" {
				t.Fatalf("folder request = %+v", request)
			}
			unavailable.Set(true)
			if cause == "window" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			tt.Frame()
			if state.ApplyCreateResult(pathpicker.CreateResult{RequestID: request.RequestID, CreatedPath: request.FullPath}) {
				t.Fatal("accepted the retired draft's creation reply")
			}
			unavailable.Set(false)
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if tt.HasText("Create") || !tt.HasText("backend-api") {
				t.Fatal("returning to the directory restored the folder draft or lost the listing")
			}
		})
	}
}

func TestDialogDisablingDiscardsTransientState(t *testing.T) {
	for _, cause := range []string{"disabled", "ancestor", "late ancestor"} {
		t.Run(cause, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			open, disabled := ui.NewSignal(true), ui.NewSignal(false)
			opts := pathpicker.DialogOptions{Options: pathpicker.Options{
				OnLoadDirectory: newFakeFS().load(state),
				OnCancel:        func() { t.Fatal("disabling the dialog fired OnCancel") },
			}}
			tt := newEnTester(t, func() {
				route := ui.Column().Style(s.Size(s.Fill)).Disabled(func() bool { return disabled.Get() && cause == "ancestor" })
				route.Children(func() {
					pathpicker.PathPickerDialog(open, state, opts).Disabled(func() bool { return disabled.Get() && cause == "disabled" })
				})
				if cause == "late ancestor" {
					route.Disabled(disabled)
				}
			}, 780, 540)
			if err := tt.Click("Navigation & Shortcuts"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText("Move selection") {
				t.Fatal("missing open help")
			}
			disabled.Set(true)
			tt.Frame()
			tt.Frame()
			if open.Peek() || tt.HasText("Select Directory") {
				t.Fatal("disabled dialog stayed open")
			}
			disabled.Set(false)
			open.Set(true)
			tt.Frame()
			if !tt.HasText("Select Directory") || tt.HasText("Move selection") {
				t.Fatal("reopening the dialog did not start with help closed")
			}
		})
	}
}

func TestDialogSubmitObservesLateAncestorDisable(t *testing.T) {
	for _, action := range []string{"confirm", "create"} {
		t.Run(action, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			open, disabled := ui.NewSignal(true), ui.NewSignal(false)
			var created []string
			opts := pathpicker.DialogOptions{Options: pathpicker.Options{
				OnLoadDirectory:   newFakeFS().load(state),
				OnConfirm:         func(pathpicker.ConfirmEvent) { t.Fatal("disabled ancestor allowed confirmation") },
				OnCreateDirectory: func(r pathpicker.CreateRequest) { created = append(created, r.Name) },
			}}
			tt := newEnTester(t, func() {
				route := ui.Column().Style(s.Size(s.Fill))
				route.Children(func() { pathpicker.PathPickerDialog(open, state, opts) })
				route.Disabled(disabled)
			}, 780, 540)
			if action == "create" {
				state.BeginCreateFolder("first")
				tt.Frame()
			} else {
				focusOmnibar(t, tt)
			}
			disabled.Set(true)
			tt.Key(0, ui.KeyEnter)
			if open.Peek() || len(created) != 0 {
				t.Fatalf("late disable left open=%t, creates=%q", open, created)
			}
			if action == "create" {
				disabled.Set(false)
				open.Set(true)
				tt.Frame()
				state.BeginCreateFolder("second")
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				if len(created) != 1 || created[0] != "second" {
					t.Fatalf("reopened dialog could not create a fresh folder: %q", created)
				}
			}
		})
	}
}

func TestPathInputUnavailableDismissesBrowse(t *testing.T) {
	for _, cause := range []string{"hidden", "ancestor", "offscreen"} {
		t.Run(cause, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			value := ui.NewSignal("~/workspaces/")
			unavailable := ui.NewSignal(false)
			opts := pathpicker.InputOptions{Options: pathpicker.Options{
				OnLoadDirectory: newFakeFS().load(state),
			}, OnChange: func(string) { t.Fatal("unavailable field changed the binding") }}
			tt := newEnTester(t, func() {
				route := ui.Column().Style(s.Size(s.Fill)).Hidden(func() bool { return unavailable.Get() && cause == "hidden" }).
					Disabled(func() bool { return unavailable.Get() && cause == "ancestor" })
				route.Children(func() {
					field := pathpicker.PathInput(value, state, opts)
					field.Style(s.When(func() bool { return unavailable.Get() && cause == "offscreen" }, s.Translate(0, 600)))
				})
			}, 780, 540)
			if err := tt.Click("Browse"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText("Select Directory") {
				t.Fatal("browse dialog did not open")
			}
			unavailable.Set(true)
			tt.Frame()
			tt.Frame()
			state.OpenDialog()
			tt.Frame()
			unavailable.Set(false)
			tt.Frame()
			if tt.HasText("Select Directory") {
				t.Fatal("an unavailable browse trigger left its dialog open")
			}
		})
	}
}

func TestUnavailablePickerIgnoresKeyboardInput(t *testing.T) {
	for _, field := range []string{"input", "browser"} {
		for _, cause := range []string{"disabled", "hidden", "offscreen", "window"} {
			t.Run(field+"/"+cause, func(t *testing.T) {
				state := pathpicker.NewState("~/workspaces")
				defer state.Close()
				value := ui.NewSignal("~/workspaces/")
				unavailable := ui.NewSignal(false)
				opts := pathpicker.Options{
					OnLoadDirectory: newFakeFS().load(state),
					OnConfirm:       func(pathpicker.ConfirmEvent) { t.Fatal("unavailable picker confirmed") },
				}
				tt := newEnTester(t, func() {
					route := ui.Column().Style(s.Size(s.Fill)).Hidden(func() bool { return unavailable.Get() && cause == "hidden" }).
						Disabled(func() bool { return unavailable.Get() && cause == "disabled" })
					route.Style(s.When(func() bool { return unavailable.Get() && cause == "offscreen" }, s.Translate(0, 600)))
					route.Children(func() {
						if field == "input" {
							pathpicker.PathInput(value, state, pathpicker.InputOptions{Options: opts})
						} else {
							pathpicker.Browser(state, opts)
						}
					})
				}, 780, 540)
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyEnd)
				tt.Type("back")
				unavailable.Set(true)
				if cause == "window" {
					tt.SetWindowHidden(true)
				}
				tt.Frame()
				tt.Key(0, ui.KeyF1)
				tt.Key(0, ui.KeyEnter)
				tt.Type("/")
				tt.Key(0, ui.KeyTab)
				if state.CurrentPath() != "~/workspaces" || tt.HasText("Move selection") {
					t.Fatalf("unavailable picker handled input, dir=%q", state.CurrentPath())
				}
			})
		}
	}
}

func TestOffscreenBrowserBlocksFocusedNavigationButton(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	offscreen := ui.NewSignal(false)
	opts := pathpicker.Options{HomePath: prop.Str("~"), OnLoadDirectory: newFakeFS().load(state)}
	tt := newEnTester(t, func() {
		root := pathpicker.Browser(state, opts)
		root.Style(s.When(offscreen, s.Translate(0, 600)))
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(ui.Shift, ui.KeyTab)
	if home, ok := tt.AccessByRole(ui.RoleButton, "Go to home directory"); !ok || !home.Focused {
		t.Fatal("home button did not receive keyboard focus")
	}
	offscreen.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if state.CurrentPath() != "~/workspaces" {
		t.Fatalf("offscreen home action navigated to %q", state.CurrentPath())
	}
	offscreen.Set(false)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("Go to home directory"); err != nil || state.CurrentPath() != "~" {
		t.Fatalf("visible home action, dir=%q, err=%v", state.CurrentPath(), err)
	}
}
