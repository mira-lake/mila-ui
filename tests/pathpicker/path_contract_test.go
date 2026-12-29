package pathpicker_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathPickerTypedPathNavigation(t *testing.T) {
	for _, tt := range []struct {
		name, root, value, typed, want string
		style                          pathpicker.PathStyle
		key                            ui.Key
	}{
		{"slash", "/workspace", "/workspace/sr", "/", "/workspace/src/", pathpicker.PathStylePOSIX, 0},
		{"greater", "/workspace", "/workspace/sr", ">", "/workspace/src/", pathpicker.PathStylePOSIX, 0},
		{"middle", "/workspace", "/workspace/src", "/", "/workspace/sr/c", pathpicker.PathStylePOSIX, ui.KeyLeft},
		{"two characters", "/workspace", "/workspace/sr", "x/", "/workspace/srx/", pathpicker.PathStylePOSIX, 0},
		{"file", "/workspace", "/workspace/main", ">", "/workspace/main>", pathpicker.PathStylePOSIX, 0},
		{"no active row", "/workspace", "/workspace/", ">", "/workspace/>", pathpicker.PathStylePOSIX, 0},
		{"dismissed", "/workspace", "/workspace/sr", ">", "/workspace/sr>", pathpicker.PathStylePOSIX, ui.KeyEscape},
		{"drive", "C:\\Workspace", "C:\\Workspace\\sr", "\\", "C:\\Workspace\\src\\", pathpicker.PathStyleWindows, 0},
		{"unc", "\\\\srv\\share", "\\\\srv\\share\\sr", "\\", "\\\\srv\\share\\src\\", pathpicker.PathStyleAuto, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			state := pathpicker.NewState(tt.root)
			defer state.Close()
			value := ui.NewSignal(tt.value)
			load := func(req pathpicker.LoadRequest) {
				res := pathpicker.DirectoryResult{RequestID: req.RequestID, Path: req.Path, Status: pathpicker.LoadReady}
				if req.Path == tt.root {
					res.Entries = []pathpicker.Entry{{Name: "src", IsDir: true}, {Name: "main.go"}}
				}
				state.ApplyDirectoryResult(res)
			}
			view := newEnTester(t, func() {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{Options: pathpicker.Options{
					Mode: pathpicker.ModeFile, PathStyle: tt.style, OnLoadDirectory: load,
				}})
			}, 660, 480)
			focusOmnibar(t, view)
			view.Key(0, ui.KeyEnd)
			if tt.key != 0 {
				view.Key(0, tt.key)
			}
			view.Type(tt.typed)
			if value.Peek() != tt.want {
				t.Fatalf("path=%q, want %q", value, tt.want)
			}
		})
	}
}

func TestPathPickerHighlightedFolderGlyph(t *testing.T) {
	state := pathpicker.NewState("/workspace")
	defer state.Close()
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path: "/workspace", Entries: []pathpicker.Entry{{Name: "src", IsDir: true}, {Name: "main.go"}},
	})
	view := newEnTester(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			pathpicker.Browser(state, pathpicker.Options{
				Mode: pathpicker.ModeFile, IconTint: theme.TintPercent(100),
			})
		})
	}, 660, 480)
	focusOmnibar(t, view)
	shape := func(wantActive bool) []byte {
		row, ok := view.AccessByRole(ui.RoleListItem, "src")
		if !ok || row.Selected != wantActive {
			t.Fatalf("active=%t, src row=%+v", wantActive, row)
		}
		img := view.Image()
		x := int(row.Bounds.X)
		y := int(row.Bounds.Y + row.Bounds.H/2)
		mask := make([]byte, 0, 16*19)
		for dy := -9; dy <= 9; dy++ {
			for dx := 0; dx < 16; dx++ {
				c := img.RGBAAt(x+dx, y+dy)
				warm := byte(0)
				if int(c.R)-int(c.B) > 30 {
					warm = 1
				}
				mask = append(mask, warm)
			}
		}
		if bytes.Count(mask, []byte{1}) == 0 {
			t.Fatal("folder glyph is missing its full-tint mark")
		}
		return mask
	}
	closed := shape(false)
	view.Key(0, ui.KeyDown)
	open := shape(true)
	if bytes.Equal(open, closed) {
		t.Fatal("highlight did not change the folder glyph")
	}
}

