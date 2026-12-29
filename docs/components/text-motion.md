# Text motion

`ui/motion` supplies four native text motion primitives for desktop and agent
interfaces alongside finite row transitions (`ApplyRowMotion` and `ApplyTableRowMotion`).

- **`BlurOutUp`** — calm blur-and-rise reveal or keyed headline update
  (`560 ms`, `cubic-bezier(0.22, 1, 0.36, 1)`, `6 DIP` blur, `+10 DIP` rise).
- **`TextShimmer`** — smooth raised-cosine highlight sweep across busy status
  phrases such as `"Thinking…"` or `"思考中…"` (`1.8 s` default, `1.2 s` fast).
- **`TextSwap`** / **`TextSwapController`** — stable-width (`max(old, new)`) clipped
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

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

## Forms

| Code | Form | Typical use |
| --- | --- | --- |
| `Motion-01` | Text Motion | Compare `BlurOutUp`, `TextShimmer`, `TextSwap`, and `NumericText` across Light, Dark, and OLED Black |

## BlurOutUp

When text or a replay key reads a pending `ui.Async`, `RevealOnMount` applies to the first readable pair. `NumericText` displays the first readable text and value together without rolling.

`motion.BlurOutUp` reveals or replaces a short heading or status line with an
upward settle and Gaussian blur dissipation. Keep the label mounted. Changing
`headline` starts a reveal. Increment `replay` to replay the same text or omit
`Key` to animate only text changes. The examples share the `primaryText` helper.

```go
func renderReveal(headline *ui.Signal[string], replay *ui.Signal[int]) {
	motion.BlurOutUp(headline, motion.BlurOutUpOptions{
		Key:  func() any { return replay.Get() },
		Mode: motion.BlurOutUpStaggered,
	}).Style(s.FontSize(22), s.FontWeight(s.Semibold), s.TextColor(theme.Color(primaryText)))
}

func primaryText(tok *theme.Tokens) s.Color { return tok.Text.Primary }
```

### Staggering and CJK boundaries

`BlurOutUpStaggered` groups words in spaced scripts and uses grapheme clusters
for CJK and emoji. `BlurOutUpGrapheme` staggers every non-whitespace grapheme
cluster. Both modes keep one rich text label and vary span opacity in paint,
preserving shaping, selection and accessibility. The default delay (`BlurOutUpOptions.Stagger`, `<= 0` uses default) is 28 ms
per unit, compressed to a total stagger span of at most 240 ms.

`BlurOutUpWhole` moves, fades and blurs one native text label as a unit.
Same-text replays preserve native selection. Supply a comparable revision
through `BlurOutUpOptions.Key`. Non-reflexive values such as `NaN` normalize
to a stable sentinel. `BlurOutUpOptions.Distance` overrides the initial
downward Y offset in DIPs (non-positive or non-finite defaults to `10` DIP). Set `RevealOnMount: true` for a first entrance when the
label comes into view. Reduced motion, disabled ancestors and hidden or
inactive windows suppress motion. Offscreen updates settle immediately.

## TextShimmer

`motion.TextShimmer` sweeps a soft highlight across busy status text while
preserving one native accessible label (`RoleStatus` / `Busy` may be chained on
the returned element):

```go
func renderBusyStatus(busy *ui.Signal[bool]) {
	motion.TextShimmer("Thinking…", motion.TextShimmerOptions{
		Active:         busy.Get,
		Period:         motion.ShimmerPeriodDefault,
		BaseColor:      theme.Color(func(tok *theme.Tokens) s.Color { return tok.Text.Muted }),
		HighlightColor: theme.Color(primaryText),
		FontSize:       14,
		FontWeight:     s.Medium,
		SingleLine:     true,
	}).Role(ui.RoleStatus).Busy(busy)
}
```

- **Short CJK, RTL & truncation fidelity**: `TextShimmer` isolates its text leaf
  inside a wrapper so `s.Padding`, `s.BorderWidth` and `s.Width` apply around
  the content. It caches shaped text extents and paints the sheen in strips
  aligned to pixel boundaries. For single-line RTL text with overflow or hard
  line breaks, native static text keeps ellipsis placement stable.
