package testkit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccessCenter returns the midpoint of info.Bounds in DIPs.
func AccessCenter(info ui.AccessInfo) ui.Point {
	return ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	}
}

// MustFindAccess returns the accessibility node with accessible name label or
// fails t.
func MustFindAccess(t testing.TB, h *Harness, label string) ui.AccessInfo {
	t.Helper()
	info, ok := h.AccessNamed(label)
	if !ok {
		t.Fatalf("testkit: AccessNamed(%q): node not found", label)
	}
	return info
}

// MustFindAccess returns the accessibility node with accessible name label or
// fails the test.
func (h *Harness) MustFindAccess(label string) ui.AccessInfo {
	h.t.Helper()
	return MustFindAccess(h.t, h, label)
}

// MustClickAccess finds the accessibility node named label, verifies it has
// non-empty bounds, clicks its center, and returns the node.
func MustClickAccess(t testing.TB, h *Harness, label string) ui.AccessInfo {
	t.Helper()
	info := MustFindAccess(t, h, label)
	if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("testkit: MustClickAccess(%q): empty bounds %+v", label, info.Bounds)
	}
	h.ClickAt(AccessCenter(info))
	return info
}

// MustClickAccess finds the accessibility node named label, clicks its center,
// and returns the node.
func (h *Harness) MustClickAccess(label string) ui.AccessInfo {
	h.t.Helper()
	return MustClickAccess(h.t, h, label)
}

// MustClickRole finds the first accessibility node matching role and label,
// verifies it has non-empty bounds, clicks its center, and returns the node.
func MustClickRole(t testing.TB, h *Harness, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	info, ok := h.AccessByRole(role, label)
	if !ok {
		t.Fatalf("testkit: AccessByRole(%v, %q): node not found", role, label)
	}
	if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("testkit: MustClickRole(%v, %q): empty bounds %+v", role, label, info.Bounds)
	}
	h.ClickAt(AccessCenter(info))
	return info
}

// MustClickRole finds the first accessibility node matching role and label,
// clicks its center, and returns the node.
func (h *Harness) MustClickRole(role ui.AccessRole, label string) ui.AccessInfo {
	h.t.Helper()
	return MustClickRole(h.t, h, role, label)
}

// ClickRect clicks the midpoint of r in DIPs.
func ClickRect(h *Harness, r ui.Rect) {
	h.ClickRect(r)
}

// ClickRect clicks the midpoint of r in DIPs.
func (h *Harness) ClickRect(r ui.Rect) {
	h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
}

// DragBetween drags the primary pointer from (x0, y0) to (x1, y1) across steps
// linear moves and releases at (x1, y1).
func DragBetween(h *Harness, x0, y0, x1, y1 float32, steps int) {
	h.DragBetween(x0, y0, x1, y1, steps)
}

// DragBetween drags the primary pointer from (x0, y0) to (x1, y1) across steps
// linear moves and releases at (x1, y1).
func (h *Harness) DragBetween(x0, y0, x1, y1 float32, steps int) {
	if steps < 1 {
		steps = 1
	}
	start := ui.Point{X: x0, Y: y0}
	h.MoveTo(start)
	h.Press(start, 0)
	for i := 1; i <= steps; i++ {
		frac := float32(i) / float32(steps)
		h.MoveTo(ui.Point{
			X: x0 + (x1-x0)*frac,
			Y: y0 + (y1-y0)*frac,
		})
	}
	h.Release(ui.Point{X: x1, Y: y1})
}

// DisabledContractConfig configures AssertDisabledContractWith for widgets that
// also require custom action invocation or internal state churn checks.
type DisabledContractConfig struct {
	Build         func() ui.Element
	ChurnInternal func(h *Harness)
	Trigger       func(h *Harness)
	Fires         func() int
}

