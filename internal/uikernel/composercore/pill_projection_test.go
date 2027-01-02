package composercore

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func BenchmarkDecodePlainEdit(b *testing.B) {
	flank := strings.Repeat("a界", 2048)
	p := ProjectInlinePills(flank+"x"+flank, nil)
	edited := flank + "乙" + flank
	for b.Loop() {
		p.DecodeDisplayEdit(edited, -1, -1)
	}
}

func TestDecodePillReplacementAndEditedEdges(t *testing.T) {
	p := ProjectInlinePills("甲@x乙", []HighlightSpan{{RuneStart: 1, RuneEnd: 3, ByteStart: 3, ByteEnd: 5, RefIndex: 0}})
	for _, tc := range []struct{ display, want string }{
		{"hello world", "hello world"},
		{"甲 hello", "甲 hello"},
		{"a\u00a0b", "a\u00a0b"},
		{"a\u00a0b\u00a0c", "a\u00a0b\u00a0c"},
		{"a\u00a0box\u00a0c", "a\u00a0box\u00a0c"},
		{" z\u00a0@x\u00a0 乙尾", " z@x乙尾"},
		{"新甲 \u00a0@b\u00a0 乙尾", "新甲@b乙尾"},
		{"新甲 \u00a0新名\u00a0 乙尾", "新甲新名乙尾"},
	} {
		for _, caret := range []int{-1, utf8.RuneCountInString(tc.display)} {
			got, a, b := p.DecodeDisplayEdit(tc.display, caret, caret)
			if got != tc.want || a != utf8.RuneCountInString(tc.want) || b != a {
				t.Errorf("decode(%q, %d) = %q [%d,%d], want %q at end", tc.display, caret, got, a, b, tc.want)
			}
		}
	}
	p = ProjectInlinePills("@x", []HighlightSpan{{RuneEnd: 2, ByteEnd: 2, RefIndex: 0}})
	for _, tc := range []struct{ display, want string }{
		{"\u00a0开头", "\u00a0开头"}, {"结尾\u00a0", "结尾\u00a0"},
		{"a\u00a0b" + p.Display + "z", "a\u00a0b@xz"},
		{"前\u00a0@y\u00a0后", "前@y后"},
	} {
		if got, _, _ := p.DecodeDisplayEdit(tc.display, -1, -1); got != tc.want {
			t.Errorf("decode(%q) = %q, want %q", tc.display, got, tc.want)
		}
	}
}

func TestDecodePlainUnknownSelection(t *testing.T) {
	for _, tc := range []struct {
		old, next, want string
		caret           int
	}{
		{"甲ab乙", "甲aZb乙", "甲aZb乙", 3},
		{"xÀ尾", "xĀ尾", "xĀ尾", 2},
		{"aaa", "aa", "aa", 2},
		{"same", "same", "same", -1},
		{"\xffa", "\uFFFDa", "\uFFFDa", 2},
		{"x尾", "\xff尾", "\uFFFD尾", 1},
	} {
		got, a, b := ProjectInlinePills(tc.old, nil).DecodeDisplayEdit(tc.next, -1, -1)
		if got != tc.want || a != tc.caret || b != a {
			t.Errorf("%q -> %q: got %q [%d,%d], want %q at %d", tc.old, tc.next, got, a, b, tc.want, tc.caret)
		}
	}
	flank := strings.Repeat("a界", 2048)
	p := ProjectInlinePills(flank+flank, nil)
	edited := flank + "乙" + flank
	if allocs := testing.AllocsPerRun(20, func() {
		if got, a, b := p.DecodeDisplayEdit(edited, -1, -1); got != edited || a != 4097 || b != a {
			t.Fatalf("plain edit returned caret [%d,%d] or changed text", a, b)
		}
	}); allocs != 0 {
		t.Errorf("plain edit allocated %.0f times", allocs)
	}
	if got := p.SliceCanonical(-1, -2); got != "" {
		t.Errorf("negative selection copied %q", got)
	}
}

