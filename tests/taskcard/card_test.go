package taskcard_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/taskcard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCardLabelsFollowLocale(t *testing.T) {
	var state taskcard.State
	const original = "Keep the full instruction."
	options := taskcard.Options{
		Attempt:      taskcard.Attempt{Title: "Send report", Instruction: original},
		Observation:  taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true},
		ReduceMotion: true,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		taskcard.Card(c, &state, options)
	}, 440, 400)
	if err := tt.Click(options.Attempt.Title); err != nil {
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

	options.Labels = taskcard.Labels{Copy: "Copy request", Running: "In progress"}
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
	tt := ui.NewTester(func(c *ui.Context) {
		taskcard.Card(c, nil, taskcard.Options{Attempt: taskcard.Attempt{Title: title, Instruction: original}})
	}, 440, 400)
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
	states := [2]taskcard.State{}
	fact := taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true}
	side := 0
	var adopted taskcard.Intent
	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			for i := range states {
				c.Key(i)
				ui.Column(c).FillWidth().Hidden(i != side).Children(func() {
					taskcard.Card(c, &states[i], taskcard.Options{Attempt: attempt, Observation: fact, Side: taskcard.Side(i), ReduceMotion: true, Actions: taskcard.Actions{Session: "Other endpoint", Details: "Details", OnIntent: func(v taskcard.Intent) { adopted = v; side = 1 - side }}})
				})
			}
		})
	}
	tt := ui.NewTester(view, 440, 600)
	if err := tt.Click(attempt.Title); err != nil {
		t.Fatal(err)
	}
	if !states[0].Expanded || states[1].Expanded {
		t.Fatal("disclosure was shared")
	}
	states[0].Scroll.Y = 160
	tt.Frame()
	if states[0].Scroll.MaxY <= 160 {
		t.Fatalf("instruction not independently scrollable: %+v", states[0].Scroll)
	}
	before := states[0].Scroll.Y
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != original {
		t.Fatal("copy truncated Unicode instructions")
	}
	if err := tt.Click("Other endpoint"); err != nil {
		t.Fatal(err)
	}
	if adopted.TaskID != "task" || adopted.AttemptID != "attempt-1" || adopted.Kind != taskcard.OpenSession || side != 1 {
		t.Fatalf("wrong intent: %+v", adopted)
	}
	if states[1].Expanded || !states[0].Expanded {
		t.Fatal("navigation toggled disclosure")
	}
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != original {
		t.Fatal("receiver lost original")
	}
	side = 0
	fact.Phase = taskcard.Returned
	tt.Frame()
	if !states[0].Expanded || states[0].Scroll.Y != before || !fact.Unread {
		t.Fatal("fact update stole reading state or acknowledged unread")
	}
	if err := tt.Click("复制指令"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if states[0].Expanded {
		t.Fatal("Escape did not close")
	}
	if tt.HasText(original) {
		t.Fatal("folded original remained exposed")
	}
}

func TestSelectionFocusAndOperationsSurviveFactUpdate(t *testing.T) {
	original := "中文 🧭 é\n\nPreserve the original instructions."
	state := taskcard.State{Expanded: true}
	fact := taskcard.Observation{Phase: taskcard.Running}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			taskcard.Card(c, &state, taskcard.Options{Attempt: taskcard.Attempt{TaskID: "t", ID: "a", Title: "Task", Instruction: original}, Observation: fact, ReduceMotion: true, Actions: taskcard.Actions{Details: "Inspect", OnIntent: func(taskcard.Intent) { calls++ }}})
		})
	}, 460, 500)
	r, ok := tt.Find(original)
	if !ok {
		t.Fatal("missing original")
	}
	for range 3 {
		tt.ClickAt(r.X+10, r.Y+10)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	fact.Attention = true
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != original || !state.Expanded {
		t.Fatalf("update lost selection or body click folded: %q", tt.Clipboard())
	}
	if err := tt.Click("Inspect"); err != nil {
		t.Fatal(err)
	}
	fact.Phase = taskcard.Failed
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if calls != 2 || !state.Expanded {
		t.Fatal("update lost operation focus or action folded body")
	}
}

