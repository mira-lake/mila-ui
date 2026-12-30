package planreview

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	md "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelOptions describes a bounded review pane. Links are inert without OnLink.
type PanelOptions struct {
	// Plan reads the current immutable plan.
	Plan func() *Plan
	// OnClose asks the host to hide its panel.
	OnClose func()
	// OnLink receives activated destinations.
	OnLink func(string)
}

// Panel displays a scrollable plan. Tab to a block and press Enter to edit
// or Ctrl+K to comment on it. Escape cancels the editor before closing.
func Panel(st *State, o PanelOptions) ui.Element {
	if st == nil {
		panic("planreview: nil state")
	}
	if o.Plan == nil {
		return ui.Element{}
	}
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
	closePanel := func() {
		if o.OnClose != nil {
			r := st.current
			o.OnClose()
			if r != nil {
				focus(r.openButton)
			}
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || o.OnClose == nil {
			return false
		}
		closePanel()
		return true
	})
	root.Children(func() {
		ui.DynamicOn(func() language { return locale(c) }, func(l language) {
			ui.DynamicOnFunc(o.Plan, func(p *Plan) {
				if p == nil {
					return
				}
				r := st.bind(p)
				var close func()
				if o.OnClose != nil {
					close = closePanel
				}
				surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str(p.Title), Status: prop.Str(p.Version), Narrow: true, OnClose: close})
				scroll := ui.ScrollView().TrackScroll(r.scroll).Key("plan-scroll").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
				scroll.Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceControl), s.Padding(theme.SpaceControl)).Children(func() {
						if p.Phase == Writing {
							opt := markdown.ReadingMarkdown()
							opt.WrapCode = true
							opt.OnLink = func(string) bool { return true }
							md.View(func() string {
								if live := o.Plan(); live != nil {
									return live.Markdown
								}
								return ""
							}, &opt).Style(s.Width(s.Fill), s.MinWidth(0))
							return
						}
						if p.Phase == Ready {
							ui.Text(l.t("Select text to edit or comment", "选中文字即可修改或写意见")).Style(muted())
						}
						for _, b := range r.blocks {
							r.renderBlock(c, p, b, o, l)
						}
					})
				})
			}, func(a, b *Plan) bool {
				return a == b || a != nil && b != nil && a.Phase == Writing && b.Phase == Writing && a.ID == b.ID && a.Version == b.Version && a.Title == b.Title
			})
		})
	})
	return root
}

func (r *review) renderBlock(c *ui.Context, p *Plan, b *block, o PanelOptions, l language) {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Key(fmt.Sprintf("plan-block-%d", b.start))
	canEdit := func() bool { return p.Phase == Ready && o.Plan() == p && r.active.Peek() == nil }
	var reader ui.Element
	finish := func() {
		r.active.Set(nil)
		overlay.AfterLayout(c, func() {
			if root.Valid() {
				focus(reader)
			}
		})
	}
	if p.Phase == Ready {
		root.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				if d := r.active.Peek(); d != nil && d.block == b {
					finish()
					return true
				}
			}
			return false
		})
	}
	root.Children(func() {
		editing := func() *draft {
			if p.Phase == Ready {
				if d := r.active.Get(); d != nil && d.block == b {
					return d
				}
			}
			return nil
		}
		ui.Show(func() bool { d := editing(); return d == nil || d.selection != nil }, func() {
			reader = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Selectable().CopyData(md.CopyData)
			reader.Children(func() {
				opt := markdown.ReadingMarkdown()
				opt.ShareSelection = true
				opt.WrapCode = true
				opt.OnLink = func(url string) bool {
					if o.OnLink != nil {
						o.OnLink(url)
					}
					return true
				}
				md.View(b.text.Get, &opt).Style(s.Width(s.Fill), s.MinWidth(0))
				ui.Show(func() bool { return b.text.Get() == "" }, func() { ui.Text(l.t("Deleted block", "已删除此段")).Style(muted()) })
			})
			if p.Phase == Ready {
				r.bindSelection(c, b, reader, l, canEdit)
			}
		})
		ui.DynamicOn(editing, func(d *draft) {
			if d != nil {
				r.editor(c, p, o, d, l, finish)
			}
		})
		ui.Show(func() bool { return editing() == nil && b.text.Get() != b.original }, func() {
			expanded := ui.NewSignal(false)
			button.ActionGroup().Children(func() {
				action(l.t("Edited · Compare", "已修改 · 看原文"), button.Quiet, func() { expanded.Set(!expanded.Peek()) })
				if p.Phase == Ready {
					action(l.t("Restore", "还原"), button.Quiet, func() {
						if canEdit() {
							b.replace(b.original)
							focus(reader)
						}
					})
				}
			})
			ui.Show(expanded, func() {
				ui.DynamicOn(b.text.Get, func(text string) {
					if diff, err := textdiff.Compare(b.original, text, textdiff.Words); err == nil {
						textdiff.View(diff, textdiff.Options{Compact: true})
					} else {
						ui.Text(b.original)
					}
				})
			})
		})
		ui.DynamicOn(func() int { return len(r.notes.Get()) }, func(_ int) {
			for i, n := range r.notes.Peek() {
				if n.block != b {
					continue
				}
				button.ActionGroup().Children(func() {
					n.marker = action(fmt.Sprintf("#%d", i+1), button.Neutral, func() {
						if n.view.Valid() {
							focus(n.view)
						}
					}).Tooltip(n.item.Quote)
					marker := n.marker
					ui.OnCleanup(func() {
						if n.marker == marker {
							n.marker = ui.Element{}
						}
					})
					if r.target.Peek() == n {
						overlay.AfterLayout(c, func() {
							if n.marker.Valid() && r.target.Peek() == n {
								focusMarker(n.marker)
								r.target.Set(nil)
							}
						})
					}
					ui.Text(func() string {
						if n.changed() {
							return l.t("Source changed", "原文已修改")
						}
						return n.item.Quote
					}).Style(muted(), s.MaxLines(1), s.MinWidth(0))
				})
				if p.Phase != Ready || !n.view.Valid() {
					ui.Text(func() string { return n.state.Notes()[0].Comment }).Style(s.Width(s.Fill))
				}
			}
		})
	})
}

