package taskcard_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/taskcard"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func fixedObs(obs taskcard.Observation) func() taskcard.Observation {
	return func() taskcard.Observation { return obs }
}

func TestCardLabelsFollowLocale(t *testing.T) {
	state := taskcard.NewState()
	const original = "Keep the full instruction."
	copySig := ui.NewSignal("")
	runningSig := ui.NewSignal("")
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{
			Attempt:     taskcard.Attempt{Title: "Send report", Instruction: original},
			Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true}),
			Labels:      taskcard.Labels{Copy: copySig.Get, Running: runningSig.Get},
		})
	}, testkit.WithSize(440, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	if err := tt.Click("Send report"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ locale, summary, copy, instruction string }{
		{"zh-Hans", "运行中 · 等待处理 · 未读更新", "复制指令", "原始指令"},
		{"en", "Running · Needs attention · Unread update", "Copy instructions", "Original instructions"},
	} {
		tt.SetLocale(tc.locale)
		tt.SetClipboard("")
		if _, ok := tt.Find(tc.summary); !ok {
			t.Fatalf("%s: missing status summary %q", tc.locale, tc.summary)
		}
		if _, ok := tt.AccessByRole(ui.RoleScroll, tc.instruction); !ok {
			t.Fatalf("%s: missing instruction scroll label %q", tc.locale, tc.instruction)
		}
		if err := tt.Click(tc.copy); err != nil || tt.Clipboard() != original {
			t.Fatalf("%s: copy got %q, err=%v", tc.locale, tt.Clipboard(), err)
		}
	}

	copySig.Set("Copy request")
	runningSig.Set("In progress")
	tt.SetLocale("zh-Hans")
	if _, ok := tt.Find("In progress · 等待处理 · 未读更新"); !ok {
		t.Fatal("status override was not rendered")
	}
	if err := tt.Click("Copy request"); err != nil {
		t.Fatal(err)
	}
}

func TestNilReadingStateShowsOriginalWithoutInertDisclosure(t *testing.T) {
	const title = "Original dispatch"
	const original = "Keep the entire instruction 中文 🧭."
	h := testkit.New(t, func() {
		taskcard.Card(nil, taskcard.Options{
			Attempt: taskcard.Attempt{Title: title, Instruction: original},
		})
	}, testkit.WithSize(440, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	if !tt.HasText(original) {
		t.Fatal("nil reading state must keep the original open")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, title); ok {
		t.Fatal("fixed-open reading must not advertise an inert disclosure button")
	}
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != original || !tt.HasText(original) {
		t.Fatal("fixed-open original lost reading or copying")
	}
}

func TestEndpointsRetainReadingAndOriginalCopy(t *testing.T) {
	original := strings.Repeat("原文 🧭 é — preserve the complete instruction.\n", 40)
	attempt := taskcard.Attempt{TaskID: "task", ID: "attempt-1", Title: "Keyboard navigation", Instruction: original, Source: "Planning", Target: "Implementation"}
	states := [2]*taskcard.State{taskcard.NewState(), taskcard.NewState()}
	factSig := ui.NewSignal(taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true})
	sideSig := ui.NewSignal(0)
	var adopted taskcard.Intent
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			for i := range states {
				idx := i
				ui.Column().Style(s.Width(s.Fill)).Hidden(func() bool { return idx != sideSig.Get() }).Children(func() {
					taskcard.Card(states[idx], taskcard.Options{
						Attempt:     attempt,
						Observation: factSig.Get,
						Side:        taskcard.Side(idx),
						Actions: taskcard.Actions{
							Session: prop.Str("Other endpoint"),
							Details: prop.Str("Details"),
							OnIntent: func(v taskcard.Intent) {
								adopted = v
								sideSig.Set(1 - sideSig.Peek())
							},
						},
					})
				})
			}
		})
	}, testkit.WithSize(440, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	if err := tt.Click(attempt.Title); err != nil {
		t.Fatal(err)
	}
	if !states[0].IsExpanded() || states[1].IsExpanded() {
		t.Fatal("disclosure was shared")
	}
	states[0].ScrollState().ScrollTo(0, 160)
	tt.Frame()
	if states[0].ScrollState().MaxY() <= 160 {
		t.Fatalf("instruction not independently scrollable: y=%v maxY=%v", states[0].ScrollState().Y(), states[0].ScrollState().MaxY())
	}
	before := states[0].ScrollState().Y()
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != original {
		t.Fatal("copy truncated Unicode instructions")
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "Other endpoint"); !ok || info.Description != "发往 Implementation" {
		t.Errorf("session description = %q, want %q", info.Description, "发往 Implementation")
	}
	if err := tt.Click("Other endpoint"); err != nil {
		t.Fatal(err)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "Other endpoint"); !ok || info.Description != "来自 Planning" {
		t.Errorf("session description = %q, want %q", info.Description, "来自 Planning")
	}
	if adopted.TaskID != "task" || adopted.AttemptID != "attempt-1" || adopted.Kind != taskcard.OpenSession || sideSig.Peek() != 1 {
		t.Fatalf("wrong intent: %+v side=%d", adopted, sideSig.Peek())
	}
	if states[1].IsExpanded() || !states[0].IsExpanded() {
		t.Fatal("navigation toggled disclosure")
	}
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != original {
		t.Fatal("receiver lost original")
	}
	sideSig.Set(0)
	fact := factSig.Peek()
	fact.Phase = taskcard.Returned
	factSig.Set(fact)
	tt.Frame()
	if !states[0].IsExpanded() || states[0].ScrollState().Y() != before || !factSig.Peek().Unread {
		t.Fatalf("fact update stole reading state or acknowledged unread: exp=%v y=%v before=%v unread=%v", states[0].IsExpanded(), states[0].ScrollState().Y(), before, factSig.Peek().Unread)
	}
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if states[0].IsExpanded() {
		t.Fatal("Escape did not close")
	}
	if tt.HasText(original) {
		t.Fatal("folded original remained exposed")
	}
}

