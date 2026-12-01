---
packages: ["ui/helptip"]
---

# HelpTip (`ui/helptip`)

Compact circular `?` or `i` trigger button anchored to a structured contextual help bubble with inline Markdown, grouped shortcut cheat sheets, custom section slots, and optional footer actions.

## Use / Do Not Use

- Use `helptip.HelpTip` next to field labels, panel headers, or metrics for concise contextual explanations, shortcut references, or status legends.
- Use `helptip.RenderContent` when embedding the same structured help card inline without a trigger button.
- Do not use for multi-step forms or primary confirmation workflows; use dialogs or popovers from `ui/surface`.
- Do not put interactive controls inside `Section.Body` when `Trigger` is `helptip.TriggerHover`; hover bubbles are read-only.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/helptip`.
- Primary calls: `helptip.HelpTip(c, o)` and `helptip.RenderContent(c, o)` with `helptip.Options`, `helptip.Section`, `helptip.ShortcutItem`, and `helptip.Action`.
- Variants and triggers: `helptip.VariantHelp`, `helptip.VariantInfo`; `helptip.TriggerClick` (default), `helptip.TriggerHover`; placements `helptip.PlacementAuto`, `helptip.PlacementBelowStart`, `helptip.PlacementBelowEnd`, `helptip.PlacementAboveStart`, `helptip.PlacementAboveEnd`.
- Forms: `HelpTip-01..03` (basic help/info with Markdown and footer action, grouped shortcut cheat sheet, multi-section legend and shared hover scope).

## State, Identity & Host Ownership

- Key every `helptip.HelpTip` call with `c.Key(...)` among siblings.
- `helptip.Options.Open` (`*bool`) optionally binds `helptip.TriggerClick` open state to caller-owned storage; leave nil for component-local click state. `Open` is ignored in `helptip.TriggerHover` mode.
- `helptip.Options.Scope` (`*hovercard.Scope`) coordinates sibling `helptip.TriggerHover` triggers for single-open exclusion and warm handoff; retain one scope per container.
- No public `Close()` method exists on `ui/helptip`; unmount cleanup and retirement run automatically. The host owns `Action.OnClick` side effects and external navigation.

## Key Contracts & Pitfalls

- Default trigger mode is `helptip.TriggerClick` (24 DIP hit target, 264 DIP bubble width, 360 DIP max height or 480 DIP with `Footer`).
- Set `KeepFocus: true` in editor or picker headers so pointer clicks open help without stealing text focus while preserving Tab access.
- `OnOpenChange` fires only for user or lifecycle transitions, never when the host writes directly to `*Open`.
- In `helptip.TriggerHover` mode, `Footer` renders as a non-interactive caption instead of a clickable button or link.

## Related & Next Hop

- Overlay ownership and hover coordination: [patterns-overlays.md](../patterns-overlays.md)
- Semantic tokens and OLED surface behavior: [theme-and-tokens.md](../theme-and-tokens.md)
