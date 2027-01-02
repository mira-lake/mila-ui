package designcore

import "testing"

func TestNormalizeFontStack(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		mono bool
		want string
	}{
		{"empty-ui", "", false, ""},
		{"whitespace-and-commas-ui", " , , \t \n ", false, ""},
		{"punctuation-only-ui", `';"'`, false, ""},
		{"single-family-appends-system-ui", "Newsreader", false, "Newsreader, system-ui"},
		{"sanitizes-quotes-semicolons-controls", `"Newsreader";, 'Georgia',` + "\x00\x07 serif", false, "Newsreader, Georgia, serif"},
		{"preserves-existing-generic-case", "Inter, SYSTEM-UI", false, "Inter, SYSTEM-UI"},
		{"recognizes-ui-serif-generic", "Literata, ui-serif", false, "Literata, ui-serif"},
		{"recognizes-monospace-in-non-mono", "JetBrains Mono, monospace", false, "JetBrains Mono, monospace"},
		{"empty-mono-falls-back-to-monospace", "", true, DefaultMonoFont},
		{"mono-strips-generics-and-appends-default", "JetBrains Mono, ui-monospace, sans-serif, monospace", true, "JetBrains Mono, monospace"},
		{"mono-sanitizes-quotes", `'Menlo'; "SF Mono"`, true, "Menlo SF Mono, monospace"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeFontStack(tc.raw, tc.mono)
			if got != tc.want {
				t.Fatalf("NormalizeFontStack(%q, %t) = %q, want %q", tc.raw, tc.mono, got, tc.want)
			}
			// Normalization must be idempotent.
			if again := NormalizeFontStack(got, tc.mono); again != got {
				t.Fatalf("NormalizeFontStack not idempotent: %q -> %q", got, again)
			}
		})
	}
}
