package inlineedit_test

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/theme"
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
		appearance := theme.NewAppearance(size.appearance)
		var state inlineedit.State
		const source = "First line.\r\n第二行 👩‍💻 with spaces."
		var requests []inlineedit.Request
		cancels := 0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Width(float32(size.w) - 48).Padding(20).Children(func() {
				inlineedit.View(c.Key("doc"), &state, inlineedit.Options{Text: source,
					OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
					OnCancel:  func(inlineedit.Request) { cancels++ },
					OnAccept:  func(inlineedit.Change) {},
				})
			})
		}, size.w, size.h)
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
		if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
			name := "inline-edit-desktop-light.png"
			switch size.appearance.Mode {
			case theme.AppearanceDark:
				name = "inline-edit-narrow-dark.png"
			case theme.AppearanceBlack:
				name = fmt.Sprintf("inline-edit-narrow-oled-hc-%t.png", size.appearance.HighContrast)
			}
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, tt.Image())
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(340).Padding(20).Children(func() {
			inlineedit.View(c, &state, inlineedit.Options{Text: text, Embedded: true, OnRequest: func(inlineedit.Request) { requests++ }})
		})
	}, 390, 500)
	tt.SetLocale("en")
	r, ok := tt.Find(text)
	if !ok {
		t.Fatal("missing source")
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+r.W-1, r.Y+r.H/2)
	tt.Release(r.X+r.W-1, r.Y+r.H/2)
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(400).Gap(200).Children(func() {
			inlineedit.View(c.Key("first"), &first, inlineedit.Options{Text: "First document", Labels: inlineedit.Labels{Instruction: "First instruction"}})
			inlineedit.View(c.Key("second"), &second, inlineedit.Options{Text: "Second document", Labels: inlineedit.Labels{Instruction: "Second instruction"}})
		})
	}, 600, 800)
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
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &state, inlineedit.Options{
			Text: source, Embedded: true, ReduceMotion: true,
			OnRequest: func(r inlineedit.Request) { request = r },
			OnCancel:  func(r inlineedit.Request) { canceled = r },
		})
	}, 450, 500)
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
	if state.Instruction != "Rewrite clearly again" {
		t.Fatalf("typing did not return to the instruction: %q", state.Instruction)
	}
	tt.Key(0, ui.KeyEnter)
	if err := state.Resolve(request, comparison(t, source, "A rewritten sentence.")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if state.Phase() != inlineedit.Idle || state.Instruction != "" {
		t.Fatal("Escape did not dismiss review when host acceptance was disabled")
	}
}

func TestFloatingOutsideDismissKeepsHostInputFocus(t *testing.T) {
	var state inlineedit.State
	const source = "Rewrite this sentence."
	selectText(t, &state, source, 0, len(source))
	var hostText string
	request := begin(t, &state)
	var cancellations []inlineedit.Request
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Gap(240).Children(func() {
			inlineedit.View(c.Key("edit"), &state, inlineedit.Options{Text: source, ReduceMotion: true, OnCancel: func(r inlineedit.Request) {
				cancellations = append(cancellations, r)
			}})
			ui.TextInput(c.Key("host"), &hostText).Label("Host input")
		})
	}, 450, 560)
	tt.SetLocale("en")
	if err := tt.Click("Host input"); err != nil {
		t.Fatal(err)
	}
	if state.Phase() != inlineedit.Idle || len(cancellations) != 1 || cancellations[0] != request {
		t.Fatalf("outside press did not discard the generating attempt: phase=%v, cancellations=%+v", state.Phase(), cancellations)
	}
	tt.Type("host draft")
	if hostText != "host draft" {
		t.Fatalf("dismissal took focus from the clicked input: %q", hostText)
	}
}

