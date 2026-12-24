// Package approval renders native desktop approval and decision review cards
// composed on top of Mila UI's stable ui/* controls.
//
// It covers file-change approvals (multi-file virtualized selection, unified
// diffs from caller-validated *editor.FilePatch values, and wrappable copyable
// raw text), raw command approvals (working directory and full command text),
// and ordered single-choice, multiple-choice or free-form questions.
//
// Set [Question.Optional] to let users clear a single choice. Clearing
// discards any Other draft and restores [State.Answer] to "".
//
// Set [Question.MultiSelect] to show checkboxes for a question with options.
// [State.Answer] reports checked labels in option order as a JSON string
// array, or "" for no entries. With [Question.Other] enabled, checking Other
// appends the trimmed custom text if nonempty and distinct from checked labels.
// [State.SetAnswer] accepts the same format and matches presets first. With
// Other enabled, one distinct nonblank unmatched label restores the draft.
// Multiple such labels leave Other unchecked and show the full recorded
// answer. Questions without options always accept free-form text.
//
// Package approval owns presentation and local inspection state only. Callers
// supply all business labels, status wording, warnings, and action callbacks,
// and remain responsible for identity verification, authorization decisions,
// networking, and execution.
package approval
