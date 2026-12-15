// Package inlineeditexamples contains canonical, compilable Mila UI AI inline edit usage examples.
package inlineeditexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

// Model holds host-owned document and inline edit state for AI inline edit examples.
type Model struct {
	Edit        inlineedit.State
	Document    *ui.Signal[string]
	Initialized bool
}

// AIInlineEdit01 demonstrates selection-driven floating AI inline editing.
//
//mila:example AIInlineEdit-01
func AIInlineEdit01(model *Model, requestRewrite, cancelRewrite func(inlineedit.Request)) {
	// Retain model.Edit (inlineedit.State) and model.Document (*ui.Signal[string]) outside View.
	inlineedit.View(&model.Edit, model.Document.Get, inlineedit.Options{
		Embedded:  false,
		OnRequest: requestRewrite, // Host schedules the model or stream.
		OnCancel:  cancelRewrite,  // Host cancels this exact Request.
		OnAccept: func(change inlineedit.Change) {
			if model.Document.Peek() == change.Before {
				model.Document.Set(change.After)
			}
		},
	})
	// Prepare textdiff.Compare(request.Text, result, textdiff.Words) outside View.
	// Publish model.Edit.Preview / Resolve / Fail on the original window via Window.Update.
}

// AIInlineEdit02 demonstrates an embedded AI inline edit bar seeded with a selection and instruction.
//
//mila:example AIInlineEdit-02
func AIInlineEdit02(
	model *Model,
	selectedRange inlineedit.Selection,
	instruction string,
	requestRewrite, cancelRewrite func(inlineedit.Request),
) {
	// Retain model.Edit and model.Document outside View; seed once on host setup.
	if !model.Initialized {
		if err := model.Edit.Select(model.Document.Peek(), selectedRange); err == nil {
			model.Edit.SetInstruction(instruction)
		}
		model.Initialized = true
	}
	inlineedit.View(&model.Edit, model.Document.Get, inlineedit.Options{
		Embedded:  true,
		OnRequest: requestRewrite, // Host schedules the model or stream.
		OnCancel:  cancelRewrite,  // Host cancels this exact Request.
		OnAccept: func(change inlineedit.Change) {
			if model.Document.Peek() == change.Before {
				model.Document.Set(change.After)
			}
		},
	})
	// Prepare textdiff.Compare(request.Text, result, textdiff.Words) outside View.
	// Publish model.Edit.Preview / Resolve / Fail on the original window via Window.Update.
}

// AIInlineEdit03 demonstrates an in-flight streaming AI inline edit request.
//
//mila:example AIInlineEdit-03
func AIInlineEdit03(
	model *Model,
	selectedRange inlineedit.Selection,
	instruction string,
	requestRewrite, cancelRewrite func(inlineedit.Request),
) {
	// Retain model.Edit and model.Document outside View; start the request on host setup.
	if !model.Initialized {
		if err := model.Edit.Select(model.Document.Peek(), selectedRange); err == nil {
			model.Edit.SetInstruction(instruction)
			if request, err := model.Edit.Begin(); err == nil {
				requestRewrite(request)
			}
		}
		model.Initialized = true
	}
	inlineedit.View(&model.Edit, model.Document.Get, inlineedit.Options{
		Embedded:  false,
		OnRequest: requestRewrite, // Host schedules the model or stream.
		OnCancel:  cancelRewrite,  // Host cancels this exact Request.
		OnAccept: func(change inlineedit.Change) {
			if model.Document.Peek() == change.Before {
				model.Document.Set(change.After)
			}
		},
	})
	// Prepare textdiff.Compare(request.Text, result, textdiff.Words) outside View.
	// Publish model.Edit.Preview / Resolve / Fail on the original window via Window.Update.
}

// AIInlineEdit04 demonstrates reviewing a resolved AI inline edit proposal before accepting.
//
//mila:example AIInlineEdit-04
func AIInlineEdit04(
	model *Model,
	selectedRange inlineedit.Selection,
	instruction, completedText string,
	requestRewrite, cancelRewrite func(inlineedit.Request),
) {
	// Retain model.Edit and model.Document outside View; prepare comparison outside View.
	if !model.Initialized {
		if err := model.Edit.Select(model.Document.Peek(), selectedRange); err == nil {
			model.Edit.SetInstruction(instruction)
			if request, err := model.Edit.Begin(); err == nil {
				if comparison, err := textdiff.Compare(request.Text, completedText, textdiff.Words); err == nil {
					_ = model.Edit.Resolve(request, comparison)
				}
			}
		}
		model.Initialized = true
	}
	inlineedit.View(&model.Edit, model.Document.Get, inlineedit.Options{
		Embedded:  false,
		OnRequest: requestRewrite, // Host schedules the model or stream.
		OnCancel:  cancelRewrite,  // Host cancels this exact Request.
		OnAccept: func(change inlineedit.Change) {
			if model.Document.Peek() == change.Before {
				model.Document.Set(change.After)
			}
		},
	})
}

// AIInlineEdit05 demonstrates failure recovery when a rewrite request fails.
//
//mila:example AIInlineEdit-05
func AIInlineEdit05(
	model *Model,
	selectedRange inlineedit.Selection,
	instruction, providerError string,
	requestRewrite, cancelRewrite func(inlineedit.Request),
) {
	// Retain model.Edit and model.Document outside View; publish failure on the original window.
	if !model.Initialized {
		if err := model.Edit.Select(model.Document.Peek(), selectedRange); err == nil {
			model.Edit.SetInstruction(instruction)
			if request, err := model.Edit.Begin(); err == nil {
				model.Edit.Fail(request, providerError)
			}
		}
		model.Initialized = true
	}
	inlineedit.View(&model.Edit, model.Document.Get, inlineedit.Options{
		Embedded:  false,
		OnRequest: requestRewrite, // Host schedules the model or stream.
		OnCancel:  cancelRewrite,  // Host cancels this exact Request.
		OnAccept: func(change inlineedit.Change) {
			if model.Document.Peek() == change.Before {
				model.Document.Set(change.After)
			}
		},
	})
}

// AIInlineEdit06 demonstrates reviewing a deletion proposal that removes the selected passage.
//
//mila:example AIInlineEdit-06
func AIInlineEdit06(
	model *Model,
	selectedRange inlineedit.Selection,
	instruction string,
	requestRewrite, cancelRewrite func(inlineedit.Request),
) {
	// Retain model.Edit and model.Document outside View; resolve with an empty replacement to propose deletion.
	if !model.Initialized {
		if err := model.Edit.Select(model.Document.Peek(), selectedRange); err == nil {
			model.Edit.SetInstruction(instruction)
			if request, err := model.Edit.Begin(); err == nil {
				if comparison, err := textdiff.Compare(request.Text, "", textdiff.Words); err == nil {
					_ = model.Edit.Resolve(request, comparison)
				}
			}
		}
		model.Initialized = true
	}
	inlineedit.View(&model.Edit, model.Document.Get, inlineedit.Options{
		Embedded:  false,
		OnRequest: requestRewrite, // Host schedules the model or stream.
		OnCancel:  cancelRewrite,  // Host cancels this exact Request.
		OnAccept: func(change inlineedit.Change) {
			if model.Document.Peek() == change.Before {
				model.Document.Set(change.After)
			}
		},
	})
}
