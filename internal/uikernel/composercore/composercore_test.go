package composercore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func BenchmarkComputeHighlights(b *testing.B) {
	for _, n := range []int{128, 512, 2048} {
		draft := strings.Repeat("@界 ", n)
		refs := make([]TrackedRef, n)
		for i := range refs {
			start := i * len("@界 ")
			refs[i] = TrackedRef{Trigger: TriggerMention, Token: "@界", ByteStart: start, ByteEnd: start + len("@界")}
		}
		for _, tc := range []struct {
			name string
			refs []TrackedRef
		}{{"Manual", nil}, {"Tracked", refs}} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, n), func(b *testing.B) {
				for b.Loop() {
					ComputeHighlights(draft, tc.refs, nil)
				}
			})
		}
	}
}

func TestCategoryPrefixesAreScopedToTrigger(t *testing.T) {
	tests := []struct {
		text, category, query string
		kind                  TriggerKind
	}{
		{"@f:view", "file", "view", TriggerMention},
		{"@d:comp", "folder", "comp", TriggerMention},
		{"@main.go:42", "", "main.go:42", TriggerMention},
		{"@ui/view.go:10", "", "ui/view.go:10", TriggerMention},
		{"@f:main.go:42", "file", "main.go:42", TriggerMention},
		{"@m:", "", "m:", TriggerMention},
		{"#m:gpt", "model", "gpt", TriggerEntity},
		{"#s:queue", "session", "queue", TriggerEntity},
		{"#f:", "", "f", TriggerEntity},
		{"$f:view", "", "f:view", TriggerSkill},
		{"/d:comp", "", "d:comp", TriggerCommand},
	}
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			got, ok := (*Parser)(nil).ParseTriggerWithRefs(test.text, len(test.text), nil)
			if !ok || got.Kind != test.kind || got.CategoryFilter != test.category || got.Query != test.query || got.VariantHint != "" {
				t.Fatalf("parseTrigger(%q) = %+v, %t", test.text, got, ok)
			}
		})
	}
}

func TestCustomMentionCategoryPrefixes(t *testing.T) {
	p := NewParser(ParserConfig{
		CategoryPrefixes:        map[string]string{"r": "run"},
		MentionCategoryPrefixes: map[string]string{" R ": " repository "},
	})
	for text, want := range map[string]string{"@R:app": "repository", "#r:app": "run", "@f:app": ""} {
		got, ok := p.ParseTriggerWithRefs(text, len(text), nil)
		if !ok || got.CategoryFilter != want {
			t.Errorf("parseTrigger(%q) = %+v, %t; want category %q", text, got, ok, want)
		}
	}
}

func TestMentionPathTriggers(t *testing.T) {
	for _, path := range []string{"docs/", "../mila-ui/docs/", "~/notes/", "ui/pkg_src/", "docs/res"} {
		t.Run(path, func(t *testing.T) {
			const prefix = "请看 @"
			typed := prefix + path
			text := typed + " next"
			trig, ok := (*Parser)(nil).ParseTriggerWithRefs(text, utf8.RuneCountInString(typed), nil)
			if !ok || trig.Kind != TriggerMention || trig.RawQuery != path || trig.Query != path ||
				trig.CategoryFilter != "" || trig.ByteStart != len(prefix)-1 ||
				trig.ByteEnd != len(typed) || trig.ReplaceByteEnd != len(typed) || !ValidateTrigger(text, trig) {
				t.Fatalf("parseTrigger(%q) = %+v, %t", text, trig, ok)
			}
		})
	}
}

func TestMentionPathReplacementAcrossUnwrittenQuerySuffix(t *testing.T) {
	const text = "@../mila-ui/docs/guide.md, rest"
	for _, prefix := range []string{"@", "@../", "@../mila-ui/docs/"} {
		trig, ok := (*Parser)(nil).ParseTriggerWithRefs(text, len(prefix), nil)
		if !ok || trig.Kind != TriggerMention || trig.Query != prefix[1:] ||
			trig.ReplaceByteEnd != len("@../mila-ui/docs/guide.md") || !ValidateTrigger(text, trig) {
			t.Errorf("ParseTrigger at %q = %+v, %t", prefix, trig, ok)
		}
	}
}

