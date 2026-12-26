package composer_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

type fixture struct {
	update             func()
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

func setup(t testing.TB, width, height int, configure func(*fixture)) (*fixture, *testkit.Harness) {
	f := &fixture{
		state:         composer.NewState(),
		clearOnSubmit: true,
	}
	if configure != nil {
		configure(f)
	}
	tt := testkit.NewDeferred(t, func() {
		c := ui.Current()
		rev := ui.NewSignal(0)
		f.update = func() { rev.Set(rev.Peek() + 1) }
		ui.Watch(rev.Get, func(_, _ int) { c.SetTheme(theme.Theme(f.dark)) })

		structKey := func() struct {
			st   *composer.State
			sh   composer.SubmitShortcut
			sm   composer.SendModeVisibility
			de   bool
			ve   bool
			slot bool
		} {
			rev.Get()
			return struct {
				st   *composer.State
				sh   composer.SubmitShortcut
				sm   composer.SendModeVisibility
				de   bool
				ve   bool
				slot bool
			}{f.state, f.shortcut, f.sendModeVisibility, f.disableExpand, f.voiceEnabled, f.withSlots}
		}
		ui.DynamicOn(structKey, func(_ struct {
			st   *composer.State
			sh   composer.SubmitShortcut
			sm   composer.SendModeVisibility
			de   bool
			ve   bool
			slot bool
		}) {
			opts := composer.Options{
				Status:             func() composer.Status { rev.Get(); return f.status },
				HasAttachments:     func() bool { rev.Get(); return f.hasAttachments },
				SubmitShortcut:     f.shortcut,
				SendModeVisibility: f.sendModeVisibility,
				DisableExpand:      f.disableExpand,
				ReadOnly:           func() bool { rev.Get(); return f.readOnly },
				Voice: composer.VoiceOptions{
					Enabled: f.voiceEnabled,
					Phase:   func() recorder.Phase { rev.Get(); return f.voicePhase },
					Elapsed: durationVal(2 * time.Second),
					Samples: samplesVal([]float32{0.2, 0.5, 0.8}),
					OnStart: func() {
						f.voiceStarts++
						f.voicePhase = recorder.Recording
						f.update()
					},
					OnConfirm: func() {
						f.voiceConfirms++
						f.voicePhase = recorder.Processing
						f.update()
					},
					OnCancel: func() {
						f.voiceCancels++
						f.voicePhase = recorder.Idle
						f.update()
					},
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					f.submits = append(f.submits, ev)
					if f.clearOnSubmit {
						f.state.ClearDraft()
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
				OnEditor: func(ed *ui.TextAreaElement) {
					if ed != nil {
						f.onEditorCalls++
					}
				},
			}
			if f.withSlots {
				opts.TopTray = func() {
					ui.Text("TopTraySlot")
				}
				opts.Header = func() {
					ui.Text("HeaderSlot")
				}
				opts.LeadingToolbar = func() {
					button.Button("Attach", button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}})
				}
				opts.TrailingToolbar = func() {
					ui.Text("42%")
				}
				opts.Footer = func() {
					ui.Text("FooterSlot")
				}
			}
			composer.Composer(f.state, opts).Disabled(func() bool { rev.Get(); return f.disabled })
		})
	}, float32(width), float32(height))
	tt.SetLocale("en")
	tt.Frame()
	return f, tt
}

func click(t *testing.T, tt *testkit.Harness, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q failed: %v", label, err)
	}
}

