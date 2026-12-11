package icons

import (
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	animatedViewBox       = float32(24)
	animatedStrokeWidth   = float32(2)
	animatedSettleDefault = 210 * time.Millisecond
	animatedSpinSettleMax = 750 * time.Millisecond
)

type easeKind uint8

const (
	easeLinear easeKind = iota
	easeInOut
	easeOut
)

type layerKind uint8

const (
	layerStatic layerKind = iota
	layerMeridian
	layerPlugCord
	layerPenLine
)

type layerPose struct {
	tx, ty    float32
	rot       float32
	sx, sy    float32
	alpha     float32
	trimStart float32
	trimEnd   float32
	param     float32
}

func restPose() layerPose {
	return layerPose{
		sx:      1,
		sy:      1,
		alpha:   1,
		trimEnd: 1,
	}
}

type animatedKey struct {
	at   float32
	ease easeKind
	pose layerPose
}

type circleSpec struct {
	cx, cy, r float32
}

type animatedLayer struct {
	kind      layerKind
	paths     []string
	circles   []circleSpec
	pivotX    float32
	pivotY    float32
	keys      []animatedKey
	hoverKeys []animatedKey

	once   sync.Once
	parsed [][]vecCmd
}

func (l *animatedLayer) ensureParsed() [][]vecCmd {
	l.once.Do(func() {
		total := len(l.paths) + len(l.circles)
		if total == 0 {
			return
		}
		out := make([][]vecCmd, 0, total)
		for _, d := range l.paths {
			out = append(out, parseSVGPath(d))
		}
		for _, c := range l.circles {
			out = append(out, circleVecCmds(c.cx, c.cy, c.r))
		}
		l.parsed = out
	})
	return l.parsed
}

// Animated describes a data-driven Lucide vector motion recipe aligned to the
// package's 24x24 static glyph grid. Instances are immutable and safe for
// concurrent read-only use across windows.
type Animated struct {
	name          string
	loopPeriod    time.Duration
	hoverDuration time.Duration
	spinMod       float32
	layers        []animatedLayer
}

var scratchPathPool = sync.Pool{
	New: func() any { return new(ui.Path) },
}

// AnimatedByName returns the animated recipe for a canonical kebab-case icon
// name (or historical alias) and true when a dedicated motion recipe exists.
func AnimatedByName(name string) (*Animated, bool) {
	ensureAnimatedIndex()
	k := strings.TrimSpace(strings.ToLower(name))
	k = canonicalAlias(k)
	anim, ok := animatedByName[k]
	return anim, ok
}

// AnimatedFor returns the animated recipe matching a shared *ui.SVG returned
// by this package, or (nil, false) when the glyph has no dedicated motion.
func AnimatedFor(svg *ui.SVG) (*Animated, bool) {
	if svg == nil {
		return nil, false
	}
	cacheMu.RLock()
	for i := range animatedRegistry {
		if cache[animatedRegistry[i].name] == svg {
			anim := animatedRegistry[i]
			cacheMu.RUnlock()
			return anim, true
		}
	}
	cacheMu.RUnlock()
	return nil, false
}

// AnimatedNames returns a sorted copy of all canonical kebab-case icon names
// that provide dedicated vector motion recipes.
func AnimatedNames() []string {
	ensureAnimatedIndex()
	return slices.Clone(animatedNames)
}

// Name returns the canonical kebab-case Lucide icon name for this recipe.
func (a *Animated) Name() string {
	if a == nil {
		return ""
	}
	return a.name
}

// LoopPeriod returns the default cycle duration for continuous running motion.
func (a *Animated) LoopPeriod() time.Duration {
	if a == nil {
		return 0
	}
	return a.loopPeriod
}

// HoverDuration returns the default single-shot duration for hover feedback.
func (a *Animated) HoverDuration() time.Duration {
	if a == nil {
		return 0
	}
	return a.hoverDuration
}

func finiteFloat32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func validIconRect(r ui.Rect) bool {
	return finiteFloat32(r.X) && finiteFloat32(r.Y) &&
		finiteFloat32(r.W) && finiteFloat32(r.H) &&
		r.W > 0 && r.H > 0
}

