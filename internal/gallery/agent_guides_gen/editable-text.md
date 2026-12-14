---
packages: ["ui/editabletext"]
---

# EditableText (`ui/editabletext`)

In-place object-bound plain text reader and editor (`Text`) supporting click/F2 activation, single-line or multiline drafting, and revision-checked host confirmation.

## Use / Do Not Use

- Use `editabletext.Text` for inline object titles, descriptions, or session names where reading and editing share typography and layout width.
- Use `editabletext.Options.Multiline: true` for multi-line descriptions (`Enter` inserts newlines; `Ctrl/Command+Enter` confirms), or single-line mode (`Enter` confirms).
- Do not use when narrow containers or helper buttons are needed during rename; use `floatingpanel.TextPanel` ([floating-panel.md](floating-panel.md)).
- Do not use for plain always-open form fields; use `ui/input` or `ui/textarea`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/editabletext`.
- Primary call: `editabletext.Text(st, source, o) ui.Element` with `*editabletext.State`, `source` (`editabletext.SourceValue`: static `editabletext.Source` or a `func() editabletext.Source` getter from a signal or memo, not `*ui.Signal` or `*ui.Memo` directly), `editabletext.Options` (`Label`, `Placeholder` `prop.Text`; `FontSize`, `FontWeight`, `Multiline`, `MaxLines`; `ReadOnly prop.Bool`; `OnConfirm func(Change) error`), and `editabletext.Change`. Disable via native `.Disabled(...)` on the returned element or an ancestor.
- Forms: `EditableText-01..02` (single-line editable names, multiline editable description).

## State, Identity & Host Ownership

- Retain one `*editabletext.State` per field at a stable address (never copy after use or share across views; zero value is ready). Passing `nil` for `st` panics; wrap in `ui.DynamicOn` when switching `*editabletext.State` owners.
- Set a stable non-empty `Source.ID` (never derived from `Source.Value`) and bump `Source.Revision` on every external replacement, even if `Value` is unchanged; pass a reactive `func() editabletext.Source` getter (from a signal or memo) as `source`.
- No public `Close()` method exists on `ui/editabletext`; release `*editabletext.State` when retiring the host object.
- The host owns persistence and adoption: `Options.OnConfirm(Change)` receives untrimmed `Change.Value` with `Change.ID` and `Change.Revision`; check both before adopting asynchronously.

## Key Contracts & Pitfalls

- Returning an error from `Options.OnConfirm` keeps the editor open with the draft and surfaces the error message; returning `nil` exits editing without mutating `Source` (update `Source` in the host to adopt).
- Confirming unchanged text closes editing without calling `Options.OnConfirm`; a nil `Options.OnConfirm` behaves as `Options.ReadOnly`.
- Unmodified `Escape` or focus leaving the control cancels editing and returns focus only on explicit confirm/cancel (never stealing focus on blur).
- External `Source` updates overwrite `State.Draft()` even while editing, and changing `Source.ID` closes active editing; `State.ReplaceDraft(id, value)` discards native undo and IME state on the next update (`State.Cancel()` discards the draft immediately).

## Related & Next Hop

- Forms and input selection guide: [patterns-forms.md](../patterns-forms.md)
- Anchored edit panels for narrow headers: [floating-panel.md](floating-panel.md)
