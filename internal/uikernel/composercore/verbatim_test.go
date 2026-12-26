package composercore

import (
	"strings"
	"testing"
)

func TestScanAndExtractVerbatimSpans(t *testing.T) {
	t.Run("mixed CJK and ASCII blocks", func(t *testing.T) {
		raw := "把按钮改成 [[确认删除]]，并在 [[Cancel]] 前加提示"
		spans := ScanVerbatimSpans(raw)
		if len(spans) != 2 {
			t.Fatalf("ScanVerbatimSpans len = %d, want 2 (%+v)", len(spans), spans)
		}
		if spans[0].Content != "确认删除" || spans[1].Content != "Cancel" {
			t.Fatalf("unexpected contents: %+v", spans)
		}

		plain, extracted := ExtractVerbatimSpans(raw)
		wantPlain := "把按钮改成 确认删除，并在 Cancel 前加提示"
		if plain != wantPlain {
			t.Fatalf("plain = %q, want %q", plain, wantPlain)
		}
		if len(extracted) != 2 {
			t.Fatalf("extracted len = %d, want 2", len(extracted))
		}
		for i, sp := range extracted {
			if got := plain[sp.PlainByteStart:sp.PlainByteEnd]; got != sp.Content {
				t.Fatalf("span[%d] slice = %q, want %q", i, got, sp.Content)
			}
		}
	})

	t.Run("fullwidth Chinese brackets and empty pair", func(t *testing.T) {
		raw := "保留 【【提交审核】】 和 [[]]"
		spans := ScanVerbatimSpans(raw)
		if len(spans) != 2 {
			t.Fatalf("ScanVerbatimSpans len = %d, want 2", len(spans))
		}
		if spans[0].Content != "提交审核" || spans[1].Content != "" {
			t.Fatalf("unexpected spans: %+v", spans)
		}

		plain, extracted := ExtractVerbatimSpans(raw)
		if plain != "保留 提交审核 和 " {
			t.Fatalf("plain = %q", plain)
		}
		if len(extracted) != 1 || plain[extracted[0].PlainByteStart:extracted[0].PlainByteEnd] != "提交审核" {
			t.Fatalf("extracted = %+v", extracted)
		}
	})

	t.Run("newline terminates unclosed block", func(t *testing.T) {
		raw := "first [[unclosed\nsecond]] line"
		if spans := ScanVerbatimSpans(raw); len(spans) != 0 {
			t.Fatalf("expected 0 spans across newline, got %+v", spans)
		}
	})
}

func TestApplyVerbatimAutoPair(t *testing.T) {
	cases := []struct {
		name      string
		prev      string
		next      string
		wantText  string
		wantCaret int
		wantPair  bool
	}{
		{
			name:      "ascii second bracket pairs",
			prev:      "把标题改成 [",
			next:      "把标题改成 [[",
			wantText:  "把标题改成 [[]]",
			wantCaret: 8,
			wantPair:  true,
		},
		{
			name:      "chinese IME second bracket normalizes and pairs",
			prev:      "改成 【",
			next:      "改成 【【",
			wantText:  "改成 [[]]",
			wantCaret: 5,
			wantPair:  true,
		},
		{
			name:      "chinese IME two-rune commit pairs",
			prev:      "改成 ",
			next:      "改成 【【",
			wantText:  "改成 [[]]",
			wantCaret: 5,
			wantPair:  true,
		},
		{
			name:      "batched phrase ending in double bracket pairs",
			prev:      "",
			next:      "改成[[",
			wantText:  "改成[[]]",
			wantCaret: 4,
			wantPair:  true,
		},
		{
			name:      "insertion in middle of sentence preserves tail",
			prev:      "把 [ 改掉",
			next:      "把 [[ 改掉",
			wantText:  "把 [[]] 改掉",
			wantCaret: 4,
			wantPair:  true,
		},
		{
			name:      "triple bracket does not re-pair",
			prev:      "[[",
			next:      "[[[",
			wantText:  "[[[",
			wantCaret: -1,
			wantPair:  false,
		},
		{
			name:      "deletion never pairs",
			prev:      "[[abc]]",
			next:      "[[ab]]",
			wantText:  "[[ab]]",
			wantCaret: -1,
			wantPair:  false,
		},
		{
			name:      "does not nest inside existing block",
			prev:      "[[a[b]]",
			next:      "[[a[[b]]",
			wantText:  "[[a[[b]]",
			wantCaret: -1,
			wantPair:  false,
		},
		{
			name:      "does not double close when already followed by closing brackets",
			prev:      "[]]",
			next:      "[[]]",
			wantText:  "[[]]",
			wantCaret: -1,
			wantPair:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, caret, paired := ApplyVerbatimAutoPair(tc.prev, tc.next)
			if paired != tc.wantPair || got != tc.wantText || caret != tc.wantCaret {
				t.Fatalf("ApplyVerbatimAutoPair(%q, %q) = (%q, %d, %v), want (%q, %d, %v)",
					tc.prev, tc.next, got, caret, paired, tc.wantText, tc.wantCaret, tc.wantPair)
			}
		})
	}
}

