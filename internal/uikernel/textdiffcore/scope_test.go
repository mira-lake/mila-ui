package textdiffcore

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFindEnclosingScope(t *testing.T) {
	cases := []struct {
		name       string
		src        string
		beforeLine int
		want       string
	}{
		{
			name:       "empty input",
			src:        "",
			beforeLine: 0,
			want:       "",
		},
		{
			name:       "beforeLine zero or negative",
			src:        "func main() {\n\tx := 1\n}\n",
			beforeLine: 0,
			want:       "",
		},
		{
			name: "go function skips indented body and control blocks",
			src: strings.Join([]string{
				"package demo",
				"",
				"func alpha() int {",
				"\treturn 1",
				"}",
				"",
				"func (s *Store) Compute(x int) int {",
				"\tif x > 0 {",
				"\t\tx++",
				"\t}",
				"\t// local note",
				"\treturn x",
				"}",
			}, "\n"),
			beforeLine: 11,
			want:       "func (s *Store) Compute(x int) int {",
		},
		{
			name: "go immediately after header line",
			src: strings.Join([]string{
				"func start() {",
				"\twork()",
				"}",
			}, "\n"),
			beforeLine: 1,
			want:       "func start() {",
		},
		{
			name: "go closed function does not enclose following top-level code",
			src: strings.Join([]string{
				"func closed() {",
				"\treturn",
				"}",
				"",
				"var next = 1",
			}, "\n"),
			beforeLine: 4,
			want:       "",
		},
		{
			name: "go multiline signature",
			src: strings.Join([]string{
				"func RenderPanel(",
				"\twidth int,",
				"\theight int,",
				") error {",
				"\treturn nil",
				"}",
			}, "\n"),
			beforeLine: 5,
			want:       "func RenderPanel(",
		},
		{
			name: "go composite type struct",
			src: strings.Join([]string{
				"type Options struct {",
				"\tTitle string",
				"\tHeight float32",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       "type Options struct {",
		},
		{
			name: "go single-line type alias ignored",
			src: strings.Join([]string{
				"type ID string",
				"var global ID",
			}, "\n"),
			beforeLine: 2,
			want:       "",
		},
		{
			name: "go ignores struct literal braces inside function",
			src: strings.Join([]string{
				"func build() Options {",
				"\treturn Options{",
				"\t\tTitle: \"ok\",",
				"\t}",
				"}",
			}, "\n"),
			beforeLine: 3,
			want:       "func build() Options {",
		},
		{
			name: "go ignores single-line closed func",
			src: strings.Join([]string{
				"func noop() {}",
				"",
				"var other = 2",
			}, "\n"),
			beforeLine: 2,
			want:       "",
		},
		{
			name: "js function declaration",
			src: strings.Join([]string{
				"function formatItem(item) {",
				"  const label = item.name;",
				"  return label;",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       "function formatItem(item) {",
		},
		{
			name: "ts export arrow const",
			src: strings.Join([]string{
				"export const renderRow = (row: Row) => {",
				"  const value = row.id;",
				"  return value;",
				"};",
			}, "\n"),
			beforeLine: 2,
			want:       "export const renderRow = (row: Row) => {",
		},
		{
			name: "js plain parenthesized expression const ignored",
			src: strings.Join([]string{
				"const sum = (a + b);",
				"const other = 1;",
			}, "\n"),
			beforeLine: 2,
			want:       "",
		},
		{
			name: "ts export class",
			src: strings.Join([]string{
				"export class SessionStore {",
				"  items = [];",
				"  count = 0;",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       "export class SessionStore {",
		},
		{
			name: "python method inside class skips indented comment",
			src: strings.Join([]string{
				"class Service:",
				"    def first(self):",
				"        return 1",
				"",
				"    def second(self, items):",
				"        # Accumulate values",
				"        total = 0",
				"        return total",
			}, "\n"),
			beforeLine: 7,
			want:       "def second(self, items):",
		},
		{
			name: "python class body after finished sibling method returns class",
			src: strings.Join([]string{
				"class Service:",
				"    def first(self):",
				"        return 1",
				"",
				"    default_timeout = 30",
				"    max_retries = 3",
			}, "\n"),
			beforeLine: 5,
			want:       "class Service:",
		},
		{
			name: "rust pub fn with where clause",
			src: strings.Join([]string{
				"pub fn execute<T>(value: T)",
				"where",
				"    T: Clone,",
				"{",
				"    let copy = value.clone();",
				"    copy",
				"}",
			}, "\n"),
			beforeLine: 5,
			want:       "pub fn execute<T>(value: T)",
		},
		{
			name: "rust impl block",
			src: strings.Join([]string{
				"impl<T> Buffer<T> {",
				"    const CAP: usize = 16;",
				"    const MIN: usize = 4;",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       "impl<T> Buffer<T> {",
		},
		{
			name: "rust pub struct and enum",
			src: strings.Join([]string{
				"pub(crate) enum Token {",
				"    Ident,",
				"    Number,",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       "pub(crate) enum Token {",
		},
		{
			name: "css selector rule",
			src: strings.Join([]string{
				".panel > .header:hover {",
				"  display: flex;",
				"  gap: 8px;",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       ".panel > .header:hover {",
		},
		{
			name: "css attribute selector with equals",
			src: strings.Join([]string{
				`input[type="text"] {`,
				"  padding: 4px;",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       `input[type="text"] {`,
		},
		{
			name: "css media query",
			src: strings.Join([]string{
				"@media (min-width: 900px) {",
				"  body {",
				"    margin: 0;",
				"  }",
				"}",
			}, "\n"),
			beforeLine: 3,
			want:       "body {",
		},
		{
			name: "markdown heading with column-zero prose",
			src: strings.Join([]string{
				"# Overview",
				"",
				"Intro paragraph.",
				"",
				"## Architecture Details",
				"",
				"First line of section.",
				"Second line of section.",
			}, "\n"),
			beforeLine: 7,
			want:       "## Architecture Details",
		},
		{
			name: "block comment headers are skipped",
			src: strings.Join([]string{
				"/* ",
				"func fakeInsideComment() {",
				"*/",
				"var real = 1",
			}, "\n"),
			beforeLine: 4,
			want:       "",
		},
		{
			name: "inline trailing block comment preserves scope header",
			src: strings.Join([]string{
				"func withInlineNote() { /* note */",
				"\tstep()",
				"}",
			}, "\n"),
			beforeLine: 2,
			want:       "func withInlineNote() { /* note */",
		},
		{
			name: "plain lines return empty",
			src: strings.Join([]string{
				"// file header",
				"package main",
				"import \"fmt\"",
				"var _ = fmt.Sprint",
			}, "\n"),
			beforeLine: 4,
			want:       "",
		},
		{
			name:       "beforeLine beyond slice length clamps cleanly",
			src:        "func tail() {\n\tx := 1\n",
			beforeLine: 99,
			want:       "func tail() {",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var lines []string
			if tc.src != "" {
				lines = strings.Split(tc.src, "\n")
			}
			got := IndexScopes(nil, lines).Enclosing(tc.beforeLine)
			if got != tc.want {
				t.Fatalf("Enclosing(%d) = %q, want %q", tc.beforeLine, got, tc.want)
			}
		})
	}

	t.Run("truncates long scope line to at most 64 runes", func(t *testing.T) {
		longHeader := "func VeryLongFunctionNameWithManyParameters(alpha, beta, gamma, delta, epsilon int) (string, error) {"
		lines := []string{longHeader, "\treturn \"\", nil", "}"}
		got := IndexScopes(nil, lines).Enclosing(2)
		if !strings.HasSuffix(got, "…") {
			t.Fatalf("expected ellipsis suffix, got %q", got)
		}
		if n := utf8.RuneCountInString(got); n > maxScopeRunes {
			t.Fatalf("rune count %d exceeds %d: %q", n, maxScopeRunes, got)
		}
		if !strings.HasPrefix(got, "func VeryLongFunctionName") {
			t.Fatalf("unexpected prefix: %q", got)
		}
	})
}

func TestCSSScopeHeaderAllocFree(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() {
		if !isCSSScopeHeader("button[aria-pressed=true]:hover {") || isCSSScopeHeader("a || b {") {
			t.Fatal("expected only the attribute selector to match")
		}
	}); n != 0 {
		t.Fatalf("scope check allocated %v times", n)
	}
}

func TestCSSScopeBeforeFirstDeclaration(t *testing.T) {
	for _, header := range []string{"#main {", "* {", "@media (min-width: 900px) {", "@supports (display: grid) {"} {
		if got := IndexScopes(nil, []string{header, "  color: red;"}).Enclosing(1); got != header {
			t.Errorf("%q: got %q", header, got)
		}
	}
}

func TestScopeIgnoresCommentDelimitersInText(t *testing.T) {
	const header = "func real() {"
	for _, body := range []string{"  // cleanup */", `  s := "*/"`, "  /*\nfunc fake() {", `  s := "/*"` + "\n  // */", "  /*\n  // */\n  func inner() {\n  }"} {
		lines := strings.Split(header+"\n"+body, "\n")
		if got := IndexScopes(nil, lines).Enclosing(len(lines)); got != header {
			t.Errorf("body %q: got %q", body, got)
		}
	}
}

func TestScopeCommentOpeners(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"#main { /*\n.fake {\n*/\n  color: red;", "#main { /*"},
		{"pub fn real<'a>(s: &str) { /*\nfn fake() {\n*/\n    work();", "pub fn real<'a>(s: &str) { /*"},
		{"s := `\n/*\n`\nfunc real() {\n  step()", "func real() {"},
	} {
		lines := strings.Split(tc.src, "\n")
		if got := IndexScopes(nil, lines).Enclosing(len(lines)); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestRejectInvalidAtRules(t *testing.T) {
	for _, s := range []string{"@foo = {", "@a && b {", "@a => {", "@foo[bar {"} {
		if got := IndexScopes(nil, []string{s}).Enclosing(1); got != "" {
			t.Errorf("invalid scope %q", got)
		}
	}
}

func TestIndexedScopeLookupSkipsCommentsWithoutAllocating(t *testing.T) {
	lines := strings.Split("func real() {\n  /*\nfunc fake() {\n*/\n  work()", "\n")
	index := IndexScopes(nil, lines)
	if n := testing.AllocsPerRun(20, func() {
		if index.Enclosing(len(lines)) != lines[0] {
			t.Fatal("missing function")
		}
	}); n > 0 {
		t.Errorf("scope lookup allocated %.1f objects", n)
	}
}

func BenchmarkScopeNearEnd(b *testing.B) {
	lines := strings.Split(strings.Repeat("func example() {\n  call()\n}\n", 1365)+"func last() {\n  call()", "\n")
	b.ReportAllocs()
	for b.Loop() {
		IndexScopes(nil, lines).Enclosing(len(lines))
	}
}

func TestScopeIndexHandlesOutOfOrderLookups(t *testing.T) {
	lines := []string{
		"func first() {", "  /*", "func fake() {", "  */", "  call()",
		"func second() {", "  /*", "func hidden() {", "  */", "  call()",
	}
	index := IndexScopes(nil, lines)
	for _, before := range []int{9, 3, 4, 8, 5, 7, 1, 6, 11, 0, -1} {
		want := ""
		if before >= 6 {
			want = lines[5]
		} else if before > 0 {
			want = lines[0]
		}
		if got := index.Enclosing(before); got != want {
			t.Errorf("before %d: got %q, want %q", before, got, want)
		}
	}
}

func TestScopeQueryCost(t *testing.T) {
	header := "func " + strings.Repeat("name", 30) + "() {"
	index := IndexScopes(nil, []string{header, "  call()", "  call()"})
	want := trimScopeLine(header)
	if n := testing.AllocsPerRun(30, func() {
		for _, before := range []int{3, 1, 2} {
			if got := index.Enclosing(before); got != want {
				t.Fatalf("before %d: got %q", before, got)
			}
		}
	}); n != 0 {
		t.Errorf("repeated header lookup allocated %v times", n)
	}
}
