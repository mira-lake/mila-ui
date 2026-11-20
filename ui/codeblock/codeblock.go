package codeblock

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"strings"
	"time"
)

// CodeLineRange emphasizes logical lines, numbered from one, inclusively.
// Invalid ranges are ignored. Emphasis is display metadata, not source text.
type CodeLineRange struct{ First, Last int }

// CodeBlockOptions configures a read-only code display. Copy is an explicit
// opt-in original-source action; Actions is a build-scoped host toolbar slot.
// Language is declared by the host; unknown names render as plain text.
// Style and ColorMode scope one block independently of its enclosing window;
// Theme optionally overrides the native code palette and its chrome roles.
// Compact shows a short header with the title, an optional leading disclosure,
// and soft wrap. Controls adds native find and line numbers in both layouts.
// Short compact snapshots use a content-sized viewport.
// Embedded adapts the block for placement inside an enclosing card: it softens
// the outer border, scales the header below the host row, and sizes short
// snapshots to their content while keeping standard button roles intact.
type CodeBlockOptions struct {
	Title, Language, Label      string
	Copy, Collapsible, Controls bool
	HideHeader, Compact         bool
	Embedded                    bool
	// FollowOutput follows incoming snapshots while the reader is at the end.
	// Scrolling back or selecting text pauses following. The header then
	// offers a jump to the latest output.
	FollowOutput      bool
	Height, MaxHeight float32
	Style             CodeStyle
	ColorMode         CodeColorMode
	Theme             *editor.Theme
	Highlights        []CodeLineRange
	Actions           func(*ui.Context)
}

