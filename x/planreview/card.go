package planreview

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CardOptions binds a card to the host's current immutable plan.
type CardOptions struct {
	// Plan reads the current immutable plan.
	Plan func() *Plan
	// OnOpen asks the host to reveal its panel.
	OnOpen func()
	// OnDecide must publish Submitting or a terminal plan before returning.
	OnDecide func(Decision)
}

type language bool

func (l language) t(en, zh string) string {
	if l {
		return zh
	}
	return en
}

func locale(c *ui.Context) language { return language(i18n.IsChineseLocale(i18n.ResolveLocaleIn(c))) }

func muted() s.Attr {
	return s.Of(theme.TextRoleStyle(theme.TextCaption), s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Text.Muted })))
}

func action(label string, v button.Variant, fn func()) ui.Element {
	b := button.Button(label, button.Options{Style: button.Style{Size: button.Small, Variant: v}})
	mount.BindGuardedClick(b, nil, fn)
	return b
}

func focus(el ui.Element) {
	if el.Valid() {
		el.Focus()
		el.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
}

// SetOverall replaces the overall feedback for a ready plan.
func (s *State) SetOverall(p *Plan, text string) {
	if s != nil && p != nil && p.Phase == Ready {
		s.bind(p).overall.Set(text)
	}
}

// Card renders a chat-sized summary and the available decisions.
func Card(st *State, o CardOptions) ui.Element {
	if st == nil {
		panic("planreview: nil state")
	}
	if o.Plan == nil {
		return ui.Element{}
	}
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		ui.DynamicOn(func() language { return locale(c) }, func(l language) {
			ui.DynamicOn(o.Plan, func(p *Plan) {
				if p == nil {
					return
				}
				r := st.bind(p)
				surface.InfoCard().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
						ui.Icon(icons.FileText()).Style(s.Width(16), s.Height(16))
						if p.Phase == Replaced {
							ui.Text(func() string { return strings.Trim(strings.Join([]string{p.Result, r.counts(l)}, " · "), " ·") }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						} else {
							ui.Text(p.Title).Style(theme.TextRoleStyle(theme.TextSubheading), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
						}
						if o.OnOpen != nil {
							r.openButton = action(l.t("Open plan", "打开计划"), button.Quiet, o.OnOpen).Key("plan-open")
							el := r.openButton
							ui.OnCleanup(func() {
								if r.openButton == el {
									r.openButton = ui.Element{}
								}
							})
						}
					})
					if p.Phase == Replaced {
						return
					}
					ui.Text(func() string {
						if p.Phase == Writing {
							for line := range strings.SplitSeq(p.Markdown, "\n") {
								if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
									return line
								}
							}
						}
						for _, b := range r.blocks {
							if text := strings.TrimSpace(b.text.Get()); text != "" && !strings.HasPrefix(text, "#") {
								return text
							}
						}
						return ""
					}).Style(s.MaxLines(3), s.Ellipsis("…"), s.Width(s.Fill))
					if p.Phase == Writing {
						ui.Text(l.t("Writing plan…", "正在写计划…")).Style(muted())
						return
					}
					ui.Show(func() bool { return r.counts(l) != "" }, func() { ui.Text(func() string { return r.counts(l) }).Style(muted()) })
					r.feedback(l, p, o.OnOpen)
					switch p.Phase {
					case Submitting:
						ui.Text(l.t("Submitting…", "正在提交…")).Style(muted())
					case Decided:
						ui.Text(p.Result).Style(theme.TextRoleStyle(theme.TextSubheading))
					case Ready:
						if p.Error != "" {
							ui.Text(p.Error).Style(theme.TextRoleStyle(theme.TextLabel))
						}
						if o.OnDecide != nil {
							r.decisions(o, p, l)
						}
					}
				})
			})
		})
	})
	return root
}

func (r *review) counts(l language) string {
	edits := 0
	for _, b := range r.blocks {
		if b.text.Get() != b.original {
			edits++
		}
	}
	var parts []string
	if edits > 0 {
		if edits == 1 && !l {
			parts = append(parts, "1 edit")
		} else {
			parts = append(parts, fmt.Sprintf(l.t("%d edits", "改了 %d 处"), edits))
		}
	}
	if n := len(r.notes.Get()); n > 0 {
		if n == 1 && !l {
			parts = append(parts, "1 comment")
		} else {
			parts = append(parts, fmt.Sprintf(l.t("%d comments", "%d 条意见"), n))
		}
	}
	return strings.Join(parts, " · ")
}

