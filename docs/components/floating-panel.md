# Floating panel

`ui/floatingpanel` renders an anchored, position-aware floating edit surface for lightweight contextual tasks such as renaming sessions or projects, capturing quick notes, or editing compact multi-field forms. It is an L2 surface component that sits between in-place `ui/editabletext` (zero auxiliary actions, zero surrounding chrome) and centered `surface.Dialog` (heavy blocking workflows).

| Gallery form | Try it |
| --- | --- |
| [FloatingPanel-01 · Session Rename Panel](https://ui.withmila.dev/#components/FloatingPanel-01) | Rename a session from its sidebar row. |
| [FloatingPanel-02 · Quick Note Panel](https://ui.withmila.dev/#components/FloatingPanel-02) | Write and save a multiline note. |
| [FloatingPanel-03 · Composable Form Panel](https://ui.withmila.dev/#components/FloatingPanel-03) | Edit a project's name, default prefix and summary together. |

For native Gallery `-page` indices and entry slugs, see the [floating panel catalog entries](../architecture/catalog-identities.md#current-identity-index).

## When to use `ui/floatingpanel`

- Use `ui/editabletext` when editing a single name or short description strictly in place with no helper actions and plenty of inline width.
- Use `ui/floatingpanel` when editing near a narrow row or button (such as a sidebar session row) and the user benefits from helper actions (insert prefix, AI context rename, checklist insertion), explicit Save/Cancel controls, or a few compact fields without losing visual anchor to the item.
- Use `surface.Dialog` when a workflow requires long forms, destructive confirmations, or centered full-focus interruption.

## Ownership, adoption, and async helpers

Retain one `floatingpanel.State` at a stable address per panel per window. Do not copy the state after first use. Hiding the window pauses presentation and retains its draft. Disabling the host closes the panel. Call `Panel` or `TextPanel` on every build under a stable native key so exit transitions, `OnClose` notifications, and focus return complete cleanly.

In a multi-field `Panel`, the host validates the draft before calling `State.Close()`. If a field needs correction, keep the panel open, show the message alongside the field and focus its bound `ui.Handle` so the user can type the correction immediately.

- **Single vs. multiple triggers**: `Trigger` binds `State.Anchor()` when `TriggerOptions.Anchor` is nil, which supports at most one mounted default trigger per `State` in a build. To mount multiple triggers sharing one `State`, pass a distinct caller-retained `*ui.Handle` in `TriggerOptions.Anchor` and key each trigger.
- **`Source` and `OnConfirm`**: Pass a host-owned `Source` with a nonempty stable `ID`, monotonic `Revision`, and current `Value`. `OnConfirm` receives a `Change{ID, Revision, Value}` with the text verbatim. Check the ID and revision against the current host data at adoption time. Return nil only after saving the change and advancing the revision. Return an error if the request is stale or invalid. While the panel's source stays unchanged, it keeps the draft open, reports the error with `ui.RoleAlert`, and refocuses the input.
- **Source refresh**: A new revision of the same ID replaces the draft with `Source.Value` and clears the error on the next build. A different ID closes the old panel. Reopening with `OpenDraft` or a fresh `Open` starts from the current source without an old draft or error. Calling `SetDraft` after `Open` and before the next build preserves the preset draft. Set `ConfirmUnchanged` to submit unchanged text. Confirmation of unchanged text closes without calling `OnConfirm` by default.
- **Synchronous vs. asynchronous helpers**: Synchronous in-panel helpers (such as inserting a prefix or resetting to the original value) may call `State.ReplaceDraft(sourceID, value)` as a source-ID check. Asynchronous helpers (such as AI-suggested titles) must capture `tok := state.DraftToken()` before starting background work and apply the result on the UI thread (for example via `Window.Update`) with `state.ReplaceDraftForToken(tok, value)`. A token binds the open session generation, ID, and revision known to the panel. Closing, reopening, switching items, or passing a new revision to `TextPanel` invalidates the previous token.
- **`OnClose` contract**: `PanelOptions.OnClose` fires at most once per open-to-close transition across every close path (Cancel, header close, Escape, backdrop click, accepted or unchanged `TextPanel` confirmation, host `State.Close()`, and `Source.ID` replacement), and never when validation keeps the panel open.

```go
package floatingpanelexample

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type SessionRename struct {
	Panel  floatingpanel.State
	Row    ui.Handle
	Source floatingpanel.Source
	Prefix string
}

func (m *SessionRename) View(c *ui.Context) {
	if m.Source.ID == "" {
		m.Source = floatingpanel.Source{ID: "session-101/title", Revision: 1, Value: "Audit cache pipeline"}
		m.Prefix = "atlas-"
	}
	ui.Row(c).AlignItems(ui.Center).Gap(8).Bind(&m.Row).Children(func() {
		ui.Text(c, m.Source.Value)
		button.IconButton(c, "Rename session", icons.Pencil(), button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		}).OnClick(func() {
			m.Panel.OpenDraft(&m.Row, m.Source)
		})
	})

	c.Key("session-rename-panel")
	floatingpanel.TextPanel(c, &m.Panel, m.Source, floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title:     "Rename session",
			Subtitle:  "Atlas Workspace",
			Icon:      icons.Pencil(),
			Placement: floatingpanel.PlacementRight,
			Backdrop:  floatingpanel.BackdropScrim,
		},
		Label:       "Session name",
		Placeholder: "Enter a new session name",
		Actions: func() {
			c.Key("insert-prefix")
			button.Button(c, "+ "+m.Prefix, button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				draft := m.Panel.Draft()
				if !strings.HasPrefix(draft, m.Prefix) {
					m.Panel.ReplaceDraft(m.Source.ID, m.Prefix+draft)
				}
			})
			c.Key("apply-suggestion")
			button.Button(c, "Suggest", button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).OnClick(func() {
				// Capture DraftToken before async work; apply via Window.Update on the UI thread.
				tok := m.Panel.DraftToken()
				if m.Panel.ReplaceDraftForToken(tok, "Cache pipeline audit") {
					m.Panel.SelectDraft()
				}
			})
		},
		OnConfirm: func(ch floatingpanel.Change) error {
			if ch.ID != m.Source.ID || ch.Revision != m.Source.Revision {
				return errors.New("The session changed. Review the latest name.")
			}
			if strings.TrimSpace(ch.Value) == "" {
				return errors.New("Session name is required.")
			}
			m.Source.Value = ch.Value
			m.Source.Revision++
			return nil
		},
	})
}
```

## Anchoring, scrolling, backdrop, motion, and focus

- **Anchor placement and scrolling**: `PlacementAuto` prefers below the anchor and flips above when viewport space is tighter below; `PlacementRight` opens beside a sidebar row and falls back to the left or below when narrow; `PlacementAbove` anchors its bottom edge above the trigger and grows upward. Final coordinates clamp inside the window using the current layout height with a 12 DIP edge margin, and the panel body scrolls inside a `ui.Scroll` region so header and footer controls stay reachable even on short windows or after validation messages appear. Cached anchor bounds stay tied to their handle and clear whenever the active anchor changes.
- **Backdrop styles**: `BackdropScrim` (default) uses a light ambient veil with zero blur readback overhead so large windows stay smooth; `BackdropNone` leaves the background clear while keeping outside-click dismissal active; `BackdropBlur` opts into a subtle static frosted backdrop blur (`glass.Blur`).
- **Modal scope, focus return, and paint-only exit**: While open, the panel establishes a modal overlay scope with `Escape` and outside-click dismissal. The moment close begins, the modal scope releases immediately, underlying controls return to Tab and accessibility immediately, and focus returns to the anchor handle—or to `PanelOptions.FallbackFocus` / `State.Anchor()` when the anchor has disappeared without leaving a pending focus request on an unmounted handle—while the visual copy glides out inertly via paint-only `AnimatePose`. Both entrance and exit run paint-only without rebuilding the surrounding window tree.
- **Text input keys and selection**: Single-line `TextPanel` selects all text on open and confirms on `Enter`. The editor is read-only while `Busy`. Multiline inputs default to 3–6 rows. Multiline `TextPanel` places the caret at the end on open, keeps `Enter` for newlines, and confirms on `Cmd/Ctrl+Enter`. Explicit `State.SelectDraft()` selects the entire draft in both single-line and multiline modes. Active IME composition guards both `Escape` and submit keys (`Enter` and `Cmd/Ctrl+Enter`) so candidate selection or cancellation never submits or closes the panel prematurely.
- **Reduced motion**: Setting `ReduceMotion: true` or enabling the OS reduced-motion preference jumps open/close transitions immediately with zero animation frames; toggling reduced motion while already open never replays the entrance animation, and enabling it partway through exit settles immediately.

[Implementation](../../ui/floatingpanel)
