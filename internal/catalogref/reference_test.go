package catalogref

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func lookupForm(value string) string {
	switch value {
	case "Context-02", "Button-01":
		return value
	}
	return ""
}

func TestRead(t *testing.T) {
	const context = "Context-02"
	const button = "Button-01"
	for _, tc := range []struct {
		query, direct string
		refs          []string
	}{
		{"[Context-02](https://example.test/a(b)#components/Button-01)", button, []string{button}},
		{"[Context-02](https://example.test/a(b](c))#components/Button-01)", button, []string{button}},
		{`[Context-02](https://example.test/a\](b)#components/Button-01)`, button, []string{button}},
		{"See [Context-02](https://example.test/a(b(c](d(e))))#components/Button-01)", "", []string{button}},
		{"[Context-02](a[link](#components/Button-01))", "", []string{context, button}},
		{"[Context-02](a(b[link](/a(b)#components/Button-01)", "", []string{context, button}},
		{"See [Context-02](https://example.test/a(b))", "", nil},
		{`[Context-02](https://example.test/a(b(c))#components/Button-01 "Context-02")`, button, []string{button}},
		{`See [Context-02](https://example.test/a\(b#components/Button-01 'title')、Context-02`, "", []string{button, context}},
		{`[Context-02](<https://example.test/a(b)#components/Button-01> "title")`, button, []string{button}},
		{"https://example.test/#components/Context-02?q=a，#components/Button-01", "", []string{context, button}},
		{"https://example.test/#components/Context-02，#components/Button-01", "", []string{context, button}},
		{"#components/Context-02?q=foo、Button-01", "", []string{context, button}},
		{"#components/Context-02?q=Button-01", context, []string{context}},
		{"See https://example.test/?q=“请看Context-02”", "", nil},
		{"See https://example.test/#components/Button-01?q=「看Context-02」", "", []string{button}},
		{"See https://example.test/?q=“请看Context-02、Button-01”Context-02", "", []string{context}},
		{"#components/Button-01?q=「看 Context-02」", button, []string{button}},
		{"[Context-02](https://example.test/a(b)) and [Button-01]", "", []string{button}},
		{"[#components/Context-02] 和 [#components/Button-01]", "", []string{context, button}},
		{"See [#components/Context-02], Button-01", "", []string{context, button}},
		{"https://example.test/?q=“请看#components/Context-02?x=a”", "", nil},
		{"https://example.test/?q=“请看 Context-02”#components/Button-01", button, []string{button}},
		{"See“Context-02”here", "", []string{context}},
		{"见 [#components/Context-02] 和 Button-01", "", []string{context, button}},
		{"见 [http://[::1]/#components/Context-02] 和 Button-01", "", []string{context, button}},
		{"见 [#components/Context-02](#components/Button-01)", "", []string{button}},
		{"说明Context-02的入口和Button-01", "", []string{context, button}},
		{"说明Context-02的入口/其他", "", nil},
	} {
		direct, refs := Read(tc.query, lookupForm, lookupForm)
		if direct != tc.direct || !slices.Equal(refs, tc.refs) {
			t.Errorf("Read(%q) = %q, %v, want %q, %v", tc.query, direct, refs, tc.direct, tc.refs)
		}
	}
}

func BenchmarkRead(b *testing.B) {
	for _, sample := range []struct{ name, unit string }{
		{"Mixed", "a中"},
		{"Spaced", "a "},
		{"Unclosed", "[x](("},
	} {
		for n := 200; n <= 3200; n *= 2 {
			query := strings.Repeat(sample.unit, n) + "-"
			b.Run(fmt.Sprintf("%s/%d", sample.name, n), func(b *testing.B) {
				b.SetBytes(int64(len(query)))
				for b.Loop() {
					Read(query, lookupForm, lookupForm)
				}
			})
		}
	}
}