func TestDecodePillEdgeInsertionsAndCuts(t *testing.T) {
	const draft = "甲@x乙"
	refs := []TrackedRef{{Token: "@x", Trigger: TriggerAttachment, ByteStart: len("甲"), ByteEnd: len("甲@x")}}
	p := ProjectInlinePills(draft, ComputeHighlights(draft, refs, nil))
	lo, hi := p.CanonSelectionToDisplay(1, 3, refs)
	display := []rune(p.Display)
	check := func(p PillProjection, edited string, caret int, want string, wantCaret int) {
		t.Helper()
		got, start, end := p.DecodeDisplayEdit(edited, caret, caret)
		if got != want || start != wantCaret || end != wantCaret {
			t.Errorf("decode(%q, %d) = %q [%d,%d], want %q at %d", edited, caret, got, start, end, want, wantCaret)
		}
		if got, _, _ := p.DecodeDisplayEdit(edited, -1, -1); got != want {
			t.Errorf("decode(%q) with unknown selection = %q, want %q", edited, got, want)
		}
	}
	for _, insert := range []string{"z", "\u00a0"} {
		check(p, string(display[:lo])+insert+string(display[lo:]), lo+1, "甲"+insert+"@x乙", 2)
		check(p, string(display[:hi])+insert+string(display[hi:]), hi+1, "甲@x"+insert+"乙", 4)
	}
	check(p, string(display[:lo])+string(display[hi:]), lo, "甲乙", 1)
	check(p, "甲 z\u00a0@x\u00a0 乙尾", 3, "甲z@x乙尾", 2)
	check(p, "新甲 \u00a0@x\u00a0z 乙", 8, "新甲@xz乙", 5)
	solo := ProjectInlinePills("@x", []HighlightSpan{{RuneEnd: 2, ByteEnd: 2, RefIndex: 0}})
	check(solo, "\u00a0", 1, "", 0)
}

func FuzzPillProjectionEdit(f *testing.F) {
	f.Add("甲", "@x", "\u00a0乙", -1, 30)
	f.Add("a\r\n", "", "👩‍💻", -1, -2)
	f.Add("[Paste 1]", "[Paste 2]", "[Paste 3]", 9, 18)
	f.Add("[粘贴1]", "[粘贴2]", "[粘贴3]", 5, 10)
	f.Add("前[Paste 1]", "[Paste 2]", "后", 0, 20)
	f.Fuzz(func(t *testing.T, left, token, right string, a, b int) {
		draft := left + token + right
		if len(draft) > 512 || !utf8.ValidString(draft) {
			return
		}
		start := utf8.RuneCountInString(left)
		p := ProjectInlinePills(draft, []HighlightSpan{{RuneStart: start, RuneEnd: start + utf8.RuneCountInString(token),
			ByteStart: len(left), ByteEnd: len(left) + len(token), RefIndex: 0}})
		canon := []rune(draft)
		for c := 0; c <= len(canon); c++ {
			if d := p.CanonToDisplay(c); p.DisplayToCanon(d) != c {
				t.Fatalf("canonical boundary %d failed to round-trip via %d", c, d)
			}
		}
		n := utf8.RuneCountInString(p.Display)
		for d := 1; d <= n; d++ {
			if p.DisplayToCanon(d) < p.DisplayToCanon(d-1) {
				t.Fatalf("mapping went backwards at %d", d)
			}
		}
		lo, hi := max(0, min(a, b, n)), min(n, max(a, b, 0))
		want := string(canon[p.DisplayToCanon(lo):p.DisplayToCanon(hi)])
		if got := p.SliceCanonical(a, b); got != want || p.SliceCanonical(0, n) != draft {
			t.Fatalf("copy [%d,%d] = %q, want %q; display %q", a, b, got, want, p.Display)
		}
		c := max(0, min(a, len(canon)))
		d := p.CanonToDisplay(c)
		edited := string(slices.Insert([]rune(p.Display), d, 'z'))
		want = string(canon[:c]) + "z" + string(canon[c:])
		if got, cs, ce := p.DecodeDisplayEdit(edited, d+1, d+1); got != want || cs != c+1 || ce != c+1 {
			t.Fatalf("insert at %d: got %q [%d,%d], want %q at %d", d, got, cs, ce, want, c+1)
		}
		if got, cs, ce := p.DecodeDisplayEdit(p.Display, -1, -1); got != draft || cs != -1 || ce != -1 {
			t.Fatalf("unchanged display returned %q [%d,%d], want %q [-1,-1]", got, cs, ce, draft)
		}
	})
}