func TestReadOnlySelectionLeavesRewriteShortcutToHost(t *testing.T) {
	var state inlineedit.State
	const source = "Select and copy this sentence."
	hostShortcuts := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() { hostShortcuts++ })
		inlineedit.View(c, &state, inlineedit.Options{Text: source, ReadOnly: true})
	}, 450, 500)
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
		var draft string
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				inlineedit.View(c.Key("edit"), &state, inlineedit.Options{
					Text: source, Embedded: true, ReduceMotion: true, OnAccept: func(inlineedit.Change) {},
				})
				ui.TextInput(c.Key("host"), &draft).Label("Host input")
			})
		}, 450, 560)
		if err := tt.Click("Host input"); err != nil {
			t.Fatal(err)
		}
		tt.Type("before")
		if draft != "before" {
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
		if draft != "before after" {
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
				state := &original
				selectText(t, state, source, 0, len(source))
				var hidden, disabled, removed, readOnly bool
				var request inlineedit.Request
				var canceled []inlineedit.Request
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Width(390).Hidden(hidden).Disabled(disabled).Children(func() {
						if !removed {
							inlineedit.View(c.Key("rewrite"), state, inlineedit.Options{
								Text: source, Embedded: embedded, ReadOnly: readOnly, ReduceMotion: true,
								OnRequest: func(r inlineedit.Request) { request = r },
								OnCancel:  func(r inlineedit.Request) { canceled = append(canceled, r) },
							})
						}
					})
				}, 420, 480)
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
					hidden = true
				case "ancestor disabled":
					disabled = true
				case "unmounted":
					removed = true
				case "state replaced":
					state = &replacement
				case "read only":
					readOnly = true
				}
				for range 3 {
					tt.Frame()
				}
				if len(canceled) != 1 || canceled[0] != request || original.Fail(request, "late reply") {
					t.Errorf("request survived retirement: phase=%v cancellations=%+v", original.Phase(), canceled)
				}
				if _, ok := tt.Access("Stop"); ok {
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
		tt := ui.NewTester(func(c *ui.Context) {
			inlineedit.View(c, &state, inlineedit.Options{Text: source, Embedded: embedded, ReduceMotion: true,
				OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
			})
		}, 460, 500)
		tt.SetLocale("en")
		action, ok := tt.Find("Make shorter")
		if !ok {
			t.Fatal("missing preset")
		}
		x, y := action.X+action.W/2, action.Y+action.H/2
		tt.Press(x, y)
		selectText(t, &state, source, 6, 12)
		tt.Frame()
		tt.Release(x, y)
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
			tt := ui.NewTester(func(c *ui.Context) {
				inlineedit.View(c, &state, inlineedit.Options{Text: source, Embedded: embedded, ReduceMotion: true})
			}, 440, 460)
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
	presets := []inlineedit.Preset{{Label: "Preset action", Instruction: "Shorten"}}
	var requests []inlineedit.Request
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &state, inlineedit.Options{Text: source, Embedded: true, Presets: presets,
			OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
		})
	}, 440, 460)
	tt.SetLocale("en")
	button, ok := tt.Find("Preset action")
	if !ok {
		t.Fatal("missing preset")
	}
	x, y := button.X+button.W/2, button.Y+button.H/2
	tt.Press(x, y)
	presets = []inlineedit.Preset{{Label: "Preset action", Instruction: "Expand"}}
	tt.Frame()
	tt.Release(x, y)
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

func TestInlineEditCancelGoesToOriginalRequestHandler(t *testing.T) {
	const source = "Rewrite this sentence."
	var state inlineedit.State
	selectText(t, &state, source, 0, len(source))
	var request inlineedit.Request
	var original, replacement int
	cancel := func(r inlineedit.Request) {
		if r != request {
			t.Fatalf("canceled wrong request: %+v", r)
		}
		original++
		// Reenter with a new selection while retiring the old request.
		selectText(t, &state, source, 8, 12)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &state, inlineedit.Options{Text: source, Embedded: true, OnCancel: cancel,
			OnRequest: func(r inlineedit.Request) { request = r },
		})
	}, 440, 460)
	tt.SetLocale("en")
	if err := tt.Click("Make shorter"); err != nil {
		t.Fatal(err)
	}
	cancel = func(inlineedit.Request) { replacement++ }
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	sel, ok := state.Selection()
	if original != 1 || replacement != 0 || !ok || sel != (inlineedit.Selection{Start: 8, End: 12}) {
		t.Fatalf("cancellation lost original handler or reentrant selection: original=%d replacement=%d selection=%+v", original, replacement, sel)
	}
	if state.Fail(request, "late reply") {
		t.Fatal("reentrant selection accepted old reply")
	}
}

