// Package diffviewerexamples contains canonical, compilable Mila UI diff viewer usage examples.
package diffviewerexamples

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// NewDiffState creates a retained native editor.DiffState with syntax highlighting configured.
func NewDiffState(oldSource, newSource, language string) *editor.DiffState {
	oldBuf := editor.NewBuffer(oldSource)
	newBuf := editor.NewBuffer(newSource)
	if language != "" {
		lang := editor.LanguageNamed(language)
		oldBuf.SetLanguage(lang)
		newBuf.SetLanguage(lang)
	}
	return &editor.DiffState{
		Old:            oldBuf,
		New:            newBuf,
		KeepScrollbars: true,
	}
}

// DiffViewer01 demonstrates a side-by-side split diff viewer with word-level intraline highlights.
//
//mila:example DiffViewer-01
func DiffViewer01(comparison *editor.DiffState) {
	// Outside View: retain Old/New *editor.Buffer and one *editor.DiffState per mounted view
	// with Layout: editor.DiffSplit, Inline: editor.DiffInlineWordAlt, Indicators: editor.DiffBars,
	// and KeepScrollbars: true.
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer02 demonstrates a unified single-column diff viewer with classic +/- line indicators.
//
//mila:example DiffViewer-02
func DiffViewer02(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState) configured with
	// Layout: editor.DiffUnified and Indicators: editor.DiffClassic.
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer03 demonstrates character-level intraline diff highlighting.
//
//mila:example DiffViewer-03
func DiffViewer03(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState) configured with
	// Inline: editor.DiffInlineChar (or editor.DiffInlineWordAlt / editor.DiffInlineNone).
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer04 demonstrates collapsing unchanged runs with configurable context and expansion steps.
//
//mila:example DiffViewer-04
func DiffViewer04(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState) configured with
	// ContextLines: 2 and ExpansionLines: 10.
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer05 demonstrates synchronized soft wrapping across long diff lines.
//
//mila:example DiffViewer-05
func DiffViewer05(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState) configured with Wrap: true.
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer06 demonstrates editing the new-side buffer directly inside the diff viewer.
//
//mila:example DiffViewer-06
func DiffViewer06(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState) with Editable: true (or set Options.Editable).
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Editable:  prop.True,
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}

// DiffViewer07 demonstrates built-in local hunk revert and adopt controls on an editable diff.
//
//mila:example DiffViewer-07
func DiffViewer07(comparison *editor.DiffState) {
	// Outside View: retain comparison (*editor.DiffState) configured with
	// Editable: true and HunkActions: true.
	diffviewer.DiffViewer(comparison, diffviewer.Options{
		Title:     prop.Str("config.go"),
		OldTitle:  prop.Str("base"),
		NewTitle:  prop.Str("working"),
		Editable:  prop.True,
		Controls:  true,
		CopyNew:   true,
		Height:    340,
		Style:     codeblock.CodeStyleMila,
		ColorMode: codeblock.CodeColorAuto,
	})
}
