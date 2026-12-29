package inlineedit_test

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestNativeSelectionAndFloatingEscape(t *testing.T) {
	for _, size := range []struct {
		w, h       int
		appearance theme.AppearanceOptions
	}{
		{900, 680, theme.AppearanceOptions{Mode: theme.AppearanceLight}},
		{390, 620, theme.AppearanceOptions{Mode: theme.AppearanceDark}},
		{390, 620, theme.AppearanceOptions{Mode: theme.AppearanceBlack}},
		{390, 620, theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true}},
	} {
		var state inlineedit.State
		const source = "First line.\r\n第二行 👩‍💻 with spaces."
		var requests []inlineedit.Request
		cancels := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(float32(size.w) - 48)).Style(st.Padding(20)).Children(func() {
				inlineedit.View(&state, source, inlineedit.Options{
					OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
					OnCancel:  func(inlineedit.Request) { cancels++ },
					OnAccept:  func(inlineedit.Change) {},
				})
			})
		}, testkit.WithSize(float32(size.w), float32(size.h)), testkit.WithAppearanceOptions(size.appearance)).Tester
		tt.SetLocale("en")
		if err := tt.Click(source); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		tt.Frame()
		if state.Phase() != inlineedit.Prompt {
			t.Fatalf("keyboard selection did not open prompt: phase=%v texts=%v", state.Phase(), tt.Texts())
		}
		r, ok := tt.Find("Rewrite instruction")
		if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > float32(size.w) || r.Y+r.H > float32(size.h) {
			t.Fatalf("floating prompt outside viewport: %v", r)
		}
		if err := tt.Click("Make shorter"); err != nil {
			t.Fatal(err)
		}
		if len(requests) != 1 || requests[0].Text != source || requests[0].Selection.End != utf8.RuneCountInString(source) {
			t.Fatalf("native CRLF/rune mapping lost source: %+v", requests)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if state.Phase() != inlineedit.Prompt || cancels != 1 {
			t.Fatalf("Escape did not stop to prompt: phase=%v cancels=%d", state.Phase(), cancels)
		}
		if bounds := tt.Image().Bounds(); bounds.Dx() != size.w || bounds.Dy() != size.h {
			t.Fatalf("unexpected render size %v", bounds)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if state.Phase() != inlineedit.Idle || cancels != 1 {
			t.Fatal("second Escape did not discard only the current interaction")
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		tt.Frame()
		if state.Phase() != inlineedit.Prompt {
			t.Fatal("closing the prompt did not return keyboard editing to the document")
		}
	}
}

func TestPointerSelectionOpensPromptAndIMEEnterDoesNotSubmit(t *testing.T) {
	var state inlineedit.State
	const text = "Select this sentence to rewrite."
	requests := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(340)).Style(st.Padding(20)).Children(func() {
			inlineedit.View(&state, text, inlineedit.Options{Embedded: true, OnRequest: func(inlineedit.Request) { requests++ }})
		})
	}, testkit.WithSize(390, 500)).Tester
	tt.SetLocale("en")
	r, ok := tt.Find(text)
	if !ok {
		t.Fatal("missing source")
	}
	tt.Press(ui.Point{X: r.X + 1, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W - 1, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W - 1, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Frame()
	if state.Phase() != inlineedit.Prompt {
		t.Fatal("pointer selection did not open prompt")
	}
	if err := tt.Click("Rewrite instruction"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("中文", 2)
	tt.Key(0, ui.KeyEnter)
	if requests != 0 {
		t.Fatal("IME composition submitted a rewrite")
	}
	tt.Compose("", 0)
	tt.Type("中文改写要求")
	tt.Key(0, ui.KeyEnter)
	if requests != 1 {
		t.Fatal("committed instruction did not submit")
	}
}

func TestTwoFloatingEditorsKeepSeparateIdentity(t *testing.T) {
	var first, second inlineedit.State
	selectText(t, &first, "First document", 0, 5)
	selectText(t, &second, "Second document", 0, 6)
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(400)).Style(st.Gap(200)).Children(func() {
			inlineedit.View(&first, "First document", inlineedit.Options{Labels: inlineedit.Labels{Instruction: "First instruction"}})
			inlineedit.View(&second, "Second document", inlineedit.Options{Labels: inlineedit.Labels{Instruction: "Second instruction"}})
		})
	}, testkit.WithSize(600, 800)).Tester
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "First instruction"); !ok {
		t.Fatal("first floating editor lost its input")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Second instruction"); !ok {
		t.Fatal("second floating editor reused the first overlay's identity")
	}
}