func TestInlineEditInvalidTypographyUsesDefaultGeometry(t *testing.T) {
	const source = "Prose with enough words to wrap in the viewport."
	var state inlineedit.State
	var size, height float32
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &state, inlineedit.Options{Text: source, FontSize: size, LineHeight: height})
	}, 260, 300)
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
	mounted := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			if mounted {
				inlineedit.View(c.Key("rewrite"), &state, inlineedit.Options{Text: source})
			}
			ui.Text(c.Key("host"), "Host content")
		})
	}, 460, 420)
	bare := bytes.Clone(tt.Image().Pix)
	selectText(t, &state, source, 0, len(source))
	mounted = true
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if bytes.Equal(tt.Image().Pix, bare) {
		t.Fatal("fixture never drew the mounted editor")
	}
	mounted = false
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, bare) {
		t.Fatal("unmounted editor left a floating exit frame over the host")
	}
}

func TestInlineEditSelectionDragDoesNotCrossOwnerSwap(t *testing.T) {
	const source = "Select this sentence to rewrite."
	var first, second inlineedit.State
	state := &first
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, state, inlineedit.Options{Text: source, Embedded: true, ReduceMotion: true})
	}, 450, 400)
	text, ok := tt.Find(source)
	if !ok {
		t.Fatal("missing source")
	}
	start, end, y := text.X+1, text.X+text.W-1, text.Y+text.H/2
	tt.Press(start, y)
	tt.Move(end, y)
	state = &second
	tt.Frame()
	tt.Release(end, y)
	tt.Frame()
	if second.Phase() != inlineedit.Idle {
		t.Fatalf("old selection drag opened the replacement editor: phase=%v", second.Phase())
	}

	tt.Press(start, y)
	tt.Move(end, y)
	tt.Release(end, y)
	tt.Frame()
	if second.Phase() != inlineedit.Prompt {
		t.Fatal("a new drag could not select text in the replacement editor")
	}
}

func TestHostStartedRewriteSurvivesHiddenRoute(t *testing.T) {
	const source = "Rewrite this sentence."
	var state inlineedit.State
	selectText(t, &state, source, 0, len(source))
	state.Instruction = "Shorten"
	req, err := state.Begin()
	if err != nil {
		t.Fatal(err)
	}
	hidden := false
	var canceled []inlineedit.Request
	tester := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(390).Hidden(hidden).Children(func() {
			inlineedit.View(c.Key("rewrite"), &state, inlineedit.Options{
				Text: source, ReduceMotion: true,
				OnCancel: func(r inlineedit.Request) { canceled = append(canceled, r) },
			})
		})
	}, 420, 480)
	tester.SetLocale("en")
	if _, ok := tester.Access("Stop"); !ok {
		t.Fatal("missing Stop action while visible")
	}
	hidden = true
	for range 3 {
		tester.Frame()
	}
	if len(canceled) != 0 || state.Phase() != inlineedit.Generating {
		t.Fatalf("hidden route discarded host-started request: phase=%v cancellations=%+v", state.Phase(), canceled)
	}
	if _, ok := tester.Access("Stop"); ok {
		t.Fatal("hidden route kept floating Stop action mounted")
	}
	hidden = false
	for range 2 {
		tester.Frame()
	}
	if _, ok := tester.Access("Stop"); !ok {
		t.Fatal("re-shown route did not restore Stop action for host-started request")
	}
	if !state.Fail(req, "demo") {
		t.Fatal("host-started request no longer accepted replies after route returned")
	}
}

func TestInitiallyHiddenFloatingSelectionRetires(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	hidden := true
	escapes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			ui.Button(c, "Outside").AutoFocus()
			ui.Box(c).Hidden(hidden).Children(func() {
				inlineedit.View(c, &s, inlineedit.Options{Text: actionDocument})
			})
		})
	}, 480, 240)
	tt.SetLocale("en")
	if _, ok := tt.Access("Rewrite instruction"); ok || s.Phase() != inlineedit.Idle {
		t.Fatalf("hidden selection kept the prompt: phase=%v", s.Phase())
	}
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 || !tt.Focused("Outside") {
		t.Fatalf("hidden prompt took host focus or Escape: escapes=%d", escapes)
	}
	hidden = false
	tt.Frame()
	if _, ok := tt.Access("Rewrite instruction"); ok {
		t.Fatal("showing the route reopened a retired selection")
	}
}