func TestSubmitShortcutsModEnterAndEnter(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)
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
	if acc, ok := tt.AccessNamed("Message composer"); !ok || acc.Value != "" {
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
	f.update()
	tt.Frame()
	click(t, tt, "Message composer")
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
	f, tt := setup(t, 680, 480, func(f *fixture) {
		f.shortcut = composer.SubmitEnter
		f.voiceEnabled = true
		f.voicePhase = recorder.Recording
		f.state.SelectDraftSlot(1)
		f.state.ReplaceDraft("slot two draft")
		f.state.SelectDraftSlot(0)
	})
	click(t, tt, "Message composer")
	tt.Type("draft")

	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEnter)
	tt.Compose("nihao", 5)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Compose("nihao", 5)
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyEscape)
	tt.Compose("nihao", 5)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Message composer") {
		t.Fatal("Shift+Tab during IME preedit stole focus from editor")
	}
	tt.Compose("nihao", 5)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Message composer") {
		t.Fatal("Tab during IME preedit stole focus from editor")
	}

	if len(f.submits) != 0 {
		t.Fatalf("IME preedit allowed submit: %+v", f.submits)
	}
	if f.state.PlanMode || len(f.planChanges) != 0 {
		t.Fatalf("IME preedit toggled PlanMode: %v %+v", f.state.PlanMode, f.planChanges)
	}
	if f.voiceCancels != 0 {
		t.Fatalf("IME preedit canceled voice recording: %d", f.voiceCancels)
	}
	if f.state.DraftSlotIndex() != 0 || f.state.Text == "slot two draft" {
		t.Fatalf("IME preedit switched draft slot: slot=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}

	// Ending composition without re-clicking restores normal shortcut handling.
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
	f, tt := setup(t, 680, 480, func(f *fixture) {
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
	if _, ok := tt.AccessNamed("Stop"); ok {
		t.Fatal("Stop button should not remain visible when draft is non-empty")
	}
	click(t, tt, "Steer current run")
	if f.stops != 1 || len(f.submits) != 1 || f.submits[0].Mode != composer.SendModeSteer || f.submits[0].Text != "steer this turn" {
		t.Fatalf("non-empty streaming submit = %+v, stops=%d", f.submits, f.stops)
	}

	// Attachments make draft non-empty even with blank text.
	f.hasAttachments = true
	f.update()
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
	f.update()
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
	f, tt := setup(t, 680, 480, func(f *fixture) {
		f.status = composer.StatusIdle
		f.sendModeVisibility = composer.SendModeWhenStreaming
	})

	// Hidden while idle under default SendModeWhenStreaming.
	if _, ok := tt.AccessNamed("Queue"); ok {
		t.Fatal("SendMode trigger should be hidden when idle under SendModeWhenStreaming")
	}

	// Visible when streaming; switching updates SendMode without submitting.
	f.status = composer.StatusStreaming
	f.update()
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
	f.update()
	tt.Frame()
	if _, ok := tt.AccessNamed("Interrupt"); ok {
		t.Fatal("SendMode trigger should be hidden under SendModeHidden")
	}

	// SendModeAlways keeps selector visible while idle.
	f.status = composer.StatusIdle
	f.update()
	f.sendModeVisibility = composer.SendModeAlways
	f.update()
	tt.Frame()
	if _, ok := tt.AccessNamed("Interrupt"); !ok {
		t.Fatal("SendMode trigger should be visible when idle under SendModeAlways")
	}
}

func TestPlanModeShiftTabAndPillToggle(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)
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

func TestDraftBoxCycleAndReplaceDraft(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)
	click(t, tt, "Message composer")
	tt.Type("slot one text")

	// Plain ArrowUp/ArrowDown never switches draft slots.
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	if f.state.DraftSlotIndex() != 0 || f.state.Text != "slot one text" {
		t.Fatalf("plain arrows unexpectedly switched slot: idx=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}

	// Default Alt+Down cycles to slot 2 with an isolated empty draft.
	tt.Key(ui.Alt, ui.KeyDown)
	if f.state.DraftSlotIndex() != 1 || f.state.Text != "" {
		t.Fatalf("after Alt+Down: idx=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}
	tt.Type("slot two text")

	// Default Alt+Down wraps back to slot 1 and restores slot one text.
	tt.Key(ui.Alt, ui.KeyDown)
	if f.state.DraftSlotIndex() != 0 || f.state.Text != "slot one text" {
		t.Fatalf("wrap to slot 0 failed: idx=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}

	// Alt+Up steps backward cyclically to slot 2.
	tt.Key(ui.Alt, ui.KeyUp)
	if f.state.DraftSlotIndex() != 1 || f.state.Text != "slot two text" {
		t.Fatalf("Alt+Up to slot 1 failed: idx=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}

	// ReplaceDraft overwrites only the active slot without touching other slots.
	f.state.ReplaceDraft("replaced slot two")
	tt.Frame()
	if f.state.Text != "replaced slot two" {
		t.Fatalf("ReplaceDraft text = %q", f.state.Text)
	}
	if acc, ok := tt.AccessNamed("Message composer"); !ok || acc.Value != "replaced slot two" {
		t.Fatalf("editor value after ReplaceDraft = %q (ok=%v)", acc.Value, ok)
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if f.state.DraftSlotIndex() != 0 || f.state.Text != "slot one text" {
		t.Fatalf("slot 0 mutated by ReplaceDraft in slot 1: idx=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}
}

func TestExpandCollapsePreservesTextAndUndo(t *testing.T) {
	f, tt := setup(t, 680, 560, nil)
	click(t, tt, "Message composer")
	tt.Type("keep across expand")

	click(t, tt, "Expand composer")
	if !f.state.Expanded || len(f.expandChanges) != 1 || !f.expandChanges[0] {
		t.Fatalf("expand failed: expanded=%v changes=%+v", f.state.Expanded, f.expandChanges)
	}
	if f.state.Text != "keep across expand" {
		t.Fatalf("text lost on expand: %q", f.state.Text)
	}
	// Pointer click on Expand keeps editor focus via KeepFocus() (#8), so native
	// undo works immediately without refocusing the editor.
	if !tt.Focused("Message composer") {
		t.Fatal("clicking Expand composer unexpectedly stole focus from editor")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.state.Text != "" {
		t.Fatalf("undo lost after expand: %q", f.state.Text)
	}
	tt.Type("after expand")
	click(t, tt, "Collapse composer")
	if f.state.Expanded || len(f.expandChanges) != 2 || f.expandChanges[1] {
		t.Fatalf("collapse failed: expanded=%v changes=%+v", f.state.Expanded, f.expandChanges)
	}
	if !tt.Focused("Message composer") {
		t.Fatal("clicking Collapse composer unexpectedly stole focus from editor")
	}
	if f.state.Text != "after expand" {
		t.Fatalf("text lost on collapse: %q", f.state.Text)
	}

	// Expand button remains keyboard-focusable via Tab and activatable via Enter (#8).
	reached := false
	for i := 0; i < 8; i++ {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Expand composer") {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("Expand composer button was not reachable via keyboard Tab")
	}
	tt.Key(0, ui.KeyEnter)
	if !f.state.Expanded {
		t.Fatal("Enter on focused Expand composer button did not toggle Expanded")
	}
}

func TestVoiceRecorderIntegrationAndEscapeCancel(t *testing.T) {
	f, tt := setup(t, 680, 480, func(f *fixture) {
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
	f, tt := setup(t, 360, 480, func(f *fixture) {
		f.withSlots = true
		f.status = composer.StatusStreaming
		f.voiceEnabled = true
		f.dark = true
	})

	if f.onEditorCalls == 0 {
		t.Fatal("OnEditor callback was not invoked")
	}
	for _, want := range []string{"TopTraySlot", "HeaderSlot", "Attach", "42%", "FooterSlot"} {
		if _, ok := tt.AccessNamed(want); !ok {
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

func TestReplaceDraftWithReferences(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)

	text := "#same #same review"
	refs := []composer.Reference{
		{
			ID:        "acct-a",
			Trigger:   composer.TriggerEntity,
			Category:  "model",
			Token:     "#same",
			RuneStart: 0,
			RuneEnd:   5,
			Meta:      map[string]string{"account": "A"},
		},
		{
			ID:        "acct-b",
			Trigger:   composer.TriggerEntity,
			Category:  "model",
			Token:     "#same",
			RuneStart: 6,
			RuneEnd:   11,
			Meta:      map[string]string{"account": "B"},
		},
		{
			ID:        "invalid-oob",
			Trigger:   composer.TriggerEntity,
			Token:     "#missing",
			RuneStart: 50,
			RuneEnd:   58,
		},
		{
			ID:        "invalid-overlap",
			Trigger:   composer.TriggerEntity,
			Token:     "#same",
			RuneStart: 0,
			RuneEnd:   5,
		},
	}

	f.state.ReplaceDraftWithReferences(text, refs)
	tt.Frame()

	got := f.state.References()
	if len(got) != 2 || got[0].ID != "acct-a" || got[1].ID != "acct-b" {
		t.Fatalf("ReplaceDraftWithReferences refs = %+v, want [acct-a, acct-b]", got)
	}
	if got[0].Meta["account"] != "A" || got[1].Meta["account"] != "B" {
		t.Fatalf("ReplaceDraftWithReferences lost metadata: %+v", got)
	}

	// Submitting carries restored structured references intact (#15).
	click(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 2 {
		t.Fatalf("submit after ReplaceDraftWithReferences = %+v", f.submits)
	}
	if f.submits[0].References[0].ID != "acct-a" || f.submits[0].References[1].ID != "acct-b" {
		t.Fatalf("submit references = %+v, want [acct-a, acct-b]", f.submits[0].References)
	}
}

func TestInPlaceVoiceButtonStaysFixedAndSameFrameDraftUpdatesSend(t *testing.T) {
	f, tt := setup(t, 680, 480, func(f *fixture) {
		f.status = composer.StatusStreaming
		f.voiceEnabled = true
	})

	// Fixed 28x28 in-place voice button does not grow or cover siblings when Recording or Processing.
	idleRect, ok := tt.Find("Start recording")
	if !ok {
		t.Fatal("missing idle voice button")
	}
	click(t, tt, "Start recording")
	recRect, ok := tt.Find("Finish recording")
	if !ok {
		t.Fatal("missing active voice finish button")
	}
	if recRect.W != idleRect.W || recRect.H != idleRect.H || recRect.X != idleRect.X {
		t.Fatalf("voice button shifted/expanded in-place: idle=%+v recording=%+v", idleRect, recRect)
	}
	// Cancel via Escape while voice button itself holds focus.
	tt.Key(0, ui.KeyEscape)
	if f.voiceCancels != 1 || f.voicePhase != recorder.Idle {
		t.Fatalf("Escape on focused voice button did not cancel: cancels=%d phase=%v", f.voiceCancels, f.voicePhase)
	}

	// Typing into an empty streaming composer must update Send/Stop on the same frame without 1-frame lag.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop"); !ok {
		t.Fatal("expected Stop button while streaming with empty draft")
	}
	click(t, tt, "Message composer")
	tt.Type("hi")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Stop"); ok {
		t.Fatal("primary button lagged on Stop after typing into streaming composer")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Queue message"); !ok {
		t.Fatal("expected Queue message button immediately after typing into streaming composer")
	}
}

func TestHistoryRecallPreservesStructuredReferences(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)
	text := "#sol(xhigh) review"
	refs := []composer.Reference{{
		ID:        "model-sol",
		Trigger:   composer.TriggerEntity,
		Category:  "model",
		Token:     "#sol(xhigh)",
		Label:     "Row-6.2 Sol",
		Variant:   "xhigh",
		RuneStart: 0,
		RuneEnd:   11,
		Meta:      map[string]string{"provider": "team01"},
	}}
	f.state.ReplaceDraftWithReferences(text, refs)
	tt.Frame()

	// Switch to slot 2, write a separate draft, submit slot 2, and confirm slot 1 retains its references.
	click(t, tt, "Message composer")
	tt.Key(ui.Alt, ui.KeyDown)
	if f.state.DraftSlotIndex() != 1 || len(f.state.References()) != 0 {
		t.Fatalf("slot 2 inherited slot 1 references: idx=%d refs=%+v", f.state.DraftSlotIndex(), f.state.References())
	}
	tt.Type("second slot message")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || f.submits[0].Text != "second slot message" || f.state.Text != "" {
		t.Fatalf("slot 2 submit failed: submits=%+v text=%q", f.submits, f.state.Text)
	}

	tt.Key(ui.Alt, ui.KeyUp)
	if f.state.DraftSlotIndex() != 0 || f.state.Text != text {
		t.Fatalf("slot 1 text lost after slot 2 submit: idx=%d text=%q", f.state.DraftSlotIndex(), f.state.Text)
	}
	gotRefs := f.state.References()
	if len(gotRefs) != 1 || gotRefs[0].ID != "model-sol" || gotRefs[0].Variant != "xhigh" || gotRefs[0].Meta["provider"] != "team01" {
		t.Fatalf("slot 1 lost structured references across slot round-trip: %+v", gotRefs)
	}
}

func TestVoiceEscapeOwnership(t *testing.T) {
	f, tt := setup(t, 680, 480, func(f *fixture) {
		f.voiceEnabled = true
		f.voicePhase = recorder.Recording
		f.withSlots = true
	})
	click(t, tt, "Attach")
	tt.Key(0, ui.KeyEscape)
	if f.voiceCancels != 0 {
		t.Fatal("Escape from a different button canceled recording")
	}
	f.readOnly = true
	f.update()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	if f.voiceCancels != 0 {
		t.Fatal("Escape from a read-only editor canceled recording")
	}
}

func TestDraftSlotReferencesBelongToTheirSlot(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)
	const draft = "@issue inspect"
	click(t, tt, "Message composer")

	// Slot 0 holds tracked reference "slot-a".
	f.state.ReplaceDraftWithReferences(draft, []composer.Reference{
		{ID: "slot-a", Trigger: composer.TriggerMention, Token: "@issue", RuneEnd: 6},
	})
	tt.Frame()

	// Slot 1 holds identical plain text with NO structured reference.
	tt.Key(ui.Alt, ui.KeyDown)
	f.state.ReplaceDraft(draft)
	tt.Frame()
	if refs := f.state.References(); len(refs) != 0 {
		t.Fatalf("plain slot 1 inherited slot 0 references: %+v", refs)
	}

	// Switching back to slot 0 restores "slot-a".
	tt.Key(ui.Alt, ui.KeyUp)
	refs := f.state.References()
	if f.state.Text != draft || len(refs) != 1 || refs[0].ID != "slot-a" {
		t.Fatalf("slot 0 lost its reference: text=%q refs=%+v", f.state.Text, refs)
	}
}

func TestVoicePressDoesNotCrossHostPhaseChange(t *testing.T) {
	f, tt := setup(t, 680, 480, func(f *fixture) { f.voiceEnabled = true })
	r, ok := tt.Find("Start recording")
	if !ok {
		t.Fatal("missing record button")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	f.voicePhase = recorder.Recording
	f.update()
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	if f.voiceConfirms != 0 || f.voiceStarts != 0 {
		t.Fatalf("press crossed phases: starts=%d confirms=%d", f.voiceStarts, f.voiceConfirms)
	}
}

func TestComposerDoubleEscapeUsesWindowClock(t *testing.T) {
	var state composer.State
	stops := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(&state, composer.Options{
			Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopDouble,
			OnStop: func() { stops++ },
		})
	})
	click(t, tt, "Message composer")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeyEscape)
	if stops != 0 || !state.EscapeStopArmed(tt.Now()) {
		t.Fatalf("late Escape should start a new confirmation window, stops=%d", stops)
	}
	tt.Key(0, ui.KeyEscape)
	if stops != 1 || state.EscapeStopArmed(tt.Now()) {
		t.Fatalf("fresh double Escape should stop once, stops=%d", stops)
	}
}

func TestComposerUnavailableRetiresArmedEscapeWithoutIdleFrames(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "hidden route", "window hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			state.EnqueueBlock("queued", nil, nil)
			unavailable := ui.NewSignal(false)
			builds, stops := 0, 0
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				builds++
				testkit.WithReducedMotion(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).
						Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).Children(func() {
						composer.Composer(&state, composer.Options{
							Status:     statusVal(composer.StatusStreaming),
							EscapeStop: composer.EscapeStopDouble,
							OnStop:     func() { stops++ },
						}).Disabled(func() bool { return unavailable.Get() && mode == "disabled" })
					})
				})
			})
			click(t, tt, "Message composer")
			tt.Key(0, ui.KeyEscape)
			if !state.EscapeStopArmed(tt.Now()) || stops != 0 {
				t.Fatalf("first Escape failed to arm cancellation, stops=%d", stops)
			}

			unavailable.Set(true)
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			if state.EscapeStopArmed(tt.Now()) {
				t.Fatal("unavailable Composer retained its armed Escape")
			}
			before := builds
			tt.Advance(time.Second)
			if builds != before || (tt.FrameRequested() || tt.Animating()) {
				t.Fatalf("unavailable Composer scheduled %d idle builds", builds-before)
			}

			unavailable.Set(false)
			if mode == "window hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			click(t, tt, "Message composer")
			tt.Key(0, ui.KeyEscape)
			if !state.EscapeStopArmed(tt.Now()) || stops != 0 || len(state.OrchestrationBlocks()) != 1 {
				t.Fatalf("return did not require a fresh confirmation or lost queued data, stops=%d blocks=%v", stops, state.OrchestrationBlocks())
			}
		})
	}
}

func TestComposerInvalidMaxWidthUsesUnconstrainedWidth(t *testing.T) {
	width := float32(0)
	amount := ui.NewSignal(width)
	var state composer.State
	var bounds ui.Rect
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		ui.DynamicOn(amount.Get, func(w float32) {
			e := composer.Composer(&state, composer.Options{MaxWidth: w})
			ui.Watch(e.Size().Get, func(_, _ ui.Size) { bounds = e.Bounds() })
		})
	})
	tt.Frame()
	want := bounds
	if want.W != 712 {
		t.Fatalf("unconstrained Composer bounds = %v", want)
	}
	for _, width = range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		amount.Set(width)
		tt.Frame()
		tt.Frame()
		if bounds != want {
			t.Errorf("MaxWidth %v produced %v, want %v", width, bounds, want)
		}
	}
}

func TestDoubleEscapeHintAndStopAtDeadline(t *testing.T) {
	for _, delay := range []time.Duration{699 * time.Millisecond, 700 * time.Millisecond, 701 * time.Millisecond} {
		t.Run(delay.String(), func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			stops := 0
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				composer.Composer(state, composer.Options{
					Status: statusVal(composer.StatusStreaming), EscapeStop: composer.EscapeStopDouble,
					OnStop: func() { stops++ },
				})
			})
			click(t, tt, "Message composer")
			tt.Advance(time.Minute)
			armedAt := tt.Now()
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			hint := func() bool {
				_, ok := tt.AccessByRole(ui.RoleStatus, "Press Esc again to stop generating")
				return ok
			}
			if !hint() {
				t.Error("missing hint after first Escape")
			}
			// Input and Advance each finish with a 16 ms frame.
			tt.Advance(delay - tt.Now().Sub(armedAt) - 16*time.Millisecond)
			armed := delay <= 700*time.Millisecond
			if hint() != armed || state.EscapeStopArmed(tt.Now()) != armed {
				t.Errorf("hint = %v, want armed = %v", hint(), armed)
			}
			tt.Key(0, ui.KeyEscape)
			if (stops == 1) != armed || state.EscapeStopArmed(tt.Now()) == armed {
				t.Errorf("after second Escape: stops = %d, armed = %v", stops, state.EscapeStopArmed(tt.Now()))
			}
		})
	}
}

