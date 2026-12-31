package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func threadPanelSafeKey(prefix, raw string) string {
	return keyutil.SafeKey(prefix, raw)
}

func threadPanelHashKey(prefix string, parts ...string) string {
	return keyutil.HashKey(prefix, parts...)
}

func panelGroupTransition(reduced bool) s.Attr {
	if reduced {
		return s.Of()
	}
	pose := s.Of(s.Collapse(true), s.Opacity(0))
	return s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: theme.DurationNormal, Ease: overlay.EnterEase}}), s.Enter(pose), s.Exit(pose))
}

func saturatingAddUint64(a, b uint64) uint64 {
	return threadcore.SaturatingAddUint64(a, b)
}

func isFinitePositive(v float32) bool {
	return threadcore.IsFinitePositive(v)
}

const (
	// WideSplitThreshold is the container width in DIPs at which inspector
	// panels switch from narrow single-column drill-down to side-by-side
	// master-detail layout.
	WideSplitThreshold float32 = panelchrome.WideSplitThreshold
)

func seamColor(tok theme.Tokens) s.Color {
	return seamdivider.SeamColor(tok)
}

func seamBorderColor(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return panelchrome.SeamBorderColor(tokens)
}

func panelTextFor(locale, key string, args map[string]any) string {
	return i18n.TextFor(locale, key, args)
}

func panelTextIn(c *ui.Context, key string, args map[string]any) string {
	return panelchrome.TextIn(c, key, args)
}

func panelTextLive(key string, args map[string]any) prop.Text {
	return panelchrome.TextLive(key, args)
}

func scheduleDrillFocus(c *ui.Context, ready func() bool, focus func()) {
	alive := true
	ui.OnCleanup(func() { alive = false })
	c.Post(func() {
		if !alive {
			return
		}
		// Yield one Post turn so host FocusWithin watchers can claim focus first.
		c.Post(func() {
			if alive && ready() && !c.WindowHidden().Peek() && !c.FocusInOverlay() && !c.Root().FocusWithin() {
				focus()
			}
		})
	})
}

// In a split view selection already shows the preview. An independent
// title button would keep activating the old row after arrow navigation.
func detailList[V ui.ListValue[list.Item]](state *list.State, items V, opts list.Options, wide bool, activate func(string)) ui.Element {
	if wide {
		return list.List(state, items, opts)
	}
	var ignoreRepeat func() bool
	opts.OnActivate = func(id string) {
		if ignoreRepeat == nil || !ignoreRepeat() {
			activate(id)
		}
	}
	el := list.List(state, items, opts)
	ignoreRepeat = trackInheritedEnterRepeat(el)
	return el
}

// trackInheritedEnterRepeat reports whether the current list activation came
// from a held Enter repeat that started before listEl gained focus.
func trackInheritedEnterRepeat(listEl ui.Element) func() bool {
	ignore := true
	repeated := false
	readers.WatchBool(listEl.FocusWithin, func(in, _ bool) {
		ignore = in
		repeated = false
	})
	mount.ObserveInput(listEl, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEnter {
				repeated = ignore && ev.Repeat
				if !ev.Repeat {
					ignore = false
				}
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeyEnter {
				ignore = false
				repeated = false
			}
		case ui.InputPointerDown:
			repeated = false
		}
	})
	return func() bool { return repeated }
}

func renderDrillBackBar(title prop.Text, takeFocus bool, onBack func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	backLabel := i18n.Live(c, "threadPanelBack")
	var btn ui.Element
	bar := ui.Row()
	bar.Style(
		s.Width(s.Fill),
		s.Height(panelchrome.SubHeaderHeight),
		s.NoShrink(true),
		s.Padding(0, theme.SpaceTight),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		btn = button.Button(backLabel, button.Options{
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
			Icon: func() *ui.SVG {
				if mount.Direction(c, bar) == ui.RightToLeft {
					return icons.ArrowRight()
				}
				return icons.ArrowLeft()
			},
		}).Key("drill-back").Tooltip(backLabel)
		mount.IgnoreInheritedRepeat(btn)
		bindPanelClick(btn, onBack)
		if takeFocus {
			scheduleDrillFocus(c, btn.Valid, func() { btn.Focus(ui.FocusOptions{PreventScroll: true}) })
		}
		ui.Text(propTextOr(title, "")).Style(
			paintutil.PrimaryBody(tokens),
			s.FontWeight(600),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.MinWidth(48),
			s.Grow(1),
		)
	})
	return btn
}

func applyLeadingPaneDivider(tokens ui.Reader[*theme.Tokens], el ui.Element) ui.Element {
	c := ui.Current()
	return el.Style(
		seamBorderColor(tokens),
		s.Dynamic(func() s.Attr {
			if mount.Direction(c, el) == ui.RightToLeft {
				return s.BorderWidth(0, 0, 0, theme.BorderWidthBase)
			}
			return s.BorderWidth(0, theme.BorderWidthBase, 0, 0)
		}),
	)
}

func renderEmptyPanelState(icon *ui.SVG, title, detail prop.Text) {
	panelchrome.RenderEmptyState(icon, title, detail)
}