func TestInitiallyHiddenProposalKeepsHostFocus(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	resolve(t, &s, begin(t, &s), "One")
	hidden := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c, "Outside").AutoFocus()
			ui.Box(c).Hidden(hidden).Children(func() {
				inlineedit.View(c, &s, inlineedit.Options{Text: actionDocument})
			})
		})
	}, 480, 300)
	tt.SetLocale("en")
	if !tt.Focused("Outside") || s.Phase() != inlineedit.Review {
		t.Fatal("hidden proposal changed focus or phase")
	}
	hidden = false
	tt.Frame()
	if _, ok := tt.Access("Edit instruction"); !ok || !tt.Focused("Outside") {
		t.Fatal("showing the completed proposal failed to restore its controls with focus on the host")
	}
}

func TestFloatingBarFollowsSelectedTextClip(t *testing.T) {
	source := "Selected text.\n" + strings.Repeat("Another visible line.\n", 50)
	for _, running := range []bool{false, true} {
		var s inlineedit.State
		selectText(t, &s, source, 0, 8)
		var scroll ui.ScrollState
		var started inlineedit.Request
		var canceled []inlineedit.Request
		escapes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
				ui.Button(c, "Outside")
				ui.Scroll(c).Fill().Scrollbars(false).TrackScroll(&scroll).Children(func() {
					inlineedit.View(c, &s, inlineedit.Options{Text: source, ReduceMotion: true,
						OnRequest: func(r inlineedit.Request) { started = r },
						OnCancel:  func(r inlineedit.Request) { canceled = append(canceled, r) },
					}).Shrink(0)
				})
			})
		}, 520, 400)
		tt.SetLocale("en")
		if !tt.Focused("Rewrite instruction") || scroll.MaxY < 200 {
			t.Fatalf("selection fixture: focus=%v scroll range=%g", tt.Focused("Rewrite instruction"), scroll.MaxY)
		}
		if running {
			if err := tt.Click("Make shorter"); err != nil || started.ID == 0 {
				t.Fatalf("failed to start rewrite: %v", err)
			}
		}
		scroll.Y = 200
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, ""); ok || s.Phase() != inlineedit.Idle || scroll.Y != 200 {
			t.Fatalf("scrolled selection kept its floating interaction: phase=%v scroll=%g", s.Phase(), scroll.Y)
		}
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("Outside") || escapes != 1 {
			t.Fatalf("retired bar kept focus or Escape: escapes=%d", escapes)
		}
		scroll.Y = 0
		tt.Frame()
		if _, ok := tt.Access("Rewrite instruction"); ok {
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
		var disabled bool
		var requests int
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Children(func() {
				inlineedit.View(c, &s, inlineedit.Options{Text: actionDocument, Embedded: embedded, ReduceMotion: true,
					OnRequest: func(inlineedit.Request) { requests++ },
				})
			}).Disabled(disabled)
		}, 500, 400)
		tt.SetLocale("en")
		releaseButton(t, tt, "Make shorter", func() { disabled = true })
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
		var scroll ui.ScrollState
		var escapes int
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
				ui.Button(c, "Outside")
				ui.Scroll(c).Fill().Scrollbars(false).TrackScroll(&scroll).Children(func() {
					inlineedit.View(c, &s, inlineedit.Options{Text: actionDocument, ReduceMotion: true})
					ui.Box(c).Height(800).Shrink(0)
				})
			})
		}, 540, 380)
		tt.SetLocale("en")
		scroll.Y = scroll.MaxY
		tt.Frame()
		if _, ok := tt.Access("Stop"); ok || s.Phase() != inlineedit.Generating {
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
		if _, ok := tt.Access(control); ok || s.Phase() != phase {
			t.Fatalf("offscreen reply: control=%v phase=%v", ok, s.Phase())
		}
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEscape)
		scroll.Y = 0
		tt.Frame()
		if _, ok := tt.Access(control); !ok || !tt.Focused("Outside") || s.Phase() != phase || escapes != 1 {
			t.Fatalf("restored reply: control=%v phase=%v escapes=%d", ok, s.Phase(), escapes)
		}
	}
}
