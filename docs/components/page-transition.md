# Page transitions

`pagetransition.Region` switches one caller-owned page for another inside a
bounded, clipped region. It adds the direction and timing of a page change
without taking over the page itself: the current page, its identity, the
navigation direction, history, data, scrolling and focus stay with the host.
Use it for workbench panes, settings sections and master/detail surfaces that
the host already switches. Use MyGo's `ui.Router` when the host needs a history,
retained page state and back/forward navigation.

Keep the page ID and direction in signals. Set the direction and then the page
in the same navigation handler. Each page builder should fill the region and
paint an opaque background for `Slide`.

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pagetransition"
)
```

```go
func mainRegion(page *ui.Signal[string], direction *ui.Signal[pagetransition.Direction], conversationPage, changesPage func()) {
	pagetransition.Region(page.Get, pagetransition.Options{
		Effect:    pagetransition.Slide,
		Direction: direction.Get,
	}, func(id string) {
		switch id {
		case "conversation":
			conversationPage()
		case "changes":
			changesPage()
		}
	}).Style(s.Grow(1), s.MinHeight(0))
}
```

`Region` returns the region element. It grows along its parent and clips its
children. The page fills an absolutely positioned layer. Put scrolling and
page chrome inside the page body. A leaving page stops taking input as soon
as its exit starts. During a sequential exit neither page takes input.

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `PageTransition-01` | Effect and direction comparison | Try Fade, Rise, Instant and Slide in either direction |

## Motion contract

| Effect | Use | Enter | Leave | Order |
| --- | --- | --- | --- | --- |
| `Fade` | Peer views: tabs, settings sections | 160 ms, opacity 0→1 | 90 ms, opacity→0 | Old page finishes before the new one appears |
| `Slide` | Deeper navigation and back | 240 ms, 32 DIP from the navigation side | 160 ms, 20 DIP the other way | Both pages overlap at full opacity |
| `Rise` | Top-level navigation change | 180 ms, 10 DIP up into place | 90 ms, opacity→0 | Old page finishes before the new one appears |
| `None` | Host-supplied instant change | Immediate | Immediate | No overlap |

Entering pages decelerate with `cubic-bezier(.23, 1, .32, 1)`; leaving pages use
`EaseIn`. Nothing overshoots or repeats, and every effect settles without a
pending timer. `Forward` brings the page in from the trailing edge (the right in a
left-to-right layout), `Back` from the leading edge, and `Across` is a peer
change. `Across` has no side of its own, so a `Slide` moves like `Forward`;
choose `Fade` for peer changes.

`Slide` keeps both pages at full opacity, so each page should paint an opaque
background to keep the text distinct. The new page covers the old page as it
slides into place. The region follows pane resizes immediately. A page change
during a slide mounts a fresh page for the new identity. During a Fade or Rise
exit, another sequential change replaces the pending destination. The region
uses a one-shot timer for that exit. Hidden or offscreen regions switch
immediately and cancel any pending wait.

Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
preference) selects an in-place fade for new animated swaps. A `None` region
stays instant.

Use `None` for dense pages when rendering both pages during a slide would
exceed the frame budget.

## Identity, state and focus

A page getter backed by `ui.Async` can initially return the zero key. `Region` switches to the first resolved key when it differs.

`page` returns a stable, comparable identity. Bind changing content within
the page. Only a change of identity swaps the page. Avoid array indexes
as identities because the page at an index can change.

The region owns no history. A page that leaves is not retained: rebuilding it
later finds fresh native controls. Persist drafts, selection and scroll state on
the host, keyed by page identity, when the page should return as it was.
Navigation direction is host state too; derive it from the action that changed
the page, not from the previous page's effect.

The region does not move keyboard focus. A nav control outside the region keeps
its focus. When an action inside the leaving page changes the page, move focus
into the new page if needed. Call `Focus()` on a mounted `ui.Element`. With Fade
or Rise, wait until the new page mounts after the exit.

[Implementation](../../ui/pagetransition)