func TestProjectInlinePillsAdjacentAndForcedOuterGaps(t *testing.T) {
	// Case 1: Space-separated pills + CJK prose get inner NBSP padding only (no duplicate spaces).
	canon := "#claude-opus-4.6(high) @toolbar_test.go $go-engineering 你打"
	refs := ValidateRefs(canon, []TrackedRef{
		{ID: "m", Trigger: TriggerEntity, Token: "#claude-opus-4.6(high)", ByteStart: 0, ByteEnd: len("#claude-opus-4.6(high)")},
		{ID: "f", Trigger: TriggerMention, Token: "@toolbar_test.go", ByteStart: 23, ByteEnd: 23 + len("@toolbar_test.go")},
		{ID: "s", Trigger: TriggerSkill, Token: "$go-engineering", ByteStart: 40, ByteEnd: 40 + len("$go-engineering")},
	})
	spans := ComputeHighlights(canon, refs, nil)
	proj := ProjectInlinePills(canon, spans)

	wantDisplay := "\u00A0#claude-opus-4.6(high)\u00A0 \u00A0@toolbar_test.go\u00A0 \u00A0$go-engineering\u00A0 你打"
	if !proj.HasPads || proj.Display != wantDisplay {
		t.Fatalf("Display = %q, want %q", proj.Display, wantDisplay)
	}
	if len(proj.Spans) != 3 {
		t.Fatalf("Spans len = %d, want 3", len(proj.Spans))
	}
	if got := proj.Display[proj.Spans[0].PillDisplayByteStart:proj.Spans[0].PillDisplayByteEnd]; got != "\u00A0#claude-opus-4.6(high)\u00A0" {
		t.Fatalf("pill 0 slice = %q", got)
	}
	if got := proj.Display[proj.Spans[0].TokenDisplayByteStart:proj.Spans[0].TokenDisplayByteEnd]; got != "#claude-opus-4.6(high)" {
		t.Fatalf("token 0 slice = %q", got)
	}

	// Caret mapping places pill boundaries outside borders and maps interior runes 1:1.
	for c := 0; c <= len([]rune(canon)); c++ {
		d := proj.CanonToDisplay(c)
		if back := proj.DisplayToCanon(d); back != c {
			t.Fatalf("round-trip canon=%d -> disp=%d -> canon=%d", c, d, back)
		}
		if proj.IsSyntheticStop(d) {
			t.Fatalf("CanonToDisplay(%d)=%d unexpectedly flagged as synthetic stop", c, d)
		}
	}
	if !proj.IsSyntheticStop(1) {
		t.Fatal("display index 1 (between leading NBSP and '#') must be a synthetic stop")
	}

	// SliceCanonical omits all synthetic pads for clean Cmd+C copy.
	if got := proj.SliceCanonical(0, len([]rune(proj.Display))); got != canon {
		t.Fatalf("SliceCanonical(all) = %q, want %q", got, canon)
	}

	// Case 2: Non-space prose and touching anchors get forced outer gaps without doubling between touching pills.
	tight := "看看[Paste 1][Image 2]再说"
	tightRefs := ValidateRefs(tight, []TrackedRef{
		{ID: "p1", Trigger: TriggerAttachment, Token: "[Paste 1]", ByteStart: len("看看"), ByteEnd: len("看看[Paste 1]")},
		{ID: "i2", Trigger: TriggerAttachment, Token: "[Image 2]", ByteStart: len("看看[Paste 1]"), ByteEnd: len("看看[Paste 1][Image 2]")},
	})
	tightSpans := ComputeHighlights(tight, tightRefs, nil)
	tightProj := ProjectInlinePills(tight, tightSpans)
	wantTight := "看看 \u00A0[Paste\u00A01]\u00A0 \u00A0[Image\u00A02]\u00A0 再说"
	if tightProj.Display != wantTight {
		t.Fatalf("tight Display = %q, want %q", tightProj.Display, wantTight)
	}
	if got := tightProj.SliceCanonical(0, len([]rune(tightProj.Display))); got != tight {
		t.Fatalf("tight SliceCanonical = %q, want %q", got, tight)
	}
}

func TestProjectInlinePillsSkipsActiveManualTypingSpan(t *testing.T) {
	// Uncommitted manual mention stays unpadded so live typing and arrowing never jitter.
	canon := "@tool"
	spans := ComputeHighlights(canon, nil, nil)
	active := ProjectInlinePills(canon, spans)
	if active.HasPads || active.Display != canon {
		t.Fatalf("manual mention unexpectedly padded: %q", active.Display)
	}
	// Leading slash command stays unpadded while typing, then pads once followed by whitespace.
	known := func(name string) bool { return name == "compact" }
	typingCmd := "/compact"
	if p := ProjectInlinePills(typingCmd, ComputeHighlights(typingCmd, nil, known)); p.HasPads || p.Display != typingCmd {
		t.Fatalf("active /compact unexpectedly padded: %q", p.Display)
	}
	settledCmd := "/compact focus"
	if p := ProjectInlinePills(settledCmd, ComputeHighlights(settledCmd, nil, known)); !p.HasPads || p.Display != "\u00A0/compact\u00A0 focus" {
		t.Fatalf("settled /compact = %q, want %q", p.Display, "\u00A0/compact\u00A0 focus")
	}
}

