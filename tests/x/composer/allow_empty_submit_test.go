package composer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func setupAllowEmptySubmit(t *testing.T, allowEmpty bool, status composer.Status, escapeStop composer.EscapeStopMode) (
	state *composer.State,
	submits *[]composer.SubmitEvent,
	stops *int,
	tt *testkit.Harness,
) {
	t.Helper()
	state = composer.NewState()
	var subList []composer.SubmitEvent
	stopCount := 0
	submits = &subList
	stops = &stopCount

	tt = testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

		composer.Composer(state, composer.Options{
			Label:            prop.Str("Prompt"),
			Status:           statusVal(status),
			SubmitShortcut:   composer.SubmitEnter,
			AllowEmptySubmit: prop.Flag(allowEmpty),
			EscapeStop:       escapeStop,
			OnSubmit: func(ev composer.SubmitEvent) {
				subList = append(subList, ev)
			},
			OnStop: func() {
				stopCount++
			},
		})
	}, 640, 260, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	return state, submits, stops, tt
}

func TestAllowEmptySubmitDefaultBlocksEmptyEnterAndSendClick(t *testing.T) {
	state, submits, _, tt := setupAllowEmptySubmit(t, false, composer.StatusIdle, composer.EscapeStopOff)
	defer state.Close()

	if err := tt.Click("Prompt"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(*submits) != 0 {
		t.Fatalf("default AllowEmptySubmit=false submitted on empty Enter: %+v", *submits)
	}

	sendBtn, ok := tt.AccessByRole(ui.RoleButton, "Send")
	if !ok {
		t.Fatal("missing Send button")
	}
	if !sendBtn.Disabled {
		t.Fatal("expected Send button to be disabled when draft is empty and AllowEmptySubmit=false")
	}
	tt.ClickAt(ui.Point{X: sendBtn.Bounds.X + sendBtn.Bounds.W/2, Y: sendBtn.Bounds.Y + sendBtn.Bounds.H/2})
	tt.Frame()
	if len(*submits) != 0 {
		t.Fatalf("default AllowEmptySubmit=false submitted on empty Send click: %+v", *submits)
	}
}

func TestAllowEmptySubmitInvokesOnSubmitOnEmptyEnterAndSendClick(t *testing.T) {
	state, submits, _, tt := setupAllowEmptySubmit(t, true, composer.StatusIdle, composer.EscapeStopOff)
	defer state.Close()

	// Empty Enter invokes OnSubmit with empty Text.
	if err := tt.Click("Prompt"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(*submits) != 1 {
		t.Fatalf("expected 1 submit on empty Enter, got %d", len(*submits))
	}
	if (*submits)[0].Text != "" {
		t.Fatalf("expected empty SubmitEvent.Text on empty Enter, got %q", (*submits)[0].Text)
	}

	// Empty Send button is enabled and invokes OnSubmit with empty Text.
	sendBtn, ok := tt.AccessByRole(ui.RoleButton, "Send")
	if !ok {
		t.Fatal("missing Send button")
	}
	if sendBtn.Disabled {
		t.Fatal("expected Send button to be enabled when AllowEmptySubmit=true in StatusIdle")
	}
	tt.ClickAt(ui.Point{X: sendBtn.Bounds.X + sendBtn.Bounds.W/2, Y: sendBtn.Bounds.Y + sendBtn.Bounds.H/2})
	tt.Frame()
	if len(*submits) != 2 {
		t.Fatalf("expected 2 submits after empty Send click, got %d", len(*submits))
	}
	if (*submits)[1].Text != "" {
		t.Fatalf("expected empty SubmitEvent.Text on empty Send click, got %q", (*submits)[1].Text)
	}
}

func TestAllowEmptySubmitStreamingKeepsStopAndDoubleEscape(t *testing.T) {
	state, submits, stops, tt := setupAllowEmptySubmit(t, true, composer.StatusStreaming, composer.EscapeStopDouble)
	defer state.Close()

	// Empty Enter during StatusStreaming must not fire OnSubmit or OnStop.
	if err := tt.Click("Prompt"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(*submits) != 0 || *stops != 0 {
		t.Fatalf("empty Enter during StatusStreaming: submits=%d stops=%d, want 0/0", len(*submits), *stops)
	}

	// Primary action button exposes Stop when draft is empty during StatusStreaming.
	stopBtn, ok := tt.AccessByRole(ui.RoleButton, "Stop")
	if !ok || stopBtn.Disabled {
		t.Fatalf("expected enabled Stop button during StatusStreaming with empty draft: ok=%v disabled=%v", ok, stopBtn.Disabled)
	}
	tt.ClickAt(ui.Point{X: stopBtn.Bounds.X + stopBtn.Bounds.W/2, Y: stopBtn.Bounds.Y + stopBtn.Bounds.H/2})
	tt.Frame()
	if *stops != 1 || len(*submits) != 0 {
		t.Fatalf("clicking Stop during StatusStreaming: stops=%d submits=%d, want 1/0", *stops, len(*submits))
	}

	// Double-Escape on empty streaming draft continues to trigger OnStop.
	if err := tt.Click("Prompt"); err != nil {
		t.Fatalf("refocus editor: %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(150 * time.Millisecond)
	if *stops != 1 {
		t.Fatalf("single Escape should arm rather than stop immediately: stops=%d", *stops)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if *stops != 2 {
		t.Fatalf("double Escape did not invoke OnStop: stops=%d, want 2", *stops)
	}
}
