package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestComponentAPISDKContracts(t *testing.T) {
	source := checkout(t)
	var markdown, motion packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"markdown"}`, &markdown)
	readToolResult(t, source, "get_component_api", `{"pkg":"motion"}`, &motion)
	for _, tc := range []struct {
		api             packageAPI
		name, signature string
	}{
		{markdown, "MarkdownReader", "func MarkdownReader[S ui.StringValue](state *State, source S, o MarkdownReaderOptions) ui.Element"},
		{markdown, "FocusRail", "func FocusRail(state *FocusRailState, o FocusRailOptions, content func(sc *FocusRailScope)) ui.Element"},
		{motion, "ApplyTableRowSurface", "(table *ui.TableElement[T, K], surface C) *ui.TableElement[T, K]"},
		{motion, "ApplyListSelectionColors", "(list *ui.ListElement[T, K], fill, ink s.Color) *ui.ListElement[T, K]"},
		{motion, "RowSelectionBorderStyle", "(selected V, border s.Color, width float32) s.Attr"},
	} {
		d := expectDeclaration(t, tc.api.Functions, tc.name, tc.signature)
		if d.Doc == "" || d.Build != nil || len(d.Alternatives) > 0 {
			t.Errorf("expected a documented, unconditional declaration for %s: %+v", tc.name, d)
		}
	}
}

func TestComponentAPIBuildsFollowCheckout(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "ui", "reader")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("doc.go", `// Package reader selects a decoder.
//
// Each stream retains its own state.
package reader
type Stream[T any] struct{}
type Buffer struct{}
`)
	write("basic.go", `//go:build !mila_enhanced

package reader
// Read returns one byte.
func Read(pos int) byte { return 0 }
// Available reports whether the decoder is present.
func Available() bool { return false }
func (Stream[T]) Read() T { var zero T; return zero }
type Encoding uint8
const (_ Encoding = iota; Default)
var Limit uint8
`)
	const extended = `/* Decoder implementation. */
//go:build mila_enhanced