func TestDecodeDisplayEditScenarios(t *testing.T) {
	canon := "#gpt-5.4(high) "
	refs := ValidateRefs(canon, []TrackedRef{
		{ID: "m1", Trigger: TriggerEntity, Token: "#gpt-5.4(high)", ByteStart: 0, ByteEnd: len("#gpt-5.4(high)")},
	})
	spans := ComputeHighlights(canon, refs, nil)
	proj := ProjectInlinePills(canon, spans)
	// Display: "\u00A0#gpt-5.4(high)\u00A0 " (17 runes)

	// 1. Appending CJK text preserves canonical text cleanly.
	next, cStart, cEnd := proj.DecodeDisplayEdit(proj.Display+"你打", 19, 19)
	if next != "#gpt-5.4(high) 你打" || cStart != 17 || cEnd != 17 {
		t.Fatalf("append CJK: next=%q sel=(%d,%d)", next, cStart, cEnd)
	}

	// 2. Deleting 'h' inside the token strips untouched inner NBSPs and yields canonical caret before ')'.
	broken := "\u00A0#gpt-5.4(hig)\u00A0 "
	next, cStart, cEnd = proj.DecodeDisplayEdit(broken, 13, 13)
	if next != "#gpt-5.4(hig) " || cStart != 12 || cEnd != 12 {
		t.Fatalf("edit inside token: next=%q sel=(%d,%d)", next, cStart, cEnd)
	}

	// 3. Typing "hello" over an armed full-pill selection [0, 16) replaces the whole pill cleanly.
	dStart, dEnd := proj.CanonSelectionToDisplay(0, len("#gpt-5.4(high)"), refs)
	if dStart != 0 || dEnd != 16 {
		t.Fatalf("CanonSelectionToDisplay(ref) = (%d,%d), want (0,16)", dStart, dEnd)
	}
	next, cStart, cEnd = proj.DecodeDisplayEdit("hello ", 5, 5)
	if next != "hello " || cStart != 5 || cEnd != 5 {
		t.Fatalf("type over armed pill: next=%q sel=(%d,%d)", next, cStart, cEnd)
	}

	// 4. User-typed literal NBSP outside pill is preserved verbatim.
	next, _, _ = proj.DecodeDisplayEdit(proj.Display+"\u00A0x", -1, -1)
	if next != "#gpt-5.4(high) \u00A0x" {
		t.Fatalf("user-typed NBSP was stripped: %q", next)
	}

	// 5. Two-ended batch edit around a surviving pill + user literal NBSP strips
	// only the pill's synthetic pads and preserves the user's literal NBSP.
	midCanon := "甲[Paste 1]乙"
	midRefs := ValidateRefs(midCanon, []TrackedRef{
		{ID: "p1", Trigger: TriggerAttachment, Token: "[Paste 1]", ByteStart: len("甲"), ByteEnd: len("甲[Paste 1]")},
	})
	midProj := ProjectInlinePills(midCanon, ComputeHighlights(midCanon, midRefs, nil))
	// midProj.Display == "甲 \u00A0[Paste 1]\u00A0 乙"
	batched := "前\u00A0" + midProj.Display + "后"
	next, _, _ = midProj.DecodeDisplayEdit(batched, -1, -1)
	if next != "前\u00A0甲[Paste 1]乙后" {
		t.Fatalf("two-ended batch edit leaked or stripped wrong NBSP: got %q, want %q", next, "前\u00A0甲[Paste 1]乙后")
	}

	// 6. Directional StepOverSyntheticStop jumps cleanly across inner padding.
	// In proj.Display ("\u00A0#gpt-5.4(high)\u00A0 "):
	// index 0 is valid (outside left), 1 is synthetic, 2 is valid (between '#' and 'g'),
	// 15 is synthetic, 16 is valid (outside right).
	if got := proj.StepOverSyntheticStop(1, 1); got != 2 {
		t.Fatalf("StepOverSyntheticStop(1, +1) = %d, want 2", got)
	}
	if got := proj.StepOverSyntheticStop(1, -1); got != 0 {
		t.Fatalf("StepOverSyntheticStop(1, -1) = %d, want 0", got)
	}
	if got := proj.StepOverSyntheticStop(15, -1); got != 14 {
		t.Fatalf("StepOverSyntheticStop(15, -1) = %d, want 14", got)
	}
	if got := proj.StepOverSyntheticStop(15, 1); got != 16 {
		t.Fatalf("StepOverSyntheticStop(15, +1) = %d, want 16", got)
	}
	if got := proj.StepOverSyntheticStop(15, 0); got != 16 {
		t.Fatalf("StepOverSyntheticStop(15, 0) = %d, want 16", got)
	}
}