func TestSelectionFocusAndOperationsSurviveFactUpdate(t *testing.T) {
	original := "中文 🧭 é\n\nPreserve the original instructions."
	state := taskcard.NewState()
	state.SetExpanded(true)
	factSig := ui.NewSignal(taskcard.Observation{Phase: taskcard.Running})
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			taskcard.Card(state, taskcard.Options{
				Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Task", Instruction: original},
				Observation: factSig.Get,
				Actions:     taskcard.Actions{Details: prop.Str("Inspect"), OnIntent: func(taskcard.Intent) { calls++ }},
			})
		})
	}, testkit.WithSize(460, 500), testkit.WithReduceMotion(true))
	tt := h.Tester
	r, ok := tt.Find(original)
	if !ok {
		t.Fatal("missing original")
	}
	pt := ui.Point{X: r.X + 10, Y: r.Y + 10}
	tt.ClickCount(pt, 3)
	tt.Key(ui.Cmd, ui.KeyA)
	fact := factSig.Peek()
	fact.Attention = true
	factSig.Set(fact)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != original || !state.IsExpanded() {
		t.Fatalf("update lost selection or body click folded: %q", tt.Clipboard())
	}
	if err := tt.Click("Inspect"); err != nil {
		t.Fatal(err)
	}
	fact = factSig.Peek()
	fact.Phase = taskcard.Failed
	factSig.Set(fact)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if calls != 2 || !state.IsExpanded() {
		t.Fatalf("update lost operation focus or action folded body: calls=%d expanded=%v", calls, state.IsExpanded())
	}
}

