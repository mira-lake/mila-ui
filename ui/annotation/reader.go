package annotation

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ReaderOptions controls annotation reading and collection. Embedded keeps the
// selection input in flow. ReadOnly keeps highlights, markers and native copying
// but prevents new comments. Selection does not steal focus: click the input or
// press Tab to enter it. ReduceMotion also respects the system preference.
// OnLocate requests a host-owned review surface when a source marker is activated.
type ReaderOptions struct {
	Label                            string
	FontSize, LineHeight             float32
	Embedded, ReadOnly, ReduceMotion bool
	OnLocate                         func(Note)
}

// Reader renders native selectable rich paragraphs, persistent range highlights
// and numbered margin markers. Paragraph text is never decorated with extra copy
// characters. Select with the pointer or Ctrl/Super+K after keyboard selection.
// A changed document leaves prior notes intact, disables capture and displays a
// source-change notice; Reset explicitly adopts a new source. Key before calling.
func Reader(c *ui.Context, s *State, d *Document, o ReaderOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	if s == nil || d == nil {
		return root
	}
	if s.document == nil {
		s.Reset(d)
	}
	s.labels(c)
	current := s.document.same(d)
	if current && s.document != d {
		s.document = d
		s.rebuild()
	}
	// A different displayed version hides the uncollected input without
	// deleting the current draft owned by the original document.
	if !current {
		s.open, s.showingSource = false, false
	} else if !s.showingSource {
		s.open, s.showingSource = s.selection != nil, true
	}
	size, height := o.FontSize, o.LineHeight
	if size <= 0 {
		size = 16
	}
	if height <= 0 {
		height = 1.7
	}
	root.Children(func() {
		scope := ui.Column(c.Key("selection")).FillWidth().MinWidth(0).Gap(14).Selectable().Bind(&s.reader).Description(o.Label)
		capture := func() {
			if current && !o.ReadOnly {
				s.capture = true
			}
		}
		if s.capture {
			s.capture = false
			parts := scope.SelectedTexts()
			if current && !o.ReadOnly && len(parts) > 0 {
				valid, last := true, -1
				for _, part := range parts {
					id, found := s.ids[part.ID]
					index := d.index[id]
					if !found || index <= last || d.paragraphs[index].text != part.Text {
						valid = false
						break
					}
					last = index
				}
				if valid {
					_ = s.Select(d, Range{Start: Position{Paragraph: s.ids[parts[0].ID], Offset: parts[0].Start},
						End: Position{Paragraph: s.ids[parts[len(parts)-1].ID], Offset: parts[len(parts)-1].End}})
				}
			}
		}
		scope.OnShortcut(ui.Ctrl, ui.KeyK, capture).OnShortcut(ui.Super, ui.KeyK, capture)
		if s.selection != nil && s.open && !o.ReadOnly {
			scope.OnShortcut(0, ui.KeyTab, func() { s.editor.Focus(c) })
			scope.OnShortcut(0, ui.KeyEscape, func() { s.Cancel(); s.reader.Focus(c) })
		}
		if s.ids == nil {
			s.ids = make(map[uint64]string, len(d.paragraphs))
		} else {
			clear(s.ids)
		}
		var anchor ui.Element
		width := root.Bounds().W
		if width <= 0 {
			width, _ = c.Size()
		}
		compact := width < 480
		scope.Children(func() {
			for i, p := range d.paragraphs {
				var paragraph ui.Element
				if compact || p.Heading > 0 {
					paragraph = ui.Column(c.Key(p.ID)).Gap(4)
				} else {
					paragraph = ui.Row(c.Key(p.ID)).AlignItems(ui.Start).Gap(8)
				}
				paragraph.FillWidth().MinWidth(0)
				paragraph.Children(func() {
					content := func() {
						text := ui.RichText(c.Key("text")).Grow(1).MinWidth(0).FontSize(size).LineHeight(height).Selectable()
						if compact || p.Heading > 0 {
							text.FillWidth().Grow(0)
						}
						if p.Heading > 0 {
							text.FontSize(size + float32(7-p.Heading)*2).FontWeight(600).Role(ui.RoleHeading).Level(p.Heading)
						}
						s.ids[text.ID()] = p.ID
						text.ObserveInput(func(ev ui.InputEvent) {
							if ev.Kind == ui.InputPointerUp && !ev.Canceled {
								capture()
							}
						})
						text.Children(func() {
							if !current {
								ui.RichText(c, p.Spans...)
								return
							}
							for j, run := range s.runs[i] {
								span := run.span
								if len(run.notes) > 0 {
									alpha := float32(.10) + .09*float32(min(len(run.notes)-1, 3))
									if len(run.notes) > 1 {
										span.Underline = true
									}
									if slices.Contains(run.notes, s.selected) {
										alpha += .08
									}
									span.Background = c.Theme().Accent.Alpha(alpha)
								}
								if run.draft {
									if len(run.notes) == 0 {
										span.Background = c.Theme().Accent.Alpha(.06)
									}
									span.DottedUnderline = true
								}
								part := ui.RichText(c.Key(j), span)
								if run.draft {
									anchor = part
								}
							}
						})
					}
					markers := func() {
						if !current {
							return
						}
						for n := range s.notes {
							note := &s.notes[n]
							if note.Range.Start.Paragraph != p.ID {
								continue
							}
							marker := button.Button(c.Key(note.ID), note.number, button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}}).
								MinWidth(28).Padding(0, 6).Radius(14).Label(note.openLabel).Bind(&note.marker)
							if s.selected == note.ID {
								marker.Background(c.Theme().Accent.Alpha(.14)).TextColor(theme.EmphasisColor(c, ui.Color{})).Border(1, theme.EmphasisColor(c, ui.Color{}).Alpha(.4))
							}
							marker.OnClick(func() {
								s.LocateNote(note.ID)
								if o.OnLocate != nil {
									o.OnLocate(note.Note)
								}
							})
							if s.toSource == note.ID {
								marker.ScrollIntoView()
								marker.Focus()
								s.toSource = 0
							}
						}
					}
					// Both layouts keep markers outside selectable text. Wide rows
					// reserve a stable rail; narrow paragraphs always use full width,
					// with a marker row below, so collection cannot rewrap the source.
					content()
					rail := ui.Row(c.Key("markers")).Wrap().Gap(4).Unselectable()
					if !compact && p.Heading == 0 {
						rail.Width(60).Shrink(0)
					}
					rail.Children(markers)
				})
			}
		})
		if !current {
			ui.Text(c, i18n.Text(c, "annotationChanged", nil)).FontSize(13).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
			return
		}
		if s.selection == nil || !s.open || o.ReadOnly {
			return
		}
		bar := func() { selectionInput(c, s, o) }
		if o.Embedded {
			ui.Column(c.Key("comment")).FillWidth().MinWidth(0).Gap(8).Padding(12).
				Background(c.Theme().Surface).Border(1, c.Theme().Border).Radius(8).Children(bar)
		} else if anchor.Valid() {
			panel := ui.PopoverBase(c.Key(scope.ID()), anchor, &s.open, func(panel ui.Element) {
				width := root.Bounds().W
				if width <= 0 {
					w, _ := c.Size()
					width = w - 24
				}
				surface.StylePopover(c, panel).Background(theme.OverlaySurfaceColor(c.Theme())).Width(min(360, width)).Padding(12).Gap(8)
				if !o.ReduceMotion && !c.Preferences().ReduceMotion {
					panel.Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Height: true, Position: true, Enter: &ui.Motion{Opacity: .9, Y: 2}})
				}
				ui.Scroll(c.Key("input-scroll")).FillWidth().MaxHeight(200).MinHeight(0).Gap(8).Children(bar)
				if panel.OverlayShortcut(0, ui.KeyEscape) {
					s.Cancel()
					s.reader.Focus(c)
				}
			})
			if panel.Dismissed() {
				s.Cancel()
			}
		}
	})
	return root
}

