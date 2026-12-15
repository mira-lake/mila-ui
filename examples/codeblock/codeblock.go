// Package codeblockexamples contains canonical, compilable Mila UI code block usage examples.
package codeblockexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// CodeBlock01 demonstrates a basic read-only code block with original-source copy.
//
//mila:example CodeBlock-01
func CodeBlock01(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per original code object and window.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:    prop.Str("greet.go"),
		Language: prop.Str("go"),
		Copy:     true,
	})
}

// CodeBlock02 demonstrates a code block with gutter line numbers enabled on its retained state.
//
//mila:example CodeBlock-02
func CodeBlock02(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per window and enable state.SetLineNumbers(true) on initialization.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:    prop.Str("greet.go"),
		Language: prop.Str("go"),
		Copy:     true,
	})
}

// CodeBlock03 demonstrates soft-wrapping long lines inside a fixed-height code block.
//
//mila:example CodeBlock-03
func CodeBlock03(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per window and enable state.SetWrap(true) on initialization.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:    prop.Str("report.tsx"),
		Language: prop.Str("typescript"),
		Copy:     true,
		Height:   200,
	})
}

// CodeBlock04 demonstrates a collapsible code block that preserves original bytes when collapsed.
//
//mila:example CodeBlock-04
func CodeBlock04(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per window; collapse preserves selection and original copy bytes.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:       prop.Str("original.json"),
		Language:    prop.Str("json"),
		Copy:        true,
		Collapsible: true,
		Height:      180,
	})
}

// CodeBlock05 demonstrates switching declared syntax languages with plain-text fallback for unknown names.
//
//mila:example CodeBlock-05
func CodeBlock05(state *codeblock.State, source string, language *ui.Signal[string]) {
	// Retain state (*codeblock.State) per object and initialize language with ui.NewSignal("go").
	// Unknown language names fall back to plain text without altering the source.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:    prop.Str("greet.go"),
		Language: language.Get,
		Copy:     true,
	})
}

// CodeBlock06 demonstrates built-in find/wrap/line-number toolbar controls paired with a custom header action.
//
//mila:example CodeBlock-06
func CodeBlock06(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per original code object and window.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:       prop.Str("greet.go"),
		Language:    prop.Str("go"),
		Copy:        true,
		Collapsible: true,
		Controls:    true,
		Actions: func() {
			button.IconButton("Copy filename", icons.FileText(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Style(style.Width(24), style.Height(24)).KeepFocus().OnClick(func() {
				ui.Current().WriteClipboard("greet.go")
			})
		},
	})
}
