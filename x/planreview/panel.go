package planreview

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	md "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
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

func panelHintStyle() s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr {
		return s.Of(s.Background(t.Surface.Subtle), s.BorderColor(t.PanelBorder()))
	})
}

// Panel displays a scrollable plan. Tab to a block and press Enter to edit
// or Ctrl+K to comment on it. Ctrl+Enter or Command+Enter saves
// the draft. Escape discards it and returns focus to the block. A second
// Escape closes the panel. A nil State panics.
func Panel(st *State, o PanelOptions) ui.Element {
	if st == nil {
		panic("planreview: nil state")
	}
	if o.Plan == nil {
		return ui.Element{}
	}
	c := ui.Current()
	st.panelSeq++
	panelID := st.panelSeq
	st.activePanel = panelID
	st.focusGen++
	var panelReview *review
	if st.current != nil {
		panelReview = st.current
		panelReview.claimOpener(panelID)
	}
	ui.OnCleanup(func() {
		if st.activePanel == panelID {
			st.activePanel = 0
		}
		if panelReview != nil {
			panelReview.releaseOpenerForPanel(panelID)
		}
		if st.current != nil && st.current != panelReview {
			st.current.releaseOpenerForPanel(panelID)
		}
	})
	active, hidden := c.WindowActive(), c.WindowHidden()
	root := ui.Column().Role(ui.RoleGroup).Label(func() string {
		if p := o.Plan(); p != nil {
			return p.Title
		}
		return ""
	}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Base })))
	closePanel := func() {
		if o.OnClose != nil {
			r := st.current
			p := o.Plan()
			if p != nil && p.Phase == Ready && r != nil && !r.complete() {
				return
			}
			var target ui.Element
			if r != nil && p != nil && r.id == p.ID && r.version == p.Version {
				target = r.returnTarget()
			}
			gen := st.focusGen
			o.OnClose()
			if target.Valid() {
				// Let the host restore input to the covered card first.
				c.Post(func() {
					if st.current != r || st.focusGen != gen {
						return
					}
					if root.Valid() && ui.Untrack(root.FocusWithin) {
						return
					}
					r.releaseOpenerForPanel(panelID)
					if !target.Valid() {
						return
					}
					if !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
						return
					}
					target.Focus(ui.FocusOptions{PreventScroll: true})
				})
			}
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		if mount.RepeatEscape(k) || k.Repeat && saveShortcut(k) {
			return true
		}
		if k.Key != ui.KeyEscape || k.Mods != 0 {
			return false
		}
		if o.OnClose == nil {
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
				panelReview = r
				r.claimOpener(panelID)
				var close func()
				if o.OnClose != nil {
					close = closePanel
				}
				surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str(l.t("Plan", "计划")), Status: prop.Str(p.Version), Narrow: true, OnClose: close})
				scroll := ui.ScrollView().TrackScroll(r.scroll).Key("plan-scroll").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
				scroll.Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup), s.Padding(theme.SpaceSection, theme.SpacePanel)).Children(func() {
						if p.Phase == Writing {
							opt := readingOptions(o.OnLink)
							md.View(func() string {
								if live := o.Plan(); live != nil {
									return live.Markdown
								}
								return ""
							}, opt).Style(s.Width(s.Fill), s.MinWidth(0))
							return
						}
						for _, b := range r.blocks {
							r.renderBlock(c, root, p, b, o, l)
						}
					})
				})
				if p.Phase == Ready {
					ui.Text(l.t("Select text to edit or comment", "选中文字即可修改或写意见")).Style(muted(), s.Padding(theme.SpaceTight, theme.SpacePanel), s.Width(s.Fill), s.NoShrink(true), panelHintStyle(), s.BorderWidth(1, 0, 0, 0))
				}
			}, samePlanView)
		})
	})
	return root
}

