package searchresults

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	t := c.Theme()
	text := func(key string) string { return i18n.Text(c, "searchResults"+key, nil) }
	height := o.Height
	if height <= 0 {
		height = 460
	}
	width := max(0, o.Width)
	narrow := width < 700
	root := ui.Column(c).Width(width).MaxWidthPercent(100).Height(height).MinWidth(0).Border(1, t.Border).Radius(10).Clip()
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
		ui.Row(c.Key("search-bar")).FillWidth().Height(50).Shrink(0).Padding(6, 12).Gap(8).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Icon(c, icons.Search()).Size(16, 16).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			input := ui.TextInputBase(c.Key("query"), &s.Query).Bind(&s.input).Grow(1).MinWidth(0).Height(34).FontSize(theme.FontBody).Label(text("Query")).Placeholder(text("Placeholder")).OnSubmit(submit)
			input.OnShortcut(0, ui.KeyDown, func() {
				if _, ok := s.Selected(); ok {
					back()
				}
			})
			button.StyleButton(c, ui.Button(c.Key("submit"), text("Search")), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Disabled(o.OnSearch == nil).OnClick(submit)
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
		ui.Text(c.Key("status"), status).FillWidth().Height(32).Shrink(0).Padding(8, 12).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(status).Role(ui.RoleStatus)
		ui.Row(c.Key("body")).FillWidth().Grow(1).MinHeight(0).Children(func() {
			neutral := *t
			neutral.Accent, neutral.InactiveAccent, neutral.AccentText = t.SurfacePressed, t.SurfacePressed, t.Text
			left := ui.Themed(c.Key("matches"), &neutral).Column().MinWidth(0).FillHeight().Clip().Hidden(narrow && s.preview)
			if narrow {
				left.Grow(1)
			} else {
				left.Width(width*.42).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(t.Border)
			}
			FadePreview(c, left, s.batch, o.ReduceMotion)
			left.Children(func() {
				if len(s.results) == 0 {
					empty := ui.Column(c.Key("empty")).Fill().Gap(0)
					if s.loading {
						empty.Padding(4)
					} else {
						empty.Padding(12)
					}
					empty.Children(func() {
						if s.loading {
							for i := 0; i < 3; i++ {
								ui.Row(c.Key(i)).FillWidth().Height(80).Padding(10).Gap(8).AlignItems(ui.Start).Children(func() {
									ui.Box(c).Size(14, 18).Shrink(0).Radius(2).Background(t.SurfaceHover)
									ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
										ui.Box(c).WidthPercent(48).Height(16).Radius(3).Background(t.SurfaceHover)
										ui.Box(c).WidthPercent(78).Height(12).Radius(3).Background(t.SurfaceHover)
										ui.Box(c).WidthPercent(95).Height(12).Radius(3).Background(t.SurfaceHover)
									})
								})
							}
						} else if s.failure != "" {
							if o.OnSearch != nil {
								ui.Row(c).Padding(8).Children(func() {
									button.StyleButton(c, ui.Button(c.Key("retry"), text("Retry")), button.ButtonStyle{Variant: button.Neutral, Size: button.Small}).OnClick(func() { submit(); s.input.Focus(c) })
								})
							}
						} else {
							message := text("Empty")
							if s.ran == "" {
								message = text("Ready")
							}
							ui.Text(c, message).FontSize(theme.FontBody).TextColor(t.TextMuted).LineHeight(1.5).Padding(8)
						}
					})
				}
				s.list.Selected = &s.selected
				s.list.Label = func(i int) string {
					r := s.results[i]
					return fmt.Sprintf("%s · %s · %d:%d", r.document.title, r.document.path, r.line, r.column)
				}
				list := ui.List(c.Key("list"), &s.list, len(s.results)).Fill().MinHeight(0).Padding(4).Role(ui.RoleListBox).Label(text("Matches")).Hidden(len(s.results) == 0).Disabled(s.Query != s.ran || s.failure != "").ItemKey(func(i int) any { return s.results[i].id })
				list.OnShortcut(0, ui.KeyEscape, func() { s.input.Focus(c) }).OnShortcut(ui.Alt, ui.KeyEnter, open)
				list.OnChange(func() { s.serial++ }).OnSubmit(enter)
				list.Rows(func(row ui.ListRow) {
					r := s.results[row.Index]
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
					}).FillWidth().Height(80).Padding(10, 10).Gap(8).AlignItems(ui.Start).Children(func() {
						ui.Icon(c, icons.FileCode()).Size(14, 18).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
						ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
							rich(c, r.document.title, r.titleRanges, t.Selection.Alpha(.4)).FontSize(theme.FontBody).FontWeight(500).FillWidth().SingleLine().Ellipsis("…")
							ui.Row(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
								rich(c, r.document.path, r.pathRanges, t.Selection.Alpha(.4)).FontSize(theme.FontCaption).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(r.document.path)
								ui.Text(c, fmt.Sprintf("%d:%d", r.line, r.column)).FontSize(theme.FontCaption).TextColor(t.TextMuted).Shrink(0)
							})
							rich(c, r.snippet, []Range{r.snippetRange}, t.Selection.Alpha(.4)).Font("monospace").FontSize(12).FillWidth().SingleLine().Ellipsis("…").Clip()
						})
					})
				})
				if r, ok := s.Selected(); ok && s.shown != r.id {
					s.list.ScrollIntoView(s.selected)
					s.shown = r.id
				}
			})
			right := ui.Column(c.Key("reader")).Bind(&s.reader).Grow(1).MinWidth(0).FillHeight().Clip().Hidden(narrow && !s.preview)
			right.OnShortcut(0, ui.KeyEscape, back).OnShortcut(ui.Alt, ui.KeyEnter, open)
			right.Children(func() {
				r, ok := s.Selected()
				var backButton ui.Element
				ui.Row(c.Key("reader-tools")).Hidden(!ok).FillWidth().Height(38).Shrink(0).Padding(3, 8).Gap(6).AlignItems(ui.Center).Children(func() {
					backButton = button.StyleButton(c, ui.Button(c.Key("back"), text("Back")), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).OnClick(back)
					ui.Spacer(c)
					for _, step := range []int{-1, 1} {
						label, glyph := text("Next"), "↓"
						if step < 0 {
							label, glyph = text("Previous"), "↑"
						}
						button.StyleButton(c, ui.Button(c.Key(step), glyph).Label(label).Tooltip(label), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).KeepFocus().Disabled(!ok || s.selected+step < 0 || s.selected+step >= len(s.results)).OnClick(func() { s.Select(s.results[s.selected+step].id); s.focusReader = true })
					}
					button.StyleButton(c, ui.Button(c.Key("open"), text("Open")), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Disabled(!ok || o.OnOpen == nil).OnClick(open)
				})
				ui.Row(c.Key("source-identity")).FillWidth().Height(24).Shrink(0).Padding(0, 12).Gap(8).AlignItems(ui.Center).Hidden(!ok).Children(func() {
					if ok {
						path := r.document.path
						if path == "" {
							path = r.document.title
						}
						ui.Text(c.Key("source-path"), path).Grow(1).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(path)
						ui.Text(c.Key("match-position"), fmt.Sprintf("%d / %d", s.selected+1, len(s.results))).Shrink(0).FontSize(theme.FontCaption).TextColor(t.TextMuted)
					}
				})
				ui.Column(c.Key("content")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Padding(0, 8, 8, 8).Children(func() {
					var reader ui.Element
					if ok && o.Preview != nil {
						reader = o.Preview(c, Preview{r, s.serial, !narrow || s.preview, max(40, height-178)})
					}
					if s.focusReader && (!narrow || s.preview) {
						if !reader.Valid() {
							reader = backButton
						}
						reader.Focus()
						s.focusReader = false
					}
				})
			})
		})
		hint := ""
		if o.OnSearch != nil {
			hint = text("KeysSearch")
		}
		if _, ok := s.Selected(); ok {
			hint = text("KeysList")
			if (narrow && s.preview) || readerFocused {
				hint = text("KeysPreview")
			}
			if o.OnOpen != nil {
				hint += "   " + text("KeysOpen")
			}
		}
		ui.Text(c.Key("keys"), hint).Height(26).Shrink(0).FillWidth().Padding(6, 12).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…").BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	})
	return root
}

func rich(c *ui.Context, text string, ranges []Range, color ui.Color) ui.Element {
	spans := make([]ui.Span, 0, len(ranges)*2+1)
	at := 0
	for _, r := range ranges {
		if r.End <= r.Start {
			continue
		}
		if r.Start > at {
			spans = append(spans, ui.Span{Text: text[at:r.Start]})
		}
		spans = append(spans, ui.Span{Text: text[r.Start:r.End], Background: color})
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
func FadePreview(c *ui.Context, e ui.Element, reveal uint64, reduceMotion bool) {
	local := ui.Local(e, "search-fade", func() uint64 { return 0 })
	fade := float32(0)
	if *local != reveal {
		*local = reveal
		if !reduceMotion {
			fade = .18
			c.Invalidate()
		}
	}
	e.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: 100 * time.Millisecond})
}