// SettleDuration returns a smooth return-to-rest duration for an icon leaving
// continuous running motion at fromPhase in [0, 1]. A zero duration indicates
// the icon pose is already indistinguishable from its static rest frame.
func (a *Animated) SettleDuration(fromPhase float32) time.Duration {
	if a == nil || !finiteFloat32(fromPhase) || a.isAtRest(fromPhase) {
		return 0
	}
	p := wrapPhase(fromPhase)
	if a.spinMod > 0 && a.loopPeriod > 0 {
		rem := 1 - p
		// Constant-deceleration stop matching running angular velocity
		// ω0 = spinMod / loopPeriod takes T_quad = 2 * rem * loopPeriod.
		// Cap at animatedSpinSettleMax while PaintSettle's cubic Hermite
		// curve preserves exact initial angular velocity ω0 at progress = 0.
		dur := time.Duration(math.Round(2 * float64(rem) * float64(a.loopPeriod)))
		if dur > animatedSpinSettleMax {
			dur = animatedSpinSettleMax
		}
		if dur < time.Millisecond {
			dur = time.Millisecond
		}
		return dur
	}
	return animatedSettleDefault
}

// Paint draws the animated glyph at normalized phase in [0, 1] inside r using
// color c. When hover is true, any hover-specific keyframe curve is used.
func (a *Animated) Paint(p *ui.Painter, r ui.Rect, c s.Color, phase float32, hover bool) {
	if a == nil || p == nil || !validIconRect(r) || c.A == 0 {
		return
	}
	u := float32(0)
	if finiteFloat32(phase) {
		u = clamp01(phase)
		if !hover && phase != 1 {
			u = wrapPhase(phase)
		}
	}
	a.paintWith(p, r, c, func(layer *animatedLayer) layerPose {
		keys := layer.keys
		if hover && len(layer.hoverKeys) > 0 {
			keys = layer.hoverKeys
		}
		return evalKeys(keys, u)
	})
}

// PaintSettle draws a smooth transition from the running pose at fromPhase
// back to the static rest frame as progress advances from 0 to 1.
func (a *Animated) PaintSettle(p *ui.Painter, r ui.Rect, c s.Color, fromPhase, progress float32) {
	if a == nil || p == nil || !validIconRect(r) || c.A == 0 {
		return
	}
	rest := restPose()
	if !finiteFloat32(fromPhase) || !finiteFloat32(progress) {
		a.paintWith(p, r, c, func(*animatedLayer) layerPose { return rest })
		return
	}
	t := clamp01(progress)
	if t >= .999 {
		a.paintWith(p, r, c, func(*animatedLayer) layerPose { return rest })
		return
	}
	from := wrapPhase(fromPhase)
	u := easeOutCubic(t)
	var spinU float32
	useSpinCurve := false
	if a.spinMod > 0 && a.loopPeriod > 0 {
		if dur := a.SettleDuration(from); dur > 0 {
			rem := 1 - from
			if rem > 0 {
				// Initial Hermite slope m = T / (rem * loopPeriod) guarantees
				// d(rot)/dt|_{t=0} == spinMod / loopPeriod and d(rot)/dt|_{t=T} == 0,
				// with monotonic forward rotation for all m in (0, 2].
				m := float32(float64(dur) / (float64(rem) * float64(a.loopPeriod)))
				if m > 2 {
					m = 2
				}
				spinU = spinSettleCurve(t, m)
				useSpinCurve = true
			}
		}
	}
	a.paintWith(p, r, c, func(layer *animatedLayer) layerPose {
		start := evalKeys(layer.keys, from)
		target := rest
		if layer.kind == layerMeridian && start.param > .5 {
			target.param = 1
		}
		if useSpinCurve {
			target.rot = a.spinMod
			pose := lerpPose(start, target, u)
			pose.rot = lerp32(start.rot, target.rot, spinU)
			return pose
		}
		return lerpPose(start, target, u)
	})
}

func (a *Animated) isAtRest(phase float32) bool {
	p := wrapPhase(phase)
	rest := restPose()
	for i := range a.layers {
		layer := &a.layers[i]
		if !poseAtRest(evalKeys(layer.keys, p), rest, layer.kind, a.spinMod) {
			return false
		}
	}
	return true
}