func (r *review) renderBlock(c *ui.Context, panel ui.Element, p *Plan, b *block, o PanelOptions, l language) {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Key(fmt.Sprintf("plan-block-%d", b.start))
	canEdit := func() bool { return p.Phase == Ready && p.ID != "" && p.Version != "" && o.Plan() == p && root.Valid() }
	expanded := ui.NewSignal(false)
	comparing := func() bool { return expanded.Get() && b.text.Get() != b.original }
	root.Children(func() {
		editing := func() *draft {
			if p.Phase == Ready {
				if d := r.active.Get(); d != nil && d.block == b {
					return d
				}
			}
			return nil
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Show(func() bool { d := editing(); return !comparing() && (d == nil || d.selection != nil) }, func() {
					reader := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Selectable().CopyData(md.CopyData)
					b.reader = reader
					ui.OnCleanup(func() {
						if b.reader == reader {
							b.reader = ui.Element{}
						}
					})
					reader.Children(func() {
						opt := readingOptions(o.OnLink)
						opt.ShareSelection = true
						md.View(b.text.Get, opt).Style(s.Width(s.Fill), s.MinWidth(0))
						ui.Show(func() bool { return strings.TrimSpace(b.text.Get()) == "" }, func() { ui.Text(l.t("Deleted block", "已删除此段")).Unselectable().Style(muted()) })
					})
					r.highlights(reader, b)
					if p.Phase == Ready {
						r.bindSelection(c, panel, b, reader, l, canEdit)
					}
				})
				ui.Show(comparing, func() {
					ui.DynamicOn(b.text.Get, func(text string) {
						if diff, err := textdiff.Compare(b.original, text, textdiff.Words); err == nil {
							textdiff.View(diff, textdiff.Options{Compact: true})
						} else {
							ui.Text(b.original)
						}
					})
				})
			})
			ui.Column().Style(s.Width(52), s.NoShrink(true)).Children(func() { r.markers(c, b, editing) })
		})
		r.detachedNotes(b, l)
		ui.DynamicOn(editing, func(d *draft) {
			if d != nil {
				r.editor(c, panel, d, l, canEdit)
			}
		})
		ui.Show(func() bool { return editing() == nil && b.text.Get() != b.original }, func() {
			button.ActionGroup().Children(func() {
				compare, back := l.t("Edited · Compare", "已修改 · 看原文"), l.t("Back to plan", "返回计划")
				label := func() string {
					if comparing() {
						return back
					}
					return compare
				}
				smallAction(label, func() { expanded.Set(!ui.Untrack(comparing)) }).Key("plan-compare").Style(theme.Style(func(t *theme.Tokens) s.Attr {
					// Keep Restore out of the toggle's previous hit area.
					pad, _ := buttonface.SizeSpacing(button.Mini, t)
					font := t.Typography.Caption
					width := max(buttonface.MeasureLabelWidth(c, t, compare, font), buttonface.MeasureLabelWidth(c, t, back, font))
					return s.MinWidth(width + 2*(pad+theme.BorderWidthBase))
				}))
				if p.Phase == Ready {
					smallAction(prop.Str(l.t("Restore", "还原")), func() {
						if canEdit() && r.complete() {
							expanded.Set(false)
							b.replace(b.original)
							overlay.AfterLayout(c, func() { focus(b.reader) })
						}
					}).Key("plan-restore")
				}
			})
		})
	})
}

func smallAction(label prop.Text, run func()) ui.Element {
	b := button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Mini}}).Style(muted())
	mount.BindGuardedClick(b, nil, run)
	return b
}

func readingOptions(onLink func(string)) *md.Options {
	opt := markdown.ReadingMarkdown()
	opt.WrapCode = true
	opt.OnLink = func(url string) bool {
		if onLink != nil {
			onLink(url)
		}
		return true
	}
	t := theme.TokensOf().Peek().Typography
	opt.Theme.FontSize = t.Body
	opt.Theme.LineHeight = 1.5
	sizes := [6]float32{t.Heading, t.Section, t.Subheading, t.Body, t.Body, t.Body}
	for i, size := range sizes {
		opt.Theme.Headings[i].Size = size / t.Body
	}
	return &opt
}

