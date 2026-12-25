package markdowneditor

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	l := func(k string) string { return v.text(k) }
	labels := [8]string{l("Heading1"), l("Heading2"), l("Heading3"), l("BulletList"), l("OrderedList"), l("TaskList"), l("Quote"), l("CodeBlock")}
	return filterSlashCommands(labels, v.slashQuery.Get())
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

// Only the bounded suffix ending at the caret can be an active command.
// Include one preceding rune to distinguish a word boundary from a URL.
func (v *view) currentToken() (int, string, bool) {
	a, caret := v.doc.Selection()
	if a != caret || v.doc.Formatting().Paragraph.CodeBlock {
		return 0, "", false
	}
	t := v.doc.Text()
	start, _ := t.ParagraphRange(caret)
	from := max(start, caret-maxSlashQueryRunes-2)
	if caret <= from {
		return 0, "", false
	}
	return findSlashToken(from, t.Slice(from, caret).String())
}

func (v *view) updateSlash() {
	start, query, ok := v.currentToken()
	if !ok || v.link.Peek() {
		v.slashDismissed = false
		v.slash.Set(false)
		return
	}
	if v.slashDismissed && start == v.slashStart {
		return
	}
	v.slashDismissed = false
	if !v.slash.Peek() || v.slashTokenStart != start || v.slashQuery.Peek() != query {
		v.slashIndex.Set(0)
	}
	if ctx := v.ctx(); ctx != nil {
		v.slashLocale = ctx.Locale()
	}
	v.slashTokenStart = start
	v.slashQuery.Set(query)
	v.slash.Set(true)
}

func (v *view) slashKey(key ui.Key, mods ui.Modifiers) bool {
	if !v.slash.Peek() || v.readOnlyPeek() {
		return false
	}
	switch key {
	case ui.KeyEscape:
		v.slashDismissed = true
		v.slashStart = v.slashTokenStart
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
	if !v.slash.Peek() || v.Mode() != ModeRich || !v.available() || v.readOnlyPeek() {
		return
	}
	start, query, ok := v.currentToken()
	if !ok || start != v.slashTokenStart || query != v.slashQuery.Peek() {
		return
	}
	_, caret := v.doc.Selection()
	v.slash.Set(false)
	v.edit(func(d *richtext.Document) {
		d.Edit(func(e *richtext.Edit) {
			e.ReplaceString(start, caret, "", richtext.Attributes{})
			e.FormatParagraphs(start, start, cmd.apply)
			e.Select(start, start)
		})
	})
}

func (v *view) overlays(canvas ui.Element) {
	ui.OnCleanup(func() { canvas = ui.Element{} })
	ui.Show(func() bool { return v.link.Get() || v.slash.Get() }, func() {
		doc := v.doc
		host := canvas
		size := host.Size()
		caretRect := ui.Rect{H: 1}
		caretRev := ui.NewSignal(uint64(0))
		var hasPos bool
		var lastVer uint64
		var lastA, lastZ int
		var curSize ui.Size
		var pendingFrames int
		update := func() {
			if r, ok := doc.CaretRect(); ok {
				h := max(1, r.H)
				b := v.input.Bounds()
				sz := size.Peek()
				x, y, ok := host.WindowToLocal(b.X+r.X, b.Y+r.Y)
				if ok {
					next := ui.Rect{
						X: max(0, min(x, sz.Width-1)),
						Y: max(0, min(y, sz.Height-h)),
						H: h,
					}
					if next != caretRect {
						caretRect = next
						caretRev.Set(caretRev.Peek() + 1)
					}
				}
			}
		}
		caretLoop := ui.OnFrame(func(ui.Frame) bool {
			if pendingFrames <= 0 || doc != v.doc || !host.Valid() || v.hidden.Peek() || !v.active.Peek() {
				pendingFrames = 0
				return false
			}
			pendingFrames--
			if pendingFrames > 0 {
				return true
			}
			update()
			return false
		})
		caretLoop.Stop()
		ui.OnCleanup(func() {
			pendingFrames = 0
			caretLoop.Stop()
			doc = nil
			host = ui.Element{}
		})
		var posSeq uint64
		readers.WatchUint64(func() uint64 {
			ver := doc.Version()
			a, z := doc.Selection()
			sz := size.Get()
			if !hasPos || ver != lastVer || a != lastA || z != lastZ || sz != curSize {
				posSeq++
			}
			return posSeq
		}, func(_, _ uint64) {
			if doc != v.doc || v.Mode() != ModeRich {
				return
			}
			ver := ui.Untrack(doc.Version)
			var a, z int
			readers.Untrack(func() { a, z = doc.Selection() })
			sz := size.Peek()
			prevHas, prevVer, prevA, prevZ := hasPos, lastVer, lastA, lastZ
			hasPos, lastVer, lastA, lastZ, curSize = true, ver, a, z, sz
			docChanged := !prevHas || ver != prevVer || a != prevA || z != prevZ
			if v.link.Peek() && prevHas && prevVer != 0 && docChanged {
				v.link.Set(false)
				return
			}
			if v.slash.Peek() {
				v.updateSlash()
			}
			// CaretRect reflects committed rows. Read again once the newly
			// typed line has had a chance to wrap and scroll into view.
			update()
			if !v.hidden.Peek() && v.active.Peek() && host.Valid() {
				if docChanged || !caretLoop.Running() {
					pendingFrames = 2
					caretLoop.Start()
				}
			}
		})
		anchor := ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Dynamic(func() s.Attr {
			caretRev.Get()
			r := caretRect
			return s.Of(s.Left(r.X), s.Top(r.Y), s.Height(max(1, r.H)))
		})).PassThrough(true).AccessHidden(true)
		ui.Show(v.link.Get, func() { v.linkPanel(anchor) }, func() { v.slashPanel(anchor) })
	})
}

