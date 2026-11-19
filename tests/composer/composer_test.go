package composer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type fixture struct {
	state              *composer.State
	status             composer.Status
	hasAttachments     bool
	shortcut           composer.SubmitShortcut
	sendModeVisibility composer.SendModeVisibility
	voiceEnabled       bool
	voicePhase         recorder.Phase
	dark               bool
	clearOnSubmit      bool
	disableExpand      bool
	readOnly           bool
	disabled           bool
	withSlots          bool

	submits       []composer.SubmitEvent
	stops         int
	planChanges   []bool
	modeChanges   []composer.SendMode
	expandChanges []bool
	voiceStarts   int
	voiceConfirms int
	voiceCancels  int
	onEditorCalls int
}

func setup(width, height int, configure func(*fixture)) (*fixture, *ui.Tester) {
	f := &fixture{
		state:         composer.NewState(),
		clearOnSubmit: true,
	}
	if configure != nil {
		configure(f)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(f.dark))
		c.Key("composer-root")
		opts := composer.Options{
			Status:             f.status,
			HasAttachments:     f.hasAttachments,
			SubmitShortcut:     f.shortcut,
			SendModeVisibility: f.sendModeVisibility,
			DisableExpand:      f.disableExpand,
			ReadOnly:           f.readOnly,
			Disabled:           f.disabled,
			Voice: composer.VoiceOptions{
				Enabled: f.voiceEnabled,
				Phase:   f.voicePhase,
				Elapsed: 2 * time.Second,
				Samples: []float32{0.2, 0.5, 0.8},
				OnStart: func() {
					f.voiceStarts++
					f.voicePhase = recorder.Recording
				},
				OnConfirm: func() {
					f.voiceConfirms++
					f.voicePhase = recorder.Processing
				},
				OnCancel: func() {
					f.voiceCancels++
					f.voicePhase = recorder.Idle
				},
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				f.submits = append(f.submits, ev)
				if f.clearOnSubmit {
					f.state.PushHistory(ev.Text)
					f.state.Text = ""
				}
			},
			OnStop: func() {
				f.stops++
			},
			OnPlanModeChange: func(active bool) {
				f.planChanges = append(f.planChanges, active)
			},
			OnSendModeChange: func(mode composer.SendMode) {
				f.modeChanges = append(f.modeChanges, mode)
			},
			OnExpandedChange: func(expanded bool) {
				f.expandChanges = append(f.expandChanges, expanded)
			},
			OnEditor: func(ed ui.Element) {
				if ed != (ui.Element{}) {
					f.onEditorCalls++
				}
			},
		}
		if f.withSlots {
			opts.TopTray = func(c *ui.Context) {
				ui.Text(c, "TopTraySlot")
			}
			opts.Header = func(c *ui.Context) {
				ui.Text(c, "HeaderSlot")
			}
			opts.LeadingToolbar = func(c *ui.Context) {
				button.Button(c, "Attach", button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}})
			}
			opts.TrailingToolbar = func(c *ui.Context) {
				ui.Text(c, "42%")
			}
			opts.Footer = func(c *ui.Context) {
				ui.Text(c, "FooterSlot")
			}
		}
		composer.Composer(c, f.state, opts)
	}, width, height)
	tt.SetLocale("en")
	tt.Frame()
	return f, tt
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q failed: %v", label, err)
	}
}

func TestSubmitShortcutsModEnterAndEnter(t *testing.T) {
	f, tt := setup(680, 480, nil)
	click(t, tt, "Message composer")
	tt.Type("line one")

	// Default SubmitModEnter: plain Enter inserts a newline.
	tt.Key(0, ui.KeyEnter)
	tt.Type("line two")
	if len(f.submits) != 0 {
		t.Fatalf("plain Enter submitted in SubmitModEnter mode: %+v", f.submits)
	}
	if f.state.Text != "line one\nline two" {
		t.Fatalf("state.Text = %q, want %q", f.state.Text, "line one\nline two")
	}

	// Ctrl+Enter submits and syncs cleared text back to the editor.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || f.submits[0].Text != "line one\nline two" {
		t.Fatalf("Ctrl+Enter submits = %+v", f.submits)
	}
	if f.state.Text != "" {
		t.Fatalf("state.Text not cleared after submit: %q", f.state.Text)
	}
	if acc, ok := tt.Access("Message composer"); !ok || acc.Value != "" {
		t.Fatalf("editor value after clear = %q (ok=%v), want empty", acc.Value, ok)
	}

	// Super+Enter also submits.
	tt.Type("via super")
	tt.Key(ui.Super, ui.KeyEnter)
	if len(f.submits) != 2 || f.submits[1].Text != "via super" {
		t.Fatalf("Super+Enter submits = %+v", f.submits)
	}

	// Empty Ctrl+Enter does nothing.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 2 || f.stops != 0 {
		t.Fatalf("empty Ctrl+Enter fired submit/stop: submits=%d stops=%d", len(f.submits), f.stops)
	}

	// Switch to SubmitEnter: Shift+Enter inserts newline, plain Enter submits.
	f.shortcut = composer.SubmitEnter
	tt.Frame()
	tt.Type("chat")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("next")
	if len(f.submits) != 2 {
		t.Fatalf("Shift+Enter submitted in SubmitEnter mode: %+v", f.submits)
	}
	if f.state.Text != "chat\nnext" {
		t.Fatalf("state.Text after Shift+Enter = %q", f.state.Text)
	}
	tt.Key(0, ui.KeyEnter)
	if len(f.submits) != 3 || f.submits[2].Text != "chat\nnext" {
		t.Fatalf("Enter in SubmitEnter mode submits = %+v", f.submits)
	}
}

