package markdown

import (
	"embed"
	"io/fs"
	"time"

	mygoi18n "github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

//go:embed fencelocales/*.json
var fenceLocaleFS embed.FS

var fenceCopyCatalog = mustFenceCopyCatalog()

func mustFenceCopyCatalog() *mygoi18n.Catalog {
	sub, err := fs.Sub(fenceLocaleFS, "fencelocales")
	if err != nil {
		panic(err)
	}
	cat, err := mygoi18n.NewLibraryCatalog(sub, "en", "mygo")
	if err != nil {
		panic(err)
	}
	return cat
}

func resolvePaintColor(p *ui.Painter, col s.Color) s.Color {
	if p != nil && col.Themed() {
		if t := p.Theme(); t != nil {
			return t.Resolve(col)
		}
	}
	return col
}

// Check availability on both sides of a gesture and pin the action to the
// source or owner that was current when the press started.
func attachClickGuard(b ui.Element, isDisabled func() bool, captureToken func() any, action func()) {
	if !b.Valid() || action == nil {
		return
	}
	blocked := mount.GuardTargetRelease(b, nil, func() func() bool {
		if isDisabled != nil && isDisabled() {
			return readers.False
		}
		if captureToken == nil {
			return nil
		}
		token := captureToken()
		return func() bool { return token == captureToken() }
	})
	b.OnClick(func() {
		if !blocked() && (isDisabled == nil || !isDisabled()) {
			action()
		}
	})
}

func buildSourceCopyTool(
	c *ui.Context,
	st *State,
	source func() string,
	text func() string,
	isDisabled func() bool,
	isInactiveNow func() bool,
	hostInactive ui.Reader[bool],
	captureToken func() any,
	reduced ui.Reader[bool],
) (ui.Element, ui.Reader[clipboard.Status]) {
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	label := func() string {
		key := "markdownCopySource"
		switch status.Get() {
		case clipboard.Succeeded:
			key = "markdownCopiedSource"
		case clipboard.Failed:
			key = "copyFailed"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
	var b ui.Element
	pendingHost := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	bStyle := button.Style{
		Variant:          button.Quiet,
		Size:             button.Compact,
		IconOnly:         true,
		ReduceMotionFunc: reduced.Get,
	}
	pendingHost.Children(func() {
		b = button.Button(label, button.Options{
			Style:    bStyle,
			IconFunc: func() *ui.SVG { return copyGlyph(status.Get()) },
		}).KeepFocus()
	})

	feedback := copyFeedback{c: c, btn: b, status: status, text: text, disabled: isDisabled, inactive: isInactiveNow}
	feedback.bind(st, source, hostInactive, captureToken)
	pendingHost.Disabled(feedback.pending)

	return b, status
}

func copyGlyph(status clipboard.Status) *ui.SVG {
	switch status {
	case clipboard.Succeeded:
		return icons.Check()
	case clipboard.Failed:
		return icons.TriangleAlert()
	default:
		return icons.Copy()
	}
}

func fenceCopyText(c *ui.Context, key string) string {
	loc := c.Locale()
	if loc == "" {
		loc = mygoi18n.Locale()
	}
	return fenceCopyCatalog.Format(loc, key, nil)
}

func buildFenceCopyButton(
	c *ui.Context,
	st *State,
	code func() string,
	open func() bool,
	tokens ui.Reader[*theme.Tokens],
	isDisabled func() bool,
	isInactiveNow func() bool,
	hostInactive ui.Reader[bool],
	captureToken func() any,
	reduced ui.Reader[bool],
) ui.Element {
	status := ui.NewSignal(clipboard.Idle).OwnedWrite()
	label := func() string { return fenceCopyText(c, "copyCode") }
	content := func() {
		ui.Icon(func() *ui.SVG { return copyGlyph(status.Get()) }).
			Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true)
		ui.Text(func() string {
			switch status.Get() {
			case clipboard.Succeeded:
				return fenceCopyText(c, "copied")
			case clipboard.Failed:
				return fenceCopyText(c, "copyFailed")
			default:
				return fenceCopyText(c, "copy")
			}
		}).Unselectable()
	}
	var btn ui.Element
	host := ui.Box().Style(s.Shrink(0)).DimDisabled(false)
	host.Disabled(func() bool {
		return open() || status.Get() == clipboard.Pending
	})
	bStyle := button.Style{
		Variant:          button.Quiet,
		Size:             button.Compact,
		ReduceMotionFunc: reduced.Get,
	}
	host.Children(func() {
		btn = button.Button(label, button.Options{Style: bStyle, Content: content}).
			Style(
				s.Height(s.Auto),
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Padding(3, 7),
				s.Gap(4),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.TextColor(tok.Text.Muted),
						s.FontSize(tok.Typography.Caption),
					)
				}),
			).
			KeepFocus()
	})

	feedback := copyFeedback{c: c, btn: btn, status: status, text: code, open: open, disabled: isDisabled, inactive: isInactiveNow}
	feedback.bind(st, code, hostInactive, captureToken)
	if reduced != nil {
		ui.Watch(reduced.Get, func(next, prev bool) {
			if next && !prev {
				feedback.retire()
			}
		})
	}
	return btn
}

