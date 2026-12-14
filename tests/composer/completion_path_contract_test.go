package composer_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pathCompletionItem(id, label, path, category string) composer.CompletionItem {
	return composer.CompletionItem{ID: id, Label: label, ShortToken: path, Category: category, Trigger: composer.TriggerMention}
}

func newComposerPathField(t *testing.T) *completionInputTest {
	t.Helper()
	f := newCompletionInputTest(t)
	f.items = []composer.CompletionItem{
		pathCompletionItem("src", "src/", "src/", "folder"),
		pathCompletionItem("scripts", "scripts/", "scripts/", "folder"),
		pathCompletionItem("nested", "src/command/", "src/command/", "folder"),
		pathCompletionItem("go", "main.go", "src/main.go", "file"),
		pathCompletionItem("drive", "Workspaces", "D:\\Workspaces\\", "folder"),
		pathCompletionItem("drive-file", "README", "D:\\Workspaces\\README", "file"),
		pathCompletionItem("mixed", "Workspace", "F:/Workspace/", "folder"),
		pathCompletionItem("unc", "Shared folder", "\\\\srv\\share\\folder\\", "folder"),
		pathCompletionItem("relative", "Editor folder", "ui\\component\\", "folder"),
		pathCompletionItem("git", ".git/", ".git/", "folder"),
		pathCompletionItem("env", ".env", ".env", "file"),
		pathCompletionItem("config", "config", ".git/config", "file"),
		pathCompletionItem("hidden-child", ".index", ".git/.index", "file"),
		{ID: "session", Label: "session", Category: "folder", Trigger: composer.TriggerEntity},
	}
	f.publish()
	click(t, f.Harness, "Message composer")
	return f
}

func TestComposerTypedPathNavigation(t *testing.T) {
	for _, tt := range []struct {
		name, initial, typed, want string
		key                        ui.Key
	}{
		{"slash", "@sr", "/", "@src/", 0},
		{"greater", "@sr", ">", "@src/", 0},
		{"multiline slash", "@sr\nnext", "/", "@src/\nnext", ui.KeyUp},
		{"multiline greater", "@sr\nnext", ">", "@src/\nnext", ui.KeyUp},
		{"middle stays literal", "@src", "/", "@sr/c", ui.KeyLeft},
		{"two-character edit", "@sr", "x/", "@srx/", 0},
		{"empty highlight", "@", ">", "@>", 0},
		{"dismissed", "@sr", ">", "@sr>", ui.KeyEscape},
		{"file", "@main.go", ">", "@main.go>", 0},
		{"entity", "#session", ">", "#session>", 0},
		{"drive folder", "@d:\\work", "\\", "@D:\\Workspaces\\", 0},
		{"mixed separators", "@f:/work", "/", "@F:\\Workspace\\", 0},
		{"unc", "@\\\\srv\\share\\fol", "\\", "@\\\\srv\\share\\folder\\", 0},
		{"relative Windows", "@ui\\comp", "\\", "@ui\\component\\", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newComposerPathField(t)
			f.Type(tt.initial)
			if tt.key != 0 {
				f.Key(0, tt.key)
				if tt.key == ui.KeyUp {
					f.Key(0, ui.KeyEnd)
				}
			}
			f.Type(tt.typed)
			if f.state.Text != tt.want || len(f.state.References()) != 0 {
				t.Fatalf("draft=%q refs=%v, want %q without refs", f.state.Text, f.state.References(), tt.want)
			}
		})
	}
}

