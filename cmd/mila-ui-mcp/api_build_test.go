package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestComponentAPIContracts(t *testing.T) {
	source := checkout(t)
	var markdown, motion packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"markdown"}`, &markdown)
	readToolResult(t, source, "get_component_api", `{"pkg":"motion"}`, &motion)
	for _, tc := range []struct {
		api             packageAPI
		name, signature string
	}{
		{markdown, "Reader", "func Reader[S ui.StringValue](state *State, source S, o MarkdownReaderOptions) ui.Element"},
		{markdown, "FocusRail", "func FocusRail(state *FocusRailState, o FocusRailOptions, content func(sc *FocusRailScope)) ui.Element"},
		{motion, "ApplyTableRowSurface", "(table *ui.TableElement[T, K], surface C) *ui.TableElement[T, K]"},
		{motion, "ApplyListSelectionColors", "(list *ui.ListElement[T, K], fill, ink s.Color) *ui.ListElement[T, K]"},
		{motion, "RowSelectionBorderStyle", "(selected V, border s.Color, width float32) s.Attr"},
	} {
		d := expectDeclaration(t, tc.api.Functions, tc.name, tc.signature)
		if d.Doc == "" || d.Build != nil {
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
	const readerSrc = `package reader
// Read returns one byte.
func Read(pos int) byte { return 0 }
func (Stream[T]) Read() T { var zero T; return zero }
func (Buffer) Read() {}
type Encoding uint8
const (_ Encoding = iota; Default)
var Limit uint8
`
	write("reader.go", readerSrc)
	write("_scratch.go", readerSrc)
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
	if d := expectDeclaration(t, api.Functions, "Read", "func Read(pos int) byte"); d.Doc != "Read returns one byte.\n" || d.Build != nil {
		t.Errorf("Read = %+v", d)
	}
	if len(api.Methods) != 2 {
		t.Errorf("methods = %+v", api.Methods)
	}
	if d := expectDeclaration(t, api.Constants, "Default", ""); d.Type != "Encoding" || d.Value != "iota" || d.Iota == nil || *d.Iota != 1 {
		t.Errorf("Default = %+v", d)
	}
	if d := expectDeclaration(t, api.Variables, "Limit", "var Limit uint8"); d.Build != nil {
		t.Errorf("Limit = %+v", d)
	}
	write("reader.go", strings.ReplaceAll(readerSrc, "func Read(pos int) byte { return 0 }", "func Read(data []byte) int { return len(data) }"))
	if d := expectDeclaration(t, read().Functions, "Read", "func Read(data []byte) int"); d.Build != nil {
		t.Errorf("edited declaration = %+v", d)
	}
}

func TestComponentAPIPlatformBuilds(t *testing.T) {
	source := fstest.MapFS{
		"ui/host/doc.go":              {Data: []byte("// Package host reports the platform.\npackage host")},
		"ui/host/host_linux_amd64.go": {Data: []byte("package host\nfunc Platform() int { return 1 }")},
		"ui/host/host_windows.go":     {Data: []byte("//go:build customtag\n\npackage host\nfunc Platform() string { return \"windows\" }")},
		"ui/host/browser.go":          {Data: []byte("// +build js,wasm\n\npackage host\nfunc Platform() bool { return true }")},
		"ui/host/foreign.v2_linux.go": {Data: []byte("package host\nimport \"C\"\nfunc Native() C.int { return 1 }")},
		// Neither an inline directive nor a non-platform filename suffix selects a build.
		"ui/host/feature_custom.go": {Data: []byte("/* notice\r\n\r\n\r\n*/ //go:build customtag\r\npackage host\nfunc Shared() {}")},
	}
	var api packageAPI
	readToolResult(t, source, "get_component_api", `{"pkg":"host"}`, &api)
	checks := []struct{ signature, condition, filename string }{
		{"func Platform() int", "linux && amd64", "host_linux_amd64.go"},
		{"func Platform() string", "customtag && windows", "host_windows.go"},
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
		if d.Build == nil || d.Build.Constraint != tc.condition || d.Build.Source != "ui/host/"+tc.filename {
			t.Errorf("%s: build %+v", tc.signature, d.Build)
		}
	}
	if d := expectDeclaration(t, api.Functions, "Shared", "func Shared()"); d.Build != nil {
		t.Errorf("ordinary file with inline comment: %+v", d.Build)
	}
}

func TestFilenameConstraintBeforeFirstDot(t *testing.T) {
	for name, want := range map[string]string{"host_linux_test.v2.go": "linux", "host_linux_amd64_test.v2.go": "linux && amd64", "linux_amd64.go": "amd64", "foreign.v2_linux.go": ""} {
		got := ""
		if expr := filenameConstraint(name); expr != nil {
			got = expr.String()
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}