func TestDecodeBatchedPillLabelEditAcrossCellBudget(t *testing.T) {
	const label, edited = "[File 1]", "[File 24]"
	for _, width := range []int{30, 300} {
		for _, tc := range []struct {
			name, authoredGap, addedGap string
		}{
			{name: "no-authored-nbsp"},
			{name: "existing-adjacent-nbsp", authoredGap: "\u00a0"},
			{name: "inserted-adjacent-nbsp", addedGap: "\u00a0"},
		} {
			t.Run(fmt.Sprintf("width=%d/%s", width, tc.name), func(t *testing.T) {
				left := strings.Repeat("甲", width) + tc.authoredGap
				right := strings.Repeat("乙", width)
				canonical := left + label + right
				spans := []HighlightSpan{{
					RefIndex:  0,
					ByteStart: len(left),
					ByteEnd:   len(left + label),
					RuneStart: utf8.RuneCountInString(left),
					RuneEnd:   utf8.RuneCountInString(left + label),
				}}
				p := ProjectInlinePills(canonical, spans)
				display := strings.Replace(p.Display, label, edited, 1)
				display = "新" + display[:len(left)] + tc.addedGap + display[len(left):] + "尾"
				prefix := "新" + left + tc.addedGap + edited
				want := prefix + right + "尾"
				displayStart := utf8.RuneCountInString(display) - width
				displayEnd := utf8.RuneCountInString(display)
				got, start, end := p.DecodeDisplayEdit(display, displayStart, displayEnd)
				if got != want || start != utf8.RuneCountInString(prefix)+1 || end != utf8.RuneCountInString(want) {
					t.Fatalf("decoded %q with selection [%d,%d), want %q with selection [%d,%d)",
						got, start, end, want, utf8.RuneCountInString(prefix)+1, utf8.RuneCountInString(want))
				}
			})
		}
	}
}

func TestDecodeOverBudgetEditOfAdjacentPill(t *testing.T) {
	labels := [2]string{"[File 1]", "[File 2]"}
	left, right := strings.Repeat("甲", 300)+"\u00a0", strings.Repeat("乙", 300)
	canonical := left + labels[0] + labels[1] + right
	spans := make([]HighlightSpan, 0, len(labels))
	atByte, atRune := len(left), utf8.RuneCountInString(left)
	for i, label := range labels {
		endByte, endRune := atByte+len(label), atRune+utf8.RuneCountInString(label)
		spans = append(spans, HighlightSpan{
			RefIndex: i, ByteStart: atByte, ByteEnd: endByte, RuneStart: atRune, RuneEnd: endRune,
		})
		atByte, atRune = endByte, endRune
	}
	p := ProjectInlinePills(canonical, spans)
	for i, label := range labels {
		t.Run(label, func(t *testing.T) {
			const edited = "[File 24]"
			display := "新" + strings.Replace(p.Display, label, edited, 1) + "尾"
			want := "新" + strings.Replace(canonical, label, edited, 1) + "尾"
			end := utf8.RuneCountInString(display)
			got, start, stop := p.DecodeDisplayEdit(display, end-1, end)
			wantEnd := utf8.RuneCountInString(want)
			if got != want || start != wantEnd-1 || stop != wantEnd {
				t.Fatalf("edit of pill %d decoded %q with selection [%d,%d), want %q with selection [%d,%d)",
					i, got, start, stop, want, wantEnd-1, wantEnd)
			}
		})
	}
}

func TestReplaceWholePillBetweenCharacters(t *testing.T) {
	const text = "甲@x乙"
	refs := []TrackedRef{{Token: "@x", Trigger: TriggerAttachment, ByteStart: 3, ByteEnd: 5}}
	p := ProjectInlinePills(text, ComputeHighlights(text, refs, nil))
	lo, hi := p.CanonSelectionToDisplay(1, 3, refs)
	display := []rune(p.Display)
	for _, insert := range []string{"z", "你好", " ", "a\u00a0b"} {
		n := utf8.RuneCountInString(insert)
		edited := string(display[:lo]) + insert + string(display[hi:])
		for _, sel := range []int{-1, lo + n} {
			if got, a, b := p.DecodeDisplayEdit(edited, sel, sel); got != "甲"+insert+"乙" || a != 1+n || b != a {
				t.Errorf("%q at %d = %q [%d,%d]", insert, sel, got, a, b)
			}
		}
	}
	// A lone surviving wrapper edge and a pasted NBSP produce identical displays.
	if got, _, _ := p.DecodeDisplayEdit(string(display[:lo])+"\u00a0"+string(display[hi:]), -1, -1); got != "甲乙" {
		t.Errorf("orphan pad: %q", got)
	}
}

