# Floating panel

`ui/floatingpanel` renders an anchored, position-aware floating edit surface for lightweight contextual tasks such as renaming sessions or projects, capturing quick notes, or editing compact multi-field forms. It sits between in-place `ui/editabletext` (zero auxiliary actions, zero surrounding chrome) and centered `surface.Dialog` (heavy blocking workflows).

| Gallery form | Try it |
| --- | --- |
| FloatingPanel-01 · Session Rename Panel | Rename a session from its sidebar row. |
| FloatingPanel-02 · Quick Note Panel | Write and save a multiline note. |
| FloatingPanel-03 · Composable Form Panel | Edit a project's name, default prefix and summary together. |

For native Gallery `-page` indices and entry slugs, see the [floating panel catalog entries](../architecture/catalog-identities.md#current-identity-index).

## When to use `ui/floatingpanel`

- Use `ui/editabletext` when editing a single name or short description strictly in place with no helper actions and plenty of inline width.
- Use `ui/floatingpanel` when editing near a narrow row or button (such as a sidebar session row) and the user benefits from helper actions (insert prefix, AI context rename, checklist insertion), explicit Save/Cancel controls, or a few compact fields without losing visual anchor to the item.
- Use `surface.Dialog` when a workflow requires long forms, destructive confirmations, or centered full-focus interruption.

## Ownership, adoption, and async helpers

If the source getter reads a pending `ui.Async`, `TextPanel` waits for the first source before seeding the draft or accepting confirmation.

Retain one `floatingpanel.State` at a stable address per panel per window. Do not copy the state after first use. Hiding the window pauses presentation and retains its draft; when the window returns during the same active editing session, `TextPanel` restores editor focus and text selection if the editor was focused before hiding (collapsing non-empty selections in right-to-left or bidirectional text to a caret). Disabling the host closes the panel. Keep `Panel` or `TextPanel` mounted even when closed so it can finish exit transitions, call `OnClose` and restore focus.

In a multi-field `Panel`, the host validates the draft before calling `State.Dismiss()`. If a field needs correction, keep the panel open, show the message alongside the field and call `Focus()` on its mounted `ui.Element` so the user can type the correction immediately.

- **Use a distinct anchor for each trigger.** By default, `Trigger` binds `State.Anchor()` when `TriggerOptions.Anchor` is nil, which supports at most one mounted default trigger per `State`. To mount multiple triggers sharing one `State`, pass a distinct caller-retained `*floatingpanel.Anchor` in each `TriggerOptions.Anchor`. For a custom row, call `anchor.Bind(row)` in the branch that mounts it. Unmounting detaches the element. Set `TriggerOptions.OnOpen` to override the default `State.Open(anchor)` call when draft state must be initialized before opening (nil calls `State.Open`).
- **`Source` and `OnConfirm`**: Pass a host-owned `Source` with a nonempty stable `ID`, monotonic `Revision`, and current `Value`. `OnConfirm` receives a `Change{ID, Revision, Value}` with the text verbatim. Check the ID and revision against the current host data at adoption time. Return nil only after saving the change and advancing the revision. Return an error if the request is stale or invalid. While the panel's source stays unchanged, it keeps the draft open, reports the error with `ui.RoleAlert`, and refocuses the input.
- **Bind a changing source** by passing `source func() Source` (such as `m.Source.Get`) directly to `floatingpanel.TextPanel`. A new revision of the same ID replaces the draft with `Source.Value` and clears the error. A different ID closes the old panel. Reopening with `OpenDraft` or a fresh `Open` starts from the current source without an old draft or error. Calling `SetDraft` immediately after `Open` preserves the preset draft. Set `ConfirmUnchanged` to submit unchanged text. Confirmation of unchanged text closes without calling `OnConfirm` by default.
- **Synchronous vs. asynchronous helpers**: Synchronous in-panel helpers (such as inserting a prefix or resetting to the original value) may call `State.ReplaceDraft(sourceID, value)` as a source-ID check. Asynchronous helpers (such as AI-suggested titles) must capture `tok := state.DraftToken()` before starting background work and apply the result on the UI thread (for example via `Window.Update`) with `state.ReplaceDraftForToken(tok, value)`. A token binds the open session generation, ID, and revision known to the panel. Closing, reopening, switching items, or passing a new revision to `TextPanel` invalidates the previous token.
- **`PanelOptions.OnClose`** fires at most once per open-to-close transition across every close path (Cancel, header close, Escape, backdrop click, accepted or unchanged `TextPanel` confirmation, host `State.Dismiss()`, loss of the anchor, and `Source.ID` replacement), and never when validation keeps the panel open.

```go
package floatingpanelexample

import (
	"errors"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type SessionRename struct {
	Panel  floatingpanel.State
	Row    floatingpanel.Anchor
	Source *ui.Signal[floatingpanel.Source]
	Prefix string
}

func (m *SessionRename) View() {
	if m.Source == nil {
		m.Source = ui.NewSignal(floatingpanel.Source{
			ID: "session-101/title", Revision: 1, Value: "Audit cache pipeline",
		})
		m.Prefix = "atlas-"
	}
	row := ui.Row().Style(s.Align(s.Center), s.Gap(8))
	m.Row.Bind(row)
	row.Children(func() {
		ui.Text(func() string { return m.Source.Get().Value })
		button.IconButton("Rename session", icons.Pencil(), button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		}).OnClick(func() {
			m.Panel.OpenDraft(&m.Row, m.Source.Peek())
		})
	})

	floatingpanel.TextPanel(&m.Panel, m.Source.Get, floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title:     prop.Str("Rename session"),
			Subtitle:  prop.Str("Atlas Workspace"),
			Icon:      icons.Pencil(),
			Placement: floatingpanel.PlacementEnd,
			Backdrop:  floatingpanel.BackdropScrim,
		},
		Label:       prop.Str("Session name"),
		Placeholder: prop.Str("Enter a new session name"),
		Actions: func() {
			button.Button("+ "+m.Prefix, button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				draft := m.Panel.Draft()
				if !strings.HasPrefix(draft, m.Prefix) {
					m.Panel.ReplaceDraft(m.Source.Peek().ID, m.Prefix+draft)
				}
			})

			button.Button("Suggest", button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				// For async work, capture the token now and apply the result in Window.Update.
				tok := m.Panel.DraftToken()
				if m.Panel.ReplaceDraftForToken(tok, "Cache pipeline audit") {
					m.Panel.SelectDraft()
				}
			})
		},
		OnConfirm: func(ch floatingpanel.Change) error {
			src := m.Source.Peek()
			if ch.ID != src.ID || ch.Revision != src.Revision {
				return errors.New("The session changed. Review the latest name.")
			}
			if strings.TrimSpace(ch.Value) == "" {
				return errors.New("Session name is required.")
			}
			src.Value = ch.Value
			src.Revision++
			m.Source.Set(src)
			return nil
		},
	})
}
```

## Anchoring, scrolling, backdrop, motion, and focus

- **Place the panel** with `PlacementAuto` to prefer the space below the anchor and flip above when needed. `PlacementEnd` prefers the trailing side of a row and falls back to the leading side or below. `PlacementAbove` prefers to grow upward from the trigger. `PanelOptions.Width` sets the preferred width in DIP when positive (zero defaults to 360 DIP), clamped within 12 DIP viewport margins. Set `PanelOptions.ShowCloseButton` (zero `false`) to render a compact header dismiss button, and `PanelOptions.Configure` (nil omits) to customize the mounted dialog element once per open session without retaining it across unmounts. The panel body uses `ui.ScrollView` so the header and footer stay accessible in short windows and when validation messages appear. Changing the anchor clears cached bounds.
- **Backdrop styles (`BackdropStyle`)**: `PanelOptions.Backdrop` selects the backdrop treatment: `BackdropScrim` (default) uses a light ambient veil with zero blur readback overhead so large windows stay smooth; `BackdropNone` leaves the background clear while keeping outside-click dismissal active; `BackdropBlur` opts into a subtle static frosted backdrop blur (`glass.Blur`).
- **Dismiss the modal panel** with `Escape` or an outside click. Closing releases the modal scope immediately and restores Tab and accessibility access to the underlying controls. Focus returns to the anchor. If it is gone or disabled, the panel tries `PanelOptions.FallbackFocus` and then `State.Anchor()` without queuing focus on an absent element. The exiting panel ignores input. Both transitions use `ui.LivePose` and `ui.LiveOpacity` without rebuilding the surrounding tree.
- **Text input keys and selection**: Single-line `TextPanel` selects all text on open and confirms on `Enter`. The editor is read-only while `Busy`; `TextPanelOptions.BusyText` renders a status row beside a spinner in the panel body while the submit button keeps its label in its loading state. `TextPanelOptions.Label` sets the accessible input name (empty or whitespace-only values fall back to `Title`, and whitespace-only `SubmitLabel`/`CancelLabel` values fall back to localized defaults), and `TextPanelOptions.Actions` renders inside the scrolling body below the editor. In `Multiline` mode, `TextPanelOptions.MinLines` (zero defaults to 3) and `TextPanelOptions.MaxLines` (zero defaults to 6) bound visible rows before scrolling. Multiline `TextPanel` places the caret at the end on open, keeps `Enter` for newlines, and confirms on `Cmd/Ctrl+Enter`. Explicit `State.SelectDraft()` selects the entire draft in both single-line and multiline modes. Active IME composition guards both `Escape` and submit keys (`Enter` and `Cmd/Ctrl+Enter`) so candidate selection or cancellation never submits or closes the panel prematurely.
- **Reduced motion**: Scoping with `theme.WithReducedMotion`, window-level `motion.Adopt`, or enabling the OS reduced-motion preference jumps open/close transitions immediately with zero animation frames; toggling reduced motion while already open never replays the entrance animation, and enabling it partway through exit settles immediately.

[Implementation](../../ui/floatingpanel)