func TestAttentionGroupsWithExecutionAndUnreadStaysTrailing(t *testing.T) {
	for _, side := range []taskcard.Side{taskcard.Sent, taskcard.Received} {
		state := taskcard.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				taskcard.Card(state, taskcard.Options{
					Attempt:     taskcard.Attempt{Title: "Task"},
					Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true}),
					Side:        side,
				})
			})
		}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
		tt := h.Tester
		phase, phaseOK := tt.Find("运行中 · 等待处理 · 未读更新")
		attention, attentionOK := tt.Find("等待处理")
		unread, unreadOK := tt.Find("未读更新")
		if !phaseOK || !attentionOK || !unreadOK {
			t.Fatal("execution, attention and unread must remain separately named")
		}
		if attention.X <= phase.X || attention.X-phase.X > 40 || unread.X-attention.X < 100 {
			t.Fatalf("side=%v execution=%+v attention=%+v unread=%+v", side, phase, attention, unread)
		}
	}
}

func TestNarrowAndIdleLifecycle(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, width := range []float32{240, 360, 700} {
			state := taskcard.NewState()
			state.SetExpanded(true)
			hiddenSig := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Hidden(hiddenSig).Children(func() {
					taskcard.Card(state, taskcard.Options{
						Attempt:     taskcard.Attempt{Title: "A long but stable task title", Instruction: strings.Repeat("Long text 中文 🧭\n", 30), Source: "Project planning", Target: "Implementation"},
						Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true}),
						Actions:     taskcard.Actions{Session: prop.Str("Open conversation"), Details: prop.Str("View details"), OnIntent: func(taskcard.Intent) {}},
					})
				})
			}, testkit.WithSize(width, 800), testkit.WithMode(mode))
			tt := h.Tester
			for _, label := range []string{"复制指令", "Open conversation", "View details"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 12 || r.X+r.W > width-12+1 {
					t.Fatalf("%v clipped %s: %+v", width, label, r)
				}
			}
			tt.Advance(time.Second)
			before := tt.Stats()
			tt.Advance(2 * time.Second)
			after := tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured {
				t.Fatalf("static running view rebuilt/remeasured at idle: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
			}
			hiddenSig.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			before = tt.Stats()
			tt.Advance(time.Second)
			after = tt.Stats()
			if after.Made != before.Made || after.Measured != before.Measured || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("hidden card kept working: Made=%d Measured=%d req=%v timers=%d", after.Made-before.Made, after.Measured-before.Measured, tt.FrameRequested(), tt.Timers())
			}
		}
	}
}

// BenchmarkLongInstructionWarmFrame measures steady-state warm frames for an
// expanded task card with a long instruction body.
func BenchmarkLongInstructionWarmFrame(b *testing.B) {
	state := taskcard.NewState()
	state.SetExpanded(true)
	attempt := taskcard.Attempt{Title: "Review navigation", Instruction: strings.Repeat("Review 中文 instructions and retain them.\n", 200)}
	h := testkit.New(b, func() {
		taskcard.Card(state, taskcard.Options{Attempt: attempt, Observation: fixedObs(taskcard.Observation{Phase: taskcard.Returned})})
	}, testkit.WithSize(500, 500), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}

func TestSynchronousContentKeepsIntentAndOriginal(t *testing.T) {
	state := taskcard.NewState()
	state.SetExpanded(true)
	bodyCalls := 0
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{
			Attempt: taskcard.Attempt{Title: "Instructions", Instruction: "完整原文 🧭"},
			Content: func() {
				ui.Text("Rich instruction").Selectable()
				ui.Button("Body action").OnClick(func() { bodyCalls++ })
			},
		})
	}, testkit.WithSize(400, 420), testkit.WithReduceMotion(true))
	tt := h.Tester
	if err := tt.Click("Body action"); err != nil {
		t.Fatal(err)
	}
	if bodyCalls != 1 || !state.IsExpanded() {
		t.Fatal("content action crossed disclosure")
	}
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "完整原文 🧭" {
		t.Fatal("rich rendering replaced original copy")
	}
}

