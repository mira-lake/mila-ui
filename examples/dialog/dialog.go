// Package dialogexamples contains canonical, compilable Mila UI dialog usage examples.
package dialogexamples

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for dialog examples.
type Model struct {
	Open      *ui.Signal[bool]
	Child     *ui.Signal[bool]
	Busy      *ui.Signal[bool]
	Attempted *ui.Signal[bool]
	Confirmed *ui.Signal[bool]
	Value     *ui.Signal[string]
	Scroll    *ui.ScrollState

	ChildScroll *ui.ScrollState
}

// NewModel initializes host-owned dialog signals and scroll states.
func NewModel() *Model {
	return &Model{
		Open:        ui.NewSignal(false),
		Child:       ui.NewSignal(false),
		Busy:        ui.NewSignal(false),
		Attempted:   ui.NewSignal(false),
		Confirmed:   ui.NewSignal(false),
		Value:       ui.NewSignal(""),
		Scroll:      ui.NewScrollState(),
		ChildScroll: ui.NewScrollState(),
	}
}

// Submit confirms the open dialog if it is not busy or shadowed by a child dialog.
func (m *Model) Submit() {
	if !m.Open.Peek() || m.Child.Peek() || m.Busy.Peek() {
		return
	}
	m.Attempted.Set(true)
	m.Confirmed.Set(true)
	m.Open.Set(false)
}

// Dialog01 demonstrates a basic content-sized modal dialog with explicit cancel and continue actions.
//
//mila:example Dialog-01
func Dialog01(model *Model) {
	// Keep one Model per window. The host supplies real execution and receipts.
	ui.Row().Children(func() {
		button.Button("Open dialog", button.Options{}).OnClick(func() {
			model.Open.Set(true)
		})
	})
	surface.Dialog(model.Open, surface.DialogOptions{
		Title:       prop.Str("Dialog title"),
		Description: prop.Str("A short description of what needs your attention."),
		Width:       440,
	}, func() {
		ui.Text("Place content that needs temporary focus here. The window follows its content; a short message stays compact.").
			Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.LineHeight(1.6))
	}, func() {
		button.Button("Cancel", button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).OnClick(func() { model.Open.Set(false) })
		button.Button("Continue", button.Options{
			Style: button.Style{Variant: button.Primary, Busy: model.Busy.Get},
		}).OnClick(model.Submit)
	}, model.Scroll)
}

// Dialog02 demonstrates a modal dialog with a leading header icon.
//
//mila:example Dialog-02
func Dialog02(model *Model) {
	// Keep one Model per window.
	ui.Row().Children(func() {
		button.Button("Open dialog", button.Options{}).OnClick(func() {
			model.Open.Set(true)
		})
	})
	surface.Dialog(model.Open, surface.DialogOptions{
		Title:       prop.Str("A little more context"),
		Description: prop.Str("An icon supports recognition; the words carry the meaning."),
		Width:       440,
		Icon:        icons.Info(),
	}, func() {
		ui.Text("Icons add optional status cues while keeping the dialog structure consistent.").
			Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.LineHeight(1.6))
	}, func() {
		button.Button("Cancel", button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).OnClick(func() { model.Open.Set(false) })
		button.Button("Continue", button.Options{
			Style: button.Style{Variant: button.Primary, Busy: model.Busy.Get},
		}).OnClick(model.Submit)
	}, model.Scroll)
}

// Dialog03 keeps a resumable draft separate from the last simulated submission.
//
//mila:example Dialog-03
func Dialog03(model *Model) {
	// Keep the receipt outside the dialog body so it survives dismissal.
	submitted := ui.NewSignal("")
	submit := func() {
		if !model.Open.Peek() || model.Busy.Peek() {
			return
		}
		value := model.Value.Peek()
		if strings.TrimSpace(value) == "" {
			model.Attempted.Set(true)
			return
		}
		// In an application, update the receipt when the host confirms success.
		submitted.Set(value)
		model.Attempted.Set(false)
		model.Confirmed.Set(true)
		model.Open.Set(false)
	}
	ui.Column().Style(style.MinWidth(0), style.Gap(theme.SpaceInline)).Children(func() {
		ui.Text(func() string {
			draft := model.Value.Get()
			if draft == submitted.Get() {
				return "Close and reopen to keep editing."
			}
			if strings.TrimSpace(draft) == "" {
				return "Draft is empty."
			}
			return "Resume draft: " + draft
		}).Style(style.SingleLine(true), style.Ellipsis("…")).TooltipTruncated()
		ui.Row().Children(func() {
			button.Button("Open dialog", button.Options{}).OnClick(func() {
				model.Open.Set(true)
			})
		})
		ui.Text(func() string {
			if submitted.Get() == "" {
				return "No submissions yet."
			}
			return "Last simulated submission: " + submitted.Get()
		}).Role(ui.RoleStatus).Style(style.SingleLine(true), style.Ellipsis("…")).TooltipTruncated()
	})
	surface.Dialog(model.Open, surface.DialogOptions{
		Title:       prop.Str("Enter information"),
		Description: prop.Str("Keep fields, help and validation in one focus scope."),
		Width:       440,
	}, func() {
		errorText := func() string {
			if model.Attempted.Get() && strings.TrimSpace(model.Value.Get()) == "" {
				return "Enter a value."
			}
			return ""
		}
		input.SettingRow(input.FieldOptions{
			Label: prop.Str("Content"),
			Help: func() string {
				if errorText() != "" {
					return ""
				}
				return "Closing keeps your draft."
			},
			Error:   errorText,
			Stacked: true,
		}, func() ui.Element {
			return input.Input(model.Value, input.Options{
				Label:       prop.Str("Content"),
				Placeholder: prop.Str("Enter some content…"),
				Invalid:     func() bool { return errorText() != "" },
			}).OnSubmit(submit).AutoFocus().Disabled(model.Busy.Get)
		})
	}, func() {
		button.Button("Cancel", button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).OnClick(func() { model.Open.Set(false) })
		button.LoadingButton(func() string {
			if model.Busy.Get() {
				return "Submitting…"
			}
			return "Submit"
		}, button.Options{
			Style: button.Style{Variant: button.Primary, Busy: model.Busy.Get},
		}).Style(style.MinWidth(120)).OnClick(submit)
	}, model.Scroll)
}

