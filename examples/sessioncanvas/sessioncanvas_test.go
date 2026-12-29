package sessioncanvasexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sessioncanvasexamples "github.com/mira-lake/mila-ui/examples/sessioncanvas"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestSessionCanvasExamplesSmoke(t *testing.T) {
	t.Run("WorkspaceCanvas", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state sessioncanvas.State
		var prefs sessioncanvas.CompanionPrefs
		var cacheState sessioncanvas.CachePolicyState
		cacheMode := ui.NewSignal(sessioncanvas.CachePolicyOff)
		envOpen := ui.NewSignal(true)
		collabOpen := ui.NewSignal(true)
		planOpen := ui.NewSignal(true)
		envHidden := ui.NewSignal(false)
		planItems := []todo.Item{{ID: "1", Title: "Verify checks", Status: todo.InProgress}}

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill)).Children(func() {
				sessioncanvasexamples.WorkspaceCanvas(
					&state, &prefs, &cacheState, cacheMode,
					envOpen, collabOpen, planOpen, envHidden,
					sessioncanvasexamples.SampleWorkers(), planItems, nil,
				)
			})
		}, 1100, 680)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Review summary") || !tt.HasText("Verification worker") || !tt.HasText("dev-01") {
			t.Fatalf("missing WorkspaceCanvas content: %v", tt.Texts())
		}
	})

	t.Run("VirtualTranscript", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state sessioncanvas.State
		streaming := ui.NewSignal(true)
		flows := map[int]*markdown.FlowLayout{1: {}}
		body := ui.NewSignal("firstpart\n\n")
		rows := []sessioncanvasexamples.TranscriptRow{
			{ID: 2, Markdown: "Previous turn", Meta: "09:59"},
			{ID: 1, LiveMarkdown: body.Get, Meta: "10:00"},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill)).Children(func() {
				sessioncanvasexamples.VirtualTranscript(&state, rows, streaming, flows)
			})
		}, 820, 480)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		tt.Advance(time.Second)
		if !tt.HasText("firstpart") {
			t.Fatalf("missing VirtualTranscript row: %v", tt.Texts())
		}
		body.Set(body.Peek() + "continued")
		tt.Advance(time.Second)
		if !tt.HasText("Previous turn") {
			t.Error("missing static transcript row")
		}
		if !tt.HasText("continued") {
			t.Fatalf("stale transcript: %v", tt.Texts())
		}
	})

	t.Run("SessionLaunch", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state sessioncanvas.LaunchState
		active := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Size(style.Fill)).Children(func() {
				sessioncanvasexamples.SessionLaunch(&state, active, nil)
			})
		}, 760, 480)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Start a session") {
			t.Fatalf("missing LaunchCanvas title: %v", tt.Texts())
		}
	})
}