func TestEmbeddedKeyboardStopsAndRestoresFocus(t *testing.T) {
	var state inlineedit.State
	const source = "Rewrite this sentence."
	selectText(t, &state, source, 0, len(source))
	var request, canceled inlineedit.Request
	tt := testkit.New(t, func() {
		inlineedit.View(&state, source, inlineedit.Options{
			Embedded:  true,
			OnRequest: func(r inlineedit.Request) { request = r },
			OnCancel:  func(r inlineedit.Request) { canceled = r },
		})
	}, testkit.WithSize(450, 500), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Key(0, ui.KeyEnter)
	if state.Phase() != inlineedit.Generating || request.ID == 0 {
		t.Fatal("Enter did not start from the instruction")
	}
	tt.Key(0, ui.KeyEscape)
	if state.Phase() != inlineedit.Prompt || canceled != request {
		t.Fatalf("Escape did not stop the current request: phase=%v, canceled=%+v", state.Phase(), canceled)
	}
	tt.Type(" again")
	if state.Instruction() != "Rewrite clearly again" {
		t.Fatalf("typing did not return to the instruction: %q", state.Instruction())
	}
	tt.Key(0, ui.KeyEnter)
	if err := state.Resolve(request, comparison(t, source, "A rewritten sentence.")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.Phase() != inlineedit.Idle || state.Instruction() != "" {
		t.Fatal("Escape did not dismiss review when host acceptance was disabled")
	}
}

func TestFloatingOutsideDismissKeepsHostInputFocus(t *testing.T) {
	var state inlineedit.State
	const source = "Rewrite this sentence."
	selectText(t, &state, source, 0, len(source))
	hostText := ui.NewSignal("")
	request := begin(t, &state)
	var cancellations []inlineedit.Request
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(st.Fill)).Style(st.Gap(240)).Children(func() {
			inlineedit.View(&state, source, inlineedit.Options{OnCancel: func(r inlineedit.Request) {
				cancellations = append(cancellations, r)
			}})
			ui.TextInput(hostText).Label("Host input")
		})
	}, testkit.WithSize(450, 560), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	if err := tt.Click("Host input"); err != nil {
		t.Fatal(err)
	}
	if state.Phase() != inlineedit.Idle || len(cancellations) != 1 || cancellations[0] != request {
		t.Fatalf("outside press did not discard the generating attempt: phase=%v, cancellations=%+v", state.Phase(), cancellations)
	}
	tt.Type("host draft")
	if hostText.Peek() != "host draft" {
		t.Fatalf("dismissal took focus from the clicked input: %q", hostText)
	}
}

func TestReadOnlySelectionLeavesRewriteShortcutToHost(t *testing.T) {
	var state inlineedit.State
	const source = "Select and copy this sentence."
	hostShortcuts := 0
	tt := testkit.New(t, func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		inlineedit.View(&state, source, inlineedit.Options{ReadOnly: prop.True})
	}, testkit.WithSize(450, 500)).Tester
	if err := tt.Click(source); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyK)
	if hostShortcuts != 1 || state.Phase() != inlineedit.Idle {
		t.Fatalf("read-only text intercepted the host's shortcut: shortcuts=%d, phase=%v", hostShortcuts, state.Phase())
	}
}

func TestEmbeddedProviderReplyKeepsHostInputFocus(t *testing.T) {
	for _, success := range []bool{true, false} {
		var state inlineedit.State
		const source = "Rewrite this sentence."
		selectText(t, &state, source, 0, len(source))
		request := begin(t, &state)
		draft := ui.NewSignal("")
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Style(st.Gap(12)).Children(func() {
				inlineedit.View(&state, source, inlineedit.Options{
					Embedded: true, OnAccept: func(inlineedit.Change) {},
				})
				ui.TextInput(draft).Label("Host input")
			})
		}, testkit.WithSize(450, 560), testkit.WithReduceMotion(true)).Tester
		if err := tt.Click("Host input"); err != nil {
			t.Fatal(err)
		}
		tt.Type("before")
		if draft.Peek() != "before" {
			t.Fatalf("could not focus the host input: %q", draft)
		}
		if success {
			if err := state.Resolve(request, comparison(t, source, "New sentence.")); err != nil {
				t.Fatal(err)
			}
		} else if !state.Fail(request, "Provider error") {
			t.Fatal("could not publish failure to the current attempt")
		}
		tt.Frame()
		tt.Type(" after")
		if draft.Peek() != "before after" {
			t.Errorf("provider update (success=%t) took focus from the host input: %q", success, draft)
		}
	}
}

