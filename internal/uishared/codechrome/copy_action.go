package codechrome

import (
	"errors"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// ErrClipboardWriteFailed reports that the platform refused a clipboard write
// triggered by CopyAction.
var ErrClipboardWriteFailed = errors.New("codechrome: clipboard write failed")

// CopyActionOptions configures a shared clipboard copy toolbar button built on
// clipboard.Bind and ui/button.
type CopyActionOptions struct {
	// Source lazily returns the payload text on activation.
	Source func() string
	// SourceKey optionally tracks a revision identity whose changes retire
	// in-flight or displayed clipboard receipts.
	SourceKey ui.Reader[uint64]
	// Label optionally overrides the idle accessible label.
	Label prop.Text
	// CopiedLabel optionally overrides the succeeded accessible label.
	CopiedLabel prop.Text
	// Tooltip optionally overrides the button tooltip. When nil, the active
	// accessible label is used.
	Tooltip prop.Text
	// IdleKey overrides the localized idle key when Label is nil (defaults to "copy").
	IdleKey string
	// CopiedKey overrides the localized copied key when CopiedLabel is nil
	// (defaults to "copyCopied").
	CopiedKey string
	// Compact selects button.Compact sizing instead of button.Small.
	Compact bool
	// Disabled optionally blocks activation without writing native .Disabled on
	// the returned button element.
	Disabled prop.Bool
	// Duration controls how long Succeeded/Failed feedback persists (defaults to 2s).
	Duration time.Duration
	// OnCopied runs once after a clipboard write succeeds for an active attempt.
	OnCopied func(string)
	// OnError runs once when a clipboard write transitions to clipboard.Failed.
	OnError func(error)
}

// CopyAction builds a focus-preserving copy icon button backed by clipboard.Bind.
// Callers may freely chain native .Disabled(...) onto the returned element.
func CopyAction(o CopyActionOptions) (ui.Element, ui.Reader[clipboard.Status]) {
	c := ui.Current()
	size := button.Small
	if o.Compact {
		size = button.Compact
	}
	btnStyle := button.Style{Variant: button.Quiet, Size: size, IconOnly: true}
	idleKey := o.IdleKey
	if idleKey == "" {
		idleKey = "copy"
	}
	copiedKey := o.CopiedKey
	if copiedKey == "" {
		copiedKey = "copyCopied"
	}
	dur := o.Duration
	if dur <= 0 {
		dur = 2 * time.Second
	}

	b := button.StyleButton(ui.ButtonBase(), btnStyle).KeepFocus()
	var disReader ui.Reader[bool]
	if o.Disabled != nil {
		disReader = readers.FlagOf(o.Disabled)
	}
	status := clipboard.Bind(b, o.Source, clipboard.Options[uint64]{
		Source:   o.SourceKey,
		Duration: dur,
		Disabled: disReader,
		OnCopied: o.OnCopied,
	})
	if o.OnError != nil {
		onError := o.OnError
		ui.Watch(status.Get, func(next, prev clipboard.Status) {
			if next == clipboard.Failed && prev != clipboard.Failed {
				onError(ErrClipboardWriteFailed)
			}
		})
	}

	idleFallback := i18n.Live(c, idleKey)
	copiedFallback := i18n.Live(c, copiedKey)
	failedText := i18n.Live(c, "copyFailed")

	label := ui.NewMemo(func() string {
		switch status.Get() {
		case clipboard.Succeeded:
			if o.CopiedLabel != nil {
				if v := o.CopiedLabel(); v != "" {
					return v
				}
			}
			return copiedFallback()
		case clipboard.Failed:
			return failedText()
		default:
			if o.Label != nil {
				if v := o.Label(); v != "" {
					return v
				}
			}
			return idleFallback()
		}
	})
	tip := label.Get
	if o.Tooltip != nil {
		customTip := o.Tooltip
		tip = func() string {
			if v := customTip(); v != "" {
				return v
			}
			return label.Get()
		}
	}
	glyph := ui.NewMemo(func() *ui.SVG {
		switch status.Get() {
		case clipboard.Succeeded:
			return icons.Check()
		case clipboard.Failed:
			return icons.TriangleAlert()
		default:
			return icons.Copy()
		}
	})

	b.Label(label).Tooltip(tip)
	button.RenderContent(b, label, button.Options{
		Style: btnStyle,
		Icon:  glyph.Get,
	})
	StyleActiveToolWhen(b, func() bool { return status.Get() == clipboard.Succeeded }, .1)
	return b, status
}