// The source and fence controls share one write lifecycle. Changing the
// content or owner invalidates both a pending reply and its feedback timer.
type copyFeedback struct {
	c                        *ui.Context
	btn                      ui.Element
	status                   *ui.Signal[clipboard.Status]
	text                     func() string
	open, disabled, inactive func() bool
	attempt                  uint64
	unmounted, restoreFocus  bool
	cancelTimer              func()
}

func (f *copyFeedback) pending() bool { return f.status.Get() == clipboard.Pending }

func (f *copyFeedback) blocked() bool {
	return f.unmounted || f.status.Peek() == clipboard.Pending ||
		f.open != nil && ui.Untrack(f.open) || f.disabled != nil && f.disabled() || f.inactive != nil && f.inactive()
}

func (f *copyFeedback) cancel() {
	if f.cancelTimer != nil {
		f.cancelTimer()
		f.cancelTimer = nil
	}
}

func (f *copyFeedback) retire() {
	f.attempt++
	f.restoreFocus = false
	f.cancel()
	if f.status.Peek() != clipboard.Idle {
		f.status.Set(clipboard.Idle)
	}
}

func (f *copyFeedback) bind(st *State, source func() string, hostInactive ui.Reader[bool], captureToken func() any) {
	unregister := st.registerCopyRetire(f.retire)
	ui.OnCleanup(func() {
		f.unmounted = true
		unregister()
		f.attempt++
		f.cancel()
	})
	if source != nil {
		initialized := false
		ui.Watch(source, func(_, _ string) {
			if initialized {
				f.retire()
			}
			initialized = true
		})
	}
	if hostInactive != nil {
		ui.Watch(hostInactive.Get, func(inactive, _ bool) {
			if inactive {
				f.retire()
			}
		})
	}
	attachClickGuard(f.btn, f.blocked, captureToken, f.write)
	f.btn.Busy(f.pending)
	readers.WatchSnapshot(f.status.Get, func(next, prev clipboard.Status) {
		if prev == clipboard.Pending && next != clipboard.Pending && f.restoreFocus {
			f.restoreFocus = false
			if !f.blocked() && !ui.Untrack(f.btn.Focused) && !ui.Untrack(f.c.Root().FocusWithin) {
				f.btn.Focus()
			}
		}
	})
}

func (f *copyFeedback) write() {
	f.cancel()
	f.restoreFocus = ui.Untrack(f.btn.Focused)
	f.attempt++
	attempt := f.attempt
	value := ""
	if f.text != nil {
		value = ui.Untrack(f.text)
	}
	f.status.Set(clipboard.Pending)
	f.c.WriteClipboardThen(value, func(err error) {
		if f.unmounted || attempt != f.attempt {
			return
		}
		if f.inactive != nil && f.inactive() {
			f.retire()
			return
		}
		next := clipboard.Succeeded
		if err != nil {
			next = clipboard.Failed
		}
		f.status.Set(next)
		f.cancelTimer = f.c.After(2*time.Second, func() {
			if !f.unmounted && attempt == f.attempt {
				f.cancelTimer = nil
				f.status.Set(clipboard.Idle)
			}
		})
	})
}
