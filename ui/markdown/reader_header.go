package markdown

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (m *readerBodyMount) hasTitle() bool { return prop.ReadText(m.d.o.Title) != "" }

func (m *readerBodyMount) showFind() bool {
	return m.d.o.Find && !m.readStreaming() && !m.readPaused()
}

func (m *readerBodyMount) buildHeaderSlot() {
	o := &m.d.o
	if o.Controls || o.CopySource || o.Actions != nil {
		m.buildHeader()
	} else if o.Find || o.Title != nil {
		ui.Show(func() bool { return m.hasTitle() || m.showFind() }, func() { m.buildHeader() })
	}
}

func (m *readerBodyMount) buildHeader() {
	c, st, o := m.d.c, m.d.st, &m.d.o
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(32),
		s.Padding(0, 0, 16, 0),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		if o.Title != nil {
			ui.Show(func() bool { return m.hasTitle() }, func() {
				ui.Icon(icons.FileText()).AccessHidden(true).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						return s.TextColor(tok.Text.Muted)
					}),
				)
				ui.Text(o.Title).Tooltip(o.Title).Style(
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

		if o.Actions != nil {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(o.Actions)
		}

		if o.Find {
			ui.Show(func() bool { return m.showFind() }, func() {
				open := st.findOpenSignal().Get
				findBtn := codechrome.QuietTool(
					i18n.Live(c, "markdownFind"),
					icons.Search(),
				).Checked(open).Expanded(open)
				handoff := mount.HandoffOnRemoval{PreventScroll: true, Candidates: func() []ui.Element {
					if m.find.canFocus() && ui.Untrack(m.readStreaming) {
						if v := st.viewSignal().Peek(); v != nil {
							return []ui.Element{readerFocusTarget(v.Element)}
						}
					}
					return nil
				}}
				handoff.Watch(findBtn)
				codechrome.StyleActiveToolWhen(findBtn, open, 0.1)
				bindGuardedClick(findBtn, m.guards.isInactiveNow, m.guards.actionStamp, func() { m.find.toggle() })
			})
		}

		if o.Controls {
			wrap := st.wrapSignal()
			wrapBtn := codechrome.QuietTool(
				i18n.Live(c, "markdownWrapCode"),
				icons.WrapText(),
			).Checked(wrap.Get)
			codechrome.StyleActiveToolWhen(wrapBtn, wrap.Get, 0.1)
			bindGuardedClick(wrapBtn, m.guards.isInactiveNow, m.guards.actionStamp, func() {
				if !m.gate.alive {
					return
				}
				st.SetWrapCode(!wrap.Peek())
			})
		}

		if o.CopySource {
			var watchSource func() string
			if m.d.sourceDyn {
				watchSource = m.readCurrentSource
			}
			buildSourceCopyTool(
				c,
				st,
				watchSource,
				func() string { return ui.Untrack(m.readCurrentSource) },
				m.guards.isDisabledNow,
				m.guards.isInactiveNow,
				m.hostInactive,
				m.guards.sourceStamp,
			)
		}
	})
}