func poseAtRest(pose, rest layerPose, kind layerKind, spinMod float32) bool {
	rotDist := abs32(pose.rot - rest.rot)
	if spinMod > 0 {
		mod := float32(math.Mod(math.Abs(float64(pose.rot)), float64(spinMod)))
		rotDist = min(mod, spinMod-mod)
	}
	paramDist := abs32(pose.param - rest.param)
	if kind == layerMeridian {
		paramDist = min(abs32(pose.param), abs32(1-pose.param))
	}
	return abs32(pose.tx-rest.tx) <= .05 &&
		abs32(pose.ty-rest.ty) <= .05 &&
		rotDist <= .25 &&
		abs32(pose.sx-rest.sx) <= .005 &&
		abs32(pose.sy-rest.sy) <= .005 &&
		abs32(pose.alpha-rest.alpha) <= .01 &&
		abs32(pose.trimStart-rest.trimStart) <= .01 &&
		abs32(pose.trimEnd-rest.trimEnd) <= .01 &&
		paramDist <= .01
}

// paintWith transforms vector geometry directly into native DIP coordinates so
// MyGo rasterizes strokes at exact display DPI with zero bilinear resampling.
func (a *Animated) paintWith(p *ui.Painter, r ui.Rect, c s.Color, sample func(*animatedLayer) layerPose) {
	scale := min(r.W, r.H) / animatedViewBox
	ox := r.X + (r.W-animatedViewBox*scale)/2
	oy := r.Y + (r.H-animatedViewBox*scale)/2
	baseWidth := animatedStrokeWidth * scale

	scratch := scratchPathPool.Get().(*ui.Path)
	defer scratchPathPool.Put(scratch)

	for i := range a.layers {
		layer := &a.layers[i]
		pose := sample(layer)
		if pose.alpha <= .01 {
			continue
		}
		ink := c
		if pose.alpha < .999 {
			ink = c.Alpha(clamp01(pose.alpha))
		}
		px, py := layer.pivotX, layer.pivotY
		if px == 0 && py == 0 {
			px, py = 12, 12
		}
		m := iconAffine(ox, oy, scale, px, py, pose.tx, pose.ty, pose.rot, pose.sx, pose.sy)
		strokeW := baseWidth * float32(math.Sqrt(float64(max(float32(0.01), pose.sx*pose.sy))))
		switch layer.kind {
		case layerMeridian:
			drawMeridianLayer(p, scratch, layer, m, pose.param, strokeW, ink)
		case layerPlugCord:
			drawPlugCordLayer(p, scratch, m, pose.param, strokeW, ink)
		case layerPenLine:
			drawPenLineLayer(p, scratch, m, pose.param, strokeW, ink)
		default:
			drawStaticLayer(p, scratch, layer, m, pose.trimStart, pose.trimEnd, strokeW, ink)
		}
	}
}

func drawStaticLayer(p *ui.Painter, scratch *ui.Path, layer *animatedLayer, m affine2D, trimStart, trimEnd, width float32, ink s.Color) {
	paths := layer.ensureParsed()
	trimmed := trimStart > .001 || trimEnd < .999
	for _, cmds := range paths {
		if trimmed && trimEnd <= trimStart+.001 {
			continue
		}
		emitVecPath(scratch, cmds, m)
		if trimmed {
			scratch.Trim(clamp01(trimStart), clamp01(trimEnd))
		}
		p.StrokePath(scratch, width, ink)
	}
}

// drawMeridianLayer renders the globe meridian at constant stroke width across
// 3D horizontal rotation, avoiding horizontal stroke thinning at 14 DIP.
func drawMeridianLayer(p *ui.Painter, scratch *ui.Path, layer *animatedLayer, m affine2D, param, width float32, ink s.Color) {
	if math.Abs(float64(param)) < 1e-3 {
		drawStaticLayer(p, scratch, layer, m, 0, 1, width, ink)
		return
	}
	k := float32(math.Abs(math.Cos(math.Pi * float64(param))))
	scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	if k < .04 {
		x0, y0 := m.apply(12, 2)
		x1, y1 := m.apply(12, 22)
		scratch.MoveTo(x0, y0).LineTo(x1, y1)
		p.StrokePath(scratch, width, ink)
		return
	}
	const (
		rxMax = float32(4.0)
		cp1x  = float32(2.57)
		cp1y  = float32(2.69)
		cp2dy = float32(3.72)
	)
	rx := rxMax * k
	cx := cp1x * k
	cube := func(x1, y1, x2, y2, x, y float32) {
		ax1, ay1 := m.apply(x1, y1)
		ax2, ay2 := m.apply(x2, y2)
		ax, ay := m.apply(x, y)
		scratch.CubeTo(ax1, ay1, ax2, ay2, ax, ay)
	}
	mx, my := m.apply(12, 2)
	scratch.MoveTo(mx, my)
	cube(12+cx, 2+cp1y, 12+rx, 12-cp2dy, 12+rx, 12)
	cube(12+rx, 12+cp2dy, 12+cx, 22-cp1y, 12, 22)
	cube(12-cx, 22-cp1y, 12-rx, 12+cp2dy, 12-rx, 12)
	cube(12-rx, 12-cp2dy, 12-cx, 2+cp1y, 12, 2)
	scratch.Close()
	p.StrokePath(scratch, width, ink)
}

