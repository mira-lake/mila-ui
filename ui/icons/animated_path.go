package icons

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

type vecOp uint8

const (
	vecMove vecOp = iota
	vecLine
	vecCube
	vecClose
)

type vecCmd struct {
	op                   vecOp
	x1, y1, x2, y2, x, y float32
}

// affine2D maps 24x24 icon coordinates directly into window DIP coordinates:
//
//	x' = a*x + c*y + e
//	y' = b*x + d*y + f
type affine2D struct {
	a, b, c, d, e, f float32
}

func iconAffine(ox, oy, scale, px, py, tx, ty, rotDeg, sx, sy float32) affine2D {
	// Start with local transform around (px, py), then translate by (tx, ty),
	// then scale into DIPs and offset by (ox, oy).
	rad := float64(rotDeg) * math.Pi / 180
	cosR, sinR := float32(math.Cos(rad)), float32(math.Sin(rad))
	// Local linear part: Rotate(rot) * Scale(sx, sy)
	la := cosR * sx
	lb := sinR * sx
	lc := -sinR * sy
	ld := cosR * sy
	// Local translation keeping (px, py) fixed and shifting by (tx, ty)
	le := px + tx - (la*px + lc*py)
	lf := py + ty - (lb*px + ld*py)
	return affine2D{
		a: scale * la,
		b: scale * lb,
		c: scale * lc,
		d: scale * ld,
		e: ox + scale*le,
		f: oy + scale*lf,
	}
}

func (m affine2D) apply(x, y float32) (float32, float32) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

func emitVecPath(dst *ui.Path, cmds []vecCmd, m affine2D) {
	dst.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	for _, cmd := range cmds {
		switch cmd.op {
		case vecMove:
			x, y := m.apply(cmd.x, cmd.y)
			dst.MoveTo(x, y)
		case vecLine:
			x, y := m.apply(cmd.x, cmd.y)
			dst.LineTo(x, y)
		case vecCube:
			x1, y1 := m.apply(cmd.x1, cmd.y1)
			x2, y2 := m.apply(cmd.x2, cmd.y2)
			x, y := m.apply(cmd.x, cmd.y)
			dst.CubeTo(x1, y1, x2, y2, x, y)
		case vecClose:
			dst.Close()
		}
	}
}

func circleVecCmds(cx, cy, r float32) []vecCmd {
	const kappa = float32(0.5522847498)
	k := r * kappa
	return []vecCmd{
		{op: vecMove, x: cx + r, y: cy},
		{op: vecCube, x1: cx + r, y1: cy + k, x2: cx + k, y2: cy + r, x: cx, y: cy + r},
		{op: vecCube, x1: cx - k, y1: cy + r, x2: cx - r, y2: cy + k, x: cx - r, y: cy},
		{op: vecCube, x1: cx - r, y1: cy - k, x2: cx - k, y2: cy - r, x: cx, y: cy - r},
		{op: vecCube, x1: cx + k, y1: cy - r, x2: cx + r, y2: cy - k, x: cx + r, y: cy},
		{op: vecClose},
	}
}

// parseSVGPath converts a Lucide SVG path data string into absolute cubic/line
// vector commands so each animated frame can affine-transform geometry directly
// into native DIP coordinates without bitmap downsampling.
func parseSVGPath(d string) []vecCmd {
	var cmds []vecCmd
	p := svgPathScanner{s: d}
	var cx, cy, sx, sy float32
	var cmd byte
	for {
		p.skipSep()
		if p.eof() {
			break
		}
		if isASCIILetter(p.peek()) {
			cmd = p.s[p.i]
			p.i++
		} else if cmd == 0 {
			break
		}
		switch cmd {
		case 'M', 'm':
			x, y := p.num(), p.num()
			if cmd == 'm' {
				x += cx
				y += cy
			}
			cx, cy, sx, sy = x, y, x, y
			cmds = append(cmds, vecCmd{op: vecMove, x: cx, y: cy})
			if cmd == 'M' {
				cmd = 'L'
			} else {
				cmd = 'l'
			}
		case 'L', 'l':
			x, y := p.num(), p.num()
			if cmd == 'l' {
				x += cx
				y += cy
			}
			cx, cy = x, y
			cmds = append(cmds, vecCmd{op: vecLine, x: cx, y: cy})
		case 'H', 'h':
			x := p.num()
			if cmd == 'h' {
				x += cx
			}
			cx = x
			cmds = append(cmds, vecCmd{op: vecLine, x: cx, y: cy})
		case 'V', 'v':
			y := p.num()
			if cmd == 'v' {
				y += cy
			}
			cy = y
			cmds = append(cmds, vecCmd{op: vecLine, x: cx, y: cy})
		case 'C', 'c':
			x1, y1 := p.num(), p.num()
			x2, y2 := p.num(), p.num()
			x, y := p.num(), p.num()
			if cmd == 'c' {
				x1 += cx
				y1 += cy
				x2 += cx
				y2 += cy
				x += cx
				y += cy
			}
			cmds = append(cmds, vecCmd{op: vecCube, x1: x1, y1: y1, x2: x2, y2: y2, x: x, y: y})
			cx, cy = x, y
		case 'Q', 'q':
			qx, qy := p.num(), p.num()
			x, y := p.num(), p.num()
			if cmd == 'q' {
				qx += cx
				qy += cy
				x += cx
				y += cy
			}
			x1 := cx + (2.0/3.0)*(qx-cx)
			y1 := cy + (2.0/3.0)*(qy-cy)
			x2 := x + (2.0/3.0)*(qx-x)
			y2 := y + (2.0/3.0)*(qy-y)
			cmds = append(cmds, vecCmd{op: vecCube, x1: x1, y1: y1, x2: x2, y2: y2, x: x, y: y})
			cx, cy = x, y
		case 'A', 'a':
			rx, ry := p.num(), p.num()
			rot := p.num()
			large := p.flag()
			sweep := p.flag()
			x, y := p.num(), p.num()
			if cmd == 'a' {
				x += cx
				y += cy
			}
			cmds = appendArcCubics(cmds, cx, cy, rx, ry, rot, large, sweep, x, y)
			cx, cy = x, y
		case 'Z', 'z':
			cmds = append(cmds, vecCmd{op: vecClose})
			cx, cy = sx, sy
			cmd = 0
		default:
			panic("icons: unsupported SVG path command: " + string(cmd))
		}
	}
	return cmds
}

