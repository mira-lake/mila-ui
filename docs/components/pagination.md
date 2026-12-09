# Pagination

`ui/table` provides two complementary pagination controls in `ui/table/pagination.go`:

- `table.PageNav` (`Pagination-01`): compact 1-based page-number navigation with previous/next arrows, a centered five-page sliding window, and a spring-animated circular current-page mark.
- `table.Pagination` (`Pagination-02`): displays the page number, page size, loaded count and total (unknown for `Total < 0`). `More` selects Load more independently of the total. It is enabled when `Disabled` is false, `HasMore` is true, `Busy` is false and `OnNext` is supplied; when `Disabled` is true, the root and navigation buttons become disabled and suppress `OnPrevious`/`OnNext`. When `Busy` is true, the root sets `.Busy(true)`, renders an inline `RoleStatus` loading notice, shows progress on the `LoadingButton` next/load-more action and blocks navigation clicks.

| Form | Public API | Responsibility |
| --- | --- | --- |
| `Pagination-01` Page Number Pagination | `table.PageNav`, `table.PageNavOptions` | Bounded 1-based page navigation (`Page`, `PageCount`, `OnPageChange`) with five-page conveyor window and traveling active disc |
| `Pagination-02` Collection Status and Load More Pagination | `table.Pagination`, `table.PageOptions` | Page and collection counts with previous/next or load-more (`More: true`, truthful `Total < 0`) |

## Complete Consumer Example

```go
package projectlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type PageState struct {
	Page      int
	PageCount int
	Loading   bool
}

func (s *PageState) View(c *ui.Context) {
	c.SetTheme(theme.Theme(false))
	ui.Column(c).Gap(16).Padding(24).Children(func() {
		table.PageNav(c.Key("projects-pager"), table.PageNavOptions{
			Label:     "Projects pagination",
			Page:      s.Page,
			PageCount: s.PageCount,
			Busy:      s.Loading,
			OnPageChange: func(next int) {
				s.Page = next
			},
		})
	})
}
```

## Five-Page Window and Continuous Motion (`table.PageNav`)

`PageNav` displays `min(5, PageCount)` consecutive page buttons between previous and next chevron buttons on a uniform 34 DIP circular slot rhythm (2 DIP gap, 36 DIP pitch). Collections with fewer than five pages shrink to their actual slot count and remain centered in the gallery; this intentionally preserves compact desktop density:

1. **Clamped centered window**: For `PageCount > 5`, the visible window start is `clamp(page-2, 1, PageCount-4)`. Pages `1..3` show `1..5`; advancing past the center shifts the five-page window so the selected page stays centered until the trailing boundary `PageCount-4..PageCount` clamps cleanly. For example, on a six-page range starting at `1 (2) 3 4 5`, clicking `5` shifts the window to `2 3 4 (5) 6`, sliding `6` in from the trailing edge while `1` leaves at the leading edge. Page numbers increase from left to right in LTR and from right to left in RTL. Both chevrons, the moving numerals and the current-page mark follow the parent’s layout direction, including direction changes during motion.
2. **Coupled native springs**: The circular current-page mark (`mark-x`) and the numeral conveyor (`belt-x`) use independent `Element.Spring` tracks on a keyed child of the navigation root, outside the moving buttons. When the window stays stationary (such as `Page 1 → 2 → 3`), only the circular mark travels across slots. When the window shifts (such as `Page 3 → 4` or `Page 2 → 5` on a 6+ page collection), the numeral belt glides and edge-fades incoming and outgoing pages while the active mark springs to the target slot.
3. **Interruptible mid-flight transitions**: Rapid consecutive clicks, reverse clicks, and external `Page` updates retarget both springs from their current in-flight velocity and position without losing clicks, emitting duplicate callbacks, or overwriting newer host state with stale animation snapshots. Window shifts of one or two slots retain this continuous motion. Larger shifts enter from 1.5 slots before the destination (clamped to valid window bounds), preserving direction without sweeping unrelated intermediate pages.
4. **Structural jumps and reduced motion**: Initial mount and changes to `PageCount` start at the supplied page. While `PageNavOptions.ReduceMotion` or `c.Preferences().ReduceMotion` is active, positions update immediately. Restoring motion starts both springs at rest, and subsequent navigation animates normally. Once settled, `!FramePending()` holds with zero background wakeups.
5. **Bounded O(1) construction**: Page positions, spring displacement and transient-page lookup use integer page differences relative to the target window before conversion to DIP coordinates, retaining the 36 DIP pitch at very large page numbers. Even on billion-page collections and large jumps (`Page 1 → Page 1000000000`), `PageNav` builds only the active five-page window plus any numerals currently crossing the visible fade aperture.

