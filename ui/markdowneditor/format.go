package markdowneditor

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func (v *view) collapse() {
	restore := v.pill.Valid() && (v.pillFocus || ui.Untrack(v.pill.FocusWithin))
	v.tools.Dismiss()
	if restore && v.available() {
		if v.toggle.Valid() {
			v.toggle.Focus()
		} else if v.input.Valid() {
			v.input.Focus()
		}
	}
}

func (v *view) formatBar(size ui.Reader[ui.Size], doc *richtext.Document) {
	width := ui.NewMemo(func() float32 {
		w := size.Get().Width
		if w == 0 {
			if ctx := v.ctx(); ctx != nil {
				w = ctx.Size().Get().Width
			}
		}
		return min(floatingFormatMaxW, max(floatingFormatMinW, w-2*theme.SpaceControl-floatingFormatChromeW))
	})
	align := s.InsetStart(theme.SpaceControl)
	if v.o.Leading != nil {
		align = s.InsetEnd(theme.SpaceControl)
	}
	pill := ui.Row().Style(s.Position(s.Absolute), s.Top(theme.SpaceTight), align, s.ZIndex(2),
		s.Padding(theme.SpaceHairline, theme.SpaceMicro), s.Gap(theme.SpaceHairline), s.Align(s.Center)).
		KeepFocus().Role(ui.RoleToolbar)
	paintutil.FloatingSurface(pill, v.tokens)
	v.pill = pill
	// FocusWithin excludes menus. OnFocusLeave also follows their
	// anchors, so a keyboard-opened menu still belongs to this toolbar.
	v.pillFocus = false
	ui.Watch(pill.FocusWithin, func(in, _ bool) {
		if in && pill == v.pill {
			v.pillFocus = true
		}
	})
	pill.OnFocusLeave(func() {
		if pill == v.pill {
			v.pillFocus = false
		}
	})
	ui.OnCleanup(func() {
		if v.pill == pill {
			v.pill = ui.Element{}
		}
		pill = ui.Element{}
	})
	pill.Children(func() {
		ui.Box().Style(s.Width(func() s.Length { return s.Px(width.Get()) }), s.NoShrink(true), s.MinWidth(0)).Children(func() {
			v.formatTools(doc)
		})
		divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 14, Decorative: true})
		b := button.IconButton(v.label("CloseFormatBar"), icons.X(), button.Style{
			Variant: button.Quiet, Size: button.Compact,
		}).KeepFocus()
		bindAction(v, b, func() { v.SetFormattingOpen(false) })
	})
}

type formatSummary struct {
	heading int
	link    bool
	checked uint16
}

func summarize(doc *richtext.Document) formatSummary {
	f := doc.Formatting()
	p := f.Paragraph
	level := p.Heading
	if f.ParagraphsMixed {
		a, z := doc.Selection()
		a, z = min(a, z), max(a, z)
		text := doc.Text()
		for a < z {
			style := text.ParagraphStyleAt(a)
			if level != style.Heading {
				level = -1
			}
			if p.List != style.List {
				p.List = richtext.NoList
			}
			p.Quote = p.Quote && style.Quote
			p.CodeBlock = p.CodeBlock && style.CodeBlock
			if level < 0 && p.List == richtext.NoList && !p.Quote && !p.CodeBlock {
				break
			}
			_, end := text.ParagraphRange(a)
			a = end + 1
		}
	}
	var mask uint16
	flags := [9]bool{
		f.Bold == richtext.FormatOn,
		f.Italic == richtext.FormatOn,
		f.Strikethrough == richtext.FormatOn,
		f.Code == richtext.FormatOn,
		p.List == richtext.Bullets,
		p.List == richtext.Numbers,
		p.List == richtext.Tasks,
		p.Quote,
		p.CodeBlock,
	}
	for i, on := range flags {
		if on {
			mask |= 1 << i
		}
	}
	return formatSummary{heading: level, link: f.Link != "", checked: mask}
}

