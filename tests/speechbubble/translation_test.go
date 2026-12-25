package speechbubble_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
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
	}, testkit.WithSize(720, 480))
	tt := h.Tester
	tt.SetLocale("zh-Hans")

	if err := tt.Click(literal); err != nil {
		t.Fatalf("click verbatim chip in native view: %v", err)
	}
	if clicked.Kind != speechbubble.TagVerbatim || clicked.ID != "verbatim-1" {
		t.Fatalf("clicked = %+v, want TagVerbatim verbatim-1", clicked)
	}

	// Toggle in place to sent English view and verify chip stays clickable at new offset.
	if err := tt.Click("查看原文"); err != nil {
		t.Fatalf("click translation toggle: %v", err)
	}
	if !showSentEN.Peek() {
		t.Fatal("expected showSentEN to become true")
	}
	clicked = speechbubble.InlineTag{}
	if err := tt.Click(literal); err != nil {
		t.Fatalf("click verbatim chip in sent English view: %v", err)
	}
	if clicked.Kind != speechbubble.TagVerbatim {
		t.Fatalf("clicked in EN view = %+v, want TagVerbatim", clicked)
	}
}
