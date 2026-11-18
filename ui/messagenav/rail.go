package messagenav

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

var wave = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(.23, 1, .32, 1)}

const railInset float32 = 4

func railDimensions(c *ui.Context) (width, pitch float32) {
	if c.Preferences().Pointer == ui.PointerCoarse {
		return 44, 44
	}
	return 36, 14
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Hover extends nearby ticks right from a fixed left edge without moving their
// hit areas. Native list keys inspect and navigate; Enter repeats a jump.
// Previews contain supplied text.
func Rail(c *ui.Context, s *State, entries []Entry, o Options) ui.Element {
	return rail(c, s, entries, o, nil)
}

func rail(c *ui.Context, s *State, entries []Entry, o Options, dismiss func()) ui.Element {
	s.inspect(entries, o.ActiveID)
	height := o.Height
	if height <= 0 {
		height = 320
	}
	railWidth, pitch := railDimensions(c)
	height = min(height, max(pitch, float32(len(entries))*pitch))
	t := c.Theme()
	quiet := *t
	quiet.Accent, quiet.InactiveAccent = ui.Transparent, ui.Transparent
	quiet.Background = ui.Transparent
	quiet.SurfaceHover, quiet.SurfacePressed = ui.Transparent, ui.Transparent
	quiet.TooltipDelay = 70 * time.Millisecond
	root := ui.Themed(c, &quiet).Column().Background(ui.Transparent).Width(railWidth).Height(height).Role(ui.RoleNavigation).Label(o.Label)
	root.Children(func() {
		list := ui.List(c.Key("ticks"), &s.list, len(entries)).Background(ui.Transparent).Fill().MinHeight(0).ItemKey(func(i int) any { return entries[i].ID }).Label(o.Label)
		choose := func() {
			if s.cursor >= 0 && s.cursor < len(entries) {
				s.inspected = entries[s.cursor].ID
				if o.OnNavigate != nil {
					o.OnNavigate(s.inspected)
				}
			}
		}
		hoveredID := ""
		list.OnChange(func() { s.preview = true; choose() }).OnSubmit(choose).OnShortcut(0, ui.KeyEscape, func() {
			s.preview = false
			s.dismissedHover = hoveredID
			if dismiss != nil {
				dismiss()
			}
		})
		_, _, over := list.PointerPosition()
		if !over {
			s.dismissedHover = ""
		}
		list.Rows(func(row ui.ListRow) {
			keyboard := s.preview && row.ListFocused()
			entry := entries[row.Index]
			b := ui.ButtonBase(row.Context.Key(entry.ID)).FillWidth().Height(pitch).TabStop(false).KeepFocus().Label(entry.Label).Description(entry.Meta + " · " + entry.Detail)
			current := entry.ID == o.ActiveID
			if current {
				b.Current(ui.CurrentLocation)
			}
			b.Busy(entry.ID == o.PendingID && o.PendingID != "")
			b.OnClick(func() { s.preview = false; s.cursor = row.Index; choose(); s.list.Focus(c) })
			_, y, hovered := b.PointerPosition()
			if hovered {
				hoveredID = entry.ID
				if entry.ID != s.dismissedHover {
					s.dismissedHover = ""
				}
			}
			distance := math.Abs(float64((y - pitch/2) / pitch))
			if !over {
				distance = 100
			}
			focused := keyboard && row.Selected()
			if keyboard {
				distance = math.Abs(float64(row.Index - s.cursor))
			}
			x := float32(1 + 1.8*math.Exp(-distance*distance/5))
			if o.ReducedMotion || c.Preferences().ReduceMotion {
				x = b.Jump("wave", 1)
			} else {
				x = b.AnimateTo("wave", x, wave)
			}
			ink := t.Text.Alpha(.28)
			width, thickness := float32(10), float32(1.5)
			if entry.Kind == Chapter {
				ink, width, thickness = t.Accent.Alpha(.72), 14, 2
			}
			if current {
				ink, width, thickness = t.Text.Alpha(.9), 16, 2
			}
			if current && entry.Kind == Chapter {
				ink = t.Accent
			}
			if entry.ID == o.PendingID && o.PendingID != "" {
				ink, width = t.Accent, 16
			}
			if distance < .55 {
				if entry.Kind == Chapter {
					ink, thickness = t.Accent, 2.5
				} else {
					ink = t.Text.Alpha(.85)
				}
			}
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				w := min(float32(28), min(r.W-2*railInset, width+(28-width)*(x-1)/1.8))
				p.Fill(ui.Rect{X: r.X + railInset, Y: r.Y + (r.H-thickness)/2, W: w, H: thickness}, ink, thickness/2)
			})
			if focused {
				ui.Overlay(row.Context, func() { preview(row.Context, b, entry) })
			} else if !keyboard && (s.dismissedHover == "" || entry.ID != s.dismissedHover) {
				ui.TooltipBase(row.Context, b, func(tip ui.Element) { previewContent(row.Context, tip, b, entry) })
			}
		})
	})
	return root
}

func preview(c *ui.Context, anchor ui.Element, entry Entry) {
	tip := ui.Column(c).Absolute().IgnoreInput(true).Role(ui.RoleTooltip)
	previewContent(c, tip, anchor, entry)
}

func previewContent(c *ui.Context, tip, anchor ui.Element, entry Entry) {
	t := c.Theme()
	w, _ := c.Size()
	tip.AttachTo(anchor, ui.AnchorEnd, ui.AnchorStart).MarginStart(12).Width(min(280, max(80, w-80))).Padding(12, 16).Gap(6).Radius(12).Background(t.Surface).Border(1, t.Border).TextColor(t.Text)
	tip.Children(func() {
		ui.Text(c, entry.Meta).FontSize(11).TextColor(t.TextMuted).FillWidth().MinWidth(0).SingleLine().Ellipsis("…")
		ui.Text(c, entry.Label).FontSize(13).FontWeight(600).FillWidth().MinWidth(0).MaxLines(3).Ellipsis("…")
		if entry.Detail != "" {
			ui.Text(c, entry.Detail).FontSize(12).TextColor(t.TextMuted).FillWidth().MinWidth(0).MaxLines(6).Ellipsis("…")
		}
	})
}
