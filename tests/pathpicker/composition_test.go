package pathpicker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestEnterAfterCandidateConfirmationBeforeRebuild(t *testing.T) {
	testEnterAfterCandidateConfirmation(t, false)
}

type compositionField struct {
	*ui.Tester
	state   *pathpicker.State
	value   *ui.Signal[string]
	open    *ui.Signal[bool]
	actions []string

	ctx   *ui.Context
	atKey func()

	build int
}

func newCompositionField(t *testing.T, field string) *compositionField {
	t.Helper()
	f := &compositionField{state: pathpicker.NewState("~/workspaces"), value: ui.NewSignal("~/workspaces/"), open: ui.NewSignal(true)}
	t.Cleanup(f.state.Close)
	opts := pathpicker.Options{
		OnLoadDirectory:   newFakeFS().load(f.state),
		OnConfirm:         func(e pathpicker.ConfirmEvent) { f.actions = append(f.actions, e.Path) },
		OnCreateDirectory: func(r pathpicker.CreateRequest) { f.actions = append(f.actions, r.FullPath) },
	}
	f.Tester = newEnTester(t, func() {
		f.ctx = ui.Current()
		ui.Untrack(f.ctx.KeysDown)
		f.build++
		var root ui.Element
		switch field {
		case "input":
			root = pathpicker.PathInput(f.value, f.state, pathpicker.InputOptions{Options: opts})
		case "dialog":
			root = pathpicker.PathPickerDialog(f.open, f.state, pathpicker.DialogOptions{Options: opts})
		case "browser", "new folder":
			root = pathpicker.Browser(f.state, opts)
		}
		root.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown && f.atKey != nil {
				f.atKey()
			}
		})
	}, 780, 540)
	if field == "new folder" {
		if err := f.Click("New Folder"); err != nil {
			t.Fatal(err)
		}
		f.Type("archiv")
	} else {
		focusOmnibar(t, f.Tester)
		f.Key(0, ui.KeyEnd)
		f.Type("back")
	}
	return f
}

func (f *compositionField) batch(events ...func()) {
	for _, e := range events {
		e()
	}
	f.Frame()
}

func TestCompositionAtDeliveredKey(t *testing.T) {
	for _, field := range []string{"input", "dialog", "new folder"} {
		for _, key := range []struct {
			name string
			key  ui.Key
			mods ui.Modifiers
		}{{"Enter", ui.KeyEnter, 0}, {"Shift+Enter", ui.KeyEnter, ui.Shift}, {"Escape", ui.KeyEscape, 0}, {"Tab", ui.KeyTab, 0}} {
			t.Run(field+"/"+key.name, func(t *testing.T) {
				f := newCompositionField(t, field)
				// Start composition after the platform filter has delivered the key,
				// but before the editor's key handler makes its decision.
				delivered := false
				f.atKey = func() {
					delivered = true
					pass := f.build
					f.Compose("e", 1)
					if pass != f.build {
						t.Fatalf("composition rebuilt the editor before the key: %d to %d", pass, f.build)
					}
				}
				if field == "dialog" {
					// The modal belongs to its own input tree.
					f.Compose("e", 1)
				}
				f.KeyPress(key.mods, key.key)
				if field == "dialog" {
					delivered = f.ctx.KeyDown(key.key)
				}
				f.KeyRelease(key.mods, key.key)
				f.Frame()
				f.Frame()
				f.atKey = nil
				role := ui.RoleComboBox
				if field == "new folder" {
					role = ui.RoleTextField
				}
				ed, ok := f.AccessByRole(role, "")
				if !delivered || !ok || !ed.Focused || !f.open.Peek() || len(f.actions) != 0 || f.state.CurrentPath() != "~/workspaces" {
					t.Fatalf("delivered=%t focused=%t open=%t actions=%q dir=%q", delivered, ok && ed.Focused, f.open, f.actions, f.state.CurrentPath())
				}
				f.Type("e")
				f.Key(0, ui.KeyEnter)
				want := "~/workspaces/backend-api"
				if field == "new folder" {
					want = "~/workspaces/archive"
				}
				if !slices.Equal(f.actions, []string{want}) {
					t.Fatalf("Enter after candidate commit produced %q, want %q", f.actions, want)
				}
			})
		}
	}
}

