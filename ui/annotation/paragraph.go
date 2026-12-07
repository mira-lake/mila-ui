package annotation

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// paragraphRenderer is build-local configuration, not retained window state.
type paragraphRenderer struct {
	state            *State
	current, compact bool
	size, lineHeight float32
	options          ReaderOptions
	onTab            func()
}

func (v paragraphRenderer) render(c *ui.Context, p paragraph, index int, tok theme.Tokens) (anchor ui.Element) {
	s := v.state
	onLocate := v.options.OnLocate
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
			text.FontSize(v.size + float32(7-p.Heading)*2).FontWeight(600).Role(ui.RoleHeading).Level(p.Heading)
		}
		if v.current {
			s.ids[text.ID()] = p.ID
			if v.onTab != nil {
				text.OnShortcut(0, ui.KeyTab, v.onTab)
			}
		}
		hasAnnotated := false
		text.Children(func() {
			if !v.current {
				ui.RichText(c, p.Spans...)
				return
			}
			for j, run := range s.runs[index].text() {
				span := run.span
				if len(run.notes) > 0 {
					if tok.Mode == theme.AppearanceBlack {
						span.Background = tok.Accent.Blue.SurfaceHover
						span.DottedUnderline = true
					} else {
						span.Background = tok.Accent.Blue.Surface
					}
					if len(run.notes) > 1 {
						span.Underline = true
						span.DottedUnderline = false
					}
					if slices.Contains(run.notes, s.selected) {
						span.Background = tok.Accent.Blue.SurfacePressed
						if tok.Mode == theme.AppearanceBlack {
							span.Background = tok.Surface.Canvas.Mix(tok.Accent.Blue.Mark, 0.34)
						}
						span.Underline = true
						span.DottedUnderline = false
					}
				}
				if run.draft {
					if len(run.notes) == 0 {
						if tok.Mode == theme.AppearanceBlack {
							span.Background = tok.Accent.Blue.SurfaceHover
						} else {
							span.Background = tok.Accent.Blue.Surface
						}
					}
					span.DottedUnderline = true
				}
				part := ui.RichText(c.Key(j), span)
				if len(run.notes) > 0 && v.current {
					hasAnnotated = true
					noteIDs := run.notes
					part.Cursor(ui.CursorPointer).ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
							s.clickPending = true
							s.clickNotes = noteIDs
						}
					})
				}
				if run.draft {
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
					s.clickPending = false
					s.clickNotes = nil
					s.clickX, s.clickY = ev.X, ev.Y
				case ui.InputPointerUp:
					if !ev.Canceled && s.clickPending {
						dx, dy := ev.X-s.clickX, ev.Y-s.clickY
						if dx*dx+dy*dy <= 16 {
							s.clickReady = s.clickNotes
						}
					}
					s.clickPending = false
					s.clickNotes = nil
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
			if tok.Mode == theme.AppearanceBlack {
				inactiveBorder = tok.Border.Base
			}
			for _, n := range s.runs[index].markers {
				note := s.notes[n]
				marker := button.Button(c.Key(note.ID), note.number, button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: v.options.ReduceMotion}}).
					MinWidth(28).Padding(0, 6).Radius(theme.RadiusPill).Label(note.openLabel).Tooltip(note.openLabel)
				v.state.bindNote(c, marker, &note.marker)
				if s.selected == note.ID {
					marker.Background(tok.Selection.Surface).TextColor(tok.Selection.Text).Border(theme.BorderWidthBase, tok.Selection.Border)
				} else {
					marker.Border(theme.BorderWidthBase, inactiveBorder)
				}
				marker.OnClick(func() {
					if s.LocateNote(note.ID) && onLocate != nil {
						onLocate(note.Note)
					}
				})
				s.revealNote(c, marker, note.ID, true)
			}
		})
	})
	return anchor
}
