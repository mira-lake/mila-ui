package envcore_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/mira-lake/mila-ui/internal/uikernel/envcore"
)

func TestValidNameAndProblemError(t *testing.T) {
	for _, valid := range []string{"A", "_", "_0", "APP_URL", "a1_B2"} {
		if !envcore.ValidName(valid) {
			t.Errorf("ValidName(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []string{"", "0ABC", "A-B", "A B", "中文", "A=B"} {
		if envcore.ValidName(invalid) {
			t.Errorf("ValidName(%q) = true, want false", invalid)
		}
	}

	lineProb := &envcore.Problem{Line: 2, Column: 5, Code: "name", Key: "3BAD"}
	if got := lineProb.Error(); got != "line 2, column 5: name" {
		t.Fatalf("line Problem.Error() = %q", got)
	}
	rowProb := &envcore.Problem{Row: 3, Code: "duplicate", Key: "FOO"}
	if got := rowProb.Error(); got != "row 3: duplicate" {
		t.Fatalf("row Problem.Error() = %q", got)
	}

	labelCases := map[string]string{
		"name":      "NameError",
		"duplicate": "DuplicateError",
		"text":      "TextError",
		"conflict":  "ConflictError",
		"unclosed":  "UnclosedError",
		"escape":    "EscapeError",
		"trailing":  "TrailingError",
		"unknown":   "SyntaxError",
	}
	for code, want := range labelCases {
		if got := envcore.ProblemLabelKey(code); got != want {
			t.Errorf("ProblemLabelKey(%q) = %q, want %q", code, got, want)
		}
	}
}

func TestParseFormatRoundTripAndEscapes(t *testing.T) {
	text := "# header comment\r\n" +
		"\r\n" +
		"export URL = https://example.com/a?x=y#frag # inline comment\r\n" +
		"  export\tPLAIN=hello   \t\r\n" +
		"EMPTY=\r\n" +
		"COMMENT_ONLY = # nothing here\n" +
		"SINGLE='a # b = \"c\"\n尾' # trailing comment\n" +
		"DOUBLE=\"a\\n\\r\\t\\\"\\\\\\$HOME\"  \n" +
		"LITERAL=$(whoami)\n" +
		"UTF8=\"中文🙂\""
	want := []envcore.Pair{
		{Key: "URL", Value: "https://example.com/a?x=y#frag"},
		{Key: "PLAIN", Value: "hello"},
		{Key: "EMPTY", Value: ""},
		{Key: "COMMENT_ONLY", Value: ""},
		{Key: "SINGLE", Value: "a # b = \"c\"\n尾"},
		{Key: "DOUBLE", Value: "a\n\r\t\"\\$HOME"},
		{Key: "LITERAL", Value: "$(whoami)"},
		{Key: "UTF8", Value: "中文🙂"},
	}
	got, err := envcore.Parse(text)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Parse = %#v\nwant  = %#v", got, want)
	}

	formatted, err := envcore.Format(got)
	if err != nil {
		t.Fatalf("Format failed: %v", err)
	}
	again, err := envcore.Parse(formatted)
	if err != nil || !slices.Equal(again, want) {
		t.Fatalf("round-trip = %#v, %v", again, err)
	}

	// Empty and comment-only input parses cleanly to nil.
	empty, err := envcore.Parse("  # only comments\n  \t  ")
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty Parse = %#v, %v", empty, err)
	}
}

