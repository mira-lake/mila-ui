package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

// CopyButtonOptions selects a copy action's presentation. FeedbackDuration
// defaults to three seconds. ExpandLabel reveals the label on hover or focus,
// independently of Style.IconOnly. Clipboard writes use native MyGo receipts.
type CopyButtonOptions struct {
	Style            Style
	FeedbackDuration time.Duration
	ExpandLabel      bool
}

// CopyButton copies content only on native activation. Success appears only
// after WriteClipboardThen succeeds; failures remain retryable. Repeated copies
// restart feedback. Set c.Key for the original content owner and window before
// calling. The returned element is for layout/focus, not OnClick or Clicked.
// It retains neither Context nor build-scoped elements in its receipt callback.
func CopyButton(c *ui.Context, label, content string, o CopyButtonOptions) ui.Element {
	style := o.Style
	b := StyleButton(c, ui.ButtonBase(c), style).AlignSelf(ui.Start).Label(label)
	duration := o.FeedbackDuration
	if duration <= 0 {
		duration = 3 * time.Second
	}
	status := clipboard.Bind(c, b, content, func() string { return content }, duration)
	copied, failed := i18n.Text(c, "copyCopied", nil), i18n.Text(c, "copyFailed", nil)
	shown := label
	switch status {
	case clipboard.Succeeded:
		shown = copied
	case clipboard.Failed:
		shown = failed
	}
	b.Description(shown)
	if o.ExpandLabel {
		fontSize := buttonFontSize(theme.TokensOf(c), style)
		wLabel := buttonLabelWidth(c, label, fontSize)
		wCopied := buttonLabelWidth(c, copied, fontSize)
		wFailed := buttonLabelWidth(c, failed, fontSize)
		shownWidth := wLabel
		switch status {
		case clipboard.Succeeded:
			shownWidth = wCopied
		case clipboard.Failed:
			shownWidth = wFailed
		}
		if showExpandingTooltip(b, shownWidth, style.Selected) {
			b.Tooltip(shown)
		}
		expandingButtonContent(c, b, shown, max(wLabel, wCopied, wFailed), style, func() { copyButtonIcon(c, b, status, style) })
	} else {
		b.Tooltip(shown)
		if !style.IconOnly {
			padding, gap := sizeSpacing(style.Size, c.Theme())
			fontSize := buttonFontSize(theme.TokensOf(c), style)
			width := max(buttonLabelWidth(c, label, fontSize), buttonLabelWidth(c, copied, fontSize), buttonLabelWidth(c, failed, fontSize))
			b.MinWidth(width + style.Size.IconSize() + gap + 2*padding + 2)
		}
		b.Children(func() {
			copyButtonIcon(c, b, status, style)
			if !style.IconOnly {
				ui.Text(c, shown).SingleLine().AccessHidden(true)
			}
		})
	}
	return b
}

func copyButtonIcon(c *ui.Context, b ui.Element, result clipboard.Status, style Style) {
	size := style.Size.IconSize()
	target := float32(0)
	if result == clipboard.Succeeded {
		target = 1
	}
	progress := target
	if !motion.Reduced(c, style.ReduceMotion) {
		progress = b.AnimateTo("mila-copy-check", target, ui.Animation{Duration: 150 * time.Millisecond})
	}
	c.Key("copy-symbol")
	ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Children(func() {
		icon := icons.Copy()
		if result == clipboard.Failed {
			icon = icons.TriangleAlert()
		}
		ui.Icon(c, icon).Absolute().Top(0).Start(0).Size(size, size).
			Opacity(1-progress).Scale(1-.15*progress, 1-.15*progress).AccessHidden(true)
		ui.Icon(c, icons.Check()).Absolute().Top(0).Start(0).Size(size, size).
			Opacity(progress).Scale(.85+.15*progress, .85+.15*progress).AccessHidden(true)
	})
}
