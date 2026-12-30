package button

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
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
	// SourceVersion optionally supplies a reactive revision for content.
	// When non-nil, changing SourceVersion retires any displayed or in-flight
	// receipt, and content (such as a func() string) is evaluated lazily only
	// when the user activates copy instead of being tracked eagerly.
	SourceVersion prop.Int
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
// restart feedback. Changing reactive content cancels a held press and retires
// any pending or displayed receipt. With CopyButtonOptions.SourceVersion,
// only revision changes invalidate a copy and content is read on activation.
// The returned element is for layout and focus, not OnClick.
func CopyButton[S1, S2 ui.StringValue](label S1, content S2, o CopyButtonOptions) ui.Element {
	c := ui.Current()
	lbl := buttonface.Label(label)
	readContent := readers.StringGetter(content)
	src, _ := any(content).(ui.Reader[string])
	if fn, ok := any(content).(func() string); ok && fn != nil && o.SourceVersion == nil {
		src = ui.NewMemoFunc(readContent, nil)
	}
	return mountCopyButton(c, lbl, readContent, src, o)
}

func mountCopyButton(
	c *ui.Context,
	label buttonface.TextLabel,
	readContent func() string, srcReader ui.Reader[string],
	o CopyButtonOptions,
) ui.Element {
	readLabel := label.Read
	style := o.Style
	fs := faceStyle(style)
	reduced := motion.Reduced()

	b := ui.ButtonBase()
	tokens := paintutil.ObserveTheme(b)
	if style.Busy != nil && !style.NoTabStop {
		readers.WatchBool(style.Busy, func(busy, _ bool) { b.TabStop(!busy) })
	}

	duration := o.FeedbackDuration
	if duration <= 0 {
		duration = 3 * time.Second
	}

	if o.SourceVersion != nil {
		srcReader = readers.Memo(func() string { return strconv.Itoa(o.SourceVersion()) })
	}
	var allow func() bool
	if !readers.IsNil(srcReader) {
		generation := mount.OwnerGeneration(srcReader.Get)
		blocked := mount.GuardTargetRelease(b, func() func() bool {
			source, owner := srcReader.Peek(), generation()
			return func() bool { return owner == generation() && source == srcReader.Peek() }
		})
		allow = func() bool { return !blocked() }
	}

	status := clipboard.Bind(b, func() string { return ui.Untrack(readContent) }, clipboard.Options[string]{
		Source:   srcReader,
		Allow:    allow,
		Duration: duration,
		Busy:     style.Busy,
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
		effDis := buttonface.ObserveDisabled(b)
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
		activeReceipt := func() bool {
			st := status.Get()
			return st == clipboard.Succeeded || st == clipboard.Failed
		}
		tipShown := mountExpandingButton(b, tokens, reduced, style, shownMemo.Get, shownWidth, maxWidth, disabled, activeReceipt, func() {
			copyButtonIcon(status, style, tokens)
		})
		// Announce receipts when expansion suppresses the tooltip. The
		// resting label is already the button's accessible name.
		b.Description(func() string {
			if tipShown.Get() || !activeReceipt() {
				return ""
			}
			return shownMemo.Get()
		})
	} else {
		b.Tooltip(shownMemo.Get)
		if !style.IconOnly {
			b.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				padding, gap := buttonface.SizeSpacing(style.Size, tok)
				width := widthsMemo.Get().maxW
				return s.Width(width + style.Size.IconSize() + gap + 2*padding + 2)
			}))
		}
		b.Children(func() {
			copyButtonIcon(status, style, tokens)
			if !style.IconOnly {
				ui.Text(shownMemo.Get).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…")).AccessHidden(true)
			}
		})
	}
	return b
}

func copyButtonIcon(status ui.Reader[clipboard.Status], style Style, tokens ui.Reader[*theme.Tokens]) {
	size := style.Size.IconSize()
	slot := ui.Box().Style(s.Size(size), s.NoShrink(true)).AccessHidden(true)
	failed := func() bool { return status.Get() == clipboard.Failed }
	exit := choiceface.MarkStrokeExitSpring
	exit.Spring.Duration = 150 * time.Millisecond
	stroke := choiceface.MarkProgress(slot, func() bool { return status.Get() == clipboard.Succeeded }, failed, choiceface.MarkStrokeEnterSpring, exit)
	pulse, fire := choiceface.MicroPulse(slot, func() bool { return status.Get() != clipboard.Succeeded })
	ui.Watch(status.Get, func(next, _ clipboard.Status) {
		if next == clipboard.Succeeded {
			fire()
		}
	})
	selected := ui.NewMemo(func() bool { return prop.ReadBool(style.Selected) })
	slot.Children(func() {
		ui.Icon(func() *ui.SVG {
			if failed() {
				return icons.TriangleAlert()
			}
			return icons.Copy()
		}).Style(s.Position(s.Absolute), s.Insets(0), s.Size(size),
			ui.LiveOpacity(func() float32 { return max(0, 1-2*stroke.Get()) }),
			ui.LivePose(func() s.Transform { return s.Transform{Scale: 1 - 0.15*stroke.Get()} }),
		).AccessHidden(true)
	})
	paintutil.RepaintOn(func() any {
		return struct {
			stroke, pulse float32
			selected      bool
			tokens        *theme.Tokens
		}{stroke.Get(), pulse.Get(), selected.Get(), tokens.Get()}
	}, slot)
	slot.Draw(func(p *ui.Painter, r ui.Rect) {
		progress := stroke.Peek()
		if progress <= 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := buttonface.ResolveActionFace(tok, buttonface.Variant(style.Variant), style.IconOnly, selected.Peek(), p.Disabled(), false, false).Ink
		// The check path occupies half its reference square.
		pad := size*0.13 + 1.5*pulse.Peek()
		box := ui.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
		choiceface.PaintCheckmark(p, box, progress, paintutil.Color(p.Theme(), ink).Alpha(min(1, progress*4)))
	})
}
