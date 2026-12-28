package diffviewerexamples_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"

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

		if err := tt.Click("Comment draft · New line 11"); err != nil {
			t.Fatalf("click Comment draft: %v", err)
		}
		tt.Type("Looks good")
		if got := model.Drafts["1:10"].Peek(); got != "Looks good" {
			t.Fatalf("draft = %q, want Looks good", got)
		}
		if err := tt.Click("Unified view"); err != nil {
			t.Fatal(err)
		}
		row, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
		if !ok || model.Comparison.OnGutterButton != nil {
			t.Fatal("expected a selectable deletion without a new-side gutter action")
		}
		point := ui.Point{X: row.Bounds.X - 14, Y: row.Bounds.Center().Y}
		tt.ClickAt(point)
		for range 2 {
			if err := tt.Click("Line numbers"); err != nil {
				t.Fatal(err)
			}
			if _, selected := model.Comparison.SelectedLines(); selected {
				t.Fatal("a hidden line number retained a comment target")
			}
		}
		tt.ClickAt(point)
		if err := tt.Click("Comment · Old line 11"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Focused("Comment draft · Old line 11") {
			t.Fatal("the old line draft did not take focus")
		}
		tt.Type("Why 10?")
		if len(model.Drafts) != 2 || model.Drafts["0:10"].Peek() != "Why 10?" || model.Drafts["1:10"].Peek() != "Looks good" {
			t.Fatal("comments on the two sides of line 11 must stay independent")
		}
		if err := tt.Click("Unified view"); err != nil {
			t.Fatal(err)
		}
		if model.Comparison.OnGutterButton == nil || !tt.HasExactText("Old line 11 · Local draft") ||
			!tt.HasExactText("New line 11 · Local draft") {
			t.Fatal("split view lost its gutter action or side-specific headings")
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

func TestDiffViewerCommentTargets(t *testing.T) {
	setup := func(t *testing.T) (*ui.Tester, *diffviewerexamples.AnnotationModel) {
		ui.TakeTurn(t)
		model := diffviewerexamples.NewAnnotationModel(oldConfig, newConfig)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			diffviewerexamples.DiffViewer09(model)
		}, 960, 640)
		t.Cleanup(tt.Close)
		tt.SetLocale("en")
		return tt, model
	}
	click := func(t *testing.T, tt *ui.Tester, label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	selectOld := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
		if !ok || row.Offscreen {
			t.Fatal("missing deletion")
		}
		tt.ClickAt(ui.Point{X: row.Bounds.X - 14, Y: row.Bounds.Center().Y})
		if _, ok := tt.AccessByRole(ui.RoleButton, "Comment · Old line 11"); !ok {
			t.Fatal("expected a comment action for the deletion")
		}
	}
	t.Run("hidden gutter", func(t *testing.T) {
		tt, model := setup(t)
		click(t, tt, "Line numbers")
		for range 2 {
			side, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
			if !ok {
				t.Fatal("missing split pane")
			}
			tt.MoveTo(ui.Point{X: side.Bounds.X + 8, Y: side.Bounds.Y + float32(model.Comparison.LineTop(editor.DiffOld, 10)) + 8})
			if _, found := tt.AccessByRole(ui.RoleButton, "Comment · Old line 11"); found || model.Comparison.OnGutterButton != nil {
				t.Fatal("hidden gutter still offers a comment")
			}
			click(t, tt, "Unified view")
			click(t, tt, "Unified view")
		}
		click(t, tt, "Line numbers")
		row, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
		if !ok || row.Offscreen {
			t.Fatal("missing deletion after restoring line numbers")
		}
		tt.MoveTo(ui.Point{X: row.Bounds.X - 14, Y: row.Bounds.Center().Y})
		click(t, tt, "Comment · Old line 11")
		if !tt.Focused("Comment draft · Old line 11") {
			t.Fatal("restoring the line numbers did not restore the gutter button")
		}
	})
	t.Run("line numbers change without pointer or key input", func(t *testing.T) {
		tt, model := setup(t)
		v := model.Comparison
		setHidden := func(hidden bool) {
			v.NoLineNumbers = hidden
			model.Revision.Set(model.Revision.Peek() + 1)
			tt.Frame()
			tt.Frame()
		}
		setHidden(true)
		if v.OnGutterButton != nil {
			t.Fatal("hidden line numbers left the gutter action enabled")
		}
		setHidden(false)
		if v.OnGutterButton == nil {
			t.Fatal("showing numbers did not restore the split gutter")
		}
		click(t, tt, "Unified view")
		selectOld(t, tt)
		setHidden(true)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Comment · Old line 11"); ok {
			t.Fatal("the hidden selection still offers a comment")
		}
	})
	t.Run("scroll away", func(t *testing.T) {
		tt, model := setup(t)
		v := model.Comparison
		v.Old = editor.NewBuffer(oldConfig + strings.Repeat("// another line\n", 100))
		v.New = editor.NewBuffer(newConfig + strings.Repeat("// another line\n", 100))
		v.ExpandAll()
		model.Revision.Set(1)
		tt.Frame()
		click(t, tt, "Unified view")
		selectOld(t, tt)
		view, ok := tt.AccessByRole(ui.RoleTextField, "New text")
		if !ok {
			t.Fatal("missing unified pane")
		}
		tt.Scroll(view.Bounds.Center(), 0, 1000)
		if v.ScrollY() <= v.LineTop(editor.DiffOld, 10) {
			t.Fatal("the selected line did not scroll out of view")
		}
		click(t, tt, "Comment · Old line 11")
		field, ok := tt.AccessByRole(ui.RoleTextField, "Comment draft · Old line 11")
		if !ok || field.Offscreen || !field.Focused || model.OpeningDraft != nil {
			t.Fatalf("new comment at scroll %v not ready for input", v.ScrollY())
		}
		tt.Type("Why 10?")
		if model.Drafts["0:10"].Peek() != "Why 10?" {
			t.Fatal("input did not reach the requested draft")
		}
	})
	t.Run("old line before a large insertion", func(t *testing.T) {
		tt, model := setup(t)
		v := model.Comparison
		v.New = editor.NewBuffer(strings.Replace(newConfig, "Timeout: 30,", "Timeout: 30,\n"+strings.Repeat("// a new line\n", 40), 1))
		v.ExpandAll()
		model.Revision.Set(1)
		tt.Frame()
		click(t, tt, "Unified view")
		selectOld(t, tt)
		before := v.ScrollY()
		click(t, tt, "Comment · Old line 11")
		if !tt.Focused("Comment draft · Old line 11") || v.ScrollY() != before {
			t.Fatalf("opening a visible draft scrolled into the replacement from %v to %v", before, v.ScrollY())
		}
	})
	t.Run("replacement buffers", func(t *testing.T) {
		tt, model := setup(t)
		click(t, tt, "Unified view")
		selectOld(t, tt)
		model.Comparison.Old = editor.NewBuffer(oldConfig)
		model.Comparison.New = editor.NewBuffer(newConfig)
		model.Revision.Set(1)
		tt.Frame()
		if _, found := tt.AccessByRole(ui.RoleButton, "Comment · Old line 11"); found {
			t.Fatal("the previous document's command is still visible")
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
		synctest.Test(t, testLargeDiffJump)
	})
}