func TestRunningRewriteRetiresWhenViewBecomesUnavailable(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		mode := "floating"
		if embedded {
			mode = "embedded"
		}
		for _, reason := range []string{"window hidden", "route hidden", "ancestor disabled", "unmounted", "state replaced", "read only"} {
			t.Run(mode+"/"+reason, func(t *testing.T) {
				const source = "Rewrite this sentence."
				var original, replacement inlineedit.State
				state := ui.NewSignal(&original)
				selectText(t, state.Peek(), source, 0, len(source))
				hidden, disabled, removed, readOnly := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
				var request inlineedit.Request
				var canceled []inlineedit.Request
				tt := testkit.New(t, func() {
					ui.Column().Style(st.Width(390)).Hidden(hidden).Disabled(disabled).Children(func() {
						ui.Show(func() bool { return !removed.Get() }, func() {
							ui.DynamicOn(state.Get, func(st *inlineedit.State) {
								inlineedit.View(st, source, inlineedit.Options{
									Embedded: embedded, ReadOnly: readOnly.Get,
									OnRequest: func(r inlineedit.Request) { request = r },
									OnCancel:  func(r inlineedit.Request) { canceled = append(canceled, r) },
								})
							})
						})
					})
				}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true)).Tester
				tt.SetLocale("en")
				if err := tt.Click("Make shorter"); err != nil {
					t.Fatal(err)
				}
				if original.Phase() != inlineedit.Generating || request.ID == 0 {
					t.Fatal("rewrite did not start")
				}
				switch reason {
				case "window hidden":
					tt.SetWindowHidden(true)
				case "route hidden":
					hidden.Set(true)
				case "ancestor disabled":
					disabled.Set(true)
				case "unmounted":
					removed.Set(true)
				case "state replaced":
					state.Set(&replacement)
				case "read only":
					readOnly.Set(true)
				}
				for range 3 {
					tt.Frame()
				}
				if len(canceled) != 1 || canceled[0] != request || original.Fail(request, "late reply") {
					t.Errorf("request survived retirement: phase=%v cancellations=%+v", original.Phase(), canceled)
				}
				if _, ok := tt.AccessNamed("Stop"); ok {
					t.Error("retired rewrite left a Stop action")
				}
			})
		}
	}
}

