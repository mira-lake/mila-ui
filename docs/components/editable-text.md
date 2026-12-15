# Editable text

`ui/editabletext` edits an ordinary name or short description in place as an
atomic control. For AI rewrite proposals, see [Inline edit](inline-edit.md).

| Code | Form | Slug | Page |
| --- | --- | --- | --- |
| `EditableText-01` | Editable Names | `editable-text-name` | 590 |
| `EditableText-02` | Editable Description | `editable-text-description` | 591 |

## Ownership and adoption

Retain one `State` at a stable address per field per window. Give every field a
nonempty stable `Source.ID` (for example `project-8/title`) independent of its text.
Pass the host's current source directly as the second argument to
`editabletext.Text`—either a static `editabletext.Source` or a reactive reader
such as `m.Source.Get`. `Source.Value`
holds the adopted text. `State.Draft()` includes unconfirmed input.
`Change` asks the host to adopt the edit. Persistence stays with the host.

```go
package editableexample

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type ProjectTitle struct {
	Editor editabletext.State
	Source *ui.Signal[editabletext.Source]
}

func (m *ProjectTitle) View() {
	if m.Source == nil {
		m.Source = ui.NewSignal(editabletext.Source{ID: "project-8/title", Revision: 1, Value: "Atlas workspace"})
	}
	editabletext.Text(&m.Editor, m.Source.Get, editabletext.Options{
		Label:      prop.Str("Project name"),
		FontSize:   20,
		FontWeight: 600,
		OnConfirm: func(q editabletext.Change) error {
			if strings.TrimSpace(q.Value) == "" {
				return errors.New("Enter a project name")
			}
			if utf8.RuneCountInString(q.Value) > 160 {
				return errors.New("Use 160 characters or fewer")
			}
			current := m.Source.Peek()
			if q.ID != current.ID || q.Revision != current.Revision {
				return errors.New("Project changed. Review the latest name")
			}
			current.Value = q.Value
			current.Revision++
			m.Source.Set(current)
			return nil
		},
	})
}
```

`OnConfirm` receives exact text without trimming or normalization. Return an error
to retain the draft, show the host's error and return focus to the editor. Typing
or external replacement clears the stale error. Returning nil ends editing;
only updating `Source` changes the displayed business value. No success message,
optimistic saved value, pending job, retry storage or automatic persistence is
created. Confirming an unchanged value closes without invoking the host. Empty
and whitespace text are allowed by the control. The host callback above rejects
blank names and limits names to 160 Unicode code points. The Gallery examples
and their copyable usage apply the same limit to names and descriptions, and
accept empty descriptions.

For asynchronous persistence, the host owns the request, pending/error display,
and adoption policy. Carry `Change.ID` and `Change.Revision` to the result and
check both against the current object before adopting it. Do not apply a result
through whichever object happens to be selected. The control deliberately does
not provide an asynchronous save state machine. A nil handler is read-only.

## Activation, keys and focus

- Click the text or pencil, or focus the text and press Enter/F2. All text is
  selected on activation with the viewport at the beginning. Names use selectable native text while reading, with
  an ellipsis when clipped and the complete value in the tooltip and clipboard.
  Descriptions use a borderless, caret-free native read-only editor.
- Single-line Enter confirms. Multiline Enter (including Shift+Enter) inserts a
  newline; Ctrl+Enter or Command+Enter confirms. IME composition owns its keys;
  selecting a Chinese candidate with Enter does not confirm the field.
- Escape cancels. Confirm and cancel buttons participate in the same focus
  group, so moving from input to an action does not trigger blur cancellation.
- Leaving the whole control cancels without adopting and leaves focus at its
  destination. Explicit confirmation/cancellation returns focus to the text.
  The host handler is invoked once; bound input is applied before pointer actions,
  and keyboard confirmation reads the native key's current text.
- `ReadOnly`, chaining `.Disabled(...)`, an empty object ID or a nil handler prevents activation.
  Becoming unavailable cancels the current draft. Read-only text can be copied;
  disabled text does not take input.

## External replacement and current-draft rules

Publish a new `Source` with `m.Source.Set(next)`. Changing any field replaces
the draft, including during editing. Advance `Revision` for an explicit replacement even
when the string is identical. A same-ID update keeps editing open and selects
the replacement. A different ID closes editing. Switching back shows the host's
value. Wrap the control in `ui.DynamicOn` when switching between separate state owners.

`ReplaceDraft(id, text)` directly replaces or clears the matching current draft;
a different ID is rejected. Replacement opens editing so unadopted text never
appears as the reading value. `Cancel()` directly discards it. These operations
reset native undo and composition and keep no hidden recovery
copy. They require no draft-save acknowledgement. Call state methods on the UI
thread. Never copy an active state or share it across mounts or windows.

## Typography and width

`FontSize` and `FontWeight` default to the body style (14 DIP / 400). Titles can
use 20 / 600. Reading and editing use the same typography, line height,
padding and reserved 60 DIP action area; activation changes the field's face,
not the baseline or wrap width. No geometry animation is used. The native focus
ring is replaced with the editing border and a subtle reading-state border for
keyboard focus and explicit focus return. A faint reading-state hover surface
connects the text with its fixed action position. Check and cancel retain their
quiet appearance. Error messages appear below the field
and carry the native alert role; the editor carries invalid state.

Set `Multiline: true` for descriptions. It wraps naturally from one to `MaxLines`
(default four), then scrolls without truncation in both modes. Returning to
reading after confirmation, cancellation or a source replacement positions the
description at its beginning. Long single-line names are ellipsized while
reading; editing still selects and scrolls the complete value horizontally. The root fills its available width and permits
shrinking. The gallery's narrow option uses 260 DIP.

The forms live within the existing Input navigation module. Their surrounding
controls expose local host replacement and object switching for inspection; no
session rename service is connected.

[Implementation](../../ui/editabletext)
