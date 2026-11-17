package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

// CopyButtonOptions selects a copy action's presentation. FeedbackDuration
// defaults to three seconds. ExpandLabel reveals the label on hover or focus,
// independently of Style.IconOnly. Clipboard writes use native MyGo receipts.
type CopyButtonOptions struct {
	Style            ButtonStyle
	FeedbackDuration time.Duration
	ExpandLabel      bool
}

type copyButtonState struct {
	content    string
	generation uint64
	pending    bool
	result     int // 0: idle, 1: copied, 2: failed
	until      time.Time
}

// CopyButton copies content only on native activation. Success appears only
// after WriteClipboardThen succeeds; failures remain retryable. Repeated copies
// restart feedback. Set c.Key for the original content owner and window before
// calling. The returned element is for layout/focus, not OnClick or Clicked.
// It retains neither Context nor build-scoped elements in its receipt callback.
func CopyButton(c *ui.Context, label, content string, o CopyButtonOptions) ui.Element {
	b := ui.ButtonBase(c)
	s := ui.Local(b, "mila-copy", func() copyButtonState { return copyButtonState{content: content} })
	if s.content != content {
		s.content, s.result, s.pending, s.until = content, 0, false, time.Time{}
		s.generation++
	}
	duration := o.FeedbackDuration
	if duration <= 0 {
		duration = 3 * time.Second
	}
	if s.result != 0 {
		if s.until.IsZero() {
			s.until = c.Now().Add(duration)
		}
		if !c.Now().Before(s.until) {
			s.result, s.until = 0, time.Time{}
		} else {
			c.After(s.until.Sub(c.Now()))
		}
	}
	style := o.Style
	style.Busy = style.Busy || s.pending
	b = StyleButton(c, b, style).AlignSelf(ui.Start).Label(label)
	copied, failed := i18n.Text(c, "copyCopied", nil), i18n.Text(c, "copyFailed", nil)
	shown := label
	switch s.result {
	case 1:
		shown = copied
	case 2:
		shown = failed
	}
	b.Description(shown).Tooltip(shown)
	if o.ExpandLabel {
		expandingButtonContent(c, b, shown, max(buttonLabelWidth(c, label), buttonLabelWidth(c, copied), buttonLabelWidth(c, failed)), style, func() { copyButtonIcon(c, b, s.result, style) })
	} else {
		if !style.IconOnly {
			width := max(buttonLabelWidth(c, label), buttonLabelWidth(c, copied), buttonLabelWidth(c, failed))
			b.MinWidth(width + style.Size.IconSize() + theme.SpaceInline + 2*c.Theme().Space(3) + 2)
		}
		b.Children(func() {
			copyButtonIcon(c, b, s.result, style)
			if !style.IconOnly {
				ui.Text(c, shown).SingleLine().AccessHidden(true)
			}
		})
	}
	// Claim Enter at the control so an enclosing native list cannot submit its
	// own selected row instead. Register it even on pointer-activation frames.
	enter := b.Shortcut(0, ui.KeyEnter)
	if b.Clicked() || enter {
		s.generation++
		generation := s.generation
		s.pending, s.result, s.until = true, 0, time.Time{}
		c.WriteClipboardThen(content, func(err error) {
			if s.generation != generation {
				return
			}
			s.pending = false
			s.result = 1
			if err != nil {
				s.result = 2
			}
		})
	}
	return b
}

func copyButtonIcon(c *ui.Context, b ui.Element, result int, style ButtonStyle) {
	size := style.Size.IconSize()
	target := float32(0)
	if result == 1 {
		target = 1
	}
	progress := target
	if !style.ReduceMotion && !c.Preferences().ReduceMotion {
		progress = b.AnimateTo("mila-copy-check", target, ui.Animation{Duration: 150 * time.Millisecond})
	}
	c.Key("copy-symbol")
	ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Children(func() {
		icon := icons.Copy()
		if result == 2 {
			icon = icons.TriangleAlert()
		}
		ui.Icon(c, icon).Absolute().Top(0).Start(0).Size(size, size).
			Opacity(1-progress).Scale(1-.15*progress, 1-.15*progress).AccessHidden(true)
		ui.Icon(c, icons.Check()).Absolute().Top(0).Start(0).Size(size, size).
			Opacity(progress).Scale(.85+.15*progress, .85+.15*progress).AccessHidden(true)
	})
}
