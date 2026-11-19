package markdown

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

// MarkdownState belongs to one mounted reader/window. Native retains host link,
// image, extension and block callbacks. Do not copy this state after first use.
// The parser, selection and code caches stay in the keyed native view.
type MarkdownState struct {
	find         readerFind
	Native       markdown.Options
	Scroll       ui.ScrollState
	key          markdownStyleKey
	face         *ui.Theme
	theme        *markdown.Theme
	code         codeblock.AppearanceState
	outline      outlineState
	copyCode     bool
	copiedSource string
	copiedAt     time.Time
}

// MarkdownReaderOptions controls presentation, not transport or persistence.
// Streaming means more source may arrive; Revealed never confirms host completion.
// Paused flushes available text without reveal animation, preserving streaming
// syntax. Set it while a retained reader is hidden; it does not cancel host work.
// Theme is an optional native-theme snapshot; its zero fields use native defaults.
type MarkdownReaderOptions struct {
	Title, Label                                                  string
	Height, BodySize                                              float32
	Style                                                         codeblock.CodeStyle
	ColorMode                                                     codeblock.CodeColorMode
	Theme                                                         *markdown.Theme
	Streaming, Paused, Controls, CopySource, CopyCode, HideHeader bool
	TrackHeadings                                                 bool
	// Find enables literal visible-text search when FindAvailable reports true.
	Find    bool
	Actions func(*ui.Context)
}

type markdownStyleKey struct {
	window    ui.Theme
	style     codeblock.CodeStyle
	mode      codeblock.CodeColorMode
	body      float32
	custom    markdown.Theme
	hasCustom bool
}

// MarkdownReader composes the original native Markdown view and its code Body,
// keeping selection continuous across prose, lists, tables and code. Source is
// never formatted or rewritten. Host callbacks remain on Native; this component
// owns Native.Theme and installs a fence face only when CodeBlock is nil.
// Return is the current-build native Markdown element, for markdown.Revealed,
// source mapping and selection queries, not the surrounding frame. Keep a stable
// key, and independent state for catalog/module/detail owners.
func MarkdownReader(c *ui.Context, s *MarkdownState, source string, o MarkdownReaderOptions) ui.Element {
	enabledFind := o.Find && FindAvailable() && !o.Streaming && !o.Paused && !c.WindowHidden()
	s.findCommands(c, enabledFind)
	s.configureFind(enabledFind)
	s.expireCopiedSource(source, o.CopySource, c.Now())
	if o.TrackHeadings {
		if s.outline.source != source {
			s.outline = outlineState{source: source, revision: outlineRevision(source)}
			c.AnimationFrame()
		}
		s.outline.cursor = 0
		original := s.Native.Block
		s.Native.Block = func(c *ui.Context, d *parser.Document, i int) bool {
			s.outline.trackHeading(c, d, i)
			if original != nil {
				return original(c, d, i)
			}
			return false
		}
		defer func() { s.Native.Block = original }()
	}
	s.presentation(c.Theme(), o)
	s.Native.Theme = s.theme
	s.copyCode = o.CopyCode
	if s.Native.CodeBlock == nil {
		s.Native.CodeBlock = s.fence
	}
	// Reveal is a caller-owned configuration, never copied with the Options map.
	reveal := s.Native.Reveal
	soft := readerReveal(reveal, s.face.Dark)
	s.Native.Reveal = &soft
	if o.Paused || c.WindowHidden() || c.Preferences().ReduceMotion {
		s.Native.Reveal = &markdownStillReveal
	}
	defer func() { s.Native.Reveal = reveal }()
	root := ui.Themed(c, s.face).FillWidth().MinWidth(0).Background(ui.Transparent).Bind(&s.find.scope)
	if o.ColorMode == codeblock.CodeColorLight || o.ColorMode == codeblock.CodeColorDark {
		root.Background(s.face.Background).Radius(8)
	}
	var view ui.Element
	root.Children(func() {
		if !o.HideHeader && (o.Title != "" || o.Controls || o.CopySource || enabledFind || o.Actions != nil) {
			markdownReaderHeader(c, s, source, o)
		}
		var findSlot ui.Element
		if enabledFind && s.find.open {
			findSlot = ui.Column(c.Key("find-slot")).FillWidth().MinWidth(0).Padding(0, 0, 8)
		}
		body := func() {
			if o.Streaming {
				view = markdown.Stream(c.Key("markdown"), source, &s.Native)
			} else {
				view = markdown.View(c.Key("markdown"), source, &s.Native)
			}
			view.FillWidth().MinWidth(0)
			if o.TrackHeadings {
				view.Bind(&s.outline.root)
				r := view.Bounds()
				if r != s.outline.signature {
					s.outline.signature = r
					c.AnimationFrame()
				}
			}
			if s.find.returnFocus && !o.Paused && !c.WindowHidden() {
				s.find.native.focusReading(view)
				s.find.returnFocus = false
			}

			if o.Label != "" {
				view.Label(o.Label)
			}
		}
		if o.Height > 0 {
			ui.Scroll(c.Key("viewport")).TrackScroll(&s.Scroll).FillWidth().MinWidth(0).Height(o.Height).KeepScrollbars(true).ObserveInput(s.outlineInput).HandleInput(func(ev ui.InputEvent) bool { s.outlineInput(ev); return false }).Children(body)
		} else {
			ui.Column(c.Key("viewport")).FillWidth().MinWidth(0).Children(body)
		}
		if findSlot.Valid() {
			findSlot.Children(func() { s.findBar(c) })
		}
	})
	if o.TrackHeadings {
		s.outline.finishMarkers()
		afterReaderLayout(c, s)
	}
	return view
}

