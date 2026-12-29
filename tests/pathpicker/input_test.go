package pathpicker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestPathInputPublishesResolvedEdit(t *testing.T) {
	for _, gesture := range []string{"slash text", "slash key", "Tab", "Enter"} {
		t.Run(gesture, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			value := ui.NewSignal("~/workspaces/")
			load := newFakeFS().load(state)
			var changes []string
			var replace bool
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{
					Options: pathpicker.Options{OnLoadDirectory: load},
					OnChange: func(next string) {
						if next != value.Peek() {
							t.Fatalf("OnChange(%q) saw bound path %q", next, value)
						}
						changes = append(changes, next)
						if replace {
							value.Set("~/documents/")
						}
					},
				})
			}, 780, 540)
			focusOmnibar(t, tt)
			tt.Key(0, ui.KeyEnd)
			tt.Type("mila")
			if !slices.Equal(changes, []string{"~/workspaces/mila"}) {
				t.Fatalf("typing a filter produced changes %q", changes)
			}
			want := "~/workspaces/mila-ui/"
			changes, replace = nil, true
			switch gesture {
			case "slash text":
				tt.Type("/")
			case "slash key":
				tt.KeyPress(0, ui.KeySlash)
				tt.Type("/")
				tt.KeyRelease(0, ui.KeySlash)
			case "Tab":
				tt.Key(0, ui.KeyTab)
			case "Enter":
				tt.Key(0, ui.KeyEnter)
				want = "~/workspaces/mila-ui"
			}
			tt.Frame()
			if !slices.Equal(changes, []string{want}) || value.Peek() != "~/documents/" || state.CurrentPath() != "~/documents" {
				t.Fatalf("changes=%q bound=%q dir=%q", changes, value, state.CurrentPath())
			}
			value.Set("")
			tt.Frame()
			if value.Peek() != "" || len(changes) != 1 {
				t.Fatalf("clearing the host binding produced %q, changes=%q", value, changes)
			}
		})
	}
}

func TestPathInputHonorsHostWritesDuringCompletion(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/mila")
	load := newFakeFS().load(state)
	var changes []string
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, state, pathpicker.InputOptions{
			Options: pathpicker.Options{OnLoadDirectory: func(req pathpicker.LoadRequest) {
				load(req)
				if req.Path == "~/workspaces/mila-ui" {
					value.Set("~/documents/")
				}
			}},
			OnChange: func(next string) { changes = append(changes, next) },
		})
	}, 780, 540)

	value.Set("~/workspaces/mila/")
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila" || len(changes) != 0 {
		t.Fatalf("host separator changed directory to %q, changes=%q", state.CurrentPath(), changes)
	}
	value.Set("~/workspaces/mila")
	tt.Frame()
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("/")
	tt.Frame()
	if value.Peek() != "~/documents/" || state.CurrentPath() != "~/documents" || len(changes) != 0 {
		t.Fatalf("load replaced binding, got %q, directory %q, changes %q", value, state.CurrentPath(), changes)
	}
}

func TestPathInputPublishesBeforeHostSubmit(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/mila")
	var changes []string
	var saved string
	var events []func()
	load := newFakeFS().load(state)
	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("Save").Style(s.Width(80), s.Height(28)).KeepFocus().OnClick(func() { saved = value.Peek() })
			if saved == "" {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{
					Options:  pathpicker.Options{OnLoadDirectory: load},
					OnChange: func(next string) { changes = append(changes, next) },
				})
			}
		})
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	save, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("missing save button")
	}
	x, y := save.Bounds.X+8, save.Bounds.Y+8
	events = []func(){
		func() { tt.Type("/") },
		func() { tt.PressButton(ui.Point{X: x, Y: y}, 0, 1) },
		func() { tt.ReleaseButton(ui.Point{X: x, Y: y}, 0) },
	}
	for _, ev := range events {
		ev()
	}
	tt.Frame()
	want := "~/workspaces/mila-ui/"
	if saved != want || !slices.Equal(changes, []string{want}) {
		t.Fatalf("host saved %q, changes=%q", saved, changes)
	}
}

