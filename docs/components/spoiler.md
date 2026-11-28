# Spoiler Text

`ui/spoiler` presents literal text behind a native click-to-reveal control.
It belongs to L1 because it owns one value's presentation and disclosure action.

| Code | Form | Treatment |
| --- | --- | --- |
| `Spoiler-01` | Grain Spoiler Text | Drifting, twinkling neutral grain clears in a wave from the activation point |
| `Spoiler-02` | Frosted Blur Spoiler Text | Continuous frosted-glass capsules with drifting ambient blobs and a soft sheen dissolve away |
| `Spoiler-03` | Pixel Spoiler Text | Crisp pixel-cell matrix wakes near the pointer and flashes away along a diamond wave |

The frosted form also demonstrates independent account/link visibility and
caller-owned copy actions.

## Usage

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/button"
    "github.com/mira-lake/mila-ui/ui/spoiler"
)

type AccountView struct {
    Account string
    Cover spoiler.State
}

func (v *AccountView) View(c *ui.Context) {
    ui.Row(c).FillWidth().MaxWidth(352).MinWidth(0).Gap(4).
        AlignItems(ui.Start).Children(func() {
        c.Key("account")
        spoiler.Text(c, &v.Cover, v.Account, spoiler.Options{
            Label: "Subscription account", Variant: spoiler.Veil, Width: 320,
        })
        c.Key("copy")
        button.CopyButton(c, "Copy account", v.Account, button.CopyButtonOptions{
            Style: button.Style{
                Variant: button.Quiet, Size: button.Small, IconOnly: true,
                Disabled: !v.Cover.Revealed,
            },
        })
    })
}
```

Keep one `spoiler.State` per original value and window. The zero value starts
concealed. A changed text value automatically conceals again. When switching
between records with identical text, retain separate states or call `Reset`.
The host can also set `Revealed` directly; automatic timeout, navigation and
window-blur policies belong to the application. `Reset` releases the observed
text and conceals on the next build. Use the original record's `c.Key` before
construction. The returned `ui.Element` is valid only for the current build.

## Interaction and visibility

- Pointer click, Enter and Space toggle visibility using native `ButtonBase`.
- Escape conceals the focused control; focus stays on the original button.
- `Label` names the field, such as "Account". Do not put its concealed value in
  this label. The library supplies localized show/hide actions and a concealed
  control's tooltip. Revealed controls leave Escape available to conceal.
- Concealed values use native `Invisible` text to retain shaping and wrapping.
  They are not painted or exposed in accessibility descriptions or text selection.
- Revealed values are rendered literally, including newlines, and exposed as
  the button's accessible description. They wrap without ellipsis. The component
  has no built-in copy command; the caller can offer [CopyButton](button.md).
- Nil state and empty text disable the concealed control. `Disabled` blocks
  user activation while preserving an already revealed value's presentation.

This is presentation privacy for content already available to the application;
authorization and storage remain with the host. Concealing makes the native
text invisible immediately, including during an unfinished transition; its measured layout remains in place. Copying a
revealed value places it on the system clipboard; hiding does not clear that
caller-requested copy.

## Appearance and motion

The default width is 240 DIPs; `Width` sets a preferred total width. Nonpositive
or nonfinite widths use the default, and the parent always caps the width.
Both states use the same native text element, so the cover and revealed body
have identical width, height and wrapping from the first frame. The body keeps
4/8 DIP vertical/horizontal padding and 14 DIP text on 20 DIP lines. The body is
transparent; the concealment silhouette follows synthetic line bands, and the
revealed text rests cleanly on the host surface. A separate 28×28 DIP visibility
action uses the same 14 DIP glyph as compact copy buttons. Actions align with the first
line, including when a value wraps, and follow right-to-left direction.

The account example reserves a 28 DIP copy action in both states, disabled
until reveal. Both account and subscription fields use the same 352 DIP maximum
row and action columns; narrow rows shrink the text area instead of wrapping
buttons onto another line. The application decides which actions to supply.

All three variants use theme foreground/secondary ink, native focus and eye-action
hover/pressed feedback. The eye sits inset from the trailing focus edge.
Concealment uses ragged line bands derived only from the measured box. The
original glyphs remain hidden. No full-field background
remains after reveal. The eye action stays visible in either state.

Grain uses up to 800 deterministic specks, drifting and twinkling independently.
Veil blurs synthetic word-like shapes with native Gaussian blur and adds a
low-contrast sheen. It never blurs the concealed original into visible pixels.
Visible, enabled covers request paint-only frames at 24 fps while idle and 60 fps during transitions, without rebuilding
the view. Offscreen, disabled and fully revealed controls request no idle frames.

Reveal takes 480 ms for Grain, 380 ms for Veil and 460 ms for Pixel.
The wave starts at the click position and text sharpens from up to 4 DIPs of blur. Keyboard activation starts at the first line's
reading edge, including RTL. Reconcealment completes in 240 ms, with the original
text becoming invisible immediately. `ReduceMotion` and the system preference
use a static cover and immediate disclosure while preserving interaction and
visibility semantics.

[Implementation](../../ui/spoiler)
