package skeleton

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Animation selects a loading appearance; it never represents numerical progress.
type Animation uint8

const (
	// Pulse gently varies the fill's opacity and is the default appearance.
	Pulse Animation = iota
	// Static displays a still neutral fill.
	Static
	// Shimmer sweeps a soft highlight in the reading direction.
	Shimmer
)

// Style configures placeholder motion. Share a value across a composition.
// Scoped reduced-motion settings (theme.WithReducedMotion, motion.Adopt, and
// system preferences) make every animation static. Unknown Animation values
// are static. Motion only repaints visible placeholders.
type Style struct {
	// Animation selects the placeholder motion style; zero uses Pulse and unrecognized values render statically.
	Animation Animation
}

// Group presents one noninteractive loading status around decorative children.
// An empty label uses the localized "Loading content". Children must contain
// placeholders, not real interactive content: their accessibility subtree is
// hidden. This function does not start work, delay a status announcement, infer
// completion, or mark the host's content region busy. Replace the group when
// the caller has content, an empty result, or an error.
func Group[S ui.StringValue](label S, children func()) ui.Element {
	return mountGroup(readers.StringGetter(label), children)
}

func mountGroup(readLabel func() string, children func()) ui.Element {
	c := ui.Current()
	group := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleStatus)
	group.Label(func() string {
		if v := readLabel(); v != "" {
			return v
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "skeletonLoading", nil)
	})
	group.Children(func() {
		inner := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).AccessHidden(true)
		if children != nil {
			inner.Children(children)
		}
	})
	return group
}

// BlockOptions describes a rectangle in DIPs. Width <= 0 fills the available
// width; Height <= 0 defaults to 80. Positive dimensions are capped at 16384
// DIPs. Radius defaults to square corners and is clamped to the painted
// rectangle. Style's zero value uses Pulse.
type BlockOptions struct {
	// Style configures placeholder animation behavior; zero uses Pulse.
	Style Style
	// Width sets the rectangle width in DIPs; non-positive values fill available width.
	Width float32
	// Height sets the rectangle height in DIPs; non-positive values default to 80 DIPs.
	Height float32
	// Radius sets the painted corner radius in DIPs; zero draws square corners and clamps to half the shortest side.
	Radius float32
}

// Block renders a decorative rectangle with no input or accessibility role.
// Put it inside Group for an accessible loading announcement. Style overrides
// may adapt the returned element; set the painted corner radius in Options.
// Painting occurs on an internal child so callers may chain Draw or DrawOver
// on the returned element without clobbering the placeholder.
func Block(o BlockOptions) ui.Element {
	height := boundedPositive(o.Height, 80, maxDimension)
	width, radius := boundedPositive(o.Width, 0, maxDimension), boundedPositive(o.Radius, 0, maxDimension)
	wLen := s.Fill
	if width > 0 {
		wLen = s.Px(width)
	}
	box := ui.Box().Style(s.Width(wLen), s.MinWidth(0), s.Height(height)).AccessHidden(true)
	var canvas ui.Element
	box.Children(func() {
		canvas = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
	})
	paint := newPlaceholderPaint(box, canvas, o.Style, false)
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		paint.frame(p, r, disabled).fill(p, r, radius)
	})
	return box
}

// Circle renders a decorative avatar or icon placeholder of diameter DIPs.
// A nonpositive diameter defaults to 40, and values cap at 16384 DIPs.
// It does not shrink inside a row.
func Circle(diameter float32, style Style) ui.Element {
	diameter = boundedPositive(diameter, 40, maxDimension)
	return Block(BlockOptions{Style: style, Width: diameter, Height: diameter, Radius: diameter / 2}).Style(s.NoShrink(true))
}

// ParagraphOptions describes text-shaped lines. Lines defaults to 3 and is
// capped at 64; LineHeight defaults to 14 DIPs and Gap to 10 DIPs. LastLineWidth
// is a fraction of available width, defaults to .64, and is capped at 1.
// If the combined height overflows or exceeds 16384 DIPs, LineHeight and Gap
// use their defaults. These are placeholders, not measured or generated text.
type ParagraphOptions struct {
	// Style configures placeholder animation behavior; zero uses Pulse.
	Style Style
	// Lines sets the number of placeholder lines; non-positive values default to 3 and values cap at 64.
	Lines int
	// LineHeight sets each line's height in DIPs; non-positive values default to 14 DIPs.
	LineHeight float32
	// Gap sets vertical spacing between lines in DIPs; non-positive values default to 10 DIPs.
	Gap float32
	// LastLineWidth sets the final line's width as a fraction of available width; non-positive defaults to 0.64 and caps at 1.
	LastLineWidth float32
}

// Paragraph renders full-width lines and a shorter final line in one paint
// element. In right-to-left layouts the short line starts at the right edge.
// If layout constrains the height, only the portion inside the element paints.
// Put it inside Group to expose one status for the whole composition. Painting
// occurs on an internal child so callers may chain Draw or DrawOver on the
// returned element without clobbering the placeholder.
func Paragraph(o ParagraphOptions) ui.Element {
	lines := o.Lines
	if lines <= 0 {
		lines = 3
	}
	lines = min(lines, 64)
	const defaultHeight, defaultGap = 14, 10
	height, gap := positive(o.LineHeight, defaultHeight), positive(o.Gap, defaultGap)
	// Finite options can still overflow or become unreasonably large when combined.
	total := positive(float32(lines)*height+float32(lines-1)*gap, 0)
	if total == 0 || total > maxDimension {
		height, gap = defaultHeight, defaultGap
		total = float32(lines*defaultHeight + (lines-1)*defaultGap)
	}
	last := min(positive(o.LastLineWidth, .64), 1)
	box := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(total)).AccessHidden(true)
	var canvas ui.Element
	box.Children(func() {
		canvas = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)
	})
	paint := newPlaceholderPaint(box, canvas, o.Style, true)
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return
		}
		var frame placeholderFrame
		painted := false
		var offset float32
		rtl := paint.rtl
		for i := range lines {
			remaining := r.H - offset
			if remaining <= 0 {
				break
			}
			line := ui.Rect{X: r.X, Y: r.Y + offset, W: r.W, H: min(height, remaining)}
			offset += height + gap
			if i == lines-1 {
				line.W *= last
				if rtl {
					line.X += r.W - line.W
				}
			}
			if !paintutil.VisibleOverlap(line, clip) {
				continue
			}
			if !painted {
				frame = paint.frame(p, line, disabled)
				painted = true
			}
			frame.fill(p, line, height/2)
		}
	})
	return box
}