// CodeBlock displays exact source through a retained, native read-only editor.
// Give the instance a stable Context key and one state per object/window.
// Height is the body viewport; when zero it estimates short logical content up
// to MaxHeight (320 by default). Wrapped extra rows scroll within that viewport.
func CodeBlock(c *ui.Context, s *CodeBlockState, source string, o CodeBlockOptions) ui.Element {
	changed := !s.ready || source != s.source
	follow := o.FollowOutput && changed && s.atEnd() && !s.hasSelection()
	prefix := ""
	if o.FollowOutput && changed && s.source != "" && !strings.HasPrefix(source, s.source) {
		// A completion receipt can restore leading lines missed by the stream.
		if before, after, ok := strings.Cut(source, s.source); ok && strings.HasSuffix(before, "\n") && !strings.Contains(after, s.source) {
			prefix = before
		}
	}
	s.setSource(source, len(prefix))
	t, syntax := s.appearance.Resolve(c.Theme(), o.Style, o.ColorMode, o.Theme)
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
		s.view.Label = i18n.Text(c, "codeBlockContent", nil)
	}
	s.view.Placeholder = i18n.Text(c, "codeBlockEmpty", nil)
	shade := t.Accent.Alpha(.09)
	if t.Dark {
		shade = t.Accent.Alpha(.15)
	}
	markLines := len(o.Highlights) > 0 && o.Theme == nil && ResolveStyle(o.Style) == CodeStyleMila &&
		o.ColorMode != CodeColorDark && o.ColorMode != CodeColorLight && theme.ModeOf(c.Theme()) == theme.AppearanceBlack
	if markLines {
		shade = t.Focus
	}
	if !slices.Equal(s.highlights, o.Highlights) || s.highlightLines != s.lines || s.highlightColor != shade || s.highlightMarks != markLines {
		s.highlights, s.highlightLines, s.highlightColor = slices.Clone(o.Highlights), s.lines, shade
		s.view.LineBackgrounds = s.view.LineBackgrounds[:0]
		if markLines || s.highlightMarks {
			s.view.GutterMarks = s.view.GutterMarks[:0]
		}
		s.highlightMarks = markLines
		for _, r := range o.Highlights {
			if r.First > 0 && r.Last >= r.First && r.First <= s.lines {
				first, last := r.First-1, min(r.Last, s.lines)-1
				if markLines {
					for line := first; line <= last; line++ {
						s.view.GutterMarks = append(s.view.GutterMarks, editor.GutterMark{Line: line, Color: shade})
					}
				} else {
					s.view.LineBackgrounds = append(s.view.LineBackgrounds, editor.LineBackground{First: first, Last: last, Color: shade})
				}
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
		if o.Compact || o.Embedded {
			body := float32(s.lines) * 19.5
			if s.Wrap {
				body = max(body, float32(s.view.LineTop(s.lines)))
			}
			height = min(body+12, cap)
		}
	}
	root := ui.Themed(c, t).FillWidth().MinWidth(0).Border(1, t.Border).Radius(8).Clip()
	if o.Compact {
		root.Radius(5).Border(1, t.Border.Alpha(.64))
	}
	if o.Embedded {
		parent := c.Theme()
		oledBlack := parent.Dark && parent.Background.R <= 12 && parent.Background.G <= 12 && parent.Background.B <= 12
		edge := t.Border.Alpha(.24)
		if oledBlack {
			edge = t.Border.Alpha(.34)
		} else if t.Dark {
			edge = t.Border.Alpha(.18)
		}
		root.Radius(6).Border(1, edge)
	}
	focused := root.FocusWithin()
	effectiveSyntax := syntax
	if o.Theme == nil {
		diffLang := strings.EqualFold(o.Language, "diff")
		if !diffLang {
			if l := s.view.Buffer.Language(); l != nil && strings.EqualFold(l.Name, "diff") {
				diffLang = true
			}
		}
		if diffLang || !focused {
			if s.derivedSyntax == nil || s.derivedBase != syntax || s.derivedDiff != diffLang || s.derivedFocused != focused || s.derivedFocusColor != t.Focus {
				cloned := *syntax
				if diffLang {
					// Keep diff @@ hunk headers in calm cool metadata ink so red stays
					// reserved for deleted lines and failure semantics.
					cloned.Tokens[editor.TokenKeyword].Color = t.Focus.Mix(t.TextMuted, .18)
				}
				if !focused {
					// Suppress stray bracket-match outlines while the read-only block
					// does not hold focus (non-zero color with zero alpha avoids
					// editor.Theme's zero-value fallback).
					cloned.MatchingBracket = ui.Color{R: 1}
				}
				s.derivedSyntax = &cloned
				s.derivedBase = syntax
				s.derivedDiff = diffLang
				s.derivedFocused = focused
				s.derivedFocusColor = t.Focus
			}
			effectiveSyntax = s.derivedSyntax
		}
	}
	s.view.Theme = effectiveSyntax
	quietToolbar := o.Embedded && !root.Hovered() && !focused
	root.Children(func() {
		var find ui.Element
		if !o.HideHeader {
			c.Key("header")
			find = codeBlockHeader(c, s, o, o.FollowOutput && !follow && !s.atEnd(), quietToolbar)
		}
		ui.Column(c.Key("body")).FillWidth().MinWidth(0).Hidden(o.Collapsible && s.Collapsed).Children(func() {
			if o.Controls && !o.HideHeader {
				view, panels := codechrome.ViewWithPanels(c.Key("code"), &s.view)
				if (o.Compact || o.Embedded) && o.Height <= 0 && panels.FindOpen() {
					// Leave space for the two find rows and a visible matching line.
					height = max(height, 104)
					if o.MaxHeight > 0 {
						height = min(height, o.MaxHeight)
					}
				}
				view.FillWidth().MinWidth(0).Height(height)
				panels.Bind(c, &s.view, find, ui.Element{}, ui.Element{})
			} else {
				editor.View(c.Key("code"), &s.view).FillWidth().MinWidth(0).Height(height)
			}
			if s.restoreReadingScroll {
				if prefix != "" {
					s.readingScroll += s.view.LineTop(strings.Count(prefix, "\n"))
				}
				s.view.SetScrollY(s.readingScroll)
				s.restoreReadingScroll = false
			}
			if follow {
				s.view.ScrollTo(s.lines)
			}
		})
	})
	return root
}

func codeBlockHeader(c *ui.Context, s *CodeBlockState, o CodeBlockOptions, showLatest, quietToolbar bool) (find ui.Element) {
	t := c.Theme()
	copyLabel, copiedLabel := i18n.Text(c, "codeBlockCopy", nil), i18n.Text(c, "codeBlockCopied", nil)
	now, services, original := c.Now(), c.Services(), s.source
	copied := s.copiedRevision == s.revision && now.Sub(s.copiedAt) < 2*time.Second
	if copied {
		c.After(2*time.Second - now.Sub(s.copiedAt))
	}
	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center)
	if o.Compact {
		row.MinHeight(26).Padding(1, 5).Gap(4)
	} else if o.Embedded {
		row.MinHeight(28).Padding(2, 8).Gap(6)
	}
	if o.Embedded && !(o.Collapsible && s.Collapsed) {
		row.BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.20))
	}
	row.Children(func() {
		if o.Compact {
			compactBlockTitle(c, s, o)
		} else if o.Embedded {
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(theme.FontCaption).FontWeight(500).TextColor(t.TextMuted).MinWidth(0).Grow(1).SingleLine().Ellipsis("…").Clip().Tooltip(o.Title)
			} else {
				ui.Spacer(c)
			}
		} else {
			ui.Icon(c, icons.FileCode()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(theme.FontBody).FontWeight(500).MinWidth(0).Grow(1).SingleLine().Ellipsis("…").Clip().Tooltip(o.Title)
			} else {
				ui.Spacer(c)
			}
		}
		if !o.Compact || (o.Controls && s.view.Buffer.Language() != nil) {
			language := o.Language
			if l := s.view.Buffer.Language(); l != nil {
				language = l.Name
			}
			if language == "" {
				language = i18n.Text(c, "codeBlockPlain", nil)
			}
			langSize, langInk := theme.FontCaption, t.TextMuted
			if o.Embedded {
				langSize, langInk = 11, t.TextMuted.Alpha(.78)
			}
			ui.Text(c, language).FontSize(langSize).TextColor(langInk).MaxWidth(90).MinWidth(0).SingleLine().Ellipsis("…").Clip().Tooltip(language)
		}
		tools := ui.Row(c).Shrink(0).Gap(2).AlignItems(ui.Center)
		if quietToolbar && !copied {
			tools.Opacity(.42)
		}
		tools.Children(func() {
			button := func(key, label string, glyph *ui.SVG, on bool, action func()) ui.Element {
				if o.Compact && o.Title != "" {
					label += " · " + o.Title
				}
				b := buttonpkg.IconButton(c.Key(key), label, glyph, buttonpkg.ButtonStyle{Variant: buttonpkg.Quiet, Size: buttonpkg.Small}).Size(24, 24).KeepFocus()
				if on {
					codechrome.StyleActiveTool(c, b, .1)
				}
				b.OnClick(action)
				return b
			}
			if o.Controls {
				find = button("find", i18n.Text(c, "codeBlockFind", nil), icons.Search(), false, nil).Disabled(o.Collapsible && s.Collapsed)
			}
			if showLatest {
				label := i18n.Text(c, "codeBlockLatest", nil)
				button("latest", label, icons.ArrowDownToLine(), false, func() {
					end := s.view.Buffer.Len()
					s.view.Select(end, end)
					s.ScrollTo(s.lines)
				}).Tooltip(label)
			}
			if o.Compact || o.Controls {
				wrap := button("wrap", i18n.Text(c, "codeBlockWrap", nil), icons.WrapText(), s.Wrap, func() { s.Wrap = !s.Wrap })
				if o.Compact {
					wrap.Role(ui.RoleCheckBox).Checked(s.Wrap)
				}
			}
			if o.Controls {
				numbers := button("numbers", i18n.Text(c, "codeBlockNumbers", nil), icons.ListOrdered(), s.LineNumbers, func() { s.LineNumbers = !s.LineNumbers })
				if o.Compact {
					numbers.Role(ui.RoleCheckBox).Checked(s.LineNumbers)
				}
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
			if o.Collapsible && !o.Compact {
				key, glyph := "codeBlockCollapse", icons.ChevronUp()
				if s.Collapsed {
					key, glyph = "codeBlockExpand", icons.ChevronDown()
				}
				button("collapse", i18n.Text(c, key, nil), glyph, false, func() { s.Collapsed = !s.Collapsed })
			}
		})
	})
	return find
}

