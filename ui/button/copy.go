package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CopyButtonOptions selects a copy action's presentation. FeedbackDuration
// defaults to three seconds. ExpandLabel reveals the label on hover or focus,
// independently of Style.IconOnly. Clipboard writes use native MyGo receipts.
type CopyButtonOptions struct {
	// Style configures the copy button's visual variant, size, and icon-only face.
	Style Style
	// FeedbackDuration sets how long the copied or failure receipt stays visible (defaults to 3s).
	FeedbackDuration time.Duration
	// ExpandLabel reveals the text label on hover, focus, or active receipt independently of Style.IconOnly.
	ExpandLabel bool
	// RetainFocus keeps pointer focus on the button while copying. A
	// clipboard receipt never requests focus back from another control.
	RetainFocus bool
	// OnCopied optionally runs once after the platform confirms a write succeeded.
	OnCopied func(string)
}

type copyWidths struct {
	label, copied, failed, maxW float32
}

func sameCopyWidths(a, b *copyWidths) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// CopyButton copies content only on native activation. Success appears only
// after WriteClipboardThen succeeds; failures remain retryable. Repeated copies
// restart feedback. Changing reactive content retires any displayed or in-flight
// receipt. The returned element is for layout and focus, not OnClick.
func CopyButton[S1, S2 ui.StringValue](label S1, content S2, o CopyButtonOptions) ui.Element {
	c := ui.Current()
	lbl := buttonface.Label(label)
	readContent, contentDyn, _ := readers.String(content)
	var srcReader ui.Reader[string]
	if contentDyn {
		srcReader, _ = any(content).(ui.Reader[string])
	}
	return mountCopyButton(c, lbl, readContent, contentDyn, srcReader, o)
}