func TestMentionReplacementCrossesOnlyAPrefixColonWithABody(t *testing.T) {
	p := NewParser(ParserConfig{MentionCategoryPrefixes: map[string]string{"f": "file", "目录": "folder"}})
	for _, tc := range []struct{ token, suffix string }{
		{"@C:\\work", " next"}, {"@f:main.go", ":42"}, {"@目录:子", "，正文"},
		{"@f:C:\\work", ":42"},
		{"@f", ": next"}, {"@f", ":."}, {"@f", ":「后」"}, {"@main.go", ":42"},
	} {
		head := "see " + tc.token
		draft := head + tc.suffix
		end := utf8.RuneCountInString(head)
		for caret := len("see @"); caret <= end; caret++ {
			trig, ok := p.ParseTriggerWithRefs(draft, caret, nil)
			if !ok || !ValidateTrigger(draft, trig) || trig.ReplaceByteEnd != len(head) || trig.ReplaceRuneEnd != end {
				t.Errorf("parse %q at %d = %+v, %t; want replacement through %q", draft, caret, trig, ok, head)
			}
		}
	}
}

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
			name: "directory shorthand", text: "@d:work", caret: len("@d:work"),
			wantOK: true, wantKind: TriggerMention, wantQ: "work", wantCat: "folder",
		},
		{
			name: "drive before directory shorthand", text: "@d:\\work", caret: len("@d:\\work"),
			wantOK: true, wantKind: TriggerMention, wantQ: "d:\\work",
		},
		{
			name: "drive before file shorthand", text: "@f:/work", caret: len("@f:/work"),
			wantOK: true, wantKind: TriggerMention, wantQ: "f:/work",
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
			got, ok := (*Parser)(nil).ParseTriggerWithRefs(tc.text, tc.caret, nil)
			if ok != tc.wantOK {
				t.Fatalf("parseTrigger(%q, %d) ok=%v, want %v (got=%+v)", tc.text, tc.caret, ok, tc.wantOK, got)
			}
			if !ok {
				return
			}
			if got.Kind != tc.wantKind || got.Query != tc.wantQ || got.CategoryFilter != tc.wantCat || got.VariantHint != tc.wantVar {
				t.Fatalf("parseTrigger(%q, %d) = %+v, want kind=%q q=%q cat=%q var=%q",
					tc.text, tc.caret, got, tc.wantKind, tc.wantQ, tc.wantCat, tc.wantVar)
			}
		})
	}
}

