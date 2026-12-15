# Badges

`badge.Badge`, `badge.BadgeBox`, `badge.StatusBadge` and `badge.PresenceAvatar`
(`ui/badge`: `badge.go`, `box.go`, `avatar.go`) display unread counts, overflow caps, notification dots, and
endpoint/collaborator online presence without shifting surrounding layout.
Navigation primitives (`SidebarNode`, `menu.Entry`, `MenuBarMenu`) also accept
`*badge.Item` directly.

Counts, unread flags and presence states are caller-supplied facts; Mila UI
never polls network endpoints or mutates unread totals on its own.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

## Corner counts, overflow caps and standalone pills

```go
badge.BadgeBox(state.Unread.Get, badge.Options{
	Max:  99,
	Tone: func() badge.Tone { return badge.BadgeBrand },
}, func() {
	ui.Icon(icons.Mail()).Style(s.Size(20))
})

badge.Text("NEW", badge.Options{
	Tone: func() badge.Tone { return badge.BadgeAccent },
})
```

Keep `state.Unread` as a `*ui.Signal[int]`. `BadgeBox` reads `state.Unread.Get`
whenever the count changes. A zero `Max` defaults to 99 ("99+"). Use
`badge.BadgeNoMax` for uncapped counts.

Single-character counts (`"4"`, `"8"`) form a true circle (`18×18` DIP at
`BadgeMedium`, `15×15` DIP at `BadgeSmall`), expanding into a capsule for
multi-character labels (`"25"`, `"99+"`, `"999+"`). When a numeric `Count`
changes while visible, both `BadgeBox` and standalone `Badge` roll only the
changing digits in the direction of change via `motion.NumericText` (`tnum`
tabular figures, clipped to the pill interior) and smoothly animate the capsule
width across digit-count thresholds (`9` ↔ `10`, `99` ↔ `99+`). Static `Text`
badges stay immediate, and reduced motion (`theme.WithReducedMotion`, `motion.Adopt`,
or system reduced motion), disabled states, and hidden windows settle without motion. `BadgeBox` paints a surface-matched
cutout ring so corner indicators separate cleanly from icon strokes and avatar
fills. An explicit `CutoutColor` takes precedence, followed by the nearest
`WithCutoutColor` scope and then `Surface.Canvas`. Set `NoCutout: true` to hide
the ring.

## Dot notifications, visibility and zero handling

```go
badge.BadgeBox(state.Unread.Get, badge.Options{
	ShowZero:  true,
	Invisible: prop.Not(state.ShowUnread.Get),
	Tone:      func() badge.Tone { return badge.BadgeAccent },
}, func() {
	ui.Icon(icons.Mail()).Style(s.Size(20))
})

badge.BadgeBox(0, badge.Options{
	Dot:  true,
	Tone: func() badge.Tone { return badge.BadgeDanger },
}, func() {
	ui.Icon(icons.Bell()).Style(s.Size(20)).Label("Notifications")
})
```

Use a boolean signal for `ShowUnread`.
Because `BadgeBox` places its indicator as an `Absolute` overlay on the target
corner, toggling `Invisible` (or stepping `Count` down to `0` when `ShowZero` is
false) animates scale smoothly around the corner anchor and omits the overlay
node once settled at zero, keeping the target and sibling bounds completely
unchanged.

## Semantic tones, icons, subtle style, and anchors

`Tone` selects `BadgeDanger` (default), `BadgeBrand`, `BadgeAccent`,
`BadgeSuccess`, `BadgeWarning` or `BadgeNeutral`. Setting `Subtle: true`
switches pill badges from solid `Fill`/`OnFill` styling to quiet
`Surface`/`Text`/`Border` tokens from the resolved tone. Setting a non-zero
`Color` (`s.Hex("#93c5fd")`, `s.Hex("#68b86c")`, `s.Hex("#dc3545")`)
overrides `Tone` and automatically picks black (`#000000`) or white (`#ffffff`)
ink for the solid fill by contrast ratio.

`Options.Icon` pairs a leading glyph with `Text` or `Count`, or renders a
standalone circular icon badge when neither `Text` nor `Count` is active (with
`Label` supplying the accessible name and tooltip). `Options.Anchor` defaults to
`BadgeAnchorAuto` (`0`), which resolves to `BadgeBottomEnd` for presence badges
and `BadgeTopEnd` for count, text, and icon badges.

## CLI, server and collaborator presence

```go
badge.PresenceAvatar("Build CLI", badge.PresenceAvatarOptions{
	Icon:     icons.Terminal,
	Shape:    badge.AvatarTile,
	Presence: func() badge.BadgePresence { return badge.PresenceOnline }, // Online, Offline, Busy, Degraded, Error
})

badge.PresenceAvatar("Design team", badge.PresenceAvatarOptions{
	Shape:    badge.AvatarCircle,
	Presence: func() badge.BadgePresence { return badge.PresenceOnline },
})

badge.StatusBadge("Regional Gateway", badge.Options{
	Presence: func() badge.BadgePresence { return badge.PresenceOnline },
})
```

`BadgeCircular` overlap insets the corner anchor to the 45-degree circle rim
(`~14.64%`) so bottom-end presence dots sit directly on circular avatars, while
`AvatarTile` pairs rounded-square CLI/server tiles with rectangular corner
anchoring. `PresenceAvatar` and `StatusBadge` expose localized accessible status
names (`"{name}, {status}"`) across `zh-Hans` and `en`.

## Menubar, menu entry, and sidebar badges

- **`MenuBarMenu`**: `Badge` renders a compact inline pill or dot inside the
  28-DIP bar trigger without horizontal-scroller clipping; `IconBadge` overlays
  `MenuBarMenu.Icon`. Both expose their summary via `Description` so native menu
  focus and typeahead on `Label` remain unchanged.
- **`menu.Entry`**: `IconBadge` overlays the 16-DIP leading icon in
  `DropdownMenu`, `ContextMenu` and `MenuBar` popups; `Badge` renders a compact
  pill before shortcuts and submenu chevrons.
- **`SidebarNode`**: `IconBadge` overlays `SidebarNode.Icon` with automatic
  selected/hovered row cutout color matching, and `TrailingBadge` renders a
  compact pill at the end of the row alongside `Badge` / `Status`.

## Gallery forms

- `Badge-01` (`badge-basic`, `-page 193`): Count and Overflow Badge
- `Badge-02` (`badge-dot`, `-page 194`): Dot Notification Badge
- `Badge-03` (`badge-visibility`, `-page 195`): Badge Visibility and Zero
- `Badge-04` (`badge-color`, `-page 196`): Colored Badge
- `Badge-05` (`badge-presence`, `-page 197`): Online and Service Presence Badge
- `Badge-06` (`badge-navigation`, `-page 198`): Menu and Sidebar Badges

[Implementation](../../ui/badge)