func (r *review) feedback(l language, p *Plan, open func()) {
	ui.For(r.notes.Get, func(n *note) int { return n.id }, func(n *note) {
		n.view = ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Focusable()
		view := n.view
		ui.OnCleanup(func() {
			if n.view == view {
				n.view = ui.Element{}
			}
		})
		n.view.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Children(func() {
				label := func() string { return fmt.Sprintf("#%d", slices.Index(r.notes.Get(), n)+1) }
				button.Button(label, button.Options{Style: button.Style{Size: button.Compact}}).OnClick(func() {
					r.target.Set(n)
					if open != nil {
						open()
					}
					if n.marker.Valid() {
						focusMarker(n.marker)
						r.target.Set(nil)
					}
				})
				ui.Text(n.item.Quote).Style(muted(), s.MaxLines(2), s.MinWidth(0), s.Grow(1)).TooltipTruncated()
				if p.Phase == Ready {
					action(l.t("Delete", "删除"), button.Quiet, func() {
						notes := slices.Clone(r.notes.Peek())
						if i := slices.Index(notes, n); i >= 0 {
							r.notes.Set(slices.Delete(notes, i, i+1))
						}
					})
				}
			})
			ui.Show(func() bool { return n.changed() }, func() { ui.Text(l.t("Source changed", "原文已修改")).Style(muted()) })
			if p.Phase != Ready {
				ui.Text(n.current().Comment)
				return
			}
			text := ui.NewSignal(n.current().Comment)
			textarea.TextArea(text, textarea.Options{Label: prop.Str(l.t("Comment", "意见")), MinLines: 1, MaxLines: 4, Size: theme.ControlSmall}).OnChange(func() { n.state.Update(n.item.ID, text.Peek()) })
		})
	})
	if p.Phase == Ready {
		msg := l.t("Overall feedback", "整体意见")
		textarea.TextArea(r.overall, textarea.Options{Label: prop.Str(msg), Placeholder: prop.Str(msg), MinLines: 1, MaxLines: 4, Size: theme.ControlSmall}).Key("plan-overall")
	} else if r.overall.Peek() != "" {
		ui.Text(r.overall.Get)
	}
}

func (r *review) decisions(o CardOptions, p *Plan, l language) {
	has := func() bool { return len(r.notes.Get()) > 0 || strings.TrimSpace(r.overall.Get()) != "" }
	ui.Show(has, func() {
		ui.Text(l.t("Your feedback will be included when you run the plan.", "开始执行时会一起带上意见。")).Style(muted())
	})
	blocked := func() bool { return r.active.Get() != nil || p.ID == "" || p.Version == "" }
	ui.Show(func() bool { return r.active.Get() != nil }, func() {
		ui.Text(l.t("Finish or cancel the open edit first.", "请先完成或取消面板里的编辑。")).Style(muted())
	})
	ui.DynamicOn(has, func(feedback bool) {
		row := button.ActionGroup().Disabled(blocked)
		row.Children(func() {
			send := func(a Action) {
				if row.Valid() && o.Plan() == p && !blocked() {
					o.OnDecide(r.snapshot(a))
				}
			}
			if p.AllowReject {
				action(l.t("Reject", "拒绝"), button.Quiet, func() { send(Reject) })
			}
			ui.Spacer()
			run, rev := button.Primary, button.Neutral
			if feedback {
				run, rev = rev, run
			}
			action(l.t("Ask AI to revise", "让 AI 再改一版"), rev, func() { send(Revise) }).Key("plan-revise")
			ui.Row().Style(s.Gap(theme.SpaceMicro)).Children(func() {
				action(l.t("Run plan", "开始执行"), run, func() { send(Execute) }).Key("plan-run")
				var entries []menu.Entry
				for _, ch := range p.Choices {
					label := ch.Label
					if ch.Action == NewSession && label == "" {
						label = l.t("Run plan in a new session", "在新会话中执行计划")
					}
					if ch.Action != "" && label != "" {
						entries = append(entries, menu.Entry{ID: string(ch.Action), Label: label, Description: ch.Description})
					}
				}
				if len(entries) > 0 {
					menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{ID: "execution", Items: entries}}, menu.Options{Placement: menu.BelowEnd, Label: prop.Str(l.t("Run options", "执行方式")), Trigger: button.Options{Icon: icons.ChevronDown, Style: button.Style{Size: button.Small, IconOnly: true, Variant: run}}, OnAction: func(id string) { send(Action(id)) }})
				}
			})
		})
	})
}
