package planreview

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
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
			ui.DynamicOnFunc(o.Plan, func(p *Plan) {
				if p == nil {
					return
				}
				r := st.bind(p)
				r.card(p, l, o)
			}, samePlanView)
		})
	})
	return root
}

func (r *review) card(p *Plan, l language, o CardOptions) {
	expanded := p.Phase != Replaced && p.Phase != Decided
	if r.expanded == nil || !r.manual && r.expanded.Peek() != expanded {
		r.expanded = ui.NewSignal(expanded)
	}
	ui.Watch(r.expanded.Get, func(v, _ bool) {
		if v != expanded {
			r.manual = true
		}
	})

	status := l.t("Your decision", "待你决定")
	failed := p.Phase == Ready && p.Error != ""
	switch p.Phase {
	case Writing:
		status = l.t("Writing", "正在写")
	case Submitting:
		status = l.t("Submitting", "提交中")
	case Ready:
		if failed {
			status = l.t("Submission failed", "提交失败")
		}
	case Decided, Replaced:
		status = p.Result
		if status == "" {
			switch {
			case p.Phase == Replaced:
				status = l.t("Revision requested", "已要求修改")
			case r.pending == Reject:
				status = l.t("Rejected", "已拒绝")
			default:
				status = l.t("Execution started", "已开始执行")
			}
		}
	}
	card := toolcall.Options{
		Name: prop.Str(l.t("Plan", "计划")), Summary: prop.Str(p.Title),
		Icon: icons.FileText(), IconTone: toolcall.IconThink, Style: toolcall.Outlined,
		Status: prop.Str(status), Busy: prop.Flag(p.Phase == Writing || p.Phase == Submitting),
		Failed: prop.Flag(failed), Succeeded: prop.Flag(p.Phase == Decided && r.pending != Reject),
		Detail: func() { r.detail(p, l, o) },
	}
	if p.Phase == Replaced {
		card.HeaderMetadata = func() { ui.Text(func() string { return r.counts(l) }).Style(muted()) }
	}
	if o.OnOpen != nil {
		card.OnOpenSummary = o.OnOpen
		card.OpenSummaryLabel = prop.Str(l.t("Open plan", "打开计划") + " · " + p.Title)
		open := &toolcall.Action{Icon: icons.PanelRightOpen(), Label: l.t("Open plan in panel", "在面板中打开计划"), OnClick: o.OnOpen}
		card.TrailingAction = func() *toolcall.Action { return open }
	}
	if p.Phase == Submitting || p.Phase == Ready && o.OnDecide != nil {
		card.Actions = func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
				r.decisions(o, p, l)
			})
		}
	}
	toolcall.ToolCall(r.expanded, card)
}

func (r *review) detail(p *Plan, l language, o CardOptions) {
	open := o.OnOpen
	ui.Text(func() string {
		if p.Phase == Writing {
			live := o.Plan()
			if live == nil {
				return ""
			}
			for line := range strings.SplitSeq(live.Markdown, "\n") {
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
	if open != nil {
		el := action(l.t("Open plan", "打开计划"), button.Quiet, open).Key("plan-open").Style(s.AlignSelf(s.Start))
		r.openButton = el
		ui.OnCleanup(func() {
			if r.openButton == el {
				r.openButton = ui.Element{}
			}
		})
	}
	if p.Phase == Writing {
		return
	}
	ui.Show(func() bool { return r.counts(l) != "" }, func() { ui.Text(func() string { return r.counts(l) }).Style(muted()) })
	r.feedback(l, p, open)
	if p.Phase == Ready && p.Error != "" {
		failureMessage(p.Error)
	}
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
	ui.Show(func() bool { return len(r.notes.Get()) > 0 }, func() {
		ui.ScrollView().Style(s.MaxHeight(176), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceInline)).Children(func() {
				ui.For(r.notes.Get, func(n *note) int { return n.id }, func(n *note) {
					n.view = ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).Focusable()
					view := n.view
					bindFeedbackFlash(n, view)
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
								label := l.t("Delete comment", "删除意见")
								remove := button.IconButton(label, icons.Trash(), button.Style{Variant: button.Quiet, Size: button.Compact}).Tooltip(label)
								mount.BindGuardedClick(remove, nil, func() {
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
						editComment(n, l)
					})
				})
			})
		})
	})
	if p.Phase == Ready || p.Phase == Submitting {
		msg := l.t("Overall feedback", "整体意见")
		textarea.TextArea(r.overall, textarea.Options{
			ReadOnly: prop.Flag(p.Phase == Submitting), Label: prop.Str(msg), Placeholder: prop.Str(msg),
			MinLines: 1, MaxLines: 4, Size: theme.ControlSmall,
		}).Key("plan-overall")
	} else if r.overall.Peek() != "" {
		ui.Text(r.overall.Get)
	}
}

