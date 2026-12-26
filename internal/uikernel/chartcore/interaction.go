package chartcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// During a reorder the painted positions may cross. Break ties in
// reverse draw order and retain binary search for ordered snapshots.
func nearestPainted(xs []float32, x float32, unordered bool) int {
	if !unordered {
		return Nearest(xs, x)
	}
	if math.IsNaN(float64(x)) {
		return -1
	}
	best := -1
	for i, v := range xs {
		if best < 0 || kernelbase.Abs32(v-x) <= kernelbase.Abs32(xs[best]-x) {
			best = i
		}
	}
	return best
}

// KeyAction encodes discrete keyboard navigation actions translated by the UI shell.
type KeyAction uint8

const (
	// KeyNone indicates no navigation key was triggered on this frame.
	KeyNone KeyAction = iota
	// KeyNext advances inspection to the next point, category, or sector.
	KeyNext
	// KeyPrev moves inspection to the previous point, category, or sector.
	KeyPrev
	// KeyHome jumps inspection to the first item.
	KeyHome
	// KeyEnd jumps inspection to the last item.
	KeyEnd
	// KeyPageUp advances inspection by one page step.
	KeyPageUp
	// KeyPageDown moves inspection backward by one page step.
	KeyPageDown
	// KeyEscape clears active inspection.
	KeyEscape
)

func stepIndexKey(n, selected int, key KeyAction, pageStep int) (int, bool) {
	if n <= 0 {
		return selected, false
	}
	switch key {
	case KeyNext:
		if selected < 0 {
			return 0, true
		}
		return min(n-1, selected+1), true
	case KeyPrev:
		if selected < 0 {
			return n - 1, true
		}
		return max(0, selected-1), true
	case KeyHome:
		return 0, true
	case KeyEnd:
		return n - 1, true
	case KeyPageUp:
		if pageStep > 0 {
			if selected < 0 {
				return min(n-1, pageStep), true
			}
			return min(n-1, selected+pageStep), true
		}
	case KeyPageDown:
		if pageStep > 0 {
			if selected < 0 {
				return max(0, n-1-pageStep), true
			}
			return max(0, selected-pageStep), true
		}
	}
	return selected, false
}

// PlotPointer tracks pointer ownership, window-space movement, and capture
// cancellation so layout shifts or hidden windows never hijack keyboard inspection.
type PlotPointer struct {
	Owner     any
	Inspected string
	Clicked   bool
	X, Y      float32
	Known     bool
	Held      bool
	Canceled  bool
}

// Rebind switches pointer tracking to owner, canceling any in-flight press owned
// by a previous chart state. Returns true when owner changed.
func (p *PlotPointer) Rebind(owner any) bool {
	if p.Owner == owner {
		return false
	}
	p.Canceled = p.Canceled || p.Held
	p.Owner, p.Inspected, p.Clicked = owner, "", false
	return true
}

// Retire clears hover-owned inspection when an unmounted owner matches p.Owner.
// Returns true if the caller should clear inspection on the retired owner.
func (p *PlotPointer) Retire(retired any, currentID string) bool {
	if retired == p.Owner && !p.Clicked && p.Clear(currentID) {
		return true
	}
	return false
}

// AllowPress updates press capture cancellation across interactive state transitions.
func (p *PlotPointer) AllowPress(held, interactive bool) bool {
	if !interactive {
		p.Canceled = p.Canceled || held || p.Held
	}
	allowed := interactive && !p.Canceled
	if interactive && !held {
		p.Canceled = false
	}
	p.Held = held
	return allowed
}

// UpdatePosition compares window-space pointer coordinates (wx, wy) against the
// last recorded sample and records the new sample once bounds are positive.
func (p *PlotPointer) UpdatePosition(wx, wy, boundsW, boundsH float32) (moved bool) {
	moved = !p.Known || kernelbase.PointerMoved(wx, wy, p.X, p.Y, 1e-3)
	if boundsW > 0 && boundsH > 0 {
		p.X, p.Y, p.Known = wx, wy, true
	}
	return moved
}

// Clear resets pointer inspection ownership and reports whether id was owned by this pointer.
func (p *PlotPointer) Clear(id string) bool {
	owned := id != "" && id == p.Inspected
	p.Inspected, p.Clicked = "", false
	return owned
}

// Inspect records id as pointer-owned inspection, clearing any prior click commit.
func (p *PlotPointer) Inspect(id string) {
	if p.Inspected != id {
		p.Inspected, p.Clicked = id, false
	}
}

// Commit marks the currently pointer-owned inspection as committed by click.
func (p *PlotPointer) Commit(id string) {
	if id != "" && id == p.Inspected {
		p.Clicked = true
	}
}

