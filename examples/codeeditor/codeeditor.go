// Package codeeditorexamples contains canonical, compilable Mila UI code editor usage examples.
package codeeditorexamples

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NewState creates a retained native editor.State configured for the given language.
func NewState(source, language string) *editor.State {
	buffer := editor.NewBuffer(source)
	buffer.SetLanguage(editor.LanguageNamed(language))
	return &editor.State{
		Buffer:          buffer,
		LineNumbers:     editor.LineNumbersOn,
		KeepScrollbars:  true,
		NoScrollPastEnd: true,
	}
}

// CodeEditor01 demonstrates a basic editable code editor backed by a retained editor.State.
//
//mila:example CodeEditor-01
func CodeEditor01(view *editor.State) {
	// Outside View: retain view (*editor.State) and its Buffer per document and window.
	// Configure buffer.SetLanguage(editor.LanguageNamed("go")), LineNumbers: editor.LineNumbersOn,
	// KeepScrollbars: true, and NoScrollPastEnd: true; never call Buffer.Set/Reset during render.
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("greet.go"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor02 demonstrates a read-only code editor that still supports selection, search, and copy.
//
//mila:example CodeEditor-02
func CodeEditor02(view *editor.State) {
	// Outside View: retain view (*editor.State) with ReadOnly: true (or drive Options.ReadOnly).
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("greet.go"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		ReadOnly:  prop.True,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor03 demonstrates soft-wrapping long lines inside an editable TypeScript buffer.
//
//mila:example CodeEditor-03
func CodeEditor03(view *editor.State) {
	// Outside View: retain view (*editor.State) with SoftWrap: true and LanguageNamed("typescript").
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("report.tsx"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor04 demonstrates relative line numbers, visible whitespace, and column wrap guides.
//
//mila:example CodeEditor-04
func CodeEditor04(view *editor.State) {
	// Outside View: retain view (*editor.State) with LineNumbers: editor.LineNumbersRelative,
	// Whitespace: editor.WhitespaceAll, and WrapGuides: []int{40, 80}.
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("greet.go"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor05 demonstrates built-in find, replace, and go-to-line editor toolbar panels.
//
//mila:example CodeEditor-05
func CodeEditor05(view *editor.State) {
	// Outside View: retain view (*editor.State) per document and window.
	// Controls: true exposes native Find, Replace, and Go to Line panels.
	codeeditor.CodeEditor(view, codeeditor.Options{
		Title:     prop.Str("greet.go"),
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
		Controls:  true,
		Copy:      true,
		Height:    320,
	})
}

// CodeEditor06 demonstrates multi-cursor editing via an explicit SelectAllMatches command.
//
//mila:example CodeEditor-06
func CodeEditor06(view *editor.State) {
	// Outside View: retain view (*editor.State) with LanguageNamed("typescript").
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
		input := codeeditor.CodeEditor(view, codeeditor.Options{
			Title:     prop.Str("report.tsx"),
			Style:     codeblock.CodeStyleMila,
			ColorMode: codeblock.CodeColorAuto,
			Controls:  true,
			Copy:      true,
			Height:    320,
		})
		const message = "No matches for \"item\"."
		noMatches := ui.NewSignal(false)
		type source struct {
			buffer  *editor.Buffer
			version uint64
		}
		ui.Watch(func() source { return source{view.Buffer, view.Version()} }, func(_, _ source) {
			noMatches.Set(false)
		})
		button.Button("Select all \"item\"", button.Options{}).OnClick(func() {
			input.Focus()
			const target = "item"
			// Select and strings.Index both use byte offsets.
			start := strings.Index(view.Buffer.String(), target)
			noMatches.Set(start < 0)
			if start < 0 {
				ui.Current().Announce(message)
				return
			}
			view.Select(start, start+len(target))
			view.Run(editor.SelectAllMatches)
		})
		ui.Text(message).Role(ui.RoleStatus).Hidden(func() bool { return !noMatches.Get() }).
			Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
	})
}

// CodeEditor07 demonstrates code folding via an explicit Fold action on a zero-based logical line.
//
//mila:example CodeEditor-07
func CodeEditor07(view *editor.State) {
	// Outside View: retain view (*editor.State) with LanguageNamed("go").
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
		codeeditor.CodeEditor(view, codeeditor.Options{
			Title:     prop.Str("greet.go"),
			Style:     codeblock.CodeStyleMila,
			ColorMode: codeblock.CodeColorAuto,
			Controls:  true,
			Copy:      true,
			Height:    320,
		})
		button.Button("Fold Greet", button.Options{}).OnClick(func() {
			// Fold takes a zero-based logical line index.
			view.Fold(3)
		})
	})
}
