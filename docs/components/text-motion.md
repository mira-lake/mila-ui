# Text motion

`ui/motion` supplies four native text motion primitives for desktop and agent
interfaces alongside finite row transitions (`RowTransition`):

- **`BlurOutUp`** — calm blur-and-rise reveal or keyed headline update
  (`560 ms`, `cubic-bezier(0.22, 1, 0.36, 1)`, `6 DIP` blur, `+10 DIP` rise).
- **`TextShimmer`** — smooth raised-cosine highlight sweep across busy status
  phrases such as `"Thinking…"` or `"思考中…"` (`1.8 s` default, `1.2 s` fast).
- **`TextSwap`** / **`TextSwapState`** — stable-width (`max(old, new)`) clipped
  vertical handoff for short status or summary labels (`220 ms`, `7 DIP`).
- **`NumericText`** / **`ApplyNumeric`** — direction-aware tabular-figure
  (`tnum`) rolling for counts and metrics (`NumericCompact` and `NumericMetric`).

Domain-owned streaming reveal ([Markdown Reader](markdown-reader.md)), breathing
activity clocks ([Working bar](working-bar.md)), and concealment veils
([Spoiler Text](spoiler.md)) stay in their own packages so each keeps its domain
contract intact.

Example imports for this page:

```go
import (
    "strconv"

    "github.com/mira-lake/mila-ui/ui/motion"
    "github.com/mira-lake/mila-ui/ui/theme"
)
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `TextMotion-01` | Text Motion | Compare `BlurOutUp`, `TextShimmer`, `TextSwap`, and `NumericText` across Light, Dark, and OLED Black |

## BlurOutUp

`motion.BlurOutUp` reveals or replaces a short heading or status line with an
upward settle and Gaussian blur dissipation. Key the call site (`c.Key(...)`)
and pass a stable `Options.Key` (or let text changes retrigger the reveal):

```go
func renderReveal(c *ui.Context, headline string, replay int, reduced bool) {
    tok := theme.TokensFor(c.Theme())
    motion.BlurOutUp(c.Key("headline"), headline, motion.BlurOutUpOptions{
        Key:          replay,
        Mode:         motion.BlurOutUpStaggered,
        ReduceMotion: reduced,
    }).FontSize(22).FontWeight(600).TextColor(tok.Text.Primary)
}
```

### Dual-SDK behavior and CJK boundaries

Never split multilingual strings on ASCII spaces. On enhanced SDK builds
(`-tags mila_enhanced`), `BlurOutUpStaggered` and `BlurOutUpGrapheme` group text
using native Unicode boundaries (`TextLayout.NextBoundary` — words for Latin,
grapheme clusters for CJK) and animate each segment in paint-only frames through
`ui.TextMotionFrame` (`28 ms` default stagger, capped at `240 ms` total stagger
span so long headlines stay responsive) without breaking shaping, ligatures, or
screen-reader semantics.

On official MyGo `v0.10.0` builds, or when `BlurOutUpWhole` is selected,
`BlurOutUp` animates a single stable `ui.Text` element (`Translate` + `Opacity`
+ `Blur`) so native `.Selectable()` selection survives same-text replays.
`Options.Key` must be comparable and reflexive (non-reflexive values such as
`NaN` normalize to a stable sentinel). Set `RevealOnMount: true` when a freshly
mounted view should play its first entrance; hidden or offscreen routes wait
until first visible commit. Under `Options.ReduceMotion` or system reduced
motion, updates settle immediately with zero frames.

## TextShimmer

`motion.TextShimmer` sweeps a soft highlight across busy status text while
preserving one native accessible label (`RoleStatus` / `Busy` may be chained on
the returned element):

```go
func renderBusyStatus(c *ui.Context, busy, reduced bool) {
    tok := theme.TokensFor(c.Theme())
    motion.TextShimmer(c.Key("busy"), "Thinking…", motion.TextShimmerOptions{
        Active:         busy,
        Period:         motion.ShimmerPeriodDefault,
        BaseColor:      tok.Text.Muted,
        HighlightColor: tok.Text.Primary,
        FontSize:       14,
        FontWeight:     500,
        SingleLine:     true,
        ReduceMotion:   reduced,
    }).Role(ui.RoleStatus).Busy(busy)
}
```

- **Short CJK, RTL & truncation fidelity**: `TextShimmer` isolates its text leaf
  inside a wrapper box so chained `.Padding(...)`, `.Border(...)`, and
  `.Width(...)` modifiers paint into the exact content rect, caches shaped
  `ui.TextLayout` extents, and paints a raised-cosine sheen across sub-glyph
  strips snapped to pixel boundaries. On official SDK builds where bounded
  single-line ellipsis cannot be reproduced in custom painting (overflowing
  single-line text or explicit line breaks), `TextShimmer` retains native static
  `ui.Text` rendering so truncation never shifts across `Active` or
  `ReduceMotion` toggles.
- **Zero-tick dormancy**: When `Active` is false, `ReduceMotion` or system
  reduced motion is enabled, the window is hidden or inactive, an ancestor is
  disabled, or the text lies outside the visible clip rect, `TextShimmer` paints
  plain static text and schedules zero frames.
- **Built-in caller**: [Voice recorder](recorder.md) uses `motion.TextShimmer`
  with `ShimmerPeriodFast` (`1.2 s`) for its processing status label.

## TextSwap

`motion.TextSwap` transitions short single-line status or summary labels inside
a clipped 1-column grid whose width stays anchored to `max(old, new)`. Neighbor
columns and hit targets never shift during the 220 ms handoff, and only the
current label is exposed to accessibility (`AccessHidden(true)` on the exiting
layer):

```go
func renderStatusSwap(c *ui.Context, status string, reduced bool) {
    tok := theme.TokensFor(c.Theme())
    motion.TextSwap(c.Key("status"), status, motion.TextSwapOptions{
        Direction:    motion.TextSwapUp,
        Color:        tok.Text.Primary,
        ReduceMotion: reduced,
    }).FontSize(13).FontWeight(500)
}
```

Components that manage custom transition eligibility (such as
[Tool call](tool-call.md) completion-receipt latching and reclassification) retain
a `motion.TextSwapState` via `ui.Local` on a stable parent `owner`, step it with
`st.Step(c, owner, "status", label, motion.TextSwapStepOptions{...})`, and render
the resulting `motion.TextSwapFrame` with `motion.RenderTextSwap`:

```go
func renderOwnerScopedSwap(c *ui.Context, label string, show, suppress, reduced bool) {
    tok := theme.TokensFor(c.Theme())
    owner := ui.Row(c.Key("row")).AlignItems(ui.Center)
    st := ui.Local(owner, "status-swap", func() motion.TextSwapState { return motion.TextSwapState{} })
    frame := st.Step(c, owner, "status", label, motion.TextSwapStepOptions{
        Color:                tok.Text.Primary,
        Visible:              show,
        Suppress:             suppress,
        AllowEnterFromHidden: true,
        ReduceMotion:         reduced,
    })
    owner.Children(func() {
        if show {
            motion.RenderTextSwap(c.Key("status"), frame, label, motion.TextSwapOptions{
                Color:        tok.Text.Primary,
                ReduceMotion: reduced,
            }).FontSize(13).FontWeight(500)
        }
    })
}
```

## NumericText

`motion.NumericText` and `motion.ApplyNumeric` apply tabular lining numerals
(`tnum`) and roll changing digits upward on increase and downward on decrease
with `NumericCompact` (`240 ms`) or `NumericMetric` (`320 ms`) spring tempos:

```go
func renderMetric(c *ui.Context, count int, reduced bool) {
    tok := theme.TokensFor(c.Theme())
    motion.NumericText(c.Key("count"), strconv.Itoa(count), float64(count), motion.NumericOptions{
        Tempo:        motion.NumericMetric,
        ReduceMotion: reduced,
    }).FontSize(24).FontWeight(600).TextColor(tok.Text.Primary)
}
```

See [Design foundations](foundation.md) for the shared appearance tokens paired
with these primitives.

[Implementation](../../ui/motion)