// Dialog04 demonstrates a modal dialog whose long body scrolls internally while keeping header and footer fixed.
//
//mila:example Dialog-04
func Dialog04(model *Model) {
	// Retain model.Scroll (*ui.ScrollState) on the owning model.
	ui.Row().Children(func() {
		button.Button("Open dialog", button.Options{}).OnClick(func() {
			model.Open.Set(true)
		})
	})
	surface.Dialog(model.Open, surface.DialogOptions{
		Title:       prop.Str("Read the full content"),
		Description: prop.Str("Scroll long bodies internally while keeping dialog size and footer fixed."),
		Width:       440,
	}, func() {
		for i := range 12 {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
				ui.Text(fmt.Sprintf("%02d · Content section", i+1)).Style(style.FontWeight(500))
				ui.Text("Long content scrolls within the body. The heading keeps your place and the footer retains clear actions, while the window stays inside the viewport.").
					Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.6))
			})
		}
	}, func() {
		button.Button("Cancel", button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).OnClick(func() { model.Open.Set(false) })
		button.Button("Continue", button.Options{
			Style: button.Style{Variant: button.Primary, Busy: model.Busy.Get},
		}).OnClick(model.Submit)
	}, model.Scroll)
}

// Dialog05 demonstrates an alert confirmation dialog where Cancel is autofocused and backdrop clicks stay open.
//
//mila:example Dialog-05
func Dialog05(model *Model) {
	// Use surface.AlertDialog for irreversible or high-impact confirmations.
	ui.Row().Children(func() {
		button.Button("Open dialog", button.Options{}).OnClick(func() {
			model.Open.Set(true)
		})
	})
	surface.AlertDialog(model.Open, surface.DialogOptions{
		Title:       prop.Str("Confirm this action?"),
		Description: prop.Str("Review the impact before continuing."),
		Width:       440,
		Icon:        icons.TriangleAlert(),
	}, func() {
		ui.Text("Only an explicit action confirms. Cancel or Escape closes this window without performing the action.").
			Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.LineHeight(1.6))
	}, func() {
		button.Button("Cancel", button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).AutoFocus().OnClick(func() { model.Open.Set(false) })
		button.Button("Confirm action", button.Options{
			Style: button.Style{Variant: button.Danger, Busy: model.Busy.Get},
		}).OnClick(model.Submit)
	}, model.Scroll)
}

// Dialog06 demonstrates nested parent and child dialogs with layered Escape dismissal and focus return.
//
//mila:example Dialog-06
func Dialog06(model *Model) {
	// Retain model.Open, model.Child, model.Scroll, and model.ChildScroll on the owning model.
	ui.Row().Children(func() {
		button.Button("Open dialog", button.Options{}).OnClick(func() {
			model.Open.Set(true)
		})
	})
	surface.Dialog(model.Open, surface.DialogOptions{
		Title:       prop.Str("Parent dialog"),
		Description: prop.Str("A child temporarily takes focus, then returns it here."),
		Width:       440,
	}, func() {
		ui.Text("Open another layer when additional information is needed. The current content and input still belong to this instance.").
			Style(style.LineHeight(1.6))
		button.Button("Open child dialog", button.Options{}).AutoFocus().OnClick(func() {
			model.Child.Set(true)
		})
		ui.OnCleanup(func() { model.Child.Set(false) })
		surface.Dialog(model.Child, surface.DialogOptions{
			Title:       prop.Str("Child dialog"),
			Description: prop.Str("An independent modal layer."),
			Width:       360,
		}, func() {
			ui.Text("Escape closes this layer first and returns focus to its trigger. Press Escape again to close the parent.").
				Style(style.LineHeight(1.6))
		}, func() {
			button.Button("Back to parent", button.Options{
				Style: button.Style{Variant: button.Primary},
			}).AutoFocus().OnClick(func() { model.Child.Set(false) })
		}, model.ChildScroll)
	}, func() {
		button.Button("Cancel", button.Options{
			Style: button.Style{Variant: button.Quiet},
		}).OnClick(func() { model.Open.Set(false) })
		button.Button("Continue", button.Options{
			Style: button.Style{Variant: button.Primary, Busy: model.Busy.Get},
		}).OnClick(model.Submit)
	}, model.Scroll)
}
