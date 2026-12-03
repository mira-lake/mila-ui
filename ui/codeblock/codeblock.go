package codeblock

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CodeLineRange emphasizes logical lines, numbered from one, inclusively.
// Invalid ranges are ignored. Emphasis is display metadata, not source text.
type CodeLineRange struct{ First, Last int }

// Options configures a read-only code display. Copy is an explicit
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
type Options struct {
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
func CodeBlock(c *ui.Context, s *State, source string, o Options) ui.Element {
	changed := !s.ready || source != s.source
	follow := o.FollowOutput && changed && s.atEnd() && !s.hasSelection()
	prefix := ""
	if o.FollowOutput && changed && s.source != "" && !strings.HasPrefix(source, s.source) {
		// A completion receipt can restore leading lines missed by the stream.
		if before, after, ok := strings.Cut(source, s.source); ok && (strings.HasSuffix(before, "\n") || strings.HasSuffix(before, "\r") && !strings.HasPrefix(s.source, "\n")) && !strings.Contains(after, s.source) {
			prefix = before
		}
	}
	s.setSource(source, len(prefix))
	app, syntax := s.appearance.Resolve(c, o.Style, o.ColorMode, o.Theme)
	t := app.Theme
	tok := app.Tokens()
	s.view.Font.Family, s.view.Font.Size = tok.Typography.MonoFont, tok.Typography.Label
	style := ResolveStyleFor(o.Style, tok.Preset)
	if o.Theme != nil || style != CodeStyleMila {
		// Preserve the local palette's metadata ink alongside the syntax.
		tok.Text.Muted = t.TextMuted
	}
	if s.language != o.Language {
		s.language = o.Language
		s.view.Buffer.SetLanguage(editor.LanguageNamed(o.Language))
	}
	s.view.ReadOnly, s.view.SoftWrap = true, s.Wrap
	s.view.LineNumbers = editor.LineNumbersOff
	if s.LineNumbers {
		s.view.LineNumbers = editor.LineNumbersOn
	}
	s.view.Label = o.Label
	if s.view.Label == "" {
		s.view.Label = o.Title
	}
	if s.view.Label == "" {
		s.view.Label = i18n.Text(c, "codeBlockContent", nil)
	}
	s.view.Placeholder = i18n.Text(c, "codeBlockEmpty", nil)
	height, limit := o.Height, o.MaxHeight
	if !(limit > 0 && limit <= math.MaxFloat32) {
		limit = 320
	}
	autoHeight := !(height > 0 && height <= math.MaxFloat32)
	if autoHeight {
		height = min(max(float32(s.lines)*s.view.Font.Size*s.view.LineHeight+12, 84), max(limit, 84))
		if o.Compact || o.Embedded {
			body := float32(s.lines) * s.view.Font.Size * s.view.LineHeight
			if s.Wrap {
				body = max(body, float32(s.view.LineTop(s.lines)))
			}
			height = min(body+12, limit)
		}
	}
	root := theme.WithAppearance(c, &app, nil).FillWidth().MinWidth(0).Border(theme.BorderWidthBase, tok.Border.Base).Radius(tok.Radius.Card).Clip()
	if o.Compact {
		root.BorderColor(tok.Border.Subtle)
	}
	if o.Embedded {
		root.Radius(tok.Radius.Panel).BorderColor(tok.Border.Hairline)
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
			hunkInk := tok.Accent.Blue.Text
			if s.derivedSyntax == nil || s.derivedBase != syntax || s.derivedDiff != diffLang || s.derivedFocused != focused || s.derivedHunkInk != hunkInk {
				cloned := *syntax
				if diffLang {
					// Keep diff @@ hunk headers in calm cool metadata ink so red stays
					// reserved for deleted lines and failure semantics.
					cloned.Tokens[editor.TokenKeyword].Color = codeReadable(hunkInk, theme.Composite(cloned.ActiveLine, cloned.Background), cloned.Text)
				}
				if !focused {
					// Suppress stray bracket-match outlines while the read-only block
					// does not hold focus (non-zero color with zero alpha avoids
					// editor.Theme's zero-value fallback).
					cloned.MatchingBracket = transparentEditorInk()
				}
				s.derivedSyntax = &cloned
				s.derivedBase = syntax
				s.derivedDiff = diffLang
				s.derivedFocused = focused
				s.derivedHunkInk = hunkInk
			}
			effectiveSyntax = s.derivedSyntax
		}
	}
	s.view.Theme = effectiveSyntax
	contrastSyntax := effectiveSyntax
	if o.Theme != nil && (len(o.Highlights) > 0 || s.pulseActive || s.pendingScrollLine > 0) {
		resolved := codeHighlightPalette(t, effectiveSyntax, theme.TokensOf(c).Surface.Canvas)
		contrastSyntax = &resolved
	}
	pulseBase, pulseLine, pulseStrength := updateCodeHighlights(c, s, o, tok, style, contrastSyntax)
	quietToolbar := o.Embedded && !root.Hovered() && !focused
	root.Children(func() {
		var find ui.Element
		if !o.HideHeader {
			c.Key(s)
			find = codeBlockHeader(c, s, o, tok, o.FollowOutput && !follow && !s.atEnd(), quietToolbar)
		}
		ui.Column(c.Key("body")).FillWidth().MinWidth(0).Hidden(o.Collapsible && s.Collapsed).Children(func() {
			s.hostWidth = root.Bounds().W
			origFind := s.view.RenderFindBar
			s.view.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
				codeBlockFindBarWithWidth(c, bar, f, s.hostWidth)
			}
			view, panels := codechrome.ViewWithPanels(c.Key(s), &s.view)
			s.view.RenderFindBar = origFind
			if (o.Compact || o.Embedded) && autoHeight && panels.FindOpen() {
				// Leave space for the two find rows and a visible matching line.
				height = min(max(height, 104), limit)
			}
			view.FillWidth().MinWidth(0).Height(height)
			if o.Controls && !o.HideHeader {
				panels.Bind(c, &s.view, find, ui.Element{}, ui.Element{})
			}
			if len(s.view.LineBackgrounds) > 0 || pulseLine >= 0 || s.pendingScrollLine > 0 {
				numInk := contrastSyntax.LineNumber
				if o.Theme == nil && style == CodeStyleMila {
					numInk = tok.Accent.Blue.Text
				}
				railColor := tok.Accent.Blue.Mark
				if tok.Mode == theme.AppearanceBlack {
					railColor = tok.Focus.Ring
				}
				paintCodeBlockGutterHighlights(c.Services(), view, s, contrastSyntax.Background, contrastSyntax.Text, numInk, railColor, pulseBase, pulseLine, pulseStrength, panels)
			}
			if s.pendingScrollLine > 0 {
				s.restoreReadingScroll = false
			} else if s.restoreReadingScroll {
				if prefix != "" {
					line := s.view.Buffer.Snapshot().LineOf(s.viewOffset(len(prefix)))
					s.readingScroll += s.view.LineTop(line)
				}
				s.view.SetScrollY(s.readingScroll)
				s.restoreReadingScroll = false
			}
			if follow {
				if s.Wrap {
					// A wrapped last line can be taller than the viewport.
					s.view.SetScrollY(s.view.LineTop(s.lines) - s.view.ViewportHeight())
				} else {
					s.view.ScrollTo(max(0, s.lines-1))
				}
			}
		})
	})
	return root
}

