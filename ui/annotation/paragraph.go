package annotation

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// paragraphActionEnv is shared across marker callbacks within one build pass.
type paragraphActionEnv struct {
	state    *State
	onLocate func(Note)
}

// paragraphRenderer is build-local configuration, not retained window state.
type paragraphRenderer struct {
	state            *State
	doc              *Document
	env              *paragraphActionEnv
	current, compact bool
	size, lineHeight float32
	options          ReaderOptions
	onTab            func()
}

func (v paragraphRenderer) render(c *ui.Context, p annotationcore.Paragraph, index int, tok theme.Tokens) (anchor ui.Element) {
	s := v.state
	stacked := v.compact || p.Heading > 0
	var row ui.Element
	if stacked {
		row = ui.Column(c).Gap(4)
	} else {
		row = ui.Row(c).AlignItems(ui.Start).Gap(8)
	}
	row.FillWidth().MinWidth(0).Children(func() {
		text := ui.RichText(c.Key("text")).Grow(1).MinWidth(0).FontSize(v.size).LineHeight(v.lineHeight).Selectable()
		if stacked {
			text.FillWidth().Grow(0)
		}
		if p.Heading > 0 {
			text.FontSize(annotationcore.HeadingFontSize(v.size, p.Heading)).FontWeight(600).Role(ui.RoleHeading).Level(p.Heading)
		}
		if v.current {
			s.ids[text.ID()] = p.ID
			if v.onTab != nil {
				text.OnShortcut(0, ui.KeyTab, v.onTab)
			}
		}
		hasAnnotated := false
		sourceSpans := v.doc.spans[index]
		text.Children(func() {
			if !v.current {
				ui.RichText(c, sourceSpans...)
				return
			}
			selectedID := s.core.SelectedID()
			baseWash := tok.Accent.Blue.Surface
			if tok.Traits.FlatRestingSurfaces {
				baseWash = tok.Accent.Blue.SurfaceHover
			}
			for j, run := range s.core.ParagraphRuns(index) {
				span := sourceSpans[run.SpanIndex]
				span.Text = run.Text
				switch run.Emphasis(selectedID) {
				case annotationcore.RunDraft:
					span.Background = baseWash
				case annotationcore.RunNote:
					span.Background = baseWash
					if tok.Traits.FlatRestingSurfaces {
						span.DottedUnderline = true
					}
				case annotationcore.RunOverlap:
					span.Background = baseWash
					span.Underline, span.DottedUnderline = true, false
				case annotationcore.RunSelected:
					span.Background = tok.Accent.Blue.SurfacePressed
					if tok.Traits.FlatRestingSurfaces {
						span.Background = tok.Surface.Canvas.Mix(tok.Accent.Blue.Mark, 0.34)
					}
					span.Underline, span.DottedUnderline = true, false
				}
				if run.Draft {
					span.DottedUnderline = true
				}
				part := ui.RichText(c.Key(j), span)
				if len(run.Notes) > 0 && v.current {
					hasAnnotated = true
					noteIDs := run.Notes
					part.Cursor(ui.CursorPointer).ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
							s.core.ArmClick(noteIDs)
						}
					})
				}
				if run.Draft {
					anchor = part
				}
			}
		})
		if hasAnnotated && v.current {
			text.ObserveInput(func(ev ui.InputEvent) {
				if ev.Button != 0 {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					s.core.BeginClick(ev.X, ev.Y)
				case ui.InputPointerUp:
					s.core.EndClick(ev.X, ev.Y, ev.Canceled)
				}
			})
		}
		// A stable wide rail and full-width narrow source both keep annotation
		// numbers outside selectable text and keep collection from rewrapping it.
		rail := ui.Row(c.Key("markers")).Wrap().Gap(4).Unselectable()
		if !stacked {
			rail.Width(68).Shrink(0).Justify(ui.End)
		}
		rail.Children(func() {
			if !v.current {
				return
			}
			inactiveBorder := tok.Border.Subtle
			if tok.Traits.StrokeElevation {
				inactiveBorder = tok.Border.Base
			}
			records := s.core.NoteRecords()
			selectedID := s.core.SelectedID()
			env := v.env
			for _, n := range s.core.ParagraphMarkers(index) {
				note := records[n]
				noteID := note.ID
				u := s.noteUIFor(noteID)
				selected := selectedID == noteID
				marker := button.Button(c.Key(noteID), u.number, button.Options{
					Style: button.Style{
						Size:         button.Small,
						Variant:      button.Quiet,
						Pill:         true,
						Selected:     selected,
						ReduceMotion: v.options.ReduceMotion,
					},
				}).MinWidth(28).Padding(0, 6).Label(u.openLabel).Tooltip(u.openLabel)
				s.bindNote(c, marker, &u.marker)
				if !selected {
					marker.Border(theme.BorderWidthBase, inactiveBorder)
				}
				marker.OnClick(func() {
					if env.state.LocateNote(noteID) && env.onLocate != nil {
						if live, ok := env.state.core.NoteByID(noteID); ok {
							env.onLocate(fromCoreNote(live))
						}
					}
				})
				s.revealNote(c, marker, noteID, true)
			}
		})
	})
	return anchor
}
