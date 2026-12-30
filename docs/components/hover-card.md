# Hover Card (`ui/hovercard`)

`ui/hovercard` provides anchored, read-only rich preview cards (`HoverCard-01`..`03`) for inline file references, work sessions, documentation anchors, and dense workspace lists.

## When to Use Each Overlay

| Surface | Package / API | Responsibility |
| --- | --- | --- |
| Short plain hint | `ui.Element.Tooltip` | Shows a brief label on hover or keyboard focus and lets pointer input pass through. |
| Read-only rich preview | `hovercard.HoverCard` | Shows a summary, path, diff statistics, metrics or scrollable log. Readers can enter the card to select text or scroll while the trigger keeps its primary action. |
| Interactive hover detail card | `hovercard.HoverCard` with `Interactive: true` | Supports a navigation action. The panel uses `ui.RoleDialog`, stays open while focus is inside and returns focus to the trigger on Escape. |
| Interactive anchored popup | `surface.Popover` | Hosts form fields, pickers or editable drafts. A click can toggle its open signal. Tab reaches its controls after the anchor, and closing with focus inside restores focus. |

Keep default cards read-only. Reserve `Interactive` for a small navigation
action, such as opening a detail view. Use an explicit popup for forms and menus.

## Behavioral Contract

- **Hover & Corridor Timing**
  - Cold hover uses `DefaultOpenDelay` (160 ms), adjusted by the theme's tooltip delay. For a more deliberate preview, set `OpenDelay` to `SlowOpenDelay` (380 ms) and `WarmDelay` to `SlowWarmDelay` (80 ms).
  - Moving off the trigger starts `DefaultCloseDelay` (150 ms); set `Options.CloseDelay` to override it (negative closes immediately on pointer leave). Crossing the gap into the card or back to the trigger within that time keeps the card open. Otherwise the card fades out over 110 ms. A read-only reference inside the card can own a child card in a separate scope. Reading that child keeps its parent open.
- **Scoped Warm Handoff (`hovercard.Scope`)**
  - Share one zero-initialized `hovercard.Scope` across sibling triggers in a window or section. At most one preview can be open in that scope.
  - Hovering a sibling while a card is open or within `DefaultWarmWindow` (320 ms) of a normal close switches previews without another cold delay. `DefaultWarmDelay` is zero. A negative `WarmWindow` disables this shortcut.
  - Read `Scope.Open()` or `Scope.ActiveID()` inside a binding to follow changes. `Scope.Dismiss()` closes the preview, cancels pending hover and clears the warm window while keeping the scope reusable.
- **Keyboard, Focus & Accessibility**
  - Keyboard navigation that gives the trigger visible focus opens the preview immediately.
  - A read-only panel uses `ui.RoleTooltip` and `KeepFocus()`. The trigger's `DescribedBy` relation exposes the preview copy to assistive technology. Tab advances directly to the next focusable element in the document.
  - Interactive cards stay open after pointer exit while focus is in a child popup from a plain Select, `TreeSelect`, `TreeMultiSelect`, a picker with popup search, a DropdownMenu or a click-triggered help tip built directly in the card content.
  - Escape dismisses the open card even when hovered without focus. The preview stays dismissed until the pointer and keyboard focus leave the trigger.
- **Primary Trigger Action & Touch Contract**
  - Attaching `HoverCard` preserves the trigger's primary click or link navigation (`OnClick`, `ui.Link`, `link.Link`) and dismisses the preview on activation.
  - Touch-only environments (`NoAnyHover`, or coarse `NoHover` without a secondary `PointerFine` device) skip hover activation, so the first tap performs the primary action. Hybrid devices still support hover with a fine pointer.