package reader
// Read returns a complete record.
func Read(key string) string { return key }
// Available reports whether the decoder is present.
func Available() bool { return true }
func (*Stream[V]) Read(v V) V { return v }
func (Buffer) Read() {}
type Encoding uint16
const (_ Encoding = iota + 10; _; Default)
var Limit uint16
`
	write("extended.go", extended)
	write("_scratch.go", extended)
	write(".draft.go", "unfinished editor backup")
	source := os.DirFS(root)
	read := func() packageAPI {
		t.Helper()
		var api packageAPI
		readToolResult(t, source, "get_component_api", `{"pkg":"reader"}`, &api)
		return api
	}
	api := read()
	if api.Doc != "Package reader selects a decoder.\n\nEach stream retains its own state.\n" {
		t.Errorf("package doc = %q", api.Doc)
	}
	basic, complete := sdkForms(t, api.Functions, "", "Available")
	if basic.Signature != complete.Signature || basic.Doc == "" || basic.Doc != complete.Doc ||
		basic.ReturnExpression != "false" || complete.ReturnExpression != "true" {
		t.Errorf("availability declarations: %+v, %+v", basic, complete)
	}
	official, enhanced := sdkForms(t, api.Functions, "", "Read")
	if official.Signature != "func Read(pos int) byte" || enhanced.Signature != "func Read(key string) string" ||
		official.Doc != "Read returns one byte.\n" || enhanced.Doc != "Read returns a complete record.\n" ||
		official.Build.Source != "ui/reader/basic.go" || enhanced.Build.Source != "ui/reader/extended.go" {
		t.Errorf("function forms: %+v, %+v", official, enhanced)
	}
	_, enhanced = sdkForms(t, api.Methods, "Stream[T]", "Read")
	if len(api.Methods) != 2 || enhanced.Receiver != "*Stream[V]" || enhanced.Signature != "func (*Stream[V]) Read(v V) V" {
		t.Errorf("method forms: %+v", api.Methods)
	}
	buffer := expectDeclaration(t, api.Methods, "Read", "(Buffer)")
	if buffer.Build == nil || buffer.Build.SDK != "enhanced" || len(buffer.Alternatives) != 0 {
		t.Errorf("enhanced-only Buffer.Read: %+v", buffer)
	}
	official, enhanced = sdkForms(t, api.Types, "", "Encoding")
	if official.Signature != "type Encoding uint8" || enhanced.Signature != "type Encoding uint16" {
		t.Errorf("Encoding: %+v, %+v", official, enhanced)
	}
	official, enhanced = sdkForms(t, api.Constants, "", "Default")
	if official.Type != "Encoding" || enhanced.Type != "Encoding" || official.Value != "iota" || enhanced.Value != "iota + 10" ||
		official.Iota == nil || *official.Iota != 1 || enhanced.Iota == nil || *enhanced.Iota != 2 {
		t.Errorf("Default: %+v, %+v", official, enhanced)
	}
	official, enhanced = sdkForms(t, api.Variables, "", "Limit")
	if official.Signature != "var Limit uint8" || enhanced.Signature != "var Limit uint16" {
		t.Errorf("Limit: %+v, %+v", official, enhanced)
	}
	write("extended.go", strings.ReplaceAll(extended, "func Read(key string) string { return key }", "func Read(data []byte) int { return len(data) }"))
	_, enhanced = sdkForms(t, read().Functions, "", "Read")
	if enhanced.Signature != "func Read(data []byte) int" || enhanced.ReturnExpression != "" {
		t.Errorf("edited declaration = %+v", enhanced)
	}
	// During a retag both files may temporarily claim the same build.
	write("extended.go", strings.Replace(extended, "//go:build mila_enhanced", "//go:build !mila_enhanced", 1))
	overlap := read().Functions
	if len(overlap) != 4 || slices.ContainsFunc(overlap, func(d declaration) bool { return len(d.Alternatives) != 0 }) {
		t.Errorf("overlapping declarations = %+v", overlap)
	}
}

func sdkForms(t *testing.T, decls []declaration, receiver, name string) (declarationForm, declarationForm) {
	t.Helper()
	var matches []declaration
	for _, d := range decls {
		if d.Receiver == receiver && d.Name == name {
			matches = append(matches, d)
		}
	}
	if len(matches) != 1 || len(matches[0].Alternatives) != 1 {
		t.Fatalf("want one %s %s with one SDK alternative, got %+v", receiver, name, matches)
	}
	official, enhanced := matches[0].declarationForm, matches[0].Alternatives[0]
	if official.Build == nil || official.Build.SDK != "official" || official.Build.Constraint != "!mila_enhanced" ||
		enhanced.Build == nil || enhanced.Build.SDK != "enhanced" || enhanced.Build.Constraint != "mila_enhanced" {
		t.Fatalf("%s %s builds: %+v, %+v", receiver, name, official.Build, enhanced.Build)
	}
	return official, enhanced
}

func TestComponentAPIPlatformBuilds(t *testing.T) {
	source := fstest.MapFS{
		"ui/host/doc.go":              {Data: []byte("// Package host reports the platform.\npackage host")},
		"ui/host/host_linux_amd64.go": {Data: []byte("package host\nfunc Platform() int { return 1 }")},
		"ui/host/host_windows.go":     {Data: []byte("//go:build mila_enhanced\n\npackage host\nfunc Platform() string { return \"windows\" }")},
		"ui/host/browser.go":          {Data: []byte("// +build js,wasm\n\npackage host\nfunc Platform() bool { return true }")},
		"ui/host/foreign.v2_linux.go": {Data: []byte("package host\nimport \"C\"\nfunc Native() C.int { return 1 }")},
		// Neither an inline directive nor a filename ending in _enhanced selects a build.
		"ui/host/feature_enhanced.go": {Data: []byte("/* notice\r\n\r\n\r\n*/ //go:build mila_enhanced\r\npackage host\nfunc Shared() {}")},
	}
	var api packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"host"}`, &api)
	checks := []struct{ signature, condition, filename string }{
		{"func Platform() int", "linux && amd64", "host_linux_amd64.go"},
		{"func Platform() string", "mila_enhanced && windows", "host_windows.go"},
		{"func Platform() bool", "js && wasm", "browser.go"},
	}
	if len(api.Functions) != len(checks)+2 {
		t.Fatalf("functions = %+v", api.Functions)
	}
	// Go matches implicit platform suffixes before the first dot. This file
	// has only the cgo condition imposed by importing C.
	if d := expectDeclaration(t, api.Functions, "Native", "func Native() C.int"); d.Build == nil || d.Build.Constraint != "cgo" {
		t.Errorf("cgo source with a dotted name: %+v", d.Build)
	}
	for _, tc := range checks {
		d := expectDeclaration(t, api.Functions, "Platform", tc.signature)
		if d.Build == nil || d.Build.Constraint != tc.condition || d.Build.Source != "ui/host/"+tc.filename || len(d.Alternatives) != 0 {
			t.Errorf("%s: build %+v, alternatives %+v", tc.signature, d.Build, d.Alternatives)
		}
	}
	if d := expectDeclaration(t, api.Functions, "Shared", "func Shared()"); d.Build != nil {
		t.Errorf("ordinary file with SDK-like name: %+v", d.Build)
	}
}
