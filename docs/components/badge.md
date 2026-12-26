# Badges

`badge.Badge`, `badge.Box`, `badge.StatusBadge` and `badge.PresenceAvatar`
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
badge.Box(state.Unread.Get, badge.Options{
	Max:  99,
	Tone: func() badge.Tone { return badge.Brand },
}, func() {
	ui.Icon(icons.Mail()).Style(s.Size(20))
})

badge.Text("NEW", badge.Options{
	Tone: func() badge.Tone { return badge.Accent },
})
```

Keep `state.Unread` as a `*ui.Signal[int]`. `Box` reads `state.Unread.Get`
whenever the count changes. A zero `Max` defaults to 99 ("99+"). Use
`badge.NoMax` for uncapped counts.

Single-character counts (`"4"`, `"8"`) form a true circle (`18×18` DIP at
`Medium`, `15×15` DIP at `Small`), expanding into a capsule for
multi-character labels (`"25"`, `"99+"`, `"999+"`). Explicit text labels are
normalized to a single line (converting line breaks to spaces) before measuring
and rendering, and badge pill typography isolates ancestor letter-spacing,
italic, tab-size, break-all, and OpenType feature inheritance while using the
active theme UI font. When a numeric `Count`
changes while visible, both `Box` and standalone `Badge` roll only the
changing digits in the direction of change via `motion.NumericText` (`tnum`
tabular figures, clipped to the pill interior) and smoothly animate the capsule
width across digit-count thresholds (`9` ↔ `10`, `99` ↔ `99+`). Static `Text`
badges stay immediate, and reduced motion (`theme.WithReducedMotion`, `motion.Adopt`,
or system reduced motion), disabled states, and hidden windows settle without motion. `Box` paints a surface-matched
cutout ring so corner indicators separate cleanly from icon strokes and avatar
fills. An explicit `CutoutColor` takes precedence, followed by the nearest
`WithCutoutColor` scope and then `Surface.Canvas`. Set `NoCutout: true` to hide
the ring.

## Dot notifications, visibility and zero handling

```go
badge.Box(state.Unread.Get, badge.Options{
	ShowZero:  true,
	Invisible: prop.Not(state.ShowUnread.Get),
	Tone:      func() badge.Tone { return badge.Accent },
}, func() {
	ui.Icon(icons.Mail()).Style(s.Size(20))
})

badge.Box(0, badge.Options{
	Dot:  true,
	Tone: func() badge.Tone { return badge.Danger },
}, func() {
	ui.Icon(icons.Bell()).Style(s.Size(20)).Label("Notifications")
})
```

Use a boolean signal for `ShowUnread`.
Because `Box` places its indicator as an `Absolute` overlay on the target
corner, toggling `Invisible` (or stepping `Count` down to `0` when `ShowZero` is
false) animates scale smoothly around the corner anchor and omits the overlay
node once settled at zero, keeping the target and sibling bounds completely
unchanged. Place flex or percentage sizing (such as `s.Grow(1)` or
`s.Width(s.Percent(50))`) on the returned `Box` element rather than inside
`target`; `Box` stretches a flexible child to fill its width and allows caller
`s.Shrink(...)` to override its default non-shrinking base style.

## Semantic tones, icons, subtle style, and anchors

`Tone` selects `Danger` (default), `Brand`, `Accent`,
`Success`, `Warning` or `Neutral`. Setting `Subtle: true`
switches pill badges from solid `Fill`/`OnFill` styling to quiet
`Surface`/`Text`/`Border` tokens from the resolved tone. Setting a non-zero
`Color` (`s.Hex("#93c5fd")`, `s.Hex("#68b86c")`, `s.Hex("#dc3545")`)
overrides `Tone` and automatically picks black (`#000000`) or white (`#ffffff`)
ink for the solid fill by contrast ratio.

`Options.Icon` pairs a leading glyph with `Text` or `Count`, or renders a
standalone circular icon badge when neither `Text` nor `Count` is active (`Label`
supplies its accessible name and, on standalone inline icon badges, its hover
tooltip even when `Decorative` is true; corner overlays in `Box` ignore pointer
input so tooltips belong on the wrapped target). `Options.Anchor` defaults to
`AnchorAuto` (`0`), which resolves to `BottomEnd` for presence dots
and `TopEnd` for count, text, icon, and plain unread dot badges. `Options.Offset` (`[2]float32`,
zero `[0, 0]`) shifts the anchored corner overlay in `badge.Box` by `(dx, dy)`
in DIPs (non-finite values are treated as `0`). Set `Options.Decorative` (zero
`false`) to hide a standalone badge, corner overlay, or `StatusBadge` from the
accessibility tree when enclosing copy already describes it.

## CLI, server and collaborator presence

Use `PresenceAvatarOptions.TileTint` with `AvatarTile` to pair an icon or
monogram with a tinted surface. The theme resolves separate contrast levels
for icons and text. Omit `Presence` for a plain service tile. Without an icon
or image the tile shows `Monogram`, falling back to the first letter or digit.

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

`Circular` overlap insets the corner anchor to the 45-degree circle rim
(`~14.64%`) so bottom-end presence dots sit directly on circular avatars, while
`AvatarTile` pairs rounded-square CLI/server tiles with rectangular corner
anchoring. `PresenceAvatar` and `StatusBadge` expose localized accessible status
names (`"{name}, {status}"`) across `zh-Hans` and `en`. In `PresenceAvatar`,
`StatusLabel` overrides the presence phrase only when `Presence` is not
`PresenceNone` and the indicator is visible; setting `Invisible` or
`PresenceNone` suppresses both the dot and any status suffix. Set
`PresenceAvatarOptions.Decorative` (zero `false`) to hide the avatar and its
presence dot from the accessibility tree when adjacent visible text already
names the collaborator or endpoint.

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
- `Badge-05` (`badge-presence`, `-page 197`): Presence Badge
- `Badge-06` (`badge-navigation`, `-page 198`): Menu and Sidebar Badges

[Implementation](../../ui/badge)