func TestAttentionGroupsWithExecutionAndUnreadStaysTrailing(t *testing.T) {
	for _, side := range []taskcard.Side{taskcard.Sent, taskcard.Received} {
		state := taskcard.State{}
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Children(func() {
				taskcard.Card(c, &state, taskcard.Options{
					Attempt:      taskcard.Attempt{Title: "Task"},
					Observation:  taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true},
					Side:         side,
					ReduceMotion: true,
				})
			})
		}, 320, 200)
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
	for _, dark := range []bool{false, true} {
		for _, width := range []int{240, 360, 700} {
			state := taskcard.State{Expanded: true}
			hidden := false
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(12).Hidden(hidden).Children(func() {
					taskcard.Card(c, &state, taskcard.Options{Attempt: taskcard.Attempt{Title: "A long but stable task title", Instruction: strings.Repeat("Long text 中文 🧭\n", 30), Source: "Project planning", Target: "Implementation"}, Observation: taskcard.Observation{Phase: taskcard.Running, Attention: true, Unread: true}, Actions: taskcard.Actions{Session: "Open conversation", Details: "View details", OnIntent: func(taskcard.Intent) {}}, ReduceMotion: false})
				})
			}, width, 800)
			for _, label := range []string{"复制指令", "Open conversation", "View details"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 12 || r.X+r.W > float32(width-12)+1 {
					t.Fatalf("%d clipped %s: %+v", width, label, r)
				}
			}
			tt.Advance(time.Second)
			n := builds
			tt.Advance(2 * time.Second)
			if builds != n {
				t.Fatal("static running view rebuilt at idle")
			}
			hidden = true
			tt.Frame()
			tt.Advance(time.Second)
			n = builds
			tt.Advance(time.Second)
			if builds != n {
				t.Fatal("hidden card kept rebuilding")
			}
		}
	}
}

func BenchmarkLongInstructionRebuild(b *testing.B) {
	state := taskcard.State{Expanded: true}
	attempt := taskcard.Attempt{Title: "Review navigation", Instruction: strings.Repeat("Review 中文 instructions and retain them.\n", 200)}
	tt := ui.NewTester(func(c *ui.Context) {
		taskcard.Card(c, &state, taskcard.Options{Attempt: attempt, Observation: taskcard.Observation{Phase: taskcard.Returned}})
	}, 500, 500)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func TestSynchronousContentKeepsIntentAndOriginal(t *testing.T) {
	state := taskcard.State{Expanded: true}
	bodyCalls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		taskcard.Card(c, &state, taskcard.Options{Attempt: taskcard.Attempt{Title: "Instructions", Instruction: "完整原文 🧭"}, Content: func() {
			ui.Text(c, "Rich instruction").Selectable()
			ui.Button(c, "Body action").OnClick(func() { bodyCalls++ })
		}})
	}, 400, 420)
	if err := tt.Click("Body action"); err != nil {
		t.Fatal(err)
	}
	if bodyCalls != 1 || !state.Expanded {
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
	var sent, received ui.Rect
	states := [2]taskcard.State{}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			for side := taskcard.Sent; side <= taskcard.Received; side++ {
				c.Key(side)
				card := taskcard.Card(c, &states[side], taskcard.Options{Side: side, Attempt: taskcard.Attempt{Title: "Same task", Instruction: "Same full original", Source: "Planning", Target: "Implementation"}})
				if side == taskcard.Sent {
					sent = card.Bounds()
				} else {
					received = card.Bounds()
				}
			}
		})
	}, 700, 500)
	tt.Frame()
	tt.Frame()
	if sent.X != 20 || sent.W != 560 {
		t.Fatalf("sent card left its assistant column: %+v", sent)
	}
	if received.X <= sent.X || received.X+received.W != 680 || received.W != sent.W {
		t.Fatalf("received input did not align right: sent=%+v received=%+v", sent, received)
	}
}