var markdownStillReveal = markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}

func (s *MarkdownState) expireCopiedSource(source string, enabled bool, now time.Time) {
	if enabled && !s.copiedAt.IsZero() && s.copiedSource == source && now.Sub(s.copiedAt) < 2*time.Second {
		return
	}
	s.copiedSource, s.copiedAt = "", time.Time{}
}

func markdownReaderHeader(c *ui.Context, s *MarkdownState, source string, o MarkdownReaderOptions) {
	t, now, services := c.Theme(), c.Now(), c.Services()
	ui.Row(c.Key("header")).FillWidth().MinWidth(0).MinHeight(32).Padding(0, 0, 16).Gap(6).AlignItems(ui.Center).Children(func() {
		if o.Title != "" {
			ui.Icon(c, icons.FileText()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			ui.Text(c, o.Title).FontSize(theme.FontCaption).FontWeight(500).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Title)
		} else {
			ui.Spacer(c)
		}
		if o.Actions != nil {
			ui.Row(c.Key("host")).Gap(4).Children(func() { o.Actions(c) })
		}
		if o.Find && FindAvailable() && !o.Streaming && !o.Paused && !c.WindowHidden() {
			button.IconButton(c.Key("find-document"), i18n.Text(c, "markdownFind", nil), icons.Search(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Checked(s.find.open).OnClick(func() {
				s.find.open = !s.find.open
				if s.find.open {
					s.find.input.Focus(c)
				} else {
					s.find.returnFocus = true
				}
			})
		}
		if o.Controls {
			b := button.IconButton(c.Key("wrap"), i18n.Text(c, "markdownWrapCode", nil), icons.WrapText(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Checked(s.Native.WrapCode)
			if s.Native.WrapCode {
				b.Background(t.Accent.Alpha(.1)).TextColor(t.Accent)
			}
			b.OnClick(func() { s.Native.WrapCode = !s.Native.WrapCode })
		}
		if o.CopySource {
			copied := !s.copiedAt.IsZero() && s.copiedSource == source && now.Sub(s.copiedAt) < 2*time.Second
			key, glyph := "markdownCopySource", icons.Copy()
			if copied {
				key, glyph = "markdownCopiedSource", icons.Check()
				c.After(2*time.Second - now.Sub(s.copiedAt))
			}
			button.IconButton(c.Key("copy-source"), i18n.Text(c, key, nil), glyph, button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().OnClick(func() { services.WriteClipboard(source); s.copiedSource, s.copiedAt = source, now })
		}
	})
}

func (s *MarkdownState) presentation(parent *ui.Theme, o MarkdownReaderOptions) {
	body := o.BodySize
	if body <= 0 {
		body = theme.FontBody
	}
	key := markdownStyleKey{window: *parent, style: codeblock.ResolveStyle(o.Style), mode: o.ColorMode, body: body}
	if o.Theme != nil {
		key.custom, key.hasCustom = *o.Theme, true
	}
	if s.theme != nil && key == s.key {
		return
	}
	codeFace, syntax := s.code.Resolve(parent, o.Style, o.ColorMode, nil)
	face := codeFaceForMarkdown(parent, codeFace.Dark)
	th := markdown.DefaultTheme(face)
	applyReadingTypography(th, body)
	th.CodeBlockBackground, th.CodeBlockBorder, th.CodeBlockRadius, th.CodeBlockPadding = syntax.Background, codeFace.Border, 8, 12/theme.FontBody
	th.CodeColors = syntax
	th.CodeBackground = face.Text.Alpha(.07)
	th.TableHeader = face.Surface
	if o.Theme != nil {
		*th = *o.Theme
		if th.FontSize <= 0 {
			th.FontSize = body
		}
		if th.CodeColors == nil {
			th.CodeColors = syntax
		}
		// The native view fills other zero theme values. Fence chrome uses
		// these same explicit defaults, not transparent zero colors.
		if th.CodeBlockBackground == (ui.Color{}) {
			th.CodeBlockBackground = syntax.Background
		}
		if th.CodeBlockBorder == (ui.Color{}) {
			th.CodeBlockBorder = codeFace.Border
		}
		if th.CodeBlockRadius <= 0 {
			th.CodeBlockRadius = 8
		}
	}
	s.key, s.face, s.theme = key, face, th
}
func codeFaceForMarkdown(parent *ui.Theme, dark bool) *ui.Theme {
	face := codeblock.ApplyFace(parent, codeblock.CodeStyleMila, dark)
	face.Background = parent.Background
	if parent.Dark != dark {
		face.Background = theme.Theme(dark).Background
	}
	return face
}
func (s *MarkdownState) fence(c *ui.Context, b *markdown.CodeBlockView) {
	th := s.theme
	ui.Column(c).Role(ui.RoleGroup).Label("Code, "+b.Language).FillWidth().MinWidth(0).Background(th.CodeBlockBackground).Border(1, th.CodeBlockBorder).Radius(th.CodeBlockRadius).Clip().Children(func() {
		if b.Language != "" || s.copyCode {
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(28).Padding(2, 12, 0).Gap(6).AlignItems(ui.Center).Children(func() {
				label := b.Language
				if label == "" {
					label = i18n.Text(c, "codeBlockPlain", nil)
				}
				ui.Text(c, label).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Unselectable().Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				if s.copyCode {
					b.CopyButton(c).KeepFocus()
				}
			})
		}
		b.Body(c)
	})
}
