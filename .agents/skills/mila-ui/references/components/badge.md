---
packages: ["ui/badge"]
---

# Badge (`ui/badge`)

Numeric count pills, overflow caps, status dots, corner badge wrappers with surface cutout rings, and presence-annotated collaborator or endpoint avatars.

## Use / Do Not Use

- Use `badge.Badge` for inline numeric counts, short text pills (`"NEW"`, `"v2"`), or standalone status dots inside rows, navigation items, and headers.
- Use `badge.BadgeBox` to anchor a corner count or dot over an icon or button without altering the target's layout box, and `badge.PresenceAvatar` for circular people avatars or rounded-square service/CLI tiles.
- Use `badge.StatusBadge` for inline status-dot plus label rows; do not use for removable or clickable category filters (use `ui/tag`).
- Do not expect `ui/badge` to compute unread counts or poll service health; all counts and `badge.BadgePresence` values come from the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/badge`.
- Primary calls: `badge.Badge(c, o)`, `badge.BadgeBox(c, o, target)`, `badge.StatusBadge(c, label, o)`, `badge.PresenceAvatar(c, o)`, `badge.WithCutoutColor(c, color, build)`.
- Helpers and options: `badge.Options`, `badge.PresenceAvatarOptions`, `badge.PresenceBadge`, `badge.AccessibleSummary`, `badge.BadgeVisible`, `badge.BadgeDisplayText`, `badge.FormatBadgeCount`, `badge.PresenceText`, `badge.BadgeDefaultMax`, `badge.BadgeNoMax`.
- Enums: `badge.Tone` (`badge.BadgeDanger`, `badge.BadgeBrand`, `badge.BadgeAccent`, `badge.BadgeSuccess`, `badge.BadgeWarning`, `badge.BadgeNeutral`), `badge.Size` (`badge.BadgeMedium`, `badge.BadgeSmall`), `badge.BadgePresence` (`badge.PresenceOnline`, `badge.PresenceBusy`, `badge.PresenceDegraded`, `badge.PresenceError`, `badge.PresenceOffline`, `badge.PresenceNone`), `badge.BadgeAnchor` (zero value `badge.BadgeAnchorAuto` defaults to `badge.BadgeBottomEnd` for presence badges and `badge.BadgeTopEnd` for count/text/icon badges), `badge.BadgeOverlap`, `badge.AvatarShape`.
- Forms: `Badge-01..06` (count and overflow, dot notification, visibility and zero handling, custom colored badge, online and service presence, menu and sidebar badges).

## State, Identity & Host Ownership

- Key `badge.Badge`, `badge.BadgeBox`, and `badge.PresenceAvatar` inside dynamic lists with `c.Key(...)`.
- `ui/badge` holds no caller-retained state structs; counts, visibility (`Options.Invisible`, `Options.ShowZero`), and `BadgePresence` remain host-owned.
- No public `Close()` method exists on `ui/badge`.

## Key Contracts & Pitfalls

- Visibility precedence in `badge.Options`: `Options.Invisible` hides immediately (or scales to zero in `badge.BadgeBox`), then `Options.Dot`, then non-empty `Options.Text` (optionally paired with `Options.Icon`), then `Options.Count > 0` or `Count == 0 && ShowZero` (optionally paired with `Options.Icon`), then standalone `Options.Icon != nil` as a circular icon badge, then `Options.Presence != badge.PresenceNone`. Set `Options.Subtle` to switch pills from solid `Fill`/`OnFill` to quiet `Surface`/`Text`/`Border` tone tokens.
- `Options.Max == 0` caps counts at `badge.BadgeDefaultMax` (`99+`); pass `badge.BadgeNoMax` (`-1`) for uncapped numbers.
- Wrap `badge.BadgeBox` or `badge.PresenceAvatar` inside `badge.WithCutoutColor(c, tok.Surface.Base, ...)` when mounted over tinted cards or sidebars so the cutout ring matches the painted backdrop instead of `tok.Surface.Canvas`.
- `BadgeBox` leaves pointer input to `target`; set `Options.Overlap = badge.BadgeCircular` on round avatars/icons (`badge.PresenceBadge` preconfigures this).

## Related & Next Hop

- Collection and status patterns: [patterns-data.md](../patterns-data.md)
- Surface tokens and cutouts: [theme-and-tokens.md](../theme-and-tokens.md)