// AssertDisabledContract verifies the native Element.Disabled contract for the
// widget returned by build:
//  1. Caller-chained .Disabled(true) marks the widget disabled, prevents focus,
//     and survives settled frames without being cleared by internal state.
//  2. Flipping caller .Disabled(false) restores enabled accessibility state.
//  3. An ancestor container's .Disabled(sig) propagates disabled state cleanly
//     and restores interactivity when cleared.
func AssertDisabledContract(t testing.TB, build func() ui.Element) {
	t.Helper()
	AssertDisabledContractWith(t, DisabledContractConfig{Build: build})
}

// AssertDisabledContractWith verifies the native Element.Disabled contract with
// optional internal state churn and action trigger assertions.
func AssertDisabledContractWith(t testing.TB, cfg DisabledContractConfig) {
	t.Helper()
	if cfg.Build == nil {
		t.Fatal("testkit: AssertDisabledContract requires a non-nil Build function")
	}

	// Phase 1: capture baseline enabled nodes (dis=false), then toggle dis=true
	// (surviving churn & blocking interaction), then toggle dis=false and confirm
	// every newly disabled node recovers and fires again.
	dis := ui.NewSignal(false)
	h := New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			el := cfg.Build()
			if !el.Valid() {
				t.Fatal("testkit: AssertDisabledContract build returned invalid ui.Element")
			}
			el.Disabled(dis)
		})
	}, WithSize(360, 180), WithReduceMotion(true))

	h.SettleFrames(2)
	baselineEnabled := collectEnabledAccessKeys(h)

	dis.Set(true)
	h.SettleFrames(2)
	newlyDisabled := collectNewlyDisabledNodes(h, baselineEnabled)
	if len(newlyDisabled) == 0 {
		t.Fatal("testkit: AssertDisabledContract: expected at least one newly disabled accessibility node after .Disabled(true)")
	}
	if cfg.ChurnInternal != nil {
		cfg.ChurnInternal(h)
		h.SettleFrames(2)
	}
	beforeFires := 0
	if cfg.Fires != nil {
		beforeFires = cfg.Fires()
	}
	if cfg.Trigger != nil {
		cfg.Trigger(h)
	} else {
		for _, node := range newlyDisabled {
			if node.info.Bounds.W > 0 && node.info.Bounds.H > 0 {
				h.ClickAt(AccessCenter(node.info))
				break
			}
		}
	}
	if cfg.Fires != nil && cfg.Fires() != beforeFires {
		t.Fatalf("testkit: AssertDisabledContract: widget fired while .Disabled(true) (%d -> %d)", beforeFires, cfg.Fires())
	}
	for _, want := range newlyDisabled {
		cur, ok := findAccessByKey(h, want.key)
		if !ok {
			t.Fatalf("testkit: AssertDisabledContract: disabled node %+v vanished", want.key)
		}
		if !cur.Disabled {
			t.Fatalf("testkit: AssertDisabledContract: node %+v lost Disabled=true during churn/interaction", want.key)
		}
		if cur.Focused {
			t.Fatalf("testkit: AssertDisabledContract: disabled node %+v unexpectedly received focus", want.key)
		}
	}

	dis.Set(false)
	h.SettleFrames(2)
	for _, want := range newlyDisabled {
		cur, ok := findAccessByKey(h, want.key)
		if !ok {
			t.Fatalf("testkit: AssertDisabledContract: node %+v missing after .Disabled(false)", want.key)
		}
		if cur.Disabled {
			t.Fatalf("testkit: AssertDisabledContract: node %+v remained Disabled=true after .Disabled(false)", want.key)
		}
	}
	if cfg.Trigger != nil {
		enabledBefore := 0
		if cfg.Fires != nil {
			enabledBefore = cfg.Fires()
		}
		cfg.Trigger(h)
		if cfg.Fires != nil && cfg.Fires() <= enabledBefore {
			t.Fatalf("testkit: AssertDisabledContract: widget did not fire after .Disabled(false) (count=%d)", cfg.Fires())
		}
	} else if cur, ok := findAccessByKey(h, newlyDisabled[0].key); ok && cur.Bounds.W > 0 && cur.Bounds.H > 0 {
		h.ClickAt(AccessCenter(cur))
	}
	h.AssertClean()

	// Phase 2: ancestor container .Disabled(parentDis) toggles false -> true -> false.
	parentDis := ui.NewSignal(false)
	h2 := New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Padding(16)).Disabled(parentDis).Children(func() {
			el := cfg.Build()
			if !el.Valid() {
				t.Fatal("testkit: AssertDisabledContract build returned invalid ui.Element")
			}
		})
	}, WithSize(360, 180), WithReduceMotion(true))

	h2.SettleFrames(2)
	ancBaseline := collectEnabledAccessKeys(h2)
	parentDis.Set(true)
	h2.SettleFrames(2)
	ancNewlyDisabled := collectNewlyDisabledNodes(h2, ancBaseline)
	if len(ancNewlyDisabled) == 0 {
		t.Fatal("testkit: AssertDisabledContract: ancestor .Disabled(true) did not disable widget")
	}
	ancBeforeFires := 0
	if cfg.Fires != nil {
		ancBeforeFires = cfg.Fires()
	}
	if cfg.Trigger != nil {
		cfg.Trigger(h2)
		if cfg.Fires != nil && cfg.Fires() != ancBeforeFires {
			t.Fatalf("testkit: AssertDisabledContract: widget fired while ancestor .Disabled(true) (%d -> %d)", ancBeforeFires, cfg.Fires())
		}
	}
	parentDis.Set(false)
	h2.SettleFrames(2)
	for _, want := range ancNewlyDisabled {
		cur, ok := findAccessByKey(h2, want.key)
		if !ok {
			t.Fatalf("testkit: AssertDisabledContract: node %+v vanished after ancestor re-enabled", want.key)
		}
		if cur.Disabled {
			t.Fatalf("testkit: AssertDisabledContract: node %+v remained Disabled=true after ancestor re-enabled", want.key)
		}
	}
	if cfg.Trigger != nil {
		afterBefore := 0
		if cfg.Fires != nil {
			afterBefore = cfg.Fires()
		}
		cfg.Trigger(h2)
		if cfg.Fires != nil && cfg.Fires() <= afterBefore {
			t.Fatalf("testkit: AssertDisabledContract: widget did not fire after ancestor re-enabled (count=%d)", cfg.Fires())
		}
	}
	h2.AssertClean()
}

