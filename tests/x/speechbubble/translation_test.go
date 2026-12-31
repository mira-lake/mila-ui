package speechbubble_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestBubbleVerbatimTagAndTranslationToggle(t *testing.T) {
	showSentEN := ui.NewSignal(false)
	const literal = "确认删除"
	native := "把按钮改成 确认删除 并验证"
	sentEN := "Change button text to 确认删除 and verify"
	var clicked speechbubble.InlineTag

	h := testkit.New(t, func() {
		body := func() string {
			if showSentEN.Get() {
				return sentEN
			}
			return native
		}
		speechbubble.Bubble(speechbubble.Options{
			Text:      body,
			Alignment: speechbubble.End,
			Metadata:  prop.Str("23:17"),
			InlineTagsReader: func() []speechbubble.InlineTag {
				text := body()
				idx := strings.Index(text, literal)
				if idx < 0 {
					return nil
				}
				return []speechbubble.InlineTag{{
					ID:     "verbatim-1",
					Start:  idx,
					End:    idx + len(literal),
					Kind:   speechbubble.TagVerbatim,
					Detail: "Sent verbatim without translation",
				}}
			},
			OnInlineTagClick: func(tag speechbubble.InlineTag) { clicked = tag },
			Actions: func() {
				speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
					ShowingOriginal: showSentEN.Get,
					OnToggle:        func() { showSentEN.Set(!showSentEN.Peek()) },
				}).Key("bubble-translation-toggle")
			},
		}).Key("verbatim-bubble")
	}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Verify TranslationToggle shows the full label above a stationary control.
	restBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "查看原文")
	if !ok || !restBtn.Checked {
		t.Fatal("expected a checked toggle for the translated message")
	}
	tt.MoveTo(ui.Point{X: restBtn.Bounds.X + restBtn.Bounds.W/2, Y: restBtn.Bounds.Y + restBtn.Bounds.H/2})
	tt.Advance(time.Second)
	hoverBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "查看原文")
	if !ok || hoverBtn.Bounds != restBtn.Bounds || !expandedText(tt, "查看原文") {
		t.Fatalf("translation label did not float on hover: rest=%+v hover=%+v (ok=%t)", restBtn.Bounds, hoverBtn.Bounds, ok)
	}
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()

	if err := tt.Click(literal); err != nil {
		t.Fatalf("click verbatim chip in native view: %v", err)
	}
	if clicked.Kind != speechbubble.TagVerbatim || clicked.ID != "verbatim-1" {
		t.Fatalf("clicked = %+v, want TagVerbatim verbatim-1", clicked)
	}

	// Toggle in place to sent English view, collapse on mouse-out, and verify chip stays clickable at new offset.
	if err := tt.Click("查看原文"); err != nil {
		t.Fatalf("click translation toggle: %v", err)
	}
	if !showSentEN.Peek() {
		t.Fatal("expected showSentEN to become true")
	}
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	settledBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "查看译文")
	if !ok || settledBtn.Checked || settledBtn.Bounds != hoverBtn.Bounds || expandedText(tt, "查看译文") {
		t.Fatalf("translation toggle moved after mouse-out: settled=%+v hover=%+v (ok=%t)", settledBtn.Bounds, hoverBtn.Bounds, ok)
	}
	clicked = speechbubble.InlineTag{}
	if err := tt.Click(literal); err != nil {
		t.Fatalf("click verbatim chip in sent English view: %v", err)
	}
	if clicked.Kind != speechbubble.TagVerbatim {
		t.Fatalf("clicked in EN view = %+v, want TagVerbatim", clicked)
	}
}

func TestIconTranslationToggleFollowsMessage(t *testing.T) {
	original := ui.NewSignal(true)
	h := testkit.New(t, func() {
		speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
			IconOnly:            true,
			ShowingOriginal:     original.Get,
			ShowOriginalLabel:   prop.Str("Read source"),
			ShowTranslatedLabel: prop.Str("Read translation"),
			OnToggle:            func() { original.Set(!original.Peek()) },
		})
	})
	tt := h.Tester
	tt.Frame()
	if b, ok := tt.AccessNamed("Read translation"); !ok || b.Role != ui.RoleToggleButton || b.Checked {
		t.Errorf("original message toggle = %+v, want unchecked", b)
	}
	if err := tt.Click("Read translation"); err != nil {
		t.Fatal(err)
	}
	if b, ok := tt.AccessNamed("Read source"); !ok || b.Role != ui.RoleToggleButton || !b.Checked {
		t.Errorf("translated message toggle = %+v, want checked", b)
	}
}