func failureMessage(text string) {
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceInline), s.Align(s.Center))
	row.Style(s.TextColor(theme.Color(func(t *theme.Tokens) s.Color { return t.Status.Danger.Text })))
	row.Children(func() {
		ui.Icon(icons.CircleAlert()).Style(s.Size(16), s.NoShrink(true))
		ui.Text(text).Style(s.MinWidth(0), s.Grow(1), theme.TextRoleStyle(theme.TextBody))
	})
}

func editComment(n *note, l language) {
	c := ui.Current()
	edit := ui.NewSignal(false)
	value := ui.NewSignal(n.current().Comment)
	var read ui.Element
	label := l.t("Edit comment", "修改意见")
	ui.DynamicOn(edit.Get, func(on bool) {
		if !on {
			read = button.Button(func() string {
				if text := strings.TrimSpace(value.Get()); text != "" {
					return label + " · " + text
				}
				return label
			}, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}, Content: func() {
				ui.Text(func() string {
					if strings.TrimSpace(value.Get()) == "" {
						return label
					}
					return value.Get()
				}).Style(s.Width(s.Fill), theme.TextRoleStyle(theme.TextBody), s.LineHeight(1.5))
			}}).Style(s.Width(s.Fill), s.Height(s.Auto), s.MinHeight(0), s.Padding(theme.SpaceMicro, 0), s.Justify(s.Start)).OnClick(func() { edit.Set(true) })
			return
		}
		close := func() { edit.Set(false); overlay.AfterLayout(c, func() { focus(read) }) }
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceMicro)).OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				close()
				return true
			}
			return false
		}).Children(func() {
			input := textarea.TextArea(value, textarea.Options{Label: prop.Str(label), MinLines: 1, MaxLines: 4, Size: theme.ControlSmall}).OnChange(func() { n.state.Update(n.item.ID, value.Peek()) })
			overlay.AfterLayout(c, func() { focus(input.Element) })
			button.ActionGroup().Children(func() { smallAction(prop.Str(l.t("Done", "完成")), close) })
		})
	})
}

func (r *review) decisions(o CardOptions, p *Plan, l language) {
	has := func() bool { return len(r.notes.Get()) > 0 || strings.TrimSpace(r.overall.Get()) != "" }
	ui.Show(has, func() {
		ui.Text(l.t("Your feedback will be included when you run the plan.", "开始执行时会一起带上意见。")).Style(muted())
	})
	ui.DynamicOn(has, func(feedback bool) {
		busy := p.Phase == Submitting
		blocked := p.Phase != Ready || p.ID == "" || p.Version == "" || o.OnDecide == nil
		row := button.ActionGroup().Disabled(blocked)
		send := func(a Action) {
			if blocked || !row.Valid() || o.Plan() != p || !r.complete() {
				return
			}
			r.pending = a
			o.OnDecide(r.snapshot(a))
		}
		face := func(variant button.Variant, a Action) button.Options {
			selected := r.pending == a || a == Execute && r.pending != Revise && r.pending != Reject
			return button.Options{Style: button.Style{Size: button.Small, Variant: variant, Busy: prop.Flag(busy && selected)}, Progress: true}
		}
		bind := func(el ui.Element, a Action) { mount.BindGuardedClick(el, nil, func() { send(a) }) }
		row.Children(func() {
			if p.AllowReject {
				bind(button.Button(l.t("Reject", "拒绝"), face(button.Quiet, Reject)), Reject)
			}
			ui.Spacer()
			run, rev := button.Primary, button.Neutral
			if feedback {
				run, rev = rev, run
			}
			bind(button.Button(l.t("Ask AI to revise", "让 AI 再改一版"), face(rev, Revise)).Key("plan-revise"), Revise)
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
			label := l.t("Run plan", "开始执行")
			if len(entries) == 0 {
				bind(button.Button(label, face(run, Execute)).Key("plan-run"), Execute)
				return
			}
			options := prop.Str(l.t("Run options", "执行方式"))
			main, parts := button.SplitButton(ui.NewSignal(false), label, button.SplitOptions{Button: face(run, Execute), MenuLabel: options})
			bind(main.Key("plan-run"), Execute)
			menu.BuildPopup(parts, []menu.MenuGroup{{ID: "execution", Items: entries}}, menu.Options{Placement: menu.BelowEnd, Label: options, OnAction: func(id string) { send(Action(id)) }}, true)
		})
	})
}

func bindFeedbackFlash(n *note, view ui.Element) {
	c := ui.Current()
	active := ui.NewSignal(false)
	var cancel func()
	view.Style(theme.Style(func(t *theme.Tokens) s.Attr {
		if active.Get() {
			return s.Of(s.Background(t.InlineWash(t.Accent.Blue)), s.Radius(t.Radius.Control))
		}
		return s.Background(s.Transparent)
	}))
	n.locate = func() {
		focus(view)
		if cancel != nil {
			cancel()
		}
		active.Set(true)
		cancel = c.After(paintutil.RevealSweepDuration, func() { active.Set(false) })
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
		if n.view == view {
			n.view = ui.Element{}
			n.locate = nil
		}
	})
}
