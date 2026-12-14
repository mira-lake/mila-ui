# Environment Editor

`ui/enveditor` is a composite for plaintext string pairs. `EnvEditor-01`
(Environment Editor, `env-editor`, page 742) lives in **Input & Editing → Input**.
It presents compact paired rows with group copy and inline paste import.

## Controlled ownership

```go
package environmentexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Model struct {
	Editor enveditor.State
	Values *ui.Signal[[]enveditor.Variable]
}

func (m *Model) View() {
	if m.Values == nil {
		m.Values = ui.NewSignalFunc([]enveditor.Variable(nil), nil)
	}
	enveditor.Editor(&m.Editor, m.Values, enveditor.Options{
		Title:       prop.Str("Environment variables"),
		Environment: true,
		OnChange:    m.Values.Set,
	})
}
```

Keep one zero-ready `State` at a stable address per editor/window. Supply unique,
nonempty `Variable.ID` values; names are editable data, never identity. New rows
receive collision-checked IDs. `Editor` accepts any `ui.ListValue[enveditor.Variable]`.
The example uses `ui.NewSignalFunc` with a nil equality function so each
`Set` publishes the list. Use the same signal for external replacements.

`OnChange` receives a detached complete list. Publish it synchronously to
adopt the edit. As soon as the callback returns, the editor reads the host
list again and restores any rejected edits. Import closes only if the list
matches the proposal exactly, including IDs and order. A rejected or transformed
proposal leaves the paste text available and shows an error.

A nil callback or `ReadOnly` (`prop.Bool`) leaves text selectable while preventing edits.
Disabling the returned `ui.Element` (via `.Disabled(...)`) disables the whole control. No file writes,
provider calls or storage are performed.

Rows retain their native fields and signals across insertion, deletion,
reordering, validation and external updates. Updating one row only synchronizes
changed fields; unaffected rows keep selection, IME composition and undo.
Replacing the text of a field follows native replacement semantics and may reset
that field's undo/composition. Host IDs must survive renames. Invalid IDs show
an error instead of mounting ambiguous controls.

Add focuses the new key after host adoption. Once the host removes a row,
focus moves to the preceding key or to the next key when removing the first
row. Removing the only row focuses Add.
Values use a native multiline viewport that grows from one to three visual
lines. Enter inserts a literal newline; longer values scroll without truncation.
Tab navigates normally. Values are always visible plaintext.

Set `Environment: false` for ordinary string pairs: arbitrary and repeated keys
are allowed, and there are no .env actions or name rules. Both modes use the
same row editor.

## Copy and paste

Environment mode validates names inline, including both occurrences of duplicate
names. Empty values are valid. Blank names are unfinished drafts and remain
editable; any invalid row disables Copy .env. When a blank row is newly created
with Add, its inline blank-name error is deferred until the user edits the row,
moves focus away from its key field after focusing it, populates the row from
the host, or presses the primary pointer button on the disabled Copy .env slot. Export never silently drops a
row. While Copy .env is disabled (for invalid IDs or one or more export issues),
an inline `RoleStatus` hint beside the button describes why export is blocked;
the same text is attached as the outer copy slot's tooltip and the button's
accessible description, and a primary pointer press on that slot reveals any
deferred blank-row errors. Name and
duplicate errors mark the key input; unsupported value text marks and describes
the value input. Copy uses the current list and the shared receipt-aware
CopyButton; feedback reflects the actual clipboard write.

Paste .env expands an inline multiline editor beneath the existing rows and
focuses it. Import variables parses on explicit confirmation and appends the
whole batch. Existing rows and blank drafts remain. Duplicate imported names,
collisions with existing names or syntax errors reject the complete batch and
return focus to the editable paste text. Comments-only input also returns
focus to the draft. Invalid host IDs hide the paste panel and preserve its
draft until the IDs are valid again. During composition, the input method
handles Escape and the paste panel stays open. Syntax errors include line and
column. Collisions name the imported assignment. Cancel, Escape in the paste
field, or closing Paste clears the temporary text and leaves existing rows
untouched. Cancel returns focus to Paste. There is no system file chooser or
automatic import on typing.

## Literal .env interchange

`Parse` returns `[]Pair` and `Format` accepts the same pure string data, with no
UI state or identity allocation. `Problem` supplies stable reason codes and
one-based locations. Name and duplicate diagnostics point to the name after
any `export` prefix. Errors omit values. `Validate` reports export row issues.

Supported grammar:

- Names match `[A-Za-z_][A-Za-z0-9_]*`; names are case sensitive and unique.
- LF or CRLF, empty/comment lines, optional `export`, spaces around `=`, empty
  values, Unicode values and extra `=` within values.
- Unquoted values trim surrounding spaces/tabs. `#` begins an inline comment at
  the start of the value or following whitespace; an adjacent `#` is literal.
- Single quotes are literal. Double quotes support `\\`, `\"`, `\$`, `\n`,
  `\r`, `\t`. Both quoted forms allow literal newlines. After a closing quote,
  only whitespace, a comment or the end of the line is allowed.
- Unquoted quotes/backslashes and unsupported escapes are rejected. C0 controls
  other than tab/CR/LF, DEL and invalid UTF-8 are rejected. Parse checks for
  these unsupported characters before checking assignment syntax. Locations
  use the line and one-based Unicode character column. A malformed UTF-8
  sequence identifies its first offending byte.

`Format` always quotes values, escapes special characters and emits LF-terminated
assignments, preserving spaces, quotes, `#`, `$`, backslashes, CR/LF and tabs on
reimport. Comments/formatting are not retained. No environment interpolation,
shell execution or command substitution occurs; `${NAME}` and `$(command)` are
ordinary literal text. Only the documented subset of dotenv syntax is supported.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/enveditor)
