package searchresults

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Preview describes the currently selected version-bound hit. Reveal changes
// once per explicit choice or adopted batch, never per frame. Active is false
// while the reader is hidden. Retain native reader states and consume Reveal
// once when Active; use Result.Match, never snippet indices, to locate source.
type Preview struct {
	Result Result
	Reveal uint64
	Active bool
	Height float32
}

// Options composes a persistent search workspace. Width is the actual available
// parent content width in DIPs (as for split.SplitLayout), not the window width.
// Below 700 DIPs, selection enters the reader and Back returns to the list.
// Height defaults to 460. Preview builds synchronously, including while hidden,
// under a stable key; return the native reader for focus and do not start I/O.
// OnSearch runs only on submission,
// after Begin; OnOpen is an explicit intent for the original versioned hit.
// A nil OnOpen leaves opening disabled. ReduceMotion suppresses local fades.
type Options struct {
	Width, Height float32
	ReduceMotion  bool
	// IconTint scales the semantic color concentration of result and reader
	// file type icons from 0% neutral monochrome to 100% vivid semantic tint.
	// The zero value uses theme.DefaultTintPercent (40%).
	IconTint theme.Tint
	OnSearch func(Request)
	OnOpen   func(Result)
	Preview  func(Preview) ui.Element
}

const (
	panelBorder       = 1
	searchBarHeight   = 48
	statusBarHeight   = 34
	readerToolsHeight = 40
	readerPadding     = 8
)

type panelView struct {
	s           *State
	options     Options
	tokens      theme.Tokens
	iconPalette icons.FileTypePalette
	text        func(string) string
	narrow      bool
	divider     ui.Color
}