func TestCompactDispatchRetainsOriginalDetails(t *testing.T) {
	state := taskcard.State{}
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			card := taskcard.Card(c, &state, taskcard.Options{Attempt: taskcard.Attempt{Title: "Task", Instruction: "Original instructions", Target: "Implementation"}, Observation: taskcard.Observation{Phase: taskcard.Dispatched}, Actions: taskcard.Actions{Session: "Open conversation", Details: "View details", OnIntent: func(taskcard.Intent) {}}})
			bounds = card.Bounds()
		})
	}, 700, 700)
	tt.Frame()
	tt.Frame()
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
	state := taskcard.State{}
	o := taskcard.Options{ToolName: "Dispatch", Attempt: taskcard.Attempt{TaskID: "task", ID: "attempt", Title: "Prepare report", Instruction: original},
		Observation: taskcard.Observation{Phase: taskcard.Dispatched, Unread: true, Attention: true}, Actions: taskcard.Actions{Session: "Open target", OnIntent: func(taskcard.Intent) { t.Fatal("unresolved destination") }}}
	tt := ui.NewTester(func(c *ui.Context) { taskcard.Card(c, &state, o) }, 320, 400)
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
	if state.Expanded || tt.HasText(original) || !o.Observation.Attention || !o.Observation.Unread {
		t.Fatal("folding altered the receipt")
	}
}

func TestSentDispatchTraceSettlesAndHonorsReducedMotion(t *testing.T) {
	for _, mode := range []struct{ local, system bool }{{false, false}, {true, false}, {false, true}} {
		state := taskcard.State{}
		phase := taskcard.Unknown
		tt := ui.NewTesterWith(func(c *ui.Context) {
			taskcard.Card(c, &state, taskcard.Options{ToolName: "Dispatch", Attempt: taskcard.Attempt{Title: "Review"},
				Observation: taskcard.Observation{Phase: phase}, ReduceMotion: mode.local})
		}, 320, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
		phase = taskcard.Dispatched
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
		if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
			t.Fatal("dispatch trace continued after delivery")
		}
	}
}

func TestSentToolRowStylesAndCompactRunningHeader(t *testing.T) {
	renderStyle := func(th *ui.Theme, style card.ToolCallStyle, phase taskcard.Phase) (*ui.Tester, []byte) {
		var st taskcard.State
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(th)
			ui.Column(c).Fill().Background(th.Background).Padding(12).Children(func() {
				taskcard.Card(c, &st, taskcard.Options{
					ToolName:    "Dispatch",
					Style:       style,
					Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Audit styling", Instruction: "Check alignment", Target: "Worker"},
					Observation: taskcard.Observation{Phase: phase},
					Actions:     taskcard.Actions{Session: "Open target", OnIntent: func(taskcard.Intent) {}},
				})
			})
		}, 420, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		return tt, bytes.Clone(tt.Image().Pix)
	}
	dark := ui.DarkTheme()
	_, quiet := renderStyle(dark, card.ToolCallQuiet, taskcard.Dispatched)
	_, soft := renderStyle(dark, card.ToolCallSoft, taskcard.Dispatched)
	_, outlined := renderStyle(dark, card.ToolCallOutlined, taskcard.Dispatched)
	if bytes.Equal(quiet, soft) || bytes.Equal(quiet, outlined) || bytes.Equal(soft, outlined) {
		t.Fatal("sent task card styles should produce distinct resting appearances")
	}

	// Running sent card hides redundant status text while keeping it in the disclosure label.
	runningTT, _ := renderStyle(dark, card.ToolCallOutlined, taskcard.Running)
	if _, ok := runningTT.AccessByRole(ui.RoleDisclosure, "Dispatch Audit styling 运行中"); !ok {
		t.Fatal("running sent card lost accessible status in disclosure name")
	}
	if r, ok := runningTT.Find("运行中"); ok && r.W > 16 {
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
				tt, _ := renderStyle(app.Theme, card.ToolCallSoft, phase)
				want := tok.Surface.Subtle
				if phase == taskcard.Failed && opts.Mode != theme.AppearanceBlack {
					want = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)
				}
				// Sample the card's clear top resting face (inside Y=[13..43], above the
				// centered single-line text band) so glyph kerning never collides with it.
				got := tt.Image().RGBAAt(240, 16)
				if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
					t.Fatalf("phase %v resting face = %v, want opaque %v", phase, got, want)
				}
			}
		})
	}
}