func TestPendingSubmitPressCannotCrossSelectionReplacement(t *testing.T) {
	const source = "First second"
	for _, embedded := range []bool{false, true} {
		var state inlineedit.State
		selectText(t, &state, source, 0, 5)
		var requests []inlineedit.Request
		tt := testkit.New(t, func() {
			inlineedit.View(&state, source, inlineedit.Options{Embedded: embedded,
				OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
			})
		}, testkit.WithSize(460, 500), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		action, ok := tt.Find("Make shorter")
		if !ok {
			t.Fatal("missing preset")
		}
		x, y := action.X+action.W/2, action.Y+action.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		selectText(t, &state, source, 6, 12)
		tt.Frame()
		tt.Release(ui.Point{X: x, Y: y})
		if len(requests) != 0 || state.Phase() != inlineedit.Prompt {
			t.Errorf("embedded=%t: old preset press started a new selection: %+v", embedded, requests)
		}
		if err := tt.Click("Make shorter"); err != nil {
			t.Fatal(err)
		}
		if len(requests) != 1 || requests[0].Text != "second" {
			t.Errorf("embedded=%t: new selection was not actionable: %+v", embedded, requests)
		}
	}
}

func TestInlineEditCompositionEscapeKeepsPrompt(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		t.Run(fmt.Sprint(embedded), func(t *testing.T) {
			const source = "Rewrite this sentence."
			var state inlineedit.State
			selectText(t, &state, source, 0, len(source))
			tt := testkit.New(t, func() {
				inlineedit.View(&state, source, inlineedit.Options{Embedded: embedded})
			}, testkit.WithSize(440, 460), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Compose("zhong", 5)
			tt.Key(0, ui.KeyEscape)
			if state.Phase() != inlineedit.Prompt || !tt.Focused("Rewrite instruction") {
				t.Errorf("IME Escape closed the prompt: phase=%v focused=%v", state.Phase(), tt.Focused("Rewrite instruction"))
			}
			tt.Compose("", 0)
			tt.Key(0, ui.KeyEscape)
			if state.Phase() != inlineedit.Idle {
				t.Error("Escape after composition did not close the prompt")
			}
		})
	}
}

func TestInlineEditPresetPressDoesNotCrossPresetReplacement(t *testing.T) {
	const source = "Rewrite this sentence."
	var state inlineedit.State
	selectText(t, &state, source, 0, len(source))
	state.SetPresets([]inlineedit.Preset{{Label: "Preset action", Instruction: "Shorten"}})
	var requests []inlineedit.Request
	tt := testkit.New(t, func() {
		inlineedit.View(&state, source, inlineedit.Options{Embedded: true,
			OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
		})
	}, testkit.WithSize(440, 460)).Tester
	tt.SetLocale("en")
	button, ok := tt.Find("Preset action")
	if !ok {
		t.Fatal("missing preset")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	state.SetPresets([]inlineedit.Preset{{Label: "Preset action", Instruction: "Expand"}})
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	if len(requests) != 0 {
		t.Errorf("stale press activated its replacement: %+v", requests)
	}
	if err := tt.Click("Preset action"); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || requests[0].Instruction != "Expand" {
		t.Fatalf("fresh press did not run the replacement: %+v", requests)
	}
}

func TestInlineEditCancelHandlesReentrantSelection(t *testing.T) {
	const source = "Rewrite this sentence."
	var state inlineedit.State
	selectText(t, &state, source, 0, len(source))
	var request inlineedit.Request
	var original int
	tt := testkit.New(t, func() {
		inlineedit.View(&state, source, inlineedit.Options{Embedded: true,
			OnCancel: func(r inlineedit.Request) {
				if r != request {
					t.Fatalf("canceled wrong request: %+v", r)
				}
				original++
				// Reenter with a new selection while retiring the old request.
				selectText(t, &state, source, 8, 12)
			},
			OnRequest: func(r inlineedit.Request) { request = r },
		})
	}, testkit.WithSize(440, 460)).Tester
	tt.SetLocale("en")
	if err := tt.Click("Make shorter"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	sel, ok := state.Selection()
	if original != 1 || !ok || sel != (inlineedit.Selection{Start: 8, End: 12}) {
		t.Fatalf("cancellation lost handler or reentrant selection: original=%d selection=%+v", original, sel)
	}
	if state.Fail(request, "late reply") {
		t.Fatal("reentrant selection accepted old reply")
	}
}

func TestInlineEditInvalidTypographyUsesDefaultGeometry(t *testing.T) {
	const source = "Prose with enough words to wrap in the viewport."
	var state inlineedit.State
	var size, height float32
	sizeKey := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		ui.DynamicOn(sizeKey.Get, func(int) {
			inlineedit.View(&state, source, inlineedit.Options{FontSize: size, LineHeight: height})
		})
	}, testkit.WithSize(260, 300)).Tester
	before, ok := tt.Find(source)
	if !ok {
		t.Fatal("missing default prose")
	}
	for _, value := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		for _, font := range []bool{true, false} {
			size, height = 0, value
			if font {
				size, height = value, 0
			}
			sizeKey.Set(sizeKey.Peek() + 1)
			tt.Frame()
			after, ok := tt.Find(source)
			if !ok || before != after {
				t.Errorf("font size %g, line height %g changed the prose geometry: %v -> %v", size, height, before, after)
			}
		}
	}
}

