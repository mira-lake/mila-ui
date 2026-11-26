package composercore

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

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