// TrendSelectInput collects frame input events for line and area inspection.
type TrendSelectInput struct {
	Unordered     bool
	Interactive   bool
	Over          bool
	Moved         bool
	Held          bool
	Pressed       bool
	PressedInside bool
	Clicked       bool
	LocalX        float32
	Width         float32
	Key           KeyAction
	SelectClick   bool
	Activatable   bool
}

// TrendSelectResult reports updated selection, activation ID, and announce trigger.
type TrendSelectResult struct {
	Selected  int
	Activated string
	Announce  bool
}

// StepTrendSelection executes one frame of line/area pointer and keyboard selection.
func StepTrendSelection(
	ptr *PlotPointer,
	selected int,
	xs []float32,
	idAt func(int) string,
	in TrendSelectInput,
) TrendSelectResult {
	allowPress := ptr.AllowPress(in.Held, in.Interactive)
	curID := func(idx int) string {
		if idx >= 0 && idx < len(xs) && idAt != nil {
			return idAt(idx)
		}
		return ""
	}
	if !in.Interactive {
		if ptr.Clear(curID(selected)) {
			selected = -1
		}
		return TrendSelectResult{Selected: selected}
	}
	n, before := len(xs), selected
	if selected >= n {
		selected = -1
	}
	keyboard := false
	switch in.Key {
	case KeyNext, KeyPrev, KeyHome, KeyEnd:
		selected, _ = stepIndexKey(n, selected, in.Key, 0)
		keyboard = true
	case KeyEscape:
		if selected >= 0 {
			selected = -1
			keyboard = true
		}
	}

	clicked := in.Clicked && allowPress
	pressed := in.Pressed && in.PressedInside && allowPress
	hit := -1
	if allowPress && in.Over && in.Width > 0 && (in.Moved || pressed || clicked) {
		hit = nearestPainted(xs, in.LocalX/in.Width, in.Unordered)
	}
	switch {
	case keyboard:
		ptr.Inspected = ""
	case hit >= 0 && (in.Moved || pressed || (in.SelectClick && clicked && in.PressedInside)):
		selected = hit
		ptr.Inspect(curID(selected))
	case !in.Over:
		if ptr.Clear(curID(selected)) {
			selected = -1
		}
	}
	activated := ""
	if clicked {
		ptr.Commit(curID(hit))
		if in.Activatable {
			activated = curID(hit)
		}
	}
	return TrendSelectResult{
		Selected:  selected,
		Activated: activated,
		Announce:  keyboard && selected >= 0 && selected < n && selected != before,
	}
}

// BarSelectState tracks pointer capture across category revisions and orientation flips.
type BarSelectState struct {
	PlotPointer
	CategoriesRev uint64
	Horizontal    bool
	Ready         bool
}

// BarSelectInput collects frame input events for bar category inspection.
type BarSelectInput struct {
	Unordered     bool
	Rebound       bool
	CategoriesRev uint64
	Horizontal    bool
	Interactive   bool
	Over          bool
	Moved         bool
	Held          bool
	Pressed       bool
	PressedInside bool
	Clicked       bool
	LocalX        float32
	LocalY        float32
	BoundsW       float32
	BoundsH       float32
	Key           KeyAction
	Activatable   bool
}

// BarSelectResult reports updated bar selection, activation, announce flag, and pointer ownership.
type BarSelectResult struct {
	Selected     int
	Activated    string
	Announce     bool
	PointerOwned bool
}