func TestSentRunningHonorsReducedMotion(t *testing.T) {
	dark := ui.DarkTheme()
	render := func(phase taskcard.Phase, local, system bool) *ui.Tester {
		var st taskcard.State
		return ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(dark)
			ui.Column(c).Fill().Background(dark.Background).Padding(12).Children(func() {
				taskcard.Card(c, &st, taskcard.Options{
					ToolName:     "Dispatch",
					Style:        card.ToolCallOutlined,
					ReduceMotion: local,
					Attempt:      taskcard.Attempt{TaskID: "t", ID: "a", Title: "Audit styling", Instruction: "Check alignment", Target: "Worker"},
					Observation:  taskcard.Observation{Phase: phase},
					Actions:      taskcard.Actions{Session: "Open target", OnIntent: func(taskcard.Intent) {}},
				})
			})
		}, 420, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
	}
	instance := render(taskcard.Running, true, false)
	system := render(taskcard.Running, false, true)
	returned := render(taskcard.Returned, false, true)
	if !bytes.Equal(system.Image().Pix, instance.Image().Pix) || bytes.Equal(system.Image().Pix, returned.Image().Pix) {
		t.Fatal("system and instance preferences must show the same distinct static running mark")
	}
	for _, tt := range []*ui.Tester{instance, system} {
		still := bytes.Clone(tt.Image().Pix)
		tt.Advance(500 * time.Millisecond)
		if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
			t.Fatal("reduced running mark kept animating")
		}
	}
	normal := render(taskcard.Running, false, false)
	first := bytes.Clone(normal.Image().Pix)
	normal.Advance(500 * time.Millisecond)
	if bytes.Equal(first, normal.Image().Pix) {
		t.Fatal("normal running mark did not animate")
	}

	// Toggling instance ReduceMotion on an already-running card must stop immediately
	// with zero scheduled handoff or view rebuilds.
	var toggleSt taskcard.State
	reduced := false
	builds := 0
	toggleTT := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(dark)
		ui.Column(c).Fill().Background(dark.Background).Padding(12).Children(func() {
			taskcard.Card(c, &toggleSt, taskcard.Options{
				ToolName:     "Dispatch",
				Style:        card.ToolCallOutlined,
				ReduceMotion: reduced,
				Attempt:      taskcard.Attempt{TaskID: "t", ID: "a", Title: "Audit styling", Instruction: "Check alignment", Target: "Worker"},
				Observation:  taskcard.Observation{Phase: taskcard.Running},
				Actions:      taskcard.Actions{Session: "Open target", OnIntent: func(taskcard.Intent) {}},
			})
		})
	}, 420, 80)
	toggleTT.Advance(80 * time.Millisecond)
	reduced = true
	toggleTT.Frame()
	if toggleTT.FramePending() {
		t.Fatal("toggling instance ReduceMotion on a running taskcard still scheduled frames")
	}
	buildsAfterToggle := builds
	toggleTT.Advance(200 * time.Millisecond)
	if builds != buildsAfterToggle {
		t.Fatalf("toggling instance ReduceMotion on a running taskcard rebuilt %d times over 200ms", builds-buildsAfterToggle)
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
					var st taskcard.State
					var bounds ui.Rect
					tt := ui.NewTesterWith(func(c *ui.Context) {
						c.SetTheme(app.Theme)
						ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
							bounds = taskcard.Card(c, &st, taskcard.Options{
								Side:        tc.side,
								ToolName:    tc.toolName,
								Style:       card.ToolCallOutlined,
								Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Review task", Instruction: "Check details", Source: "Lead", Target: "Worker"},
								Observation: taskcard.Observation{Phase: taskcard.Running, Attention: true},
							}).Bounds()
						})
					}, 460, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tt.Frame()

					if !tt.HasText("等待处理") {
						t.Fatalf("%s attention card must visibly render attention text", tc.name)
					}
					img := tt.Image()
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
				var st taskcard.State
				var bounds ui.Rect
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
						bounds = taskcard.Card(c, &st, taskcard.Options{
							Side:        taskcard.Sent,
							ToolName:    tc.toolName,
							Style:       card.ToolCallOutlined,
							Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Broken build", Instruction: "Check logs", Target: "Worker"},
							Observation: taskcard.Observation{Phase: taskcard.Failed, Attention: true},
						}).Bounds()
					})
				}, 460, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				wantDangerFace := tok.Surface.Canvas
				if opts.Mode != theme.AppearanceBlack {
					if tc.toolName != "" {
						wantDangerFace = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)
					} else {
						wantDangerFace = theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
					}
				}
				borderPx := tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y))
				wantDanger := theme.Composite(tok.Status.Danger.Border, wantDangerFace)
				if borderPx.R != wantDanger.R || borderPx.G != wantDanger.G || borderPx.B != wantDanger.B {
					t.Fatalf("%s failed+attention border = %v, want danger border %v", tc.name, borderPx, wantDanger)
				}
				facePx := tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+3)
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
			renderReceived := func(phase taskcard.Phase) (*ui.Tester, ui.Rect) {
				var st taskcard.State
				var bounds ui.Rect
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Children(func() {
						bounds = taskcard.Card(c, &st, taskcard.Options{
							Side:        taskcard.Received,
							Attempt:     taskcard.Attempt{TaskID: "t", ID: "a", Title: "Worker job", Instruction: "Run tests", Source: "Lead"},
							Observation: taskcard.Observation{Phase: phase},
						}).Bounds()
					})
				}, 460, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				return tt, bounds
			}

			failedTT, failedBounds := renderReceived(taskcard.Failed)
			returnedTT, returnedBounds := renderReceived(taskcard.Returned)

			if !failedTT.HasText("失败") {
				t.Fatal("received failed card should show concise failure label")
			}

			failedBorder := failedTT.Image().RGBAAt(int(failedBounds.X+failedBounds.W/2), int(failedBounds.Y))
			returnedBorder := returnedTT.Image().RGBAAt(int(returnedBounds.X+returnedBounds.W/2), int(returnedBounds.Y))
			if failedBorder != returnedBorder {
				t.Fatalf("received failed border = %v, want neutral border %v (must not use full red frame)", failedBorder, returnedBorder)
			}
			failedFace := failedTT.Image().RGBAAt(int(failedBounds.X+failedBounds.W/2), int(failedBounds.Y)+3)
			returnedFace := returnedTT.Image().RGBAAt(int(returnedBounds.X+returnedBounds.W/2), int(returnedBounds.Y)+3)
			if failedFace != returnedFace {
				t.Fatalf("received failed face = %v, want neutral face %v (must not use full red fill)", failedFace, returnedFace)
			}
		})
	}
}