func TestParseErrorsAndUnicodeLocations(t *testing.T) {
	cases := []struct {
		text         string
		code         string
		line, column int
	}{
		{"OK=1\nnot an assignment", "assignment", 2, 1},
		{"A=中文\r\n  export \t数字=value", "name", 2, 11},
		{"A=1\nA=2", "duplicate", 2, 1},
		{"A=\"unclosed", "unclosed", 1, 12},
		{"A='unclosed\nline2", "unclosed", 2, 6},
		{"A=\"x\" trailing", "trailing", 1, 7},
		{`A="bad\q"`, "escape", 1, 8},
		{`A="dangling\`, "escape", 1, 13},
		{`A=unquoted\slash`, "quote", 1, 11},
		{`A=unquoted"quote`, "quote", 1, 11},
		{`A=unquoted'quote`, "quote", 1, 11},
		{"A=bare\rcr", "quote", 1, 7},
		{"GOOD=ok\r\n# 中文🙂\r\nVALUE=前缀\x00", "text", 3, 9},
		{"GOOD=ok\nVALUE=中文\xff", "text", 2, 9},
		{"# comment\nA=\"中文\x7f\"", "text", 2, 6},
	}
	for _, tc := range cases {
		got, err := envcore.Parse(tc.text)
		var p *envcore.Problem
		if got != nil || !errors.As(err, &p) || p.Code != tc.code || p.Line != tc.line || p.Column != tc.column {
			t.Errorf("Parse(%q) = %#v, %v; want %s at %d:%d", tc.text, got, err, tc.code, tc.line, tc.column)
		}
	}
}

func TestValidateAndFormat(t *testing.T) {
	pairs := []envcore.Pair{
		{Key: "API_SECRET", Value: "s3cr3t"},
		{Key: "EMPTY_OK", Value: ""},
		{Key: "", Value: "draft"},
		{Key: "DUP", Value: "1"},
		{Key: "DUP", Value: "2"},
		{Key: "BAD_VAL", Value: "has\x00nul"},
		{Key: "PLAIN", Value: "ok"},
	}

	problems := envcore.Validate(pairs)
	wantProblems := []envcore.Problem{
		{Row: 3, Code: "name", Key: ""},
		{Row: 4, Code: "duplicate", Key: "DUP"},
		{Row: 5, Code: "duplicate", Key: "DUP"},
		{Row: 6, Code: "text", Key: "BAD_VAL"},
	}
	if !slices.Equal(problems, wantProblems) {
		t.Fatalf("Validate = %+v, want %+v", problems, wantProblems)
	}

	if out, err := envcore.Format(pairs); err == nil || out != "" {
		t.Fatalf("Format succeeded on invalid pairs: %q %v", out, err)
	}
}

func TestParseHashDirectlyAfterEqualsAndInlineComments(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []envcore.Pair
	}{
		{
			name: "hash immediately after equals",
			text: "COLOR=#ff0088\n",
			want: []envcore.Pair{{Key: "COLOR", Value: "#ff0088"}},
		},
		{
			name: "hash immediately after equals with inline comment",
			text: "COLOR=#ff0088 # accent\n",
			want: []envcore.Pair{{Key: "COLOR", Value: "#ff0088"}},
		},
		{
			name: "space before hash starts comment",
			text: "COLOR= # comment\n",
			want: []envcore.Pair{{Key: "COLOR", Value: ""}},
		},
		{
			name: "tab before hash starts comment",
			text: "COLOR=\t# comment\n",
			want: []envcore.Pair{{Key: "COLOR", Value: ""}},
		},
		{
			name: "hash inside value without preceding whitespace",
			text: "A=a#b\n",
			want: []envcore.Pair{{Key: "A", Value: "a#b"}},
		},
		{
			name: "hash after value with space",
			text: "A=a #b\n",
			want: []envcore.Pair{{Key: "A", Value: "a"}},
		},
		{
			name: "full line comment",
			text: "  # full comment\nCOLOR=#112233\n",
			want: []envcore.Pair{{Key: "COLOR", Value: "#112233"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := envcore.Parse(tc.text)
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", tc.text, err)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("Parse(%q) = %#v, want %#v", tc.text, got, tc.want)
			}
		})
	}
}

