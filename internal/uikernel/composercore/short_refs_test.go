package composercore

import "testing"

func TestShortenTokenAndDisambiguation(t *testing.T) {
	if got := ShortenToken(TriggerMention, "@tests/searchresults/searchresults_test.go", ""); got != "@searchresults_test.go" {
		t.Fatalf("ShortenToken file = %q, want %q", got, "@searchresults_test.go")
	}
	if got := ShortenToken(TriggerMention, "@tests/searchresults/", ""); got != "@searchresults/" {
		t.Fatalf("ShortenToken folder = %q, want %q", got, "@searchresults/")
	}
	if got := ShortenToken(TriggerSkill, "$team/go-engineering", ""); got != "$go-engineering" {
		t.Fatalf("ShortenToken skill = %q, want %q", got, "$go-engineering")
	}
	if got := ShortenToken(TriggerSkill, "$go-engineering", ""); got != "$go-engineering" {
		t.Fatalf("ShortenToken leaf skill = %q, want %q", got, "$go-engineering")
	}
	if got := ShortenToken(TriggerEntity, "#gpt-5.4(high)", "high"); got != "#gpt-5.4(high)" {
		t.Fatalf("ShortenToken entity = %q, want unchanged", got)
	}
	if got := ShortenToken(TriggerCommand, "/compact", ""); got != "/compact" {
		t.Fatalf("ShortenToken command = %q, want unchanged", got)
	}

	// Colliding distinct basenames get the minimal distinguishing prefix.
	colliding := []TrackedRef{
		{ID: "a", Trigger: TriggerMention, Token: "@pkg/alpha/config.go", FullToken: "@pkg/alpha/config.go"},
		{ID: "b", Trigger: TriggerMention, Token: "@pkg/beta/config.go", FullToken: "@pkg/beta/config.go"},
		{ID: "c", Trigger: TriggerMention, Token: "@pkg/alpha/config.go", FullToken: "@pkg/alpha/config.go"},
		{ID: "d", Trigger: TriggerMention, Token: "@tests/composer/completion_test.go", FullToken: "@tests/composer/completion_test.go"},
		{ID: "e", Trigger: TriggerMention, Token: "@../mila-ui/tests/composer/completion_test.go", FullToken: "@../mila-ui/tests/composer/completion_test.go"},
		{ID: "f", Trigger: TriggerMention, Token: "@docs/README.md", FullToken: "@docs/README.md"},
		{ID: "g", Trigger: TriggerMention, Token: "@docs/README.md", FullToken: "@docs/README.md"},
	}
	got := FormatShortTokens(colliding)
	want := []string{
		"@alpha/config.go",
		"@beta/config.go",
		"@alpha/config.go",
		"@tests/composer/completion_test.go",
		"@mila-ui/tests/composer/completion_test.go",
		"@README.md",
		"@README.md",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FormatShortTokens[%d] = %q, want %q (all=%v)", i, got[i], want[i], got)
		}
	}
}