func TestIMECompositionGuards(t *testing.T) {
	f, tt := setup(680, 480, func(f *fixture) {
		f.shortcut = composer.SubmitEnter
		f.voiceEnabled = true
		f.voicePhase = recorder.Recording
		f.state.History = []string{"earlier prompt"}
	})
	click(t, tt, "Message composer")
	tt.Type("draft")

	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEnter)
	tt.Compose("nihao", 5)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyUp)
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEscape)
	tt.Compose("nihao", 5)
	tt.Key(ui.Shift, ui.KeyTab)

	if len(f.submits) != 0 {
		t.Fatalf("IME preedit allowed submit: %+v", f.submits)
	}
	if f.state.PlanMode || len(f.planChanges) != 0 {
		t.Fatalf("IME preedit toggled PlanMode: %v %+v", f.state.PlanMode, f.planChanges)
	}
	if f.voiceCancels != 0 {
		t.Fatalf("IME preedit canceled voice recording: %d", f.voiceCancels)
	}
	if f.state.Text == "earlier prompt" {
		t.Fatalf("IME preedit traversed prompt history")
	}

	// Ending composition and refocusing restores normal shortcut handling.
	click(t, tt, "Message composer")
	tt.Compose("", 0)
	tt.Key(ui.Shift, ui.KeyTab)
	if !f.state.PlanMode {
		t.Fatal("Shift+Tab did not toggle PlanMode after composition ended")
	}
	tt.Key(0, ui.KeyEscape)
	if f.voiceCancels != 1 {
		t.Fatalf("Escape did not cancel voice after composition ended: %d", f.voiceCancels)
	}
}

