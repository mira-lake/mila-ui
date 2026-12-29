package shortcutexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	shortcutexamples "github.com/mira-lake/mila-ui/examples/shortcut"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func makeScopedRows() []shortcutexamples.Row {
	k := shortcut.NewChord(ui.Cmd, ui.KeyK)
	f := shortcut.NewChord(ui.Cmd, ui.KeyF)
	return []shortcutexamples.Row{
		{ID: "nav.palette", Title: "Command Palette", Scope: "Always", Default: k, Chord: ui.NewSignal(k)},
		{ID: "editor.find", Title: "Editor Find", Scope: "editorFocus", Default: f, Chord: ui.NewSignal(f)},
	}
}

func TestShortcutExamplesSmoke(t *testing.T) {
	t.Run("ShortcutKeys-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				shortcutexamples.ShortcutKeys01()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if !tt.HasText("Esc") {
			t.Fatal("ShortcutKeys-01 missing Esc cap")
		}
	})

	t.Run("ShortcutRecorder-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &shortcutexamples.SingleModel{
			Chord: ui.NewSignal(shortcut.NewChord(ui.Cmd, ui.KeyK)),
		}
		defer model.Close()
		changes := 0
		host := shortcutexamples.NewHost(nil, func(shortcut.ChangeDetail) { changes++ })
		defer host.Close()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(320), style.Padding(theme.SpaceGroup)).Children(func() {
				shortcutexamples.ShortcutRecorder01(model, host)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		label := "Command Palette: Toggle: " + model.Chord.Peek().Spoken(shortcut.PlatformAuto)
		btn, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing recorder trigger %q", label)
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Key(ui.Cmd, ui.KeyP)
		if want := shortcut.NewChord(ui.Cmd, ui.KeyP); !model.Chord.Peek().Equal(want) || changes != 1 {
			t.Fatalf("recorded chord=%v changes=%d, want %v and 1", model.Chord.Peek(), changes, want)
		}
	})

	t.Run("ShortcutRecorder-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		rows := makeScopedRows()
		host := shortcutexamples.NewHost(rows, nil)
		defer host.Close()

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
				shortcutexamples.ShortcutRecorder02(rows, host)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		rows[1].Chord.Set(rows[0].Chord.Peek())
		host.RebuildIndex()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor Find (editorFocus)"); !ok {
			t.Fatal("ShortcutRecorder-02 did not surface shared BindingIndex conflict")
		}
	})

	t.Run("ShortcutRecorder-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		rows := makeScopedRows()
		host := shortcutexamples.NewHost(rows, nil)
		defer host.Close()
		parentWidth := ui.NewSignal(float32(480))

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(parentWidth), style.Padding(theme.SpaceGroup)).Children(func() {
				shortcutexamples.ShortcutRecorder03(rows, host, parentWidth)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if !tt.HasText("Always") {
			t.Fatal("ShortcutRecorder-03 missing Always scope at 480 width")
		}
		parentWidth.Set(300)
		tt.Frame()
		if tt.HasText("Always") {
			t.Fatal("ShortcutRecorder-03 kept Always scope below 330 width")
		}
	})
}

func TestScopedReplacement(t *testing.T) {
	ui.TakeTurn(t)
	rows := makeScopedRows()
	app := theme.NewAppearance(theme.AppearanceOptions{})
	host := shortcutexamples.NewHost(rows, func(shortcut.ChangeDetail) { rows[1].Chord.Set(shortcut.Chord{}) })
	defer host.Close()
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		shortcutexamples.ShortcutRecorder02(rows, host)
	}, 640, 480)
	defer tt.Close()
	tt.SetLocale("en")
	chord := rows[1].Chord.Peek()
	rows[0].Chord.Set(chord)
	tt.Frame()
	const warning = "Already used by Editor Find (editorFocus)"
	if _, ok := tt.AccessByRole(ui.RoleStatus, warning); !ok {
		t.Fatal("missing conflict before replacement")
	}
	host.ResolveScopedChange(shortcut.ChangeDetail{ID: rows[0].ID, Current: chord, Reason: shortcut.ChangeUseAnyway})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, warning); ok {
		t.Error("conflict still visible after replacement")
	}
	if conflict := host.BindingIndex().Peek().FirstConflict(chord, rows[0].ID, rows[0].Scope); conflict != nil {
		t.Fatalf("stale conflict: %v", conflict)
	}
}