// StepBarSelection executes one frame of bar chart pointer and keyboard selection.
func StepBarSelection(
	st *BarSelectState,
	selected int,
	positions []float32,
	idAt func(int) string,
	in BarSelectInput,
) BarSelectResult {
	if !in.Rebound && st.Ready && (st.CategoriesRev != in.CategoriesRev || st.Horizontal != in.Horizontal) {
		// Category additions/removals/reorders or orientation flips reassign
		// coordinates, so an in-flight pointer capture must not activate a
		// different category on release.
		st.Canceled = st.Canceled || st.Held || (in.Held && !in.Pressed)
	}
	st.CategoriesRev = in.CategoriesRev
	st.Horizontal = in.Horizontal
	st.Ready = true
	allowPress := st.AllowPress(in.Held, in.Interactive)

	curID := func(idx int) string {
		if idx >= 0 && idx < len(positions) && idAt != nil {
			return idAt(idx)
		}
		return ""
	}
	if !in.Interactive {
		if st.Clear(curID(selected)) {
			selected = -1
		}
		return BarSelectResult{Selected: selected}
	}
	n := len(positions)
	old := selected
	if selected >= n {
		selected = -1
	}
	keyboard := false
	switch in.Key {
	case KeyNext, KeyPrev, KeyHome, KeyEnd:
		if n == 0 {
			selected = -1
		} else {
			selected, keyboard = stepIndexKey(n, selected, in.Key, 0)
		}
	case KeyEscape:
		if selected >= 0 {
			selected = -1
			keyboard = true
		}
	}

	pos, extent := in.LocalX, in.BoundsW
	if in.Horizontal {
		pos, extent = in.LocalY, in.BoundsH
	}
	pressed := in.Pressed && in.PressedInside
	clicked := in.Clicked && allowPress
	pointerIdx := -1
	if allowPress && in.Over && extent > 0 && (in.Moved || pressed || clicked) {
		pointerIdx = nearestPainted(positions, pos/extent, in.Unordered)
	}
	switch {
	case keyboard:
		st.Inspected = ""
	case pointerIdx >= 0 && (in.Moved || pressed):
		selected = pointerIdx
		st.Inspect(curID(selected))
	case !in.Over:
		if st.Clear(curID(selected)) {
			selected = -1
		}
	}
	selID := curID(selected)
	pointerOwned := allowPress && in.Over && st.Inspected != "" && st.Inspected == selID
	activated := ""
	if clicked && pointerIdx >= 0 {
		// Inspection can stay on a different category as the bars move.
		target := curID(pointerIdx)
		st.Commit(target)
		if in.Activatable {
			activated = target
		}
	} else if clicked && !in.Over && in.Activatable {
		// A click without a pointer sample activates the current selection.
		activated = selID
	}
	return BarSelectResult{
		Selected:     selected,
		Activated:    activated,
		Announce:     keyboard && selected >= 0 && old != selected,
		PointerOwned: pointerOwned,
	}
}

// PieSelectInput collects frame input events for pie/donut sector inspection.
type PieSelectInput struct {
	Interactive bool
	Over        bool
	Moved       bool
	Held        bool
	Clicked     bool
	Key         KeyAction
	Enter       bool
}

// PieSelectResult reports updated pie inspection, activation, and announce trigger.
type PieSelectResult struct {
	Inspected string
	Activated string
	Announce  bool
}

// StepPieSelection executes one frame of pie chart pointer and keyboard selection.
func StepPieSelection(
	ptr *PlotPointer,
	inspected string,
	visible []string,
	isVisible func(string) bool,
	hitSector func() string,
	in PieSelectInput,
) PieSelectResult {
	allowPress := ptr.AllowPress(in.Held, in.Interactive)
	if !in.Interactive {
		if ptr.Clear(inspected) {
			inspected = ""
		}
		return PieSelectResult{Inspected: inspected}
	}
	clicked := in.Clicked && allowPress
	keyboard := in.Enter
	announce := false
	if len(visible) > 0 {
		index := kernelbase.StringsIndex(visible, inspected)
		if next, moved := stepIndexKey(len(visible), index, in.Key, 0); moved {
			inspected = visible[next]
			keyboard = true
			announce = next != index
		} else if in.Key == KeyEscape {
			inspected = ""
			keyboard = true
		}
	}
	activated := ""
	switch {
	case keyboard:
		ptr.Inspected = ""
		if in.Enter {
			activated = inspected
		}
	case allowPress && in.Over && (clicked || in.Moved):
		id := ""
		if hitSector != nil {
			id = hitSector()
		}
		if id != "" && isVisible != nil && !isVisible(id) {
			id = ""
		}
		if in.Moved {
			inspected = id
			ptr.Inspect(id)
		}
		if clicked {
			ptr.Commit(id)
			activated = id
		}
	case !in.Over:
		if ptr.Clear(inspected) {
			inspected = ""
		}
	}
	return PieSelectResult{
		Inspected: inspected,
		Activated: activated,
		Announce:  announce,
	}
}

// SparklineSelectState retains hover, touch, keyboard, and settle-wait state for sparklines.
type SparklineSelectState struct {
	PlotPointer
	Hovering    bool
	TouchActive bool
	Keyboard    bool
	Waiting     bool
	Last        int
}

// NewSparklineSelectState returns a sparkline input state initialized with Last=-1.
func NewSparklineSelectState() SparklineSelectState {
	return SparklineSelectState{Last: -1}
}

// SparklineSelectInput collects frame input events for sparkline scrubbing.
type SparklineSelectInput struct {
	Unordered     bool
	Rebound       bool
	Interactive   bool
	Disabled      bool
	FocusLeft     bool
	Over          bool
	Moved         bool
	Pressed       bool
	IsTouch       bool
	PressCanceled bool
	Clicked       bool
	LocalX        float32
	BoundsW       float32
	BoundsH       float32
	Kind          SparklineKind
	Inline        bool
	Key           KeyAction
	KeyActivation bool
	Activatable   bool
}

