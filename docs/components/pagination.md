# Pagination

`ui/table` provides two complementary pagination controls in `ui/table/pagination.go`:

- `table.PageNav` (`Pagination-01`): compact 1-based page-number navigation with previous/next arrows, a centered five-page sliding window, and a spring-animated circular current-page mark.
- `table.Pagination` (`Pagination-02`): displays the page number, page size, loaded count and total (unknown for `Total < 0`). `More` selects Load more independently of the total. It is enabled when not disabled (via chained `.Disabled(...)` or an ancestor), `HasMore` is true, `Busy` is false and `OnNext` is supplied; when disabled, the root and navigation buttons become disabled and suppress `OnPrevious`/`OnNext`. When `Busy` is true, the root reports its busy state, renders an inline `RoleStatus` loading notice, shows progress on the `LoadingButton` next/load-more action and blocks navigation clicks.

| Form | Public API | Responsibility |
| --- | --- | --- |
| `Pagination-01` Page Number Pagination | `table.PageNav`, `table.PageNavOptions` | Bounded 1-based page navigation (`page`, `pageCount` arguments, `OnPageChange`) with five-page conveyor window and traveling active disc |
| `Pagination-02` Load More Pagination | `table.Pagination`, `table.PageOptions` | Page and collection counts with previous/next or load-more (`More: true`, truthful `Total < 0`) |

## Complete Consumer Example

```go
package projectlist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type PageState struct {
	Page, PageCount *ui.Signal[int]
	Loading         *ui.Signal[bool]
}

func NewPageState(count int) *PageState {
	return &PageState{
		Page:      ui.NewSignal(1),
		PageCount: ui.NewSignal(count),
		Loading:   ui.NewSignal(false),
	}
}

func (p *PageState) View() {
	ui.Current().SetTheme(theme.Theme(false))
	ui.Column().Style(s.Gap(16), s.Padding(24)).Children(func() {
		table.PageNav(p.Page.Get, p.PageCount.Get, table.PageNavOptions{
			Label:        prop.Str("Projects pagination"),
			Busy:         p.Loading.Get,
			OnPageChange: p.Page.Set,
		})
	})
}
```

Mount `NewPageState(6).View` for a six-page collection. The example sets
the window's light theme. Omit `SetTheme` when the host manages appearance.

`table.PageNav` accepts either static `int` or `func() int` readers for `page`
and `pageCount`, and `prop.Text`/`prop.Bool` readers inside `PageNavOptions`.
`table.Pagination` accepts reactive function readers on `PageOptions`. Updating
the page signal moves the indicator without rebuilding the host view.

## Five-Page Window and Continuous Motion (`table.PageNav`)

`PageNav` displays `min(5, PageCount)` consecutive page buttons between previous and next chevron buttons on a uniform 34 DIP circular slot rhythm (2 DIP gap, 36 DIP pitch). Collections with fewer than five pages shrink to their actual slot count and remain centered in the gallery; this intentionally preserves compact desktop density:

1. **Clamped centered window**: For `PageCount > 5`, the visible window start is `clamp(page-2, 1, PageCount-4)`. Pages `1..3` show `1..5`; advancing past the center shifts the five-page window so the selected page stays centered until the trailing boundary `PageCount-4..PageCount` clamps cleanly. For example, on a six-page range starting at `1 (2) 3 4 5`, clicking `5` shifts the window to `2 3 4 (5) 6`, sliding `6` in from the trailing edge while `1` leaves at the leading edge. Page numbers increase from left to right in LTR and from right to left in RTL. Both chevrons, the moving numerals and the current-page mark follow the parent’s layout direction, including direction changes during motion.
2. **Coupled native springs**: The current-page mark and the numeral belt use independent `ui.NewAnimated` values with spring motion. When the window stays stationary (such as `Page 1 → 2 → 3`), only the circular mark travels across slots. When the window shifts (such as `Page 3 → 4` or `Page 2 → 5` on a 6+ page collection), the numeral belt glides and edge-fades incoming and outgoing pages while the active mark springs to the target slot.
3. **Interruptible mid-flight transitions**: Rapid consecutive clicks, reverse clicks, and external `Page` updates retarget both springs from their current in-flight velocity and position without losing clicks, emitting duplicate callbacks, or overwriting newer host state with stale animation snapshots. Window shifts of one or two slots retain this continuous motion. Larger shifts enter from 1.5 slots before the destination (clamped to valid window bounds), preserving direction without sweeping unrelated intermediate pages.
4. **Structural jumps and reduced motion**: Initial mount and changes to `PageCount` start at the supplied page. While reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system reduced motion preference) is active, positions update immediately. Restoring motion starts both springs at rest, and subsequent navigation animates normally. After motion settles, the control requests no further frames.
5. **Bounded O(1) construction**: Page positions, spring displacement and transient-page lookup use integer page differences relative to the target window before conversion to DIP coordinates, retaining the 36 DIP pitch at very large page numbers. Even on billion-page collections and large jumps (`Page 1 → Page 1000000000`), `PageNav` builds only the active five-page window plus any numerals currently crossing the visible fade aperture.

