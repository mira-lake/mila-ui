---
packages: ["ui/pagetransition"]
---

# Page Transition (`ui/pagetransition`)

Bounded, clipped container that animates host-driven page swaps using fade, directional slide, rise, or instant replacement while keeping page identity, history, and state with the caller.

## Use / Do Not Use

- Use `pagetransition.Region` for workbench panes, settings sub-views, or master/detail containers where the host already owns the active page key and navigation direction.
- Use `ui.Router` instead when you need managed navigation history, back/forward stacks, and retained route states.
- Do not derive the `page` identity argument from slice indices or mutable display titles; use a stable comparable value.
- Do not rely on `pagetransition.Region` to retain leaving page controls or scroll offsets; leaving pages are discarded after exit.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/pagetransition`.
- Primary call: `pagetransition.Region(c, page, o, body)` with `pagetransition.Options`.
- Effects & directions: `pagetransition.Effect` (`pagetransition.Fade`, `pagetransition.Slide`, `pagetransition.Rise`, `pagetransition.None`) and `pagetransition.Direction` (`pagetransition.Forward`, `pagetransition.Back`, `pagetransition.Across`).
- Forms: `PageTransition-01` (interactive comparison of `Fade`, `Slide`, `Rise`, and `None` across `Forward`, `Back`, and `Across` directions).

## State, Identity & Host Ownership

- Key `pagetransition.Region` with `c.Key(...)` when sibling elements can reorder; the `c.Key(...)` controls region lifetime while `page` controls transitions inside it.
- No state struct or public `Close()` method exists on `ui/pagetransition`; the host owns current `page`, `Options.Direction`, scroll positions, drafts, and any page-keyed persistence.

## Key Contracts & Pitfalls

- `pagetransition.Slide` overlaps entering and leaving pages at full opacity, so every page body under `Slide` must paint its own opaque background to avoid see-through text.
- `pagetransition.Fade` and `pagetransition.Rise` finish exiting the old page before mounting the new page, so requesting focus on a descendant before it appears can be discarded; move focus using a host `ui.Handle` once visible or keep focus on external navigation.
- Give `pagetransition.Region` a bounded parent; place scrolling and page chrome inside `body`.
- `Options.ReduceMotion` and system `ReduceMotion` downgrade animated swaps to a calm in-place fade (while `pagetransition.None` stays instant). Use `pagetransition.None` for very dense trees that exceed frame budgets when duplicating the leaving subtree.

## Related & Next Hop

- Settings page sub-navigation layout: [settings.md](settings.md)
- Edge panel reveal transitions: [panel-reveal.md](panel-reveal.md)
