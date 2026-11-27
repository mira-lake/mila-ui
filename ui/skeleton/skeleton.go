package skeleton

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
// ReduceMotion or the system preference makes every animation static. Unknown
// Animation values are static. Motion only repaints visible placeholders.
type Style struct {
	Animation    Animation
	ReduceMotion bool
}

// Group presents one noninteractive loading status around decorative children.
// An empty label uses the localized "Loading content". Children must contain
// placeholders, not real interactive content: their accessibility subtree is
// hidden. This function does not start work, delay a status announcement, infer
// completion or mark the host's content region busy. Replace the group when the
// caller has content, an empty result or an error. Returned elements last only
// for the current build, as all MyGo elements do.
func Group(c *ui.Context, label string, children func()) ui.Element {
	if label == "" {
		label = i18n.Text(c, "skeletonLoading", nil)
	}
	group := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleStatus).Label(label)
	group.Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).AccessHidden(true).Children(children)
	})
	return group
}

// BlockOptions describes a rectangle in DIPs. Width <= 0 fills the available
// width; Height <= 0 defaults to 80. Radius defaults to square corners and is
// clamped to the painted rectangle. Style's zero value uses Pulse.
type BlockOptions struct {
	Style                 Style
	Width, Height, Radius float32
}

// Block renders a decorative rectangle with no input or accessibility role.
// Put it inside Group for an accessible loading announcement. Fluent sizing
// may adapt the returned element; set the painted corner radius in Options.
func Block(c *ui.Context, o BlockOptions) ui.Element {
	height := positive(o.Height, 80)
	width, radius := positive(o.Width, 0), positive(o.Radius, 0)
	box := ui.Box(c).FillWidth().MinWidth(0).Height(height).AccessHidden(true)
	if width > 0 {
		box.Width(width)
	}
	paint := appearance(c, box, o.Style)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		paint.frame(c, p, r).fill(p, r, radius)
	})
	return box
}

// Circle renders a decorative avatar or icon placeholder of diameter DIPs.
// A nonpositive diameter defaults to 40. It does not shrink inside a row.
func Circle(c *ui.Context, diameter float32, style Style) ui.Element {
	diameter = positive(diameter, 40)
	return Block(c, BlockOptions{Style: style, Width: diameter, Height: diameter, Radius: diameter / 2}).Shrink(0)
}

// ParagraphOptions describes text-shaped lines. Lines defaults to 3 and is
// capped at 64; LineHeight defaults to 14 DIPs and Gap to 10 DIPs. LastLineWidth
// is a fraction of available width, defaults to .64, and is capped at 1.
// If the combined height overflows, LineHeight and Gap use their defaults.
// These are placeholders, not measured or generated text.
type ParagraphOptions struct {
	Style                          Style
	Lines                          int
	LineHeight, Gap, LastLineWidth float32
}

// Paragraph renders full-width lines and a shorter final line in one paint
// element. In right-to-left layouts the short line starts at the right edge.
// If layout constrains the height, only the portion inside the element paints.
// Put it inside Group to expose one status for the whole composition.
func Paragraph(c *ui.Context, o ParagraphOptions) ui.Element {
	lines := o.Lines
	if lines <= 0 {
		lines = 3
	}
	lines = min(lines, 64)
	const defaultHeight, defaultGap = 14, 10
	height, gap := positive(o.LineHeight, defaultHeight), positive(o.Gap, defaultGap)
	// Finite options can still overflow when combined into a layout height.
	total := positive(float32(lines)*height+float32(lines-1)*gap, 0)
	if total == 0 {
		height, gap = defaultHeight, defaultGap
		total = float32(lines*defaultHeight + (lines-1)*defaultGap)
	}
	last := min(positive(o.LastLineWidth, .64), 1)
	rtl := c.Direction() == ui.RightToLeft
	box := ui.Box(c).FillWidth().MinWidth(0).Height(total).AccessHidden(true)
	paint := appearance(c, box, o.Style)
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return
		}
		var frame placeholderFrame
		painted := false
		var offset float32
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
				frame = paint.frame(c, p, line)
				painted = true
			}
			frame.fill(p, line, height/2)
		}
	})
}