func TestRewriteRefTokensRoundTripAndSelectionMapping(t *testing.T) {
	orig := "请核对 @pkg/alpha/config.go 和 @pkg/beta/config.go 后再跑 /compact"
	refs := []TrackedRef{
		{
			ID: "a", Trigger: TriggerMention, Category: "file",
			Token: "@pkg/alpha/config.go", FullToken: "@pkg/alpha/config.go",
			ByteStart: 10, ByteEnd: 30,
		},
		{
			ID: "b", Trigger: TriggerMention, Category: "file",
			Token: "@pkg/beta/config.go", FullToken: "@pkg/beta/config.go",
			ByteStart: 35, ByteEnd: 54,
		},
	}
	valid := ValidateRefs(orig, refs)
	if len(valid) != 2 {
		t.Fatalf("ValidateRefs = %+v", valid)
	}

	// Arm selection on the second ref and verify exact remapping to short mode.
	meta := map[string]string{"origin": "draft"}
	valid[0].Meta, valid[1].Meta = meta, meta
	shortText, shortRefs, s0, s1, changed := RewriteRefTokens(orig, valid, true, valid[1].RuneStart, valid[1].RuneEnd)
	if !changed {
		t.Fatal("expected RewriteRefTokens to shorten colliding paths")
	}
	wantShort := "请核对 @alpha/config.go 和 @beta/config.go 后再跑 /compact"
	if shortText != wantShort {
		t.Fatalf("shortText = %q, want %q", shortText, wantShort)
	}
	if s0 != shortRefs[1].RuneStart || s1 != shortRefs[1].RuneEnd {
		t.Fatalf("armed selection = [%d,%d], want [%d,%d]", s0, s1, shortRefs[1].RuneStart, shortRefs[1].RuneEnd)
	}
	if shortRefs[0].FullToken != "@pkg/alpha/config.go" || shortRefs[1].FullToken != "@pkg/beta/config.go" {
		t.Fatalf("FullToken lost: %+v", shortRefs)
	}
	shortRefs[0].Meta["origin"] = "short"
	if meta["origin"] != "draft" || shortRefs[1].Meta["origin"] != "draft" || valid[0].Token != refs[0].Token {
		t.Fatal("rewritten references alias their input or each other's metadata")
	}

	// Deleting the second ref leaves only alpha/config.go, which collapses to @config.go.
	onlyFirstText := "请核对 @alpha/config.go 后再跑 /compact"
	onlyFirstRefs := ValidateRefs(onlyFirstText, shortRefs[:1])
	collapsedText, collapsedRefs, c0, c1, changed := RewriteRefTokens(onlyFirstText, onlyFirstRefs, true, onlyFirstRefs[0].RuneEnd+1, onlyFirstRefs[0].RuneEnd+1)
	if !changed || collapsedText != "请核对 @config.go 后再跑 /compact" {
		t.Fatalf("collapsed = (%q, changed=%v), want leaf form", collapsedText, changed)
	}
	if c0 != collapsedRefs[0].RuneEnd+1 || c1 != collapsedRefs[0].RuneEnd+1 {
		t.Fatalf("caret after leaf collapse = [%d,%d], want %d", c0, c1, collapsedRefs[0].RuneEnd+1)
	}

	// Switching back to full mode restores the original full path losslessly.
	fullText, fullRefs, f0, f1, changed := RewriteRefTokens(collapsedText, collapsedRefs, false, c0, c1)
	if !changed || fullText != "请核对 @pkg/alpha/config.go 后再跑 /compact" {
		t.Fatalf("restored full = (%q, changed=%v)", fullText, changed)
	}
	if f0 != fullRefs[0].RuneEnd+1 || f1 != fullRefs[0].RuneEnd+1 {
		t.Fatalf("caret after restore = [%d,%d], want %d", f0, f1, fullRefs[0].RuneEnd+1)
	}

	// Caret inside an unchanged reference preserves its interior offset while an earlier ref expands.
	twoText := "@config.go #gpt-5.4(high)"
	twoRefs := ValidateRefs(twoText, []TrackedRef{
		{ID: "a", Trigger: TriggerMention, Token: "@config.go", FullToken: "@pkg/alpha/config.go", ByteStart: 0, ByteEnd: len("@config.go")},
		{ID: "m", Trigger: TriggerEntity, Token: "#gpt-5.4(high)", ByteStart: len("@config.go "), ByteEnd: len(twoText)},
	})
	interiorBefore := twoRefs[1].RuneStart + 3
	_, expandedRefs, i0, i1, changed := RewriteRefTokens(twoText, twoRefs, false, interiorBefore, interiorBefore)
	if !changed || i0 != expandedRefs[1].RuneStart+3 || i1 != expandedRefs[1].RuneStart+3 {
		t.Fatalf("caret inside unchanged ref jumped: got [%d,%d], want %d", i0, i1, expandedRefs[1].RuneStart+3)
	}
}

func TestUnchangedTokensReturnOriginalRefs(t *testing.T) {
	refs := []TrackedRef{{Token: "@b", ByteStart: 3, ByteEnd: 5, Trigger: TriggerMention, Meta: map[string]string{"id": "b"}}, {Token: "bad"}, {Token: "@a", ByteEnd: 2, Trigger: TriggerMention}}
	_, got, _, _, changed := RewriteRefTokens("@a @b", refs, false, 0, 1)
	if changed || len(got) != len(refs) || &got[0] != &refs[0] {
		t.Fatalf("unchanged refs = %+v", got)
	}
}
