package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/taskmonitor"
	"github.com/mira-lake/mila-ui/x/working"
)

func sessionTester(t *testing.T, state *sessionViewState, configure func(*sessionViewOptions)) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	shown := ui.NewSignal(true)
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(shown, func() {
			o := sessionViewOptions{Locale: "en", ReduceMotion: true, B2Data: defaultSessionB2Data("en", b2ContextMeta{}, nil)}
			if configure != nil {
				configure(&o)
			}
			renderSessionView(state, o)
		})
	}, 1280, 930, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	return tt, shown
}

func focusSessionInput(t *testing.T, tt *ui.Tester) {
	t.Helper()
	input, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
	if !ok {
		t.Fatal("missing message composer")
	}
	tt.ClickAt(ui.Point{X: input.Bounds.X + 24, Y: input.Bounds.Y + 16})
	if !tt.Focused("Message composer") {
		t.Fatal("composer did not take focus")
	}
}

func TestSessionInputThroughTurnAndWorkspaceUpdates(t *testing.T) {
	var state sessionViewState
	defer state.close()
	visible := ui.NewSignal(true)
	quota := ui.NewSignal(0.5)
	files := ui.NewSignal("src/first.go")
	tt, _ := sessionTester(t, &state, func(o *sessionViewOptions) {
		o.ProviderRemaining = func(string) (float64, bool) { return quota.Get(), true }
		o.WorkspaceFilesFunc = func() []string { return []string{files.Get()} }
		o.EnvFooter = &sessionEnvFooterData{VisibleFunc: visible.Get, ProjectLabel: "project"}
	})
	focusSessionInput(t, tt)
	tt.Type("first turn")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("first turn") || !tt.HasText("Working") || state.composer.Text != "" {
		t.Fatalf("submission: %q, %v", state.composer.Text, tt.Texts())
	}
	anchor := state.transcript.anchors["extra-user-1"]
	if !anchor.Valid() {
		t.Fatal("missing submitted turn anchor")
	}
	tt.Type("second draft")
	tt.Compose("ni", 2)
	quota.Set(0.35)
	files.Set("src/second.go")
	visible.Set(false)
	r := state.script
	tt.Advance(300 * time.Millisecond)
	if !r.reply.streaming.Peek() || r.reply.source.Peek() == "" || !strings.HasPrefix(r.text, r.reply.source.Peek()) || r.reply.source.Peek() == r.text {
		t.Fatal("missing partial reply during composition")
	}
	tt.Advance(10 * time.Second)
	if r.reply.source.Peek() != r.text || r.reply.streaming.Peek() {
		t.Fatal("missing final reply")
	}
	if !tt.HasText("Completed") || !tt.Focused("Message composer") {
		t.Fatal("completion lost status or focus")
	}
	if _, ok := tt.Find("Bottom environment bar"); ok {
		t.Fatal("footer did not follow the host")
	}
	tt.Key(0, ui.KeyEnter)
	if len(state.transcript.extraMsgs) != 1 {
		t.Fatal("submitted while composing")
	}
	tt.Type("你")
	if state.composer.Text != "second draft你" {
		t.Fatalf("committed draft %q", state.composer.Text)
	}
	if !tt.Command("undo") || state.composer.Text == "second draft你" {
		t.Fatalf("undo did not change the draft %q", state.composer.Text)
	}
	if !tt.Command("redo") || state.composer.Text != "second draft你" {
		t.Fatalf("lost undo or redo, draft %q", state.composer.Text)
	}
	tt.Key(0, ui.KeyEnter)
	if !anchor.Valid() || len(state.transcript.extraMsgs) != 2 || !tt.HasText("second draft你") {
		t.Fatal("adding a turn lost the preceding turn or the draft")
	}
}

