package markdowneditor

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const maxSlashQueryRunes = 24

type slashCommand struct {
	id       string
	syntax   string
	keywords string
	icon     func() *ui.SVG
	apply    func(p *richtext.ParagraphStyle)
}

var slashCommands = []slashCommand{
	{
		id:       "h1",
		syntax:   "#",
		keywords: "h1 heading 1 title 一级标题 标题",
		icon:     icons.Heading1,
		apply: func(p *richtext.ParagraphStyle) {
			p.Heading, p.List, p.Checked, p.CodeBlock = 1, richtext.NoList, false, false
		},
	},
	{
		id:       "h2",
		syntax:   "##",
		keywords: "h2 heading 2 subtitle 二级标题 标题",
		icon:     icons.Heading2,
		apply: func(p *richtext.ParagraphStyle) {
			p.Heading, p.List, p.Checked, p.CodeBlock = 2, richtext.NoList, false, false
		},
	},
	{
		id:       "h3",
		syntax:   "###",
		keywords: "h3 heading 3 三级标题 标题",
		icon:     icons.Heading3,
		apply: func(p *richtext.ParagraphStyle) {
			p.Heading, p.List, p.Checked, p.CodeBlock = 3, richtext.NoList, false, false
		},
	},
	{
		id:       "bullet",
		syntax:   "-",
		keywords: "bullet list ul unordered 无序列表 列表",
		icon:     icons.List,
		apply: func(p *richtext.ParagraphStyle) {
			p.List, p.Heading, p.Checked, p.CodeBlock = richtext.Bullets, 0, false, false
		},
	},
	{
		id:       "ordered",
		syntax:   "1.",
		keywords: "ordered numbered list ol 有序列表 编号",
		icon:     icons.ListOrdered,
		apply: func(p *richtext.ParagraphStyle) {
			p.List, p.Heading, p.Checked, p.CodeBlock = richtext.Numbers, 0, false, false
		},
	},
	{
		id:       "task",
		syntax:   "[]",
		keywords: "task todo checklist check 任务列表 待办",
		icon:     icons.ListTodo,
		apply: func(p *richtext.ParagraphStyle) {
			p.List, p.Heading, p.CodeBlock = richtext.Tasks, 0, false
		},
	},
	{
		id:       "quote",
		syntax:   ">",
		keywords: "quote blockquote 引用",
		icon:     icons.Quote,
		apply: func(p *richtext.ParagraphStyle) {
			if !p.Quote {
				p.QuoteDepth = 0
			}
			p.Quote = true
		},
	},
	{
		id:       "code",
		syntax:   "```",
		keywords: "code codeblock fence pre 代码块 代码",
		icon:     icons.SquareCode,
		apply: func(p *richtext.ParagraphStyle) {
			p.CodeBlock, p.Heading, p.List, p.Checked = true, 0, richtext.NoList, false
		},
	},
}

func (v *view) slashItems() []filteredSlashItem {
	l := v.text
	labels := [8]string{l("Heading1"), l("Heading2"), l("Heading3"), l("BulletList"), l("OrderedList"), l("TaskList"), l("Quote"), l("CodeBlock")}
	return filterSlashCommands(labels, v.slashToken.Get().query)
}

type filteredSlashItem struct {
	cmd   slashCommand
	label string
}

func filterSlashCommands(labels [8]string, query string) []filteredSlashItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]filteredSlashItem, 0, len(slashCommands))
	for i, cmd := range slashCommands {
		label := labels[i]
		if q == "" ||
			strings.Contains(cmd.id, q) ||
			strings.Contains(strings.ToLower(label), q) ||
			strings.Contains(cmd.keywords, q) ||
			strings.Contains(cmd.syntax, q) {
			out = append(out, filteredSlashItem{cmd: cmd, label: label})
		}
	}
	return out
}

func findSlashToken(paraStart int, prefix string) (slashRunePos int, query string, ok bool) {
	lastSlash := strings.LastIndexByte(prefix, '/')
	if lastSlash < 0 {
		return 0, "", false
	}
	if lastSlash > 0 {
		prev, _ := utf8.DecodeLastRuneInString(prefix[:lastSlash])
		if !unicode.IsSpace(prev) {
			return 0, "", false
		}
	}
	after := prefix[lastSlash+1:]
	if utf8.RuneCountInString(after) > maxSlashQueryRunes || containsSpace(after) {
		return 0, "", false
	}
	return paraStart + utf8.RuneCountInString(prefix[:lastSlash]), after, true
}