func TestDisabledDispatchTraceStaysStill(t *testing.T) {
	var state taskcard.State
	tt := ui.NewTester(func(c *ui.Context) {
		taskcard.Card(c, &state, taskcard.Options{ToolName: "Dispatch", Observation: taskcard.Observation{Phase: taskcard.Dispatched}}).Disabled(true)
	}, 320, 160)
	first := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() || !bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("disabled dispatch trace animated")
	}
}

func TestDispatchTraceFollowsReadingDirection(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var state taskcard.State
		phase := taskcard.Unknown
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Direction(dir).Children(func() {
				taskcard.Card(c, &state, taskcard.Options{ToolName: "Dispatch", Observation: taskcard.Observation{Phase: phase}})
			})
		}, 320, 160)
		phase = taskcard.Dispatched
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
		var state taskcard.State
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			taskcard.Card(c, &state, taskcard.Options{
				ToolName: "Dispatch", ReduceMotion: true,
				Labels:      taskcard.Labels{Returned: "Returned", Running: "Running", Waiting: "Needs attention"},
				Attempt:     taskcard.Attempt{TargetID: "target"},
				Observation: taskcard.Observation{Phase: phase, Attention: true},
				Actions:     taskcard.Actions{Session: "Open", OnIntent: func(taskcard.Intent) {}},
			})
		}, 440, 140)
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
			want := app.Tokens().Border.Control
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
