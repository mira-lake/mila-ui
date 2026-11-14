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
	onInput          func(ui.InputEvent)
	onTab            func()
}

func (v paragraphRenderer) render(c *ui.Context, p paragraph, index int) (anchor ui.Element) {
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
			if !v.options.ReadOnly {
				text.ObserveInput(v.onInput)
				if v.onTab != nil {
					text.OnShortcut(0, ui.KeyTab, v.onTab)
				}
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
				note := &s.notes[n]
				marker := button.Button(c.Key(note.ID), note.number, button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet, ReduceMotion: v.options.ReduceMotion}}).
					MinWidth(28).Padding(0, 6).Radius(14).Label(note.openLabel).Tooltip(note.openLabel).Bind(&note.marker)
				if s.selected == note.ID {
					marker.Background(c.Theme().Accent.Alpha(.14)).TextColor(theme.EmphasisColor(c, ui.Color{})).Border(1, theme.EmphasisColor(c, ui.Color{}).Alpha(.4))
				}
				marker.OnClick(func() {
					s.LocateNote(note.ID)
					if onLocate != nil {
						onLocate(note.Note)
					}
				})
				if s.toSource == note.ID {
					marker.ScrollIntoView()
					marker.Focus()
					s.toSource = 0
				}
			}
		})
	})
	return anchor
}