## Ownership, Accessibility and Unknown Totals

- **Caller-owned state**: `Page` and `PageCount` are caller-supplied 1-based facts. `PageCount <= 0` renders an empty `RoleNavigation` landmark without inventing page `1`. Out-of-range `Page` values clamp visually into `1..PageCount` during rendering without mutating caller state or invoking `OnPageChange`.
- **Explicit user intent**: `OnPageChange` (`func(page int)`) fires once per user activation (clicking a non-current page number or an enabled previous/next arrow) with a target in `1..PageCount`. Clicking the already active page, activating while `Disabled` or `Busy`, or supplying a `nil` `OnPageChange` never emits.
- **Native keyboard and screen-reader semantics**: The root carries `ui.RoleNavigation` (default localized label `"分页导航"` / `"Pagination"`). Each page button is a `button.Button` keyed by its page number, so keyboard focus stays on the logical page button while that page remains an interactive button in the five-page window. In both directions, Tab visits the available previous button, page buttons in ascending page order, and the available next button. The active page button carries `Current(ui.CurrentPage)` (`aria-current="page"`), boundary arrows disable at `Page <= 1` and `Page >= PageCount`, and outgoing numerals and fully faded incoming buttons skip pointer and keyboard input. The host’s current page remains available to assistive technology during entry.
- **Busy and disabled appearance**. In `table.PageNav`, `Busy` marks the group busy, blocks navigation and dims the group to 72% opacity while enabled. Chaining `.Disabled(...)` uses the theme's disabled text, surface and border for the current page, removes its shadow, and dims the other page numbers to 55% and the arrows to 60%. In `table.Pagination`, chaining `.Disabled(...)` disables the root and navigation buttons. `Busy` marks the root and actions busy, displays a localized `RoleStatus` hint beside the counts and shows progress on the Next or Load more button. Both states suppress navigation callbacks.
- **Footer composition (`table.Pagination`)**: Tabular status figures (and the inline `RoleStatus` loading hint when busy) sit at the leading edge; previous/next actions remain grouped at the trailing edge. When space is insufficient, the action group wraps below the status.
- **Truthful unknown totals (`table.Pagination`)**: Do not fabricate a synthetic `PageCount` when a backend stream or cursor query does not know the total count. Use `table.Pagination` with `Total: func() int { return -1 }` and `HasMore` (plus `More: true` for append-style `"加载更多"` / `"Load more"`):

```go
table.Pagination(table.PageOptions{
	Page:     page.Get,
	PageSize: func() int { return 20 },
	Loaded:   func() int { return len(events.Get()) },
	Total:    func() int { return -1 },
	HasMore:  hasNextCursor.Get,
	More:     true,
	Busy:     loadingMore.Get,
	OnNext:   requestMoreEvents, // OnNext and OnPrevious both take func().
})
```

Here `page`, `events`, `hasNextCursor` and `loadingMore` are host signals for
the page number, event slice, cursor availability and request state.
`requestMoreEvents` starts the host's next request.

Collection-level query inputs, sort state, and row virtualization stay with [Table](table.md) and [Information lists](list.md); pagination controls emit navigation intent only and never fetch or slice caller data implicitly.

## Page motion

`Pagination-01` couples the five-page window shift with active-disc motion using native MyGo buttons and springs.

[Implementation](../../ui/table)
