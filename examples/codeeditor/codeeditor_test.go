package codeeditorexamples_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	codeeditorexamples "github.com/mira-lake/mila-ui/examples/codeeditor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sampleGo = `package sample

// Greet returns a greeting.
func Greet(name string) string {
	if name == "" {
		return "Hello, world"
	}
	return "Hello, " + name
}
`

const sampleMatches = "const first = \"item\";\nconst second = \"item\";\nconst third = \"item\";\n"

func focusEditor(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing editor %q", label)
	}
	pt := ui.Point{X: info.Bounds.X + 40, Y: info.Bounds.Y + 20}
	tt.Press(pt, 0)
	tt.Release(pt)
}

func TestCodeEditor01Through07Smoke(t *testing.T) {
	t.Run("CodeEditor-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor01(view)
			})
		}, 960, 640)
		defer tt.Close()
		focusEditor(t, tt, "greet.go")
		tt.Key(ui.Ctrl, ui.KeyHome)
		tt.Type("// edit\n")
		if !strings.HasPrefix(view.Buffer.String(), "// edit\n") {
			t.Fatalf("CodeEditor-01 did not accept edit: %q", view.Buffer.String())
		}
	})

	t.Run("CodeEditor-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		view.ReadOnly = true
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor02(view)
			})
		}, 960, 640)
		defer tt.Close()
		info, ok := tt.AccessByRole(ui.RoleTextField, "greet.go")
		if !ok || !info.ReadOnly {
			t.Fatalf("CodeEditor-02 expected read-only editor: %+v", info)
		}
	})

	t.Run("CodeEditor-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleMatches, "typescript")
		view.SoftWrap = true
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor03(view)
			})
		}, 960, 640)
		defer tt.Close()
		if !view.SoftWrap {
			t.Fatal("CodeEditor-03 lost SoftWrap")
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "report.tsx"); !ok {
			t.Fatal("missing CodeEditor-03 editor")
		}
	})

	t.Run("CodeEditor-04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		view.LineNumbers = editor.LineNumbersRelative
		view.Whitespace = editor.WhitespaceAll
		view.WrapGuides = []int{40, 80}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor04(view)
			})
		}, 960, 640)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "greet.go"); !ok {
			t.Fatal("missing CodeEditor-04 editor")
		}
	})

	t.Run("CodeEditor-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor05(view)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		if err := tt.Click("Find in code"); err != nil {
			t.Fatalf("click Find in code: %v", err)
		}
		if _, ok := tt.Find("Find text"); !ok {
			t.Fatal("CodeEditor-05 find panel did not open")
		}
	})

	t.Run("CodeEditor-06", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		source := "// 表格\n" + sampleMatches
		view := codeeditorexamples.NewState(source, "typescript")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor06(view)
			})
		}, 960, 640)
		defer tt.Close()
		selectItems := func() {
			t.Helper()
			if err := tt.Click(`Select all "item"`); err != nil {
				t.Fatal(err)
			}
		}
		tt.UseScreenReader()
		selectItems()
		tt.Type("value")
		want := strings.ReplaceAll(source, "item", "value")
		if got := view.Buffer.String(); got != want {
			t.Fatalf("multi-cursor edit = %q, want %q", got, want)
		}
		tt.Key(ui.Shift, ui.KeyLeft)
		selections := view.Selections()
		if got := view.SelectedText(); got != "e\ne\ne" {
			t.Fatalf("selected text before miss = %q", got)
		}
		const message = `No matches for "item".`
		if got := tt.Announcements(); slices.Contains(got, message) {
			t.Fatalf("successful edit announced a miss: %v", got)
		}
		for attempt := 1; attempt <= 2; attempt++ {
			selectItems()
			if got := tt.Announcements(); !slices.Equal(got, []string{message}) {
				t.Fatalf("miss %d announced %v, want %q once", attempt, got, message)
			}
		}
		if got := view.Selections(); !slices.Equal(got, selections) || view.Buffer.String() != want {
			t.Fatalf("miss changed selections or text: %v, %q", got, view.Buffer.String())
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, message); !ok {
			t.Fatal("missing no-match feedback")
		}
		tt.Key(ui.Cmd, ui.KeyZ)
		if got := view.Buffer.String(); got != source || tt.HasExactText(message) {
			t.Fatalf("undo did not restore matches and clear feedback: %q", got)
		}
		selectItems()
		if got := view.SelectedText(); got != "item\nitem\nitem" {
			t.Fatalf("selected text after undo = %q", got)
		}
		tt.Key(0, ui.KeyEscape)
		if got := view.Selections(); len(got) != 1 {
			t.Fatalf("Escape left multiple selections: %v", got)
		}
		if got := tt.Announcements(); slices.Contains(got, message) {
			t.Fatalf("restoring matches repeated the miss: %v", got)
		}
	})

	t.Run("CodeEditor-07", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor07(view)
			})
		}, 960, 640)
		defer tt.Close()
		if err := tt.Click("Fold Greet"); err != nil {
			t.Fatalf("click Fold Greet: %v", err)
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "greet.go"); !ok {
			t.Fatal("missing CodeEditor-07 editor")
		}
	})
}

func TestCodeEditor06MissOnBufferChange(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	view := codeeditorexamples.NewState("row", "typescript")
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		codeeditorexamples.CodeEditor06(view)
	}, 960, 640)
	defer tt.Close()

	focusEditor(t, tt, "report.tsx")
	tt.Key(ui.Cmd, ui.KeyA)
	if err := tt.Click(`Select all "item"`); err != nil {
		t.Fatal(err)
	}
	const message = `No matches for "item".`
	if view.SelectedText() != "row" || !tt.HasExactText(message) {
		t.Fatal("expected a miss with the current selection intact")
	}

	// The new buffer resets the selection, notifying the mounted editor.
	replacement := editor.NewBuffer("item")
	if replacement.Version() != view.Buffer.Version() {
		t.Fatal("expected buffers with the same text version")
	}
	view.Buffer = replacement
	view.Refresh()
	tt.Frame()
	if tt.HasExactText(message) {
		t.Fatal("replacement buffer inherited the previous miss")
	}
}

func TestCodeEditor08Through13Smoke(t *testing.T) {
	t.Run("CodeEditor-08", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		firstItems := []editor.Completion{{Label: "Println"}, {Label: "Printf"}, {Label: "Print"}}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor08(view, func() []editor.Completion { return firstItems })
			})
		}, 960, 640)
		focusEditor(t, tt, "greet.go")
		view.Select(0, 0)
		tt.Frame()
		tt.Key(ui.Ctrl, ui.KeySpace)
		if !tt.HasText("Println") {
			tt.Close()
			t.Fatal("CodeEditor-08 completion popup did not show host items")
		}
		tt.Key(0, ui.KeyEnter)
		if !strings.HasPrefix(view.Buffer.String(), "Println") {
			tt.Close()
			t.Fatalf("CodeEditor-08 completion did not insert candidate: %q", view.Buffer.String())
		}
		tt.Close()

		// Reusing the same view with a new candidate set serves updated items without stale retention.
		secondItems := []editor.Completion{{Label: "Sprintf"}}
		tt2 := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor08(view, func() []editor.Completion { return secondItems })
			})
		}, 960, 640)
		focusEditor(t, tt2, "greet.go")
		view.Select(0, 0)
		tt2.Frame()
		tt2.Key(ui.Ctrl, ui.KeySpace)
		if !tt2.HasText("Sprintf") || tt2.HasText("Println") {
			tt2.Close()
			t.Fatalf("reused CodeEditor-08 served stale completions: %v", tt2.Texts())
		}
		tt2.Close()

		// Existing caller-owned view.OnCompletion handler must be preserved.
		callerCalled := false
		view.OnCompletion = func(request editor.CompletionRequest) {
			callerCalled = true
			view.ShowCompletions(request.Offset-len(request.Prefix), []editor.Completion{{Label: "CustomItem"}})
		}
		tt3 := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor08(view, func() []editor.Completion { return secondItems })
			})
		}, 960, 640)
		defer tt3.Close()
		focusEditor(t, tt3, "greet.go")
		view.Select(0, 0)
		tt3.Frame()
		tt3.Key(ui.Ctrl, ui.KeySpace)
		if !callerCalled || !tt3.HasText("CustomItem") {
			t.Fatalf("CodeEditor-08 overwrote caller OnCompletion: called=%v texts=%v", callerCalled, tt3.Texts())
		}
	})

	t.Run("CodeEditor-09", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		view := codeeditorexamples.NewState(sampleGo, "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor09(view)
			})
		}, 960, 640)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "playground.go"); !ok {
			t.Fatal("missing CodeEditor-09 editor")
		}
	})

	t.Run("CodeEditor-10", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &codeeditorexamples.TabbedModel{
			SelectedID: ui.NewSignal("main"),
			MainView:   codeeditorexamples.NewState(sampleGo, "go"),
			ConfigView: codeeditorexamples.NewState("{\n  \"enabled\": true\n}\n", "json"),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor10(model)
			})
		}, 960, 640)
		defer tt.Close()
		if err := tt.Click("config.json"); err != nil {
			t.Fatalf("click config.json tab: %v", err)
		}
		if model.SelectedID.Peek() != "config" {
			t.Fatalf("selected tab = %q, want config", model.SelectedID.Peek())
		}
	})

	t.Run("CodeEditor-11", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		left := codeeditorexamples.NewState(sampleGo, "go")
		right := &editor.State{
			Buffer:          left.Buffer,
			LineNumbers:     editor.LineNumbersOn,
			KeepScrollbars:  true,
			NoScrollPastEnd: true,
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor11(left, right)
			})
		}, 960, 640)
		defer tt.Close()
		focusEditor(t, tt, "shared-1.go")
		tt.Key(ui.Ctrl, ui.KeyHome)
		tt.Type("// synced\n")
		if !strings.HasPrefix(right.Buffer.String(), "// synced\n") {
			t.Fatal("CodeEditor-11 edit did not synchronize across shared buffer")
		}
	})

	t.Run("CodeEditor-12", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		ref := filetree.FileRef{Root: "/demo", Path: "/demo/main.go"}
		doc := codeeditor.NewFileDocument(ref)
		defer doc.Close()
		doc.ApplyRead(doc.BeginRead(), codeeditor.FileSnapshot{
			Ref:      ref,
			Version:  "v1",
			Text:     sampleGo,
			Language: "go",
			Encoding: "UTF-8",
			Kind:     "code",
			State:    codeeditor.FileComplete,
			Writable: true,
		})
		savedVersion := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor12(doc, func(frozen codeeditor.FileSave, done func(codeeditor.FileSaveReply)) {
					savedVersion = frozen.Version
					done(codeeditor.FileSaveReply{State: status.Confirmed, Version: "v2"})
				})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		focusEditor(t, tt, "main.go")
		tt.Key(ui.Ctrl, ui.KeyHome)
		tt.Type("// saved\n")
		if err := tt.Click("Save edited text"); err != nil {
			t.Fatalf("click Save edited text: %v", err)
		}
		tt.Frame()
		if savedVersion != "v1" || doc.Disk.Version != "v2" || doc.Dirty() {
			t.Fatalf("save did not confirm: base=%q disk=%q dirty=%v", savedVersion, doc.Disk.Version, doc.Dirty())
		}
	})

	t.Run("CodeEditor-13", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var b strings.Builder
		for i := 1; i <= 10000; i++ {
			fmt.Fprintf(&b, "export const item%05d = \"value%05d\";\n", i, i)
		}
		view := codeeditorexamples.NewState(b.String(), "typescript")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeeditorexamples.CodeEditor13(view)
			})
		}, 960, 640)
		defer tt.Close()
		if err := tt.Click("Jump to line 10,000"); err != nil {
			t.Fatalf("click jump: %v", err)
		}
		if view.ScrollY() <= 0 {
			t.Fatal("CodeEditor-13 did not scroll to the end")
		}
	})
}