// drawPlugCordLayer keeps the plug cord anchored at (12, 22) and seamlessly
// joined to the translating plug body at (12, 17 + dy) with uniform stroke.
func drawPlugCordLayer(p *ui.Painter, scratch *ui.Path, m affine2D, dy, width float32, ink s.Color) {
	scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	x0, y0 := m.apply(12, 22)
	x1, y1 := m.apply(12, 17+dy)
	scratch.MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(scratch, width, ink)
}

// drawPenLineLayer extends the short writing rule in file-pen-line from its
// resting Lucide segment M8 18h1 toward the moving pen nib.
func drawPenLineLayer(p *ui.Painter, scratch *ui.Path, m affine2D, ext, width float32, ink s.Color) {
	scratch.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	x0, y0 := m.apply(8, 18)
	x1, y1 := m.apply(9+max(float32(0), ext), 18)
	scratch.MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(scratch, width, ink)
}

func evalKeys(keys []animatedKey, phase float32) layerPose {
	if len(keys) == 0 {
		return restPose()
	}
	if phase <= keys[0].at || len(keys) == 1 {
		return keys[0].pose
	}
	last := len(keys) - 1
	if phase >= keys[last].at {
		return keys[last].pose
	}
	for i := 0; i < last; i++ {
		a, b := keys[i], keys[i+1]
		if phase <= b.at {
			span := b.at - a.at
			if span <= 0 {
				return b.pose
			}
			t := applyEase((phase-a.at)/span, b.ease)
			return lerpPose(a.pose, b.pose, t)
		}
	}
	return keys[last].pose
}

func lerpPose(a, b layerPose, t float32) layerPose {
	return layerPose{
		tx:        lerp32(a.tx, b.tx, t),
		ty:        lerp32(a.ty, b.ty, t),
		rot:       lerp32(a.rot, b.rot, t),
		sx:        lerp32(a.sx, b.sx, t),
		sy:        lerp32(a.sy, b.sy, t),
		alpha:     lerp32(a.alpha, b.alpha, t),
		trimStart: lerp32(a.trimStart, b.trimStart, t),
		trimEnd:   lerp32(a.trimEnd, b.trimEnd, t),
		param:     lerp32(a.param, b.param, t),
	}
}

func lerp32(a, b, t float32) float32 {
	return a + (b-a)*t
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func applyEase(t float32, kind easeKind) float32 {
	t = clamp01(t)
	switch kind {
	case easeInOut:
		return float32(.5 - .5*math.Cos(math.Pi*float64(t)))
	case easeOut:
		return easeOutCubic(t)
	default:
		return t
	}
}

func easeOutCubic(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u
}

// spinSettleCurve evaluates the cubic Hermite polynomial h(0)=0, h(1)=1,
// h'(0)=m, h'(1)=0. For m in (0, 2], h'(t) >= 0 on [0, 1] so spin rotation
// stays strictly forward without overshoot or reversal.
func spinSettleCurve(t, m float32) float32 {
	t = clamp01(t)
	return t * (m + t*((3-2*m)+t*(m-2)))
}

func clamp01(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func wrapPhase(v float32) float32 {
	if !finiteFloat32(v) || v == 0 {
		return 0
	}
	f := float32(math.Mod(float64(v), 1))
	if f < 0 {
		f += 1
	}
	if f >= 1 {
		return 0
	}
	return f
}