func containsSpace(s string) bool {
	for _, r := range s {
		if unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

type slashToken struct {
	start int
	query string
}

// Only the bounded suffix ending at the caret can be an active command.
// Include one preceding rune to distinguish a word boundary from a URL.
func (v *view) currentToken() (slashToken, bool) {
	a, caret := v.doc.Selection()
	if a != caret || v.doc.Formatting().Paragraph.CodeBlock {
		return slashToken{}, false
	}
	t := v.doc.Text()
	start, _ := t.ParagraphRange(caret)
	from := max(start, caret-maxSlashQueryRunes-2)
	if caret <= from {
		return slashToken{}, false
	}
	pos, query, ok := findSlashToken(from, t.Slice(from, caret).String())
	return slashToken{pos, query}, ok
}

func (v *view) updateSlash() {
	token, ok := v.currentToken()
	if !ok || v.link.Peek() {
		v.slashDismissed = false
		v.slash.Set(false)
		return
	}
	if v.slashDismissed && token.start == v.slashStart {
		return
	}
	v.slashDismissed = false
	if !v.slash.Peek() || v.slashToken.Peek() != token {
		v.slashIndex.Set(0)
	}
	v.slashLocale = v.c.Locale()
	v.slashToken.Set(token)
	v.slash.Set(true)
}

func (v *view) slashKey(key ui.Key, mods ui.Modifiers) bool {
	if !v.slash.Peek() || v.readOnly() {
		return false
	}
	switch key {
	case ui.KeyEscape:
		v.slashDismissed = true
		v.slashStart = v.slashToken.Peek().start
		v.slash.Set(false)
		return true
	case ui.KeyDown, ui.KeyUp, ui.KeyEnter, ui.KeyTab:
		if mods != 0 {
			v.slash.Set(false)
			return false
		}
		items := v.slashItems()
		n := len(items)
		if key == ui.KeyDown || key == ui.KeyUp {
			if n > 0 {
				delta := 1
				if key == ui.KeyUp {
					delta = -1
				}
				v.slashIndex.Set((v.slashIndex.Peek() + delta + n) % n)
			}
			return true
		}
		if n == 0 {
			v.slash.Set(false)
			return false
		}
		v.applySlash(items[min(v.slashIndex.Peek(), n-1)].cmd)
		return true
	}
	return false
}

func (v *view) applySlash(cmd slashCommand) {
	if !v.slash.Peek() || v.Mode() != ModeRich || !v.available() || v.readOnly() {
		return
	}
	token, ok := v.currentToken()
	if !ok || token != v.slashToken.Peek() {
		return
	}
	_, caret := v.doc.Selection()
	v.slash.Set(false)
	v.edit(func(d *richtext.Document) {
		d.Edit(func(e *richtext.Edit) {
			e.ReplaceString(token.start, caret, "", richtext.Attributes{})
			e.FormatParagraphs(token.start, token.start, cmd.apply)
			e.Select(token.start, token.start)
		})
	})
}

func (v *view) overlays(canvas ui.Element) {
	ui.Show(func() bool { return v.link.Get() || v.slash.Get() }, func() {
		doc := v.doc
		caret := ui.NewSignal(ui.Rect{})
		size := canvas.Size()
		type position struct {
			version       uint64
			anchor, caret int
			size          ui.Size
		}
		readers.WatchSnapshot(func() position {
			a, z := doc.Selection()
			return position{doc.Version(), a, z, size.Get()}
		}, func(cur, prev position) {
			if doc != v.doc || v.Mode() != ModeRich {
				return
			}
			if v.link.Peek() && prev.version != 0 && (cur.version != prev.version || cur.anchor != prev.anchor || cur.caret != prev.caret) {
				v.link.Set(false)
				return
			}
			if v.slash.Peek() {
				v.updateSlash()
			}
			// CaretRect reflects committed rows. Read again once the newly
			// typed line has had a chance to wrap and scroll into view.
			update := func() {
				if r, ok := doc.CaretRect(); ok {
					h := max(1, r.H)
					x, y, ok := canvas.WindowToLocal(v.input.Bounds().X+r.X, v.input.Bounds().Y+r.Y)
					if ok {
						caret.Set(ui.Rect{X: max(0, min(x, cur.size.Width-1)), Y: max(0, min(y, cur.size.Height-h)), H: h})
					}
				}
			}
			update()
			first := true
			ui.OnFrame(func(ui.Frame) bool {
				if first {
					first = false
					return true
				}
				if doc == v.doc && canvas.Valid() {
					update()
				}
				return false
			})
		})
		anchor := ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Dynamic(func() s.Attr {
			r := caret.Get()
			return s.Of(s.Left(r.X), s.Top(r.Y), s.Height(max(1, r.H)))
		})).PassThrough(true).AccessHidden(true)
		ui.Show(v.link, func() { v.linkPanel(anchor) }, func() { v.slashPanel(anchor) })
	})
}

func (v *view) panelGuard(panel ui.Element) {
	panel.ObserveInput(func(ui.InputEvent) {
		if !v.available() || v.readOnly() || v.Mode() != ModeRich {
			v.dismiss()
		}
	})
}

func (v *view) openLink() {
	if !v.available() || v.readOnly() || v.Mode() != ModeRich {
		return
	}
	v.slash.Set(false)
	v.linkURL.Set(v.doc.Formatting().Link)
	v.link.Set(true)
}

func (v *view) linkPanel(anchor ui.Element) {
	doc := v.doc
	var selection [2]int
	readers.Untrack(func() { selection[0], selection[1] = doc.Selection() })
	version := ui.Untrack(doc.Version)
	existing := v.linkURL.Peek() != ""
	title := v.label("LinkTitle")
	if existing {
		title = v.label("LinkEditTitle")
	}
	valid := func() bool {
		a, b := doc.Selection()
		return v.link.Peek() && v.doc == doc && v.available() && !v.readOnly() && v.Mode() == ModeRich &&
			doc.Version() == version && selection == [2]int{a, b}
	}
	cancel := func() {
		if valid() {
			v.link.Set(false)
			v.input.Focus()
		}
	}
	setLink := func(url string) {
		if !valid() || (url == "" && !existing) {
			return
		}
		v.link.Set(false)
		v.edit(func(d *richtext.Document) { d.SetLink(url) })
	}
	apply := func() { setLink(strings.TrimSpace(v.linkURL.Peek())) }
	surface.PopoverWith(anchor, v.link, surface.PopoverOptions{
		Width: 320, Padding: theme.SpaceControl, Gap: theme.SpaceTight, Placement: surface.PlacementBelowStart,
		Role: ui.RoleDialog, LabelFunc: title,
		Configure: func(panel ui.Element) {
			v.panelGuard(panel)
			panel.OnShortcut(0, ui.KeyEscape, cancel)
		},
	}, func() {
		ui.Text(title).Style(s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), theme.TextRoleStyle(theme.TextCaption))
		field := input.Input(v.linkURL, input.Options{
			LabelFunc: v.label("LinkURLLabel"), Placeholder: "https://", Size: button.Small,
		})
		field.OnSubmit(apply).AutoFocus()
		// A native single-line control can leave its last caret timer
		// pending after blur. Stop it when retiring the field.
		ui.OnCleanup(func() {
			if field.Valid() {
				field.ReadOnly(true)
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			style := button.Style{Size: button.Compact, ReduceMotionFunc: v.reduced}
			if existing {
				style.Variant = button.Danger
				v.action(button.Button(v.label("LinkRemove"), button.Options{Style: style, Icon: icons.Unlink()}), func() { setLink("") })
			}
			ui.Box().Style(s.Grow(1))
			style.Variant = button.Quiet
			v.action(button.Button(v.label("LinkCancel"), button.Options{Style: style}), cancel)
			style.Variant = button.Primary
			style.DisabledFunc = func() bool { return !existing && strings.TrimSpace(v.linkURL.Get()) == "" }
			v.action(button.Button(v.label("LinkApply"), button.Options{Style: style}), apply)
		})
	})
}

type slashList struct {
	keys  []string
	items []filteredSlashItem
	index map[string]int
}

func (v *view) slashPanel(anchor ui.Element) {
	surface.PopoverWith(anchor, v.slash, surface.PopoverOptions{
		Width: 248, MaxHeight: 280, Padding: theme.SpaceMicro, Gap: theme.SpaceHairline, Placement: surface.PlacementBelowStart,
		Role: ui.RoleMenu, LabelFunc: v.label("SlashLabel"), Configure: v.panelGuard,
	}, func() {
		items := ui.NewMemoFunc(func() *slashList {
			rows := v.slashItems()
			list := &slashList{make([]string, len(rows)), rows, make(map[string]int, len(rows))}
			for i, row := range rows {
				key := "slash-" + row.cmd.id
				list.keys[i], list.index[key] = key, i
			}
			return list
		}, nil)
		ui.Show(func() bool { return len(items.Get().keys) == 0 }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.SpaceTight, theme.SpaceControl)).Children(func() {
				ui.Text(v.label("SlashEmpty")).Style(theme.TextRoleStyle(theme.TextCaption), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.For[string, string](func() []string { return items.Get().keys }, func(k string) string { return k }, func(key string) {
			list := items.Peek()
			cmd := list.items[list.index[key]].cmd
			label := func() string {
				list := items.Get()
				if i, ok := list.index[key]; ok {
					return list.items[i].label
				}
				return ""
			}
			selected := func() bool { return v.slashIndex.Get() == items.Get().index[key] }
			b := button.Button(label, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, SelectedFunc: selected, ReduceMotionFunc: v.reduced},
				Content: func() {
					color := func(hint bool) s.Attr {
						return s.Dynamic(func() s.Attr {
							tok := v.tokens.Get()
							if selected() {
								return s.TextColor(tok.Selection.Text)
							}
							if hint {
								return s.TextColor(tok.Text.Muted)
							}
							return s.TextColor(tok.Text.Secondary)
						})
					}
					ui.Icon(cmd.icon()).Style(s.Size(theme.IconSmall), color(false), s.NoShrink(true)).AccessHidden(true)
					ui.Text(label).Style(s.SingleLine(true), theme.TextRoleStyle(theme.TextCaption), s.FontWeight(s.Medium), s.MinWidth(0), s.Shrink(1))
					ui.Box().Style(s.Grow(1))
					ui.Text(cmd.syntax).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
						t := v.tokens.Get().Typography
						return s.Of(s.Font(t.MonoFont), s.FontSize(t.Micro))
					}), color(true), s.NoShrink(true)).AccessHidden(true)
				},
			}).Style(s.Width(s.Fill), s.Justify(s.Start)).KeepFocus()
			v.action(b, func() { v.applySlash(cmd) })
		})
	})
}
