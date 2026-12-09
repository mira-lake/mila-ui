# Hover Card (`ui/hovercard`)

`ui/hovercard` provides anchored, read-only rich preview cards (`HoverCard-01`..`03`) for inline file references, work sessions, documentation anchors, and dense workspace lists.

## When to Use Each Overlay

| Surface | Package / API | Responsibility |
| --- | --- | --- |
| Short plain hint | `ui.Element.Tooltip` | Brief text label on hover/focus; pointer passes through (`IgnoreInput`). |
| Read-only rich preview | `hovercard.HoverCard` | Multi-line summary, path, diff statistics, metrics, or scrollable read-only log; pointer can enter card to read/select text or scroll without stealing focus or blocking trigger click. |
| Interactive hover detail card | `hovercard.HoverCard` (`Interactive: true`, `OpenDelay: hovercard.SlowOpenDelay`) | Heavy hover intelligence card with deliberate 380ms dwell and a single navigation action (exposes `RoleDialog`, stays open while focused inside, restores focus on Escape). |
| Interactive anchored popup | `surface.Popover` | Contains form fields, text inputs, pickers, or editable drafts; opens on explicit click/toggle with modal/top-layer focus restoration. |

Keep default `HoverCard` content read-only, and reserve `Interactive: true` for minimal navigation actions inside slow hover intelligence cards rather than forms or management menus.

## Behavioral Contract

- **Hover & Corridor Timing**:
  - Cold hover rests for `DefaultOpenDelay` (`160ms`) before opening so sweeping across dense interfaces never triggers accidental popups. Heavy intelligence cards use `SlowOpenDelay` (`380ms`) paired with `SlowWarmDelay` (`80ms`) warm-handoff debounce.
  - Moving the pointer off the trigger starts `DefaultCloseDelay` (`150ms`), giving a flicker-free corridor across the gap into the card and back onto the trigger without closing or restarting animations, followed by a `110ms` exit fade. A read-only reference inside the card can own a child HoverCard in a separate scope. Reading that child keeps its parent open.
- **Scoped Warm Handoff (`hovercard.Scope`)**:
  - Sibling triggers that share a caller-owned `*hovercard.Scope` guarantee at most one open preview in that scope.
  - Within `DefaultWarmWindow` (`320ms`) of an open or recently closed sibling card, hovering another trigger in the same scope switches immediately (`DefaultWarmDelay` = `0`, matching `ui/quotapool`) using a calm opacity crossfade rather than repeating full entrance scale motion.
  - `Scope` holds zero `ui.Element` handles or callbacks; keep it on the owning window or section model.
- **Keyboard, Focus & Accessibility**:
  - Keyboard navigation (`FocusVisible`) opens the preview immediately without hover delay.
  - The preview panel sets `Role(ui.RoleTooltip)` and `KeepFocus()`, and attaches `anchor.DescribedBy(panel)` while open so assistive technologies read the preview copy without moving focus into the read-only card. Pressing `Tab` advances directly to the next focusable element in the document.
  - Pressing `Escape` dismisses the open card immediately (even when hovered without focus) and suppresses reopening until pointer and focus leave the trigger.
  - `Scope.IsOpen()` reports whether a card is open, `ActiveID()` identifies it, and `Close()` dismisses it. A negative `WarmWindow` disables warm reopening.
- **Primary Trigger Action & Touch Contract**:
  - Attaching `HoverCard` preserves the trigger's primary click or link navigation (`OnClick`, `ui.Link`, `link.Link`) and dismisses any open preview cleanly upon activation.
  - Pure touch-only environments without any hover-capable pointer (`NoAnyHover: true`, or coarse `NoHover` without a secondary `PointerFine` device) skip hover activation so tapping a trigger executes its primary action directly on the first tap, while hybrid touch + fine mouse/trackpad setups still open on pointer hover.
- **Viewport Placement, Scroll & Lifecycle**:
  - Supports `PlacementAuto` (zero value; resolves to `BottomStart` in `hovercard` and `EndStart` in `sidebar`), `BottomStart`, `Bottom`, `BottomEnd`, `TopStart`, `Top`, `TopEnd`, `EndStart`, `End`, `StartStart`, and `Start` with `AttachEdgeMargin(12)`, `AttachedOrigin()`, and `viewport - 24` geometry clamping across narrow and tiny viewports. Horizontal side placements automatically clamp to available side width or fall back to `BottomStart` when side room is below `min(180, preferredWidth)` and vertical space is available.
  - Tall read-only content scrolls inside the card up to `MaxHeight` (`340` DIP default) without dismissing the card. Scrolling an outer container so the trigger moves more than 12 DIP along either axis or clips out of view closes the card immediately. Resizing the window records a new anchor position.
  - Hiding the window (`c.WindowHidden()`) or unmounting an active or pending trigger releases `Scope` state immediately via `ui.Local` cleanup (and fires `OnOpenChange(false)` when an open trigger unmounts) with zero leaked timers or background frame loops.
  - Respects both `Options.ReduceMotion` and system `c.Preferences().ReduceMotion`.

## Complete Consumer Example

```go
package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type WorkspaceNotes struct {
	WindowTheme *theme.Appearance
	Previews    hovercard.Scope
	ActivePath  string
}

func NewWorkspaceNotes() *WorkspaceNotes {
	return &WorkspaceNotes{
		WindowTheme: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}),
	}
}

func (w *WorkspaceNotes) View(c *ui.Context) {
	theme.Adopt(c, w.WindowTheme)
	ui.Column(c).Fill().Padding(24).Gap(12).Background(c.Theme().Background).Children(func() {
		c.Key("router-ref")
		chip := button.Button(c, "internal/http/router.go", button.Options{})
		chip.OnClick(func() { w.ActivePath = "internal/http/router.go" })

		hovercard.HoverCard(c, chip, hovercard.Options{
			ID:        "router-ref",
			Scope:     &w.Previews,
			Placement: hovercard.BottomStart,
		}, func() {
			hovercard.Summary(c, hovercard.SummaryOptions{
				Icon:       icons.Must("file-code"),
				Title:      "HTTP routing and middleware",
				Subtitle:   "internal/http/router.go",
				Monospace:  true,
				Body:       "Registers health checks, static bundle handlers, and session dispatch routes.",
				Metrics:    []hovercard.Metric{{Value: "324 lines", Label: "Size"}, {Value: "+48 / -11", Label: "Delta"}},
				FooterIcon: icons.Must("clock"),
				Footer:     "Updated 18m ago",
			})
		})
	})
}

func main() {}
```

## Gallery Forms

- `HoverCard-01` (`hover-card-inline`, page `620`): Inline file, session, and specification reference pills preserving primary click navigation alongside rich read-only summaries.
- `HoverCard-02` (`hover-card-handoff`, page `621`): Dense workspace list sharing a single `Scope` for immediate warm cross-row handoff and single-card exclusivity.
- `HoverCard-03` (`hover-card-placement`, page `622`): Directional placement switcher (`BottomStart`, `Top`, `EndStart`, `StartStart`), narrow-viewport edge flipping, and bounded internal log scrolling.

Find all three forms under **Layout, Overlays & Settings → Hover Card** (`#components/module/hover-card`).

[Implementation](../../ui/hovercard)
