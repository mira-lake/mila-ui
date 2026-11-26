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
	OnSearch      func(Request)
	OnOpen        func(Result)
	Preview       func(*ui.Context, Preview) ui.Element
}

// Panel builds a query editor, native virtual list and retained preview slot.
// Use one State and stable key per original window. Native list arrows/Home/End
// choose without opening; Enter enters preview; Alt+Enter explicitly opens.
// Escape in results returns to input; Escape in preview returns to results.
// Shortcuts are scoped to their region and do not capture other editors' keys.
func Panel(c *ui.Context, s *State, o Options) ui.Element {
	const (
		panelBorder       = 1
		searchBarHeight   = 48
		statusBarHeight   = 34
		readerToolsHeight = 40
		readerPadding     = 8
	)
	t := c.Theme()
	tok := theme.TokensFor(t)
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
	match := tok.Status.Info

	root := ui.Column(c).Width(width).MaxWidthPercent(100).Height(height).MinWidth(0).
		Background(panelBg).Border(panelBorder, frameBorder).Radius(theme.RadiusPanel).Clip()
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
			input := ui.TextInputBase(c.Key("query"), &s.Query).Bind(&s.input).Grow(1).MinWidth(0).Height(34).FontSize(theme.FontBody).Label(text("Query")).Placeholder(text("Placeholder")).OnSubmit(submit)
			input.OnShortcut(0, ui.KeyDown, func() {
				if _, ok := s.Selected(); ok {
					back()
				}
			})
			submitVariant := button.Quiet
			if s.Query != s.ran && o.OnSearch != nil {
				submitVariant = button.Primary
			}
			button.StyleButton(c, ui.Button(c.Key("submit"), text("Search")), button.Style{Variant: submitVariant, Size: button.Small}).Disabled(o.OnSearch == nil).OnClick(submit)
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
				ui.Text(c.Key("status"), status).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").Tooltip(status).Role(ui.RoleStatus)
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
					empty := ui.Column(c.Key("empty")).FillWidth().Grow(1).MinHeight(0)
					if s.loading {
						empty.Padding(6).Gap(2)
					} else {
						empty.Padding(20).Gap(10).AlignItems(ui.Center).Justify(ui.Center)
					}
					empty.Children(func() {
						if s.loading {
							skel := func(el ui.Element, r float32) ui.Element {
								el.Radius(r)
								if black {
									return el.Background(tok.Surface.Canvas).Border(1, tok.Border.Hairline)
								}
								return el.Background(tok.Surface.Hover)
							}
							for i := 0; i < 3; i++ {
								ui.Column(c.Key(i)).FillWidth().Height(80).Padding(8, 10).Gap(5).Children(func() {
									ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
										skel(ui.Box(c).Size(14, 14).Shrink(0), 3)
										skel(ui.Box(c).WidthPercent(44).Height(14), 3)
										ui.Spacer(c)
										skel(ui.Box(c).Size(28, 11).Shrink(0), 3)
									})
									ui.Box(c).PaddingStart(20).FillWidth().Children(func() {
										skel(ui.Box(c).WidthPercent(72).Height(11), 3)
									})
									ui.Box(c).PaddingStart(20).FillWidth().Children(func() {
										skel(ui.Box(c).FillWidth().Height(22), 4)
									})
								})
							}
						} else if s.failure != "" {
							ui.Icon(c, icons.Search()).Size(20, 20).TextColor(tok.Text.Muted).AccessHidden(true)
							if o.OnSearch != nil {
								button.StyleButton(c, ui.Button(c.Key("retry"), text("Retry")), button.Style{Variant: button.Neutral, Size: button.Small}).OnClick(func() { submit(); s.input.Focus(c) })
							}
						} else {
							message := text("Empty")
							if s.ran == "" {
								message = text("Ready")
							}
							ui.Icon(c, icons.Search()).Size(20, 20).TextColor(tok.Text.Muted).AccessHidden(true)
							ui.Text(c, message).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).LineHeight(1.5)
						}
					})
				}
				rows, search := s.results, s.searchID
				s.list.Selected = &s.selected
				s.list.Label = func(i int) string {
					r := rows[i]
					return fmt.Sprintf("%s · %s · %d:%d", r.document.title, r.document.path, r.line, r.column)
				}
				list = ui.List(c.Key("list"), &s.list, len(rows)).FillWidth().Grow(1).MinHeight(0).Padding(6).Role(ui.RoleListBox).Label(text("Matches")).Hidden(len(rows) == 0).Disabled(s.Query != s.ran || s.failure != "").ItemKey(func(i int) any { return rows[i].id })
				list.FocusRingColor(tok.Focus.Ring).OnShortcut(0, ui.KeyEscape, func() { s.input.Focus(c) })
				list.OnChange(func() { s.serial++ })
				list.Rows(func(row ui.ListRow) {
					r := rows[row.Index]
					target := r.hitKey(search)
					isSelected := row.Index == s.selected && s.Query == s.ran && s.failure == ""
					content := ui.ButtonBase(c.Key(target)).TabStop(false).KeepFocus().AccessHidden(true)
					double := ui.Local(content, "double-click", func() bool { return false })
					// Use the release count when the row's click is committed.
					content.HandleInput(func(ev ui.InputEvent) bool {
						if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
							*double = !ev.Canceled && ev.Clicks == 2
						}
						return false
					}).OnClick(func() {
						enterReader := narrow || *double
						*double = false
						i := s.resultIndex(r.id)
						if i < 0 || s.results[i].hitKey(s.searchID) != target {
							return
						}
						s.selectIndex(i)
						if enterReader {
							enter()
						} else {
							s.list.Handle.Focus(c)
						}
					}).Column().FillWidth().Height(80).Padding(8, 10, 8, 14).Gap(4).Justify(ui.Center).Radius(t.Radius).Border(1, ui.Transparent)
					if isSelected {
						fill := tok.Selection.Surface
						switch {
						case content.Pressed():
							fill = tok.Selection.SurfacePressed
						case content.Hovered():
							fill = tok.Selection.SurfaceHover
						}
						content.Background(fill).Border(1, tok.Selection.Border)
						rtl := c.Direction() == ui.RightToLeft
						markX, markWidth := float32(3), float32(2.5)
						if black {
							markX, markWidth = 4, 2
						}
						content.Draw(func(p *ui.Painter, r ui.Rect) {
							x := r.X + markX
							if rtl {
								x = r.X + r.W - markX - markWidth
							}
							p.Fill(ui.Rect{X: x, Y: r.Y + 12, W: markWidth, H: max(float32(12), r.H-24)}, tok.Selection.Mark, markWidth/2)
						})
					} else if content.Pressed() {
						content.Background(tok.Surface.Pressed)
					} else if content.Hovered() {
						if black {
							content.Background(tok.Surface.Canvas).BorderColor(tok.Border.Subtle)
						} else {
							content.Background(tok.Surface.Hover)
						}
					}
					content.Children(func() {
						iconColor := tok.Text.Muted
						if isSelected {
							iconColor = tok.Selection.Text
						}
						ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, documentIcon(r.document.title)).Size(14, 14).Shrink(0).TextColor(iconColor).AccessHidden(true)
							rich(c, r.document.title, r.titleRanges, match.Surface, match.Text).FontSize(theme.FontLabel).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
							ui.Text(c, fmt.Sprintf("%d:%d", r.line, r.column)).Font("monospace").FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).Shrink(0)
						})
						ui.Box(c).FillWidth().MinWidth(0).PaddingStart(20).Children(func() {
							rich(c, r.document.path, r.pathRanges, match.Surface, match.Text).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).FillWidth().SingleLine().Ellipsis("…").Tooltip(r.document.path)
						})

						ui.Box(c).FillWidth().MinWidth(0).PaddingStart(20).Children(func() {
							strip := ui.Row(c).FillWidth().MinWidth(0).Radius(4).Padding(3, 6).Background(tok.Surface.Inset)
							if black {
								strip.Border(1, tok.Border.Hairline)
							}
							strip.Children(func() {
								rich(c, r.snippet, []Range{r.snippetRange}, match.Surface, match.Text).Font("monospace").FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).FillWidth().SingleLine().Ellipsis("…").Clip()
							})
						})
					})
				})
				if r, ok := s.Selected(); ok && s.shown != r.id {
					s.list.ScrollIntoView(s.selected)
					s.shown = r.id
				}
			})
			// Native input targets the previously displayed selection. The host
			// may refresh it before building this panel or before action dispatch.
			r, ok := s.Selected()
			target := s.selectionKey(r)
			shown := ui.Local(root, "action-selection", func() selectionKey { return target })
			wasShown := *shown == target
			*shown = target
			current := func() bool {
				selected, valid := s.Selected()
				return wasShown && valid && s.selectionKey(selected) == target
			}
			open := func() {
				if o.OnOpen != nil && current() {
					o.OnOpen(r)
				}
			}
			list.OnShortcut(ui.Alt, ui.KeyEnter, open).OnSubmit(func() {
				if current() {
					enter()
				}
			})
			right := ui.Column(c.Key("reader")).Bind(&s.reader).Grow(1).MinWidth(0).FillHeight().Background(panelBg).Clip().Hidden(narrow && !s.preview)
			right.OnShortcut(0, ui.KeyEscape, back).OnShortcut(ui.Alt, ui.KeyEnter, open)
			right.Children(func() {
				var backButton ui.Element
				ui.Row(c.Key("reader-tools")).Hidden(!ok).FillWidth().Height(readerToolsHeight).Shrink(0).Padding(0, 12).Gap(6).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(dividerColor).Children(func() {
					if narrow || o.Preview == nil {
						backButton = button.StyleButton(c, ui.Button(c.Key("back"), text("Back")), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(back)
						ui.Box(c).Size(1, 14).Shrink(0).Background(dividerColor)
					}
					ui.Row(c.Key("source-identity")).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
						if ok {
							path := r.document.path
							if path == "" {
								path = r.document.title
							}
							ui.Icon(c, documentIcon(r.document.title)).Size(14, 14).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
							ui.Text(c.Key("source-path"), path).Grow(1).MinWidth(0).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").Tooltip(path)
						}
					})
					if ok {
						ui.Text(c.Key("match-position"), fmt.Sprintf("%d / %d", s.selected+1, len(s.results))).Shrink(0).Font("monospace").FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Muted).Padding(0, 4)
					}
					for _, step := range []int{-1, 1} {
						label, glyph := text("Next"), icons.ChevronDown()
						if step < 0 {
							label, glyph = text("Previous"), icons.ChevronUp()
						}
						b := button.IconButton(c.Key(step), label, glyph, button.Style{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(!ok || s.selected+step < 0 || s.selected+step >= len(s.results))
						onSelectionClick(b, target, func() {
							i := s.selected + step
							if current() && i >= 0 && i < len(s.results) {
								s.selectIndex(i)
								s.focusReader = true
							}
						})
					}
					if o.OnOpen != nil {
						ui.Box(c).Size(1, 14).Shrink(0).Background(dividerColor)
						b := button.StyleButton(c, ui.Button(c.Key("open"), text("Open")), button.Style{Variant: button.Neutral, Size: button.Small}).Disabled(!ok)
						onSelectionClick(b, target, open)
					}
				})
				ui.Column(c.Key("content")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Padding(readerPadding).Children(func() {
					var reader ui.Element
					if ok && o.Preview != nil {
						reader = o.Preview(c, Preview{r, s.serial, !narrow || s.preview, max(40, previewHeight)})
					}
					if s.focusReader && (!narrow || s.preview) {
						if !reader.Valid() {
							reader = backButton
						}
						if reader.Valid() {
							reader.Focus()
						}
						s.focusReader = false
					}
				})
			})
		})
		ui.Row(c.Key("keys")).Height(footerHeight).Shrink(0).FillWidth().Padding(0, 12).GapX(14).GapY(4).
			AlignItems(ui.Center).AlignContent(ui.Center).Wrap().Background(listBg).BorderWidth(1, 0, 0, 0).BorderColor(dividerColor).Clip().Children(func() {
			if _, ok := s.Selected(); !ok {
				if o.OnSearch != nil {
					keyHint(c.Key("search"), text("Search"), "Enter")
				}
				return
			}
			if (narrow && s.preview) || readerFocused {
				keyHint(c.Key("back"), text("HintBack"), "Esc")
			} else {
				keyHint(c.Key("results"), text("HintResults"), "↓")
				keyHint(c.Key("browse"), text("HintBrowse"), "↑", "↓")
				keyHint(c.Key("preview"), text("HintPreview"), "Enter")
			}
			if o.OnOpen != nil {
				keyHint(c.Key("open"), text("HintOpen"), "Alt+Enter")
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

func documentIcon(title string) *ui.SVG {
	lower := strings.ToLower(title)
	if strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".txt") {
		return icons.FileText()
	}
	return icons.FileCode()
}

func keyHint(c *ui.Context, label string, keys ...string) {
	ui.Row(c).MaxWidthPercent(100).MinWidth(0).Shrink(0).Gap(5).AlignItems(ui.Center).
		Role(ui.RoleGroup).Label(strings.Join(keys, " ") + " " + label).Children(func() {
		for i, key := range keys {
			shortcut.Kbd(c.Key(i), key, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
		}
		ui.Text(c, label).MinWidth(0).FontSize(theme.FontMicro).TextColor(theme.TokensFor(c.Theme()).Text.Muted).SingleLine().Ellipsis("…").AccessHidden(true)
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
	if reduceMotion || c.Preferences().ReduceMotion {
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
