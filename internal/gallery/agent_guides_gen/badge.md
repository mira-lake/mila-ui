---
packages: ["ui/badge"]
---

# Badge (`ui/badge`)

Numeric count pills, overflow caps, status dots, corner badge wrappers with surface cutout rings, and presence-annotated collaborator or endpoint avatars.

## Use / Do Not Use

- Use `badge.Count` for inline numeric counts, `badge.Text` for short text pills (`"NEW"`, `"v2"`), or `badge.Badge` for standalone status dots, icons, or presence indicators inside rows, navigation items, and headers.
- Use `badge.Box` to anchor a corner count or dot over an icon or button, and `badge.PresenceAvatar` for circular people avatars or rounded-square service/CLI tiles.
- Use `badge.StatusBadge` for inline status-dot plus label rows; do not use for removable or clickable category filters (use `ui/tag`).
- Do not expect `ui/badge` to compute unread counts or poll service health; all counts and `badge.BadgePresence` values come from the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/badge`.
- Primary calls: `badge.Count(n, o)` (`n` satisfies `prop.IntValue`: static `int` or `func() int` getter from a signal or memo, not `*ui.Signal` or `*ui.Memo` directly), `badge.Text(text, o)` (`text` satisfies `ui.StringValue`), `badge.Badge(o)`, `badge.Box(n, o, target)`, `badge.StatusBadge(label, o)`, `badge.PresenceAvatar(name, o)`, and `badge.WithCutoutColor(color, build)` (`style.ColorValue`).
- Reactive properties: `badge.Options` and `badge.PresenceAvatarOptions` use `prop.Text` (`Text`, `Label`, `Monogram`, `StatusLabel`), `prop.Bool` (`Invisible`), and getter functions (`Icon`, `Image`, `Presence`, `Tone`, `Color`, `Background`, `Foreground`, `CutoutColor`) so mounted badges update in place without rebuilding. Disable via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- For a tinted service mark use `badge.PresenceAvatar` with `Shape: badge.AvatarTile` and `TileTint` returning a theme color. Omit `Presence` for a plain tile. The content order is image, icon, monogram, then a name initial.
- Value snapshots & helpers: `badge.Item` and `badge.AvatarItem` carry pure snapshot data for host models and `badge.AccessibleSummary`, `badge.Visible`, `badge.DisplayText`; other helpers include `badge.PresenceBadge`, `badge.FormatBadgeCount`, `badge.PresenceText`, `badge.DefaultMax`, and `badge.NoMax`.
- Enums: `badge.Tone` (`badge.Danger`, `badge.Brand`, `badge.Accent`, `badge.Success`, `badge.Warning`, `badge.Neutral`), `badge.Size` (`badge.Medium`, `badge.Small`), `badge.BadgePresence` (`badge.PresenceOnline`, `badge.PresenceBusy`, `badge.PresenceDegraded`, `badge.PresenceError`, `badge.PresenceOffline`, `badge.PresenceNone`), `badge.BadgeAnchor` (zero `badge.AnchorAuto` defaults to `badge.BottomEnd` for presence dots and `badge.TopEnd` otherwise), `badge.BadgeOverlap` (`badge.Rectangular`, `badge.Circular`), `badge.AvatarShape` (`badge.AvatarCircle`, `badge.AvatarTile`).
- Forms: `Badge-01..06` (count and overflow, dot notification, visibility and zero handling, custom colored badge, online and service presence, menu and sidebar badges).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `badge.Count`, `badge.Text`, `badge.Badge`, `badge.Box`, `badge.StatusBadge`, and `badge.PresenceAvatar` inside dynamic lists to keep instance identity stable.
- `ui/badge` holds no caller-retained state structs; counts, visibility (`Options.Invisible`, `Options.ShowZero`), and `BadgePresence` remain host-owned (drive live updates through the `n`/`text`/`name` value arguments and reactive `Options` getters instead of rebuilding).
- No public `Close()` method exists on `ui/badge`; bitmap images supplied via `PresenceAvatarOptions.Image` or `AvatarItem.Image` remain caller-owned.

## Key Contracts & Pitfalls

- Visibility precedence in `badge.Count`, `badge.Badge`, and `badge.Box`: `Options.Invisible` hides immediately (or scales to zero in `badge.Box` and omits the overlay once settled), then `Options.Dot`, then non-empty `Options.Text` (single-line normalized, optionally with `Options.Icon`), then count `> 0` or `0` with `Options.ShowZero` (optionally with `Options.Icon`), then standalone `Options.Icon` (using `Label` as accessible name, plus hover tooltip on standalone inline badges even when `Decorative` is true), then `Options.Presence != badge.PresenceNone`. `Options.Subtle` switches pills from `Fill`/`OnFill` to `Surface`/`Text`/`Border` tone tokens.
- `Options.Max == 0` caps counts at `badge.DefaultMax` (`99+`); pass `badge.NoMax` (`-1`) for uncapped numbers.
- Wrap `badge.Box` or `badge.PresenceAvatar` in `badge.WithCutoutColor(tok.Surface.Base, ...)` (via getter/signal when theme-bound) over tinted cards or sidebars so the cutout ring matches the painted backdrop instead of `tok.Surface.Canvas`.
- `Box` leaves pointer input to `target` (attach tooltips to `target`, not corner overlays); apply flex/percentage sizing (`style.Grow`, `style.Width(style.Percent(...))`, `style.Shrink`) to the returned `Box` element rather than inside `target` so `Box` stretches a flexible child to fill its width. Set `Options.Overlap = badge.Circular` on round hosts (`badge.PresenceBadge` presets this), and `Options.Offset` (`[2]float32`) to nudge corners in DIPs.
- Set `Options.Decorative` or `PresenceAvatarOptions.Decorative` (zero `false`) when adjacent copy already describes the indicator; in `PresenceAvatar`, `StatusLabel` applies only when `Presence != badge.PresenceNone` and visible.
- `badge.PresenceText(presence)` and `badge.AccessibleSummary(v)` localize from the active window locale inside a window and fall back to the library default outside.

## Related & Next Hop

- Collection and status patterns: [patterns-data.md](../patterns-data.md)
- Surface tokens and cutouts: [theme-and-tokens.md](../theme-and-tokens.md)
