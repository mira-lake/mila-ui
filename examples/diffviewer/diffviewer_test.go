package diffviewerexamples_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	diffviewerexamples "github.com/mira-lake/mila-ui/examples/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const oldConfig = `package config

type Options struct {
	Name    string
	Timeout int
}

func Default() Options {
	return Options{
		Name:    "preview",
		Timeout: 10,
	}
}

func Enabled() bool {
	return false
}
`

var newConfig = strings.ReplaceAll(strings.ReplaceAll(oldConfig, "Timeout: 10", "Timeout: 30"), "return false", "return true")

const samplePatch = "diff --git a/config.go b/config.go\n--- a/config.go\n+++ b/config.go\n@@ -41,3 +41,4 @@ func config()\n func config() {\n-    timeout := 10\n+    timeout := 30\n+    retry := true\n }\n"

func TestDiffViewer01Through07Smoke(t *testing.T) {
	cases := []struct {
		name      string
		configure func(*editor.DiffState)
		mount     func(*editor.DiffState)
	}{
		{"DiffViewer-01", func(*editor.DiffState) {}, diffviewerexamples.DiffViewer01},
		{"DiffViewer-02", func(d *editor.DiffState) {
			d.Layout = editor.DiffUnified
			d.Indicators = editor.DiffClassic
		}, diffviewerexamples.DiffViewer02},
		{"DiffViewer-03", func(d *editor.DiffState) {
			d.Inline = editor.DiffInlineChar
		}, diffviewerexamples.DiffViewer03},
		{"DiffViewer-04", func(d *editor.DiffState) {
			d.ContextLines = 2
			d.ExpansionLines = 10
		}, diffviewerexamples.DiffViewer04},
		{"DiffViewer-05", func(d *editor.DiffState) {
			d.Wrap = true
		}, diffviewerexamples.DiffViewer05},
		{"DiffViewer-06", func(d *editor.DiffState) {
			d.Editable = true
		}, diffviewerexamples.DiffViewer06},
		{"DiffViewer-07", func(d *editor.DiffState) {
			d.Editable = true
			d.HunkActions = true
		}, diffviewerexamples.DiffViewer07},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			state := diffviewerexamples.NewDiffState(oldConfig, newConfig, "go")
			tc.configure(state)
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(state)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")

			if _, ok := tt.AccessByRole(ui.RoleTextField, "New text"); !ok {
				t.Fatalf("%s: missing New text pane", tc.name)
			}
		})
	}
}

func TestDiffViewer08Through12Smoke(t *testing.T) {
	t.Run("DiffViewer-08", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		state := diffviewerexamples.NewDiffState(oldConfig, newConfig, "go")
		selected := false
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer08(state, func(editor.DiffLineRange) { selected = true })
			})
		}, 960, 640)
		defer tt.Close()
		if !state.LineSelection || state.OnLineSelection == nil {
			t.Fatal("DiffViewer-08 did not wire line selection")
		}
		state.OnLineSelection(editor.DiffLineRange{Side: editor.DiffNew, Start: 10, End: 10})
		if !selected {
			t.Fatal("DiffViewer-08 OnLineSelection did not invoke host callback")
		}
	})

	t.Run("DiffViewer-09", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := diffviewerexamples.NewAnnotationModel(oldConfig, newConfig)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer09(model)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Comment draft"); err != nil {
			t.Fatalf("click Comment draft: %v", err)
		}
		tt.Type("Looks good")
		if got := model.Drafts["1:10"].Peek(); got != "Looks good" {
			t.Fatalf("draft = %q, want Looks good", got)
		}
	})

	t.Run("DiffViewer-10", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		state := diffviewerexamples.NewDiffState(oldConfig, newConfig, "go")
		gotDoc := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer10(state, "doc-1", func(docID string, _ editor.DiffHunk, _, _ uint64) {
					gotDoc = docID
				})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		delLine, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
		if !ok {
			t.Fatal("missing changed deletion line")
		}
		tt.MoveTo(ui.Point{X: delLine.Bounds.X + 40, Y: delLine.Bounds.Y + delLine.Bounds.H/2})
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "Request review")
		if !ok {
			t.Fatal("hovering hunk did not reveal Request review")
		}
		tt.ClickAt(btn.Bounds.Center())
		if gotDoc != "doc-1" {
			t.Fatalf("review docID = %q, want doc-1", gotDoc)
		}
	})

	t.Run("DiffViewer-11", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		comparison := diffviewerexamples.NewDiffState(oldConfig, newConfig, "go")
		comparison.Editable = true
		editing := &editor.State{
			Buffer:          comparison.New,
			KeepScrollbars:  true,
			NoScrollPastEnd: true,
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer11(comparison, editing)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		ed, ok := tt.AccessByRole(ui.RoleTextField, "config.go")
		if !ok {
			t.Fatal("missing shared code editor")
		}
		pt := ui.Point{X: ed.Bounds.X + 40, Y: ed.Bounds.Y + 20}
		tt.Press(pt, 0)
		tt.Release(pt)
		tt.Key(ui.Ctrl, ui.KeyHome)
		tt.Type("// shared\n")
		if !strings.HasPrefix(comparison.New.String(), "// shared\n") {
			t.Fatal("shared editor edit did not update diff viewer New buffer")
		}
	})

	t.Run("DiffViewer-12", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		state := diffviewerexamples.NewDiffState(oldConfig, newConfig, "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer12(state)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		if _, ok := tt.AccessByRole(ui.RoleTextField, "New text"); !ok {
			t.Fatal("missing DiffViewer-12 viewer")
		}
	})
}

func TestDiffViewer13Through16Smoke(t *testing.T) {
	t.Run("DiffViewer-13", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		state := &editor.DiffState{KeepScrollbars: true}
		var patchErr error
		nonText := false
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer13(
					state,
					samplePatch,
					func(err error) { patchErr = err },
					func([]editor.FilePatch) { nonText = true },
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if patchErr != nil || nonText {
			t.Fatalf("unexpected patch failure: err=%v nonText=%v", patchErr, nonText)
		}
		if !tt.HasText("@@ -41,3 +41,4 @@ func config()") {
			t.Fatal("DiffViewer-13 did not preserve patch hunk coordinates")
		}
	})

	t.Run("DiffViewer-14", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		added := diffviewerexamples.NewDiffState("", "package added\n\nconst Ready = true\n", "go")
		deleted := diffviewerexamples.NewDiffState("package deleted\n\nconst Legacy = true\n", "", "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer14(added, deleted)
			})
		}, 960, 640)
		defer tt.Close()
		if !tt.HasText("added.go") || !tt.HasText("deleted.go") {
			t.Fatal("DiffViewer-14 missing added/deleted headers")
		}
	})

	t.Run("DiffViewer-15", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		unchanged := diffviewerexamples.NewDiffState(oldConfig, oldConfig, "go")
		empty := diffviewerexamples.NewDiffState("", "", "go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer15(unchanged, empty)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		if !tt.HasText("unchanged.go") || !tt.HasText("Empty file") {
			t.Fatal("DiffViewer-15 missing unchanged/empty views")
		}
	})

	t.Run("DiffViewer-16", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var b strings.Builder
		for i := 1; i <= 10000; i++ {
			fmt.Fprintf(&b, "var item%05d = %d\n", i, i)
		}
		oldLarge := b.String()
		newLarge := strings.ReplaceAll(
			strings.ReplaceAll(
				strings.ReplaceAll(oldLarge, "item00008 = 8", "item00008 = 80"),
				"item00050 = 50", "item00050 = 500",
			),
			"item09997 = 9997", "item09997 = -1",
		)
		state := diffviewerexamples.NewDiffState(oldLarge, newLarge, "go")
		if len(state.Hunks()) != 3 {
			t.Fatalf("large fixture hunks = %d, want 3", len(state.Hunks()))
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				diffviewerexamples.DiffViewer16(state)
			})
		}, 960, 640)
		defer tt.Close()
		if err := tt.Click("Jump to last hunk"); err != nil {
			t.Fatalf("click Jump to last hunk: %v", err)
		}
		tt.Frame()
		if state.ScrollY() <= 0 {
			t.Fatalf("DiffViewer-16 did not scroll to final hunk: hunks=%d scrollY=%v viewH=%v", len(state.Hunks()), state.ScrollY(), state.ViewportHeight())
		}
	})
}
