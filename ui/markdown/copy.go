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
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func fenceCopyText(c *ui.Context, key string) string {
	loc := c.Locale()
	if loc == "" {
		loc = mygoi18n.Locale()
	}
	return fenceCopyCatalog.Format(loc, key, nil)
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

// disabledMonitor observes an element's effective disabled state without
// touching the element's own Disabled, Draw, or ObserveInput slots.
type disabledMonitor struct {
	host     ui.Element
	sentinel ui.Element
	size     ui.Reader[ui.Size]
	eff      ui.Reader[bool]
}

func watchDisabled(host ui.Element) *disabledMonitor {
	indicator, _ := paintutil.PassiveCanvas(host, paintutil.WatchDisabledStyle)
	var sizeReader ui.Reader[ui.Size]
	if indicator.Valid() {
		sizeReader = indicator.Size()
	}
	return &disabledMonitor{
		host:     host,
		sentinel: paintutil.DisabledProbe(host),
		size:     sizeReader,
		eff:      paintutil.EffectiveDisabled(host),
	}
}

func (d *disabledMonitor) get() bool {
	if d == nil {
		return false
	}
	if d.eff != nil {
		_ = d.eff.Get()
	}
	if d.size != nil && d.size.Get().Width > 0 {
		return true
	}
	return d.peek()
}

func (d *disabledMonitor) peek() bool {
	if d == nil || !d.host.Valid() || !d.sentinel.Valid() {
		return false
	}
	return paintutil.DisabledNow(d.host, d.sentinel)
}

func (d *disabledMonitor) sync() bool {
	if d == nil {
		return false
	}
	ui.Flush()
	return d.peek()
}

// bindGuardedClick checks availability on both sides of a gesture and ties
// pointer/Space release to the generation or content stamp captured at press.
func bindGuardedClick(b ui.Element, isDisabled func() bool, snapStamp func() uint64, action func()) {
	if !b.Valid() || action == nil {
		return
	}
	sentinel := paintutil.DisabledProbe(b)
	blocked := mount.GuardTargetRelease(b, nil, func() func() bool {
		if (isDisabled != nil && isDisabled()) || paintutil.DisabledNow(b, sentinel) {
			return readers.False
		}
		if snapStamp == nil {
			return func() bool {
				ui.Flush()
				return !paintutil.DisabledNow(b, sentinel) && (isDisabled == nil || !isDisabled())
			}
		}
		stamp := snapStamp()
		return func() bool {
			ui.Flush()
			return stamp == snapStamp() && !paintutil.DisabledNow(b, sentinel) && (isDisabled == nil || !isDisabled())
		}
	})
	b.OnClick(func() {
		if !blocked() && !paintutil.DisabledNow(b, sentinel) && (isDisabled == nil || !isDisabled()) {
			action()
		}
	})
}

func bindCopyRetireKey(st *State, source func() string, hostInactive, reduced ui.Reader[bool]) (ui.Reader[uint64], func()) {
	retireKey := ui.NewSignal(uint64(0)).OwnedWrite()
	bump := func() { retireKey.Set(retireKey.Peek() + 1) }

	if st != nil {
		retSig := st.copyRetireSignal()
		initRet := false
		ui.Watch(retSig.Get, func(_, _ uint64) {
			if initRet {
				bump()
			}
			initRet = true
		})
	}
	if source != nil {
		initSrc := false
		ui.Watch(source, func(_, _ string) {
			if initSrc {
				bump()
			}
			initSrc = true
		})
	}
	if hostInactive != nil {
		ui.Watch(hostInactive.Get, func(inactive, _ bool) {
			if inactive {
				bump()
			}
		})
	}
	if reduced != nil {
		ui.Watch(reduced.Get, func(next, prev bool) {
			if next && !prev {
				bump()
			}
		})
	}
	return retireKey, bump
}

func buildSourceCopyTool(
	c *ui.Context,
	st *State,
	watchSource func() string,
	readText func() string,
	isDisabled func() bool,
	isInactiveNow func() bool,
	hostInactive ui.Reader[bool],
	snapStamp func() uint64,
) (ui.Element, ui.Reader[clipboard.Status]) {
	retireKey, retireCopy := bindCopyRetireKey(st, watchSource, hostInactive, nil)
	statusSig := ui.NewSignal(clipboard.Idle).OwnedWrite()

	label := func() string {
		key := "markdownCopySource"
		switch statusSig.Get() {
		case clipboard.Succeeded:
			key = "markdownCopiedSource"
		case clipboard.Failed:
			key = "copyFailed"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	}
	b := button.Button(label, button.Options{
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
		Icon: func() *ui.SVG { return copyGlyph(statusSig.Get()) },
	}).KeepFocus()

	sentinel := paintutil.DisabledProbe(b)
	blocked := mount.GuardTargetRelease(b, nil, func() func() bool {
		if (isDisabled != nil && isDisabled()) || (isInactiveNow != nil && isInactiveNow()) || paintutil.DisabledNow(b, sentinel) {
			return readers.False
		}
		if snapStamp == nil {
			return nil
		}
		stamp := snapStamp()
		return func() bool {
			ui.Flush()
			return stamp == snapStamp() && !paintutil.DisabledNow(b, sentinel)
		}
	})

	status := clipboard.Bind(b, func() string {
		if readText == nil {
			return ""
		}
		return ui.Untrack(readText)
	}, clipboard.Options[uint64]{
		Source:   retireKey,
		Duration: 2 * time.Second,
		Allow: func() bool {
			return !blocked() &&
				!paintutil.DisabledNow(b, sentinel) &&
				(isDisabled == nil || !isDisabled()) &&
				(isInactiveNow == nil || !isInactiveNow())
		},
	})
	ui.Watch(status.Get, func(next, _ clipboard.Status) {
		if next != clipboard.Idle &&
			((isInactiveNow != nil && isInactiveNow()) ||
				(isDisabled != nil && isDisabled()) ||
				paintutil.DisabledNow(b, sentinel)) {
			retireCopy()
			if statusSig.Peek() != clipboard.Idle {
				statusSig.Set(clipboard.Idle)
			}
			return
		}
		if statusSig.Peek() != next {
			statusSig.Set(next)
		}
	})
	return b, status
}

func buildFenceCopyButton(
	c *ui.Context,
	st *State,
	code func() string,
	open func() bool,
	isDisabled func() bool,
	isInactiveNow func() bool,
	hostInactive ui.Reader[bool],
	snapStamp func() uint64,
	reduced ui.Reader[bool],
) ui.Element {
	retireKey, retireCopy := bindCopyRetireKey(st, code, hostInactive, reduced)
	statusSig := ui.NewSignal(clipboard.Idle).OwnedWrite()

	label := func() string { return fenceCopyText(c, "copyCode") }
	content := func() {
		ui.Icon(func() *ui.SVG { return copyGlyph(statusSig.Get()) }).
			Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true)
		ui.Text(func() string {
			switch statusSig.Get() {
			case clipboard.Succeeded:
				return fenceCopyText(c, "copied")
			case clipboard.Failed:
				return fenceCopyText(c, "copyFailed")
			default:
				return fenceCopyText(c, "copy")
			}
		}).Unselectable()
	}

	btn := button.Button(label, button.Options{
		Style:   button.Style{Variant: button.Quiet, Size: button.Compact},
		Content: content,
	}).Style(
		s.Height(s.Auto),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(3, 7),
		s.Gap(4),
		theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Of(
				s.Radius(tok.Radius.Control),
				s.TextColor(tok.Text.Muted),
				s.FontSize(tok.Typography.Caption),
			)
		}),
	).KeepFocus()

	sentinel := paintutil.DisabledProbe(btn)
	blocked := mount.GuardTargetRelease(btn, nil, func() func() bool {
		if (open != nil && ui.Untrack(open)) ||
			(isDisabled != nil && isDisabled()) ||
			(isInactiveNow != nil && isInactiveNow()) ||
			paintutil.DisabledNow(btn, sentinel) {
			return readers.False
		}
		if snapStamp == nil {
			return nil
		}
		stamp := snapStamp()
		return func() bool {
			ui.Flush()
			return stamp == snapStamp() && !paintutil.DisabledNow(btn, sentinel)
		}
	})

	var disReader ui.Reader[bool]
	if open != nil {
		disReader = readers.FlagOf(open)
	}
	status := clipboard.Bind(btn, func() string {
		if code == nil {
			return ""
		}
		return ui.Untrack(code)
	}, clipboard.Options[uint64]{
		Source:   retireKey,
		Duration: 2 * time.Second,
		Disabled: disReader,
		Allow: func() bool {
			return !blocked() &&
				!paintutil.DisabledNow(btn, sentinel) &&
				(open == nil || !ui.Untrack(open)) &&
				(isDisabled == nil || !isDisabled()) &&
				(isInactiveNow == nil || !isInactiveNow())
		},
	})
	ui.Watch(status.Get, func(next, _ clipboard.Status) {
		if next != clipboard.Idle &&
			((isInactiveNow != nil && isInactiveNow()) ||
				(isDisabled != nil && isDisabled()) ||
				paintutil.DisabledNow(btn, sentinel)) {
			retireCopy()
			if statusSig.Peek() != clipboard.Idle {
				statusSig.Set(clipboard.Idle)
			}
			return
		}
		if statusSig.Peek() != next {
			statusSig.Set(next)
		}
	})
	return btn
}