func TestComposerDriveRootWithHighlightedFolder(t *testing.T) {
	for _, tt := range []struct{ prefix, separator string }{{"@d:", "\\"}, {"@f:", "/"}} {
		t.Run(tt.prefix, func(t *testing.T) {
			f := newComposerPathField(t)
			f.opts.Completion.MentionCategoryPrefixes = map[string]string{"d": "folder", "f": "folder"}
			f.items = []composer.CompletionItem{
				pathCompletionItem("folder", "Workspaces", "D:\\Workspaces\\", "folder"),
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type(tt.prefix)
			f.Key(0, ui.KeyDown)
			if row, ok := f.AccessNamed("Workspaces"); !ok || !row.Selected {
				t.Fatalf("folder is not highlighted: %+v", row)
			}
			f.Type(tt.separator)
			if want := tt.prefix + tt.separator; f.state.Text != want {
				t.Fatalf("draft=%q, want %q", f.state.Text, want)
			}
		})
	}
}

func TestComposerCurrentDirectoryMatches(t *testing.T) {
	for _, sep := range []string{"/", "\\"} {
		t.Run(sep, func(t *testing.T) {
			f := newComposerPathField(t)
			f.items = []composer.CompletionItem{
				pathCompletionItem("folder", "src", "."+sep+"src"+sep, "folder"),
				pathCompletionItem("file", "main.go", "."+sep+"main.go", "file"),
				pathCompletionItem("nested", "nested.go", "."+sep+"src"+sep+"nested.go", "file"),
				pathCompletionItem("absolute", "outside.go", "/outside.go", "file"),
				pathCompletionItem("parent", "parent.go", ".."+sep+"parent.go", "file"),
			}
			f.publish()
			f.Type("@." + sep)
			for _, label := range []string{"src", "main.go"} {
				if _, ok := f.AccessNamed(label); !ok {
					t.Errorf("current directory omits %q", label)
				}
			}
			for _, label := range []string{"nested.go", "outside.go", "parent.go"} {
				if _, ok := f.AccessNamed(label); ok {
					t.Errorf("current directory includes %q", label)
				}
			}
		})
	}
}

func TestComposerPathInputBatchAndPaste(t *testing.T) {
	t.Run("fresh highlight", func(t *testing.T) {
		f := newComposerPathField(t)
		f.Type("@")
		f.batch(func() { f.Key(0, ui.KeyDown) }, func() { f.Type(">") })
		if f.state.Text != "@scripts/" {
			t.Fatalf("batched selection drilled into %q", f.state.Text)
		}
	})
	for _, paste := range []string{"paste", "pasteAndMatchStyle", "shortcut"} {
		t.Run(paste, func(t *testing.T) {
			f := newComposerPathField(t)
			hostPastes := 0
			f.opts.Attachments.Enabled = prop.True
			f.remount()
			f.editor.OnPaste(func(string) bool { hostPastes++; return false })
			click(t, f.Harness, "Message composer")
			f.Type("@sr")
			f.SetClipboard(">")
			if paste == "shortcut" {
				f.Key(ui.Cmd, ui.KeyV)
			} else {
				f.Command(paste)
			}
			if f.state.Text != "@sr>" || hostPastes != 1 {
				t.Fatalf("paste produced %q, host called %d times", f.state.Text, hostPastes)
			}
		})
	}
}

func TestComposerPathUndo(t *testing.T) {
	for _, tt := range []struct {
		name, undo string
		pause      time.Duration
		tab        bool
	}{
		{"continuous", "", 0, false},
		{"paused", "@sr", time.Second, false},
		{"Tab", "@sr", 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newComposerPathField(t)
			f.Type("@")
			f.Type("s")
			f.Type("r")
			f.Advance(tt.pause)
			if tt.tab {
				f.Key(0, ui.KeyTab)
			} else {
				f.Type(">")
			}
			if f.state.Text != "@src/" {
				t.Fatalf("drill produced %q", f.state.Text)
			}
			f.Command("undo")
			if f.state.Text != tt.undo {
				t.Fatalf("Undo produced %q, want %q", f.state.Text, tt.undo)
			}
			f.Command("redo")
			if f.state.Text != "@src/" {
				t.Fatalf("Redo produced %q", f.state.Text)
			}
		})
	}
}