func TestInlineEditUnmountRemovesAnimatedOverlay(t *testing.T) {
	const source = "Rewrite this sentence."
	var state inlineedit.State
	mounted := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Children(func() {
			ui.Show(mounted, func() {
				inlineedit.View(&state, source, inlineedit.Options{})
			})
			ui.Text("Host content")
		})
	}, testkit.WithSize(460, 420)).Tester
	bare := bytes.Clone(tt.Image().Pix)
	selectText(t, &state, source, 0, len(source))
	mounted.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(tt.Image().Pix, bare) {
		t.Fatal("fixture never drew the mounted editor")
	}
	mounted.Set(false)
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, bare) {
		t.Fatal("unmounted editor left a floating exit frame over the host")
	}
	if n := tt.Timers(); n != 0 {
		t.Fatalf("detached panel retained %d timers", n)
	}
}

func TestInlineEditSelectionDragDoesNotCrossOwnerSwap(t *testing.T) {
	const source = "Select this sentence to rewrite."
	var first, second inlineedit.State
	state := ui.NewSignal(&first)
	tt := testkit.New(t, func() {
		ui.DynamicOn(state.Get, func(st *inlineedit.State) {
			inlineedit.View(st, source, inlineedit.Options{Embedded: true})
		})
	}, testkit.WithSize(450, 400), testkit.WithReduceMotion(true)).Tester
	text, ok := tt.Find(source)
	if !ok {
		t.Fatal("missing source")
	}
	start, end, y := text.X+1, text.X+text.W-1, text.Y+text.H/2
	tt.Press(ui.Point{X: start, Y: y}, 0)
	tt.MoveTo(ui.Point{X: end, Y: y})
	state.Set(&second)
	tt.Frame()
	tt.Release(ui.Point{X: end, Y: y})
	tt.Frame()
	if second.Phase() != inlineedit.Idle {
		t.Fatalf("old selection drag opened the replacement editor: phase=%v", second.Phase())
	}

	tt.Press(ui.Point{X: start, Y: y}, 0)
	tt.MoveTo(ui.Point{X: end, Y: y})
	tt.Release(ui.Point{X: end, Y: y})
	tt.Frame()
	if second.Phase() != inlineedit.Prompt {
		t.Fatal("a new drag could not select text in the replacement editor")
	}
}

func TestHostStartedRewriteSurvivesHiddenRoute(t *testing.T) {
	const source = "Rewrite this sentence."
	var state inlineedit.State
	selectText(t, &state, source, 0, len(source))
	state.SetInstruction("Shorten")
	req, err := state.Begin()
	if err != nil {
		t.Fatal(err)
	}
	hidden := ui.NewSignal(false)
	var canceled []inlineedit.Request
	tester := testkit.New(t, func() {
		ui.Column().Style(st.Width(390)).Hidden(hidden).Children(func() {
			inlineedit.View(&state, source, inlineedit.Options{
				OnCancel: func(r inlineedit.Request) { canceled = append(canceled, r) },
			})
		})
	}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true)).Tester
	tester.SetLocale("en")
	if _, ok := tester.AccessNamed("Stop"); !ok {
		t.Fatal("missing Stop action while visible")
	}
	hidden.Set(true)
	for range 3 {
		tester.Frame()
	}
	if len(canceled) != 0 || state.Phase() != inlineedit.Generating {
		t.Fatalf("hidden route discarded host-started request: phase=%v cancellations=%+v", state.Phase(), canceled)
	}
	if _, ok := tester.AccessNamed("Stop"); ok {
		t.Fatal("hidden route kept floating Stop action mounted")
	}
	hidden.Set(false)
	for range 2 {
		tester.Frame()
	}
	if _, ok := tester.AccessNamed("Stop"); !ok {
		t.Fatal("re-shown route did not restore Stop action for host-started request")
	}
	if !state.Fail(req, "demo") {
		t.Fatal("host-started request no longer accepted replies after route returned")
	}
}

