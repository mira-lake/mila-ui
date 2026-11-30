package pathpicker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestPathInputPublishesResolvedEdit(t *testing.T) {
	for _, gesture := range []string{"slash text", "slash key", "Tab", "Enter"} {
		t.Run(gesture, func(t *testing.T) {
			state := pathpicker.NewState("~/workspaces")
			defer state.Close()
			value := "~/workspaces/"
			load := newFakeFS().load(state)
			var changes []string
			var replace bool
			tt := newEnTester(func(c *ui.Context) {
				pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{
					Options: pathpicker.Options{OnLoadDirectory: load},
					OnChange: func(next string) {
						if next != value {
							t.Fatalf("OnChange(%q) saw bound path %q", next, value)
						}
						changes = append(changes, next)
						if replace {
							value = "~/documents/"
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
				tt.TypeKey(0, ui.KeySlash, "/")
			case "Tab":
				tt.Key(0, ui.KeyTab)
			case "Enter":
				tt.Key(0, ui.KeyEnter)
				want = "~/workspaces/mila-ui"
			}
			tt.Frame()
			if !slices.Equal(changes, []string{want}) || value != "~/documents/" || state.CurrentPath() != "~/documents" {
				t.Fatalf("changes=%q bound=%q dir=%q", changes, value, state.CurrentPath())
			}
			value = ""
			tt.Frame()
			if value != "" || len(changes) != 1 {
				t.Fatalf("clearing the host binding produced %q, changes=%q", value, changes)
			}
		})
	}
}

func TestPathInputHonorsHostWritesDuringCompletion(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := "~/workspaces/mila"
	load := newFakeFS().load(state)
	var changes []string
	tt := newEnTester(func(c *ui.Context) {
		pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{
			Options: pathpicker.Options{OnLoadDirectory: func(req pathpicker.LoadRequest) {
				load(req)
				if req.Path == "~/workspaces/mila-ui" {
					value = "~/documents/"
				}
			}},
			OnChange: func(next string) { changes = append(changes, next) },
		})
	}, 780, 540)

	value = "~/workspaces/mila/"
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila" || len(changes) != 0 {
		t.Fatalf("host separator changed directory to %q, changes=%q", state.CurrentPath(), changes)
	}
	value = "~/workspaces/mila"
	tt.Frame()
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	tt.Type("/")
	tt.Frame()
	if value != "~/documents/" || state.CurrentPath() != "~/documents" || len(changes) != 0 {
		t.Fatalf("load replaced binding, got %q, directory %q, changes %q", value, state.CurrentPath(), changes)
	}
}

func TestPathInputPublishesBeforeHostSubmit(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := "~/workspaces/mila"
	var changes []string
	var saved string
	var events []func()
	var build int
	load := newFakeFS().load(state)
	tt := newEnTester(func(c *ui.Context) {
		build++
		ui.Column(c).Fill().Children(func() {
			ui.ButtonBase(c).Size(80, 28).Label("Save").KeepFocus().OnClick(func() { saved = value })
			if saved == "" {
				pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{
					Options:  pathpicker.Options{OnLoadDirectory: load},
					OnChange: func(next string) { changes = append(changes, next) },
				})
			}
		})
		pass := build
		for _, event := range events {
			c.WriteClipboardThen("", func(err error) {
				if err != nil || build != pass {
					t.Fatalf("edit and save spanned builds %d and %d, error %v", pass, build, err)
				}
				event()
			})
		}
		events = nil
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
		func() { tt.Press(x, y) },
		func() { tt.Release(x, y) },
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
			value := "mila-ui/u"
			tt := newEnTester(func(c *ui.Context) {
				pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{})
			}, 780, 540)
			value = replacement
			tt.Frame()
			value = "next/child"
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
	value := "~/workspaces/"
	disabled := false
	tt := newEnTester(func(c *ui.Context) {
		route := ui.Column(c).Fill()
		route.Children(func() {
			pathpicker.PathInput(c, &value, state, pathpicker.InputOptions{
				OnChange: func(path string) { t.Fatalf("disabled field published %q", path) },
			})
		})
		route.Disabled(disabled)
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEnd)
	disabled = true
	tt.Type("new")
	disabled = false
	tt.Frame()
	if value != "~/workspaces/" {
		t.Fatalf("disabled edit changed binding to %q", value)
	}
}
