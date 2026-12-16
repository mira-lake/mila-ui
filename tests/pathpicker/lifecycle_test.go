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

func TestPathInputSameBatchCloseAndOpenDialogRoutesResults(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/")
	showTrigger := ui.NewSignal(false)
	var reqs []pathpicker.LoadRequest
	opts := pathpicker.InputOptions{Options: pathpicker.Options{
		OnLoadDirectory: func(req pathpicker.LoadRequest) {
			reqs = append(reqs, req)
		},
	}}
	reopened := 0
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, state, opts)
		ui.Show(showTrigger, func() {
			ui.Overlay(func() {
				ui.Button("ReopenDialog").Style(s.Position(s.Absolute), s.Top(4), s.Left(4), s.Width(120), s.Height(28)).OnClick(func() {
					reopened++
					state.CloseDialog()
					state.OpenDialog()
				})
			})
		})
	}, 780, 540)

	// Open the attached browse dialog (generation 1).
	state.OpenDialog()
	tt.Frame()
	if !tt.HasText("Select Directory") {
		t.Fatal("attached browse dialog did not open")
	}
	beforeReopen := len(reqs)
	if beforeReopen == 0 {
		t.Fatal("initial dialog open did not request directory load")
	}
	oldReq := reqs[beforeReopen-1]

	// Trigger CloseDialog + OpenDialog inside one real MyGo OnClick event batch so
	// h.browse stays true across the batch and h.browseGen must force remount.
	showTrigger.Set(true)
	tt.Frame()
	if err := tt.Click("ReopenDialog"); err != nil {
		t.Fatalf("click ReopenDialog: %v", err)
	}
	showTrigger.Set(false)
	tt.Frame()
	tt.Frame()
	if reopened != 1 {
		t.Fatalf("expected ReopenDialog OnClick to fire once, got %d", reopened)
	}
	if !tt.HasText("Select Directory") {
		t.Fatal("reopened attached browse dialog did not stay open")
	}
	if len(reqs) <= beforeReopen {
		t.Fatalf("same-batch CloseDialog+OpenDialog did not issue a fresh dialog load request (reqs=%d)", len(reqs))
	}
	newReq := reqs[len(reqs)-1]
	if newReq.RequestID == oldReq.RequestID {
		t.Fatalf("reopened dialog reused old request ID %d", oldReq.RequestID)
	}

	// Late reply for the retired dialog draft must be rejected.
	if state.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: oldReq.RequestID,
		Path:      oldReq.Path,
		Status:    pathpicker.LoadReady,
		Entries:   []pathpicker.Entry{{Name: "stale-dir", IsDir: true}},
	}) {
		t.Fatal("stale dialog directory reply was accepted after same-batch CloseDialog+OpenDialog")
	}

	// Reply for the reopened dialog draft must be accepted and rendered.
	if !state.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: newReq.RequestID,
		Path:      newReq.Path,
		Status:    pathpicker.LoadReady,
		Entries:   []pathpicker.Entry{{Name: "fresh-reopened-dir", IsDir: true}},
	}) {
		t.Fatal("fresh dialog directory reply was dropped after same-batch CloseDialog+OpenDialog")
	}
	tt.Frame()
	if !tt.HasText("fresh-reopened-dir") {
		t.Fatal("reopened dialog did not render delivered directory entry")
	}
}

func TestPathInputExternalValueChangeAfterCloseDoesNotMutatePath(t *testing.T) {
	state := pathpicker.NewState("/work")
	value := ui.NewSignal("/work/")
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, state, pathpicker.InputOptions{
			Options: pathpicker.Options{
				OnLoadDirectory: newFakeFS().load(state),
			},
		})
	}, 780, 540)

	tt.Frame()
	before := state.CurrentPath()
	state.Close()
	value.Set("/other/file")
	tt.Frame()
	tt.Frame()

	if got := state.CurrentPath(); got != before {
		t.Fatalf("external value change mutated closed PathInput state path from %q to %q", before, got)
	}
}