func codeBlockHeader(c *ui.Context, s *State, o Options, tok theme.Tokens, showLatest, quietToolbar bool) (find ui.Element) {
	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center)
	if o.Compact {
		row.MinHeight(26).Padding(1, 5).Gap(4)
	} else if o.Embedded {
		row.MinHeight(28).Padding(2, 8).Gap(6)
	}
	if o.Embedded && !(o.Collapsible && s.Collapsed) {
		row.BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline)
	}
	row.Children(func() {
		if o.Compact {
			compactBlockTitle(c, s, o, tok)
		} else if o.Embedded {
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).MinWidth(0).Grow(1).SingleLine().Ellipsis("…").Clip().Tooltip(o.Title)
			} else {
				ui.Spacer(c)
			}
		} else {
			ui.Icon(c, icons.FileCode()).Size(14, 14).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			if o.Title != "" {
				ui.Text(c, o.Title).FontSize(tok.Typography.Body).FontWeight(500).MinWidth(0).Grow(1).SingleLine().Ellipsis("…").Clip().Tooltip(o.Title)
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
			langSize := tok.Typography.Caption
			if o.Embedded {
				langSize = tok.Typography.Micro
			}
			ui.Text(c, language).FontSize(langSize).TextColor(tok.Text.Muted).MaxWidth(90).MinWidth(0).SingleLine().Ellipsis("…").Clip().Tooltip(language)
		}
		tools := ui.Row(c).Wrap().MinWidth(24).Gap(2).AlignItems(ui.Center)
		tools.Children(func() {
			button := func(key, label string, glyph *ui.SVG, on bool, action func()) ui.Element {
				if o.Compact && o.Title != "" {
					label += " · " + o.Title
				}
				b := codechrome.QuietTool(c.Key(key), label, glyph)
				if on {
					codechrome.StyleActiveTool(c, b, .1)
				} else if quietToolbar && !b.IsDisabled() {
					b.TextColor(tok.Text.Muted)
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
					s.scrollToEnd()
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
				suffix := ""
				if o.Compact && o.Title != "" {
					suffix = " · " + o.Title
				}
				source := struct {
					*State
					revision uint64
				}{s, s.revision}
				b, copyStatus := codechrome.CopyTool(c.Key("copy"), source, s.Source, "codeBlockCopy", "codeBlockCopied", suffix)
				if copyStatus == clipboard.Succeeded {
					codechrome.StyleActiveTool(c, b, .1)
				} else if quietToolbar && copyStatus == clipboard.Idle && !b.IsDisabled() {
					b.TextColor(tok.Text.Muted)
				}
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

func compactBlockTitle(c *ui.Context, s *State, o Options, tok theme.Tokens) {
	if !o.Collapsible {
		ui.Text(c, o.Title).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).Padding(0, 3).SingleLine().Ellipsis("…").Tooltip(o.Title)
		return
	}
	trigger := ui.ButtonBase(c.Key("collapse")).Role(ui.RoleDisclosure).Label(o.Title).Expanded(!s.Collapsed).
		Grow(1).MinWidth(0).MinHeight(24).Padding(0, 3).Gap(4).AlignItems(ui.Center).Justify(ui.Start).Radius(tok.Radius.Small).
		Cursor(ui.CursorPointer).OnClick(func() { s.Collapsed = !s.Collapsed })
	tok.ConfigureFocusRing(trigger, false)
	if !trigger.IsDisabled() {
		if trigger.Pressed() {
			trigger.Background(tok.Action.GhostPressed)
		} else if trigger.Hovered() {
			trigger.Background(tok.Action.GhostHover)
		}
	}
	trigger.Children(func() {
		glyph := icons.ChevronDown()
		if s.Collapsed {
			glyph = icons.ChevronRight()
		}
		ui.Icon(c, glyph).Size(12, 12).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
		ui.Text(c, o.Title).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).MinWidth(0).SingleLine().Ellipsis("…")
	})
}

func codeBlockFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	codeBlockFindBarWithWidth(c, bar, f, 0)
}

func codeBlockFindBarWithWidth(c *ui.Context, bar ui.Element, f *editor.FindBar, hostW float32) {
	codechrome.FindBar(c, bar, f)
	if hostW <= 0 {
		hostW, _ = c.Size()
	}
	t := c.Theme()
	rightInset := float32(14)
	if t != nil && t.ScrollbarStyle.TrackWidth > 0 {
		rightInset = max(rightInset, t.ScrollbarStyle.TrackWidth+4)
	}
	const leftSafe = float32(6)
	const maxPanelW = float32(360)
	panelW := min(maxPanelW, max(float32(0), hostW-2-rightInset-leftSafe))
	bar.Attach(ui.AnchorTopEnd, ui.AnchorTopEnd).
		Margin(0).
		Top(t.Space(1)).
		Width(panelW).
		MaxWidth(panelW)
	if c.Direction() == ui.RightToLeft {
		bar.Left(0).Right(-rightInset)
	} else {
		bar.Left(-rightInset).Right(0)
	}
	theme.TokensOf(c).Shadow.Card.Apply(bar)
}
