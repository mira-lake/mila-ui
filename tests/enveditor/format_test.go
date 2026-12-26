package enveditor_test

import (
	"errors"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"reflect"
	"testing"
)

func TestLiteralEnvGrammar(t *testing.T) {
	text := "# public settings\r\nexport URL = https://example.com/a?x=y#part # comment\r\nEMPTY=\r\nSINGLE='a # b = \"c\"\n尾'\nDOUBLE=\"a\\n\\r\\t\\\"\\\\\\$HOME\"\nLITERAL=$(command)\n"
	want := []enveditor.Pair{{Key: "URL", Value: "https://example.com/a?x=y#part"}, {Key: "EMPTY"}, {Key: "SINGLE", Value: "a # b = \"c\"\n尾"}, {Key: "DOUBLE", Value: "a\n\r\t\"\\$HOME"}, {Key: "LITERAL", Value: "$(command)"}}
	got, err := enveditor.Parse(text)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse = %#v, %v; want %#v", got, err, want)
	}
	out, err := enveditor.Format(got)
	if err != nil {
		t.Fatal(err)
	}
	again, err := enveditor.Parse(out)
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatalf("round trip = %#v, %v", again, err)
	}
}
func TestRejectWholeImportWithLocation(t *testing.T) {
	for _, tc := range []struct {
		text, code string
		line       int
	}{
		{"OK=1\nnot an assignment", "assignment", 2}, {"OK=1\n3BAD=x", "name", 2},
		{"A=1\nA=2", "duplicate", 2}, {"OK=1\nA=\"unfinished", "unclosed", 2},
		{"A=\"x\" garbage", "trailing", 1}, {`A="bad\q"`, "escape", 1},
		{`A=unquoted\path`, "quote", 1}, {"A=x\x00", "text", 1},
	} {
		got, err := enveditor.Parse(tc.text)
		var p *enveditor.Problem
		if got != nil || !errors.As(err, &p) || p.Code != tc.code || p.Line != tc.line || p.Column < 1 {
			t.Errorf("Parse(%q) = %#v, %v", tc.text, got, err)
		}
	}
}
func TestExportNeverDropsDrafts(t *testing.T) {
	for _, values := range [][]enveditor.Pair{{{Key: "", Value: "draft"}}, {{Key: "A"}, {Key: "A", Value: "second"}}, {{Key: "A", Value: "\x00"}}, {{Key: "3BAD"}}} {
		if out, err := enveditor.Format(values); err == nil || out != "" {
			t.Errorf("invalid export succeeded: %q %v", out, err)
		}
	}
}
func FuzzLiteralRoundTrip(f *testing.F) {
	for _, value := range []string{"", "a=b#c", "\"\\$HOME\n\r\t", "中文🙂"} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		values := []enveditor.Pair{{Key: "VALUE", Value: value}}
		text, err := enveditor.Format(values)
		if err != nil {
			return
		}
		got, err := enveditor.Parse(text)
		if err != nil || !reflect.DeepEqual(got, values) {
			t.Fatalf("round trip %#v -> %q -> %#v (%v)", values, text, got, err)
		}
	})
}

func TestUnsupportedTextReportsActualUnicodeLocation(t *testing.T) {
	for _, tc := range []struct {
		text         string
		line, column int
	}{
		{"GOOD=first\nSECOND=good\nTHIRD=bad\x00", 3, 10},
		{"GOOD=ok\r\n# 中文🙂\r\nVALUE=前缀\x00", 3, 9},
		{"GOOD=ok\nVALUE=中文\xff", 2, 9},
		{"# comment\nA=\"中文\x7f\"", 2, 6},
	} {
		got, err := enveditor.Parse(tc.text)
		var p *enveditor.Problem
		if got != nil || !errors.As(err, &p) || p.Code != "text" || p.Line != tc.line || p.Column != tc.column {
			t.Errorf("Parse(%q)=%+v, %v; want %d:%d", tc.text, got, err, tc.line, tc.column)
		}
	}
	if _, err := enveditor.Parse("TEXT=\"中文�\"\n"); err != nil {
		t.Fatalf("valid replacement character rejected: %v", err)
	}
}

func TestEnvParseReportsNameAfterExportPrefix(t *testing.T) {
	const text = "A=中文\r\n  export \t数字=value"
	parsed, err := enveditor.Parse(text)
	var problem *enveditor.Problem
	if parsed != nil || !errors.As(err, &problem) || problem.Code != "name" || problem.Line != 2 || problem.Column != 11 {
		t.Fatalf("Parse(%q) returned %+v, %v; want name at 2:11", text, parsed, err)
	}
}

func TestEnvParseHashAfterEqualsAndC1Controls(t *testing.T) {
	got, err := enveditor.Parse("COLOR=#ff0088\n")
	if err != nil || len(got) != 1 || got[0].Key != "COLOR" || got[0].Value != "#ff0088" {
		t.Fatalf("Parse hash after equals = %#v, %v", got, err)
	}
	for _, bad := range []string{"A=x\u0080", "A=x\u0085", "A=x\u009f"} {
		if pairs, err := enveditor.Parse(bad); pairs != nil || err == nil {
			t.Errorf("Parse(%q) accepted C1 control: %#v", bad, pairs)
		}
	}
}