func mountCopyButton(
	c *ui.Context,
	label buttonface.TextLabel,
	readContent func() string, contentDyn bool, srcReader ui.Reader[string],
	o CopyButtonOptions,
) ui.Element {
	readLabel := label.Read
	style := o.Style
	fs := faceStyle(style)
	reduced := motion.Reduced()

	b := ui.ButtonBase()
	tokens := paintutil.ObserveTheme(b)
	effDis := buttonface.ObserveDisabled(b)

	duration := o.FeedbackDuration
	if duration <= 0 {
		duration = 3 * time.Second
	}

	if contentDyn && srcReader == nil {
		srcReader = ui.NewMemoFunc(readContent, nil)
	}

	checkClick := bindClickFocusCheck(b)
	status := clipboard.Bind(b, func() string { return ui.Untrack(readContent) }, clipboard.Options[string]{
		Source:   srcReader,
		Duration: duration,
		Disabled: effDis,
		Busy:     style.Busy,
		Allow:    checkClick,
		OnCopied: o.OnCopied,
	})
	// Dismiss transient pointer focus unless the host keeps it for a retry.
	readers.WatchInt(func() int { return int(status.Get()) }, func(next, _ int) {
		if clipboard.Status(next) == clipboard.Pending && !o.RetainFocus && b.Focused() && !b.FocusVisible() {
			mount.Blur(b)
		}
	})

	buttonface.StyleButton(b, fs, buttonface.StyleOpts{
		Tokens:          tokens,
		Reduced:         reduced,
		ApplySize:       true,
		SkipBusyControl: true,
		OverrideFace: func(tok *theme.Tokens, variant buttonface.Variant, _, _, _ bool) (s.Attr, bool) {
			if status.Get() != clipboard.Pending {
				return s.Attr{}, false
			}
			return buttonface.DisabledFaceAttr(tok, variant, style.IconOnly), true
		},
	})
	b.Style(s.AlignSelf(s.Start))
	buttonface.BindTextLabel(b, label)

	shownMemo := ui.NewMemo(func() string {
		loc := i18n.ResolveLocaleIn(c)
		switch status.Get() {
		case clipboard.Succeeded:
			return i18n.TextFor(loc, "copyCopied", nil)
		case clipboard.Failed:
			return i18n.TextFor(loc, "copyFailed", nil)
		default:
			return readLabel()
		}
	})
	b.Description(shownMemo.Get)

	widthsMemo := readers.MemoFunc(func() *copyWidths {
		tok := tokens.Get()
		loc := i18n.ResolveLocaleIn(c)
		fontSize := buttonface.FontSize(tok, fs)
		wLabel := buttonface.MeasureLabelWidth(c, tok, readLabel(), fontSize)
		wCopied := buttonface.MeasureLabelWidth(c, tok, i18n.TextFor(loc, "copyCopied", nil), fontSize)
		wFailed := buttonface.MeasureLabelWidth(c, tok, i18n.TextFor(loc, "copyFailed", nil), fontSize)
		return &copyWidths{label: wLabel, copied: wCopied, failed: wFailed, maxW: max(wLabel, wCopied, wFailed)}
	}, sameCopyWidths)

	if o.ExpandLabel {
		shownWidth := func() float32 {
			ws := widthsMemo.Get()
			switch status.Get() {
			case clipboard.Succeeded:
				return ws.copied
			case clipboard.Failed:
				return ws.failed
			default:
				return ws.label
			}
		}
		maxWidth := func() float32 { return widthsMemo.Get().maxW }
		disabled := func() bool {
			return status.Get() == clipboard.Pending || prop.ReadBool(style.Busy) || effDis.Get()
		}
		mountExpandingButton(c, b, tokens, reduced, style, shownMemo.Get, shownWidth, maxWidth, disabled, func() {
			copyButtonIcon(status, style, reduced)
		})
	} else {
		b.Tooltip(shownMemo.Get)
		if !style.IconOnly {
			b.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				padding, gap := buttonface.SizeSpacing(style.Size, tok)
				width := widthsMemo.Get().maxW
				return s.MinWidth(width + style.Size.IconSize() + gap + 2*padding + 2)
			}))
		}
		b.Children(func() {
			copyButtonIcon(status, style, reduced)
			if !style.IconOnly {
				ui.Text(shownMemo.Get).Style(s.SingleLine(true)).AccessHidden(true)
			}
		})
	}
	return b
}

func copyButtonIcon(status ui.Reader[clipboard.Status], style Style, reduced ui.Reader[bool]) {
	c := ui.Current()
	size := style.Size.IconSize()
	winHidden := c.WindowHidden()

	targetFor := func(st clipboard.Status) float32 {
		if st == clipboard.Succeeded {
			return 1
		}
		return 0
	}
	anim := ui.NewAnimated(targetFor(status.Peek()), ui.Animation{Duration: 150 * time.Millisecond})

	readers.WatchInt(func() int {
		v := int(status.Get()) << 1
		if reduced.Get() || winHidden.Get() {
			v |= 1
		}
		return v
	}, func(next, _ int) {
		target := targetFor(clipboard.Status(next >> 1))
		if next&1 != 0 {
			anim.Jump(target)
		} else {
			anim.Set(target)
		}
	})

	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true).Children(func() {
		ui.Icon(func() *ui.SVG {
			if status.Get() == clipboard.Failed {
				return icons.TriangleAlert()
			}
			return icons.Copy()
		}).Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.Width(size),
			s.Height(size),
			ui.LiveOpacity(func() float32 { return 1 - anim.Get() }),
			ui.LivePose(func() s.Transform {
				p := anim.Get()
				sc := 1 - 0.15*p
				return s.Transform{Scale: sc}
			}),
		).AccessHidden(true)

		ui.Icon(icons.Check()).Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.Width(size),
			s.Height(size),
			ui.LiveOpacity(anim),
			ui.LivePose(func() s.Transform {
				p := anim.Get()
				sc := 0.85 + 0.15*p
				return s.Transform{Scale: sc}
			}),
		).AccessHidden(true)
	})
}
