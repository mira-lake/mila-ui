package composercore

import (
	"math"
	"reflect"
	"slices"
	"testing"
	"unicode/utf8"
)

func FuzzReferenceTriggerEdit(f *testing.F) {
	f.Add("看 @f:文件:2", 2, 7, 4)
	f.Add("@C:\\work", 6, -2, 2)
	f.Add("👩‍💻 #a #a", 0, 3, 7)
	f.Fuzz(func(t *testing.T, text string, a, b, caret int) {
		if len(text) > 512 || !utf8.ValidString(text) {
			return
		}
		lo, _ := runeToByteOffset(text, min(a, b))
		hi, last := runeToByteOffset(text, max(a, b))
		meta := map[string]string{"source": "input"}
		refs := []TrackedRef{
			{Token: text[lo:hi], ByteStart: a, ByteEnd: b, Trigger: TriggerAttachment, Meta: meta},
			{Token: text[hi:], RuneStart: last, RuneEnd: math.MaxInt, Trigger: TriggerAttachment, Meta: meta},
			{Token: text[:hi], ByteEnd: hi, Trigger: TriggerAttachment, Meta: meta},
		}
		valid := ValidateRefs(text, refs)
		again := ValidateRefs(text, valid)
		if !slices.EqualFunc(valid, again, func(a, b TrackedRef) bool { return reflect.DeepEqual(a, b) }) {
			t.Fatalf("validation changed on second pass: %+v -> %+v", valid, again)
		}
		prev := 0
		for _, r := range valid {
			if r.ByteStart < prev || r.ByteEnd <= r.ByteStart || text[r.ByteStart:r.ByteEnd] != r.Token ||
				r.RuneStart != utf8.RuneCountInString(text[:r.ByteStart]) || r.RuneEnd != utf8.RuneCountInString(text[:r.ByteEnd]) {
				t.Fatalf("invalid accepted span %+v in %q", r, text)
			}
			if r.Meta["source"] != "input" {
				t.Fatal("accepted references share metadata")
			}
			r.Meta["source"] = "output"
			prev = r.ByteEnd
		}
		if meta["source"] != "input" {
			t.Fatal("validation exposed the input metadata")
		}
		if tr, ok := (*Parser)(nil).ParseTriggerWithRefs(text, caret, nil); ok {
			if !ValidateTrigger(text, tr) || !isUTF8Boundary(text, tr.ReplaceByteEnd) ||
				tr.ReplaceRuneEnd != utf8.RuneCountInString(text[:tr.ReplaceByteEnd]) {
				t.Fatalf("invalid replacement in %q at %d: %+v", text, caret, tr)
			}
		}
	})
}

func TestValidateRefsOrdersMixedSpans(t *testing.T) {
	const text = "📎文e\u0301稿"
	meta := map[string]string{"source": "draft"}
	first := TrackedRef{ID: "first", Trigger: TriggerAttachment, Token: "📎文", ByteStart: 9, ByteEnd: 1, RuneStart: math.MinInt, RuneEnd: 2, Meta: meta}
	middle := TrackedRef{ID: "middle", Trigger: TriggerAttachment, Token: "e\u0301", ByteStart: 7, ByteEnd: 10, RuneEnd: 1, Meta: meta}
	last := TrackedRef{ID: "last", Trigger: TriggerAttachment, Token: "稿", RuneStart: 4, RuneEnd: math.MaxInt}
	refs := []TrackedRef{
		last,
		{ID: "longer", Trigger: TriggerAttachment, Token: "📎文e", RuneEnd: 3},
		{ID: "crossing", Trigger: TriggerAttachment, Token: "文e\u0301", ByteStart: 4, ByteEnd: 10},
		{ID: "inside-word", Trigger: TriggerMention, Token: middle.Token, RuneStart: 2, RuneEnd: 4},
		middle, first,
		{ID: "duplicate", Trigger: TriggerAttachment, Token: first.Token, ByteEnd: 7},
	}
	input := slices.Clone(refs)
	got := ValidateRefs(text, refs)
	first.ByteStart, first.ByteEnd, first.RuneStart = 0, 7, 0
	middle.RuneStart, middle.RuneEnd = 2, 4
	last.ByteStart, last.ByteEnd, last.RuneEnd = 10, len(text), 5
	want := []TrackedRef{first, middle, last}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ValidateRefs(%q) = %+v, want %+v", text, got, want)
	}
	if !reflect.DeepEqual(refs, input) {
		t.Fatalf("input references changed: %+v", refs)
	}
	got[0].Meta["source"] = "edited"
	if meta["source"] != "draft" || got[1].Meta["source"] != "draft" {
		t.Fatalf("returned references share metadata: input %v, middle %v", meta, got[1].Meta)
	}
}

