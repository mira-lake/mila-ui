package mila

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/icons"
)

// CodeLineRange emphasizes logical lines, numbered from one, inclusively.
// Invalid ranges are ignored. Emphasis is display metadata, not source text.
type CodeLineRange struct{ First, Last int }

// CodeBlockOptions configures a read-only code display. Copy is an explicit
// opt-in original-source action; Actions is a build-scoped host toolbar slot.
// Language is declared by the host; unknown names render as plain text.
// Style and ColorMode scope one block independently of its enclosing window;
// Theme optionally overrides the native code palette and its chrome roles.
type CodeBlockOptions struct {
	Title, Language, Label      string
	Copy, Collapsible, Controls bool
	HideHeader                  bool
	Height, MaxHeight           float32
	Style                       CodeStyle
	ColorMode                   CodeColorMode
	Theme                       *editor.Theme
	Highlights                  []CodeLineRange
	Actions                     func(*ui.Context)
}

// CodeBlock displays exact source through a retained, native read-only editor.
// Give the instance a stable Context key and one state per object/window.
// Height is the body viewport; when zero it estimates short logical content up
// to MaxHeight (320 by default). Wrapped extra rows scroll within that viewport.
func CodeBlock(c *ui.Context, s *CodeBlockState, source string, o CodeBlockOptions) ui.Element {
	s.SetSource(source)
	t, syntax := s.codeAppearance(c.Theme(), o)
	if s.language != o.Language {
		s.language = o.Language
		s.view.Buffer.SetLanguage(editor.LanguageNamed(o.Language))
	}
	s.view.ReadOnly, s.view.SoftWrap = true, s.Wrap
	s.view.LineNumbers = editor.LineNumbersOff
	if s.LineNumbers {
		s.view.LineNumbers = editor.LineNumbersOn
	}
	s.view.Theme = syntax
	s.view.Label = o.Label
	if s.view.Label == "" {
		s.view.Label = o.Title
	}
	if s.view.Label == "" {
		s.view.Label = componentText(c, "codeBlockContent", nil)
	}
	s.view.Placeholder = componentText(c, "codeBlockEmpty", nil)
	shade := t.Accent.Alpha(.09)
	if t.Dark {
		shade = t.Accent.Alpha(.15)
	}
	if !slices.Equal(s.highlights, o.Highlights) || s.highlightLines != s.lines || s.highlightColor != shade {
		s.highlights, s.highlightLines, s.highlightColor = slices.Clone(o.Highlights), s.lines, shade
		s.view.LineBackgrounds = s.view.LineBackgrounds[:0]
		for _, r := range o.Highlights {
			if r.First > 0 && r.Last >= r.First && r.First <= s.lines {
				s.view.LineBackgrounds = append(s.view.LineBackgrounds, editor.LineBackground{First: r.First - 1, Last: min(r.Last, s.lines) - 1, Color: shade})
			}
		}
	}
	height := o.Height
	if height <= 0 {
		cap := o.MaxHeight
		if cap <= 0 {
			cap = 320
		}
		height = min(max(float32(s.lines)*19.5+12, 84), max(cap, 84))
	}
	root := ui.Themed(c, t).FillWidth().MinWidth(0).Border(1, t.Border).Radius(8).Clip().Background(t.Background)
	root.Children(func() {
		if !o.HideHeader {
			c.Key("header")
			codeBlockHeader(c, s, o)
		}
		ui.Column(c.Key("body")).FillWidth().MinWidth(0).Hidden(o.Collapsible && s.Collapsed).Children(func() {
			editor.View(c.Key("code"), &s.view).FillWidth().MinWidth(0).Height(height)
			if s.restoreReadingScroll {
				s.view.SetScrollY(s.readingScroll)
				s.restoreReadingScroll = false
			}
		})
	})
	return root
}

