// Package textdiffexamples contains canonical, compilable Mila UI inline prose text diff usage examples.
package textdiffexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds a retained immutable textdiff.Comparison snapshot computed outside View.
type Model struct {
	Comparison *textdiff.Comparison
}

// TextDiff01 demonstrates word-level inline prose comparison.
//
//mila:example TextDiff-01
func TextDiff01(model *Model) {
	// Compare when inputs change outside View, and retain model.Comparison.
	if model.Comparison == nil {
		comparison, err := textdiff.Compare(
			"The new dashboard is ready. We plan to enable it for all workspaces tomorrow.",
			"The new dashboard is ready. We plan to enable it for a few workspaces next week.",
			textdiff.Words,
		)
		if err != nil {
			ui.Text(err.Error()).Role(ui.RoleAlert)
			return
		}
		model.Comparison = comparison
	}
	textdiff.View(model.Comparison, textdiff.Options{
		Description: prop.Str("Text comparison"),
		FontSize:    16,
		Display:     textdiff.Combined,
	})
}

// TextDiff02 demonstrates grapheme-level comparison preserving combining marks, ZWJ sequences, and flags.
//
//mila:example TextDiff-02
func TextDiff02(model *Model) {
	// Compare when inputs change outside View, and retain model.Comparison.
	if model.Comparison == nil {
		comparison, err := textdiff.Compare(
			"Hello world! cafe\u0301 (NFD: U+0065 U+0301) 👨\u200d👩\u200d👧\u200d👦 🇨🇳 👍🏽",
			"Hello worlds! café (NFC: U+00E9) 👩\u200d👩\u200d👧\u200d👦 🇬🇧 👍🏻",
			textdiff.Characters,
		)
		if err != nil {
			ui.Text(err.Error()).Role(ui.RoleAlert)
			return
		}
		model.Comparison = comparison
	}
	textdiff.View(model.Comparison, textdiff.Options{
		Description: prop.Str("Text comparison"),
		FontSize:    16,
		Display:     textdiff.Combined,
	})
}

// TextDiff03 demonstrates multiline paragraph comparison preserving blank-line structure.
//
//mila:example TextDiff-03
func TextDiff03(model *Model) {
	// Compare when inputs change outside View, and retain model.Comparison.
	if model.Comparison == nil {
		comparison, err := textdiff.Compare(
			"Release notes\n\nThe new dashboard is ready.\nWe will enable it for all workspaces tomorrow.\n\nPlease contact Support with questions.",
			"Release notes\n\nThe new dashboard is ready.\nWe will enable it for a few workspaces next week.\n\nPlease contact Support with questions. Thank you!",
			textdiff.Words,
		)
		if err != nil {
			ui.Text(err.Error()).Role(ui.RoleAlert)
			return
		}
		model.Comparison = comparison
	}
	textdiff.View(model.Comparison, textdiff.Options{
		Description: prop.Str("Text comparison"),
		FontSize:    16,
		Display:     textdiff.Combined,
	})
}

// TextDiff04 demonstrates exact whitespace, tab, and CRLF vs LF line-ending preservation.
//
//mila:example TextDiff-04
func TextDiff04(model *Model) {
	// Compare when inputs change outside View, and retain model.Comparison.
	if model.Comparison == nil {
		comparison, err := textdiff.Compare(
			"  First line\r\n\tSecond line  \r\n",
			" First line\n\tSecond line\n",
			textdiff.Words,
		)
		if err != nil {
			ui.Text(err.Error()).Role(ui.RoleAlert)
			return
		}
		model.Comparison = comparison
	}
	textdiff.View(model.Comparison, textdiff.Options{
		Description: prop.Str("Text comparison"),
		FontSize:    16,
		Display:     textdiff.Combined,
	})
}

// TextDiff05 demonstrates equal source strings rendered with no change markers.
//
//mila:example TextDiff-05
func TextDiff05(model *Model) {
	// Compare when inputs change outside View, and retain model.Comparison.
	if model.Comparison == nil {
		comparison, err := textdiff.Compare(
			"The same source text.",
			"The same source text.",
			textdiff.Words,
		)
		if err != nil {
			ui.Text(err.Error()).Role(ui.RoleAlert)
			return
		}
		model.Comparison = comparison
	}
	textdiff.View(model.Comparison, textdiff.Options{
		Description: prop.Str("Text comparison"),
		FontSize:    16,
		Display:     textdiff.Combined,
	})
}

// TextDiff06 demonstrates bounded large-input comparison with coarse fallback inspection.
//
//mila:example TextDiff-06
func TextDiff06(model *Model, original, replacement string) {
	// Recompare when inputs change outside View, and retain model.Comparison.
	if model.Comparison == nil || model.Comparison.Original() != original || model.Comparison.Replacement() != replacement {
		comparison, err := textdiff.Compare(original, replacement, textdiff.Words)
		if err != nil {
			ui.Text(err.Error()).Role(ui.RoleAlert)
			return
		}
		model.Comparison = comparison
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.SpaceTight)).Children(func() {
		textdiff.View(model.Comparison, textdiff.Options{
			Description: prop.Str("Text comparison"),
			FontSize:    16,
			Display:     textdiff.Combined,
		})
		if model.Comparison.Coarse() {
			ui.Text("Showing coarse comparison for large input.").Style(
				theme.TextRoleStyle(theme.TextCaption),
				style.TextColor(style.Palette.TextMuted),
			)
		}
	})
}
