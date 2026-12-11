package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	// OnCopied optionally runs once after the platform confirms a write succeeded.
	OnCopied func(string)
}

// CopyButton copies content only on native activation. Success appears only
// after WriteClipboardThen succeeds; failures remain retryable. Repeated copies
// restart feedback. Changing reactive content retires any displayed or in-flight
// receipt. The returned element is for layout and focus, not OnClick.
func CopyButton[S1, S2 ui.StringValue](label S1, content S2, o CopyButtonOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	readLabel, labelDyn, initLabel := stringSource(label)
	readContent, contentDyn, _ := stringSource(content)
	style := o.Style
	sr := resolveStyleReaders(style)

	b := ui.ButtonBase()
	styleButtonInternal(b, style, styleInternalOpts{
		applySize:        true,
		skipDisabled:     true,
		skipBusyControl:  true,
		skipReleaseGuard: true,
	})
	b.Style(s.AlignSelf(s.Start))
	bindTextLabel(b, readLabel, labelDyn, initLabel)

	probe := attachDisabledProbe(b, true, sr.disabled, nil)
	tokens = probe.Tokens()
	releaseBlocked := attachSelfReleaseGuard(b, probe)

	duration := o.FeedbackDuration
	if duration <= 0 {
		duration = 3 * time.Second
	}

	var srcReader ui.Reader[string]
	if contentDyn {
		switch x := any(content).(type) {
		case *ui.Signal[string]:
			srcReader = x
		case *ui.Memo[string]:
			srcReader = x
		case *ui.Async[string]:
			srcReader = x
		default:
			// Normalize func() string through a Memo so constant-returning
			// closures do not trigger StaticEffects inside clipboard.Bind's
			// Watch while reactive closures still retire receipts live.
			srcReader = ui.NewMemo(readContent)
		}
	}

	var disReader ui.Reader[bool]
	if sr.disStatic || sr.disDyn || sr.busyStatic || sr.busyDyn {
		disReader = boolReaderFunc{
			get:  func() bool { return sr.disabled() || sr.busy() },
			peek: func() bool { return ui.Untrack(sr.disabled) || ui.Untrack(sr.busy) },
		}
	}

	status := clipboard.Bind(b, func() string { return ui.Untrack(readContent) }, clipboard.Options[string]{
		Source:   srcReader,
		Duration: duration,
		Disabled: disReader,
		Allow: func() bool {
			return !probe.Peek() && !releaseBlocked()
		},
		OnCopied: o.OnCopied,
	})
	if sr.busyStatic || sr.busyDyn {
		b.Busy(func() bool { return status.Get() == clipboard.Pending || sr.busy() })
	}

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

	widthsMemo := ui.NewMemo(func() [4]float32 {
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
		unavailable := func() bool {
			return status.Get() == clipboard.Pending || sr.disabled() || sr.busy() || probe.Get()
		}
		mountExpandingButton(c, b, tokens, style, shownMemo.Get, shownWidth, maxWidth, unavailable, func() {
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

	ui.Watch(func() [2]int {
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