// appendArcCubics implements W3C SVG 1.1 F.6.5/F.6.6 endpoint-to-center arc
// conversion into exact cubic Bezier segments.
func appendArcCubics(dst []vecCmd, x1, y1, rxIn, ryIn, phiDeg float32, largeArc, sweep bool, x2, y2 float32) []vecCmd {
	if x1 == x2 && y1 == y2 {
		return dst
	}
	rx := math.Abs(float64(rxIn))
	ry := math.Abs(float64(ryIn))
	if rx == 0 || ry == 0 {
		return append(dst, vecCmd{op: vecLine, x: x2, y: y2})
	}
	phi := float64(phiDeg) * math.Pi / 180
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)
	dx2 := float64(x1-x2) / 2
	dy2 := float64(y1-y2) / 2
	x1p := cosPhi*dx2 + sinPhi*dy2
	y1p := -sinPhi*dx2 + cosPhi*dy2

	rx2, ry2 := rx*rx, ry*ry
	x1p2, y1p2 := x1p*x1p, y1p*y1p
	lambda := x1p2/rx2 + y1p2/ry2
	if lambda > 1 {
		s := math.Sqrt(lambda)
		rx *= s
		ry *= s
		rx2, ry2 = rx*rx, ry*ry
	}

	num := max(0.0, rx2*ry2-rx2*y1p2-ry2*x1p2)
	den := rx2*y1p2 + ry2*x1p2
	coef := 0.0
	if den > 0 {
		coef = math.Sqrt(num / den)
	}
	if largeArc == sweep {
		coef = -coef
	}
	cxp := coef * (rx * y1p / ry)
	cyp := coef * (-ry * x1p / rx)
	cx := cosPhi*cxp - sinPhi*cyp + float64(x1+x2)/2
	cy := sinPhi*cxp + cosPhi*cyp + float64(y1+y2)/2

	theta1 := vecAngle(1, 0, (x1p-cxp)/rx, (y1p-cyp)/ry)
	dTheta := vecAngle((x1p-cxp)/rx, (y1p-cyp)/ry, (-x1p-cxp)/rx, (-y1p-cyp)/ry)
	if !sweep && dTheta > 0 {
		dTheta -= 2 * math.Pi
	} else if sweep && dTheta < 0 {
		dTheta += 2 * math.Pi
	}

	segs := max(1, int(math.Ceil(math.Abs(dTheta)/(math.Pi/2))))
	delta := dTheta / float64(segs)
	alpha := (4.0 / 3.0) * math.Tan(delta/4.0)

	t := theta1
	for range segs {
		tNext := t + delta
		cosT, sinT := math.Cos(t), math.Sin(t)
		cosN, sinN := math.Cos(tNext), math.Sin(tNext)

		p1x, p1y := cosT-alpha*sinT, sinT+alpha*cosT
		p2x, p2y := cosN+alpha*sinN, sinN-alpha*cosN

		mapPt := func(ux, uy float64) (float32, float32) {
			ex, ey := rx*ux, ry*uy
			return float32(cosPhi*ex - sinPhi*ey + cx), float32(sinPhi*ex + cosPhi*ey + cy)
		}
		c1x, c1y := mapPt(p1x, p1y)
		c2x, c2y := mapPt(p2x, p2y)
		ex, ey := mapPt(cosN, sinN)
		dst = append(dst, vecCmd{op: vecCube, x1: c1x, y1: c1y, x2: c2x, y2: c2y, x: ex, y: ey})
		t = tNext
	}
	return dst
}

func vecAngle(ux, uy, vx, vy float64) float64 {
	dot := ux*vx + uy*vy
	det := ux*vy - uy*vx
	return math.Atan2(det, dot)
}

type svgPathScanner struct {
	s string
	i int
}

func (p *svgPathScanner) eof() bool { return p.i >= len(p.s) }
func (p *svgPathScanner) peek() byte {
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}

func (p *svgPathScanner) skipSep() {
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',' {
			p.i++
		} else {
			break
		}
	}
}

func (p *svgPathScanner) flag() bool {
	p.skipSep()
	if p.i >= len(p.s) {
		return false
	}
	c := p.s[p.i]
	p.i++
	return c == '1'
}

func (p *svgPathScanner) num() float32 {
	p.skipSep()
	start := p.i
	if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
		p.i++
	}
	hasDot := false
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c >= '0' && c <= '9' {
			p.i++
		} else if c == '.' && !hasDot {
			hasDot = true
			p.i++
		} else {
			break
		}
	}
	if p.i < len(p.s) && (p.s[p.i] == 'e' || p.s[p.i] == 'E') {
		p.i++
		if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
			p.i++
		}
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
	}
	tok := strings.TrimSpace(p.s[start:p.i])
	if tok == "" {
		return 0
	}
	v, err := strconv.ParseFloat(tok, 32)
	if err != nil {
		panic("icons: invalid SVG number " + tok + ": " + err.Error())
	}
	return float32(v)
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