// SparklineSelectResult reports updated sparkline selection, activation, and announce trigger.
type SparklineSelectResult struct {
	Selected  int
	Activated string
	Announce  bool
}

// StepSparklineSelection executes one frame of sparkline pointer, touch, and keyboard scrubbing.
func StepSparklineSelection(
	st *SparklineSelectState,
	selected int,
	xs []float32,
	idAt func(int) string,
	in SparklineSelectInput,
) SparklineSelectResult {
	if in.Rebound {
		st.Hovering, st.TouchActive, st.Keyboard, st.Last = false, false, false, -1
		st.Waiting = st.Known
	}
	curID := func(idx int) string {
		if idx >= 0 && idx < len(xs) && idAt != nil {
			return idAt(idx)
		}
		return ""
	}
	allowPress := st.AllowPress(in.Pressed, in.Interactive)
	if !in.Interactive {
		if st.Clear(curID(selected)) || st.TouchActive || in.FocusLeft || in.Disabled {
			selected = -1
		}
		st.Hovering, st.TouchActive, st.Keyboard, st.Last = false, false, false, -1
		st.Waiting = st.Known
		return SparklineSelectResult{Selected: selected}
	}

	n := len(xs)
	if selected >= n {
		selected = -1
	}
	if selected < 0 && st.Last >= 0 {
		st.Keyboard = false
		st.TouchActive = false
		st.Last = -1
	}
	if in.FocusLeft {
		st.Keyboard = false
		if !st.Hovering && !st.TouchActive {
			selected = -1
		}
	}

	keyboardActed := false
	step := max(1, (n+5)/6)
	if n > 0 {
		if next, moved := stepIndexKey(n, selected, in.Key, step); moved {
			selected = next
			keyboardActed = true
			st.Keyboard = true
		} else if in.Key == KeyEscape && selected >= 0 {
			selected = -1
			st.Keyboard = false
			keyboardActed = true
		}
	}
	if keyboardActed {
		st.Hovering, st.TouchActive = false, false
		st.Inspected = ""
	}

	keyActivation := in.Activatable && in.KeyActivation
	activated := ""
	if keyActivation {
		// Ending a touch scrub clears the selection below.
		activated = curID(selected)
	}
	clicked := in.Clicked && allowPress && !keyActivation
	canceled := in.PressCanceled || !allowPress
	if in.Moved {
		st.Waiting = false
	}

	nearestAt := func(localX float32) int {
		plot := SparklinePlotRect(Rect{W: in.BoundsW, H: in.BoundsH}, in.Kind, in.Inline)
		if plot.W <= 0 {
			return 0
		}
		frac := kernelbase.Clamp01((localX - plot.X) / plot.W)
		return nearestPainted(xs, frac, in.Unordered)
	}

	hit := -1
	hover := in.Over && !in.IsTouch && !keyboardActed && !keyActivation &&
		(in.Moved || !st.Waiting && !st.Hovering && !st.Keyboard)
	if in.BoundsW > 0 && n > 0 && (clicked || hover || in.Pressed && in.IsTouch) {
		hit = nearestAt(in.LocalX)
	}
	switch {
	case canceled:
		owned := st.Clear(curID(selected)) || st.TouchActive
		st.TouchActive = false
		st.Hovering = in.Over
		if owned && !st.Keyboard {
			selected = -1
		}
	case in.Pressed && in.IsTouch:
		st.TouchActive = true
		st.Keyboard = false
		if hit >= 0 {
			selected = hit
			st.Inspect(curID(selected))
		}
	case st.TouchActive && !in.Pressed:
		st.TouchActive = false
		st.Hovering = in.Over
		if !st.Keyboard {
			selected = -1
		}
		st.Inspected = ""
	default:
		if in.Over && !in.IsTouch {
			if hit >= 0 && hover && (!clicked || in.Moved) {
				selected = hit
				st.Inspect(curID(selected))
				st.Keyboard = false
			}
			st.Hovering = !st.Keyboard
		} else if st.Hovering {
			st.Hovering = false
			if st.Clear(curID(selected)) {
				selected = -1
			}
		}
	}

	announce := keyboardActed && selected >= 0 && selected != st.Last
	st.Last = selected
	if clicked {
		st.Commit(curID(hit))
		if in.Activatable {
			activated = curID(hit)
		}
	}
	return SparklineSelectResult{
		Selected:  selected,
		Activated: activated,
		Announce:  announce,
	}
}