func TestTranslationToggleRejectsStalePress(t *testing.T) {
	for _, mode := range []string{"icon", "expanding"} {
		t.Run(mode, func(t *testing.T) {
			var btn, after ui.Element
			calls := 0
			source := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					btn = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{IconOnly: mode == "icon", ShowingOriginal: source.Get, OnToggle: func() { calls++ }})
					after = button.Button("After", button.Options{})
				})
			}, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			p := btn.Bounds().Center()
			h.Press(p, 0)
			after.Focus()
			h.Frame()
			h.Release(p)
			if calls != 0 {
				t.Errorf("focus loss fired %d callbacks", calls)
			}
			calls = 0
			btn.Focus()
			h.Frame()
			h.SetWindowHidden(true)
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if calls != 0 {
				t.Errorf("hidden window fired %d callbacks", calls)
			}
			h.SetWindowHidden(false)
			h.Frame()
			calls = 0
			h.Press(p, 0)
			h.SetWindowHidden(true)
			h.Frame()
			h.SetWindowHidden(false)
			h.Frame()
			h.Release(p)
			if calls != 0 {
				t.Errorf("restoring window revived %d callbacks", calls)
			}
			calls = 0
			btn.Focus()
			h.Frame()
			h.KeyPress(0, ui.KeySpace)
			source.Set(false)
			h.Frame()
			h.KeyRelease(0, ui.KeySpace)
			if calls != 0 {
				t.Errorf("message changed mid-press, got %d callbacks", calls)
			}
			calls = 0
			h.ClickAt(p)
			if calls != 1 {
				t.Fatalf("click fired %d callbacks", calls)
			}
			btn.Focus()
			h.Frame()
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeySpace)
			if calls != 3 || !btn.Focused() {
				t.Fatalf("after Enter and Space got %d callbacks, focused=%v", calls, btn.Focused())
			}
		})
	}
}

func TestIconTranslationToggleLiveHint(t *testing.T) {
	custom := ui.NewSignal("")
	reads := 0
	h := testkit.New(t, func() {
		speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{IconOnly: true, ShowOriginalLabel: func() string { reads++; return custom.Get() }})
	})
	check := func(label string) {
		t.Helper()
		node := h.MustAccessByRole(ui.RoleToggleButton, label)
		if node.Description != "" {
			t.Fatalf("duplicate description for %q: %q", label, node.Description)
		}
		h.MoveTo(node.Bounds.Center())
		h.Advance(time.Second)
		if tip, ok := h.AccessByRole(ui.RoleTooltip, label); !ok || tip.Offscreen {
			t.Fatalf("missing translation hint %q", label)
		}
	}
	for _, tc := range []struct{ locale, label string }{{"en", "Show original"}, {"zh-Hans", "查看原文"}} {
		h.SetLocale(tc.locale)
		h.Frame()
		check(tc.label)
	}
	reads = 0
	custom.Set("Source")
	h.Frame()
	check("Source")
	if reads > 2 {
		t.Fatalf("label and hint took %d reads", reads)
	}
}

func TestShortBubbleBodyStaysAnchoredWhileCopyOpens(t *testing.T) {
	for _, align := range []speechbubble.Alignment{speechbubble.End, speechbubble.Start, speechbubble.Center} {
		var copyAction ui.Element
		tt := testkit.New(t, func() {
			speechbubble.Bubble(speechbubble.Options{
				Alignment: align, Text: prop.Str("OK"), Metadata: prop.Str("12:24"),
				Actions: func() {
					copyAction = button.CopyButton("Copy", "OK", button.CopyButtonOptions{ExpandLabel: true})
				},
			})
		}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		body, rest := tt.MustFind("OK"), copyAction.Bounds()
		tt.MoveTo(rest.Center())
		tt.Frame()
		tt.Advance(time.Second)
		if copyAction.Bounds() != rest || !expandedText(tt.Tester, "Copy") {
			t.Fatal("copy did not expand in place")
		}
		if got := tt.MustFind("OK"); got != body {
			t.Errorf("alignment %v: body moved from %v to %v", align, body, got)
		}
	}
}

func expandedText(tt *ui.Tester, label string) bool {
	if _, ok := tt.AccessByRole(ui.RoleTooltip, label); ok {
		return false
	}
	n := 0
	for _, text := range tt.Texts() {
		if text == label {
			n++
		}
	}
	return n >= 2
}

func TestSelectedActionKeepsItsPlaceBesideTranslation(t *testing.T) {
	chosen := ui.NewSignal(false)
	var action, toggle ui.Element
	h := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{Text: prop.Str("A message"), Alignment: speechbubble.Start, Actions: func() {
			action = button.ExpandingIconButton("Pinned", icons.Copy(), button.Style{Selected: chosen.Get})
			toggle = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{})
		}})
	}, testkit.WithSize(520, 180), testkit.WithReduceMotion(true))
	h.Advance(time.Second)
	before, next := action.Bounds(), toggle.Bounds()
	chosen.Set(true)
	h.Advance(time.Second)
	if action.Bounds().W <= before.W || toggle.Bounds().X <= next.X {
		t.Fatalf("selected label did not reserve space: %v, %v", action.Bounds(), toggle.Bounds())
	}
}