func TestComposerPathStepUpAndCaret(t *testing.T) {
	t.Run("select exited folder", func(t *testing.T) {
		f := newComposerPathField(t)
		f.Type("@src/command/")
		f.Key(0, ui.KeyBackspace)
		row, ok := f.AccessNamed("src/command/")
		if f.state.Text != "@src/" || !ok || !row.Selected {
			t.Fatalf("parent=%q, exited folder=%+v", f.state.Text, row)
		}
		f.Key(0, ui.KeyBackspace)
		if f.state.Text != "@" {
			t.Fatalf("relative root=%q", f.state.Text)
		}
		f.Key(0, ui.KeyBackspace)
		if f.state.Text != "" {
			t.Fatalf("native Backspace at empty trigger=%q", f.state.Text)
		}
	})
	for raw, want := range map[string]string{
		"@d:src/": "@d:", "@d:": "@d", "@/": "@", "@~/": "@~",
		"@D:\\": "@D:", "@\\": "@", "@\\\\srv\\share\\": "@\\\\srv\\share",
	} {
		t.Run(raw, func(t *testing.T) {
			f := newComposerPathField(t)
			f.Type(raw)
			f.Key(0, ui.KeyBackspace)
			if f.state.Text != want {
				t.Fatalf("Backspace=%q, want %q", f.state.Text, want)
			}
		})
	}
	for _, closePopup := range []bool{false, true} {
		f := newComposerPathField(t)
		f.Type("@sr\nnext")
		f.Key(0, ui.KeyUp)
		f.Key(0, ui.KeyEnd)
		if closePopup {
			f.Key(0, ui.KeyEscape)
		}
		f.Key(0, ui.KeyLeft)
		f.Key(0, ui.KeyRight)
		f.Key(ui.Shift, ui.KeyLeft)
		f.Type("x")
		if f.state.Text != "@sx\nnext" {
			t.Fatalf("caret editing with dismissed popup=%t produced %q", closePopup, f.state.Text)
		}
	}
}

func TestComposerPathHiddenLeaves(t *testing.T) {
	f := newComposerPathField(t)
	f.Type("@")
	if _, ok := f.AccessNamed(".git/"); ok {
		t.Fatal("default matches contain a hidden folder")
	}
	f.Type(".")
	if _, ok := f.AccessNamed(".git/"); !ok {
		t.Fatal("leading dot did not reveal folder")
	}
	f.Type("git/")
	if _, ok := f.AccessNamed("config"); !ok {
		t.Fatal("hidden ancestor suppressed a visible child")
	}
	if _, ok := f.AccessNamed(".index"); ok {
		t.Fatal("hidden child shown without an explicit preference")
	}
	f.opts.Completion.ShowHidden = true
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(0, ui.KeyEnd)
	if _, ok := f.AccessNamed(".index"); !ok {
		t.Fatal("ShowHidden did not reveal hidden child")
	}
	f.opts.Completion.ShowHidden = false
	f.query = func(composer.TriggerKind, string) []composer.CompletionItem {
		return []composer.CompletionItem{pathCompletionItem("private", ".private", ".git/.private", "file")}
	}
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(0, ui.KeyEnd)
	if _, ok := f.AccessNamed(".private"); !ok {
		t.Fatal("explicit provider result lost to static dotfile filtering")
	}
}

func TestComposerPathComposition(t *testing.T) {
	for _, text := range []string{"/", ">"} {
		f := newComposerPathField(t)
		f.Type("@sr")
		f.batch(func() { f.Compose("ni", 2) }, func() { f.Type(text) })
		if f.state.Text != "@sr"+text {
			t.Fatalf("composition commit %q drilled to %q", text, f.state.Text)
		}
	}
	t.Run("end before commit", func(t *testing.T) {
		f := newComposerPathField(t)
		f.Type("@sr")
		f.batch(func() { f.Compose("ni", 2) }, func() { f.Compose("", 0) }, func() { f.Type(">") })
		if f.state.Text != "@sr>" {
			t.Fatalf("ended composition drilled to %q", f.state.Text)
		}
		f.Key(0, ui.KeyBackspace)
		f.Type(">")
		if f.state.Text != "@src/" {
			t.Fatalf("ordinary input after composition produced %q", f.state.Text)
		}
	})
	f := newComposerPathField(t)
	f.Type("@s")
	f.batch(func() { f.Compose("r", 1) }, func() { f.Command("copy") })
	f.Key(0, ui.KeyTab)
	if f.state.Text != "@src/" {
		t.Fatalf("command left stale composition state: %q", f.state.Text)
	}
}