func TestReceivedInstructionsOccupyTrailingInputSide(t *testing.T) {
	var sentEl, receivedEl ui.Element
	states := [2]*taskcard.State{taskcard.NewState(), taskcard.NewState()}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			for side := taskcard.Sent; side <= taskcard.Received; side++ {
				el := taskcard.Card(states[side], taskcard.Options{
					Side:    side,
					Attempt: taskcard.Attempt{Title: "Same task", Instruction: "Same full original", Source: "Planning", Target: "Implementation"},
				})
				if side == taskcard.Sent {
					sentEl = el
				} else {
					receivedEl = el
				}
			}
		})
	}, testkit.WithSize(700, 500), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	sent := sentEl.Bounds()
	received := receivedEl.Bounds()
	if sent.X != 20 || sent.W != 560 {
		t.Fatalf("sent card left its assistant column: %+v", sent)
	}
	if received.X <= sent.X || received.X+received.W != 680 || received.W != sent.W {
		t.Fatalf("received input did not align right: sent=%+v received=%+v", sent, received)
	}
}

func TestCompactDispatchRetainsOriginalDetails(t *testing.T) {
	state := taskcard.NewState()
	var cardEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			cardEl = taskcard.Card(state, taskcard.Options{
				Attempt:     taskcard.Attempt{Title: "Task", Instruction: "Original instructions", Target: "Implementation"},
				Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched}),
				Actions:     taskcard.Actions{Session: prop.Str("Open conversation"), Details: prop.Str("View details"), OnIntent: func(taskcard.Intent) {}},
			})
		})
	}, testkit.WithSize(700, 700))
	tt := h.Tester
	tt.Frame()
	bounds := cardEl.Bounds()
	if bounds.H > 88 {
		t.Fatalf("ordinary dispatch grew into a caption stack: %+v", bounds)
	}
	if err := tt.Click("Task"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Original instructions") {
		t.Fatal("folding replaced or discarded original instructions")
	}
}

func TestSentToolRowWithoutDestinationCanReadAndCopyOriginal(t *testing.T) {
	const original = "Inspect α.\n保留换行。"
	state := taskcard.NewState()
	obs := taskcard.Observation{Phase: taskcard.Dispatched, Unread: true, Attention: true}
	o := taskcard.Options{
		ToolName:    prop.Str("Dispatch"),
		Attempt:     taskcard.Attempt{TaskID: "task", ID: "attempt", Title: "Prepare report", Instruction: original},
		Observation: fixedObs(obs),
		Actions:     taskcard.Actions{Session: prop.Str("Open target"), OnIntent: func(taskcard.Intent) { t.Fatal("unresolved destination") }},
	}
	h := testkit.New(t, func() { taskcard.Card(state, o) }, testkit.WithSize(320, 400))
	tt := h.Tester
	const name = "Dispatch Prepare report 已派发"
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open target"); ok {
		t.Fatal("unresolved destination was actionable")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "未读更新"); !ok {
		t.Fatal("missing independent unread mark")
	}
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("复制指令"); err != nil || tt.Clipboard() != original {
		t.Fatal("original copy", err)
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused(name) {
		t.Fatal("Escape did not refocus the dispatch disclosure")
	}
	if state.IsExpanded() || tt.HasText(original) || !obs.Attention || !obs.Unread {
		t.Fatal("folding altered the receipt")
	}
}