func (v *view) panelGuard(panel ui.Element) {
	mount.ObserveInput(panel, func(ui.InputEvent) {
		if !v.available() || v.readOnlyPeek() || v.Mode() != ModeRich {
			v.dismiss()
		}
	})
}

func (v *view) openLink() {
	if !v.available() || v.readOnlyPeek() || v.Mode() != ModeRich {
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
		return v.link.Peek() && v.doc == doc && v.available() && !v.readOnlyPeek() && v.Mode() == ModeRich &&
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
		Role: ui.RoleDialog, Label: title,
		Configure: func(panel ui.Element) {
			v.panelGuard(panel)
			panel.OnShortcut(0, ui.KeyEscape, cancel)
		},
	}, func() {
		ui.Text(title).Style(s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), theme.TextRoleStyle(theme.TextCaption))
		field := input.Input(v.linkURL, input.Options{
			Label: v.label("LinkURLLabel"), Placeholder: prop.Str("https://"), Size: button.Small,
		})
		field.OnSubmit(apply).AutoFocus()
		// A native single-line control can leave its last caret timer
		// pending after blur. Stop it when retiring the field.
		ui.OnCleanup(func() {
			if field.Valid() {
				field.ReadOnly(true)
			}
			field = nil
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
			style := button.Style{Size: button.Compact}
			if existing {
				style.Variant = button.Danger
				bindAction(v, button.Button(v.label("LinkRemove"), button.Options{Style: style, Icon: icons.Unlink}), func() { setLink("") })
			}
			ui.Box().Style(s.Grow(1))
			style.Variant = button.Quiet
			bindAction(v, button.Button(v.label("LinkCancel"), button.Options{Style: style}), cancel)
			style.Variant = button.Primary
			applyBtn := button.Button(v.label("LinkApply"), button.Options{Style: style}).Disabled(func() bool { return !existing && strings.TrimSpace(v.linkURL.Get()) == "" })
			bindAction(v, applyBtn, apply)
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
		Role: ui.RoleMenu, Label: v.label("SlashLabel"),
		Configure: func(panel ui.Element) { v.panelGuard(panel) },
	}, func() {
		items := readers.MemoFunc(func() *slashList {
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
		mount.ForStrings(func() []string { return items.Get().keys }, func(key string) {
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
				Style: button.Style{Variant: button.Quiet, Size: button.Small, Selected: selected},
				Content: func() {
					color := func(hint bool) s.Attr {
						return s.TextColor(func() s.Color {
							tok := v.tokens.Get()
							if selected() {
								return tok.Selection.Text
							}
							if hint {
								return tok.Text.Muted
							}
							return tok.Text.Secondary
						})
					}
					ui.Icon(cmd.icon()).Style(s.Size(theme.IconSmall), color(false), s.NoShrink(true)).AccessHidden(true)
					ui.Text(label).Style(s.SingleLine(true), theme.TextRoleStyle(theme.TextCaption), s.FontWeight(s.Medium), s.MinWidth(0), s.Shrink(1))
					ui.Box().Style(s.Grow(1))
					ui.Text(cmd.syntax).Style(
						s.SingleLine(true),
						s.Font(func() string { return v.tokens.Get().Typography.MonoFont }),
						paintutil.MicroSize(v.tokens),
						color(true),
						s.NoShrink(true),
					).AccessHidden(true)
				},
			}).Style(s.Width(s.Fill), s.Justify(s.Start)).KeepFocus()
			bindAction(v, b, func() { v.applySlash(cmd) })
		})
	})
}