func TestRemovedCheckoutStartsNewUndoHistory(t *testing.T) {
	f, tt := setup(t, 680, 560, nil)
	f.state.Text = "original draft"
	b := f.state.EnqueueBlock("queued text", nil, nil)
	if !f.state.CheckoutBlock(b.ID) {
		t.Fatal("checkout failed")
	}
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type(" edited")
	if _, ok := f.state.RemoveBlock(b.ID); !ok {
		t.Fatal("removal failed")
	}
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if f.state.Text != "original draft" {
		t.Fatalf("undo crossed checkout boundary: %q", f.state.Text)
	}
}

func TestComposerVisibleMountAfterSizeWatcherKeepsFirstFrameToolbarLayout(t *testing.T) {
	ui.TakeTurn(t)
	var state composer.State
	t.Cleanup(state.Close)
	show := ui.NewSignal(false)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
			// Register a Size watcher before any InView watcher so checkSizes runs
			// before checkInView during the afterFrame pass when Composer mounts.
			header := ui.Box().Style(s.Width(s.Fill), s.Height(24))
			_ = header.Size()
			ui.Show(show.Get, func() {
				composer.Composer(&state, composer.Options{
					Toolbar: composer.ToolbarOptions{
						Actions: func() []composer.ToolbarAction {
							return []composer.ToolbarAction{{ID: "attach", Label: "Add files"}}
						},
					},
				})
			})
		})
	})
	show.Set(true)
	tt.Frame()
	if err := tt.Click("More actions"); err != nil {
		t.Fatalf("first-frame More actions click failed after earlier Size watcher: %v", err)
	}
}