// Session fixtures use the native tester directly. Only the already queued
// caret tick may survive removal, and it must retire without painting.
func unmountFocusedSession(t *testing.T, tt *ui.Tester, shown *ui.Signal[bool], label string) {
	t.Helper()
	next, ok := tt.NextTimer()
	if !tt.Focused(label) || !ok || next > 530*time.Millisecond {
		t.Fatalf("missing focused %s or caret tick: %v, %v", label, next, ok)
	}
	shown.Set(false)
	if tt.Focused(label) {
		t.Fatalf("%s retained focus", label)
	}
	if after, pending := tt.NextTimer(); pending && (tt.Timers() != 1 || after < next || after > 530*time.Millisecond) {
		t.Fatalf("unexpected timer after removal: %d timers due in %v, earliest was %v", tt.Timers(), after, next)
	}
	tt.Frame()
	tt.Frame()
	if active, _ := tt.TextInputActive(); active || tt.Animating() || tt.FrameRequested() {
		t.Fatal("session stayed active after removal")
	}
	before := tt.Stats()
	// Cross one full blink interval, then check twenty more idle frames.
	for range 530/16 + 1 + 20 {
		tt.Frame()
		if tt.Animating() || tt.FrameRequested() {
			t.Fatal("retired command requested a frame")
		}
	}
	if after := tt.Stats(); tt.Timers() != 0 || after.Painted != before.Painted || after.Layers != before.Layers || after.Made != before.Made || after.Bindings != before.Bindings {
		t.Fatalf("work after session removal: timers=%d before=%+v after=%+v", tt.Timers(), before, after)
	}
}