func TestSentDispatchTraceSettlesAndHonorsReducedMotion(t *testing.T) {
	for _, mode := range []struct{ local, system bool }{{false, false}, {true, false}, {false, true}} {
		state := taskcard.NewState()
		phaseSig := ui.NewSignal(taskcard.Unknown)
		h := testkit.New(t, func() {
			theme.WithReducedMotion(ui.NewSignal(mode.local), func() {
				taskcard.Card(state, taskcard.Options{
					ToolName:    prop.Str("Dispatch"),
					Attempt:     taskcard.Attempt{Title: "Review"},
					Observation: func() taskcard.Observation { return taskcard.Observation{Phase: phaseSig.Get()} },
				})
			})
		}, testkit.WithSize(320, 160), testkit.WithReduceMotion(mode.system))
		tt := h.Tester
		phaseSig.Set(taskcard.Dispatched)
		tt.Frame()
		first := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		moved := !bytes.Equal(first, tt.Image().Pix)
		if moved != (!mode.local && !mode.system) {
			t.Fatalf("local=%v system=%v moved=%v", mode.local, mode.system, moved)
		}
		tt.Advance(time.Second)
		still := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Timers() != 0 || !bytes.Equal(still, tt.Image().Pix) {
			t.Fatalf("dispatch trace continued after delivery: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	}
}

func TestSentToolRowStylesAndCompactRunningHeader(t *testing.T) {
	renderStyle := func(opts theme.AppearanceOptions, style toolcall.Style, phase taskcard.Phase) (*testkit.Harness, []byte) {
		st := taskcard.NewState()
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
			).Children(func() {
				taskcard.Card(st, taskcard.Options{
					ToolName:    prop.Str("Dispatch"),
					Style:       style,
					Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Audit styling", Instruction: "Check alignment", Target: "Worker"},
					Observation: fixedObs(taskcard.Observation{Phase: phase}),
					Actions:     taskcard.Actions{Session: prop.Str("Open target"), OnIntent: func(taskcard.Intent) {}},
				})
			})
		}, testkit.WithSize(420, 80), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
		return h, bytes.Clone(h.Image().Pix)
	}
	darkOpts := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	_, quiet := renderStyle(darkOpts, toolcall.Quiet, taskcard.Dispatched)
	_, soft := renderStyle(darkOpts, toolcall.Soft, taskcard.Dispatched)
	_, outlined := renderStyle(darkOpts, toolcall.Outlined, taskcard.Dispatched)
	if bytes.Equal(quiet, soft) || bytes.Equal(quiet, outlined) || bytes.Equal(soft, outlined) {
		t.Fatal("sent task card styles should produce distinct resting appearances")
	}

	// Running sent card hides redundant status text while keeping it in the disclosure label.
	runningH, _ := renderStyle(darkOpts, toolcall.Outlined, taskcard.Running)
	if _, ok := runningH.AccessByRole(ui.RoleDisclosure, "Dispatch Audit styling 运行中"); !ok {
		t.Fatal("running sent card lost accessible status in disclosure name")
	}
	if r, ok := runningH.Find("运行中"); ok && r.W > 16 {
		t.Fatalf("running sent card should use the spinner alone instead of visible text: %+v", r)
	}

	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/contrast=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			for _, phase := range []taskcard.Phase{taskcard.Dispatched, taskcard.Failed} {
				h, _ := renderStyle(opts, toolcall.Soft, phase)
				want := tok.Surface.Subtle
				if phase == taskcard.Failed && opts.Mode != theme.AppearanceBlack {
					want = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)
				}
				// Sample the card's clear top resting face (inside Y=[13..43], above the
				// centered single-line text band) so glyph kerning never collides with it.
				got := h.Image().RGBAAt(240, 16)
				if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
					t.Fatalf("phase %v resting face = %v, want opaque %v", phase, got, want)
				}
			}
		})
	}
}