func TestReactiveVoiceAndSendTooltips(t *testing.T) {
	reason := ui.NewSignal("Microphone unavailable")
	phase := ui.NewSignal(recorder.Idle)
	status := ui.NewSignal(composer.StatusIdle)
	state := composer.NewState()
	starts := 0
	h := testkit.New(t, func() {
		composer.Composer(state, composer.Options{
			Status: status.Get, OnStop: func() {}, OnSubmit: func(composer.SubmitEvent) {},
			Voice: composer.VoiceOptions{Enabled: true, Phase: phase.Get, Unavailable: reason.Get, OnStart: func() { starts++ }},
		})
	}, testkit.WithSize(820, 380), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func(label string, disabled bool) {
		t.Helper()
		h.MoveTo(ui.Point{X: 1, Y: 370})
		h.Frame()
		info := h.MustAccessByRole(ui.RoleButton, label)
		if info.Disabled != disabled {
			t.Fatalf("%s disabled=%v", label, info.Disabled)
		}
		h.MoveTo(testkit.AccessCenter(info))
		h.Advance(time.Second)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok || !h.HasText(label) {
			t.Fatalf("missing tooltip %q: %v", label, h.Texts())
		}
	}
	check(reason.Peek(), true)
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, reason.Peek())))
	if starts != 0 {
		t.Fatal("unavailable microphone started")
	}
	reason.Set("")
	check("Start recording", false)
	for _, active := range []recorder.Phase{recorder.Recording, recorder.Processing} {
		phase.Set(active)
		h.Frame()
		reason.Set("Microphone unavailable")
		check(reason.Peek(), true)
		reason.Set("")
	}
	phase.Set(recorder.Idle)
	status.Set(composer.StatusStreaming)
	check("Stop", false)
	status.Set(composer.StatusSubmitting)
	check("Sending", true)
}

