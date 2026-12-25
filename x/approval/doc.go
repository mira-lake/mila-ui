// Package approval renders native desktop cards for reviewing file changes,
// commands, and questions. Cards support virtualized file lists, copyable
// raw text, working directories, and unified diffs from caller-validated
// *editor.FilePatch values.
//
// Questions without options accept free-form text. Choices are exclusive by
// default. [Question.Optional] lets users clear a single choice and its Other
// draft.
//
// With [Question.MultiSelect], [State.Answer] returns checked labels in
// option order as a JSON string array, or "" for no answer.
// A checked [Question.Other] appends trimmed, nonempty, distinct text last.
// [State.SetAnswer] matches presets first. With Other enabled, one distinct
// nonblank unmatched label restores the draft. Multiple such labels leave
// Other unchecked and display the full record.
//
// Callers supply labels, warnings, status, and actions. They own identity
// checks, authorization, networking, and execution.
package approval
