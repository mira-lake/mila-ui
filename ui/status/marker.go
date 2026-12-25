package status

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TaskMarkerSize is the shared task mark diameter in device-independent pixels.
const TaskMarkerSize float32 = 16

// TaskMarkerOptions supplies optional decorations for [TaskMarker]. Text
// optionally numbers waiting/unknown steps; Icon optionally decorates
// waiting/completed steps. Running and failure always retain their distinct
// symbols. The host owns state.
type TaskMarkerOptions struct {
	// Text optionally numbers Pending or Unknown markers when Icon is absent.
	Text prop.Text
	// Icon optionally decorates Pending, Unknown, or Done markers with a caller-owned SVG glyph.
	Icon func() *ui.SVG
}

// TaskMarker builds the shared 16-DIP monochrome task marker: a waiting ring,
// arc-glow spinner or filled completion check. Failure uses the theme's danger
// cross; unknown uses a neutral minus. A nil state getter defaults to
// [Unknown]. It is decorative; its owning row supplies accessible
// task/state text. Reduced motion slows the shared spinner and skips the
// completion transition.
func TaskMarker(state func() State, o TaskMarkerOptions) ui.Element {
	c := ui.Current()
	stateDyn := state != nil
	readState := state
	if readState == nil {
		readState = func() State { return Unknown }
	}
	readIcon := o.Icon
	if readIcon == nil {
		readIcon = func() *ui.SVG { return nil }
	}
	var reduced ui.Reader[bool]
	if stateDyn {
		reduced = motion.Reduced()
	}

	marker := ui.Box().Style(
		s.Width(TaskMarkerSize),
		s.Height(TaskMarkerSize),
		s.NoShrink(true),
		s.Radius(theme.RadiusPill),
		s.Align(s.Center),
		s.Justify(s.Center),
	).AccessHidden(true)

	tokens := paintutil.ObserveTheme(marker)
	completion := watchCompletion(marker, readState, stateDyn, reduced)

	marker.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		st := readState()
		switch st {
		case Done:
			return s.Of(s.Background(tok.Text.Primary), s.BorderWidth(0), s.BorderColor(s.Transparent))
		case Running:
			return s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent))
		case Failed:
			if tok.Status.Danger.Surface == tok.Surface.Canvas || tok.Status.Danger.Surface.A == 0 {
				return s.Of(s.Background(tok.Status.Danger.Surface), s.BorderWidth(1.25), s.BorderColor(tok.Status.Danger.Border))
			}
			return s.Of(s.Background(tok.Status.Danger.Surface), s.BorderWidth(0), s.BorderColor(s.Transparent))
		default:
			if st == Pending && readIcon() == nil && prop.ReadText(o.Text) == "" {
				return s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent))
			}
			return s.Of(s.Background(s.Transparent), s.BorderWidth(1.25), s.BorderColor(tok.Border.Control))
		}
	}))

	const (
		markerCheckCanvas = iota
		markerDoneIcon
		markerRunning
		markerRunningStatic
		markerFailed
		markerIdleIcon
		markerIdleText
		markerIdleMinus
	)

	readKind := func() int {
		_ = tokens.Get()
		st := readState()
		switch st {
		case Done:
			if readIcon() != nil {
				return markerDoneIcon
			}
			return markerCheckCanvas
		case Running:
			if reduced.Get() {
				return markerRunningStatic
			}
			return markerRunning
		case Failed:
			return markerFailed
		default:
			if readIcon() != nil {
				return markerIdleIcon
			}
			if prop.ReadText(o.Text) != "" {
				return markerIdleText
			}
			if st != Pending {
				return markerIdleMinus
			}
			return markerCheckCanvas
		}
	}

	marker.Children(func() {
		mount.KeyedInt(readKind, func(kind int) {
			switch kind {
			case markerDoneIcon, markerIdleIcon:
				ink := paintutil.MutedText(tokens)
				if kind == markerDoneIcon {
					ink = s.TextColor(func() s.Color { return tokens.Get().Surface.Overlay })
				}
				if o.Icon != nil {
					ui.DynamicOn(func() *ui.SVG {
						_ = tokens.Get()
						return o.Icon()
					}, func(svg *ui.SVG) {
						if svg != nil {
							ui.Icon(svg).Style(s.Size(12, 12), ink)
						}
					})
				}
			case markerCheckCanvas:
				// Shared persistent canvas across Pending (hollow ring) and Done (check
				// stroke) keeps Pending -> Done pure-paint with zero child remounting or
				// border-width layout changes, even when offscreen.
				checkCanvas := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				var timer *paintutil.RepaintTimer
				if completion != nil {
					timer = paintutil.NewRepaintTimer(checkCanvas)
				}
				initEff := false
				ui.Effect(func() {
					st := readState()
					_ = tokens.Get()
					if reduced != nil {
						_ = reduced.Get()
					}
					if timer != nil {
						_ = completion.pace.Get()
						if st != Done {
							timer.Cancel()
						}
					}
					if initEff && checkCanvas.Valid() {
						checkCanvas.Repaint()
					}
					initEff = true
				})
				checkCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
					tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
					if ui.Untrack(readState) != Done {
						if timer != nil {
							timer.Cancel()
						}
						p.Border(r, tok.Border.Control, 1.25, theme.RadiusPill)
						return
					}
					paper := tok.Surface.Overlay
					progress := float32(1)
					if timer != nil {
						if p.Disabled() || (reduced != nil && reduced.Peek()) || p.ReduceMotion() || !paintutil.PaintActive(c, r, p.Visible()) {
							completion.start = time.Time{}
						}
						progress = completion.progress(p, timer, theme.DurationNormal)
					}
					// Trace the two-segment check stroke.
					points := [3][2]float32{{r.X + 4, r.Y + 8}, {r.X + 7, r.Y + 11}, {r.X + 12, r.Y + 5}}
					if progress < .36 {
						points[1] = [2]float32{points[0][0] + 3*progress/.36, points[0][1] + 3*progress/.36}
						p.StrokePolyline(points[:2], 1.6, paper)
					} else {
						part := (progress - .36) / .64
						points[2] = [2]float32{points[1][0] + 5*part, points[1][1] - 6*part}
						p.StrokePolyline(points[:], 1.6, paper)
					}
				})
			case markerRunning:
				spinner.Spinner(spinner.Options{
					Size:  spinner.Small,
					Color: func() s.Color { return tokens.Get().Text.Primary },
				}).AccessHidden(true)
			case markerRunningStatic:
				ui.Icon(Running.Glyph()).Style(s.Size(12, 12), paintutil.PrimaryText(tokens)).AccessHidden(true)
			case markerFailed:
				ui.Icon(icons.X()).Style(s.Size(12, 12), s.TextColor(func() s.Color { return tokens.Get().Status.Danger.Mark }))
			case markerIdleText:
				mount.Text(o.Text, paintutil.MutedCaption(tokens), s.FontWeight(s.Medium), s.FontFeatures("tnum"))
			case markerIdleMinus:
				ui.Icon(icons.Minus()).Style(s.Size(10, 10), paintutil.MutedText(tokens))
			}
		})
	})

	return marker
}