func TestLiveSubmitShortcutAndUsageKeepEditor(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.SetSubmitShortcut(composer.SubmitModEnter)
	st.SetUsageBorderEnabled(true)
	var editor *ui.TextAreaElement
	var remount *ui.Signal[int]
	var sent []string
	var usageReads int
	h := testkit.New(t, func() {
		remount = ui.NewSignal(0)
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.DynamicOn(remount.Get, func(_ int) {
				composer.Composer(st, composer.Options{
					Label:          func() string { return "Draft" },
					SubmitShortcut: composer.SubmitEnter,
					OnEditor:       func(ed *ui.TextAreaElement) { editor = ed },
					OnSubmit:       func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) },
					UsageBorder: composer.UsageBorderOptions{
						Remaining: func() float64 { usageReads++; return 72 },
					},
				})
			})
		})
	}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	focus := func() { h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Draft"))) }
	focus()
	h.Type("hello world")
	h.Frame()
	sendHint := func() string { return h.MustAccessByRole(ui.RoleButton, "Send").Description }
	if hint := sendHint(); hint != "Send (Enter)" || usageReads != 0 {
		t.Fatalf("unmounted update leaked into initial options: %q, reads=%d", hint, usageReads)
	}
	first := editor
	editor.SetTextSelection(2, 7)
	h.Frame()
	st.SetSubmitShortcut(composer.SubmitModEnter)
	st.SetUsageBorderEnabled(true)
	h.Frame()
	if a, b := editor.TextSelection(); a != 2 || b != 7 || editor != first || usageReads == 0 {
		t.Fatalf("live update changed selection or editor, or missed usage: %d..%d same=%v reads=%d", a, b, editor == first, usageReads)
	}
	want := "Send (Ctrl+Enter)"
	if ui.Cmd == ui.Super {
		want = "Send (⌘+Enter)"
	}
	if got := sendHint(); got != want {
		t.Fatalf("updated send hint = %q, want %q", got, want)
	}
	h.Type("X")
	h.Frame()
	if st.Text != "heXorld" {
		t.Fatalf("replacement = %q", st.Text)
	}
	st.SetSubmitShortcut(composer.SubmitEnter)
	st.SetUsageBorderEnabled(false)
	h.Frame()
	usageReads = 0
	h.Key(ui.Cmd, ui.KeyZ)
	h.Frame()
	if st.Text != "hello world" || usageReads != 0 {
		t.Fatalf("undo = %q, disabled border reads = %d", st.Text, usageReads)
	}
	st.SetSubmitShortcut(composer.SubmitModEnter)
	h.Frame()
	editor.SetTextSelection(11, 11)
	h.Key(0, ui.KeyEnter)
	h.Type("next")
	h.Frame()
	if len(sent) != 0 || st.Text != "hello world\nnext" {
		t.Fatalf("Enter sent %q or failed to insert newline: %q", sent, st.Text)
	}
	h.Key(ui.Cmd, ui.KeyEnter)
	h.Frame()
	if len(sent) != 1 || sent[0] != "hello world\nnext" {
		t.Fatalf("modified Enter sent %q", sent)
	}
	st.SetSubmitShortcut(composer.SubmitEnter)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if len(sent) != 2 || editor != first {
		t.Fatalf("switching back sent %q, same editor = %v", sent, editor == first)
	}
	st.SetSubmitShortcut(composer.SubmitModEnter)
	st.SetUsageBorderEnabled(true)
	h.Frame()
	remount.Set(1)
	h.Frame()
	usageReads = 0
	focus()
	h.Type("!")
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if len(sent) != 3 || editor == first || usageReads != 0 {
		t.Fatalf("new mount did not use its own options: sent %q same=%v reads=%d", sent, editor == first, usageReads)
	}
	st.Close()
	st.SetSubmitShortcut(composer.SubmitModEnter)
	st.SetUsageBorderEnabled(true)
	h.Frame()
	if usageReads != 0 {
		t.Fatal("closed composer resumed reading usage")
	}
}

