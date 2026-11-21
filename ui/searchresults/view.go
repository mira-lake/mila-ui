package searchresults

import (
	"fmt"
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
// Use one State and stable key per original window. Native list arrowsWorkspace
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
	mode := theme.ModeOf(t)
	palette := theme.PaletteFor(t)
	text := func(key string) string { return i18n.Text(c, "searchResults"+key, nil) }
	height := o.Height
	if height <= 0 {
		height = 460
	}
	width := max(0, o.Width)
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
	black := mode == theme.AppearanceBlack
	panelBg := theme.OverlaySurfaceColor(t)
	listBg := t.Background
	if mode == theme.AppearanceDark {
		listBg = palette.Inset
	}
	frameBorder := t.Border.Alpha(.78)
	dividerColor := t.Border.Alpha(.55)
	if black {
		frameBorder = t.Border
		dividerColor = t.Border
	}
	highlightBg := t.Accent.Alpha(.18)
	if t.Dark {
		highlightBg = t.Focus.Alpha(.28)
	}
	if black {
		highlightBg = t.Focus.Alpha(.26)
	}
	snippetBg := t.Surface.Alpha(.65)
	if mode == theme.AppearanceDark {
		snippetBg = t.Background.Alpha(.8)
	} else if black {
		snippetBg = t.Background
	}
	accentBar := theme.EmphasisColor(c, ui.Color{})
	if black {
		accentBar = t.Text
	}

	root := ui.Column(c).Width(width).MaxWidthPercent(100).Height(height).MinWidth(0).
		Background(panelBg).Border(panelBorder, frameBorder).Radius(theme.RadiusPanel).Clip()
	submit := func() {
		if o.OnSearch != nil {
			o.OnSearch(s.Begin(s.Query))
		}
	}
	enter := func() {
		if _, ok := s.Selected(); ok {
			s.preview = true
			s.focusReader = true
		}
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
	open := func() {
		if r, ok := s.Selected(); ok && o.OnOpen != nil {
			o.OnOpen(r)
		}
	}
	root.Children(func() {
		ui.Row(c.Key("search-bar")).FillWidth().Height(searchBarHeight).Shrink(0).Padding(6, 12).Gap(8).AlignItems(ui.Center).
			Background(panelBg).BorderWidth(0, 0, 1, 0).BorderColor(dividerColor).Children(func() {
			ui.Icon(c, icons.Search()).Size(16, 16).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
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
			button.StyleButton(c, ui.Button(c.Key("submit"), text("Search")), button.ButtonStyle{Variant: submitVariant, Size: button.Small}).Disabled(o.OnSearch == nil).OnClick(submit)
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
				ui.Text(c.Key("status"), status).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(status).Role(ui.RoleStatus)
			})
		}
		if narrow {
			statusBar()
		}
		ui.Row(c.Key("body")).FillWidth().Grow(1).MinHeight(0).Children(func() {
			neutral := *t
			if black {
				neutral.Accent, neutral.InactiveAccent, neutral.AccentText = t.Background, t.Background, t.Text
				neutral.SurfaceHover, neutral.SurfacePressed = t.Background, t.Background
			} else {
				neutral.Accent, neutral.InactiveAccent, neutral.AccentText = t.SurfacePressed, t.SurfacePressed, t.Text
			}
			left := ui.Themed(c.Key("matches"), &neutral).Column().MinWidth(0).FillHeight().Background(listBg).Clip().Hidden(narrow && s.preview)
			if narrow {
				left.Grow(1)
			} else {
				left.Width(width*.40).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(dividerColor)
			}
			FadePreview(c, left, s.batch, o.ReduceMotion)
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
									return el.Background(t.Background).Border(1, t.Border.Alpha(.45))
								}
								return el.Background(t.SurfaceHover)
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
							ui.Icon(c, icons.Search()).Size(20, 20).TextColor(t.TextMuted).AccessHidden(true)
							if o.OnSearch != nil {
								button.StyleButton(c, ui.Button(c.Key("retry"), text("Retry")), button.ButtonStyle{Variant: button.Neutral, Size: button.Small}).OnClick(func() { submit(); s.input.Focus(c) })
							}
						} else {
							message := text("Empty")
							if s.ran == "" {
								message = text("Ready")
							}
							ui.Icon(c, icons.Search()).Size(20, 20).TextColor(t.TextMuted).AccessHidden(true)
							ui.Text(c, message).FontSize(theme.FontCaption).TextColor(t.TextMuted).LineHeight(1.5)
						}
					})
				}
				s.list.Selected = &s.selected
				s.list.Label = func(i int) string {
					r := s.results[i]
					return fmt.Sprintf("%s · %s · %d:%d", r.document.title, r.document.path, r.line, r.column)
				}
				list := ui.List(c.Key("list"), &s.list, len(s.results)).FillWidth().Grow(1).MinHeight(0).Padding(6).Role(ui.RoleListBox).Label(text("Matches")).Hidden(len(s.results) == 0).Disabled(s.Query != s.ran || s.failure != "").ItemKey(func(i int) any { return s.results[i].id })
				list.OnShortcut(0, ui.KeyEscape, func() { s.input.Focus(c) }).OnShortcut(ui.Alt, ui.KeyEnter, open)
				list.OnChange(func() { s.serial++ }).OnSubmit(enter)
				list.Rows(func(row ui.ListRow) {
					r := s.results[row.Index]
					isSelected := row.Index == s.selected && s.Query == s.ran && s.failure == ""
					content := ui.ButtonBase(c.Key(r.id)).TabStop(false).KeepFocus().AccessHidden(true)
					double := ui.Local(content, "double-click", func() bool { return false })
					// Use the release count when the row's click is committed.
					content.HandleInput(func(ev ui.InputEvent) bool {
						if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
							*double = !ev.Canceled && ev.Clicks == 2
						}
						return false
					}).OnClick(func() {
						s.Select(r.id)
						if narrow || *double {
							enter()
						} else {
							s.list.Handle.Focus(c)
						}
						*double = false
					}).Column().FillWidth().Height(80).Padding(8, 10, 8, 14).Gap(4).Justify(ui.Center).Radius(t.Radius)
					if black {
						if isSelected {
							rtl := c.Direction() == ui.RightToLeft
							content.Background(t.Background).Border(1, t.Border).Draw(func(p *ui.Painter, rect ui.Rect) {
								x := rect.X + 4
								if rtl {
									x = rect.X + rect.W - 6
								}
								p.Fill(ui.Rect{X: x, Y: rect.Y + 12, W: 2, H: max(float32(12), rect.H-24)}, accentBar, 1)
							})
						} else if content.Hovered() {
							content.Background(t.Background).Border(1, t.Border.Alpha(.55))
						}
					} else if isSelected {
						rtl := c.Direction() == ui.RightToLeft
						content.Draw(func(p *ui.Painter, rect ui.Rect) {
							x := rect.X + 3
							if rtl {
								x = rect.X + rect.W - 5.5
							}
							p.Fill(ui.Rect{X: x, Y: rect.Y + 12, W: 2.5, H: max(float32(12), rect.H-24)}, accentBar, 1.25)
						})
					}
					content.Children(func() {
						iconColor := t.TextMuted
						if isSelected {
							iconColor = t.Text
						}
						ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, documentIcon(r.document.title)).Size(14, 14).Shrink(0).TextColor(iconColor).AccessHidden(true)
							rich(c, r.document.title, r.titleRanges, highlightBg, t.Text).FontSize(13.5).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
							ui.Text(c, fmt.Sprintf("%d:%d", r.line, r.column)).Font("monospace").FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted).Shrink(0)
						})
						ui.Box(c).FillWidth().MinWidth(0).PaddingStart(20).Children(func() {
							rich(c, r.document.path, r.pathRanges, highlightBg, t.Text).FontSize(11.5).TextColor(palette.Muted).FillWidth().SingleLine().Ellipsis("…").Tooltip(r.document.path)
						})
						rowSnippetBg := snippetBg
						if isSelected && !black {
							if t.Dark {
								rowSnippetBg = t.Background.Alpha(.55)
							} else {
								rowSnippetBg = panelBg.Alpha(.78)
							}
						}
						ui.Box(c).FillWidth().MinWidth(0).PaddingStart(20).Children(func() {
							strip := ui.Row(c).FillWidth().MinWidth(0).Radius(4).Padding(3, 6).Background(rowSnippetBg)
							if black {
								strip.Border(1, t.Border.Alpha(.38))
							}
							strip.Children(func() {
								rich(c, r.snippet, []Range{r.snippetRange}, highlightBg, t.Text).Font("monospace").FontSize(11.5).TextColor(palette.Secondary).FillWidth().SingleLine().Ellipsis("…").Clip()
							})
						})
					})
				})
				if r, ok := s.Selected(); ok && s.shown != r.id {
					s.list.ScrollIntoView(s.selected)
					s.shown = r.id
				}
			})
			right := ui.Column(c.Key("reader")).Bind(&s.reader).Grow(1).MinWidth(0).FillHeight().Background(panelBg).Clip().Hidden(narrow && !s.preview)
			right.OnShortcut(0, ui.KeyEscape, back).OnShortcut(ui.Alt, ui.KeyEnter, open)
			right.Children(func() {
				r, ok := s.Selected()
				var backButton ui.Element
				ui.Row(c.Key("reader-tools")).Hidden(!ok).FillWidth().Height(readerToolsHeight).Shrink(0).Padding(0, 12).Gap(6).AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).BorderColor(dividerColor).Children(func() {
					if narrow || o.Preview == nil {
						backButton = button.StyleButton(c, ui.Button(c.Key("back"), text("Back")), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).OnClick(back)
						ui.Box(c).Size(1, 14).Shrink(0).Background(dividerColor)
					}
					ui.Row(c.Key("source-identity")).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
						if ok {
							path := r.document.path
							if path == "" {
								path = r.document.title
							}
							ui.Icon(c, documentIcon(r.document.title)).Size(14, 14).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
							ui.Text(c.Key("source-path"), path).Grow(1).MinWidth(0).FontSize(theme.FontCaption).FontWeight(500).TextColor(t.Text).SingleLine().Ellipsis("…").Tooltip(path)
						}
					})
					if ok {
						ui.Text(c.Key("match-position"), fmt.Sprintf("%d / %d", s.selected+1, len(s.results))).Shrink(0).Font("monospace").FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted).Padding(0, 4)
					}
					for _, step := range []int{-1, 1} {
						label, glyph := text("Next"), icons.ChevronDown()
						if step < 0 {
							label, glyph = text("Previous"), icons.ChevronUp()
						}
						button.IconButton(c.Key(step), label, glyph, button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(!ok || s.selected+step < 0 || s.selected+step >= len(s.results)).OnClick(func() { s.Select(s.results[s.selected+step].id); s.focusReader = true })
					}
					if o.OnOpen != nil {
						ui.Box(c).Size(1, 14).Shrink(0).Background(dividerColor)
						button.StyleButton(c, ui.Button(c.Key("open"), text("Open")), button.ButtonStyle{Variant: button.Neutral, Size: button.Small}).Disabled(!ok).OnClick(open)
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
		ui.Text(c, label).MinWidth(0).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").AccessHidden(true)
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