func TestSentRunningHonorsReducedMotion(t *testing.T) {
	render := func(phase taskcard.Phase, local, system bool) *testkit.Harness {
		st := taskcard.NewState()
		return testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
			).Children(func() {
				theme.WithReducedMotion(ui.NewSignal(local), func() {
					taskcard.Card(st, taskcard.Options{
						ToolName:    prop.Str("Dispatch"),
						Style:       toolcall.Outlined,
						Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Audit styling", Instruction: "Check alignment", Target: "Worker"},
						Observation: fixedObs(taskcard.Observation{Phase: phase}),
						Actions:     taskcard.Actions{Session: prop.Str("Open target"), OnIntent: func(taskcard.Intent) {}},
					})
				}).Style(s.Width(s.Fill), s.MinWidth(0))
			})
		}, testkit.WithSize(420, 80), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(system))
	}
	instance := render(taskcard.Running, true, false)
	system := render(taskcard.Running, false, true)
	returned := render(taskcard.Returned, false, true)
	if !bytes.Equal(system.Image().Pix, instance.Image().Pix) || bytes.Equal(system.Image().Pix, returned.Image().Pix) {
		t.Fatal("system and instance preferences must show the same distinct static running mark")
	}
	for _, h := range []*testkit.Harness{instance, system} {
		still := bytes.Clone(h.Image().Pix)
		h.Advance(500 * time.Millisecond)
		if h.FrameRequested() || h.Timers() != 0 || !bytes.Equal(still, h.Image().Pix) {
			t.Fatalf("reduced running mark kept animating: req=%v timers=%d", h.FrameRequested(), h.Timers())
		}
	}
	normal := render(taskcard.Running, false, false)
	first := bytes.Clone(normal.Image().Pix)
	normal.Advance(500 * time.Millisecond)
	if bytes.Equal(first, normal.Image().Pix) {
		t.Fatal("normal running mark did not animate")
	}

	// Toggling instance ReduceMotion on an already-running card must stop immediately
	// with zero timers and zero element/layout churn.
	toggleSt := taskcard.NewState()
	reducedSig := ui.NewSignal(false)
	toggleH := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(12),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			theme.WithReducedMotion(reducedSig, func() {
				taskcard.Card(toggleSt, taskcard.Options{
					ToolName:    prop.Str("Dispatch"),
					Style:       toolcall.Outlined,
					Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Audit styling", Instruction: "Check alignment", Target: "Worker"},
					Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running}),
					Actions:     taskcard.Actions{Session: prop.Str("Open target"), OnIntent: func(taskcard.Intent) {}},
				})
			}).Style(s.Width(s.Fill), s.MinWidth(0))
		})
	}, testkit.WithSize(420, 80), testkit.WithMode(theme.AppearanceDark))
	toggleH.Advance(80 * time.Millisecond)
	reducedSig.Set(true)
	toggleH.Frame()
	if toggleH.FrameRequested() || toggleH.Timers() != 0 {
		t.Fatalf("toggling instance ReduceMotion on a running taskcard still scheduled frames/timers: req=%v timers=%d", toggleH.FrameRequested(), toggleH.Timers())
	}
	before := toggleH.Stats()
	toggleH.Advance(200 * time.Millisecond)
	after := toggleH.Stats()
	if after.Made != before.Made || after.Measured != before.Measured || toggleH.Timers() != 0 {
		t.Fatalf("toggling instance ReduceMotion kept mutating/scheduling: Made=%d Measured=%d timers=%d", after.Made-before.Made, after.Measured-before.Measured, toggleH.Timers())
	}
}