func TestLiveSubmitShortcutKeepsPreedit(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	var editor *ui.TextAreaElement
	h := testkit.New(t, func() {
		composer.Composer(st, composer.Options{
			Label:    func() string { return "Draft" },
			OnEditor: func(ed *ui.TextAreaElement) { editor = ed },
			OnSubmit: func(composer.SubmitEvent) { t.Fatal("submitted while composing") },
		})
	}, testkit.WithSize(720, 320))
	h.Frame()
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Draft")))
	h.Type("draft")
	h.Compose("nihao", 5)
	first := editor
	st.SetSubmitShortcut(composer.SubmitEnter)
	st.SetUsageBorderEnabled(true)
	h.Frame()
	if editor != first || !editor.Composing() {
		t.Fatal("changing preferences interrupted composition")
	}
	h.Key(0, ui.KeyEnter)
	h.Compose("", 0)
	if st.Text != "draft" {
		t.Fatalf("changing preferences modified the draft: %q", st.Text)
	}
}

func TestComposerOnTextChangeTracksTypingUndoRedoAndIgnoresReplaceDraft(t *testing.T) {
	st := composer.NewState()
	var seen []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(theme.SpacePanel)).Children(func() {
			composer.Composer(st, composer.Options{
				Label:        func() string { return "Draft" },
				OnTextChange: func(text string) { seen = append(seen, text) },
			})
		})
	}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
	h.Frame()

	// Programmatic ReplaceDraft and ClearDraft must not fire OnTextChange.
	st.ReplaceDraft("loaded")
	h.Frame()
	st.ClearDraft()
	h.Frame()
	if len(seen) != 0 {
		t.Fatalf("programmatic draft updates fired OnTextChange: %v", seen)
	}

	// Typing fires OnTextChange once per user edit.
	input := h.MustAccessByRole(ui.RoleTextField, "Draft")
	h.ClickAt(testkit.AccessCenter(input))
	h.Type("hello")
	h.Frame()
	if len(seen) == 0 || seen[len(seen)-1] != "hello" {
		t.Fatalf("expected OnTextChange to receive %q, got %v", "hello", seen)
	}

	// Native undo and redo fire OnTextChange even without Element.OnChange.
	beforeUndo := len(seen)
	h.Key(ui.Cmd, ui.KeyZ)
	h.Frame()
	if len(seen) <= beforeUndo || seen[len(seen)-1] != "" {
		t.Fatalf("expected undo OnTextChange to clear text, got %v", seen)
	}
	beforeRedo := len(seen)
	h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	h.Frame()
	if len(seen) <= beforeRedo || seen[len(seen)-1] != "hello" {
		t.Fatalf("expected redo OnTextChange to restore %q, got %v", "hello", seen)
	}
}