func TestRankCandidatesAndVariantResolution(t *testing.T) {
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
	empty := rankCandidates(cands, "", MatchOptions{Trigger: TriggerEntity})
	if len(empty) != 3 || empty[0].Key.ID != "model-opus" || empty[1].Key.ID != "model-gpt54" {
		t.Fatalf("empty query order = %+v", empty)
	}

	// Inline variant hint resolves xhigh and prefers matching model.
	byHint := rankCandidates(cands, "codex", MatchOptions{
		Trigger:     TriggerEntity,
		VariantHint: "xh",
	})
	if len(byHint) != 1 || byHint[0].Key.ID != "model-gpt54" || byHint[0].SelectedVariant != "xhigh" {
		t.Fatalf("variant hint match = %+v", byHint)
	}

	// Last-used variant overrides default when no hint is given.
	byLast := rankCandidates(cands, "gpt", MatchOptions{
		Trigger:      TriggerEntity,
		LastVariants: map[ItemKey]string{{ID: "model-gpt54", Occurrence: 1}: "medium"},
	})
	if len(byLast) != 1 || byLast[0].SelectedVariant != "medium" {
		t.Fatalf("last variant match = %+v", byLast)
	}

	// Category filter narrows to sessions only.
	sessions := rankCandidates(cands, "", MatchOptions{Trigger: TriggerEntity, CategoryFilter: "session"})
	if len(sessions) != 1 || sessions[0].Key.ID != "session-router" {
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
	trig, ok := (*Parser)(nil).ParseTriggerWithRefs(draft, utf8.RuneCountInString("请用 #cod"), nil)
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
	spans := ComputeHighlights(edited, refs, nil)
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

func TestComputeHighlightsLooksUpOnlyUnclaimedLeadingCommand(t *testing.T) {
	const text = "\t/編輯 @文件 $流程"
	command := HighlightSpan{RuneStart: 1, RuneEnd: 4, ByteStart: 1, ByteEnd: 8, Kind: TriggerCommand, Category: "command", RefIndex: -1}
	mention := HighlightSpan{RuneStart: 5, RuneEnd: 8, ByteStart: 9, ByteEnd: 16, Kind: TriggerMention, Category: "file", RefIndex: -1}
	skill := HighlightSpan{RuneStart: 9, RuneEnd: 12, ByteStart: 17, ByteEnd: 24, Kind: TriggerSkill, Category: "skill", RefIndex: -1}

	for _, known := range []bool{true, false} {
		var queries []string
		got := ComputeHighlights(text, nil, func(name string) bool {
			queries = append(queries, name)
			return known
		})
		want := []HighlightSpan{command, mention, skill}
		if !known {
			want = want[1:]
		}
		if !slices.Equal(queries, []string{"編輯"}) || !slices.Equal(got, want) {
			t.Fatalf("known=%t: queries %v, spans %+v, want %+v", known, queries, got, want)
		}
	}

	unexpectedLookup := func(name string) bool {
		t.Fatalf("unexpected lookup for %q", name)
		return false
	}
	for _, prose := range []string{"", "   ", "/", "//編輯", "請 /編輯", "\n/編輯", "use @文件 and $流程"} {
		ComputeHighlights(prose, nil, unexpectedLookup)
	}
	ref := TrackedRef{Token: "/編輯", ByteStart: 1, ByteEnd: 8, Trigger: TriggerCommand, Category: "selected"}
	got := ComputeHighlights(text, []TrackedRef{ref}, unexpectedLookup)
	command.Category, command.RefIndex = ref.Category, 0
	if want := []HighlightSpan{command, mention, skill}; !slices.Equal(got, want) {
		t.Fatalf("tracked command spans %+v, want %+v", got, want)
	}
}

func TestHighlightsPreserveInputPriorityAndRuneOffsets(t *testing.T) {
	const text = "界 @ab @ab $技"
	refs := []TrackedRef{
		{Token: "b", ByteStart: 10, ByteEnd: 11, Trigger: TriggerAttachment},
		{Token: "@ab", ByteStart: 8, ByteEnd: 11, Trigger: TriggerMention},
		{Token: text[1:2], ByteStart: 1, ByteEnd: 2, Trigger: TriggerAttachment},
	}
	want := []HighlightSpan{
		{RuneStart: 2, RuneEnd: 5, ByteStart: 4, ByteEnd: 7, Kind: TriggerMention, Category: "file", RefIndex: -1},
		{RuneStart: 8, RuneEnd: 9, ByteStart: 10, ByteEnd: 11, Kind: TriggerAttachment, RefIndex: 0},
		{RuneStart: 10, RuneEnd: 12, ByteStart: 12, ByteEnd: 16, Kind: TriggerSkill, Category: "skill", RefIndex: -1},
	}
	if got := ComputeHighlights(text, refs, nil); !slices.Equal(got, want) {
		t.Fatalf("highlights = %+v, want %+v", got, want)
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
	trig, ok := (*Parser)(nil).ParseTriggerWithRefs("/men", 4, nil)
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

func TestEntityMultiWordQueriesAndProseGuards(t *testing.T) {
	// Multi-word entity queries (#5) work for bare queries and prefixed/variant queries.
	trig, ok := (*Parser)(nil).ParseTriggerWithRefs("#gpt codex", utf8.RuneCountInString("#gpt codex"), nil)
	if !ok || trig.Kind != TriggerEntity || trig.Query != "gpt codex" || trig.CategoryFilter != "" || trig.VariantHint != "" {
		t.Fatalf("#gpt codex = (%+v, %v)", trig, ok)
	}
	trig, ok = (*Parser)(nil).ParseTriggerWithRefs("#m:gpt codex:xh", utf8.RuneCountInString("#m:gpt codex:xh"), nil)
	if !ok || trig.Kind != TriggerEntity || trig.CategoryFilter != "model" || trig.Query != "gpt codex" || trig.VariantHint != "xh" {
		t.Fatalf("#m:gpt codex:xh = (%+v, %v)", trig, ok)
	}

	// Markdown headings, double hash, and inline URL anchors remain rejected.
	for _, s := range []string{"# Heading", "## Heading", "https://example.com#anchor", "#gpt  two spaces", "#gpt\ttab"} {
		if got, ok := (*Parser)(nil).ParseTriggerWithRefs(s, utf8.RuneCountInString(s), nil); ok {
			t.Fatalf("expected no trigger for %q, got %+v", s, got)
		}
	}

	// Completed token with variant followed by prose does not reopen even without refs.
	proseVariant := "#gpt-5.4(xhigh) review this file"
	if got, ok := (*Parser)(nil).ParseTriggerWithRefs(proseVariant, utf8.RuneCountInString(proseVariant), nil); ok {
		t.Fatalf("expected no trigger for prose after variant token, got %+v", got)
	}

	// Committed variantless tracked ref followed by prose does not reopen with ParseTriggerWithRefs.
	proseRef := "#session review this file"
	refs := []TrackedRef{{
		ID:        "sess-1",
		Trigger:   TriggerEntity,
		Token:     "#session",
		ByteStart: 0,
		ByteEnd:   len("#session"),
		RuneStart: 0,
		RuneEnd:   utf8.RuneCountInString("#session"),
	}}
	if got, ok := (*Parser)(nil).ParseTriggerWithRefs(proseRef, utf8.RuneCountInString(proseRef), refs); ok {
		t.Fatalf("expected ParseTriggerWithRefs to ignore committed ref, got %+v", got)
	}

	// Leading slash command with space argument does not reactivate / trigger.
	if got, ok := (*Parser)(nil).ParseTriggerWithRefs("/compact focus", utf8.RuneCountInString("/compact focus"), nil); ok {
		t.Fatalf("expected no trigger for /compact focus, got %+v", got)
	}
}

func TestExplicitVariantRejectionAndResolveVariantMatch(t *testing.T) {
	cands := []Candidate{
		{
			ID:             "model-claude",
			Trigger:        TriggerEntity,
			Category:       "model",
			Label:          "claude-opus-4.6",
			ShortToken:     "claude-opus-4.6",
			Variants:       []string{"medium", "high"},
			DefaultVariant: "high",
		},
		{
			ID:         "sess-router",
			Trigger:    TriggerEntity,
			Category:   "session",
			Label:      "router-retry",
			ShortToken: "router-retry",
		},
	}

	// Explicit unsupported variant with non-empty query must return 0 matches (#4).
	trig, ok := (*Parser)(nil).ParseTriggerWithRefs("#claude:xhigh", len("#claude:xhigh"), nil)
	if !ok {
		t.Fatal("expected trigger for #claude:xhigh")
	}
	if res := rankCandidates(cands, trig.Query, MatchOptions{
		Trigger:        trig.Kind,
		CategoryFilter: trig.CategoryFilter,
		VariantHint:    trig.VariantHint,
	}); len(res) != 0 {
		t.Fatalf("#claude:xhigh should return 0 results, got %+v", res)
	}

	// Explicit unsupported variant with empty query must also filter out non-matching items.
	trigEmpty, ok := (*Parser)(nil).ParseTriggerWithRefs("#:xhigh", len("#:xhigh"), nil)
	if !ok {
		t.Fatal("expected trigger for #:xhigh")
	}
	if res := rankCandidates(cands, trigEmpty.Query, MatchOptions{
		Trigger:        trigEmpty.Kind,
		CategoryFilter: trigEmpty.CategoryFilter,
		VariantHint:    trigEmpty.VariantHint,
	}); len(res) != 0 {
		t.Fatalf("#:xhigh should return 0 results, got %+v", res)
	}

	// Variantless candidate with explicit variant hint must reject.
	if v, ok := ResolveVariantMatch(cands[1], "xhigh", ""); ok || v != "" {
		t.Fatalf("ResolveVariantMatch on variantless candidate = (%q, %v), want (\"\", false)", v, ok)
	}
	// Supported variant hint resolves to matching variant.
	if v, ok := ResolveVariantMatch(cands[0], "me", ""); !ok || v != "medium" {
		t.Fatalf("ResolveVariantMatch(claude, me) = (%q, %v), want (\"medium\", true)", v, ok)
	}
}

func TestMidTokenCompletionReplacesTrailingSuffix(t *testing.T) {
	// @tool|zz -> @ui/composer/toolbar.go (no trailing "zz" left behind) (#6).
	text := "check @toolzz next"
	caret := utf8.RuneCountInString("check @tool")
	trig, ok := (*Parser)(nil).ParseTriggerWithRefs(text, caret, nil)
	if !ok {
		t.Fatal("expected mid-token @ trigger")
	}
	if trig.ReplaceByteEnd != len("check @toolzz") {
		t.Fatalf("ReplaceByteEnd = %d, want %d", trig.ReplaceByteEnd, len("check @toolzz"))
	}
	cand := Candidate{
		ID:         "file-toolbar",
		Trigger:    TriggerMention,
		ShortToken: "ui/composer/toolbar.go",
	}
	next, newCaret, ref := ApplyCompletion(text, trig, cand, "")
	want := "check @ui/composer/toolbar.go next"
	if next != want {
		t.Fatalf("mid-token ApplyCompletion = %q, want %q", next, want)
	}
	if newCaret != utf8.RuneCountInString("check @ui/composer/toolbar.go ") {
		t.Fatalf("newCaret = %d, want %d", newCaret, utf8.RuneCountInString("check @ui/composer/toolbar.go "))
	}
	if next[ref.ByteStart:ref.ByteEnd] != "@ui/composer/toolbar.go" {
		t.Fatalf("ref slice = %q", next[ref.ByteStart:ref.ByteEnd])
	}

	// Mid-token entity with variant suffix: #cod|ex:xhigh -> #gpt-5.4(high) .
	entText := "#codex:xhigh"
	entTrig, ok := (*Parser)(nil).ParseTriggerWithRefs(entText, len("#cod"), nil)
	if !ok || entTrig.ReplaceByteEnd != len(entText) {
		t.Fatalf("entity mid-token trigger = (%+v, %v)", entTrig, ok)
	}
	entNext, _, _ := ApplyCompletion(entText, entTrig, Candidate{
		ID:         "model-gpt",
		Trigger:    TriggerEntity,
		ShortToken: "gpt-5.4",
	}, "high")
	if entNext != "#gpt-5.4(high) " {
		t.Fatalf("entity mid-token ApplyCompletion = %q, want %q", entNext, "#gpt-5.4(high) ")
	}
}

func TestValidateTriggerAndApplyCompletionUTF8Safety(t *testing.T) {
	staleTrig, ok := (*Parser)(nil).ParseTriggerWithRefs("/pl", 3, nil)
	if !ok {
		t.Fatal("expected /pl trigger")
	}
	if ValidateTrigger("😀", staleTrig) {
		t.Fatal("ValidateTrigger must reject stale /pl trigger against 4-byte emoji text")
	}
	// Even if ApplyCompletion is called directly with stale byte offsets inside a
	// multi-byte rune, output must remain valid UTF-8 and never panic (#2).
	next, _, _ := ApplyCompletion("😀", staleTrig, Candidate{
		ID:         "cmd-plan",
		Trigger:    TriggerCommand,
		ShortToken: "plan",
	}, "")
	if !utf8.ValidString(next) {
		t.Fatalf("ApplyCompletion produced invalid UTF-8: %q", next)
	}
}

func TestDuplicateTokenReconciliationAfterEdit(t *testing.T) {
	initial := "#same #same "
	refA := TrackedRef{
		ID:        "acct-a",
		Trigger:   TriggerEntity,
		Category:  "model",
		Token:     "#same",
		ByteStart: 0,
		ByteEnd:   5,
		RuneStart: 0,
		RuneEnd:   5,
		Meta:      map[string]string{"account": "A"},
	}
	refB := TrackedRef{
		ID:        "acct-b",
		Trigger:   TriggerEntity,
		Category:  "model",
		Token:     "#same",
		ByteStart: 6,
		ByteEnd:   11,
		RuneStart: 6,
		RuneEnd:   11,
		Meta:      map[string]string{"account": "B"},
	}
	prev := []TrackedRef{refA, refB}

	// Deleting the first "#same " with caret at 0 preserves B (#1).
	got := ReconcileRefsAfterEdit(initial, "#same ", 0, prev)
	if len(got) != 1 || got[0].ID != "acct-b" || got[0].ByteStart != 0 || got[0].ByteEnd != 5 {
		t.Fatalf("delete first with caret 0 = %+v, want acct-b at [0:5]", got)
	}

	// Deleting the second "#same " with caret at 6 preserves A (#1).
	got = ReconcileRefsAfterEdit(initial, "#same ", 6, prev)
	if len(got) != 1 || got[0].ID != "acct-a" || got[0].ByteStart != 0 || got[0].ByteEnd != 5 {
		t.Fatalf("delete second with caret 6 = %+v, want acct-a at [0:5]", got)
	}

	// Editing into the first token ("#sam #same ") unambiguously drops A and keeps B.
	got = ReconcileRefsAfterEdit(initial, "#sam #same ", 4, prev)
	if len(got) != 1 || got[0].ID != "acct-b" || got[0].ByteStart != 5 || got[0].ByteEnd != 10 {
		t.Fatalf("edit first token = %+v, want acct-b at [5:10]", got)
	}

	// Without caret provenance on an ambiguous duplicate deletion, drop rather than misbind.
	got = ReconcileRefsAfterEdit(initial, "#same ", -1, prev)
	if len(got) != 0 {
		t.Fatalf("ambiguous deletion without caret should drop refs, got %+v", got)
	}
	got = ReconcileRefs("#same ", prev)
	if len(got) != 0 {
		t.Fatalf("ReconcileRefs without provenance on ambiguous duplicate should drop refs, got %+v", got)
	}
}

func TestRankCandidatesSourceIndexWithDuplicateIDs(t *testing.T) {
	items := []Candidate{
		{ID: "dup", Trigger: TriggerMention},
		{ID: "dup", Trigger: TriggerEntity, Label: "alpha"},
		{ID: "dup", Trigger: TriggerEntity, Label: "beta", Pinned: true},
	}
	got := rankCandidates(items, "", MatchOptions{Trigger: TriggerEntity})
	want := []int{2, 1}
	if len(got) != len(want) {
		t.Fatalf("matches = %+v, want source indices %v", got, want)
	}
	for i, index := range want {
		key := ItemKey{ID: "dup", Occurrence: index + 1}
		if got[i].SourceIndex != index || got[i].Key != key {
			t.Errorf("match %d = %+v, want source index %d and key %+v", i, got[i], index, key)
		}
	}
}

func TestValidateRefsFiltersInvalidAndOverlappingSpans(t *testing.T) {
	text := "#a #b"
	valid := ValidateRefs(text, []TrackedRef{
		{ID: "bad-oob", Token: "#a", ByteStart: 0, ByteEnd: 99},
		{ID: "bad-mismatch", Token: "#z", ByteStart: 0, ByteEnd: 2},
		{ID: "good-a", Token: "#a", ByteStart: 0, ByteEnd: 2},
		{ID: "overlap-a", Token: "#a", ByteStart: 0, ByteEnd: 2},
		{ID: "good-b", Token: "#b", ByteStart: 3, ByteEnd: 5},
	})
	if len(valid) != 2 || valid[0].ID != "good-a" || valid[1].ID != "good-b" {
		t.Fatalf("ValidateRefs = %+v, want [good-a, good-b]", valid)
	}
	if valid[1].RuneStart != 3 || valid[1].RuneEnd != 5 {
		t.Fatalf("ValidateRefs did not compute rune offsets: %+v", valid[1])
	}
}

func BenchmarkRankCandidates(b *testing.B) {
	items := make([]Candidate, 512)
	for i := range items {
		items[i] = Candidate{ID: fmt.Sprint(i), Label: fmt.Sprintf("ServiceWorker-%03d", i), Description: "Background task processor"}
	}
	for b.Loop() {
		RankCandidates(len(items), func(i int) Candidate { return items[i] }, "sw", MatchOptions{})
	}
}

func TestRankCandidatesAgainstRuneScores(t *testing.T) {
	fields := []string{"AB", "aBc", "x/Ab", "xxab", "A-B", "xAzzzB", "ab", "界ab", "äB", "AB版", "AB"}
	items := make([]Candidate, len(fields))
	for i, label := range fields {
		items[i] = Candidate{ID: fmt.Sprint(i), Label: label}
	}
	for _, query := range []string{"ab", "a", "b", "x/", "xx", "äb", "界", "zzz", "missing"} {
		type result struct{ index, score int }
		var want []result
		for i, field := range fields {
			if score := scoreRunes(field, newMatchToken(query)); score > 0 {
				want = append(want, result{i, score + 120})
			}
		}
		slices.SortStableFunc(want, func(a, b result) int { return b.score - a.score })
		got := rankCandidates(items, query, MatchOptions{})
		if len(got) != len(want) {
			t.Fatalf("%q count %d want %d", query, len(got), len(want))
		}
		for i, m := range got {
			if (result{m.SourceIndex, m.Score}) != want[i] {
				t.Fatalf("%q at %d: %+v want %+v", query, i, m, want[i])
			}
		}
	}
}

func TestSyncProvidersClearsShrunkTail(t *testing.T) {
	var cat ExecutionCatalog
	ids := []string{"prov-a", "prov-b", "prov-c", "prov-d"}
	cat.SyncProviders(len(ids), func(i int) string { return ids[i] })
	cat.SyncProviders(1, func(i int) string { return ids[i] })
	full := cat.providerIDs[:cap(cat.providerIDs)]
	for i := len(cat.providerIDs); i < len(full); i++ {
		if full[i] != "" {
			t.Fatalf("SyncProviders shrunk tail[%d] retained string %q", i, full[i])
		}
	}
	cat.SyncProviders(0, nil)
	full = cat.providerIDs[:cap(cat.providerIDs)]
	for i, s := range full {
		if s != "" {
			t.Fatalf("SyncProviders empty tail[%d] retained string %q", i, s)
		}
	}
}

func TestTriggerStopsAtCommittedRef(t *testing.T) {
	refs := []TrackedRef{{ID: "saved", Token: "#x", ByteStart: 3, ByteEnd: 5, Trigger: TriggerEntity}}
	for _, pos := range []int{4, 5, 10} {
		if trig, ok := defaultParser.ParseTriggerWithRefs("#a #x more", pos, refs); ok {
			t.Errorf("at %d got %+v", pos, trig)
		}
	}
	text := "#a #x #b"
	trig, ok := defaultParser.ParseTriggerWithRefs(text, len(text), refs)
	if !ok || trig.ByteStart != 6 {
		t.Fatalf("new trigger = %+v", trig)
	}
	next, caret, _ := ApplyCompletion(text, trig, Candidate{ShortToken: "new"}, "")
	if kept := ReconcileRefsAfterEdit(text, next, caret, refs); len(kept) != 1 || kept[0].ID != "saved" {
		t.Errorf("lost ref in %q", next)
	}
	refs[0] = TrackedRef{Trigger: TriggerAttachment, Token: "X", ByteStart: 2, ByteEnd: 3}
	if trig, ok := defaultParser.ParseTriggerWithRefs("@aX", 1, refs); !ok || trig.ReplaceByteEnd != 2 {
		t.Errorf("forward scan = %+v", trig)
	}
}

func TestNormalizedPrefixesAndTriggerOverrides(t *testing.T) {
	for range 64 {
		p := NewParser(ParserConfig{CategoryPrefixes: map[string]string{" r ": "other", "R": "repo", "r": "exact"}, MentionCategoryPrefixes: map[string]string{"R": "repo", " r ": "resource"}})
		for text, want := range map[string]string{"#r:x": "exact", "@r:x": "resource"} {
			if trig, ok := p.ParseTriggerWithRefs(text, len(text), nil); !ok || trig.CategoryFilter != want {
				t.Fatalf("%q category = %q", text, trig.CategoryFilter)
			}
		}
	}
}

func TestOverriddenTriggerIndices(t *testing.T) {
	p := NewParser(ParserConfig{ExtraTriggers: []TriggerSpec{{Kind: "other", Rune: '#'}}})
	if p.RuneForKind(TriggerEntity) != 0 || p.hasAllowSpace || p.RuneForKind("other") != '#' {
		t.Error("stale trigger configuration")
	}
}

func TestManualMentionPrefixes(t *testing.T) {
	for _, token := range []string{"@C:\\work", "@f:main.go", "@f:C:\\work", "@main.go"} {
		spans := ComputeHighlights(token+":42", nil, nil)
		if len(spans) != 1 || spans[0].ByteEnd != len(token) {
			t.Errorf("%q spans = %+v", token, spans)
		}
	}
}

func TestReconcilePreservesIdenticalTokenOrder(t *testing.T) {
	prev := []TrackedRef{
		{ID: "b", Meta: map[string]string{"id": "b"}, Trigger: TriggerEntity, Token: "#x", ByteStart: 6, ByteEnd: 8},
		{ID: "a", Meta: map[string]string{"id": "a"}, Trigger: TriggerEntity, Token: "#x", ByteStart: 3, ByteEnd: 5},
	}
	got := ReconcileRefs("#x #x", prev)
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" || got[0].Meta["id"] != "a" || got[1].Meta["id"] != "b" {
		t.Errorf("order = %+v", got)
	}
	if got := ReconcileRefs("#x #x #x", prev); len(got) > 0 {
		t.Errorf("ambiguous matches = %+v", got)
	}
}
