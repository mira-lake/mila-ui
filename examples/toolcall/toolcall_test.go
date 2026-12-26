package toolcallexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	toolcallexamples "github.com/mira-lake/mila-ui/examples/toolcall"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallExamplesInteraction(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true})
	rowOpen := ui.NewSignal(false)
	readOpen := ui.NewSignal(false)
	runOpen := ui.NewSignal(false)
	groupState := toolcall.NewGroupState()
	t.Cleanup(groupState.Dismiss)
	recapState := toolcall.NewRecapState()
	recapBusy := ui.NewSignal(true)
	summaryOpens, diffOpens := 0, 0

	h := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup), style.Gap(theme.SpaceGroup)).Children(func() {
			toolcallexamples.CallRow(rowOpen, func() { summaryOpens++ }, func() { diffOpens++ })
			toolcallexamples.ExecutionGroup(groupState, readOpen, runOpen)
			toolcallexamples.ConversationRecap(recapState, recapBusy)
		})
	}, 960, 720)
	defer h.Close()
	h.SetLocale("en")
	h.Frame()

	// Click clickable summary and trailing action on CallRow.
	if err := h.Click("Open router.go"); err != nil {
		t.Fatalf("click summary link: %v", err)
	}
	if err := h.Click("Open diff"); err != nil {
		t.Fatalf("click trailing action: %v", err)
	}
	if summaryOpens != 1 || diffOpens != 1 {
		t.Fatalf("CallRow actions = (%d, %d), want (1, 1)", summaryOpens, diffOpens)
	}

	// Toggle CallRow disclosure via real disclosure bounds and verify detail visibility.
	disc, ok := h.AccessByRole(ui.RoleDisclosure, "Edit router.go Done 0.2 s")
	if !ok {
		t.Fatal("missing CallRow disclosure")
	}
	h.ClickAt(ui.Point{X: disc.Bounds.X + 20, Y: disc.Bounds.Y + disc.Bounds.H/2})
	h.Frame()
	if !rowOpen.Peek() || !h.HasText("Updated route handler and verified unit tests.") {
		t.Fatal("CallRow did not expand on disclosure click")
	}

	// Filter ExecutionGroup to "Read 1" and confirm "Run" row hides while "Read" stays visible.
	readChip, ok := h.AccessByRole(ui.RoleToggleButton, "Read 1")
	if !ok {
		t.Fatal("missing Read 1 filter chip")
	}
	h.ClickAt(readChip.Bounds.Center())
	h.Frame()
	if groupState.Filter() != "read" || h.HasText("go test ./...") || !h.HasText("router.go") {
		t.Fatalf("ExecutionGroup filter failed: filter=%q texts=%v", groupState.Filter(), h.Texts())
	}

	// Settling ConversationRecap automatically opens its detail on first completion.
	if recapState.IsExpanded() {
		t.Fatal("recap should stay collapsed while busy")
	}
	recapBusy.Set(false)
	h.Frame()
	if !recapState.IsExpanded() || !h.HasText("Inspected 2 files and verified tests.") {
		t.Fatal("ConversationRecap did not auto-open on first settled result")
	}
}

func TestTranslatedThinkingFollowsReadinessAndView(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, ReduceMotion: true})
	expanded := ui.NewSignal(true)
	ready := ui.NewSignal(false)
	view := ui.NewSignal(toolcall.TranslationViewTranslated)

	h := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		toolcallexamples.TranslatedThinking(expanded, ready, view)
	}, 720, 480)
	defer h.Close()
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("Checking the schema") || h.HasText("Vérification du schéma") {
		t.Fatalf("before translation is ready, want original summary only: %v", h.Texts())
	}
	ready.Set(true)
	h.Frame()
	if !h.HasText("Vérification du schéma") || !h.HasText("Les deux tables utilisent la même clé.") {
		t.Fatalf("ready translation should show translated summary and detail: %v", h.Texts())
	}
	view.Set(toolcall.TranslationViewOriginal)
	h.Frame()
	if !h.HasText("Both tables use the same key.") || h.HasText("Les deux tables utilisent la même clé.") {
		t.Fatalf("original view should show the original detail: %v", h.Texts())
	}
}