func TestSendStopIronRuleAndSubmittingLock(t *testing.T) {
	f, tt := setup(680, 480, func(f *fixture) {
		f.status = composer.StatusStreaming
		f.state.SendMode = composer.SendModeSteer
	})

	// Empty draft while streaming: primary button is Stop; empty shortcut never stops.
	click(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if f.stops != 0 || len(f.submits) != 0 {
		t.Fatalf("empty shortcut during streaming triggered stop/submit: stops=%d submits=%d", f.stops, len(f.submits))
	}
	click(t, tt, "Stop")
	if f.stops != 1 || len(f.submits) != 0 {
		t.Fatalf("Stop button while empty+streaming: stops=%d submits=%d", f.stops, len(f.submits))
	}

	// Non-empty draft while streaming: primary button switches to Send with active SendMode.
	click(t, tt, "Message composer")
	tt.Type("steer this turn")
	if _, ok := tt.Access("Stop"); ok {
		t.Fatal("Stop button should not remain visible when draft is non-empty")
	}
	click(t, tt, "Steer current run")
	if f.stops != 1 || len(f.submits) != 1 || f.submits[0].Mode != composer.SendModeSteer || f.submits[0].Text != "steer this turn" {
		t.Fatalf("non-empty streaming submit = %+v, stops=%d", f.submits, f.stops)
	}

	// Attachments make draft non-empty even with blank text.
	f.hasAttachments = true
	tt.Frame()
	if f.state.DraftEmpty(true) {
		t.Fatal("DraftEmpty(true) should be false")
	}
	click(t, tt, "Steer current run")
	if len(f.submits) != 2 || f.stops != 1 {
		t.Fatalf("attachment-only streaming submit failed: submits=%+v stops=%d", f.submits, f.stops)
	}

	// StatusSubmitting locks both shortcut and button.
	f.status = composer.StatusSubmitting
	f.state.ReplaceDraft("blocked while submitting")
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 2 {
		t.Fatalf("StatusSubmitting allowed shortcut submission: %+v", f.submits)
	}
	if err := tt.Click("Sending"); err == nil {
		// Disabled button click may return nil or error depending on Tester; either way OnSubmit must not run.
		if len(f.submits) != 2 {
			t.Fatalf("StatusSubmitting allowed button submission: %+v", f.submits)
		}
	}
}

func TestSendModeMenuSwitchesWithoutSubmitting(t *testing.T) {
	f, tt := setup(680, 480, func(f *fixture) {
		f.status = composer.StatusIdle
		f.sendModeVisibility = composer.SendModeWhenStreaming
	})

	// Hidden while idle under default SendModeWhenStreaming.
	if _, ok := tt.Access("Queue"); ok {
		t.Fatal("SendMode trigger should be hidden when idle under SendModeWhenStreaming")
	}

	// Visible when streaming; switching updates SendMode without submitting.
	f.status = composer.StatusStreaming
	f.state.ReplaceDraft("follow up")
	tt.Frame()
	click(t, tt, "Queue")
	click(t, tt, "Interrupt")
	if f.state.SendMode != composer.SendModeInterrupt {
		t.Fatalf("state.SendMode = %v, want SendModeInterrupt", f.state.SendMode)
	}
	if len(f.modeChanges) != 1 || f.modeChanges[0] != composer.SendModeInterrupt {
		t.Fatalf("OnSendModeChange = %+v", f.modeChanges)
	}
	if len(f.submits) != 0 {
		t.Fatalf("switching SendMode unexpectedly submitted: %+v", f.submits)
	}

	// Submitting now carries Interrupt mode.
	click(t, tt, "Interrupt and send")
	if len(f.submits) != 1 || f.submits[0].Mode != composer.SendModeInterrupt {
		t.Fatalf("submits after mode switch = %+v", f.submits)
	}

	// SendModeHidden hides selector even while streaming.
	f.sendModeVisibility = composer.SendModeHidden
	tt.Frame()
	if _, ok := tt.Access("Interrupt"); ok {
		t.Fatal("SendMode trigger should be hidden under SendModeHidden")
	}

	// SendModeAlways keeps selector visible while idle.
	f.status = composer.StatusIdle
	f.sendModeVisibility = composer.SendModeAlways
	tt.Frame()
	if _, ok := tt.Access("Interrupt"); !ok {
		t.Fatal("SendMode trigger should be visible when idle under SendModeAlways")
	}
}

func TestPlanModeShiftTabAndPillToggle(t *testing.T) {
	f, tt := setup(680, 480, nil)
	click(t, tt, "Message composer")
	tt.Key(ui.Shift, ui.KeyTab)
	if !f.state.PlanMode || len(f.planChanges) != 1 || !f.planChanges[0] {
		t.Fatalf("Shift+Tab enable PlanMode: active=%v changes=%+v", f.state.PlanMode, f.planChanges)
	}

	// Submitting while PlanMode is active reports PlanMode: true.
	tt.Type("plan this refactor")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || !f.submits[0].PlanMode {
		t.Fatalf("submit did not carry PlanMode: %+v", f.submits)
	}

	// Clicking the Plan pill toggles PlanMode off.
	click(t, tt, "Plan mode active")
	if f.state.PlanMode || len(f.planChanges) != 2 || f.planChanges[1] {
		t.Fatalf("Plan pill click did not disable PlanMode: active=%v changes=%+v", f.state.PlanMode, f.planChanges)
	}
}

func TestPromptHistoryScratchAndReplaceDraft(t *testing.T) {
	f, tt := setup(680, 480, func(f *fixture) {
		f.state.History = []string{"first prompt", "second prompt", "third prompt"}
	})
	click(t, tt, "Message composer")
	tt.Type("unsent scratch")

	// ArrowUp walks newest -> oldest and clamps at index 0.
	tt.Key(0, ui.KeyUp)
	if f.state.Text != "third prompt" {
		t.Fatalf("after 1st Up: %q", f.state.Text)
	}
	tt.Key(0, ui.KeyUp)
	if f.state.Text != "second prompt" {
		t.Fatalf("after 2nd Up: %q", f.state.Text)
	}
	tt.Key(0, ui.KeyUp)
	if f.state.Text != "first prompt" {
		t.Fatalf("after 3rd Up: %q", f.state.Text)
	}
	tt.Key(0, ui.KeyUp)
	if f.state.Text != "first prompt" {
		t.Fatalf("4th Up did not clamp: %q", f.state.Text)
	}

	// ArrowDown walks back down and restores the preserved scratch draft.
	tt.Key(0, ui.KeyDown)
	if f.state.Text != "second prompt" {
		t.Fatalf("after 1st Down: %q", f.state.Text)
	}
	tt.Key(0, ui.KeyDown)
	if f.state.Text != "third prompt" {
		t.Fatalf("after 2nd Down: %q", f.state.Text)
	}
	tt.Key(0, ui.KeyDown)
	if f.state.Text != "unsent scratch" {
		t.Fatalf("after 3rd Down scratch not restored: %q", f.state.Text)
	}

	// Editing a recalled prompt exits history navigation.
	tt.Key(0, ui.KeyUp)
	if f.state.Text != "third prompt" {
		t.Fatalf("re-entry Up failed: %q", f.state.Text)
	}
	tt.Type(" + edit")
	tt.Key(0, ui.KeyDown)
	if f.state.Text == "unsent scratch" {
		t.Fatalf("editing recalled entry should exit history navigation, got %q", f.state.Text)
	}

	// ReplaceDraft overwrites directly without backup or concatenation.
	f.state.ReplaceDraft("replaced text")
	tt.Frame()
	if f.state.Text != "replaced text" {
		t.Fatalf("ReplaceDraft text = %q", f.state.Text)
	}
	if acc, ok := tt.Access("Message composer"); !ok || acc.Value != "replaced text" {
		t.Fatalf("editor value after ReplaceDraft = %q (ok=%v)", acc.Value, ok)
	}

	// PushHistory deduplicates consecutive identical entries and ignores whitespace.
	f.state.PushHistory("   ")
	before := len(f.state.History)
	f.state.PushHistory("third prompt")
	if len(f.state.History) != before {
		t.Fatalf("PushHistory did not deduplicate consecutive entry: %+v", f.state.History)
	}
	f.state.PushHistory("fourth prompt")
	if len(f.state.History) != before+1 || f.state.History[len(f.state.History)-1] != "fourth prompt" {
		t.Fatalf("PushHistory did not append new entry: %+v", f.state.History)
	}
}

func TestExpandCollapsePreservesTextAndUndo(t *testing.T) {
	f, tt := setup(680, 560, nil)
	click(t, tt, "Message composer")
	tt.Type("keep across expand")

	click(t, tt, "Expand composer")
	if !f.state.Expanded || len(f.expandChanges) != 1 || !f.expandChanges[0] {
		t.Fatalf("expand failed: expanded=%v changes=%+v", f.state.Expanded, f.expandChanges)
	}
	if f.state.Text != "keep across expand" {
		t.Fatalf("text lost on expand: %q", f.state.Text)
	}

	// Refocus editor and verify native undo still works across compact/expanded switch.
	click(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.state.Text != "" {
		t.Fatalf("undo lost after expand: %q", f.state.Text)
	}
	tt.Type("after expand")
	click(t, tt, "Collapse composer")
	if f.state.Expanded || len(f.expandChanges) != 2 || f.expandChanges[1] {
		t.Fatalf("collapse failed: expanded=%v changes=%+v", f.state.Expanded, f.expandChanges)
	}
	if f.state.Text != "after expand" {
		t.Fatalf("text lost on collapse: %q", f.state.Text)
	}
}

func TestVoiceRecorderIntegrationAndEscapeCancel(t *testing.T) {
	f, tt := setup(680, 480, func(f *fixture) {
		f.voiceEnabled = true
	})

	click(t, tt, "Start recording")
	if f.voiceStarts != 1 || f.voicePhase != recorder.Recording {
		t.Fatalf("voice start failed: starts=%d phase=%v", f.voiceStarts, f.voicePhase)
	}

	// Escape while focused in editor cancels active recording.
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if f.voiceCancels != 1 || f.voicePhase != recorder.Idle {
		t.Fatalf("Escape while recording did not cancel: cancels=%d phase=%v", f.voiceCancels, f.voicePhase)
	}

	// Start again and confirm via recorder button.
	click(t, tt, "Start recording")
	click(t, tt, "Finish recording")
	if f.voiceConfirms != 1 || f.voicePhase != recorder.Processing {
		t.Fatalf("voice confirm failed: confirms=%d phase=%v", f.voiceConfirms, f.voicePhase)
	}
}

func TestSlotsOnEditorAndNarrowWidthConvergence(t *testing.T) {
	f, tt := setup(360, 480, func(f *fixture) {
		f.withSlots = true
		f.status = composer.StatusStreaming
		f.voiceEnabled = true
		f.dark = true
	})

	if f.onEditorCalls == 0 {
		t.Fatal("OnEditor callback was not invoked")
	}
	for _, want := range []string{"TopTraySlot", "HeaderSlot", "Attach", "42%", "FooterSlot"} {
		if _, ok := tt.Access(want); !ok {
			t.Errorf("missing slot content %q", want)
		}
	}

	// At 360 DIP (<= 420 DIP narrow threshold), the delivery mode trigger uses its accessible label and remains interactive.
	click(t, tt, "Queue")
	click(t, tt, "Steer")
	if f.state.SendMode != composer.SendModeSteer {
		t.Fatalf("narrow width mode switch failed: %v", f.state.SendMode)
	}
}