func TestComposerPathIconTint(t *testing.T) {
	f := newComposerPathField(t)
	f.SetPreferences(ui.Preferences{ReduceMotion: true})
	f.Type("@sr")
	snapshot := func(tint theme.Tint) []byte {
		f.opts.TagTint = tint
		f.remount()
		click(t, f.Harness, "Message composer")
		f.Key(0, ui.KeyEnd)
		return bytes.Clone(f.Image().Pix)
	}
	mono, def, vivid := snapshot(theme.TintPercent(0)), snapshot(theme.Tint{}), snapshot(theme.TintPercent(100))
	if bytes.Equal(mono, def) || bytes.Equal(def, vivid) || bytes.Equal(mono, vivid) {
		t.Fatal("path icons did not distinguish monochrome, default and full tint")
	}
	shape := func(wantActive bool) []byte {
		row, ok := f.AccessNamed("src/")
		if !ok || row.Selected != wantActive {
			t.Fatalf("active=%t, src row=%+v", wantActive, row)
		}
		img := f.Image()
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
	open := shape(true)
	f.Key(0, ui.KeyDown)
	closed := shape(false)
	if bytes.Equal(open, closed) {
		t.Fatal("highlight did not change the folder glyph")
	}
}

func TestDirectoryOrderKeepsEqualFoldedLabelsAndQueryOrder(t *testing.T) {
	items := []composer.CompletionItem{
		pathCompletionItem("dup", "Ärger", "src/first", "file"),
		pathCompletionItem("z", "Zulu", "src/last", "file"),
		pathCompletionItem("dup", "ärger", "src/second", "file"),
		pathCompletionItem("folder", "Zoo/", "src/Zoo/", "folder"),
		pathCompletionItem("dup", "ÄRGER", "src/top", "file"),
	}
	items[4].RecentRank = 1
	for _, tc := range []struct {
		name    string
		want    []int
		dynamic bool
	}{
		{name: "static", want: []int{3, 1, 4, 0, 2}},
		{name: "query", want: []int{0, 1, 2, 3, 4}, dynamic: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.items = items
			if tc.dynamic {
				f.query = func(composer.TriggerKind, string) []composer.CompletionItem { return items }
			}
			var selected string
			f.onSelect = func(ref composer.Reference) { selected = ref.FullToken }
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type("@src/")
			for i, idx := range tc.want {
				if i > 0 {
					f.Key(0, ui.KeyDown)
				}
				row, ok := f.AccessByRole(ui.RoleButton, items[idx].Label)
				if !ok || !row.Selected {
					t.Fatalf("row %d: want selected %q, got %+v", i, items[idx].Label, row)
				}
			}
			last := items[tc.want[len(tc.want)-1]]
			f.Key(0, ui.KeyEnter)
			if selected != "@"+last.ShortToken {
				t.Fatalf("selected full token %q, want @%s", selected, last.ShortToken)
			}
		})
	}
}

func TestDirectoryFoldMatchesASCIIAndUnicodeEquivalently(t *testing.T) {
	items := []composer.CompletionItem{
		pathCompletionItem("u1", "Äpfel.txt", "Übung/Äpfel.txt", "file"),
		pathCompletionItem("u2", "äpfel.go", "übung/äpfel.go", "file"),
		pathCompletionItem("a1", "Alpha-0002.go", "Übung/Alpha-0002.go", "file"),
		pathCompletionItem("a2", "alpha-0001.go", "übung/alpha-0001.go", "file"),
		pathCompletionItem("w1", "WinLeaf.go", `C:\Work\Sub\WinLeaf.go`, "file"),
		pathCompletionItem("w2", "winleaf-a.go", `c:\work\sub\winleaf-a.go`, "file"),
	}
	t.Run("unicode_dir_prefix_and_mixed_sort", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.items = items
		f.publish()
		click(t, f.Harness, "Message composer")
		f.Type("@ÜBUNG/")
		// Expected order: alpha-0001.go, Alpha-0002.go, äpfel.go, Äpfel.txt
		want := []string{"alpha-0001.go", "Alpha-0002.go", "äpfel.go", "Äpfel.txt"}
		for i, label := range want {
			if i > 0 {
				f.Key(0, ui.KeyDown)
			}
			row, ok := f.AccessByRole(ui.RoleButton, label)
			if !ok || !row.Selected {
				t.Fatalf("row %d: want selected %q, got %+v", i, label, row)
			}
		}
	})
	t.Run("windows_dir_prefix_fold", func(t *testing.T) {
		f := newCompletionInputTest(t)
		f.items = items
		f.publish()
		click(t, f.Harness, "Message composer")
		f.Type(`@C:\WORK\SUB\`)
		want := []string{"winleaf-a.go", "WinLeaf.go"}
		for i, label := range want {
			if i > 0 {
				f.Key(0, ui.KeyDown)
			}
			row, ok := f.AccessByRole(ui.RoleButton, label)
			if !ok || !row.Selected {
				t.Fatalf("row %d: want selected %q, got %+v", i, label, row)
			}
		}
	})
}
