package sessioncanvas_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestCompanionCollabCardUpdatePreservesRowFocusAndHoverCard(t *testing.T) {
	clickedGen := 0
	makeWorkers := func(gen int, dur string) []sessioncanvas.WorkerItem {
		return []sessioncanvas.WorkerItem{{
			ID:       "w1",
			Title:    "Build worker",
			Tone:     session.Running,
			Duration: dur,
			Summary:  "Compiling workspace",
			OnClick:  func() { clickedGen = gen },
		}}
	}
	workersSig := ui.NewSignalFunc(makeWorkers(1, "12s"), nil)
	openSig := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sessioncanvas.CompanionCollabCard(openSig, workersSig.Get, sessioncanvas.CompanionCollabCardOptions{})
	}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Build worker")
	if !ok {
		t.Fatal("missing worker row button")
	}
	if err := tt.Focus(btn.Name); err != nil {
		t.Fatalf("focus worker row: %v", err)
	}
	tt.MoveTo(btn.Bounds.Center())
	tt.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
	if !tt.HasText("Compiling workspace") {
		t.Fatal("precondition failed: worker hovercard did not open")
	}

	before := tt.Stats()
	workersSig.Set(makeWorkers(2, "13s"))
	tt.Frame()
	after := tt.Stats()

	if made := after.Made - before.Made; made > 0 {
		t.Fatalf("CompanionCollabCard remounted row on duration/OnClick refresh (created %d elements)", made)
	}
	if !tt.HasText("13s") {
		t.Fatal("updated duration 13s did not render")
	}
	if !tt.HasText("Compiling workspace") {
		t.Fatal("worker update dismissed open hovercard")
	}
	if !tt.Focused("Build worker") {
		t.Fatal("worker update dropped keyboard focus from row")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if clickedGen != 2 {
		t.Fatalf("click invoked stale OnClick gen=%d, want 2", clickedGen)
	}
}

func TestCompanionCollabCardAnonymousRemovalCancelsPress(t *testing.T) {
	var clickedA, clickedB int
	workerA := sessioncanvas.WorkerItem{
		Title:   "Anonymous A",
		Tone:    session.Running,
		OnClick: func() { clickedA++ },
	}
	workerB := sessioncanvas.WorkerItem{
		Title:   "Anonymous B",
		Tone:    session.Running,
		OnClick: func() { clickedB++ },
	}
	workersSig := ui.NewSignalFunc([]sessioncanvas.WorkerItem{workerA, workerB}, nil)
	openSig := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		sessioncanvas.CompanionCollabCard(openSig, workersSig.Get, sessioncanvas.CompanionCollabCardOptions{})
	}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btnA, ok := tt.AccessByRole(ui.RoleButton, "Anonymous A")
	if !ok {
		t.Fatal("missing Anonymous A button")
	}
	pt := btnA.Bounds.Center()
	tt.Press(pt, 0)
	// Remove A while pressed so B shifts into index 0.
	workersSig.Set([]sessioncanvas.WorkerItem{workerB})
	tt.Frame()
	tt.Release(pt)
	tt.Frame()

	if clickedA != 0 || clickedB != 0 {
		t.Fatalf("releasing press after anonymous A removal triggered click: clickedA=%d clickedB=%d", clickedA, clickedB)
	}
}

func TestEnvironmentCardRetainsExtraItemAcrossBuiltinChanges(t *testing.T) {
	node := ui.NewSignal("")
	var draft *ui.Signal[string]
	var input ui.Element
	tt := panelTester(t, func() {
		sessioncanvas.EnvironmentCard(ui.NewSignal(true), sessioncanvas.EnvironmentCardOptions{
			Node: node.Get, ExtraItems: []descriptions.DescriptionItem{{ID: "node", Content: func() {
				draft = ui.NewSignal("")
				input = ui.TextInput(draft).Label("draft")
			}}},
		})
	}, 420, 320, ui.TesterOptions{})
	tt.Frame()
	if err := tt.Focus("draft"); err != nil {
		t.Fatal(err)
	}
	draft.Set("unfinished")
	node.Set("local")
	tt.Frame()
	if draft.Peek() != "unfinished" || !input.Focused() {
		t.Fatalf("draft=%q focused=%v", draft.Peek(), input.Focused())
	}
}