func TestPlainProjectionClamps(t *testing.T) {
	p := ProjectInlinePills("", nil)
	if p.DisplayToCanon(10) != 0 || p.CanonToDisplay(10) != 0 {
		t.Error("empty draft accepts stale position")
	}
	if a, b := ProjectInlinePills("界", nil).CanonSelectionToDisplay(8, -1, nil); a != 1 || b != 0 {
		t.Errorf("selection = %d,%d", a, b)
	}
}

func TestDecodeLargeReplacementKeepsLateWrapper(t *testing.T) {
	const count = 1000
	text := strings.Repeat("@x ", count) + "@y"
	refs := make([]TrackedRef, count+1)
	for i := range refs {
		start := 3 * i
		refs[i] = TrackedRef{Trigger: TriggerMention, Token: text[start : start+2], ByteStart: start, ByteEnd: start + 2}
	}
	p := ProjectInlinePills(text, ComputeHighlights(text, refs, nil))
	prefix := strings.Repeat("Y", count*5) + "\u00a0 "
	for _, tc := range []struct{ display, want string }{
		{prefix, prefix},
		{prefix + "\u00a0@y\u00a0!", prefix + "@y!"},
	} {
		if got, _, _ := p.DecodeDisplayEdit(tc.display, -1, -1); got != tc.want {
			t.Errorf("unexpected ending %q", got[max(0, len(got)-20):])
		}
	}
}

func TestDecodeReplaceProseAndWholePill(t *testing.T) {
	const text = "甲[[x]]乙"
	p := ProjectInlinePills(text, ComputeHighlightsWithOptions(text, nil, nil, true))
	lo, hi := p.CanonSelectionToDisplay(0, 6, nil)
	if lo != 0 || hi != 9 {
		t.Fatalf("CanonSelectionToDisplay(0, 6) = (%d, %d), want (0, 9)", lo, hi)
	}
	if got, a, b := p.DecodeDisplayEdit("Z 乙", 1, 1); got != "Z乙" || a != 1 || b != 1 {
		t.Fatalf("DecodeDisplayEdit(\"Z 乙\", 1, 1) = %q [%d,%d], want \"Z乙\" [1,1]", got, a, b)
	}
	if got, a, b := p.DecodeDisplayEdit("Z  乙", 2, 2); got != "Z 乙" || a != 2 || b != 2 {
		t.Fatalf("DecodeDisplayEdit(\"Z  乙\", 2, 2) = %q [%d,%d], want \"Z 乙\" [2,2]", got, a, b)
	}
	if got, a, b := p.DecodeDisplayEdit("Z 乙", 3, 3); got != "Z 乙" || a != 3 || b != 3 {
		t.Fatalf("select-all paste DecodeDisplayEdit(\"Z 乙\", 3, 3) = %q [%d,%d], want \"Z 乙\" [3,3]", got, a, b)
	}
	for _, tc := range []struct {
		name               string
		bStart, bEnd       int
		edited             string
		selStart, selEnd   int
		wantText           string
		wantStart, wantEnd int
	}{
		{"left_prose_and_pill", 0, 9, "Z 乙", 1, 1, "Z乙", 1, 1},
		{"pill_and_right_prose", 2, 11, "甲 Z", 3, 3, "甲Z", 2, 2},
		{"left_with_space", 0, 9, "Z  乙", 2, 2, "Z 乙", 2, 2},
		{"right_with_space", 2, 11, "甲  Z", 4, 4, "甲 Z", 3, 3},
		{"select_all_with_space", 0, 11, "甲 Z", 3, 3, "甲 Z", 3, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, a, b := p.DecodeDisplayEditWithSelection(tc.edited, tc.bStart, tc.bEnd, tc.selStart, tc.selEnd)
			if got != tc.wantText || a != tc.wantStart || b != tc.wantEnd {
				t.Fatalf("got %q [%d,%d], want %q [%d,%d]", got, a, b, tc.wantText, tc.wantStart, tc.wantEnd)
			}
		})
	}
}

func TestDecodeIntactWrapperAfterMultipleEdits(t *testing.T) {
	p := ProjectInlinePills("A@xx", []HighlightSpan{{RuneStart: 1, RuneEnd: 3, ByteStart: 1, ByteEnd: 3, RefIndex: 0}})
	if got, at, _ := p.DecodeDisplayEdit("@x \u00a0@x\u00a0 D", 9, 9); got != "@x@xD" || at != 5 {
		t.Errorf("duplicate payload: %q at %d", got, at)
	}
	token := "[[a\u00a0b]]"
	old := strings.Repeat("[[x]] ", 8) + token
	p = ProjectInlinePills(old, ComputeHighlightsWithOptions(old, nil, nil, true))
	prefix := strings.Repeat("Y", 1000)
	if got, at, _ := p.DecodeDisplayEdit(prefix+"\u00a0"+token+"\u00a0!", -1, -1); got != prefix+token+"!" || at != 1008 {
		t.Errorf("embedded space: %q at %d", strings.TrimPrefix(got, prefix), at)
	}
}