func TestValidTextRejectsC1Controls(t *testing.T) {
	for _, tc := range []struct {
		name   string
		text   string
		line   int
		column int
	}{
		{name: "DEL", text: "A=中文\x7f", line: 1, column: 5},
		{name: "U+0080", text: "A=中文\u0080", line: 1, column: 5},
		{name: "NEL U+0085", text: "A=1\nB=前缀\u0085x", line: 2, column: 5},
		{name: "U+009F", text: "A=\"🙂\u009f\"", line: 1, column: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if envcore.ValidText(tc.text) {
				t.Fatalf("ValidText(%q) = true, want false", tc.text)
			}
			line, col := envcore.InvalidTextLocation(tc.text)
			if line != tc.line || col != tc.column {
				t.Fatalf("InvalidTextLocation(%q) = (%d, %d), want (%d, %d)", tc.text, line, col, tc.line, tc.column)
			}
			got, err := envcore.Parse(tc.text)
			var p *envcore.Problem
			if got != nil || !errors.As(err, &p) || p.Code != "text" || p.Line != tc.line || p.Column != tc.column {
				t.Fatalf("Parse(%q) = %#v, %v; want text at %d:%d", tc.text, got, err, tc.line, tc.column)
			}
		})
	}

	// U+00A0 (non-breaking space) is not a control character and must be accepted.
	if !envcore.ValidText("a\u00a0b") {
		t.Fatal("ValidText rejected U+00A0")
	}
	pairs, err := envcore.Parse("NBSP=a\u00a0b\n")
	if err != nil || len(pairs) != 1 || pairs[0].Value != "a\u00a0b" {
		t.Fatalf("Parse with U+00A0 = %#v, %v", pairs, err)
	}
	issues := envcore.Validate([]envcore.Pair{{Key: "BAD", Value: "x\u0085y"}})
	if len(issues) != 1 || issues[0].Code != "text" {
		t.Fatalf("Validate C1 control = %+v, want text issue", issues)
	}
}

func TestParseDetachesShortFieldsFromLargeInput(t *testing.T) {
	aliases := func(sub, full string) bool {
		if len(sub) == 0 || len(full) == 0 {
			return false
		}
		base := uintptr(unsafe.Pointer(unsafe.StringData(full)))
		ptr := uintptr(unsafe.Pointer(unsafe.StringData(sub)))
		return ptr >= base && ptr < base+uintptr(len(full))
	}

	padding := "# " + strings.Repeat("x", 256*1024) + "\n"

	t.Run("unquoted pair with large comment", func(t *testing.T) {
		input := "A=1\n" + padding
		pairs, err := envcore.Parse(input)
		if err != nil || len(pairs) != 1 {
			t.Fatalf("Parse failed: %#v, %v", pairs, err)
		}
		if aliases(pairs[0].Key, input) || aliases(pairs[0].Value, input) {
			t.Fatal("short pair retained backing memory of large input")
		}
	})

	t.Run("quoted pair with large comment", func(t *testing.T) {
		input := "A=\"ok\"\n" + padding
		pairs, err := envcore.Parse(input)
		if err != nil || len(pairs) != 1 {
			t.Fatalf("Parse failed: %#v, %v", pairs, err)
		}
		if aliases(pairs[0].Key, input) {
			t.Fatal("short key retained backing memory of large input")
		}
	})

	t.Run("large quoted value with sibling short pair", func(t *testing.T) {
		input := "BIG=\"" + strings.Repeat("a", 256*1024) + "\"\nSHORT=2\n"
		pairs, err := envcore.Parse(input)
		if err != nil || len(pairs) != 2 {
			t.Fatalf("Parse failed: %#v, %v", pairs, err)
		}
		if aliases(pairs[0].Key, input) || aliases(pairs[1].Key, input) || aliases(pairs[1].Value, input) {
			t.Fatal("short fields retained backing memory of large quoted input")
		}
	})

	t.Run("problem key detached on duplicate and invalid name", func(t *testing.T) {
		for _, input := range []string{
			"A=1\nA=2\n" + padding,
			"3BAD=1\n" + padding,
		} {
			_, err := envcore.Parse(input)
			var p *envcore.Problem
			if !errors.As(err, &p) || p.Key == "" {
				t.Fatalf("expected Problem with key, got %v", err)
			}
			if aliases(p.Key, input) {
				t.Fatalf("Problem.Key %q retained backing memory of large input", p.Key)
			}
		}
	})
}

func BenchmarkParseTypicalSmallEnv(b *testing.B) {
	input := "APP_URL=https://example.com\nREGION=eu-west\nLOG_LEVEL=info\nPORT=8080\nCOLOR=#ff0088\n"
	b.ReportAllocs()
	for range b.N {
		pairs, err := envcore.Parse(input)
		if err != nil || len(pairs) != 5 {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseLargeCommentSinglePair(b *testing.B) {
	input := "A=1\n# " + strings.Repeat("x", 256*1024) + "\n"
	b.ReportAllocs()
	for range b.N {
		pairs, err := envcore.Parse(input)
		if err != nil || len(pairs) != 1 {
			b.Fatal(err)
		}
	}
}