// Panel builds a query editor, native virtual list and retained preview slot.
// Use one State and stable key per original window. Native list arrows/Home/End
// choose without opening; Enter enters preview; Alt+Enter explicitly opens.
// Escape in results returns to input; Escape in preview returns to results.
// Shortcuts are scoped to their region and do not capture other editors' keys.
func Panel(c *ui.Context, s *State, o Options) ui.Element {
	if s == nil {
		panic("searchresults: Panel requires a non-nil *State")
	}
	t := c.Theme()
	tok := theme.TokensOf(c)
	text := func(key string) string { return i18n.Text(c, "searchResults"+key, nil) }
	height := o.Height
	if !(height > 0 && height <= math.MaxFloat32) {
		height = 460
	}
	width := o.Width
	if !(width > 0 && width <= math.MaxFloat32) {
		width = 0
	}
	narrow := width < 700
	footerHeight := float32(32)
	if width < 400 {
		// Reserve space for two hint rows through focus changes.
		footerHeight = 52
	}
	previewHeight := height - 2*panelBorder - searchBarHeight - readerToolsHeight - 2*readerPadding - footerHeight
	if narrow {
		previewHeight -= statusBarHeight
	}
	black := tok.Mode == theme.AppearanceBlack
	panelBg := tok.Surface.Overlay
	listBg := tok.Surface.Canvas
	if tok.Mode == theme.AppearanceDark {
		listBg = tok.Surface.Inset
	}
	frameBorder, dividerColor := tok.Border.Subtle, tok.Border.Hairline
	if black || tok.HighContrast {
		frameBorder, dividerColor = tok.Border.Base, tok.Border.Base
	}

	panel := panelView{
		s:           s,
		options:     o,
		tokens:      tok,
		iconPalette: icons.NewFileTypePalette(tok, tok.Text.Muted),
		text:        text,
		narrow:      narrow,
		divider:     dividerColor,
	}
	root := ui.Column(c).Width(width).MaxWidthPercent(100).Height(height).MinWidth(0).
		Background(panelBg).Border(panelBorder, frameBorder).Radius(tok.Radius.Panel).Clip()
	submit := func() {
		if o.OnSearch != nil {
			o.OnSearch(s.Begin(s.Query))
		}
	}
	enter := func() {
		s.preview = true
		s.focusReader = true
	}
	back := func() {
		s.preview = false
		s.focusReader = false
		if _, ok := s.Selected(); ok {
			s.list.Handle.Focus(c)
		} else {
			s.input.Focus(c)
		}
	}
	root.Children(func() {
		ui.Row(c.Key("search-bar")).FillWidth().Height(searchBarHeight).Shrink(0).Padding(6, 12).Gap(8).AlignItems(ui.Center).
			Background(panelBg).BorderWidth(0, 0, 1, 0).BorderColor(dividerColor).Children(func() {
			ui.Icon(c, icons.Search()).Size(16, 16).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			var query ui.Element
			ui.Column(c.Key("query-slot")).Grow(1).MinWidth(0).Children(func() {
				query = input.Input(c.Key("query"), &s.Query, input.Options{
					Appearance:  input.Borderless,
					Size:        button.Medium,
					Label:       text("Query"),
					Placeholder: text("Placeholder"),
				}).Bind(&s.input)
			})
			submitVariant := button.Quiet
			if s.Query != s.ran && o.OnSearch != nil {
				submitVariant = button.Primary
			}
			c.Key("submit")
			search := button.Button(c, text("Search"), button.Options{Style: button.Style{Variant: submitVariant, Size: button.Small}}).Disabled(o.OnSearch == nil)
			bindQuery(query, search, submit, func() {
				if _, ok := s.Selected(); ok {
					back()
				}
			})
		})
		s.observeQuery()
		readerFocused := s.reader.FocusWithin(c)
		if narrow && !s.narrow {
			s.preview = readerFocused
		}
		s.narrow = narrow
		if _, ok := s.Selected(); !ok {
			s.preview = false
			s.focusReader = false
			if readerFocused || s.list.Handle.FocusWithin(c) {
				s.input.Focus(c)
			}
		}
		status := text("Ready")
		if s.ran != "" {
			status = fmt.Sprintf(text("Count"), len(s.results), s.ran)
		}
		if !s.loading && !s.complete && s.ran != "" {
			status = fmt.Sprintf(text("Partial"), len(s.results), s.ran)
		}
		if s.loading {
			status = fmt.Sprintf(text("Searching"), s.ran)
			if len(s.results) > 0 {
				status = fmt.Sprintf(text("Loading"), len(s.results), s.ran)
			}
		}
		if s.failure != "" {
			status = s.failure
		}
		if s.Query != s.ran {
			status = fmt.Sprintf(text("Edited"), s.ran)
		}
		statusBar := func() {
			ui.Row(c.Key("status-bar")).FillWidth().Height(statusBarHeight).Shrink(0).Padding(0, 12).Gap(6).AlignItems(ui.Center).
				Background(listBg).BorderWidth(0, 0, 1, 0).BorderColor(dividerColor).Children(func() {
				if s.loading {
					spinner.Spinner(c.Key("loading-spinner"), spinner.Options{Size: spinner.XSmall, ReduceMotion: o.ReduceMotion}).AccessHidden(true)
				}
				ui.Text(c.Key("status"), status).Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Tooltip(status).Role(ui.RoleStatus)
			})
		}
		if narrow {
			statusBar()
		}
		ui.Row(c.Key("body")).FillWidth().Grow(1).MinHeight(0).Children(func() {
			neutral := *t
			// The native list owns selection and focus. Its result buttons
			// paint the selected face so the wash is composited only once.
			neutral.Accent, neutral.InactiveAccent, neutral.AccentText = listBg, listBg, tok.Selection.Text
			neutral.SurfaceHover, neutral.SurfacePressed = tok.Surface.Hover, tok.Surface.Pressed
			if black {
				neutral.SurfaceHover = tok.Surface.Canvas
			}
			left := ui.Themed(c.Key("matches"), &neutral).Column().MinWidth(0).FillHeight().Background(listBg).Clip().Hidden(narrow && s.preview)
			if narrow {
				left.Grow(1)
			} else {
				left.Width(width*.40).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(dividerColor)
			}
			FadePreview(c, left, s.batch, o.ReduceMotion)
			var list ui.Element
			left.Children(func() {
				if !narrow {
					statusBar()
				}
				if len(s.results) == 0 {
					panel.empty(c, submit)
				}
				list = panel.matches(c, t, enter)
			})
			panel.reader(c, root, list, previewHeight, enter, back)
		})
		ui.Row(c.Key("keys")).Height(footerHeight).Shrink(0).FillWidth().Padding(0, 12).GapX(14).GapY(4).
			AlignItems(ui.Center).AlignContent(ui.Center).Wrap().Background(listBg).BorderWidth(1, 0, 0, 0).BorderColor(dividerColor).Clip().Children(func() {
			if _, ok := s.Selected(); !ok {
				if o.OnSearch != nil {
					keyHint(c.Key("search"), tok.Text.Muted, text("Search"), "Enter")
				}
				return
			}
			if (narrow && s.preview) || readerFocused {
				keyHint(c.Key("back"), tok.Text.Muted, text("HintBack"), "Esc")
			} else {
				keyHint(c.Key("results"), tok.Text.Muted, text("HintResults"), "↓")
				keyHint(c.Key("browse"), tok.Text.Muted, text("HintBrowse"), "↑", "↓")
				keyHint(c.Key("preview"), tok.Text.Muted, text("HintPreview"), "Enter")
			}
			if o.OnOpen != nil {
				keyHint(c.Key("open"), tok.Text.Muted, text("HintOpen"), "Alt+Enter")
			}
		})
	})
	return root
}