func TestSessionCommandsAndDeadlines(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, shown := sessionTester(t, &state, nil)
	focusSessionInput(t, tt)
	tt.Type("/plan")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !state.composer.PlanMode || state.composer.Text != "" || len(state.transcript.extraMsgs) != 0 {
		t.Fatalf("plan command left %q, mode %v", state.composer.Text, state.composer.PlanMode)
	}
	tt.Type("/compact")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.compaction.Peek().Phase != meter.ContextCompactionRunning {
		t.Fatalf("compaction did not start, draft %q", state.composer.Text)
	}
	before := state.context.Snapshot()
	tt.Type("preserved")
	tt.Advance(time.Second)
	if state.compaction.Peek().Phase != meter.ContextCompactionDone || state.context.Snapshot().Used.Amount >= before.Used.Amount || state.composer.Text != "preserved" {
		t.Fatal("compaction lost the draft or failed to release context")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !state.working.turn.Peek().running() {
		t.Fatal("turn did not start")
	}
	tt.Type("next draft")
	state.queuePaused.Set(true)
	state.composer.EnqueueSubmission(composer.SubmitEvent{Text: "queued", DraftAttachments: []composer.QueuedAttachment{{ID: "one", Name: "note"}}})
	unmountFocusedSession(t, tt, shown, "Message composer")
	tt.Frame()
	if state.mounted != nil || tt.Timers() != 0 || len(state.transcript.anchors) > 0 {
		t.Fatalf("pending after unmount: %d timers, %d anchors", tt.Timers(), len(state.transcript.anchors))
	}
	tt.Advance(10 * time.Second)
	if !state.working.turn.Peek().running() {
		t.Fatal("unmounted session took a timer callback")
	}
	shown.Set(true)
	tt.Frame()
	tt.Frame()
	if state.working.turn.Peek().execution != working.ExecutionCompleted || state.composer.Text != "next draft" || state.composer.OrchestrationMessageCount() != 1 {
		t.Fatalf("return: %+v, %q, queue %d", *state.working.turn.Peek(), state.composer.Text, state.composer.OrchestrationMessageCount())
	}
	block, ok := state.composer.NextDispatchableBlock()
	if !ok || len(block.Messages) != 1 || block.Messages[0].Text != "queued" || len(block.Messages[0].Attachments) != 1 || block.Messages[0].Attachments[0].Name != "note" {
		t.Fatalf("lost pending message data on remount: %+v", block)
	}
}

func TestSessionPasteAndStop(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, shown := sessionTester(t, &state, nil)
	focusSessionInput(t, tt)
	tt.SetClipboard(strings.Repeat("diagnostic line\n", 14))
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("14 lines") || !state.working.turn.Peek().running() {
		t.Fatal("missing submitted paste")
	}
	if label, ok := tt.AccessNamed("14 lines"); !ok || label.Bounds.W < 48 || label.Bounds.H <= 0 {
		t.Fatalf("paste-only message left no room for metadata: %+v", label.Bounds)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.working.turn.Peek().execution != working.ExecutionStopped || state.mounted.cancel != nil {
		t.Fatal("stop retained a pending turn")
	}
	unmountFocusedSession(t, tt, shown, "Message composer")
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("retained %d timers", tt.Timers())
	}
}

func TestSessionRecordingAndCompactionLifecycle(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, shown := sessionTester(t, &state, nil)
	focusSessionInput(t, tt)
	tt.Type("before")
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(1100 * time.Millisecond)
	if v := *state.voice.Peek(); v.phase != recorder.Recording || v.elapsed != time.Second {
		t.Fatalf("recording %+v", v)
	}
	if err := tt.Click("Finish recording"); err != nil {
		t.Fatal(err)
	}
	tt.SetWindowHidden(true)
	if tt.Timers() != 0 {
		t.Fatalf("hidden recording left %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if state.composer.Text != "before" {
		t.Fatal("hidden window received a transcript")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if state.voice.Peek().phase != recorder.Idle || !strings.HasPrefix(state.composer.Text, "before Check alignment") {
		t.Fatalf("transcription did not resume: %q", state.composer.Text)
	}
	focusSessionInput(t, tt)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("/compact")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.compaction.Peek().Phase != meter.ContextCompactionRunning {
		t.Fatal("compact command not accepted")
	}
	updated := state.context.Snapshot()
	updated.Ref.Snapshot = "new-snapshot"
	if !state.context.Update(state.context.Snapshot().Ref, updated) {
		t.Fatal("could not replace context")
	}
	tt.Advance(time.Second)
	if state.context.Snapshot().Ref != updated.Ref || state.compaction.Peek().Phase != meter.ContextCompactionCancelled {
		t.Fatal("stale compaction replaced a newer snapshot")
	}
	if err := tt.Click("Start recording"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Finish recording"); err != nil {
		t.Fatal(err)
	}
	state.close()
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("closed session left %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if state.composer.Text != "" {
		t.Fatalf("late result after close %q", state.composer.Text)
	}
}

func TestSessionOutlineAndQuestion(t *testing.T) {
	var state sessionViewState
	defer state.close()
	changes := 0
	tt, _ := sessionTester(t, &state, func(o *sessionViewOptions) { o.OnPrefsChange = func() { changes++ } })
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Search conversation") {
		t.Fatal("missing search focus")
	}
	if err := tt.Click("Question · Confirm default companion cards"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Open turn directory") || state.activeID.Peek() != "turn-2-qa" || state.canvas.Scroll.Y() == 0 {
		t.Fatalf("navigate: %q at %v", state.activeID.Peek(), state.canvas.Scroll.Y())
	}
	if err := tt.Click("Keep all 4 cards with Execution plan folded"); err != nil {
		t.Fatal(err)
	}
	if state.transcript.qaChoice.Peek() != "four-cards" {
		t.Fatal("radio did not change selection")
	}
	button, ok := tt.AccessByRole(ui.RoleButton, "Apply & confirm")
	if !ok {
		t.Fatal("missing confirm button")
	}
	for _, other := range []int{1, 2} {
		a := state.transcript.anchors["turn-2-qa"].Bounds()
		b := button.Bounds.Center()
		tt.Press(ui.Point{X: a.X + 18, Y: a.Y + 10}, 0)
		tt.PressButton(b, other, 1)
		tt.Release(b)
		tt.ReleaseButton(b, other)
		if state.transcript.qaConfirmed.Peek() || changes != 0 {
			t.Fatal("secondary press transferred confirm action")
		}
	}
	if err := tt.Focus("Apply & confirm"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("Answered") || !state.fallbackB2Prefs.IsVisible(b2CardPlanID) || changes != 1 {
		t.Fatalf("confirmation failed: %v, %d", state.transcript.qaConfirmed.Peek(), changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Execution plan"); !ok {
		t.Fatal("missing plan after confirmation")
	}
	if err := tt.Click("Enable auto compact"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Disable cache policy"); !ok {
		t.Fatal("cache policy toggle failed")
	}
}

func TestSessionTaskStateFollowsLocale(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, _ := sessionTester(t, &state, func(o *sessionViewOptions) { o.Locale = "" })
	if err := tt.Click("Background tasks"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && strings.Contains(node.Name, "Stop") && strings.Contains(node.Name, "go test") {
			tt.MoveTo(node.Bounds.Center())
			tt.Frame()
			tt.ClickAt(node.Bounds.Center())
			break
		}
	}
	tt.Frame()
	if (*state.working.taskItems.Peek())[0].Status != taskmonitor.TaskCanceled {
		t.Fatal("stop did not update the task")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleList, "后台任务"); !open {
		if err := tt.Click("后台任务"); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "go test ./internal/showcase/workbench/...，构建，已取消"); !ok {
		t.Fatal("task status lost on locale change")
	}
}

func TestSessionRecordingStaysWithCurrentDraft(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, _ := sessionTester(t, &state, nil)
	record := func() {
		t.Helper()
		for _, action := range []string{"Start recording", "Finish recording"} {
			if err := tt.Click(action); err != nil {
				t.Fatal(err)
			}
		}
	}
	record()
	focusSessionInput(t, tt)
	tt.Compose("ni", 2)
	tt.Advance(time.Second)
	if state.composer.Text != "" {
		t.Fatalf("transcription replaced marked text: %q", state.composer.Text)
	}
	tt.Type("你")
	tt.Frame()
	if !strings.HasPrefix(state.composer.Text, "你 Check alignment") {
		t.Fatalf("transcription did not follow committed text: %q", state.composer.Text)
	}
	record()
	focusSessionInput(t, tt)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if len(state.transcript.extraMsgs) != 1 || state.composer.Text != "" {
		t.Fatalf("late transcription after submit: %q", state.composer.Text)
	}
	record()
	if !state.composer.SelectDraftSlot(1) {
		t.Fatal("failed to change draft slot")
	}
	tt.Frame()
	tt.Advance(time.Second)
	if state.composer.Text != "" {
		t.Fatalf("result delivered to another slot: %q", state.composer.Text)
	}
	record()
	queued := state.composer.EnqueueBlock("queued", nil, []composer.QueuedAttachment{{ID: "one", Name: "note"}})
	if !state.composer.CheckoutBlock(queued.ID) {
		t.Fatal("checkout failed")
	}
	tt.Frame()
	tt.Advance(time.Second)
	if state.composer.Text != "queued" {
		t.Fatalf("result delivered to a checked-out block: %q", state.composer.Text)
	}
}

func TestSessionAppearanceAndIdle(t *testing.T) {
	var state sessionViewState
	defer state.close()
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(mode)
		renderSessionView(&state, sessionViewOptions{
			Locale: "en", B2Data: defaultSessionB2Data("en", b2ContextMeta{}, nil),
		})
	}, 1280, 930)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	focusSessionInput(t, tt)
	tt.Type("text")
	tt.Key(0, ui.KeyEnter)
	tt.Type("draft")
	for _, appearance := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		mode.Set(appearance)
		tt.Advance(100 * time.Millisecond)
		if !tt.Focused("Message composer") || state.composer.Text != "draft" || !tt.HasText("Working") {
			t.Fatalf("appearance %s interrupted input or working state", appearance)
		}
	}
	if !tt.Command("undo") || state.composer.Text != "" {
		t.Fatalf("lost undo after appearance change: %q", state.composer.Text)
	}
	tt.Advance(10 * time.Second)
	tt.SetFocused(false)
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("Completed") || workbenchPending(tt) {
		t.Fatalf("session did not settle: animating=%v frame=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

func TestSessionDirectoryUnmountWithFocusedSearch(t *testing.T) {
	var state sessionViewState
	defer state.close()
	tt, shown := sessionTester(t, &state, nil)
	if err := tt.Click("Open turn directory"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("prompt")
	if !tt.Focused("Search conversation") {
		t.Fatal("search did not take focus")
	}
	state.dismissTransient()
	shown.Set(false)
	tt.Frame()
	tt.Frame()
	if workbenchPending(tt) {
		t.Fatalf("directory still active after unmount: frame=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestSessionTerminalUnmountWithFocusedCommand(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		state := newCLISessionState("en", "shell", "Shell", "zsh", nil, "", "", "", "", "")
		ui.Show(shown, func() { renderCLISessionViewport(&state, "en", true) })
	}, 780, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	if err := tt.Click("Terminal command"); err != nil {
		t.Fatal(err)
	}
	tt.Type("text")
	if !tt.Focused("Terminal command") {
		t.Fatal("command input did not take focus")
	}
	unmountFocusedSession(t, tt, shown, "Terminal command")
	tt.Frame()
	tt.Frame()
	if workbenchPending(tt) {
		t.Fatalf("terminal still active after unmount: frame=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestSessionCompactionPreservesModelUpdateAndRejectsOverriddenRequest(t *testing.T) {
	t.Run("preserves_model_update_during_compaction", func(t *testing.T) {
		var state sessionViewState
		defer state.close()
		tt, _ := sessionTester(t, &state, nil)
		before := state.context.Snapshot()

		focusSessionInput(t, tt)
		tt.Type("/compact")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if state.compaction.Peek().Phase != meter.ContextCompactionRunning {
			t.Fatalf("compaction did not start: phase=%v", state.compaction.Peek().Phase)
		}

		// Switch active model mid-compaction; B2 context card updates Model & ModelIcon on state.context.
		state.exec.model = "claude-opus-5-5"
		state.executionRevision.Set(state.executionRevision.Peek() + 1)
		tt.Frame()
		wantModel := state.exec.activeModelShortLabel()
		wantIcon := state.exec.activeModelIcon()
		mid := state.context.Snapshot()
		if mid.Model != wantModel || mid.ModelIcon != wantIcon {
			t.Fatalf("mid-compaction model update missing: model=%q want %q", mid.Model, wantModel)
		}

		tt.Advance(2 * time.Second)
		tt.Frame()
		after := state.context.Snapshot()
		if state.compaction.Peek().Phase != meter.ContextCompactionDone || after.Compaction.Phase != meter.ContextCompactionDone {
			t.Fatalf("compaction did not complete: local=%v snap=%v", state.compaction.Peek().Phase, after.Compaction.Phase)
		}
		if after.Used.Amount >= before.Used.Amount {
			t.Fatalf("compaction did not reduce used tokens: before=%v after=%v", before.Used.Amount, after.Used.Amount)
		}
		if after.Model != wantModel || after.ModelIcon != wantIcon {
			t.Fatalf("compaction completion clobbered newer model: got (%q,%p) want (%q,%p)", after.Model, after.ModelIcon, wantModel, wantIcon)
		}
	})

	t.Run("newer_request_overrides_older_compaction", func(t *testing.T) {
		var state sessionViewState
		defer state.close()
		tt, _ := sessionTester(t, &state, nil)
		before := state.context.Snapshot()

		focusSessionInput(t, tt)
		tt.Type("/compact")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if state.compaction.Peek().Phase != meter.ContextCompactionRunning {
			t.Fatalf("compaction did not start: phase=%v", state.compaction.Peek().Phase)
		}

		// A newer request takes over on the same Ref before the older job completes.
		overridden := state.context.Snapshot()
		overridden.Compaction = meter.ContextCompaction{
			ID:     "newer-compact-99",
			Phase:  meter.ContextCompactionRunning,
			Detail: "newer host job",
		}
		if !state.context.Update(overridden.Ref, overridden) {
			t.Fatal("could not publish newer compaction request")
		}

		tt.Advance(2 * time.Second)
		tt.Frame()
		after := state.context.Snapshot()
		if state.compaction.Peek().Phase != meter.ContextCompactionCancelled {
			t.Fatalf("older local job was not retired: phase=%v", state.compaction.Peek().Phase)
		}
		if after.Compaction.ID != "newer-compact-99" || after.Compaction.Phase != meter.ContextCompactionRunning || after.Used.Amount != before.Used.Amount {
			t.Fatalf("stale completion overwrote newer request: comp=%+v used=%v", after.Compaction, after.Used.Amount)
		}
	})
}

func TestSessionTranscriptKeepsShortNumberAndUnitTogether(t *testing.T) {
	copyLine := func(tt *ui.Tester, rect ui.Rect, y float32) string {
		tt.SetClipboard("")
		tt.Drag(ui.Point{X: rect.X + 2, Y: y}, ui.Point{X: rect.X + rect.W - 2, Y: y})
		tt.Frame()
		tt.Command("copy")
		return tt.Clipboard()
	}

	findParagraph := func(tt *ui.Tester, needle string) (ui.Rect, bool) {
		for _, text := range tt.Texts() {
			if strings.Contains(text, needle) {
				if r, ok := tt.Find(text); ok {
					return r, true
				}
			}
		}
		return ui.Rect{}, false
	}

	// Sweep desktop widths across the wrap boundary so short measurement pairs
	// (36 DIP, 320 DIP, 296 DIP) wrap together rather than splitting the number
	// from its unit across adjacent lines regardless of platform font metrics.
	for _, tc := range []struct {
		name   string
		locale string
		needle string
		minW   float32
		maxW   float32
		step   float32
		pairs  [][2]string
	}{
		{
			name:   "en-36-dip",
			locale: "en",
			needle: "Chrome alignment",
			minW:   1120,
			maxW:   1560,
			step:   12,
			pairs:  [][2]string{{"36", "DIP"}},
		},
		{
			name:   "en-320-296-dip",
			locale: "en",
			needle: "Layout priority",
			minW:   1120,
			maxW:   1560,
			step:   12,
			pairs:  [][2]string{{"320", "DIP"}, {"296", "DIP"}},
		},
		{
			name:   "zh-36-dip",
			locale: "zh-Hans",
			needle: "顶底对齐",
			minW:   1040,
			maxW:   1480,
			step:   12,
			pairs:  [][2]string{{"36", "DIP"}},
		},
		{
			name:   "zh-320-296-dip",
			locale: "zh-Hans",
			needle: "空间优先级",
			minW:   1040,
			maxW:   1480,
			step:   12,
			pairs:  [][2]string{{"320", "DIP"}, {"296", "DIP"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wb := New()
			defer wb.Close()
			tt := newWorkbenchTester(t, func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				wb.View(Host{})
			}, tc.maxW, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			wrappedCount := 0
			for w := tc.minW; w <= tc.maxW; w += tc.step {
				tt.Resize(w, 900)
				tt.Frame()
				tt.Frame()
				bullet, ok := findParagraph(tt, tc.needle)
				if !ok || bullet.W <= 0 || bullet.H <= 0 {
					t.Fatalf("width %.0f: missing bullet %q", w, tc.needle)
				}
				if bullet.H < 32 {
					continue
				}
				wrappedCount++
				lineCount := max(2, int(bullet.H/20+0.5))
				lineH := bullet.H / float32(lineCount)
				var lines []string
				for i := 0; i < lineCount; i++ {
					y := bullet.Y + lineH*(float32(i)+0.5)
					got := strings.TrimSpace(copyLine(tt, bullet, y))
					if got != "" && (len(lines) == 0 || lines[len(lines)-1] != got) {
						lines = append(lines, got)
					}
				}
				if len(lines) < 2 {
					t.Fatalf("width %.0f: expected wrapped lines from bullet %+v, got %q", w, bullet, lines)
				}
				for i := 0; i+1 < len(lines); i++ {
					a := strings.TrimRight(lines[i], "` ")
					b := strings.TrimLeft(lines[i+1], "` ")
					for _, pair := range tc.pairs {
						if strings.HasSuffix(a, pair[0]) && strings.HasPrefix(b, pair[1]) {
							t.Fatalf("width %.0f: split %s and %s across lines: line[%d]=%q line[%d]=%q", w, pair[0], pair[1], i, lines[i], i+1, lines[i+1])
						}
					}
				}
			}
			if wrappedCount == 0 {
				t.Fatalf("expected %q to wrap across widths %.0f..%.0f", tc.needle, tc.minW, tc.maxW)
			}
		})
	}
}
