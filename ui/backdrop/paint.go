package backdrop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/backdropcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func paintRestingGrid(
	p *ui.Painter,
	r ui.Rect,
	st *hexState,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal theme.BackdropPalette,
) {
	if p == nil || !uimath.FinitePositive(r.W) || !uimath.FinitePositive(r.H) {
		return
	}
	vis := p.Visible()
	if !paintutil.VisibleOverlap(r, vis) {
		return
	}

	rowMin, rowMax, colMin, colMax := backdropcore.VisibleRangeIn(
		r.W, r.H, vis.X-r.X, vis.Y-r.Y, vis.W, vis.H, m,
	)
	paintUniformSeamGrid(p, r, &st.batchPath, &st.path, rowMin, rowMax, colMin, colMax, spec, m, pal.RestSeam)
}

func paintUniformSeamGrid(
	p *ui.Painter,
	r ui.Rect,
	batchPath, segPath *ui.Path,
	rowMin, rowMax, colMin, colMax int,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	baseSeam s.Color,
) {
	if baseSeam.A == 0 {
		return
	}
	// Draw each cell's three unique right-side shared seams once so neighboring
	// honeycomb tiles meet along one crisp, non-overlapping channel.
	// Full-opacity interior seam arcs (or all arcs when NoEdgeFade is set) are
	// accumulated into one compound path for a single StrokePath call; perimeter
	// segments evaluate EdgeWeight at each midpoint for symmetric edge fade.
	batchPath.Reset()
	batchPath.Cap(ui.RoundCap).Join(ui.RoundJoin)
	hasBatch := false

	for row := rowMin; row <= rowMax; row++ {
		for col := colMin; col <= colMax; col++ {
			id := backdropcore.CellID{Col: col, Row: row}
			cx, cy := backdropcore.CellCenter(id, m)
			pts := backdropcore.SharedSeamArc(cx, cy, m)
			if spec.NoEdgeFade {
				appendSeamArcPath(batchPath, r.X, r.Y, pts)
				hasBatch = true
				continue
			}
			w0 := backdropcore.EdgeWeight((pts[0][0]+pts[1][0])*0.5, (pts[0][1]+pts[1][1])*0.5, r.W, r.H, m, false)
			w1 := backdropcore.EdgeWeight((pts[1][0]+pts[2][0])*0.5, (pts[1][1]+pts[2][1])*0.5, r.W, r.H, m, false)
			w2 := backdropcore.EdgeWeight((pts[2][0]+pts[3][0])*0.5, (pts[2][1]+pts[3][1])*0.5, r.W, r.H, m, false)
			if w0 == 1 && w1 == 1 && w2 == 1 {
				appendSeamArcPath(batchPath, r.X, r.Y, pts)
				hasBatch = true
				continue
			}
			weights := [3]float32{w0, w1, w2}
			for i, w := range weights {
				if w <= hexEdgeAlphaCutoff {
					continue
				}
				if w == 1 {
					appendSeamSegmentPath(batchPath, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
					hasBatch = true
					continue
				}
				seam := baseSeam.Alpha(w)
				if seam.A == 0 {
					continue
				}
				buildSeamSegmentPath(segPath, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
				p.StrokePath(segPath, m.SeamWidth, seam)
			}
		}
	}
	if hasBatch {
		p.StrokePath(batchPath, m.SeamWidth, baseSeam)
	}
}

func paintExitingCells(
	p *ui.Painter,
	r ui.Rect,
	batchPath, path *ui.Path,
	rowMin, rowMax, colMin, colMax int,
	spec backdropcore.HexSpec,
	m backdropcore.HexMetrics,
	pal theme.BackdropPalette,
	style backdropcore.ExitStyle,
	progress, originX, originY float32,
) {
	frame := backdropcore.NewExitFrame(style, progress, r.W, r.H, originX, originY)
	if style == backdropcore.ExitZoomFade {
		sample := frame.Sample(0, 0)
		if sample.SeamAlpha <= hexEdgeAlphaCutoff {
			return
		}
		paintUniformSeamGrid(p, r, batchPath, path, rowMin, rowMax, colMin, colMax, spec, m, pal.RestSeam.Alpha(sample.SeamAlpha))
		return
	}

	rimApothem := max(float32(1), m.HalfWidth-m.RimWidth*0.5)
	exitRimWidth := max(float32(1.2), m.RimWidth*0.75)

	batchPath.Reset()
	batchPath.Cap(ui.RoundCap).Join(ui.RoundJoin)
	hasBatch := false

	for row := rowMin; row <= rowMax; row++ {
		for col := colMin; col <= colMax; col++ {
			id := backdropcore.CellID{Col: col, Row: row}
			cx, cy := backdropcore.CellCenter(id, m)
			pts := backdropcore.SharedSeamArc(cx, cy, m)

			var segWeights [3]float32
			allFull := true
			anyVisible := false
			for i := 0; i < 3; i++ {
				mx := (pts[i][0] + pts[i+1][0]) * 0.5
				my := (pts[i][1] + pts[i+1][1]) * 0.5
				sample := frame.Sample(mx, my)
				w := sample.SeamAlpha
				if !spec.NoEdgeFade && w > hexEdgeAlphaCutoff {
					w *= backdropcore.EdgeWeight(mx, my, r.W, r.H, m, false)
				}
				segWeights[i] = w
				if w < 1 {
					allFull = false
				}
				if w > hexEdgeAlphaCutoff {
					anyVisible = true
				}
			}

			if allFull && pal.RestSeam.A > 0 {
				appendSeamArcPath(batchPath, r.X, r.Y, pts)
				hasBatch = true
			} else if anyVisible && pal.RestSeam.A > 0 {
				for i, w := range segWeights {
					if w <= hexEdgeAlphaCutoff {
						continue
					}
					if w >= 1 {
						appendSeamSegmentPath(batchPath, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
						hasBatch = true
						continue
					}
					seam := pal.RestSeam.Alpha(w)
					if seam.A == 0 {
						continue
					}
					buildSeamSegmentPath(path, r.X+pts[i][0], r.Y+pts[i][1], r.X+pts[i+1][0], r.Y+pts[i+1][1])
					p.StrokePath(path, m.SeamWidth, seam)
				}
			}

			cellSample := frame.Sample(cx, cy)
			if cellSample.RimGlow > hexEdgeAlphaCutoff {
				edgeW := backdropcore.EdgeWeight(cx, cy, r.W, r.H, m, spec.NoEdgeFade)
				rimAlpha := cellSample.RimGlow * edgeW * hexExitRimScale
				if rimAlpha > hexEdgeAlphaCutoff {
					if rim := pal.ActiveRim.Alpha(rimAlpha); rim.A > 0 {
						buildHexPathForApothem(path, r.X+cx, r.Y+cy, rimApothem)
						p.StrokePath(path, exitRimWidth, rim)
					}
				}
			}
		}
	}
	if hasBatch {
		p.StrokePath(batchPath, m.SeamWidth, pal.RestSeam)
	}
}

func appendSeamArcPath(path *ui.Path, ox, oy float32, pts [4][2]float32) {
	path.MoveTo(ox+pts[0][0], oy+pts[0][1])
	for i := 1; i < len(pts); i++ {
		path.LineTo(ox+pts[i][0], oy+pts[i][1])
	}
}

func appendSeamSegmentPath(path *ui.Path, x0, y0, x1, y1 float32) {
	path.MoveTo(x0, y0)
	path.LineTo(x1, y1)
}

func buildSeamSegmentPath(path *ui.Path, x0, y0, x1, y1 float32) {
	path.Reset()
	path.Cap(ui.RoundCap)
	path.MoveTo(x0, y0)
	path.LineTo(x1, y1)
}

func buildHexPathForApothem(path *ui.Path, cx, cy, apothem float32) {
	verts := backdropcore.HexVerticesForApothem(cx, cy, apothem)
	path.Reset()
	path.Join(ui.MiterJoin)
	path.MoveTo(verts[0][0], verts[0][1])
	for i := 1; i < len(verts); i++ {
		path.LineTo(verts[i][0], verts[i][1])
	}
	path.Close()
}