func TestComputeHighlightsWithVerbatim(t *testing.T) {
	text := "keep [[$verify]] and run $verify"
	without := ComputeHighlights(text, nil, nil)
	for _, sp := range without {
		if sp.Kind == TriggerVerbatim {
			t.Fatalf("unexpected verbatim span when disabled: %+v", sp)
		}
	}
	with := ComputeHighlightsWithOptions(text, nil, nil, true)
	if len(with) != 2 {
		t.Fatalf("expected 2 spans (verbatim + outer skill), got %+v", with)
	}
	if with[0].Kind != TriggerVerbatim || text[with[0].ByteStart:with[0].ByteEnd] != "[[$verify]]" {
		t.Fatalf("span[0] = %+v, want verbatim [[$verify]]", with[0])
	}
	if with[1].Kind != TriggerSkill || text[with[1].ByteStart:with[1].ByteEnd] != "$verify" {
		t.Fatalf("span[1] = %+v, want skill $verify", with[1])
	}
}

func TestProjectInlinePillsPadsVerbatimLikeTags(t *testing.T) {
	canon := "改成[[确认删除]]，12312[[1231]]"
	spans := ComputeHighlightsWithOptions(canon, nil, nil, true)
	proj := ProjectInlinePills(canon, spans)

	wantDisplay := "改成 \u00A0[[确认删除]]\u00A0 ，12312 \u00A0[[1231]]\u00A0"
	if !proj.HasPads || proj.Display != wantDisplay {
		t.Fatalf("Display = %q, want %q", proj.Display, wantDisplay)
	}
	if len(proj.Spans) != 2 || !proj.Spans[0].Padded || !proj.Spans[1].Padded {
		t.Fatalf("expected both verbatim spans padded, got %+v", proj.Spans)
	}
	if got := proj.SliceCanonical(0, len([]rune(proj.Display))); got != canon {
		t.Fatalf("SliceCanonical = %q, want %q", got, canon)
	}
	// Exact canonical selection of a verbatim block maps to the full padded pill.
	lo, hi := proj.CanonSelectionToDisplay(proj.Spans[0].RuneStart, proj.Spans[0].RuneEnd, nil)
	if lo != proj.Spans[0].PillDisplayRuneStart || hi != proj.Spans[0].PillDisplayRuneEnd {
		t.Fatalf("CanonSelectionToDisplay = (%d, %d), want (%d, %d)",
			lo, hi, proj.Spans[0].PillDisplayRuneStart, proj.Spans[0].PillDisplayRuneEnd)
	}
}

func TestAutoPairRepeatedOpeningUsesLongestPrefix(t *testing.T) {
	if got, caret, ok := ApplyVerbatimAutoPair("[abc]", "[[abc]"); !ok || got != "[[]]abc]" || caret != 2 {
		t.Errorf("pair = %q at %d", got, caret)
	}
}

func TestVerbatimHighlightsRespectEarlierClaims(t *testing.T) {
	text := "/run [[]] [[@x]]【【】】"
	i := strings.Index(text, "@x")
	refs := []TrackedRef{{Trigger: TriggerMention, Token: "@x", ByteStart: i, ByteEnd: i + 2}}
	spans := ComputeHighlightsWithOptions(text, refs, func(name string) bool { return name == "run" }, true)
	want := []TriggerKind{TriggerCommand, TriggerVerbatim, TriggerMention, TriggerVerbatim}
	if len(spans) != len(want) {
		t.Fatalf("highlights = %+v", spans)
	}
	for i, kind := range want {
		if spans[i].Kind != kind {
			t.Errorf("span %d = %+v", i, spans[i])
		}
	}
}