func (r *review) bindSelection(c *ui.Context, b *block, reader ui.Element, l language, canEdit func() bool) {
	open := ui.NewSignal(false)
	var n *note
	start := func(sel *note) {
		open.Set(false)
		if !canEdit() {
			return
		}
		text := b.text.Peek()
		if sel != nil {
			text = ""
		}
		r.active.Set(&draft{block: b, selection: sel, text: ui.NewSignal(text)})
	}
	reader.Focusable().OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && open.Peek() {
			open.Set(false)
			reader.Focus()
			return true
		}
		if !canEdit() {
			return false
		}
		if k.Key == ui.KeyEnter && k.Mods == 0 {
			start(nil)
			return true
		}
		if k.Key == ui.KeyK && (k.Mods == ui.Ctrl || k.Mods == ui.Super) {
			parts := reader.SelectedTexts()
			if len(parts) == 0 {
				text := b.text.Peek()
				parts = []ui.SelectedText{{Text: text, End: utf8.RuneCountInString(text)}}
			}
			if sel := r.selection(b, parts); sel != nil {
				start(sel)
				return true
			}
		}
		return false
	})
	var downY float32
	var anchor ui.Element
	pos := ui.NewSignal(ui.Rect{})
	reader.Children(func() {
		anchor = ui.Column().IgnoreInput(true).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
			v := pos.Get()
			return s.Of(s.InsetStart(v.X), s.Top(v.Y), s.Width(1), s.Height(v.H))
		}))
	})
	mount.ObserveInput(reader, func(e ui.InputEvent) {
		if e.Button != 0 {
			return
		}
		if e.Kind == ui.InputPointerDown {
			downY = e.Y
			return
		}
		if e.Kind != ui.InputPointerUp || e.Canceled {
			return
		}
		c.Post(func() {
			if !reader.Valid() || !canEdit() {
				return
			}
			parts := reader.SelectedTexts()
			n = r.selection(b, parts)
			if n == nil {
				return
			}
			pos.Set(ui.Rect{X: max(0, e.X-80), Y: min(downY, e.Y) - 14, H: max(downY, e.Y) - min(downY, e.Y) + 28})
			overlay.AfterLayout(c, func() {
				if reader.Valid() && canEdit() && n != nil {
					open.Set(true)
				}
			})
		})
	})
	ui.Show(open, func() {
		surface.PopoverWith(anchor, open, surface.PopoverOptions{Padding: theme.SpaceMicro, AutoWidth: true, NoScroll: true, OnDismiss: func() {
			if reader.Valid() {
				reader.Focus()
			}
		}}, func() {
			button.ActionGroup().Children(func() {
				action(l.t("Edit block", "改这段"), button.Quiet, func() { start(nil) }).Key("plan-edit")
				action(l.t("Comment", "写意见"), button.Quiet, func() { start(n) }).Key("plan-comment")
			})
		})
	})
}

func (r *review) editor(c *ui.Context, p *Plan, o PanelOptions, d *draft, l language, finish func()) {
	label := l.t("Edit block", "改这段")
	if d.selection != nil {
		label = l.t("Comment", "写意见")
	}
	failed := ui.NewSignal(false)
	input := textarea.TextArea(d.text, textarea.Options{Label: prop.Str(label), Placeholder: prop.Str(label), MinLines: 2, MaxLines: 12, Invalid: failed.Get})
	input.Element.Key("plan-draft")
	overlay.AfterLayout(c, func() { focus(input.Element) })
	ui.Show(failed, func() {
		ui.Text(l.t("Close the code fence before saving.", "请先闭合代码围栏。")).Style(muted())
	})
	button.ActionGroup().Children(func() {
		action(l.t("Cancel", "取消"), button.Quiet, finish)
		action(l.t("Done", "完成"), button.Primary, func() {
			if o.Plan() != p || r.active.Peek() != d {
				return
			}
			if d.selection != nil {
				if !r.collect(d.selection, d.text.Peek()) {
					return
				}
			} else if !d.block.replace(d.text.Peek()) {
				failed.Set(true)
				return
			}
			finish()
		}).Key("plan-done").Disabled(func() bool { return d.selection != nil && strings.TrimSpace(d.text.Get()) == "" })
	})
}

func focusMarker(el ui.Element) {
	el.Focus()
	el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true})
}
