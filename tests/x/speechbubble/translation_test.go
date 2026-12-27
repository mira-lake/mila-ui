package speechbubble_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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

	// Verify TranslationToggle rests compact and expands horizontally on hover.
	restBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "查看原文")
	if !ok || !restBtn.Checked {
		t.Fatal("expected a checked toggle for the translated message")
	}
	tt.MoveTo(ui.Point{X: restBtn.Bounds.X + restBtn.Bounds.W/2, Y: restBtn.Bounds.Y + restBtn.Bounds.H/2})
	tt.Frame()
	hoverBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "查看原文")
	if !ok || hoverBtn.Bounds.W <= restBtn.Bounds.W {
		t.Fatalf("translation toggle did not expand on hover: rest=%+v hover=%+v (ok=%t)", restBtn.Bounds, hoverBtn.Bounds, ok)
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
	if !ok || settledBtn.Checked || settledBtn.Bounds.W >= hoverBtn.Bounds.W {
		t.Fatalf("translation toggle did not collapse after mouse-out: settled=%+v hover=%+v (ok=%t)", settledBtn.Bounds, hoverBtn.Bounds, ok)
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
