// Package expandablecardexamples contains canonical, compilable Mila UI expandable card usage examples.
package expandablecardexamples

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned disclosure and data signals for expandable card examples.
type Model struct {
	Open      *ui.Signal[bool]
	More      *ui.Signal[bool]
	EmptyOpen *ui.Signal[bool]
	Version   *ui.Signal[int]
}

// NewModel initializes host-owned expandable card signals.
func NewModel(open, more bool) *Model {
	return &Model{
		Open:      ui.NewSignal(open),
		More:      ui.NewSignal(more),
		EmptyOpen: ui.NewSignal(false),
		Version:   ui.NewSignal(1),
	}
}

// ExpandableCard01 demonstrates a compact expandable card with a tabular summary readout.
//
//mila:example ExpandableCard-01
func ExpandableCard01(model *Model) {
	// Keep model.Open = ui.NewSignal(false) with the original object and window.
	card.ExpandableCard(model.Open, card.ExpandableCardOptions{
		Title: prop.Str("Session statistics"),
		Icon:  icons.ChartNoAxesCombined(),
		Summary: func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Text("73 turns · 217.5M").Style(caption, style.SingleLine(true), style.FontFeatures("tnum"))
		},
	}, func() {
		for _, pair := range [][2]string{
			{"Total turns", "73"},
			{"Total tokens", "217.5M"},
			{"Tokens this turn", "29.8k"},
		} {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
				caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
				ui.Text(pair[0]).Style(caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
				ui.Text(pair[1]).Style(style.Grow(1), style.MinWidth(0), caption, style.TextAlign(style.End)).Selectable()
			})
		}
	})
}

// ExpandableCard02 demonstrates an expanded information card with subtitle description and selectable values.
//
//mila:example ExpandableCard-02
func ExpandableCard02(model *Model) {
	// Keep model.Open = ui.NewSignal(true) with the original object and window.
	card.ExpandableCard(model.Open, card.ExpandableCardOptions{
		Title:       prop.Str("Execution environment"),
		Icon:        icons.Monitor(),
		Description: prop.Str("Assistant · gpt-6.1-sol"),
		Summary: func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Text("Local").Style(caption, style.SingleLine(true))
		},
	}, func() {
		for _, pair := range [][2]string{
			{"Model", "gpt-6.1-sol"},
			{"Node", "Local worker"},
			{"Working directory", "mila-ui"},
		} {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
				caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
				ui.Text(pair[0]).Style(caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
				ui.Text(pair[1]).Style(style.Grow(1), style.MinWidth(0), caption, style.TextAlign(style.End)).Selectable()
			})
		}
	})
}

// ExpandableCard03 demonstrates a card with a live ProgressRing leading slot and reactive TodoList body.
//
//mila:example ExpandableCard-03
func ExpandableCard03(model *Model) {
	// Keep model.Open = ui.NewSignal(true) and model.More = ui.NewSignal(false) on the owning model.
	done := ui.NewMemo(func() int {
		if model.More.Get() {
			return 5
		}
		return 3
	})
	active := func() int {
		if model.More.Get() {
			return 0
		}
		return 1
	}
	planItems := func() []checklist.TodoItem {
		fourth, fifth := checklist.TodoInProgress, checklist.TodoPending
		if model.More.Get() {
			fourth, fifth = checklist.TodoCompleted, checklist.TodoCompleted
		}
		return []checklist.TodoItem{
			{ID: "tokens", Title: "Align monochrome markers and spacing", Status: checklist.TodoCompleted},
			{ID: "layout", Title: "Organize component hierarchy and alignment", Status: checklist.TodoCompleted},
			{ID: "states", Title: "Align folded state and summary counters", Status: checklist.TodoCompleted},
			{ID: "motion", Title: "Verify expansion, folding and status updates", ActiveTitle: "Verifying expansion, folding and status updates", Status: fourth},
			{ID: "review", Title: "Check light/dark appearance and long content", Status: fifth},
		}
	}
	planOpts := checklist.TodoOptions{Title: prop.Str("Execution plan")}
	card.ExpandableCard(model.Open, card.ExpandableCardOptions{
		Title: prop.Str("Execution plan"),
		Leading: func() {
			progressring.Ring(5, done.Get, progressring.Options{
				InProgress: active,
				Size:       progressring.Large,
				Center:     func() string { return fmt.Sprint(done.Get()) },
			})
		},
		Description: prop.Str("Current steps and progress"),
		Summary: func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Textf("%d", done).Style(caption, style.FontFeatures("tnum")).ContentTransition(ui.ContentTransition{Numeric: true})
			ui.Text("/ 5").Style(caption, style.FontFeatures("tnum"))
		},
	}, func() {
		checklist.TodoList(planItems, planOpts)
	})
}

// ExpandableCard04 demonstrates independent header actions that do not toggle card disclosure.
//
//mila:example ExpandableCard-04
func ExpandableCard04(model *Model) {
	// Keep model.Open = ui.NewSignal(false) and model.Version = ui.NewSignal(1) on the owning model.
	card.ExpandableCard(model.Open, card.ExpandableCardOptions{
		Title: prop.Str("Delivery details"),
		Icon:  icons.Package(),
		Summary: func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Textf("v%d", model.Version).Style(caption, style.SingleLine(true), style.FontFeatures("tnum"))
		},
		Actions: func() {
			button.IconButton("Update version", icons.RefreshCw(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).OnClick(func() { model.Version.Set(model.Version.Peek() + 1) })
		},
	}, func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Text("Version").Style(caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
			ui.Text(func() string { return fmt.Sprintf("v%d", model.Version.Get()) }).Style(style.Grow(1), style.MinWidth(0), caption, style.TextAlign(style.End)).Selectable()
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Text("Status").Style(caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
			ui.Text("Awaiting review").Style(style.Grow(1), style.MinWidth(0), caption, style.TextAlign(style.End)).Selectable()
		})
	})
}

// ExpandableCard05 demonstrates an expandable card that smoothly morphs width from collapsed to expanded.
//
//mila:example ExpandableCard-05
func ExpandableCard05(model *Model) {
	// Keep model.Open = ui.NewSignal(false) with the original object and window.
	card.ExpandableCard(model.Open, card.ExpandableCardOptions{
		Title:         prop.Str("Working environment"),
		Icon:          icons.Monitor(),
		Description:   prop.Str("Assistant · gpt-6.1-sol"),
		Width:         280,
		ExpandedWidth: 520,
		Summary: func() {
			caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
			ui.Text("Local").Style(caption, style.SingleLine(true))
		},
	}, func() {
		for _, pair := range [][2]string{
			{"Model", "gpt-6.1-sol"},
			{"Node", "Local worker"},
			{"Working directory", "mila-ui"},
		} {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline), style.Align(style.Start)).Children(func() {
				caption := theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) })
				ui.Text(pair[0]).Style(caption, style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
				ui.Text(pair[1]).Style(style.Grow(1), style.MinWidth(0), caption, style.TextAlign(style.End)).Selectable()
			})
		}
	})
}