func TestInitiallyHiddenFloatingSelectionRetires(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	hidden := ui.NewSignal(true)
	escapes := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			ui.Button("Outside").AutoFocus()
			ui.Box().Hidden(hidden).Children(func() {
				inlineedit.View(&s, actionDocument, inlineedit.Options{})
			})
		})
	}, testkit.WithSize(480, 240)).Tester
	tt.SetLocale("en")
	if _, ok := tt.AccessNamed("Rewrite instruction"); ok || s.Phase() != inlineedit.Idle {
		t.Fatalf("hidden selection kept the prompt: phase=%v", s.Phase())
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 || !tt.Focused("Outside") {
		t.Fatalf("hidden prompt took host focus or Escape: escapes=%d", escapes)
	}
	hidden.Set(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("Rewrite instruction"); ok {
		t.Fatal("showing the route reopened a retired selection")
	}
}

func TestInitiallyHiddenProposalKeepsHostFocus(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	resolve(t, &s, begin(t, &s), "One")
	hidden := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Children(func() {
			ui.Button("Outside").AutoFocus()
			ui.Box().Hidden(hidden).Children(func() {
				inlineedit.View(&s, actionDocument, inlineedit.Options{})
			})
		})
	}, testkit.WithSize(480, 300)).Tester
	tt.SetLocale("en")
	if !tt.Focused("Outside") || s.Phase() != inlineedit.Review {
		t.Fatal("hidden proposal changed focus or phase")
	}
	hidden.Set(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("Edit instruction"); !ok || !tt.Focused("Outside") {
		t.Fatal("showing the completed proposal failed to restore its controls with focus on the host")
	}
}

func TestFloatingBarFollowsSelectedTextClip(t *testing.T) {
	source := "Selected text.\n" + strings.Repeat("Another visible line.\n", 50)
	for _, running := range []bool{false, true} {
		var s inlineedit.State
		selectText(t, &s, source, 0, 8)
		scroll := ui.NewScrollState()
		var started inlineedit.Request
		var canceled []inlineedit.Request
		escapes := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
				ui.Button("Outside")
				ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					inlineedit.View(&s, source, inlineedit.Options{
						OnRequest: func(r inlineedit.Request) { started = r },
						OnCancel:  func(r inlineedit.Request) { canceled = append(canceled, r) },
					}).Style(st.Shrink(0))
				})
			})
		}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		if !tt.Focused("Rewrite instruction") || scroll.MaxY() < 200 {
			t.Fatalf("selection fixture: focus=%v scroll range=%g", tt.Focused("Rewrite instruction"), scroll.MaxY())
		}
		if running {
			if err := tt.Click("Make shorter"); err != nil || started.ID == 0 {
				t.Fatalf("failed to start rewrite: %v", err)
			}
		}
		scroll.ScrollTo(0, 200)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, ""); ok || s.Phase() != inlineedit.Idle || scroll.Y() != 200 {
			t.Fatalf("scrolled selection kept its floating interaction: phase=%v scroll=%g", s.Phase(), scroll.Y())
		}
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("Outside") || escapes != 1 {
			t.Fatalf("retired bar kept focus or Escape: escapes=%d", escapes)
		}
		scroll.ScrollTo(0, 0)
		tt.Frame()
		if _, ok := tt.AccessNamed("Rewrite instruction"); ok {
			t.Fatal("scrolling back reopened the retired prompt")
		}
		if running && (len(canceled) != 1 || canceled[0] != started || s.Fail(started, "late")) {
			t.Fatalf("retired request: started=%+v canceled=%+v", started, canceled)
		}
	}
}

func TestRewriteActionRejectsLateDisabledOwner(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		var s inlineedit.State
		selectText(t, &s, actionDocument, 0, 5)
		disabled := ui.NewSignal(false)
		var requests int
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Children(func() {
				inlineedit.View(&s, actionDocument, inlineedit.Options{Embedded: embedded,
					OnRequest: func(inlineedit.Request) { requests++ },
				})
			}).Disabled(disabled)
		}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		releaseButton(t, tt, "Make shorter", func() { disabled.Set(true) })
		if requests != 0 || !embedded && s.Phase() != inlineedit.Idle {
			t.Fatalf("release on disabled owner: embedded=%v requests=%d phase=%v", embedded, requests, s.Phase())
		}
	}
}