func (r *review) bindSelection(c *ui.Context, panel ui.Element, b *block, reader ui.Element, l language, canEdit func() bool) {
	open := ui.NewSignal(false)
	var n *note
	start := func(sel *note) {
		open.Set(false)
		if !canEdit() || !r.complete() {
			return
		}
		text := b.text.Peek()
		if sel != nil {
			text = ""
		}
		r.active.Set(&draft{block: b, selection: sel, text: ui.NewSignal(text), invalid: ui.NewSignal(false)})
	}
	reader.Focusable().OnKey(func(k ui.KeyEvent) bool {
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
				text, _ := blockText(b.text.Peek())
				parts = []ui.SelectedText{{Text: text, End: utf8.RuneCountInString(text)}}
			}
			if sel := r.selection(b, parts); sel != nil {
				sel.reader = reader
				start(sel)
				return true
			}
		}
		return false
	})
	var down, up ui.Point
	var released, armed bool
	pos := ui.NewSignal(ui.Rect{})
	var anchor ui.Element
	reader.Children(func() {
		anchor = ui.Column().IgnoreInput(true).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
			v := pos.Get()
			return s.Of(s.InsetStart(v.X), s.Top(v.Y), s.Width(1), s.Height(v.H))
		}))
	})
	capture := func() {
		if !armed {
			return
		}
		armed = false
		c.Post(func() {
			if !reader.Valid() || !canEdit() || reader.Selecting() {
				return
			}
			parts := reader.SelectedTexts()
			if len(parts) == 0 || !r.complete() {
				return
			}
			n = r.selection(b, parts)
			if n == nil {
				return
			}
			n.reader = reader
			box := reader.Bounds()
			x, y, h := down.X, float32(0), box.H
			if released {
				x = up.X
				y = max(0, min(down.Y, up.Y)-16)
				h = min(box.H, max(down.Y, up.Y)+16) - y
			}
			pos.Set(ui.Rect{X: max(0, min(x-80, box.W-1)), Y: y, H: max(1, h)})
			if reader.Shown().H == 0 {
				reader.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
			}
			// Repeating a selection may leave the anchor unchanged, so there
			// need not be another layout until the popover itself opens.
			open.Set(true)
		})
	}
	mount.ObserveInput(reader, func(e ui.InputEvent) {
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case ui.InputPointerDown:
			armed, released = canEdit(), false
			down = ui.Point{X: e.X, Y: e.Y}
		case ui.InputPointerUp:
			if e.Canceled {
				armed = false
				return
			}
			up = ui.Point{X: e.X, Y: e.Y}
			released = true
			capture()
		}
	})
	// The release may belong to another block or even another pane.
	ui.Watch(reader.Selecting, func(on, prev bool) {
		if prev && !on {
			capture()
		}
	})
	ui.Show(open, func() {
		// The menu stays open when Tab moves focus elsewhere in the panel.
		overlay.RegisterKey(c, panel, func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || k.Mods != 0 || k.Repeat || !open.Peek() {
				return false
			}
			open.Set(false)
			reader.Focus()
			return true
		})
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

func saveShortcut(k ui.KeyEvent) bool {
	return k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super)
}

func (r *review) editor(c *ui.Context, panel ui.Element, d *draft, l language, canEdit func() bool) {
	label := l.t("Edit block", "改这段")
	if d.selection != nil {
		label = l.t("Comment", "写意见")
	}
	failed := d.invalid
	input := textarea.TextArea(d.text, textarea.Options{Label: prop.Str(label), Placeholder: prop.Str(label), MinLines: 2, MaxLines: 12, Invalid: failed.Get})
	input.OnChange(func() { failed.Set(false) })
	d.input = input.Element.Key("plan-draft")
	ui.OnCleanup(func() {
		if d.input == input.Element {
			d.input = ui.Element{}
		}
	})

	ui.Show(failed, func() {
		ui.Text(l.t("Close the unfinished block before saving.", "请先补全未闭合的内容。")).Role(ui.RoleAlert).Style(muted())
	})
	finish := func(save bool) {
		if !canEdit() || r.active.Peek() != d {
			return
		}
		if save {
			if !r.complete() {
				return
			}
		} else {
			r.active.Set(nil)
		}
		overlay.AfterLayout(c, func() {
			if canEdit() && r.active.Peek() == nil {
				focus(d.block.reader)
			}
		})
	}
	cancel := func() { finish(false) }
	save := func() { finish(true) }
	preedit := overlay.TrackPreedit(input, nil)
	input.Element.OnKey(func(k ui.KeyEvent) bool {
		if !saveShortcut(k) {
			return false
		}
		if !k.Repeat && !preedit.Marked() {
			save()
		}
		return true
	})
	overlay.RegisterKey(c, panel, func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || k.Repeat || !canEdit() {
			return false
		}
		if !preedit.Marked() {
			cancel()
		}
		return true
	})
	actions := button.ActionGroup().Children(func() {
		action(l.t("Cancel", "取消"), button.Quiet, cancel)
		action(l.t("Done", "完成"), button.Primary, save).Key("plan-done")
	})
	overlay.AfterLayout(c, func() {
		focus(input.Element)
		actions.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	})
}

func focusMarker(el ui.Element) {
	el.Focus()
	el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true})
}