// Keep the focus identity of a toolbar button while binding its pointer click
// to the selection shown on press. Keyboard and accessibility clicks have no
// pointer release and use the selection shown by the button.
func onSelectionClick(b ui.Element, target selectionKey, click func()) {
	type press struct {
		origin   selectionKey
		released bool
	}
	p := ui.Local(b, "selection-press", func() press { return press{} })
	b.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				*p = press{origin: target}
			case ui.InputPointerUp:
				if ev.Canceled {
					*p = press{}
				} else {
					p.released = true
				}
			}
		}
		return false
	})
	matches := !p.released || p.origin == target
	if p.released {
		// Native release can wait for a pass that consumes pointer motion.
		if _, held := b.PressedButton(); !held {
			*p = press{}
		}
	}
	b.OnClick(func() {
		if matches {
			click()
		}
	})
}

func keyHint(c *ui.Context, muted ui.Color, label string, keys ...string) {
	ui.Row(c).MaxWidthPercent(100).MinWidth(0).Shrink(0).Gap(5).AlignItems(ui.Center).
		Role(ui.RoleGroup).Label(strings.Join(keys, " ") + " " + label).Children(func() {
		for i, key := range keys {
			shortcut.Kbd(c.Key(i), key, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
		}
		ui.Text(c, label).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(muted).SingleLine().Ellipsis("…").AccessHidden(true)
	})
}

func rich(c *ui.Context, text string, ranges []Range, bg, fg ui.Color) ui.Element {
	spans := make([]ui.Span, 0, len(ranges)*2+1)
	at := 0
	for _, r := range ranges {
		if r.End <= r.Start {
			continue
		}
		if r.Start > at {
			spans = append(spans, ui.Span{Text: text[at:r.Start]})
		}
		spans = append(spans, ui.Span{Text: text[r.Start:r.End], Background: bg, Color: fg})
		at = r.End
	}
	if at < len(text) {
		spans = append(spans, ui.Span{Text: text[at:]})
	}
	return ui.RichText(c, spans...)
}

// FadePreview applies a finite paint-only fade to host preview content. Call on
// the current-build element, keyed by stable document identity. It requests one
// initial build on a new reveal; subsequent animation frames only repaint.
// The instance option and system preference both suppress the fade.
func FadePreview(c *ui.Context, e ui.Element, reveal uint64, reduceMotion bool) {
	local := ui.Local(e, "search-fade", func() uint64 { return 0 })
	if motion.Reduced(c, reduceMotion) {
		*local = reveal
		return
	}
	fade := float32(0)
	if *local != reveal {
		*local = reveal
		fade = .18
		c.Invalidate()
	}
	e.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: 100 * time.Millisecond})
}
