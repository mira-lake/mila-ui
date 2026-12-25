package keyutil_test

import (
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
)

func TestKeyPart(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   string
		want string
	}{
		{"empty", "", ""},
		{"plain", "item-123", "item-123"},
		{"forty bytes", strings.Repeat("a", 40), strings.Repeat("a", 40)},
		{"long", strings.Repeat("a", 41), "~41-1u7irrloo5hr8"},
		{"tilde", "~", "~1-2o0owfe0uc23l"},
		{"pipe", "|", "~1-2o0ovnbt0ny2j"},
		{"control", "a\n", "~2-4po13cs60z3m"},
		{"unicode", "界面", "界面"},
		{"noncharacter", "\ufffd", "\ufffd"},
		{"invalid utf8", "\xff", "~1-2o0q9xatod5ym"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := keyutil.KeyPart(tc.id); got != tc.want {
				t.Errorf("KeyPart(%q) = %q, want %q", tc.id, got, tc.want)
			}
		})
	}
}

func TestSafeKey(t *testing.T) {
	for _, tc := range []struct {
		name        string
		prefix, raw string
		maxLen      int
		want        string
	}{
		{"plain", "row-", "abc", 48, "row-k-abc"},
		{"space", "row-", "a b", 48, "row-k-a b"},
		{"unicode bytes", "row-", "界面", 48, "row-k-界面"},
		{"empty", "row-", "", 48, "row-h-cbf29ce484222325"},
		{"control", "row-", "a\x01", 48, "row-h-089be307b544f397"},
		{"nul", "row-", "a\x00b", 48, "row-h-e5d29919042666b2"},
		{"newline", "row-", "a\nb", 48, "row-h-e5beb1190415e670"},
		{"carriage return", "row-", "a\rb", 48, "row-h-e5adb319040776a3"},
		{"braces", "row-", "a{b}", 48, "row-h-4bca13841ba939f8"},
		{"del", "row-", "a\x7f", 48, "row-h-089c4907b545a0e9"},
		{"default limit", "row-", strings.Repeat("a", 49), 48, "row-h-afdac8eb00353fdc"},
		{"custom limit", "row-", "abcd", 3, "row-h-fc179f83ee0724dd"},
		{"zero limit", "row-", "a", 0, "row-h-af63dc4c8601ec8c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := keyutil.SafeKeyMax(tc.prefix, tc.raw, tc.maxLen); got != tc.want {
				t.Errorf("SafeKeyMax(%q, %q, %d) = %q, want %q", tc.prefix, tc.raw, tc.maxLen, got, tc.want)
			}
		})
	}
	if got := keyutil.SafeKey("row-", "abc"); got != "row-k-abc" {
		t.Errorf("SafeKey default = %q", got)
	}
	if got := keyutil.SafeKey("row-", ""); got != "row-h-cbf29ce484222325" {
		t.Errorf("SafeKey empty = %q", got)
	}
}

func TestHashKey(t *testing.T) {
	if got, want := keyutil.HashKey("p-", "a", "bc"), "p-h-39c6949a7c839820"; got != want {
		t.Errorf("HashKey = %q, want %q", got, want)
	}
	if got, want := keyutil.HashKey("p-", "ab", "c"), "p-h-e3142816fb87d78e"; got != want {
		t.Errorf("HashKey = %q, want %q", got, want)
	}
	if keyutil.HashKey("p-", "a", "bc") == keyutil.HashKey("p-", "ab", "c") {
		t.Fatal("length framing allowed concatenation collision")
	}
	if keyutil.HashKey("p-", "a") != keyutil.HashKey("p-", "a") {
		t.Fatal("digest is not deterministic")
	}
	if got, want := keyutil.HashKey("p-", "a"), "p-h-d87d3df0da3a8a0b"; got != want {
		t.Errorf("single-part HashKey = %q, want %q", got, want)
	}
}

func TestOccurrencesKeepHostIdentitySeparateFromDisplay(t *testing.T) {
	id := "alpha-1\x00beta"
	counts := keyutil.Occurrences{}
	for i, want := range []keyutil.Indexed{
		{ID: id}, {}, {ID: "alpha"}, {ID: id, Index: 1}, {Index: 1},
	} {
		if got := counts.Next(want.ID); got != want {
			t.Fatalf("row %d: got %v, want %v", i, got, want)
		}
	}
	first := keyutil.Indexed{ID: id}
	second := counts.Next(id)
	if got, want := second.Label("field-"), keyutil.HashKey("field-", id)+"-2"; got != want {
		t.Fatalf("automation key %q, want %q", got, want)
	}
	if second.Label("field-") == first.Label("field-") || second.Label("field-") == second.Label("tag-") {
		t.Fatal("row occurrence or component prefix was lost")
	}
}

func TestOccurrenceKeySeparatesEmptyDuplicateAndEmbeddedNUL(t *testing.T) {
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, id := range []string{"x", "x", "x\x001", "0\x00x", "", ""} {
		k := keyutil.OccurrenceKey(counts, id)
		if seen[k] {
			t.Fatalf("OccurrenceKey collided on %q -> %q", id, k)
		}
		seen[k] = true
	}
}