func TestDetachedFloatingBarKeepsProviderReply(t *testing.T) {
	for _, fail := range []bool{false, true} {
		var s inlineedit.State
		selectText(t, &s, actionDocument, 0, 5)
		req := begin(t, &s)
		scroll := ui.NewScrollState()
		var escapes int
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
				ui.Button("Outside")
				ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					inlineedit.View(&s, actionDocument, inlineedit.Options{})
					ui.Box().Style(st.Height(800)).Style(st.Shrink(0))
				})
			})
		}, testkit.WithSize(540, 380), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		scroll.ScrollTo(0, scroll.MaxY())
		tt.Frame()
		if _, ok := tt.AccessNamed("Stop"); ok || s.Phase() != inlineedit.Generating {
			t.Fatal("scrolling did not suspend the host-started request's controls")
		}
		phase, control := inlineedit.Review, "Edit instruction"
		if fail {
			phase, control = inlineedit.Failed, "Rewrite instruction"
			if !s.Fail(req, "Try again") {
				t.Fatal("failed reply rejected")
			}
		} else {
			resolve(t, &s, req, "One")
		}
		tt.Frame()
		if _, ok := tt.AccessNamed(control); ok || s.Phase() != phase {
			t.Fatalf("offscreen reply: control=%v phase=%v", ok, s.Phase())
		}
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEscape)
		scroll.ScrollTo(0, 0)
		tt.Frame()
		if _, ok := tt.AccessNamed(control); !ok || !tt.Focused("Outside") || s.Phase() != phase || escapes != 1 {
			t.Fatalf("restored reply: control=%v phase=%v escapes=%d", ok, s.Phase(), escapes)
		}
	}
}

func TestFloatingBarFollowsTransformedProse(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		var state inlineedit.State
		selectText(t, &state, actionDocument, 0, 5)
		offset := ui.NewSignal(float32(0))
		requests := 0
		h := testkit.New(t, func() {
			ui.Column().Direction(direction).Style(st.Width(440), st.Dynamic(func() st.Attr { return st.Translate(0, offset.Get()) })).Children(func() {
				inlineedit.View(&state, actionDocument, inlineedit.Options{
					OnRequest: func(inlineedit.Request) { requests++ },
				})
			})
		}, testkit.WithReduceMotion(true))
		h.SetLocale("en")
		before := h.MustAccessNamed("Rewrite instruction").Bounds
		offset.Set(64)
		h.Frame()
		after := h.MustAccessNamed("Rewrite instruction").Bounds
		if math.Abs(float64(after.Y-before.Y-64)) > 1 {
			t.Fatalf("panel did not follow transform: %v -> %v", before, after)
		}
		h.MustClick("Make shorter")
		if requests != 1 {
			t.Fatal("translated panel did not receive its own click")
		}
	}
}

func TestInlineEditDisabledContract(t *testing.T) {
	const doc = "Rewrite this sentence cleanly."
	var states [2]inlineedit.State
	selectText(t, &states[0], doc, 0, 7)
	selectText(t, &states[1], doc, 0, 7)
	idx := 0
	requests := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			s := &states[idx]
			idx++
			return inlineedit.View(s, doc, inlineedit.Options{
				Embedded: true,
				Labels:   inlineedit.Labels{Submit: "RunRewrite"},
				Presets:  []inlineedit.Preset{{Label: "ShortenNow", Instruction: "Shorten"}},
				OnRequest: func(r inlineedit.Request) {
					requests++
					s.Stop()
				},
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			states[0].SetInstruction("Updated draft")
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			if b, ok := h.AccessByRole(ui.RoleButton, "ShortenNow"); ok && b.Bounds.W > 0 {
				h.ClickAt(testkit.AccessCenter(b))
			}
		},
		Fires: func() int { return requests },
	})
}

func TestVisibleEnglishSelectionInRTL(t *testing.T) {
	source := strings.Repeat("Selected text ", 8)
	var state inlineedit.State
	selectText(t, &state, source, 0, len(source))
	state.SetInstruction("")
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(st.Size(st.Fill), st.Direction(st.Horizontal), st.Overflow(st.ScrollX)).TrackScroll(scroll).Children(func() {
			ui.Column().Direction(ui.RightToLeft).Style(st.Width(820), st.Shrink(0)).Children(func() {
				inlineedit.View(&state, source, inlineedit.Options{OnRequest: func(inlineedit.Request) {}}).Style(st.Width(st.Fill))
			})
		})
	}, testkit.WithSize(470, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Rewrite instruction")
	h.Type("shorten")
	if state.Instruction() != "shorten" {
		t.Fatal("instruction not entered")
	}
	scroll.ScrollTo(330, 0)
	h.Frame()
	if scroll.X() != 330 || state.Phase() != inlineedit.Prompt || state.Instruction() != "shorten" {
		t.Fatalf("scroll=%g phase=%v instruction=%q", scroll.X(), state.Phase(), state.Instruction())
	}
}
