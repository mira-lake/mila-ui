package markdowneditor

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

func resolveSlashLabels(c *ui.Context) [8]string {
	return [8]string{
		i18n.Text(c, "markdownEditorHeading1", nil),
		i18n.Text(c, "markdownEditorHeading2", nil),
		i18n.Text(c, "markdownEditorHeading3", nil),
		i18n.Text(c, "markdownEditorBulletList", nil),
		i18n.Text(c, "markdownEditorOrderedList", nil),
		i18n.Text(c, "markdownEditorTaskList", nil),
		i18n.Text(c, "markdownEditorQuote", nil),
		i18n.Text(c, "markdownEditorCodeBlock", nil),
	}
}

func (s *State) ensureSlashLabels(c *ui.Context) {
	locale := c.Locale()
	if s.slashLabelsReady && s.slashLabelsLocale == locale {
		return
	}
	s.slashLabels = resolveSlashLabels(c)
	s.slashLabelsLocale = locale
	s.slashLabelsReady = true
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

func (s *State) openLinkPopover() {
	if s.doc == nil {
		return
	}
	existing := s.doc.Formatting().Link
	s.linkURL = existing
	s.linkHasExisting = existing != ""
	s.linkOpen = true
	s.slashOpen = false
	s.slashQuery = ""
}

func (s *State) updateSlashFromCaret(readOnly bool) {
	if readOnly || s.linkOpen || s.doc == nil {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	anchor, caret := s.doc.Selection()
	if anchor != caret {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	t := s.doc.Text()
	if s.doc.Formatting().Paragraph.CodeBlock {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	ps, pe := t.ParagraphRange(caret)
	if caret <= ps || caret > pe {
		s.slashOpen = false
		s.slashQuery = ""
		s.hasSlashDismiss = false
		return
	}
	prefix := paragraphSlice(t, ps, caret)
	slashPos, query, ok := findSlashToken(ps, prefix)
	if !ok {
		s.slashOpen = false
		s.slashQuery = ""
		s.hasSlashDismiss = false
		return
	}
	if s.hasSlashDismiss && s.slashDismissedAt == slashPos {
		s.slashOpen = false
		return
	}
	s.hasSlashDismiss = false
	if !s.slashOpen || s.slashStart != slashPos || s.slashQuery != query {
		s.slashIndex = 0
	}
	s.slashOpen = true
	s.slashStart = slashPos
	s.slashQuery = query
}

func (s *State) validateOpenSlash(readOnly bool) {
	if !s.slashOpen {
		return
	}
	if readOnly || s.linkOpen || s.doc == nil {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	anchor, caret := s.doc.Selection()
	if anchor != caret || caret <= s.slashStart {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	t := s.doc.Text()
	ps, pe := t.ParagraphRange(caret)
	if s.slashStart < ps || caret > pe {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	token := paragraphSlice(t, s.slashStart, caret)
	if !strings.HasPrefix(token, "/") {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	query := token[1:]
	if utf8.RuneCountInString(query) > maxSlashQueryRunes || containsSpace(query) {
		s.slashOpen = false
		s.slashQuery = ""
		return
	}
	if query != s.slashQuery {
		s.slashQuery = query
		s.slashIndex = 0
	}
}

func (s *State) applySlashCommand(cmd slashCommand, onChange func(string)) {
	if s.doc == nil {
		return
	}
	_, caret := s.doc.Selection()
	start := s.slashStart
	if start < 0 {
		start = caret
	}
	if caret < start {
		caret = start
	}
	before := s.doc.Version()
	s.doc.Edit(func(e *richtext.Edit) {
		if caret > start {
			e.ReplaceString(start, caret, "", richtext.Attributes{})
		}
		e.FormatParagraphs(start, start, cmd.apply)
		e.Select(start, start)
	})
	s.slashOpen = false
	s.slashQuery = ""
	s.slashIndex = 0
	s.hasSlashDismiss = false
	s.commitRichEdit(before, onChange)
}

func paragraphSlice(t richtext.Text, from, to int) string {
	if to <= from {
		return ""
	}
	var b strings.Builder
	for _, run := range t.Runs(from, to) {
		b.WriteString(run.Text)
	}
	return b.String()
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

func renderOverlays(c *ui.Context, state *State, canvas ui.Element, tok theme.Tokens, slashLabels [8]string, o Options) {
	if !state.linkOpen && !state.slashOpen {
		return
	}
	if o.ReadOnly || state.doc == nil {
		state.linkOpen = false
		state.slashOpen = false
		return
	}

	caret, ok := state.doc.CaretRect()
	bounds := canvas.LayoutBounds()
	anchorX, anchorY, anchorH := float32(0), float32(0), float32(20)
	if ok {
		anchorX = max(0, caret.X)
		anchorY = max(0, caret.Y)
		if caret.H > 0 {
			anchorH = caret.H
		}
		if bounds.W > 1 {
			anchorX = min(anchorX, bounds.W-1)
		}
		if bounds.H > anchorH {
			anchorY = min(anchorY, bounds.H-anchorH)
		}
	}

	anchor := ui.Box(c.Key("caret-anchor")).
		Absolute().Left(anchorX).Top(anchorY).Size(1, max(1, anchorH)).
		PassThrough().AccessHidden(true)

	if state.linkOpen {
		renderLinkPopover(c, state, anchor, tok, o)
	} else if state.slashOpen {
		renderSlashPopover(c, state, anchor, tok, slashLabels, o)
	}
}

func renderLinkPopover(c *ui.Context, state *State, anchor ui.Element, tok theme.Tokens, o Options) {
	title := i18n.Text(c, "markdownEditorLinkTitle", nil)
	if state.linkHasExisting {
		title = i18n.Text(c, "markdownEditorLinkEditTitle", nil)
	}
	applyLink := func() {
		if state.doc == nil || o.ReadOnly {
			state.linkOpen = false
			return
		}
		url := strings.TrimSpace(state.linkURL)
		if url == "" && !state.linkHasExisting {
			return
		}
		before := state.doc.Version()
		state.doc.SetLink(url)
		state.linkOpen = false
		state.commitRichEdit(before, o.OnChange)
		state.richHandle.Focus(c)
	}
	closePopover := func() {
		state.linkOpen = false
		state.richHandle.Focus(c)
	}

	c.Key("link-popover")
	panel := surface.PopoverWith(c, anchor, &state.linkOpen, surface.PopoverOptions{
		Width:     320,
		Padding:   theme.SpaceControl,
		Gap:       theme.SpaceTight,
		Placement: surface.PlacementBelowStart,
	}, func() {
		ui.Text(c, title).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary)
		c.Key("link-url-input")
		urlInput := input.Input(c, &state.linkURL, input.Options{
			Label:       i18n.Text(c, "markdownEditorLinkURLLabel", nil),
			Placeholder: "https://",
			Size:        button.Small,
		}).AutoFocus().OnSubmit(applyLink)
		urlInput.OnShortcut(0, ui.KeyEscape, closePopover)

		ui.Row(c.Key("link-actions")).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			if state.linkHasExisting {
				c.Key("link-remove")
				button.Button(c, i18n.Text(c, "markdownEditorLinkRemove", nil), button.Options{
					Icon: icons.Unlink(),
					Style: button.Style{
						Variant:      button.Danger,
						Size:         button.Compact,
						ReduceMotion: o.ReduceMotion,
					},
				}).OnClick(func() {
					if state.doc != nil && !o.ReadOnly {
						before := state.doc.Version()
						state.doc.SetLink("")
						state.commitRichEdit(before, o.OnChange)
					}
					closePopover()
				})
			}
			ui.Box(c).Grow(1)
			c.Key("link-cancel")
			button.Button(c, i18n.Text(c, "markdownEditorLinkCancel", nil), button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: o.ReduceMotion,
				},
			}).OnClick(closePopover)
			c.Key("link-apply")
			button.Button(c, i18n.Text(c, "markdownEditorLinkApply", nil), button.Options{
				Style: button.Style{
					Variant:      button.Primary,
					Size:         button.Compact,
					Disabled:     strings.TrimSpace(state.linkURL) == "" && !state.linkHasExisting,
					ReduceMotion: o.ReduceMotion,
				},
			}).OnClick(applyLink)
		})
	})
	if panel.Valid() {
		panel.Role(ui.RoleDialog).Label(title).OnShortcut(0, ui.KeyEscape, closePopover)
	}
}

func renderSlashPopover(c *ui.Context, state *State, anchor ui.Element, tok theme.Tokens, slashLabels [8]string, o Options) {
	items := filterSlashCommands(slashLabels, state.slashQuery)
	if len(items) > 0 {
		state.slashIndex = max(0, min(state.slashIndex, len(items)-1))
	} else {
		state.slashIndex = 0
	}
	menuLabel := i18n.Text(c, "markdownEditorSlashLabel", nil)
	c.Key("slash-popover")
	panel := surface.PopoverWith(c, anchor, &state.slashOpen, surface.PopoverOptions{
		Width:     248,
		MaxHeight: 280,
		Padding:   theme.SpaceMicro,
		Gap:       theme.SpaceHairline,
		Placement: surface.PlacementBelowStart,
	}, func() {
		if len(items) == 0 {
			ui.Row(c.Key("slash-empty")).FillWidth().Padding(theme.SpaceTight, theme.SpaceControl).Children(func() {
				ui.Text(c, i18n.Text(c, "markdownEditorSlashEmpty", nil)).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
			return
		}
		for i, item := range items {
			selected := i == state.slashIndex
			cmd := item.cmd
			label := item.label
			c.Key("slash-" + cmd.id)
			button.Button(c, label, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Selected:     selected,
					ReduceMotion: o.ReduceMotion,
				},
				Content: func() {
					iconColor := tok.Text.Secondary
					hintColor := tok.Text.Muted
					if selected {
						iconColor = tok.Selection.Text
						hintColor = tok.Selection.Text
					}
					ui.Icon(c, cmd.icon()).Size(theme.IconSmall, theme.IconSmall).TextColor(iconColor).Shrink(0).AccessHidden(true)
					ui.Text(c, label).SingleLine().FontSize(tok.Typography.Caption).FontWeight(500).MinWidth(0).Shrink(1)
					ui.Box(c).Grow(1)
					ui.Text(c, cmd.syntax).SingleLine().Font(tok.Typography.MonoFont).
						FontSize(tok.Typography.Micro).TextColor(hintColor).Shrink(0).AccessHidden(true)
				},
			}).FillWidth().Justify(ui.Start).KeepFocus().OnClick(func() {
				state.applySlashCommand(cmd, o.OnChange)
				state.richHandle.Focus(c)
			})
		}
	})
	if panel.Valid() {
		panel.Role(ui.RoleMenu).Label(menuLabel)
	}
}