func TestPathInputReanchorsRelativePathsAfterHostReset(t *testing.T) {
	for _, replacement := range []string{"", "~/documents/"} {
		t.Run("reset="+replacement, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			value := ui.NewSignal("mila-ui/u")
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{})
			}, 780, 540)
			value.Set(replacement)
			tt.Frame()
			value.Set("next/child")
			tt.Frame()
			want := "~/workspaces/mila-ui/next"
			if replacement != "" {
				want = "~/documents/next"
			}
			if state.CurrentPath() != want {
				t.Fatalf("relative path resolved in %q, want %q", state.CurrentPath(), want)
			}
		})
	}
}

func TestPathInputDisablingDropsUnpublishedEdit(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/")
	disabled := ui.NewSignal(false)
	tt := newEnTester(t, func() {
		route := ui.Column().Style(s.Size(s.Fill))
		route.Children(func() {
			pathpicker.PathInput(value, state, pathpicker.InputOptions{
				OnChange: func(path string) { t.Fatalf("disabled field published %q", path) },
			})
		})
		route.Disabled(disabled)
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	disabled.Set(true)
	tt.Type("new")
	disabled.Set(false)
	tt.Frame()
	if value.Peek() != "~/workspaces/" {
		t.Fatalf("disabled edit changed binding to %q", value)
	}
}

func TestDismissedCompletionCommitsCurrentDirectory(t *testing.T) {
	st := pathpicker.NewState("/work")
	defer st.Close()
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Status: pathpicker.LoadReady, Entries: []pathpicker.Entry{{Name: "child", IsDir: true}}})
	value := ui.NewSignal("/work/")
	var got string
	h := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{OnConfirm: func(e pathpicker.ConfirmEvent) { got = e.Path }}})
	}, 780, 540)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyEnter)
	if got != "/work" {
		t.Fatalf("confirmed %q, want /work", got)
	}
}

func TestEmptyInputCannotCreateMissingBase(t *testing.T) {
	for name, text := range map[string]string{"empty": "", "space": " ", "ideographic space": "\u3000"} {
		t.Run(name, func(t *testing.T) {
			st := pathpicker.NewState("/missing")
			defer st.Close()
			st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadNotFound})
			value := ui.NewSignal("")
			h := newEnTester(t, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{
					CreatePolicy: pathpicker.CreateAuto,
					OnConfirm:    func(e pathpicker.ConfirmEvent) { t.Errorf("empty input confirmed %+v", e) },
				}})
			}, 780, 540)
			focusOmnibar(t, h)
			if text != "" {
				h.Type(text)
			}
			if value.Peek() != text {
				t.Fatalf("editor published %q, want %q", value.Peek(), text)
			}
			h.Key(0, ui.KeyEscape)
			if field, ok := h.AccessByRole(ui.RoleComboBox, ""); !ok || field.Invalid || h.HasText("Create") {
				t.Errorf("blank path shows a missing or creatable target: %v", h.Texts())
			}
			h.Key(0, ui.KeyEnter)
		})
	}
}

func TestDialogKeepsPreloadedDirectoryFailure(t *testing.T) {
	st := pathpicker.NewState("/missing")
	defer st.Close()
	st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/missing", Status: pathpicker.LoadNotFound})
	value := ui.NewSignal("/missing/")
	h := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{
			CreatePolicy: pathpicker.CreateForbidden,
			OnConfirm:    func(e pathpicker.ConfirmEvent) { t.Errorf("missing directory confirmed %+v", e) },
		}})
	}, 880, 680)
	st.OpenDialog()
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, ""); !ok || !h.HasText("Path does not exist") {
		t.Fatalf("missing directory dialog not shown: %v", h.Texts())
	}
	h.Key(0, ui.KeyEnter)
}