func TestAppendAfterPaddedSpanAllocations(t *testing.T) {
	text := "[[字]]" + strings.Repeat("x", 50<<10)
	p := ProjectInlinePills(text, ComputeHighlightsWithOptions(text, nil, nil, true))
	at := utf8.RuneCountInString(p.Display)
	const suffix = " 乙\u00a0"
	next, want := p.Display+suffix, text+suffix
	end := utf8.RuneCountInString(want)
	if n := testing.AllocsPerRun(10, func() {
		got, lo, hi := p.DecodeDisplayEditWithSelection(next, at, at, at+3, at+3)
		if got != want || lo != end || hi != end {
			t.Fatalf("appended text length %d selection %d..%d", len(got), lo, hi)
		}
	}); n > 1 {
		t.Fatalf("append allocated %v times, want only the new draft", n)
	}
}

func TestDecodeSharedPillPrefix(t *testing.T) {
	for _, prefix := range []string{"A ", "介绍 "} {
		old := prefix + "@user_a B @user_b C"
		var spans []HighlightSpan
		for i, token := range []string{"@user_a", "@user_b"} {
			at := strings.Index(old, token)
			start := utf8.RuneCountInString(old[:at])
			spans = append(spans, HighlightSpan{RuneStart: start, RuneEnd: start + len(token), ByteStart: at, ByteEnd: at + len(token), RefIndex: i})
		}
		p := ProjectInlinePills(old, spans)
		want := prefix + "@user_a @user_a D"
		if got, _, _ := p.DecodeDisplayEdit(prefix+"@user_a \u00a0@user_a\u00a0 D", -1, -1); got != want {
			t.Errorf("from %q got %q want %q", p.Display, got, want)
		}
	}
}

func TestDecodeAdjacentDuplicatePills(t *testing.T) {
	old := "甲[[名]][[名]] 乙"
	p := ProjectInlinePills(old, ComputeHighlightsWithOptions(old, nil, nil, true))
	if got, _, _ := p.DecodeDisplayEdit("开头 \u00a0[[名]]\u00a0 乙尾", -1, -1); got != "开头[[名]] 乙尾" {
		t.Errorf("from %q got %q", p.Display, got)
	}
}

func TestAttachmentLabelWrap(t *testing.T) {
	const label = "[File 1]"
	p := ProjectInlinePills(label, []HighlightSpan{{Kind: TriggerAttachment, RefIndex: 0, ByteEnd: len(label), RuneEnd: len(label)}})
	if strings.Contains(p.Display, " ") {
		t.Errorf("breakable attachment %q", p.Display)
	}
	for _, tail := range []string{"", "y"} {
		if got, _, _ := p.DecodeDisplayEdit("x"+p.Display+tail, 1, 1); got != "x"+label+tail {
			t.Errorf("edited canonical label %q", got)
		}
	}
}

func TestAttachmentBatchEdit(t *testing.T) {
	p := ProjectInlinePills("a [File 1] b", []HighlightSpan{{Kind: TriggerAttachment, ByteStart: 2, ByteEnd: 10, RuneStart: 2, RuneEnd: 10}})
	for _, tc := range []struct{ display, want string }{
		{"x \u00a0[File\u00a012]\u00a0 y", "x [File 12] y"},
		{"x \u00a0[File\u00a01\u00a0 y", "x [File 1 y"},
		{"x \u00a0File\u00a01]\u00a0 y", "x File 1] y"},
	} {
		if got, _, _ := p.DecodeDisplayEdit(tc.display, -1, -1); got != tc.want {
			t.Errorf("decoded %q as %q, want %q", tc.display, got, tc.want)
		}
	}
}