func TestPathPickerFreshHighlightAndPaste(t *testing.T) {
	for _, mode := range []string{"input", "browser", "dialog"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompositionField(t, mode)
			f.Key(ui.Cmd, ui.KeyA)
			f.Type("~/workspaces/")
			// Start from a manual selection after clearing the automatic match.
			f.Key(0, ui.KeyDown)
			f.Key(0, ui.KeyDown)
			if got := f.state.SelectedPath(); got != "~/workspaces/backend-api" {
				t.Fatalf("initial highlight %q", got)
			}
			f.batch(func() { f.Key(0, ui.KeyDown) }, func() { f.Type(">") })
			if got := f.state.CurrentPath(); got != "~/workspaces/empty-sandbox" {
				t.Fatalf("same-batch highlight opened %q", got)
			}
		})
	}
	for _, paste := range []string{"paste", "pasteAndMatchStyle", "shortcut"} {
		t.Run(paste, func(t *testing.T) {
			f := newCompositionField(t, "input")
			f.SetClipboard(">")
			if paste == "shortcut" {
				f.Key(ui.Cmd, ui.KeyV)
			} else {
				f.Command(paste)
			}
			if f.value.Peek() != "~/workspaces/back>" || f.state.CurrentPath() != "~/workspaces" {
				t.Fatalf("paste produced %q at %q", f.value, f.state.CurrentPath())
			}
		})
	}
}

func TestPathPickerStepUpWaitsForParentReceipt(t *testing.T) {
	fs := newFakeFS()
	fs.deferL = true
	state := pathpicker.NewState("~/workspaces/mila-ui/ui")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/mila-ui/ui/")
	view := newEnTester(t, func() {
		pathpicker.PathInput(value, state, pathpicker.InputOptions{Options: pathpicker.Options{
			OnLoadDirectory: fs.load(state),
		}})
	}, 660, 480)
	focusOmnibar(t, view)
	view.Key(0, ui.KeyEnd)
	view.Key(0, ui.KeyBackspace)
	if value.Peek() != "~/workspaces/mila-ui/" || len(fs.reqs) != 2 {
		t.Fatalf("step up path=%q, requests=%+v", value, fs.reqs)
	}
	old, parent := fs.reqs[0], fs.reqs[1]
	if fs.deliver(state, old) || state.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: parent.RequestID, Path: old.Path, Status: pathpicker.LoadReady,
	}) {
		t.Fatal("accepted a receipt for the exited directory")
	}
	view.Frame()
	if !fs.deliver(state, parent) {
		t.Fatal("parent receipt was rejected")
	}
	view.Frame()
	if got := state.SelectedPath(); got != old.Path {
		t.Fatalf("parent receipt highlighted %q, want %q", got, old.Path)
	}
	view.Key(0, ui.KeyBackspace)
	pending := fs.reqs[len(fs.reqs)-1]
	state.Close()
	if fs.deliver(state, pending) {
		t.Fatal("closed picker accepted a late parent receipt")
	}
}