func compactBlockTitle(c *ui.Context, s *CodeBlockState, o CodeBlockOptions) {
	t := c.Theme()
	if !o.Collapsible {
		ui.Text(c, o.Title).FontSize(12).FontWeight(500).TextColor(t.TextMuted).Grow(1).MinWidth(0).Padding(0, 3).SingleLine().Ellipsis("…").Tooltip(o.Title)
		return
	}
	trigger := ui.ButtonBase(c.Key("collapse")).Role(ui.RoleDisclosure).Label(o.Title).Expanded(!s.Collapsed).
		Grow(1).MinWidth(0).MinHeight(24).Padding(0, 3).Gap(4).AlignItems(ui.Center).Justify(ui.Start).Radius(3).
		Cursor(ui.CursorPointer).OnClick(func() { s.Collapsed = !s.Collapsed })
	if trigger.Hovered() {
		trigger.Background(t.Text.Alpha(.04))
	}
	trigger.Children(func() {
		glyph := icons.ChevronDown()
		if s.Collapsed {
			glyph = icons.ChevronRight()
		}
		ui.Icon(c, glyph).Size(12, 12).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
		ui.Text(c, o.Title).FontSize(12).FontWeight(500).TextColor(t.TextMuted).MinWidth(0).SingleLine().Ellipsis("…")
	})
}