func TestValidateRefsRejectsInvalidOffsets(t *testing.T) {
	const text = "文📎"
	for _, ref := range []TrackedRef{
		{Token: text[1:3], ByteStart: 1, ByteEnd: 3},
		{Token: text[:4], ByteEnd: 4},
		{Token: "文", ByteStart: -1, ByteEnd: 3, RuneEnd: 1},
		{Token: text, ByteEnd: len(text) + 1, RuneEnd: 2},
		{Token: "文", RuneStart: math.MinInt, RuneEnd: -1},
		{Token: "文", RuneStart: 2, RuneEnd: math.MaxInt},
		{Token: "文", RuneStart: 1, RuneEnd: 1},
		{Token: "文", RuneStart: 1, RuneEnd: 0},
		{Token: "", RuneEnd: 1},
	} {
		ref.Trigger = TriggerAttachment
		if got := ValidateRefs(text, []TrackedRef{ref}); len(got) != 0 {
			t.Errorf("accepted invalid span %+v as %+v", ref, got)
		}
	}
}

func TestValidateRefsCountsMalformedUTF8(t *testing.T) {
	const text = "\x80界 \x80\xff"
	got := ValidateRefs(text, []TrackedRef{
		{Token: "\xff", Trigger: TriggerAttachment, RuneStart: 4, RuneEnd: 5},
		{Token: "\x80", Trigger: TriggerAttachment, RuneStart: 3, RuneEnd: 4},
		{Token: "\x80界", Trigger: TriggerAttachment, ByteEnd: 4},
	})
	want := []TrackedRef{
		{Token: "\x80界", Trigger: TriggerAttachment, RuneEnd: 2, ByteEnd: 4},
		{Token: "\xff", Trigger: TriggerAttachment, RuneStart: 4, RuneEnd: 5, ByteStart: 6, ByteEnd: 7},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ValidateRefs(%q) = %+v, want %+v", text, got, want)
	}
}

func TestReconcileRefsAfterEditResolvesOldSpans(t *testing.T) {
	const before = "📎 #名 中 @📄"
	const after = "📎 #名 一段话 @📄"
	first := TrackedRef{Token: "#名", Trigger: TriggerEntity, ByteStart: len("📎 "), ByteEnd: len("📎 #名")}
	last := TrackedRef{Token: "@📄", Trigger: TriggerMention, RuneStart: 7, RuneEnd: math.MaxInt}
	got := ReconcileRefsAfterEdit(before, after, -1, []TrackedRef{
		last, {Token: "中", Trigger: TriggerAttachment, RuneStart: 5, RuneEnd: 6}, first,
	})
	first.RuneStart, first.RuneEnd = 2, 4
	last.RuneStart, last.RuneEnd = 9, 11
	last.ByteStart, last.ByteEnd = len("📎 #名 一段话 "), len(after)
	if want := []TrackedRef{first, last}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after edit = %+v, want %+v", got, want)
	}
}

