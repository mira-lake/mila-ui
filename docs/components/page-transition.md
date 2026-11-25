# Page transitions

`pagetransition.Region` switches one caller-owned page for another inside a
bounded, clipped region. It adds the direction and timing of a page change
without taking over the page itself: the current page, its identity, the
navigation direction, history, data, scrolling and focus stay with the host.
Use it for workbench panes, settings sections and master/detail surfaces that
the host already switches. Use MyGo's `ui.Router` when the host needs a history,
retained page state and back/forward navigation.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/pagetransition"
)
```

```go
// Set model.Page and model.Direction together in the navigation handler.
c.Key("main")
pagetransition.Region(c, model.Page, pagetransition.Options{
    Effect:    pagetransition.Slide,
    Direction: model.Direction,
}, func() {
    switch model.Page {
    case "conversation":
        conversationPage(c)
    case "changes":
        changesPage(c)
    }
}).Grow(1).MinHeight(0)
```

`Region` returns the region element. It grows along its parent and clips its
children. The page fills the region with an absolute box; put scrolling and any
page chrome inside the page body. The page that leaves is replaced by an inert
copy for the duration of its exit, so only the current page takes input.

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
| `None` | Host-supplied instant change | Immediate | Immediate | No copies |

Entering pages decelerate with `cubic-bezier(.23, 1, .32, 1)`; leaving pages use
`EaseIn`. Nothing overshoots or repeats, and every effect settles without a
timer. `Forward` brings the page in from the trailing edge (the right in a
left-to-right layout), `Back` from the leading edge, and `Across` is a peer
change. `Across` has no side of its own, so a `Slide` moves like `Forward`;
choose `Fade` for peer changes.

`Slide` keeps both pages at full opacity, so each page should paint an opaque
background to keep the text distinct. The new page covers the old page as it
slides into place. The region follows pane resizes immediately. A page change
during a running transition starts immediately. Returning to a page whose exit
is still running reverses from the position of its leaving copy.

System reduced motion, or `Options.ReduceMotion`, selects an in-place fade for
new animated swaps. An in-flight slide can finish after the instance option
changes. A `None` region stays instant.

Animated exits temporarily draw a copy of the leaving subtree. Use `None` when
switching very dense pages where drawing both pages exceeds the frame budget.

## Identity, state and focus

`page` is a stable, comparable identity, not a display name. Keep it unchanged
while the page stays; rebuilding the same identity does not animate. Changing it
swaps the page. Do not derive it from array order, or two different pages can
share an identity.

The region owns no history. A page that leaves is not retained: rebuilding it
later finds fresh native controls. Persist drafts, selection and scroll state on
the host, keyed by page identity, when the page should return as it was.
Navigation direction is host state too; derive it from the action that changed
the page, not from the previous page's effect.

The region does not move keyboard focus. A nav control outside the region keeps
its focus. When an action inside the leaving page changes the page, move focus
into the new page explicitly with a host-owned `ui.Handle` if the surface needs
it. With Fade or Rise, request descendant focus after the new page is visible.

[Implementation](../../ui/pagetransition)