func codeBlockHeader(c *ui.Context, s *CodeBlockState, o CodeBlockOptions) {
	t := c.Theme()
	copyLabel, copiedLabel := componentText(c, "codeBlockCopy", nil), componentText(c, "codeBlockCopied", nil)
	now, services, original := c.Now(), c.Services(), s.source
	copied := s.copiedRevision == s.revision && now.Sub(s.copiedAt) < 2*time.Second
	if copied {
		c.After(2*time.Second - now.Sub(s.copiedAt))
	}
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FileCode()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		if o.Title != "" {
			ui.Text(c, o.Title).FontSize(FontBody).FontWeight(500).MinWidth(0).Grow(1).SingleLine().Ellipsis("…").Clip().Tooltip(o.Title)
		} else {
			ui.Spacer(c)
		}
		language := o.Language
		if l := s.view.Buffer.Language(); l != nil {
			language = l.Name
		}
		if language == "" {
			language = componentText(c, "codeBlockPlain", nil)
		}
		ui.Text(c, language).FontSize(FontCaption).TextColor(t.TextMuted).MaxWidth(90).MinWidth(0).SingleLine().Ellipsis("…").Clip().Tooltip(language)
		ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
			button := func(key, label string, glyph *ui.SVG, on bool, action func()) {
				b := IconButton(c.Key(key), label, glyph, ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus()
				if on {
					b.Background(t.Accent.Alpha(.1)).TextColor(t.Accent)
				}
				b.OnClick(action)
			}
			if o.Controls {
				button("find", componentText(c, "codeBlockFind", nil), icons.Search(), false, func() {
					s.view.Run(editor.Find)
				})
				button("wrap", componentText(c, "codeBlockWrap", nil), icons.WrapText(), s.Wrap, func() { s.Wrap = !s.Wrap })
				button("numbers", componentText(c, "codeBlockNumbers", nil), icons.ListOrdered(), s.LineNumbers, func() { s.LineNumbers = !s.LineNumbers })
			}
			if o.Actions != nil {
				ui.Row(c.Key("host")).Gap(2).Shrink(0).AlignItems(ui.Center).Children(func() { o.Actions(c) })
			}
			if o.Copy {
				label, glyph := copyLabel, icons.Copy()
				if copied {
					label, glyph = copiedLabel, icons.Check()
				}
				button("copy", label, glyph, copied, func() {
					services.WriteClipboard(original)
					s.copiedRevision, s.copiedAt = s.revision, now
				})
			}
			if o.Collapsible {
				key, glyph := "codeBlockCollapse", icons.ChevronUp()
				if s.Collapsed {
					key, glyph = "codeBlockExpand", icons.ChevronDown()
				}
				button("collapse", componentText(c, key, nil), glyph, false, func() { s.Collapsed = !s.Collapsed })
			}
		})
	})
}

// Keep native find bindings and state; only its layout and shared faces adapt.
func codeBlockFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	t := c.Theme()
	bar.Column().Left(6).Right(6).MinWidth(0).MaxWidth(500).Padding(6).Gap(4).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius)
	bar.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			f.QueryInput(StyleInput(c, ui.TextInputBase(c.Key("query"), f.Query())).Height(28).FontSize(13).Padding(0, 6).Grow(1).MinWidth(0).Background(t.Background)).Label(componentText(c, "codeBlockQuery", nil))
			IconButton(c.Key("close"), componentText(c, "codeBlockCloseFind", nil), icons.X(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(f.Close)
		})
		ui.Row(c).FillWidth().MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			toggle := func(key, label, mark string, on *bool) {
				b := StyleButton(c, ui.ToggleBase(c.Key(key), on), ButtonStyle{Variant: Quiet, Size: Small, IconOnly: true}).Size(24, 24).KeepFocus().Label(label).Tooltip(label)
				if *on {
					b.Background(t.Accent.Alpha(.12)).TextColor(t.Accent)
				}
				b.Children(func() { ui.Text(c, mark).FontSize(11).FontWeight(500) }).Center()
			}
			toggle("case", componentText(c, "codeBlockMatchCase", nil), "Aa", f.CaseSensitive())
			toggle("word", componentText(c, "codeBlockWholeWord", nil), "ab", f.WholeWord())
			toggle("regex", componentText(c, "codeBlockRegex", nil), ".*", f.Regexp())
			toggle("selection", componentText(c, "codeBlockInSelection", nil), "[ ]", f.InSelection())
			ui.Text(c, f.Status()).FontSize(FontCaption).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(f.Status()).Role(ui.RoleStatus)
			IconButton(c.Key("previous"), componentText(c, "codeBlockPrevious", nil), icons.ArrowUp(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(f.Previous)
			IconButton(c.Key("next"), componentText(c, "codeBlockNext", nil), icons.ArrowDown(), ButtonStyle{Variant: Quiet, Size: Small}).Size(24, 24).KeepFocus().OnClick(f.Next)
		})
	})
}
