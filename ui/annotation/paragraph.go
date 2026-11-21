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
		text.Children(func() {
			if !v.current {
				ui.RichText(c, p.Spans...)
				return
			}
			for j, run := range s.runs[index].text {
				span := run.span
				if len(run.notes) > 0 {
					span.Background = tok.Accent.Blue.SurfaceHover
					if len(run.notes) > 1 {
						span.Underline = true
					}
					if slices.Contains(run.notes, s.selected) {
						span.Background = tok.Accent.Blue.SurfacePressed
					}
				}
				if run.draft {
					if len(run.notes) == 0 {
						span.Background = tok.Accent.Blue.Surface
					}
					span.DottedUnderline = true
				}
				part := ui.RichText(c.Key(j), span)
				if run.draft {
					anchor = part
				}
			}
		})
		// A stable wide rail and full-width narrow source both keep annotation
		// numbers outside selectable text and keep collection from rewrapping it.
		rail := ui.Row(c.Key("markers")).Wrap().Gap(4).Unselectable()
		if !stacked {
			rail.Width(60).Shrink(0)
		}
		rail.Children(func() {
			if !v.current {
				return
			}
			for _, n := range s.runs[index].markers {
				note := s.notes[n]
				marker := button.Button(c.Key(note.ID), note.number, button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, ReduceMotion: v.options.ReduceMotion}}).
					MinWidth(28).Padding(0, 6).Radius(14).Label(note.openLabel).Tooltip(note.openLabel)
				v.state.bindNote(c, marker, &note.marker)
				if s.selected == note.ID {
					marker.Background(tok.Selection.Surface).TextColor(tok.Selection.Text).Border(1, tok.Selection.Border)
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