func testLargeDiffJump(t *testing.T) {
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
	shown := ui.NewSignal(true)
	tt := ui.NewTesterWith(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			ui.Show(shown, func() { diffviewerexamples.DiffViewer16(state) })
		})
	}, 960, 640, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetLocale("en")
	const label = "Jump to last hunk"
	jump := func() ui.AccessInfo {
		t.Helper()
		b, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || b.Offscreen {
			t.Fatalf("missing %q button", label)
		}
		return b
	}
	// Drain only requested frames. Reading Comparing in the loop could deliver
	// the result itself when the counter stays the same.
	waitFor := func(counter string, disabled bool) {
		t.Helper()
		synctest.Wait()
		for i := 0; i < 64 && tt.FrameRequested(); i++ {
			tt.Frame()
			synctest.Wait()
		}
		b, found := tt.AccessByRole(ui.RoleButton, label)
		if tt.FrameRequested() || tt.Animating() || found != shown.Peek() ||
			found && (!tt.HasExactText(counter) || b.Disabled != disabled) {
			t.Fatalf("counter=%q visible=%v found=%v disabled=%v want=%v comparing=%v frameRequested=%v animating=%v",
				counter, tt.HasExactText(counter), found, b.Disabled, disabled, state.Comparing(), tt.FrameRequested(), tt.Animating())
		}
	}
	waitFor("0 / 3", false)

	// A reload can carry all three old changes. Check the actual binding
	// before any frame can deliver the result or advance a frame loop.
	reload := func(text string) ui.AccessInfo {
		t.Helper()
		state.Old.Reset(text)
		if !state.Comparing() {
			t.Fatal("expected a background comparison on reload")
		}
		state.Refresh()
		b := jump()
		// A fast result may already be ready when Refresh runs the bindings.
		if tt.Animating() || !b.Disabled && state.Comparing() {
			t.Fatalf("reload before first frame: disabled=%v animating=%v", b.Disabled, tt.Animating())
		}
		return b
	}
	if b := reload(oldLarge); b.Disabled {
		tt.ClickAt(b.Bounds.Center())
	}
	waitFor("0 / 3", false)
	if state.ScrollY() != 0 {
		t.Fatal("pending click scrolled after delivery")
	}

	// Keep the press alive through a synchronous replacement with the
	// same versions and a different jump target.
	pt := jump().Bounds.Center()
	old, next := state.Old, state.New
	tt.Press(pt, 0)
	state.Old, state.New = editor.NewBuffer(""), editor.NewBuffer("one\nthree\n")
	state.Old.Reset("one\ntwo\n")
	if state.Old.Version() != old.Version() || state.New.Version() != next.Version() || jump().Disabled {
		t.Fatal("replacement must keep both versions and the button enabled")
	}
	tt.Release(pt)
	if idx, _ := state.CurrentHunk(); idx != -1 {
		t.Fatalf("stale press selected hunk %d on equal-version buffers", idx)
	}
	state.Old, state.New = old, next
	state.Refresh()
	waitFor("0 / 3", false)

	// Input can arrive before the editor delivers the buffer's invalidation.
	state.Old.Reset(oldLarge)
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	waitFor("0 / 3", false)
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	state.Old.Reset(oldLarge)
	tt.Key(0, ui.KeyEnter)
	waitFor("0 / 3", false)
	if idx, _ := state.CurrentHunk(); idx != -1 || state.ScrollY() != 0 {
		t.Fatalf("input during reload moved to hunk %d at %v", idx, state.ScrollY())
	}

	// Editing before release must retire the press even when the hunk count stays the same.
	pt = jump().Bounds.Center()
	tt.Press(pt, 0)
	state.New.Reset(strings.Replace(newLarge, "item00008 = 80", "item00008 = 81", 1))
	tt.Release(pt)
	if idx, _ := state.CurrentHunk(); idx != -1 {
		t.Fatalf("stale press selected hunk %d", idx)
	}
	waitFor("0 / 3", false)
	checkLast := func() {
		t.Helper()
		waitFor("3 / 3", false)
		idx, inside := state.CurrentHunk()
		hunks := state.Hunks()
		line, ok := tt.AccessByRole(ui.RoleInsertion, "var item09997 = -1")
		if !inside || idx != 2 || len(hunks) != 3 || hunks[idx].NewStart != 9996 {
			t.Fatalf("jump target: idx=%d inside=%v hunks=%+v", idx, inside, hunks)
		}
		if state.ScrollY() <= 0 || !ok || line.Offscreen || !jump().Focused {
			t.Fatalf("jump result: scroll=%v line=%+v focused=%v", state.ScrollY(), line, jump().Focused)
		}
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	checkLast()
	// With identical texts the action must stay disabled even if the
	// background work finishes before the first frame.
	identical := reload(state.New.String())
	if !identical.Disabled {
		t.Fatal("jump enabled while reloading identical texts")
	}
	tt.ClickAt(identical.Bounds.Center())
	waitFor("No changes", true)
	state.Old.Reset(oldLarge)
	waitFor("3 / 3", false)
	state.GoToHunk(0)
	waitFor("1 / 3", false)
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	checkLast()

	state.GoToHunk(0)
	waitFor("1 / 3", false)
	reload(oldLarge)
	shown.Set(false)
	if _, found := tt.AccessByRole(ui.RoleButton, label); found || tt.Animating() {
		t.Fatal("jump button or animation survived unmount before delivery")
	}
	waitFor("", false)
	shown.Set(true)
	waitFor("1 / 3", false)
}