func TestPathPickerRootAndNativeCaret(t *testing.T) {
	for raw, want := range map[string]string{
		"/": "", "~/": "~", "C:\\": "C:", "\\": "", "\\\\srv\\share\\": "\\\\srv\\share",
	} {
		t.Run(raw, func(t *testing.T) {
			state := pathpicker.NewState(raw)
			defer state.Close()
			value := ui.NewSignal(raw)
			view := newEnTester(t, func() {
				pathpicker.PathInput(value, state, pathpicker.InputOptions{})
			}, 660, 480)
			focusOmnibar(t, view)
			view.Key(0, ui.KeyEnd)
			view.Key(0, ui.KeyBackspace)
			if value.Peek() != want {
				t.Fatalf("root Backspace=%q, want %q", value, want)
			}
		})
	}
	for _, dismiss := range []bool{false, true} {
		f := newCompositionField(t, "input")
		if dismiss {
			f.Key(0, ui.KeyEscape)
		}
		f.Key(0, ui.KeyLeft)
		f.Key(0, ui.KeyRight)
		f.Key(ui.Shift, ui.KeyLeft)
		f.Type("e")
		if f.value.Peek() != "~/workspaces/bace" {
			t.Fatalf("caret editing with dismissed popup=%t produced %q", dismiss, f.value)
		}
	}
}

func TestPathPickerPathCompositionAndUndo(t *testing.T) {
	for _, text := range []string{"/", ">"} {
		f := newCompositionField(t, "input")
		f.batch(func() { f.Compose("ni", 2) }, func() { f.Type(text) })
		if f.value.Peek() != "~/workspaces/back"+text {
			t.Fatalf("composition commit %q drilled to %q", text, f.value)
		}
	}
	t.Run("end before commit", func(t *testing.T) {
		f := newCompositionField(t, "input")
		f.batch(func() { f.Compose("ni", 2) }, func() { f.Compose("", 0) }, func() { f.Type(">") })
		if f.value.Peek() != "~/workspaces/back>" {
			t.Fatalf("ended composition drilled to %q", f.value)
		}
		f.Key(0, ui.KeyBackspace)
		f.Type(">")
		if f.value.Peek() != "~/workspaces/backend-api/" {
			t.Fatalf("ordinary input after composition produced %q", f.value)
		}
	})
	f := newCompositionField(t, "input")
	f.batch(func() { f.Compose("e", 1) }, func() { f.Compose("", 0); f.Command("copy") })
	f.Key(0, ui.KeyTab)
	if f.value.Peek() != "~/workspaces/backend-api/" {
		t.Fatalf("command left stale composition state: %q", f.value)
	}
	for _, gesture := range []string{"continuous", "paused", "Tab"} {
		f := newCompositionField(t, "input")
		f.Key(ui.Cmd, ui.KeyA)
		f.Type("~/workspaces/")
		for _, ch := range "back" {
			f.Type(string(ch))
		}
		if gesture == "paused" {
			f.Advance(time.Second)
		}
		if gesture == "Tab" {
			f.Key(0, ui.KeyTab)
		} else {
			f.Type(">")
		}
		if f.value.Peek() != "~/workspaces/backend-api/" {
			t.Fatalf("drill produced %q", f.value)
		}
		f.Command("undo")
		want := "~/workspaces/"
		if gesture != "continuous" {
			want += "back"
		}
		if f.value.Peek() != want {
			t.Fatalf("Undo after %s = %q, want %q", gesture, f.value, want)
		}
	}
}

func TestPathInputCompositionCommitAcrossBuilds(t *testing.T) {
	for _, tc := range []struct {
		name, delimiter string
		mods            ui.Modifiers
		key             ui.Key
	}{{"greater", ">", ui.Shift, ui.KeyPeriod}, {"slash", "/", 0, ui.KeySlash}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompositionField(t, "input")
			f.Compose("ni", 2)
			f.Compose("", 0)
			f.Frame()
			f.Type(tc.delimiter)
			if want := "~/workspaces/back" + tc.delimiter; f.value.Peek() != want {
				t.Fatalf("composition committed %q, want %q", f.value, want)
			}
			f.Key(ui.Shift, ui.KeyLeft)
			f.Key(0, ui.KeyBackspace)
			f.KeyPress(tc.mods, tc.key)
			f.Type(tc.delimiter)
			f.KeyRelease(tc.mods, tc.key)
			if f.value.Peek() != "~/workspaces/backend-api/" {
				t.Fatalf("typed delimiter completed to %q", f.value)
			}
		})
	}
}