func TestCandidateChordPreservesQueuedSubmit(t *testing.T) {
	for _, field := range []string{"input", "dialog", "new folder"} {
		t.Run(field, func(t *testing.T) {
			f := newCompositionField(t, field)
			f.Compose("x", 1)
			f.batch(func() { f.Compose("", 0) }, func() { f.Key(ui.Shift, ui.KeyEnter) }, func() { f.Compose("x", 1) }, func() { f.Key(ui.Ctrl, ui.KeyEnter) })
			want := "~/workspaces/backend-api"
			if field == "new folder" {
				want = "~/workspaces/archiv"
			}
			if !slices.Equal(f.actions, []string{want}) {
				t.Fatalf("candidate chord following submit produced %q, want %q", f.actions, want)
			}
		})
	}
}

func TestCandidateAndOrdinaryEnterShareOneNativeSubmit(t *testing.T) {
	for _, field := range []string{"input", "dialog", "new folder"} {
		for _, order := range []string{"candidate first", "ordinary first"} {
			t.Run(field+"/"+order, func(t *testing.T) {
				f := newCompositionField(t, field)
				candidate := func() { f.Compose("e", 1) }
				enter := func() { f.Key(0, ui.KeyEnter) }
				commit := func() { f.Type("e") }
				if order == "candidate first" {
					f.batch(candidate, enter, commit, enter)
				} else {
					f.batch(enter, candidate, enter, commit)
				}
				want := "~/workspaces/backend-api"
				if field == "new folder" {
					want = "~/workspaces/archive"
					if order == "ordinary first" {
						want = "~/workspaces/archiv"
					}
				}
				if !slices.Equal(f.actions, []string{want}) {
					t.Fatalf("batched Enter produced %q, want %q once", f.actions, want)
				}
			})
		}
	}
}

func TestEnterAfterCandidateConfirmationWithRebuild(t *testing.T) {
	testEnterAfterCandidateConfirmation(t, true)
}

func testEnterAfterCandidateConfirmation(t *testing.T, rebuildBeforeEnter bool) {
	t.Helper()
	for _, field := range []string{"browser", "input", "new folder"} {
		t.Run(field, func(t *testing.T) {
			f := newCompositionField(t, field)
			enter := func() { f.Key(0, ui.KeyEnter) }
			events := []func(){
				func() { f.Compose("e", 1) },
				func() { f.Key(ui.Ctrl, ui.KeyEnter) },
				func() { f.Type("e") },
			}
			if !rebuildBeforeEnter {
				events = append(events, enter)
			}
			f.batch(events...)
			if rebuildBeforeEnter {
				if len(f.actions) != 0 {
					t.Fatalf("candidate commit reached the host: %q", f.actions)
				}
				enter()
			}
			want := "~/workspaces/backend-api"
			if field == "new folder" {
				want = "~/workspaces/archive"
			}
			if !slices.Equal(f.actions, []string{want}) {
				t.Fatalf("Enter after candidate commit produced %q, want %q", f.actions, want)
			}
			if field == "input" && f.value.Peek() != want {
				t.Errorf("bound path after confirmation = %q", f.value)
			}
		})
	}
}

func TestDialogDraftEscapeDuringComposition(t *testing.T) {
	f := newCompositionField(t, "dialog")
	if err := f.Click("New Folder"); err != nil {
		t.Fatal(err)
	}
	f.Type("archive")
	f.Compose("e", 1)
	f.KeyPress(0, ui.KeyEscape)
	f.Compose("", 0)
	f.KeyRepeat(0, ui.KeyEscape)
	f.KeyRelease(0, ui.KeyEscape)
	if draft, ok := f.AccessByRole(ui.RoleTextField, "New Folder"); !ok || !draft.Focused || draft.Value != "archive" {
		t.Fatal("composition cancellation lost the folder draft")
	}
	f.Key(0, ui.KeyEscape)
	if _, ok := f.AccessByRole(ui.RoleTextField, "New Folder"); ok || !f.open.Peek() {
		t.Fatal("fresh Escape should cancel only the folder draft")
	}
}
