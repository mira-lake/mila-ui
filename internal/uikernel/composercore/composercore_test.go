package composercore

import (
	"testing"
	"unicode/utf8"
)

func TestParseTriggerFourSymbolsAndBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		caret    int
		wantOK   bool
		wantKind TriggerKind
		wantQ    string
		wantCat  string
		wantVar  string
	}{
		{
			name:     "bare mention at start",
			text:     "@",
			caret:    1,
			wantOK:   true,
			wantKind: TriggerMention,
		},
		{
			name:     "mention after CJK punctuation",
			text:     "请看，@ui/tool",
			caret:    utf8.RuneCountInString("请看，@ui/tool"),
			wantOK:   true,
			wantKind: TriggerMention,
			wantQ:    "ui/tool",
		},
		{
			name:   "email does not trigger mention",
			text:   "send to foo@bar.com",
			caret:  utf8.RuneCountInString("send to foo@bar.com"),
			wantOK: false,
		},
		{
			name:     "bare entity trigger",
			text:     "用 #",
			caret:    utf8.RuneCountInString("用 #"),
			wantOK:   true,
			wantKind: TriggerEntity,
		},
		{
			name:   "markdown heading single hash space does not trigger",
			text:   "# Heading",
			caret:  utf8.RuneCountInString("# Heading"),
			wantOK: false,
		},
		{
			name:   "markdown heading immediate space does not trigger",
			text:   "# ",
			caret:  2,
			wantOK: false,
		},
		{
			name:   "markdown double hash does not trigger",
			text:   "##",
			caret:  2,
			wantOK: false,
		},
		{
			name:   "url anchor does not trigger entity",
			text:   "https://example.com#section",
			caret:  utf8.RuneCountInString("https://example.com#section"),
			wantOK: false,
		},
		{
			name:     "entity category shorthand m:",
			text:     "#m:codex",
			caret:    utf8.RuneCountInString("#m:codex"),
			wantOK:   true,
			wantKind: TriggerEntity,
			wantCat:  "model",
			wantQ:    "codex",
		},
		{
			name:     "entity inline variant codex:xhigh",
			text:     "让 #codex:xhigh 来审",
			caret:    utf8.RuneCountInString("让 #codex:xhigh"),
			wantOK:   true,
			wantKind: TriggerEntity,
			wantQ:    "codex",
			wantVar:  "xhigh",
		},
		{
			name:     "entity category plus inline variant",
			text:     "#m:codex:xhigh",
			caret:    utf8.RuneCountInString("#m:codex:xhigh"),
			wantOK:   true,
			wantKind: TriggerEntity,
			wantCat:  "model",
			wantQ:    "codex",
			wantVar:  "xhigh",
		},
		{
			name:     "skill trigger after space",
			text:     "apply $go-eng",
			caret:    utf8.RuneCountInString("apply $go-eng"),
			wantOK:   true,
			wantKind: TriggerSkill,
			wantQ:    "go-eng",
		},
		{
			name:     "slash command at draft start",
			text:     "/comp",
			caret:    5,
			wantOK:   true,
			wantKind: TriggerCommand,
			wantQ:    "comp",
		},
		{
			name:   "slash mid-sentence does not trigger command",
			text:   "check a/b",
			caret:  9,
			wantOK: false,
		},
		{
			name:   "slash on second line does not trigger command",
			text:   "line1\n/comp",
			caret:  utf8.RuneCountInString("line1\n/comp"),
			wantOK: false,
		},
		{
			name:   "double slash does not trigger command",
			text:   "//comment",
			caret:  9,
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ParseTrigger(tc.text, tc.caret)
			if ok != tc.wantOK {
				t.Fatalf("ParseTrigger(%q, %d) ok=%v, want %v (got=%+v)", tc.text, tc.caret, ok, tc.wantOK, got)
			}
			if !ok {
				return
			}
			if got.Kind != tc.wantKind || got.Query != tc.wantQ || got.CategoryFilter != tc.wantCat || got.VariantHint != tc.wantVar {
				t.Fatalf("ParseTrigger(%q, %d) = %+v, want kind=%q q=%q cat=%q var=%q",
					tc.text, tc.caret, got, tc.wantKind, tc.wantQ, tc.wantCat, tc.wantVar)
			}
		})
	}
}

