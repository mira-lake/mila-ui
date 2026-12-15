# Expandable text

`ui/expandabletext` shows the first measured lines of ordinary text, with a soft
alpha fade and a lightweight disclosure only when it overflows. It has no card
shell.

Gallery: **内容与集合 / 长文本折叠**, `ExpandableText-01` (three lines),
`ExpandableText-02` (two-line instructions), `ExpandableText-03` (six-line,
multi-paragraph prose). Each includes full-text copy. Detail pages place width and duration controls
in the separate customization area below the preview.
All three forms use their exact opaque host color for `FadeBackground`, matching
the painted-edge path used by plain-text speech bubbles. Directory and reading
stages use their own light/dark surfaces and the shared black inset in pure black.
The copyable usage paints the same surface it supplies to the fade.
The default transition remains 240 ms / ease-out.

```go
import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

Keep the value and state on the original object, separately per window.
Initialize `Text` with `ui.NewSignal(body)` and `Expanded` with
`ui.NewSignal(false)`. Update the text with `message.Text.Set(body)`.

```go
type Message struct {
	ID       string
	Text     *ui.Signal[string]
	Expanded *ui.Signal[bool]
}

func messageBody(message *Message) {
	background := s.Palette.Surface
	ui.Column().Style(s.Background(background)).Children(func() {
		expandabletext.Text(message.Expanded, message.Text, expandabletext.Options{
			Duration:       180 * time.Millisecond,
			Ease:           ui.EaseOut,
			Lines:          3,
			FadeBackground: func() s.Color { return background },
			MoreLabel:      prop.Str("Read more"),
			LessLabel:      prop.Str("Show less"),
		})
	})
}
```

Set `Lines: 2` for dense descriptions, or `Lines: 6` for longer responses.
`Lines` is a maximum budget of measured line boxes. Blank lines inside that
budget preserve paragraph spacing; trailing empty preview lines are omitted,
so the fade ends on visible text and the action stays nearby. Overflow and fade
geometry use the actual native row boxes, including taller fallback glyphs. The full value,
including every newline, remains intact. Font defaults follow the theme;
`Font`, `FontSize` and `LineHeight` explicitly configure the measured typography.
Measurement uses native shaping and current wrapping, including Chinese text and
long unbroken strings. It never truncates a string. Alpha masking works on
transparent or colored surfaces. When the host owns a uniform opaque surface,
set `FadeBackground` to that exact color to paint only the final line-height edge
instead of rasterizing an alpha mask over the whole text viewport. The default
and translucent values retain alpha masking. The optimization preserves the
measured preview, native selection and reversal behavior.

The host retains the complete value and copies that value with its own action,
such as `button.CopyButton`. Short text and fully expanded text use native
selection. Selection is unavailable while clamped or moving closed, preventing
invisible selection. The full literal text remains in native accessibility;
the button exposes its expanded state and accepts Enter/Space. No interactive
content slot is offered: URLs are literal text. This is not a Markdown renderer.

Appending or replacing text, resizing, and changing typography preserve the
host's expansion intent. In a list, use `message.ID` as the stable key for `ui.For`
and retain the same signals for that ID. Passing nil for `expanded` displays
the full value without a disclosure. The animation reverses from its current
height. Explicit and system reduced motion snap to the target. No timers or background workers are owned by the component.

The default transition is 240 ms with native ease-out. Set `Duration` to a
positive `time.Duration` and `Ease` to a native easing function, for example
180 ms / `ui.EaseOut` for a faster response or 400 ms / `ui.Linear` for a
slower constant-speed transition. Nonpositive duration uses the default; use
`theme.WithReducedMotion` or `motion.Adopt` for immediate changes. Label, chevron and fade stay tied to
height. The detail page customization area exposes a 100–600 ms slider; the copyable code follows
its current value and the selected 320/620 DIP width. Changing duration does not
reset host expansion state.

Desktop screen readers and device frame rates require platform verification;
see [Web accessibility limits](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/expandabletext)