func TestTranslationTooltipOnlyWhenNeitherSideFits(t *testing.T) {
	const label = "Display the original response in English"
	var b ui.Element
	h := testkit.New(t, func() {
		b = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{ShowOriginalLabel: prop.Str(label)})
	}, testkit.WithSize(148, 160))
	h.MoveTo(b.Bounds().Center())
	h.Advance(time.Second)
	if tip, ok := h.AccessByRole(ui.RoleTooltip, label); !ok || tip.Offscreen {
		t.Fatal("missing fallback for narrow window")
	}
	h.Resize(820, 160)
	h.Advance(time.Second)
	if !expandedText(h.Tester, label) {
		t.Fatal("label did not expand after widening window")
	}
}

func TestTranslationExpansionKeepsKeyboardOutline(t *testing.T) {
	var toggle ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			toggle = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{ShowOriginalLabel: prop.Str("Read source")})
		})
	}, testkit.WithSize(420, 180), testkit.WithReduceMotion(true))
	rest := toggle.Bounds()
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if !toggle.Focused() || toggle.Bounds() != rest || !expandedText(h.Tester, "Read source") {
		t.Fatal("keyboard focus did not expand the toggle in place")
	}
	img := h.Image()
	y := int(rest.Center().Y)
	left, right := img.RGBAAt(int(rest.X)-3, y), img.RGBAAt(int(rest.X+rest.W)+2, y)
	if left != right {
		t.Fatalf("caption covered the focus outline: left=%v right=%v", left, right)
	}
}

func TestTranslationFallsBackInsideNarrowColumn(t *testing.T) {
	for _, standalone := range []bool{false, true} {
		const label = "Display the original response in English"
		var toggle ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(148), s.Overflow(s.Clip)).Children(func() {
				action := func() {
					toggle = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{ShowOriginalLabel: prop.Str(label)})
				}
				if standalone {
					action()
				} else {
					speechbubble.Bubble(speechbubble.Options{Text: prop.Str("OK"), Alignment: speechbubble.End, Actions: action})
				}
			})
		}, testkit.WithSize(820, 180))
		h.MoveTo(toggle.Bounds().Center())
		h.Advance(time.Second)
		if tip, ok := h.AccessByRole(ui.RoleTooltip, label); !ok || tip.Offscreen {
			t.Errorf("missing fallback inside narrow column (standalone=%v)", standalone)
		}
	}
}

func TestTranslationRestoresHoverAfterTab(t *testing.T) {
	var copyAction, toggle, outside ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{Text: prop.Str("Message"), Alignment: speechbubble.Start, Actions: func() {
				copyAction = button.CopyButton("Copy message", "Message", button.CopyButtonOptions{ExpandLabel: true})
				toggle = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{})
			}})
			outside = button.Button("Outside", button.Options{})
		})
	}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MoveTo(copyAction.Bounds().Center())
	h.Advance(time.Second)
	if !expandedText(h.Tester, "Copy message") {
		t.Fatal("missing initial copy label")
	}
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if !toggle.Focused() || !expandedText(h.Tester, "Show original") {
		t.Fatal("keyboard did not reveal the adjacent action")
	}
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if !outside.Focused() || !expandedText(h.Tester, "Copy message") {
		t.Fatal("stationary pointer did not regain its label after Tab left the row")
	}
}

func TestTranslationClippedAnchor(t *testing.T) {
	var toggle ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(64, 12, 0)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(100)).Children(func() {
				toggle = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{})
				ui.Box().Style(s.Height(320), s.NoShrink(true))
			})
		})
	}, testkit.WithSize(600, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Wheel(toggle.Bounds().Center(), 0, 14, true, 0)
	h.Advance(time.Second)
	r := toggle.Bounds()
	if shown := toggle.Shown(); shown.H <= 0 || shown.H >= r.H {
		t.Fatalf("expected a partially clipped button: %v in %v", shown, r)
	}
	h.MoveTo(ui.Point{X: r.Center().X, Y: r.Y + r.H - 3})
	h.Advance(time.Second)
	if expandedText(h.Tester, "Show original") {
		t.Fatal("partially clipped toggle painted its caption above the scroll view")
	}
}

func TestTranslationUsesClipBeyondCompactGroup(t *testing.T) {
	var toggle ui.Element
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
			ui.Spacer()
			ui.Row().Style(s.Gap(4)).Children(func() {
				button.IconButton("Copy", icons.Copy(), button.Style{})
				toggle = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{})
			})
		})
	}, testkit.WithSize(600, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MoveTo(toggle.Bounds().Center())
	h.Advance(time.Second)
	if !expandedText(h.Tester, "Show original") {
		t.Fatal("a compact parent without clipping suppressed the translation label")
	}
}