func TestAttentionWarningFramingSentAndReceivedIncludingOLED(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(fmt.Sprintf("%s/contrast=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				side     taskcard.Side
				toolName string
			}{
				{"SentToolRow", taskcard.Sent, "Dispatch"},
				{"SentPlain", taskcard.Sent, ""},
				{"Received", taskcard.Received, ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					st := taskcard.NewState()
					var cardEl ui.Element
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
							cardEl = taskcard.Card(st, taskcard.Options{
								Side:        tc.side,
								ToolName:    prop.Str(tc.toolName),
								Style:       toolcall.Outlined,
								Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Review task", Instruction: "Check details", Source: "Lead", Target: "Worker"},
								Observation: fixedObs(taskcard.Observation{Phase: taskcard.Running, Attention: true}),
							})
						})
					}, testkit.WithSize(460, 140), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
					h.Frame()
					bounds := cardEl.Bounds()

					if !h.HasText("等待处理") {
						t.Fatalf("%s attention card must visibly render attention text", tc.name)
					}
					img := h.Image()
					wantFace := tok.Surface.Canvas
					if opts.Mode != theme.AppearanceBlack {
						if tc.toolName != "" {
							wantFace = theme.Composite(tok.Status.Warning.Surface, tok.Surface.Canvas)
						} else {
							wantFace = theme.Composite(tok.Status.Warning.Surface, tok.Surface.Base)
						}
					}
					borderPx := img.RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y))
					wantBorder := theme.Composite(tok.Status.Warning.Border, wantFace)
					if borderPx.R != wantBorder.R || borderPx.G != wantBorder.G || borderPx.B != wantBorder.B {
						t.Fatalf("%s attention top border = %v, want warning border %v", tc.name, borderPx, wantBorder)
					}

					facePx := img.RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+3)
					if facePx.R != wantFace.R || facePx.G != wantFace.G || facePx.B != wantFace.B {
						t.Fatalf("%s attention face = %v, want %v", tc.name, facePx, wantFace)
					}
				})
			}

			// Failed takes precedence over Attention on both Sent variants.
			for _, tc := range []struct {
				name     string
				toolName string
			}{
				{"SentToolRow", "Dispatch"},
				{"SentPlain", ""},
			} {
				st := taskcard.NewState()
				var cardEl ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						cardEl = taskcard.Card(st, taskcard.Options{
							Side:        taskcard.Sent,
							ToolName:    prop.Str(tc.toolName),
							Style:       toolcall.Outlined,
							Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Broken build", Instruction: "Check logs", Target: "Worker"},
							Observation: fixedObs(taskcard.Observation{Phase: taskcard.Failed, Attention: true}),
						})
					})
				}, testkit.WithSize(460, 140), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
				h.Frame()
				bounds := cardEl.Bounds()
				wantDangerFace := tok.Surface.Canvas
				if opts.Mode != theme.AppearanceBlack {
					if tc.toolName != "" {
						wantDangerFace = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)
					} else {
						wantDangerFace = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
					}
				}
				borderPx := h.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y))
				wantDanger := theme.Composite(tok.Status.Danger.Border, wantDangerFace)
				if borderPx.R != wantDanger.R || borderPx.G != wantDanger.G || borderPx.B != wantDanger.B {
					t.Fatalf("%s failed+attention border = %v, want danger border %v", tc.name, borderPx, wantDanger)
				}
				facePx := h.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+3)
				if facePx.R != wantDangerFace.R || facePx.G != wantDangerFace.G || facePx.B != wantDangerFace.B {
					t.Fatalf("%s failed+attention face = %v, want %v", tc.name, facePx, wantDangerFace)
				}
			}
		})
	}
}

func TestReceivedFailedAvoidsFullRedFrame(t *testing.T) {
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
	} {
		app := theme.NewAppearance(opts)
		tok := app.Tokens()
		t.Run(string(opts.Mode), func(t *testing.T) {
			renderReceived := func(phase taskcard.Phase) (*testkit.Harness, ui.Rect) {
				st := taskcard.NewState()
				var cardEl ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(16)).Children(func() {
						cardEl = taskcard.Card(st, taskcard.Options{
							Side:        taskcard.Received,
							Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Worker job", Instruction: "Run tests", Source: "Lead"},
							Observation: fixedObs(taskcard.Observation{Phase: phase}),
						})
					})
				}, testkit.WithSize(460, 140), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
				h.Frame()
				return h, cardEl.Bounds()
			}

			failedH, failedBounds := renderReceived(taskcard.Failed)
			returnedH, returnedBounds := renderReceived(taskcard.Returned)

			if !failedH.HasText("失败") {
				t.Fatal("received failed card should show concise failure label")
			}

			failedBorder := failedH.Image().RGBAAt(int(failedBounds.X+failedBounds.W/2), int(failedBounds.Y))
			returnedBorder := returnedH.Image().RGBAAt(int(returnedBounds.X+returnedBounds.W/2), int(returnedBounds.Y))
			if failedBorder != returnedBorder {
				t.Fatalf("received failed border = %v, want neutral border %v (must not use full red frame)", failedBorder, returnedBorder)
			}
			failedFace := failedH.Image().RGBAAt(int(failedBounds.X+failedBounds.W/2), int(failedBounds.Y)+3)
			returnedFace := returnedH.Image().RGBAAt(int(returnedBounds.X+returnedBounds.W/2), int(returnedBounds.Y)+3)
			if failedFace != returnedFace {
				t.Fatalf("received failed face = %v, want neutral face %v (must not use full red fill)", failedFace, returnedFace)
			}
		})
	}
}

