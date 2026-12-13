package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CopyButtonOptions selects a copy action's presentation. FeedbackDuration
// defaults to three seconds. ExpandLabel reveals the label on hover or focus,
// independently of Style.IconOnly. Clipboard writes use native MyGo receipts.
type CopyButtonOptions struct {
	Style            Style
	FeedbackDuration time.Duration
	ExpandLabel      bool
	// RetainFocus keeps pointer focus on the button while copying. A
	// clipboard receipt never requests focus back from another control.
	RetainFocus bool
	// OnCopied optionally runs once after the platform confirms a write succeeded.
	OnCopied func(string)
}

// CopyButton copies content only on native activation. Success appears only
// after WriteClipboardThen succeeds; failures remain retryable. Repeated copies
// restart feedback. Changing reactive content retires any displayed or in-flight
// receipt. The returned element is for layout and focus, not OnClick.
func CopyButton[S1, S2 ui.StringValue](label S1, content S2, o CopyButtonOptions) ui.Element {
	c := ui.Current()
	readLabel, labelDyn, initLabel := readers.String(label)
	readContent, contentDyn, _ := readers.String(content)
	var srcReader ui.Reader[string]
	if contentDyn {
		srcReader, _ = any(content).(ui.Reader[string])
	}
	return mountCopyButton(c, readLabel, labelDyn, initLabel, readContent, contentDyn, srcReader, o)
}

func mountCopyButton(
	c *ui.Context,
	readLabel func() string, labelDyn bool, initLabel string,
	readContent func() string, contentDyn bool, srcReader ui.Reader[string],
	o CopyButtonOptions,
) ui.Element {
	style := o.Style
	sr := resolveStyleReaders(style)

	b := ui.ButtonBase()
	probe := observeButton(b, o.ExpandLabel, nil, nil)
	tokens := probe.Tokens()
	var pressEpoch uint64
	guard := mount.GuardPress(b, probe, func() uint64 { return pressEpoch }, nil)

	// Native disable clears the pressed state synchronously, even when
	// the ancestor re-enables before the next paint.
	awaitingRelease := false
	mount.ObserveRelease(b, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				awaitingRelease = false
			}
		}
	})
	b.OnPress(func(down bool) {
		if !down && awaitingRelease {
			pressEpoch++
			awaitingRelease = false
		}
	})

	duration := o.FeedbackDuration
	if duration <= 0 {
		duration = 3 * time.Second
	}

	if contentDyn && srcReader == nil {
		// Only a function needs a memo. It gives constant functions a
		// watchable source and forwards even equal-value publications.
		srcReader = ui.NewMemoFunc(readContent, nil)
	}

	// Invalidate on dependency changes even when a handler restores
	// the original value before reactive effects run.
	if srcReader != nil {
		ui.WatchFunc(srcReader.Get, func(_, _ string) { pressEpoch++ }, nil)
	}

	var disReader ui.Reader[bool]
	if sr.disStatic || sr.disDyn {
		disReader = ui.NewMemoFunc(sr.disabled, nil)
		sr.disabled = disReader.Get
	}
	if sr.busyDyn {
		sr.busy = ui.NewMemoFunc(sr.busy, nil).Get
	}
	locked := func() bool { return sr.disabled() || sr.busy() }
	if sr.disDyn || sr.busyDyn {
		ui.WatchFunc(locked, func(_, _ bool) { pressEpoch++ }, nil)
	}

	status := clipboard.Bind(b, func() string { return ui.Untrack(readContent) }, clipboard.Options[string]{
		Source:   srcReader,
		Duration: duration,
		Disabled: disReader,
		Busy:     sr.busy,
		Allow:    guard.AllowClick,
		OnCopied: o.OnCopied,
	})
	// Dismiss transient pointer focus unless the host keeps it for a retry.
	readers.WatchSnapshot(status.Get, func(next, _ clipboard.Status) {
		if next == clipboard.Pending {
			pressEpoch++
			if !o.RetainFocus && b.Focused() && !b.FocusVisible() {
				mount.Blur(b)
			}
		}
	})

	unavailable := ui.NewMemo(func() bool { return status.Get() == clipboard.Pending || locked() })
	styleButtonInternal(b, style, styleInternalOpts{
		probe:            probe,
		applySize:        true,
		skipDisabled:     true,
		skipBusyControl:  true,
		skipReleaseGuard: true,
		overrideFace: func(tok *theme.Tokens, variant Variant, _, _, _ bool) (s.Attr, bool) {
			if !unavailable.Get() {
				return s.Attr{}, false
			}
			eff := style
			eff.Variant = variant
			bg, ink, edge := resolveActionFace(*tok, eff, true, false, false)
			return s.Of(s.Background(bg), s.TextColor(ink), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge), s.Scale(1)), true
		},
	})
	b.Style(s.AlignSelf(s.Start))
	bindTextLabel(b, readLabel, labelDyn, initLabel)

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

	widthsMemo := readers.Memo(func() [4]float32 {
		tok := tokens.Get()
		loc := i18n.ResolveLocaleIn(c)
		fontSize := buttonFontSize(*tok, style)
		wLabel := measureButtonLabelWidth(c, tok, readLabel(), fontSize)
		wCopied := measureButtonLabelWidth(c, tok, i18n.TextFor(loc, "copyCopied", nil), fontSize)
		wFailed := measureButtonLabelWidth(c, tok, i18n.TextFor(loc, "copyFailed", nil), fontSize)
		return [4]float32{wLabel, wCopied, wFailed, max(wLabel, wCopied, wFailed)}
	})

	if o.ExpandLabel {
		shownWidth := func() float32 {
			ws := widthsMemo.Get()
			switch status.Get() {
			case clipboard.Succeeded:
				return ws[1]
			case clipboard.Failed:
				return ws[2]
			default:
				return ws[0]
			}
		}
		maxWidth := func() float32 { return widthsMemo.Get()[3] }
		disabled := func() bool { return unavailable.Get() || probe.Get() }
		mountExpandingButton(c, b, tokens, style, shownMemo.Get, shownWidth, maxWidth, disabled, func() {
			copyButtonIcon(status, style, sr.reduced)
		})
	} else {
		b.Tooltip(shownMemo.Get)
		if !style.IconOnly {
			b.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				padding, gap := sizeSpacing(style.Size, tok)
				width := widthsMemo.Get()[3]
				return s.MinWidth(width + style.Size.IconSize() + gap + 2*padding + 2)
			}))
		}
		b.Children(func() {
			copyButtonIcon(status, style, sr.reduced)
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

	readers.WatchSnapshot(func() [2]int {
		r := 0
		if reduced.Get() || winHidden.Get() {
			r = 1
		}
		return [2]int{int(status.Get()), r}
	}, func(next, _ [2]int) {
		target := targetFor(clipboard.Status(next[0]))
		if next[1] != 0 {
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
