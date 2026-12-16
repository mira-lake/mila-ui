package tableofcontents

import "math"

// Item is a heading in document order. Position is its measured content Y in
// DIPs. Use a unique, nonempty ID to navigate to a specific heading. Rows
// with the same ID keep separate focus slots in document order.
type Item struct {
	// ID is the heading's stable navigation identity; nonempty unique IDs target specific headings.
	ID string
	// Label is the display text shown in the table of contents.
	Label string
	// Level is the heading outline depth used to indent nested entries.
	Level int
	// Position is the heading's measured content Y coordinate in DIPs.
	Position float32
}

// Reading describes the actual article viewport. Offset is the same inset used
// for navigation. Height and Max are the committed viewport and scroll extent.
type Reading struct {
	// Y is the current vertical scroll offset in DIPs.
	Y float32
	// Max is the maximum vertical scroll offset in DIPs.
	Max float32
	// Height is the committed viewport height in DIPs.
	Height float32
	// Offset is the top reading-line inset in DIPs shared with navigation scrolling.
	Offset float32
	// ActiveID optionally overrides the computed active heading identity.
	ActiveID string
}

// Progress returns the active item and its section fraction. Before the first
// heading it returns -1. Near the bottom the reading line moves down through the
// viewport so short final sections remain reachable. Empty documents return -1.
func Progress(items []Item, r Reading) (int, float32) {
	if len(items) == 0 {
		return -1, 0
	}
	y := max(0, min(r.Y, r.Max))
	offset := max(0, r.Offset)
	// The last viewport gradually reads to its bottom, continuously in both directions.
	tail := max(float32(1), r.Height-offset)
	blend := max(float32(0), 1-(r.Max-y)/tail)
	at := y + offset + blend*(r.Height-offset)
	i := -1
	for n, h := range items {
		if h.Position <= at {
			i = n
		} else {
			break
		}
	}
	if i < 0 {
		return -1, 0
	}
	end := r.Max + r.Height
	if i+1 < len(items) {
		end = items[i+1].Position
	}
	f := float32(1)
	if end > items[i].Position {
		f = max(0, min(float32(1), (at-items[i].Position)/(end-items[i].Position)))
	}
	if math.IsNaN(float64(f)) {
		f = 0
	}
	return i, f
}