- **Zero-tick dormancy**: When the active flag is false, reduced motion
  (`theme.WithReducedMotion`, `motion.Adopt`, or system reduced motion) is enabled, the window is hidden or inactive, an ancestor is
  disabled, or the text lies outside the visible clip rect, `TextShimmer` paints
  plain static text and schedules zero frames. `TextShimmerOptions.Started`
  (`time.Time`) optionally anchors the sweep phase clock across mounts (zero
  anchors when `Active` becomes true), and `TextShimmerOptions.Spread`
  overrides the highlight beam half-width in DIPs (`<= 0` adapts to text width).
- **Built-in caller**: [Voice recorder](recorder.md) uses `motion.TextShimmer`
  with `ShimmerPeriodFast` (`1.2 s`) for its processing status label.

## TextSwap

`motion.TextSwap` transitions short single-line status or summary labels inside
a clipped 1-column grid whose width stays anchored to `max(old, new)`. Neighbor
columns and hit targets never shift during the 220 ms handoff (`TextSwapOptions.Shift`
and `TextSwapStepOptions.Shift` override vertical travel in DIPs; `<= 0` defaults
to `7` DIP), and only the current label is exposed to accessibility (`AccessHidden(true)` on the exiting layer):

```go
func renderStatusSwap(status *ui.Signal[string]) {
	motion.TextSwap(status, motion.TextSwapOptions{
		Direction: motion.TextSwapUp,
		Color:     theme.Color(primaryText),
	}).Style(s.FontSize(13), s.FontWeight(s.Medium))
}
```

Composite controls such as [Tool call](tool-call.md) can gate a transition
with `motion.NewTextSwap`. Create the controller on a persistent owner outside
`ui.Show` so it can track the label while hidden. `Suppress` advances the baseline
without starting a swap. `AllowEnterFromHidden` fades the label in when shown.
Keep the owner in view with a nonzero size while the label is hidden so the
first reveal can animate. The controller cleans up when its owner unmounts.

```go
func renderOwnerScopedSwap(label *ui.Signal[string], show, suppress *ui.Signal[bool]) {
	owner := ui.Row().Style(s.Width(s.Fill), s.MinHeight(24), s.Align(s.Center))
	ctrl := motion.NewTextSwap(owner, label, motion.TextSwapStepOptions{
		Color:                theme.Color(primaryText),
		Visible:              show.Get,
		Suppress:             suppress.Get,
		AllowEnterFromHidden: prop.True,
	})
	ctrl.WatchDisabled(owner)
	owner.Children(func() {
		ui.Show(show, func() {
			ctrl.Render(motion.TextSwapOptions{}).Style(s.FontSize(13), s.FontWeight(s.Medium))
		})
	})
}
```

## NumericText

`motion.NumericText` uses tabular numerals (`tnum`) and rolls changing digits
upward on increase and downward on decrease. Derive the displayed text and
numeric value from the same signal to preserve direction across formatting
changes such as `999K` to `1M`. To add tabular numerals and a native numeric
transition to an existing `ui.Text`, use `motion.ApplyNumeric`. Both support
`NumericCompact` (240 ms) and `NumericMetric` (320 ms) spring tempos, or a custom
`NumericOptions.Animation` (`*ui.Animation`; nil uses `Tempo`, negative
`Duration` updates immediately).

`ApplyNumeric` installs its own `Draw` handler on the element, so a later
`Draw` call replaces its disabled-state and format handling. Use
`motion.NumericText` when you need a custom `Draw`.

```go
func renderMetric(count *ui.Signal[int]) {
	text := func() string { return strconv.Itoa(count.Get()) }
	value := func() float64 { return float64(count.Get()) }
	motion.NumericText(text, value, motion.NumericOptions{
		Tempo: motion.NumericMetric,
	}).Style(s.FontSize(24), s.FontWeight(s.Semibold), s.TextColor(theme.Color(primaryText)))
}
```

See [Design foundations](foundation.md) for the shared appearance tokens paired
with these primitives.

[Implementation](../../ui/motion)
