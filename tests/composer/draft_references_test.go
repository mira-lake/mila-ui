package composer_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestRestoredFileReferenceOwnsMetadataThroughDraftSlotSwitch(t *testing.T) {
	f, tt := setup(t, 680, 480, nil)
	click(t, tt, "Message composer")
	const text = "再看 @资料/📄.md"
	const token = "@资料/📄.md"
	input := []composer.Reference{{
		ID: "doc", Trigger: composer.TriggerMention, Token: token,
		RuneStart: 3, RuneEnd: 11, Meta: map[string]string{"revision": "original"},
	}}
	f.state.ReplaceDraftWithReferences(text, input)
	input[0].Meta["revision"] = "host edit"
	tt.Frame()
	tt.Type("。")
	if f.state.Text != text+"。" {
		t.Fatalf("typing at the restored caret produced %q", f.state.Text)
	}

	check := func(refs []composer.Reference) {
		t.Helper()
		if len(refs) != 1 || refs[0].ID != "doc" || refs[0].Token != token ||
			refs[0].RuneStart != 3 || refs[0].RuneEnd != 11 || refs[0].Meta["revision"] != "original" {
			t.Fatalf("restored file reference = %+v", refs)
		}
	}
	refs := f.state.References()
	check(refs)
	refs[0].Meta["revision"] = "snapshot edit"

	// Round-trip through slot 2 and back to slot 1: metadata stays owned and isolated.
	tt.Key(ui.Alt, ui.KeyDown)
	if f.state.DraftSlotIndex() != 1 || f.state.Text != "" || len(f.state.References()) != 0 {
		t.Fatalf("slot 2 leaked slot 1 state: idx=%d text=%q refs=%+v", f.state.DraftSlotIndex(), f.state.Text, f.state.References())
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if f.state.DraftSlotIndex() != 0 || f.state.Text != text+"。" {
		t.Fatalf("slot 1 restored %q", f.state.Text)
	}
	check(f.state.References())

	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 {
		t.Fatalf("submit count = %d, want 1", len(f.submits))
	}
	check(f.submits[0].References)
	f.submits[0].References[0].Meta["revision"] = "submit edit"
	if len(f.state.References()) != 0 {
		t.Fatalf("slot 1 did not clear after submit: %+v", f.state.References())
	}
}

func BenchmarkReplaceDraftWithSparseReferences(b *testing.B) {
	const token = "@📄"
	tokenRunes := utf8.RuneCountInString(token)
	for _, padding := range []int{4, 32768} {
		gap := " " + strings.Repeat("文", padding) + " "
		text := token + gap + token + gap + token
		step := tokenRunes + utf8.RuneCountInString(gap)
		var refs []composer.Reference
		for _, start := range []int{2 * step, step, 0} {
			refs = append(refs, composer.Reference{
				ID: fmt.Sprint(start), Trigger: composer.TriggerMention, Token: token,
				RuneStart: start, RuneEnd: start + tokenRunes,
			})
		}
		for _, test := range []struct {
			name string
			refs []composer.Reference
		}{
			{"first", refs[2:]}, {"last", refs[:1]}, {"reversed", refs},
		} {
			b.Run(fmt.Sprintf("gap%d/%s", padding, test.name), func(b *testing.B) {
				want := slices.Clone(test.refs)
				slices.Reverse(want)
				benchmarkReferenceRestore(b, text, test.refs, want)
			})
		}
	}
}

func BenchmarkReplaceDraftWithDenseReferences(b *testing.B) {
	const token = "@文"
	const unit = token + " "
	step := utf8.RuneCountInString(unit)
	for _, count := range []int{16, 256, 4096} {
		text := strings.Repeat(unit, count)
		want := make([]composer.Reference, count)
		var overlaps []composer.Reference
		for i := range want {
			ref := composer.Reference{
				ID: fmt.Sprint(i), Trigger: composer.TriggerMention, Token: token,
				RuneStart: i * step, RuneEnd: (i+1)*step - 1,
			}
			want[i] = ref
			if i+1 < count {
				pair := ref
				pair.Token, pair.RuneEnd = unit+token, ref.RuneEnd+step
				overlaps = append(overlaps, pair)
			}
			duplicate := ref
			duplicate.ID += "-duplicate"
			overlaps = append(overlaps, ref, duplicate)
		}
		reversed := slices.Clone(want)
		slices.Reverse(reversed)
		for _, test := range []struct {
			name string
			refs []composer.Reference
		}{
			{"ordered", want}, {"reversed", reversed}, {"overlaps", overlaps},
		} {
			b.Run(fmt.Sprintf("refs%d/%s", count, test.name), func(b *testing.B) {
				benchmarkReferenceRestore(b, text, test.refs, want)
			})
		}
	}
}

func benchmarkReferenceRestore(b *testing.B, text string, refs, want []composer.Reference) {
	b.Helper()
	state := composer.NewState()
	state.ReplaceDraftWithReferences(text, refs)
	got := state.References()
	if len(got) != len(want) {
		b.Fatalf("restored %d references, want %d", len(got), len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			b.Fatalf("reference %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		state.ReplaceDraftWithReferences(text, refs)
	}
}