func shortcut(mac, other string, mods ui.Modifiers, key ui.Key) *menu.MenuShortcut {
	return &menu.MenuShortcut{Hint: shortcutHint(mac, other), Modifiers: mods, Key: key}
}

func (v *view) formatTools(doc *richtext.Document) {
	summary := readers.MemoFunc(func() *formatSummary {
		current := summarize(doc)
		return &current
	}, func(a, b *formatSummary) bool { return *a == *b })
	// Toolbar toggles are writable. Keep their signals stable and reflect
	// the native selection after both keyboard and toolbar operations.
	var checks [9]*ui.Signal[bool]
	initial := summary.Peek().checked
	for i := range checks {
		checks[i] = ui.NewSignal(initial&(1<<i) != 0)
	}
	syncChecks := func(next uint16) {
		for i := range checks {
			checks[i].Set(next&(1<<i) != 0)
		}
	}
	readers.WatchUint64(func() uint64 { return uint64(summary.Get().checked) }, func(next, _ uint64) { syncChecks(uint16(next)) })
	var levels [4]*ui.Memo[bool]
	for i := range levels {
		levels[i] = ui.NewMemo(func() bool { return summary.Get().heading == i })
	}
	actions := map[string]func(*richtext.Document){
		"heading-0":    func(d *richtext.Document) { d.SetHeading(0) },
		"heading-1":    func(d *richtext.Document) { d.SetHeading(1) },
		"heading-2":    func(d *richtext.Document) { d.SetHeading(2) },
		"heading-3":    func(d *richtext.Document) { d.SetHeading(3) },
		"bold":         (*richtext.Document).ToggleBold,
		"italic":       (*richtext.Document).ToggleItalic,
		"strike":       (*richtext.Document).ToggleStrikethrough,
		"inline-code":  (*richtext.Document).ToggleCode,
		"bullet-list":  func(d *richtext.Document) { d.ToggleList(richtext.Bullets) },
		"ordered-list": func(d *richtext.Document) { d.ToggleList(richtext.Numbers) },
		"task-list":    func(d *richtext.Document) { d.ToggleList(richtext.Tasks) },
		"quote":        (*richtext.Document).ToggleQuote,
		"code-block":   (*richtext.Document).ToggleCodeBlock,
	}
	codeMods := ui.Cmd
	if runtime.GOOS != "darwin" {
		codeMods |= ui.Shift
	}
	heading := ui.NewMemo(func() int { return summary.Get().heading })
	link := ui.NewMemo(func() bool { return summary.Get().link })
	groups := func() []toolbar.Group {
		l := func(k string) string { return v.text(k) }
		items := []menu.Entry{
			{ID: "heading-0", Label: l("Body"), Icon: icons.Pilcrow(), Selected: levels[0], Shortcut: shortcut("⌥⌘0", "Ctrl+Alt+0", ui.Cmd|ui.Alt, ui.Key0)},
			{ID: "heading-1", Label: l("Heading1"), Icon: icons.Heading1(), Selected: levels[1], Shortcut: shortcut("⌥⌘1", "Ctrl+Alt+1", ui.Cmd|ui.Alt, ui.Key1)},
			{ID: "heading-2", Label: l("Heading2"), Icon: icons.Heading2(), Selected: levels[2], Shortcut: shortcut("⌥⌘2", "Ctrl+Alt+2", ui.Cmd|ui.Alt, ui.Key2)},
			{ID: "heading-3", Label: l("Heading3"), Icon: icons.Heading3(), Selected: levels[3], Shortcut: shortcut("⌥⌘3", "Ctrl+Alt+3", ui.Cmd|ui.Alt, ui.Key3)},
		}
		label, icon := items[0].Label, items[0].Icon
		if n := heading.Get(); n < 0 {
			label = l("Heading")
		} else if n >= 4 && n <= 6 {
			label = "H" + string(rune('0'+n))
			icon = []func() *ui.SVG{icons.Heading4, icons.Heading5, icons.Heading6}[n-4]()
		} else if n > 0 && n < len(items) {
			label, icon = items[n].Label, items[n].Icon
			switch n {
			case 1:
				label = l("Heading1Short")
			case 2:
				label = l("Heading2Short")
			case 3:
				label = l("Heading3Short")
			}
		}
		variant := toolbar.VariantQuiet
		if link.Get() {
			variant = toolbar.VariantSubtle
		}
		return []toolbar.Group{
			{ID: "heading", Label: l("GroupHeading"), Items: []toolbar.Item{
				{ID: "heading-menu", Label: label, Tooltip: l("Heading"), Icon: icon, ShowLabel: heading.Get() <= 0,
					Children: []menu.MenuGroup{{ID: "heading-levels", Items: items}}},
			}},
			{ID: "inline", Label: l("GroupInline"), Items: []toolbar.Item{
				{ID: "bold", Label: l("Bold"), Icon: icons.Bold(), Checked: checks[0], Shortcut: shortcut("⌘B", "Ctrl+B", ui.Cmd, ui.KeyB)},
				{ID: "italic", Label: l("Italic"), Icon: icons.Italic(), Checked: checks[1], Shortcut: shortcut("⌘I", "Ctrl+I", ui.Cmd, ui.KeyI)},
				{ID: "strike", Label: l("Strikethrough"), Icon: icons.Strikethrough(), Checked: checks[2], Shortcut: shortcut("⇧⌘X", "Ctrl+Shift+X", ui.Cmd|ui.Shift, ui.KeyX)},
				{ID: "inline-code", Label: l("InlineCode"), Icon: icons.Code(), Checked: checks[3], Shortcut: shortcut("⌘E", "Ctrl+Shift+E", codeMods, ui.KeyE)},
				{ID: "link", Label: l("Link"), Icon: icons.Link(), Variant: variant, Shortcut: shortcut("⌘K", "Ctrl+K", ui.Cmd, ui.KeyK)},
			}},
			{ID: "blocks", Label: l("GroupBlocks"), Items: []toolbar.Item{
				{ID: "bullet-list", Label: l("BulletList"), Icon: icons.List(), Checked: checks[4], Shortcut: shortcut("⇧⌘8", "Ctrl+Shift+8", ui.Cmd|ui.Shift, ui.Key8)},
				{ID: "ordered-list", Label: l("OrderedList"), Icon: icons.ListOrdered(), Checked: checks[5], Shortcut: shortcut("⇧⌘7", "Ctrl+Shift+7", ui.Cmd|ui.Shift, ui.Key7)},
				{ID: "task-list", Label: l("TaskList"), Icon: icons.ListTodo(), Checked: checks[6], Shortcut: shortcut("⇧⌘L", "Ctrl+Shift+L", ui.Cmd|ui.Shift, ui.KeyL)},
				{ID: "quote", Label: l("Quote"), Icon: icons.Quote(), Checked: checks[7]},
				{ID: "code-block", Label: l("CodeBlock"), Icon: icons.SquareCode(), Checked: checks[8]},
			}},
		}
	}
	blocked := v.guardPress(v.pill)
	toolbar.Toolbar(&v.tools, groups, toolbar.Options{
		Label: v.label("ToolbarLabel"), Size: button.Compact,
		OnAction: func(id string) {
			// Let the toolbar publish its local toggle before correcting it.
			if ctx := v.ctx(); ctx != nil {
				ctx.Post(func() {
					if v.doc == doc && v.State.view == v && v.FormattingOpen() {
						syncChecks(summary.Peek().checked)
					}
				})
			}
			if blocked() || v.doc != doc || !v.FormattingOpen() || v.Mode() != ModeRich || !v.available() || v.readOnlyPeek() {
				return
			}
			if id == "link" {
				v.openLink()
			} else if fn := actions[id]; fn != nil {
				v.edit(fn)
			}
		},
	}).Disabled(func() bool { return v.readOnly() }).Style(s.Width(s.Fill), s.MinWidth(0))
}
