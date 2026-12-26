package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type comparisonReading struct {
	share     float32
	forecast  projectionState
	reference capacityRefState
	color     s.Color
}

// Shared scales expose the original units and update all endpoints together.
func comparisonBar(value, scale func() float64, o CapacityBarOptions) ui.Element {
	geom := capacityGeometry(o.Size)
	if o.Size != CapacityBarCompact {
		geom = metercore.CapacityBarGeometry{Track: 12, Lane: 24, Mark: metercore.MarkHeight(12)}
	}
	var reading comparisonReading
	version := readers.VersionMemo(func() bool {
		v, high := value(), scale()
		ratio, known := metercore.CapacityRatio(v, high, prop.ReadBool(o.Unknown))
		r := comparisonReading{share: float32(metercore.Clamp01(ratio)), color: readColorOrZero(o.Color)}
		if o.Projection != nil {
			r.forecast = resolveProjection(o.Projection(), high, v, known)
		}
		if o.Reference != nil {
			r.reference.share, r.reference.ok = metercore.ReferenceRatio(o.Reference(), high)
		}
		return updateReading(&reading, r)
	})
	label := ui.NewMemo(func() string {
		v := value()
		_, known := metercore.CapacityRatio(v, scale(), prop.ReadBool(o.Unknown))
		return metercore.ComparisonLabel(prop.ReadText(o.Label), prop.ReadText(o.Text), v, known)
	})
	root := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(geom.Lane)).
		Role(ui.RoleImage).Label(label.Get).Tooltip(label.Get)
	rtl := mount.WatchRTL(ui.Current(), root)
	var painter comparisonPainter
	return root.Children(func() {
		canvas := ui.Box().Style(paintutil.CanvasStyle).IgnoreInput(true).AccessHidden(true)
		tokens := paintutil.ObserveThemeOn(canvas, func(p *ui.Painter, area ui.Rect, tok *theme.Tokens) {
			version.Peek()
			painter.paint(p, area, geom, reading, tok, rtl.Peek())
		})
		paintutil.RepaintOn(func() any {
			return struct {
				version, stamp uint64
				rtl            bool
			}{version.Get(), paintutil.TokenStamp(tokens.Get()), rtl.Get()}
		}, canvas)
	})
}

type comparisonPainter struct {
	lines [][2][2]float32
	path  ui.Path
}

func (h *comparisonPainter) paint(p *ui.Painter, area ui.Rect, geom metercore.CapacityBarGeometry, r comparisonReading, tok *theme.Tokens, rtl bool) {
	if area.W <= 0 || !paintutil.VisibleOverlap(area, p.Visible()) {
		return
	}
	rail := ui.Rect{X: area.X, Y: area.Y + (area.H-geom.Track)/2, W: area.W, H: geom.Track}
	const intervals = 5
	guide := tok.InsetBorder()
	for i := range intervals + 1 {
		x := area.X + area.W*float32(i)/intervals
		p.Line(x, rail.Y-2, x, rail.Y+rail.H+2, theme.BorderWidthBase, guide)
	}
	ink := metertrack.Ink(p, tok, r.color, s.Color{})
	fill, hatch := tok.Accent.Blue.Text, tok.Accent.Blue.Mark
	if ink.IsSet() {
		fill, hatch = ink, ink
	}
	observed := rail
	observed.W *= r.share
	if rtl {
		observed.X += rail.W - observed.W
	}
	if observed.W > 0 {
		p.Fill(observed, fill, tok.Radius.Micro)
	}
	if f := r.forecast; f.ok {
		extra := rail
		extra.W = rail.W*float32(f.share) - observed.W
		if rtl {
			extra.X = observed.X - extra.W
		} else {
			extra.X += observed.W
		}
		if f.exceeded {
			metertrack.CapacityReference(p, rail, physicalShare(f.share, rtl), rail.H, tok.Surface.Canvas, tok.Text.Primary)
		} else if extra.W > 0 && paintutil.VisibleOverlap(extra, p.Visible()) {
			p.Fill(extra, projectionTint(tok, hatch, tok.Surface.Canvas), tok.Radius.Micro)
			h.lines = metertrack.ClippedHatchLines(h.lines, extra, p.Visible(), 8)
			path := h.path.Reset()
			for _, line := range h.lines {
				path.MoveTo(line[0][0], line[0][1]).LineTo(line[1][0], line[1][1])
			}
			p.StrokePath(path, 1.5, hatch)
		}
	}
	if ref := r.reference; ref.ok {
		metertrack.CapacityReference(p, rail, physicalShare(ref.share, rtl), geom.Mark, tok.Surface.Canvas, tok.Text.Primary)
	}
}