func TestDisabledDispatchTraceStaysStill(t *testing.T) {
	state := taskcard.NewState()
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{
			ToolName:    prop.Str("Dispatch"),
			Observation: fixedObs(taskcard.Observation{Phase: taskcard.Dispatched}),
		}).Disabled(true)
	}, testkit.WithSize(320, 160))
	tt := h.Tester
	first := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 || !bytes.Equal(first, tt.Image().Pix) {
		t.Fatalf("disabled dispatch trace animated: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestDispatchTraceFollowsReadingDirection(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		state := taskcard.NewState()
		phaseSig := ui.NewSignal(taskcard.Unknown)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Direction(dir).Children(func() {
				taskcard.Card(state, taskcard.Options{
					ToolName:    prop.Str("Dispatch"),
					Observation: func() taskcard.Observation { return taskcard.Observation{Phase: phaseSig.Get()} },
				})
			})
		}, testkit.WithSize(320, 160))
		tt := h.Tester
		phaseSig.Set(taskcard.Dispatched)
		tt.Frame()
		first := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		img := tt.Image()
		leading, trailing := false, false
		for y := 1; y < 5; y++ {
			for x := 0; x < 320; x++ {
				i := img.PixOffset(x, y)
				if bytes.Equal(first[i:i+4], img.Pix[i:i+4]) {
					continue
				}
				if (x < 160) == (dir == ui.LeftToRight) {
					leading = true
				} else {
					trailing = true
				}
			}
		}
		if !leading || trailing {
			t.Fatalf("direction=%v trace changed leading=%v trailing=%v", dir, leading, trailing)
		}
	}
}

func TestSentAttentionPreservesPhaseMark(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	for _, phase := range []taskcard.Phase{taskcard.Returned, taskcard.Running} {
		state := taskcard.NewState()
		h := testkit.New(t, func() {
			taskcard.Card(state, taskcard.Options{
				ToolName:    prop.Str("Dispatch"),
				Labels:      taskcard.Labels{Returned: prop.Str("Returned"), Running: prop.Str("Running"), Waiting: prop.Str("Needs attention")},
				Attempt:     taskcard.Attempt{TargetID: "target"},
				Observation: fixedObs(taskcard.Observation{Phase: phase, Attention: true}),
				Actions:     taskcard.Actions{Session: prop.Str("Open"), OnIntent: func(taskcard.Intent) {}},
			})
		}, testkit.WithSize(440, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		if !tt.HasText("Needs attention") {
			t.Fatal("missing attention badge")
		}
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleText && node.Name == "Returned" {
				t.Fatal("returned phase gained an extra status pill")
			}
		}
		jump, ok := tt.AccessByRole(ui.RoleButton, "Open")
		if !ok {
			t.Fatal("missing status slot action")
		}
		x, y := int(jump.Bounds.X+jump.Bounds.W/2), int(jump.Bounds.Y+jump.Bounds.H/2)
		img := tt.Image()
		if phase == taskcard.Returned {
			want := app.Tokens().Status.Neutral.Mark
			got := img.RGBAAt(x, y)
			if got.R != want.R || got.G != want.G || got.B != want.B {
				t.Fatalf("returned mark %v, want %v", got, want)
			}
		} else {
			blue := false
			for dx := -6; dx <= 6; dx++ {
				for dy := -6; dy <= 6; dy++ {
					p := img.RGBAAt(x+dx, y+dy)
					blue = blue || int(p.B) > int(p.R)+40
				}
			}
			if !blue {
				t.Fatal("static running mark lost its info color")
			}
		}
	}
}

func TestContentReleaseAfterReopen(t *testing.T) {
	state := taskcard.NewState()
	state.SetExpanded(true)
	calls := 0
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{Attempt: taskcard.Attempt{Title: "Task", Instruction: "Body"}, Content: func() { ui.Button("Run").OnClick(func() { calls++ }) }})
	}, testkit.WithSize(400, 420), testkit.WithReduceMotion(true))
	p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
	h.Press(p, 0)
	state.SetExpanded(false)
	h.Frame()
	state.SetExpanded(true)
	h.Frame()
	h.Release(p)
	if calls != 0 {
		t.Fatal("reopened content received stale click")
	}
}
