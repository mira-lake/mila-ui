// Package approval renders native desktop approval and decision review cards
// composed on top of Mila UI's stable ui/* controls.
//
// It covers file-change approvals (multi-file virtualized selection, unified
// diffs from caller-validated *editor.FilePatch values, and wrappable copyable
// raw text), raw command approvals (working directory and full command text),
// and ordered single-choice or free-form questions without preselection.
//
// Package approval owns presentation and local inspection state only. Callers
// supply all business labels, status wording, warnings, and action callbacks,
// and remain responsible for identity verification, authorization decisions,
// networking, and execution.
package approval
