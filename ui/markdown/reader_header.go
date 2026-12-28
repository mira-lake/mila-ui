package markdown

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type readerHeaderDeps struct {
	c              *ui.Context
	st             *State
	hasTitle       func() bool
	find           bool
	showFind       func() bool
	controls       bool
	copySource     bool
	hasActions     bool
	readSource     func() string
	sourceDyn      bool
	wrapSig        *ui.Signal[bool]
	findOpenSig    *ui.Signal[bool]
	isDisabledNow  func() bool
	isInactiveNow  func() bool
	hostInactive   ui.Reader[bool]
	isCurrentOwner func() bool
	sourceStamp    func() uint64
	actionStamp    func() uint64
	title          prop.Text
	actions        func()
	onToggleFind   func()
}

func buildMarkdownHeader(d readerHeaderDeps) {
	c := d.c
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(32),
		s.Padding(0, 0, 16, 0),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		if d.title != nil {
			ui.Show(d.hasTitle, func() {
				ui.Icon(icons.FileText()).AccessHidden(true).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.TextColor(tok.Text.Muted)
					}),
				)
				ui.Text(d.title).Tooltip(d.title).Style(
					s.Grow(1),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(500),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			}, func() { ui.Spacer() })
		} else {
			ui.Spacer()
		}

		if d.hasActions && d.actions != nil {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(d.actions)
		}

		if d.find {
			ui.Show(d.showFind, func() {
				findBtn := codechrome.QuietTool(
					i18n.Live(c, "markdownFind"),
					icons.Search(),
				).Disabled(d.hostInactive.Get).Checked(d.findOpenSig.Get).Expanded(d.findOpenSig.Get)
				codechrome.StyleActiveToolWhen(findBtn, d.findOpenSig.Get, 0.1)
				bindGuardedClick(findBtn, d.isInactiveNow, d.actionStamp, d.onToggleFind)
			})
		}

		if d.controls {
			wrapBtn := codechrome.QuietTool(
				i18n.Live(c, "markdownWrapCode"),
				icons.WrapText(),
			).Checked(d.wrapSig.Get)
			codechrome.StyleActiveToolWhen(wrapBtn, d.wrapSig.Get, 0.1)
			bindGuardedClick(wrapBtn, d.isInactiveNow, d.actionStamp, func() {
				if d.isCurrentOwner != nil && !d.isCurrentOwner() {
					return
				}
				d.st.SetWrapCode(!d.wrapSig.Peek())
			})
		}

		if d.copySource {
			var watchSource func() string
			if d.sourceDyn {
				watchSource = d.readSource
			}
			buildSourceCopyTool(
				c,
				d.st,
				watchSource,
				func() string { return ui.Untrack(d.readSource) },
				d.isDisabledNow,
				d.isInactiveNow,
				d.hostInactive,
				d.sourceStamp,
			)
		}
	})
}