func FuzzAdjacentTouchingPillsProjection(f *testing.F) {
	f.Add("", "[Paste 1]", "[Paste 2]", "", " ")
	f.Add("", "[粘贴1]", "[粘贴2]", "", "中")
	f.Add("甲", "[Paste 1]", "[Paste 2]", "乙", "z")
	f.Add("a ", "[Paste 1]", "[Paste 2]", " b", " ")
	f.Add("[Paste 1]", "[Paste 2]", "[Paste 3]", "\n", "\u00a0")
	f.Fuzz(func(t *testing.T, left, tok1, tok2, right, ins string) {
		draft := left + tok1 + tok2 + right
		if tok1 == "" || tok2 == "" || len(draft) > 512 || len(ins) > 32 ||
			!utf8.ValidString(left) || !utf8.ValidString(tok1) || !utf8.ValidString(tok2) || !utf8.ValidString(right) || !utf8.ValidString(ins) {
			return
		}
		b1 := len(left)
		b2 := b1 + len(tok1)
		b3 := b2 + len(tok2)
		r1 := utf8.RuneCountInString(left)
		r2 := r1 + utf8.RuneCountInString(tok1)
		r3 := r2 + utf8.RuneCountInString(tok2)
		refs := []TrackedRef{
			{ID: "p1", Trigger: TriggerAttachment, Category: "paste", Token: tok1, ByteStart: b1, ByteEnd: b2, RuneStart: r1, RuneEnd: r2},
			{ID: "p2", Trigger: TriggerAttachment, Category: "paste", Token: tok2, ByteStart: b2, ByteEnd: b3, RuneStart: r2, RuneEnd: r3},
		}
		p := ProjectInlinePills(draft, ComputeHighlights(draft, refs, nil))
		canon := []rune(draft)
		for c := 0; c <= len(canon); c++ {
			if d := p.CanonToDisplay(c); p.DisplayToCanon(d) != c {
				t.Fatalf("canonical boundary %d failed to round-trip via %d (display=%q)", c, d, p.Display)
			}
		}
		disp := []rune(p.Display)
		for d := 1; d <= len(disp); d++ {
			if p.DisplayToCanon(d) < p.DisplayToCanon(d-1) {
				t.Fatalf("displayToCanon decreased at %d in %q", d, p.Display)
			}
		}
		if got := p.SliceCanonical(0, len(disp)); got != draft {
			t.Fatalf("SliceCanonical(all) = %q, want %q", got, draft)
		}
		// Insert at the touching boundary between tok1 and tok2.
		dMid := p.CanonToDisplay(r2)
		insRunes := []rune(ins)
		edited := string(disp[:dMid]) + ins + string(disp[dMid:])
		want := left + tok1 + ins + tok2 + right
		got, cs, ce := p.DecodeDisplayEditWithSelection(edited, dMid, dMid, dMid+len(insRunes), dMid+len(insRunes))
		if got != want || cs != r2+len(insRunes) || ce != r2+len(insRunes) {
			t.Fatalf("insert %q at touching boundary %d: got %q [%d,%d], want %q at %d", ins, dMid, got, cs, ce, want, r2+len(insRunes))
		}
	})
}

func TestAdjacentPasteSameDisplayProjectionAndDecode(t *testing.T) {
	tight := "[Paste 1][Paste 2]"
	tightRefs := ValidateRefs(tight, []TrackedRef{
		{ID: "p1", Trigger: TriggerAttachment, Category: "paste", Token: "[Paste 1]", ByteStart: 0, ByteEnd: 9},
		{ID: "p2", Trigger: TriggerAttachment, Category: "paste", Token: "[Paste 2]", ByteStart: 9, ByteEnd: 18},
	})
	tightProj := ProjectInlinePills(tight, ComputeHighlights(tight, tightRefs, nil))

	spaced := "[Paste 1] [Paste 2]"
	spacedRefs := ValidateRefs(spaced, []TrackedRef{
		{ID: "p1", Trigger: TriggerAttachment, Category: "paste", Token: "[Paste 1]", ByteStart: 0, ByteEnd: 9},
		{ID: "p2", Trigger: TriggerAttachment, Category: "paste", Token: "[Paste 2]", ByteStart: 10, ByteEnd: 19},
	})
	spacedProj := ProjectInlinePills(spaced, ComputeHighlights(spaced, spacedRefs, nil))

	wantDisplay := "\u00A0[Paste\u00A01]\u00A0 \u00A0[Paste\u00A02]\u00A0"
	if tightProj.Display != wantDisplay || spacedProj.Display != wantDisplay {
		t.Fatalf("displays tight=%q spaced=%q want=%q", tightProj.Display, spacedProj.Display, wantDisplay)
	}
	if !tightProj.IsPadAt(11) || spacedProj.IsPadAt(11) {
		t.Fatalf("outer gap pad flag mismatch: tight=%v spaced=%v", tightProj.IsPadAt(11), spacedProj.IsPadAt(11))
	}

	// Typing a literal space at the touching boundary decodes to the canonical spaced form.
	dMid := tightProj.CanonToDisplay(9)
	edited := string([]rune(tightProj.Display)[:dMid]) + " " + string([]rune(tightProj.Display)[dMid:])
	got, cs, ce := tightProj.DecodeDisplayEditWithSelection(edited, dMid, dMid, dMid+1, dMid+1)
	if got != spaced || cs != 10 || ce != 10 {
		t.Fatalf("decode space at boundary: got %q [%d,%d], want %q [10,10]", got, cs, ce, spaced)
	}
}
