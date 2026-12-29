package codeblockexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeBlock07 demonstrates emphasizing 1-based inclusive line ranges in a numbered code block.
//
//mila:example CodeBlock-07
func CodeBlock07(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per window and enable state.SetLineNumbers(true) on initialization.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:    prop.Str("greet.go"),
		Language: prop.Str("go"),
		Copy:     true,
		Highlights: []codeblock.CodeLineRange{
			{First: 4, Last: 6},
			{First: 10, Last: 10},
		},
	})
}

// CodeBlock08 demonstrates reactive live output that follows the end and preserves selection across updates.
//
//mila:example CodeBlock-08
func CodeBlock08(state *codeblock.State, source *ui.Signal[string]) {
	// Retain state (*codeblock.State) and update source (*ui.Signal[string]) as new snapshots arrive.
	codeblock.CodeBlock(state, source.Get, codeblock.Options{
		Title:        prop.Str("greet.go"),
		Language:     prop.Str("go"),
		Copy:         true,
		FollowOutput: prop.True,
	})
}

// CodeBlock09 demonstrates a large virtualized code block with explicit line jump actions.
//
//mila:example CodeBlock-09
func CodeBlock09(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) with state.SetLineNumbers(true); build large source outside View.
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
		codeblock.CodeBlock(state, source, codeblock.Options{
			Title:    prop.Str("large.ts"),
			Language: prop.Str("typescript"),
			Copy:     true,
			Controls: true,
			Height:   300,
		})
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {
			button.Button("Jump to line 5,000", button.Options{}).Key("mid").OnClick(func() {
				state.ScrollTo(5000)
			})
			button.Button("Jump to line 10,000", button.Options{}).Key("end").OnClick(func() {
				state.ScrollTo(10000)
			})
		})
	})
}

// CodeBlock10 demonstrates scoping a syntax palette and color mode to one code block.
//
//mila:example CodeBlock-10
func CodeBlock10(state *codeblock.State, source string) {
	// Retain state (*codeblock.State) per window; change palettes live with state.SetStyle and state.SetColorMode.
	codeblock.CodeBlock(state, source, codeblock.Options{
		Title:       prop.Str("greet.go"),
		Language:    prop.Str("go"),
		Copy:        true,
		Collapsible: true,
		Controls:    true,
		Style:       codeblock.CodeStyleClassic,
		ColorMode:   codeblock.CodeColorAuto,
		Height:      240,
	})
}

// CodeBlock11 demonstrates comparing multiple syntax palettes over the same source snapshot
// with independent per-panel readers.
//
//mila:example CodeBlock-11
func CodeBlock11(readers *[3]codeblock.State, source string) {
	// Retain one reader per comparison panel ([3]codeblock.State) on the owning model,
	// with SetWrap(true) and SetLineNumbers(true) configured per panel.
	styles := [3]codeblock.CodeStyle{
		codeblock.CodeStyleMila,
		codeblock.CodeStyleClassic,
		codeblock.CodeStyleCatppuccin,
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(24)).Children(func() {
		for i, codeStyle := range styles {
			codeblock.CodeBlock(&readers[i], source, codeblock.Options{
				Title:       prop.Str("greet.go"),
				Language:    prop.Str("go"),
				Style:       codeStyle,
				ColorMode:   codeblock.CodeColorAuto,
				Copy:        true,
				Controls:    true,
				Collapsible: true,
				Height:      240,
			}).Key(codeStyle)
		}
	})
}