func TestFilterCandidatesAndVariantResolution(t *testing.T) {
	cands := []Candidate{
		{
			ID:             "model-gpt54",
			Trigger:        TriggerEntity,
			Category:       "model",
			Label:          "gpt-5.4",
			ShortToken:     "gpt-5.4",
			Subtitle:       "codex-pro",
			Variants:       []string{"medium", "high", "xhigh"},
			DefaultVariant: "high",
			RecentRank:     20,
			Meta:           map[string]string{"provider": "codex", "account": "codex-pro", "model": "gpt-5.4"},
		},
		{
			ID:             "model-opus",
			Trigger:        TriggerEntity,
			Category:       "model",
			Label:          "opus-4.6",
			ShortToken:     "opus-4.6",
			Subtitle:       "claude-max",
			Variants:       []string{"medium", "high"},
			DefaultVariant: "high",
			Pinned:         true,
			RecentRank:     10,
		},
		{
			ID:         "session-router",
			Trigger:    TriggerEntity,
			Category:   "session",
			Label:      "修复路由器重试逻辑",
			ShortToken: "修复路由器重试逻辑",
			Subtitle:   "gateway · 2h",
			RecentRank: 15,
			Meta:       map[string]string{"session_id": "sess-99"},
		},
	}

	// Empty query sorts Pinned first, then RecentRank.
	empty := FilterCandidates(cands, "", MatchOptions{Trigger: TriggerEntity})
	if len(empty) != 3 || empty[0].Candidate.ID != "model-opus" || empty[1].Candidate.ID != "model-gpt54" {
		t.Fatalf("empty query order = %+v", empty)
	}

	// Inline variant hint resolves xhigh and prefers matching model.
	byHint := FilterCandidates(cands, "codex", MatchOptions{
		Trigger:     TriggerEntity,
		VariantHint: "xh",
	})
	if len(byHint) != 1 || byHint[0].Candidate.ID != "model-gpt54" || byHint[0].SelectedVariant != "xhigh" {
		t.Fatalf("variant hint match = %+v", byHint)
	}

	// Last-used variant overrides default when no hint is given.
	byLast := FilterCandidates(cands, "gpt", MatchOptions{
		Trigger:      TriggerEntity,
		LastVariants: map[string]string{"model-gpt54": "medium"},
	})
	if len(byLast) != 1 || byLast[0].SelectedVariant != "medium" {
		t.Fatalf("last variant match = %+v", byLast)
	}

	// Category filter narrows to sessions only.
	sessions := FilterCandidates(cands, "", MatchOptions{Trigger: TriggerEntity, CategoryFilter: "session"})
	if len(sessions) != 1 || sessions[0].Candidate.ID != "session-router" {
		t.Fatalf("category filter = %+v", sessions)
	}
}

func TestApplyCompletionReconcileAndHighlights(t *testing.T) {
	modelCand := Candidate{
		ID:         "model-gpt54",
		Trigger:    TriggerEntity,
		Category:   "model",
		Label:      "gpt-5.4",
		ShortToken: "gpt-5.4",
		Subtitle:   "codex-pro",
		Variants:   []string{"medium", "high", "xhigh"},
		Meta:       map[string]string{"provider": "codex", "account": "codex-pro", "model": "gpt-5.4"},
	}

	draft := "请用 #cod 审查"
	trig, ok := ParseTrigger(draft, utf8.RuneCountInString("请用 #cod"))
	if !ok {
		t.Fatal("expected active # trigger")
	}

	next, caret, ref := ApplyCompletion(draft, trig, modelCand, "xhigh")
	wantText := "请用 #gpt-5.4(xhigh) 审查"
	if next != wantText {
		t.Fatalf("ApplyCompletion text = %q, want %q", next, wantText)
	}
	if caret != utf8.RuneCountInString("请用 #gpt-5.4(xhigh) ") {
		t.Fatalf("ApplyCompletion caret = %d, want %d", caret, utf8.RuneCountInString("请用 #gpt-5.4(xhigh) "))
	}
	if ref.Token != "#gpt-5.4(xhigh)" || ref.Variant != "xhigh" || ref.Meta["account"] != "codex-pro" {
		t.Fatalf("unexpected TrackedRef = %+v", ref)
	}

	// Prepend text and verify ReconcileRefs shifts byte & rune offsets accurately.
	edited := "优先：" + next + " 并参考 @ui/composer/state.go"
	refs := ReconcileRefs(edited, []TrackedRef{ref})
	if len(refs) != 1 {
		t.Fatalf("ReconcileRefs len = %d, want 1", len(refs))
	}
	if edited[refs[0].ByteStart:refs[0].ByteEnd] != "#gpt-5.4(xhigh)" {
		t.Fatalf("reconciled slice = %q", edited[refs[0].ByteStart:refs[0].ByteEnd])
	}
	if refs[0].RuneStart != utf8.RuneCountInString("优先：请用 ") {
		t.Fatalf("reconciled RuneStart = %d, want %d", refs[0].RuneStart, utf8.RuneCountInString("优先：请用 "))
	}

	// ComputeHighlights covers both tracked entity ref and manually typed @path.
	spans := ComputeHighlights(edited, refs, []string{"compact", "plan"})
	if len(spans) != 2 {
		t.Fatalf("ComputeHighlights len = %d, want 2 (%+v)", len(spans), spans)
	}
	if spans[0].Kind != TriggerEntity || spans[0].RefIndex != 0 || spans[1].Kind != TriggerMention || spans[1].RefIndex != -1 {
		t.Fatalf("unexpected spans = %+v", spans)
	}

	// Editing inside the token drops the stale ref cleanly.
	broken := "优先：请用 #gpt-5.4(xhig) 审查"
	if remaining := ReconcileRefs(broken, refs); len(remaining) != 0 {
		t.Fatalf("broken token should drop ref, got %+v", remaining)
	}
}

func TestSlashReplaceTriggerAndLeadingCommand(t *testing.T) {
	mentionCmd := Candidate{
		ID:             "cmd-mention",
		Trigger:        TriggerCommand,
		Category:       "command",
		Label:          "/mention",
		ShortToken:     "mention",
		ReplaceTrigger: '@',
	}
	trig, ok := ParseTrigger("/men", 4)
	if !ok {
		t.Fatal("expected / trigger")
	}
	next, caret, ref := ApplyCompletion("/men", trig, mentionCmd, "")
	if next != "@" || caret != 1 || ref.ID != "" {
		t.Fatalf("replace trigger = (%q, %d, %+v), want (@, 1, empty)", next, caret, ref)
	}

	cmd, ok := DetectLeadingCommand("/compact 保留关键架构决定")
	if !ok || cmd.Command != "compact" || cmd.Args != "保留关键架构决定" || !cmd.HasSpaceAfterCommand {
		t.Fatalf("DetectLeadingCommand = (%+v, %v)", cmd, ok)
	}
}
