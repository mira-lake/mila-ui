package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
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
	var curReading comparisonReading
	var hasReading bool
	readingVer := readers.VersionMemo(func() bool {
		v, high := value(), scale()
		ratio, known := metercore.CapacityRatio(v, high, prop.ReadBool(o.Unknown))
		r := comparisonReading{share: float32(metercore.Clamp01(ratio)), color: readColorOrZero(o.Color)}
		if o.Projection != nil {
			r.forecast = resolveProjection(o.Projection(), high, v, known)
		}
		if o.Reference != nil {
			r.reference.share, r.reference.ok = metercore.ReferenceRatio(o.Reference(), high)
		}
		if !hasReading || r != curReading {
			curReading = r
			hasReading = true
			return true
		}
		return false
	})
	label := ui.NewMemo(func() string {
		v := value()
		_, known := metercore.CapacityRatio(v, scale(), prop.ReadBool(o.Unknown))
		return metercore.ComparisonLabel(prop.ReadText(o.Label), prop.ReadText(o.Text), v, known)
	})
	root := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(geom.Lane)).
		Role(ui.RoleImage).Label(label.Get).Tooltip(label.Get)
	return root.Children(func() {
		canvas := ui.Box().Style(paintutil.CanvasStyle).IgnoreInput(true).AccessHidden(true)
		tokens := paintutil.ObserveThemeOn(canvas, func(p *ui.Painter, area ui.Rect, tok *theme.Tokens) {
			readingVer.Peek()
			paintComparison(p, area, geom, curReading, tok)
		})
		paintutil.RepaintOn(func() any {
			readingVer.Get()
			return struct {
				comparisonReading
				stamp uint64
			}{curReading, paintutil.TokenStamp(tokens.Get())}
		}, canvas)
	})
}

func paintComparison(p *ui.Painter, area ui.Rect, geom metercore.CapacityBarGeometry, r comparisonReading, tok *theme.Tokens) {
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
	fill, hatch := tok.Accent.Blue.Text, tok.Accent.Blue.Mark
	if ink := paintutil.PainterColor(p, tok, r.color); ink.IsSet() && ink != s.Transparent {
		fill, hatch = ink, ink
	}
	observed := rail
	observed.W *= r.share
	if observed.W > 0 {
		p.Fill(observed, fill, tok.Radius.Micro)
	}
	if f := r.forecast; f.ok {
		extra := rail
		extra.X += observed.W
		extra.W = rail.W*float32(f.share) - observed.W
		if f.exceeded {
			metertrack.CapacityReference(p, rail, f.share, rail.H, tok.Surface.Canvas, tok.Text.Primary)
		} else if extra.W > 0 && paintutil.VisibleOverlap(extra, p.Visible()) {
			p.Fill(extra, projectionTint(tok, hatch, tok.Surface.Canvas), tok.Radius.Micro)
			var lines [128][2][2]float32
			var path ui.Path
			for _, line := range metertrack.ClippedHatchLines(lines[:0], extra, p.Visible(), 8) {
				path.MoveTo(line[0][0], line[0][1]).LineTo(line[1][0], line[1][1])
			}
			p.StrokePath(&path, 1.5, hatch)
		}
	}
	if ref := r.reference; ref.ok {
		metertrack.CapacityReference(p, rail, ref.share, geom.Mark, tok.Surface.Canvas, tok.Text.Primary)
	}
}
