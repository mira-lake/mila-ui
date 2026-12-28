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
- Primary call: `pagetransition.Region(page, o, body)` (`page` is `func() K` for a comparable key `K`, `body` is `func(K)`) with `pagetransition.Options` (`Effect`, `Direction func() pagetransition.Direction`).
- Effects & directions: `pagetransition.Effect` (`pagetransition.Fade`, `pagetransition.Slide`, `pagetransition.Rise`, `pagetransition.None`) and `pagetransition.Direction` (`pagetransition.Forward`, `pagetransition.Back`, `pagetransition.Across`). Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `PageTransition-01` (interactive comparison of `Fade`, `Slide`, `Rise`, and `None` across `Forward`, `Back`, and `Across` directions).

## State, Identity & Host Ownership

- Mount `pagetransition.Region` once and pass a signal getter (such as `Get`) as `page`. Only a change in the returned comparable key triggers a swap; bind changing content inside `body` to signals.
- No state struct or public `Close()` method exists on `ui/pagetransition`; pending exit timers cancel automatically on unmount (`ui.OnCleanup`), and the host owns current `page`, `Direction`, scroll positions, drafts, and any page-keyed persistence.

## Key Contracts & Pitfalls

- A page getter backed by `ui.Async` can initially return the zero key. `Region` switches to the first resolved key when it differs.
- `pagetransition.Slide` overlaps entering and leaving pages at full opacity (`240 ms` enter / `160 ms` exit), so every page body under `Slide` must paint its own opaque background to avoid see-through text.
- `pagetransition.Fade` (`160 ms` enter / `90 ms` exit) and `pagetransition.Rise` (`180 ms` enter / `90 ms` exit) finish exiting the old page before mounting the new page; leaving pages stop accepting input immediately, and `Region` does not move keyboard focus itself—call `.Focus()` on a mounted `ui.Element` once the new page mounts or keep focus on external navigation.
- Give `pagetransition.Region` a bounded parent (`Region` applies `Grow(1)`, `MinWidth(0)`, `MinHeight(0)`, and `Overflow(Clip)`); place scrolling and page chrome inside `body`.
- Scoped `theme.WithReducedMotion`, window motion policy (`motion.Adopt`), and system `ReduceMotion` downgrade animated swaps to a calm in-place `Fade` (while `pagetransition.None` stays instant); hidden or offscreen regions swap immediately and cancel any pending exit timer. Use `pagetransition.None` for very dense trees that exceed frame budgets when duplicating the leaving subtree.

## Related & Next Hop

- Settings page sub-navigation layout: [settings.md](settings.md)
- Edge panel reveal transitions: [panel-reveal.md](panel-reveal.md)
