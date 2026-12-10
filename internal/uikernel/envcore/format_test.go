package envcore_test

import (
	"errors"
	"slices"
	"testing"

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

func TestValidateFormatAndDiagnose(t *testing.T) {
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

	diags := envcore.Diagnose(pairs)
	wantDiags := []envcore.Diagnostic{
		{Row: 1, Severity: envcore.SeverityWarning, Code: "sensitive", Key: "API_SECRET"},
		{Row: 2, Severity: envcore.SeverityWarning, Code: "empty_value", Key: "EMPTY_OK"},
		{Row: 3, Severity: envcore.SeverityError, Code: "name", Key: ""},
		{Row: 4, Severity: envcore.SeverityError, Code: "duplicate", Key: "DUP"},
		{Row: 5, Severity: envcore.SeverityError, Code: "duplicate", Key: "DUP"},
		{Row: 6, Severity: envcore.SeverityError, Code: "text", Key: "BAD_VAL"},
	}
	if !slices.Equal(diags, wantDiags) {
		t.Fatalf("Diagnose = %+v, want %+v", diags, wantDiags)
	}

	if envcore.IsSensitiveKey("") || envcore.IsSensitiveKey("APP_ENV") || !envcore.IsSensitiveKey("db_password") || !envcore.IsSensitiveKey("GITHUB_TOKEN") {
		t.Fatal("IsSensitiveKey mismatch")
	}
}