func TestReconcileRefsAfterEditTailFastPath(t *testing.T) {
	t.Run("utf8_and_duplicate_tokens_tail_edit_zero_allocs", func(t *testing.T) {
		base := "前缀 🚀 #same #same 📎 "
		prev := ValidateRefs(base, []TrackedRef{
			{ID: "a", Trigger: TriggerEntity, Token: "#same", ByteStart: len("前缀 🚀 "), ByteEnd: len("前缀 🚀 #same"), Meta: map[string]string{"id": "a"}},
			{ID: "b", Trigger: TriggerEntity, Token: "#same", ByteStart: len("前缀 🚀 #same "), ByteEnd: len("前缀 🚀 #same #same"), Meta: map[string]string{"id": "b"}},
		})
		if len(prev) != 2 {
			t.Fatalf("setup refs = %+v", prev)
		}
		oldText := base + "甲"
		newText := base + "乙"
		got := ReconcileRefsAfterEdit(oldText, newText, -1, prev)
		if !reflect.DeepEqual(got, prev) {
			t.Fatalf("got %+v, want %+v", got, prev)
		}
		if allocs := testing.AllocsPerRun(50, func() {
			out := ReconcileRefsAfterEdit(oldText, newText, -1, prev)
			if len(out) != 2 {
				t.Fatal("unexpected drop")
			}
		}); allocs != 0 {
			t.Fatalf("tail edit allocs = %.0f, want 0", allocs)
		}
	})

	t.Run("adjacent_boundary_invalidation_vs_preservation", func(t *testing.T) {
		mention := ValidateRefs("@file.go", []TrackedRef{
			{ID: "f", Trigger: TriggerMention, Token: "@file.go", ByteStart: 0, ByteEnd: len("@file.go")},
		})
		// Appending an identifier rune directly after "@file.go" breaks the trailing boundary.
		if got := ReconcileRefsAfterEdit("@file.go", "@file.gox", -1, mention); len(got) != 0 {
			t.Fatalf("expected drop on @file.go -> @file.gox, got %+v", got)
		}
		// Appending "bak" after a sentence period breaks the period-trailing boundary rule.
		mentionDot := ValidateRefs("@file.go.", []TrackedRef{
			{ID: "f", Trigger: TriggerMention, Token: "@file.go", ByteStart: 0, ByteEnd: len("@file.go")},
		})
		if got := ReconcileRefsAfterEdit("@file.go.", "@file.go.bak", -1, mentionDot); len(got) != 0 {
			t.Fatalf("expected drop on @file.go. -> @file.go.bak, got %+v", got)
		}
		// Appending punctuation keeps a valid trailing boundary with zero allocations.
		if got := ReconcileRefsAfterEdit("@file.go", "@file.go!", -1, mention); !reflect.DeepEqual(got, mention) {
			t.Fatalf("@file.go -> @file.go! = %+v, want %+v", got, mention)
		}
		if allocs := testing.AllocsPerRun(50, func() {
			if len(ReconcileRefsAfterEdit("@file.go", "@file.go!", -1, mention)) != 1 {
				t.Fatal("unexpected drop")
			}
		}); allocs != 0 {
			t.Fatalf("adjacent punct allocs = %.0f, want 0", allocs)
		}
		// TriggerAttachment does not depend on trailing punctuation.
		att := ValidateRefs("[x]", []TrackedRef{
			{ID: "att", Trigger: TriggerAttachment, Token: "[x]", ByteStart: 0, ByteEnd: 3},
		})
		if got := ReconcileRefsAfterEdit("[x]", "[x]a", -1, att); !reflect.DeepEqual(got, att) {
			t.Fatalf("[x] -> [x]a = %+v, want %+v", got, att)
		}
	})

	t.Run("capacity_capped_tail_view_isolates_append", func(t *testing.T) {
		base := "@a @b "
		validated := ValidateRefs(base, []TrackedRef{
			{ID: "a", Trigger: TriggerMention, Token: "@a", ByteStart: 0, ByteEnd: 2},
			{ID: "b", Trigger: TriggerMention, Token: "@b", ByteStart: 3, ByteEnd: 5},
		})
		backing := make([]TrackedRef, 2, 4)
		copy(backing, validated)
		sentinel := TrackedRef{ID: "sentinel", Token: "@sentinel"}
		backing = backing[:3]
		backing[2] = sentinel
		prev := backing[:2] // len=2, cap=4 with sentinel at index 2

		got := ReconcileRefsAfterEdit(base+"1", base+"2", -1, prev)
		if cap(got) != len(got) {
			t.Fatalf("cap(got) = %d, want len(got) = %d", cap(got), len(got))
		}
		appended := append(got, TrackedRef{ID: "c", Token: "@c"})
		if len(appended) != 3 || backing[2].ID != "sentinel" {
			t.Fatalf("append overwrote prev spare capacity: backing[2]=%+v", backing[2])
		}
	})

	t.Run("unsorted_or_rune_only_prev_falls_back_to_validate", func(t *testing.T) {
		oldText := "@a @b tail1"
		newText := "@a @b tail2"
		prev := []TrackedRef{
			{ID: "b", Trigger: TriggerMention, Token: "@b", RuneStart: 3, RuneEnd: 5},
			{ID: "a", Trigger: TriggerMention, Token: "@a", RuneStart: 0, RuneEnd: 2},
		}
		got := ReconcileRefsAfterEdit(oldText, newText, -1, prev)
		if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" || got[0].ByteEnd != 2 || got[1].ByteStart != 3 {
			t.Fatalf("unsorted rune-only fallback = %+v", got)
		}
	})
}