func (s *State) labels(c *ui.Context) {
	language := c.Locale()
	if language == "" {
		language = "zh-Hans"
	}
	if s.labelsLanguage == language {
		return
	}
	s.labelsLanguage, s.countLabel = language, strconv.Itoa(len(s.notes))
	for i := range s.notes {
		note := &s.notes[i]
		note.number = strconv.Itoa(i + 1)
		args := map[string]any{"number": i + 1}
		note.label = i18n.Text(c, "annotationNumber", args)
		note.cardLabel = i18n.Text(c, "annotationCard", args)
		note.openLabel = i18n.Text(c, "annotationOpenNote", args)
		note.sourceLabel = i18n.Text(c, "annotationLocateSource", args)
	}
}

func selectionInput(c *ui.Context, s *State, o ReaderOptions) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, i18n.Text(c, "annotationSelection", nil)).FontSize(13).FontWeight(600).Grow(1)
		ui.Text(c, i18n.Text(c, "annotationShortcut", nil)).FontSize(11).TextColor(c.Theme().TextMuted)
	})
	input := textarea.TextArea(c.Key("draft"), &s.Draft, textarea.TextAreaOptions{Label: i18n.Text(c, "annotationComment", nil), Placeholder: i18n.Text(c, "annotationPlaceholder", nil), MinLines: 2, MaxLines: 4}).Bind(&s.editor)
	wasComposing := ui.Local(input, "composing", func() bool { return false })
	composing := *wasComposing || input.Composing()
	*wasComposing = input.Composing()
	collect := func() {
		if composing {
			return
		}
		if _, err := s.Collect(); err == nil {
			s.reader.Focus(c)
		}
	}
	input.OnShortcut(ui.Ctrl, ui.KeyEnter, collect).OnShortcut(ui.Super, ui.KeyEnter, collect).
		OnShortcut(0, ui.KeyEscape, func() {
			if !composing {
				s.Cancel()
				s.reader.Focus(c)
			}
		})
	ui.Row(c).FillWidth().Justify(ui.End).Gap(6).Children(func() {
		button.Button(c.Key("cancel"), i18n.Text(c, "annotationCancel", nil), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(func() { s.Cancel(); s.reader.Focus(c) })
		button.Button(c.Key("collect"), i18n.Text(c, "annotationAdd", nil), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Primary, Disabled: strings.TrimSpace(s.Draft) == "", ReduceMotion: o.ReduceMotion}, Icon: icons.Plus()}).OnClick(collect)
	})
}