## Ownership, Accessibility and Unknown Totals

- **Caller-owned state**: `Page` and `PageCount` are caller-supplied 1-based facts. `PageCount <= 0` renders an empty `RoleNavigation` landmark without inventing page `1`. Out-of-range `Page` values clamp visually into `1..PageCount` during rendering without mutating caller state or invoking `OnPageChange`.
- **Explicit user intent**: `OnPageChange` fires once per user activation (clicking a non-current page number or an enabled previous/next arrow) with a target in `1..PageCount`. Clicking the already active page, activating while `Disabled` or `Busy`, or supplying a `nil` `OnPageChange` never emits.
- **Native keyboard and screen-reader semantics**: The root carries `ui.RoleNavigation` (default localized label `"分页导航"` / `"Pagination"`). Each page button is a native `ui.ButtonBase` keyed by its page number (`pageNavItemKey{page}`), so keyboard focus stays on the logical page button while that page remains an interactive button in the five-page window. In both directions, Tab visits the available previous button, page buttons in ascending page order, and the available next button. The active page button carries `Current(ui.CurrentPage)` (`aria-current="page"`), boundary arrows disable at `Page <= 1` and `Page >= PageCount`, and outgoing numerals and fully faded incoming buttons skip pointer and keyboard input. The host’s current page remains available to assistive technology during entry.
- **Busy and disabled appearance**: In `table.PageNav`, `Busy` retains `aria-busy`, blocks navigation and softly dims the group to 72% when not disabled; `Disabled` keeps the current numeral and circular mark at 78% opacity, removes its shadow, dims other numerals to 45% and arrows to 60%, and in dark mode the current mark stays brighter than pressed and hovered ordinary pages. In `table.Pagination`, `PageOptions.Disabled` marks the root and both navigation buttons disabled and suppresses `OnPrevious`/`OnNext`; `Busy: true` marks the root with `.Busy(true)`, displays an inline localized `RoleStatus` loading hint beside the tabular status text, passes `Busy: true` to the Previous button (when present, i.e., `More: false`) and the `button.LoadingButton` Next / Load more action (displaying progress), and suppresses click handlers on both buttons.
- **Footer composition (`table.Pagination`)**: Tabular status figures (and the inline `RoleStatus` loading hint when busy) sit at the leading edge; previous/next actions remain grouped at the trailing edge. When space is insufficient, the action group wraps below the status.
- **Truthful unknown totals (`table.Pagination`)**: Do not fabricate a synthetic `PageCount` when a backend stream or cursor query does not know the total count. Use `table.Pagination` with `Total: -1` and `HasMore` (plus `More: true` for append-style `"加载更多"` / `"Load more"`):

```go
table.Pagination(c.Key("events-pager"), table.PageOptions{
	Page:     page,
	PageSize: 20,
	Loaded:   len(events),
	Total:    -1, // unknown total; never fabricated as a final page
	HasMore:  hasNextCursor,
	More:     true,
	Busy:     loadingMore,
	OnNext:   requestMoreEvents,
})
```

 Collection-level query inputs, sort state, and row virtualization stay with [Table](table.md) and [Information lists](list.md); pagination controls emit navigation intent only and never fetch or slice caller data implicitly.

## Page motion

`Pagination-01` couples the five-page window shift with active-disc motion using native MyGo buttons and springs.

[Implementation](../../ui/table)