type accessNodeKey struct {
	role       ui.AccessRole
	name       string
	occurrence int
}

type keyedAccessNode struct {
	key  accessNodeKey
	info ui.AccessInfo
}

func indexedAccessNodes(h *Harness) []keyedAccessNode {
	all := h.AccessAll()
	counts := make(map[struct {
		r ui.AccessRole
		n string
	}]int, len(all))
	out := make([]keyedAccessNode, 0, len(all))
	for _, a := range all {
		pair := struct {
			r ui.AccessRole
			n string
		}{a.Role, a.Name}
		occ := counts[pair]
		counts[pair] = occ + 1
		out = append(out, keyedAccessNode{
			key:  accessNodeKey{role: a.Role, name: a.Name, occurrence: occ},
			info: a,
		})
	}
	return out
}

func collectEnabledAccessKeys(h *Harness) map[accessNodeKey]bool {
	out := map[accessNodeKey]bool{}
	for _, n := range indexedAccessNodes(h) {
		if !n.info.Disabled {
			out[n.key] = true
		}
	}
	return out
}

func collectNewlyDisabledNodes(h *Harness, baselineEnabled map[accessNodeKey]bool) []keyedAccessNode {
	var out []keyedAccessNode
	for _, n := range indexedAccessNodes(h) {
		if n.info.Disabled && baselineEnabled[n.key] {
			out = append(out, n)
		}
	}
	return out
}

func findAccessByKey(h *Harness, want accessNodeKey) (ui.AccessInfo, bool) {
	for _, n := range indexedAccessNodes(h) {
		if n.key == want {
			return n.info, true
		}
	}
	return ui.AccessInfo{}, false
}
