---
packages: ["ui/enveditor"]
---

# EnvEditor (`ui/enveditor`)

Controlled plaintext key/value pair editor (`Editor`) with stable row identity, optional `.env` name/duplicate validation, and literal `.env` parse/format helpers.

## Use / Do Not Use

- Use `enveditor.Editor` for editing environment variable lists (`Options.Environment: true`) or arbitrary plaintext key/value pairs (`Options.Environment: false`).
- Use `enveditor.Parse`, `enveditor.Format`, and `enveditor.Validate` for literal `.env` import, canonical quoted export, and row-level diagnostics without shell interpolation.
- Do not use for secrets requiring masked password inputs or encrypted storage; all values render and export as plaintext.
- Do not derive `Variable.ID` from `Variable.Key`; `ID` must stay stable across renames, reordering, and blank-key drafts.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/enveditor`.
- Primary call: `enveditor.Editor(c, s, values, o)` with `*enveditor.State`, `[]enveditor.Variable`, and `enveditor.Options`.
- Literal `.env` helpers: `enveditor.Parse`, `enveditor.Format`, `enveditor.Validate`, `enveditor.ValidName`, `enveditor.Pair`, and `enveditor.Problem`.
- Forms: `EnvEditor-01` (key/value and `.env` import/export editor).

## State, Identity & Host Ownership

- Key `enveditor.Editor` with `c.Key(...)` and retain one `*enveditor.State` per editor and window at a stable address (zero value is ready; never copy after use; mutate on UI thread only).
- No public `Close()` method exists on `ui/enveditor`.
- The host owns `values` (`[]enveditor.Variable`) and adoption: `Options.OnChange` delivers a detached full replacement slice after edits, additions, removals, or imports; leaving `OnChange == nil` makes the editor read-only.

## Key Contracts & Pitfalls

- If the host does not adopt the slice passed to `Options.OnChange`, the next frame restores host values; an `.env` import dialog closes only when the next build receives the exact proposed list (otherwise the paste draft remains open).
- External `values` updates reuse surviving row editors and synchronize only changed text so unrelated selection, IME composition, and undo history stay intact.
- `enveditor.Parse` never performs shell variable expansion or command execution (`$` stays literal) and rejects malformed text atomically with a `*enveditor.Problem` location (`Problem.Error()` omits assignment values).
- `enveditor.ValidName` (`[A-Za-z_][A-Za-z0-9_]*`) and duplicate-key checks apply only when `Options.Environment` is true; ordinary key/value mode imposes no `.env` naming rules.

## Related & Next Hop

- Forms and structured field patterns: [patterns-forms.md](../patterns-forms.md)
- Inline text renaming: [editable-text.md](editable-text.md)