- **Viewport Placement, Scroll & Lifecycle**
  - `PlacementAuto` defaults to `BottomStart`. Other choices include `Bottom`, `BottomEnd`, `TopStart`, `Top`, `TopEnd`, `EndStart`, `End`, `StartStart` and `Start`. The panel defaults to 320 DIP wide with a 6 DIP gap. The 12 DIP edge margin shrinks in tiny viewports. Side placements clamp to available width or fall back to `BottomStart` when side room is below `min(180, preferredWidth)` and vertical space is available.
  - Tall content scrolls inside the card up to `MaxHeight` (340 DIP by default). Scrolling an outer container so the trigger moves more than 12 DIP along either axis or clips out of view closes the card. Resizing the window records a new anchor position.
  - Hiding the window or unmounting the trigger clears pending hover and releases the active preview. Unmounting an open trigger calls `OnOpenChange(false)`. Both `theme.WithReducedMotion` and the system reduced-motion preference disable transitions.
  - `OnOpenChange(true)` runs before the card publishes its panel. If that callback disables the card or transfers ownership, the same callback receives `false` and the content may never be built. On close the reader immediately returns the zero element. The panel can stay mounted during the fade and be reused if the card reopens.

## Complete Consumer Example

Call `hovercard.HoverCard` immediately after creating the trigger. Dynamic
fields on `hovercard.Options` (`Label`, `Disabled`, `Hovered`) accept `prop.Text`
and `prop.Bool` getters directly. The returned
`ui.Reader[ui.Element]` tracks the open panel. For a directly disabled `ui.Text`
trigger, also supply `Options.Disabled` or disable its enclosing container.

Inside `hovercard.Summary(hovercard.SummaryOptions{...})`, `Icon` renders an 18-DIP glyph in a 36x36 rounded well tinted by `IconColor` (zero uses theme secondary text), while `Leading` (`func()`, nil omits) supplies a custom leading visual when `Icon` is nil. `Status` (`func()`, nil omits) adds a trailing read-only badge or status indicator in the header, and `Extra` (`func()`, nil omits) inserts supplementary read-only lines (such as diff statistics or tags) between `Body` and `Metrics`.

Hover over the file to read the summary. Click the same button to select the
file and dismiss its preview.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type WorkspaceNotes struct {
	WindowTheme *theme.Appearance
	Previews    hovercard.Scope
	ActivePath  *ui.Signal[string]
}

func NewWorkspaceNotes() *WorkspaceNotes {
	return &WorkspaceNotes{
		WindowTheme: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}),
		ActivePath:  ui.NewSignal("none"),
	}
}

func (w *WorkspaceNotes) View() {
	theme.AdoptAppearance(w.WindowTheme)
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
		s.Padding(theme.SpaceSection), s.Gap(theme.SpaceControl), s.Align(s.Start),
	).Children(func() {
		const path = "internal/http/router.go"
		chip := button.Button(path, button.Options{})
		chip.OnClick(func() { w.ActivePath.Set(path) })
		hovercard.HoverCard(chip, hovercard.Options{
			ID:        "router-ref",
			Scope:     &w.Previews,
			Placement: hovercard.BottomStart,
		}, func() {
			hovercard.Summary(hovercard.SummaryOptions{
				Icon:      icons.FileCode(),
				Title:     prop.Str("HTTP routing and middleware"),
				Subtitle:  prop.Str(path),
				Monospace: true,
				Body:      prop.Str("Registers health checks, static bundle handlers, and session dispatch routes."),
				Metrics: []hovercard.Metric{
					{Value: "324 lines", Label: "Size"},
					{Value: "+48 / -11", Label: "Delta"},
				},
				FooterIcon: icons.Clock(),
				Footer:     prop.Str("Updated 18m ago"),
			})
		})
		ui.Textf("Active file: %s", w.ActivePath).Role(ui.RoleStatus)
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Workspace notes",
			Width:   640,
			Height:  480,
			Content: ui.View(NewWorkspaceNotes().View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Gallery Forms

- `HoverCard-01`: Inline file, session, and specification reference pills preserving primary click navigation alongside rich read-only summaries.
- `HoverCard-02`: Dense workspace list sharing a single `Scope` for immediate warm cross-row handoff and single-card exclusivity.
- `HoverCard-03`: Directional placement switcher (`BottomStart`, `Top`, `EndStart`, `StartStart`), narrow-viewport edge flipping, and bounded internal log scrolling.

Find all three forms under **Layout, Overlays & Settings → Hover Card** (`#components/module/hover-card`).

[Implementation](../../ui/hovercard)
