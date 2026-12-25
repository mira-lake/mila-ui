package filetree_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func disclosureRect(h *testkit.Harness, label string, rtl bool) ui.Rect {
	row := h.MustAccessByRole(ui.RoleTreeItem, label).Bounds
	x := row.X + 15
	if rtl {
		x = row.X + row.W - 15
	}
	return ui.Rect{X: x - 7, Y: row.Center().Y - 7, W: 14, H: 14}
}

// Measure the long axis of the rendered chevron. Its ink starts vertical
// and becomes horizontal, turning in opposite directions in LTR and RTL.
func disclosureAngle(t *testing.T, h *testkit.Harness, rect ui.Rect, rtl bool) float64 {
	t.Helper()
	img := h.Image()
	x0, y0 := int(rect.X), int(rect.Y)
	bg := float64(img.RGBAAt(x0, y0).R)
	var a, b float64
	for y := range 14 {
		for x := range 14 {
			w := math.Abs(float64(img.RGBAAt(x0+x, y0+y).R) - bg)
			dx, dy := float64(x)-6.5, float64(y)-6.5
			a += w * (dy*dy - dx*dx)
			b -= w * 2 * dx * dy
		}
	}
	if a == 0 && b == 0 {
		t.Fatal("missing disclosure ink")
	}
	if rtl {
		b = -b
	}
	angle := math.Atan2(b, a) * 90 / math.Pi
	if angle < -45 {
		angle += 180
	}
	return angle
}

func assertDisclosureIdle(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("disclosure not idle: animating=%v requested=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestDisclosureTurn(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			st := outlineTestTree()
			st.Nodes[0].Expanded = false
			rtl := dir == ui.RightToLeft
			h := testkit.New(t, func() {
				filetree.FileTree(&st, filetree.Options{
					Label: prop.Str("Files"), HideHeader: true, Height: 160,
				})
			}, testkit.WithSize(320, 180))
			h.SetDirection(dir)
			h.Frame()
			assertDisclosureIdle(t, h)
			r := disclosureRect(h, "src", rtl)
			closedPixels := ftCloneRect(h.Image(), r)
			if a := disclosureAngle(t, h, r, rtl); math.Abs(a) > 2 {
				t.Fatalf("initial collapsed angle %.1f, want ~0", a)
			}
			h.ClickAt(r.Center())
			row := h.MustAccessByRole(ui.RoleTreeItem, "src")
			if !row.Expandable || !row.Expanded || !h.HasText("one.go") || !h.Animating() {
				t.Fatal("content and accessibility must expand as soon as the turn begins")
			}
			h.Frame()
			mid := disclosureAngle(t, h, r, rtl)
			if mid < 15 || mid > 70 {
				t.Fatalf("opening angle %.1f", mid)
			}
			h.ClickAt(r.Center())
			back := disclosureAngle(t, h, r, rtl)
			if math.Abs(mid-back) > 22 || !h.Animating() || h.HasText("one.go") || h.MustAccessByRole(ui.RoleTreeItem, "src").Expanded {
				t.Fatalf("reversal jumped from %.1f to %.1f or deferred collapse", mid, back)
			}
			h.SettleFrames(2)
			if a := disclosureAngle(t, h, r, rtl); a <= 0 || a >= back {
				t.Fatalf("not turning back: %.1f -> %.1f", back, a)
			}
			h.SettleMotion(240 * time.Millisecond)
			if !bytes.Equal(closedPixels, ftCloneRect(h.Image(), r)) {
				t.Fatal("settled collapse pixels differ from initial resting chevron")
			}
			h.ClickAt(r.Center())
			h.SettleMotion(240 * time.Millisecond)
			if a := disclosureAngle(t, h, r, rtl); math.Abs(a-90) > 2 {
				t.Fatalf("settled expanded angle %.1f, want ~90", a)
			}
			assertDisclosureIdle(t, h)

			h.Key(0, ui.KeyHome)
			collapse := ui.KeyLeft
			if rtl {
				collapse = ui.KeyRight
			}
			h.Key(0, collapse)
			if !h.Focused("Files") || st.Selected != "src" || h.HasText("one.go") || !h.Animating() {
				t.Fatal("keyboard collapse lost the tree cursor, focus or motion")
			}
			h.SettleMotion(240 * time.Millisecond)
			if a := disclosureAngle(t, h, r, rtl); math.Abs(a) > 2 {
				t.Fatalf("keyboard collapse angle %.1f, want ~0", a)
			}
			assertDisclosureIdle(t, h)
		})
	}
}

func TestDisclosureStop(t *testing.T) {
	for _, mode := range []string{"system", "policy", "scoped", "disabled", "late-disabled", "hidden", "clipped", "unmounted", "inactive", "window"} {
		t.Run(mode, func(t *testing.T) {
			st := outlineTestTree()
			route := newTreeRoute(mode, false)
			policy := ui.NewSignal(motion.Policy{})
			scopedApp := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{}))
			h := testkit.New(t, func() {
				motion.Adopt(policy)
				theme.WithAppearance(scopedApp, func() {
					route.build(func() {
						filetree.FileTree(&st, filetree.Options{HideHeader: true, Height: 160})
					})
				})
			}, testkit.WithSize(320, 310))
			h.Frame()
			assertDisclosureIdle(t, h)
			r := disclosureRect(h, "src", false)
			open := ftCloneRect(h.Image(), r)
			h.ClickAt(r.Center())
			h.Frame()
			if !h.Animating() || st.Nodes[0].Expanded {
				t.Fatal("expected active collapse")
			}
			switch mode {
			case "system":
				h.SetReduceMotion(true)
			case "policy":
				policy.Set(motion.Policy{ReduceMotion: true})
			case "scoped":
				scopedApp.Set(theme.NewAppearance(theme.AppearanceOptions{ReduceMotion: true}))
			case "inactive":
				h.SetWindowActive(false)
			default:
				route.set(h, true)
			}
			h.Frame()
			assertDisclosureIdle(t, h)
			if mode == "system" || mode == "policy" || mode == "scoped" {
				if a := disclosureAngle(t, h, r, false); math.Abs(a) > 1 {
					t.Fatalf("reduced motion left the arrow at %.1f degrees", a)
				}
			}
			st.Nodes[0].Expanded = true
			st.Invalidate()
			h.Frame()
			if h.Timers() != 0 || h.Animating() {
				t.Fatal("disclosure animated while stopped")
			}
			// Let the new child rows finish their initial frame callbacks.
			h.Frame()
			assertDisclosureIdle(t, h)
			switch mode {
			case "system":
				h.SetReduceMotion(false)
			case "policy":
				policy.Set(motion.Policy{})
			case "scoped":
				scopedApp.Set(theme.NewAppearance(theme.AppearanceOptions{}))
			case "inactive":
				h.SetWindowActive(true)
			default:
				route.set(h, false)
			}
			h.Frame()
			assertDisclosureIdle(t, h)
			if !bytes.Equal(open, ftCloneRect(h.Image(), r)) {
				t.Fatal("restoring tree replayed the previous turn")
			}
		})
	}
}

func TestDisclosureOwnerChange(t *testing.T) {
	a, b := outlineTestTree(), outlineTestTree()
	owner := ui.NewSignal(&a)
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(st *filetree.State) {
			filetree.FileTree(st, filetree.Options{HideHeader: true, Height: 160})
		})
	}, testkit.WithSize(320, 180))
	h.Frame()
	r := disclosureRect(h, "src", false)
	initial := ftCloneRect(h.Image(), r)
	h.ClickAt(r.Center())
	h.Frame()
	if !h.Animating() {
		t.Fatal("missing initial collapse")
	}
	owner.Set(&b)
	h.Frame()
	assertDisclosureIdle(t, h)
	if !bytes.Equal(initial, ftCloneRect(h.Image(), r)) {
		t.Fatal("replacement tree inherited motion for the same item")
	}
	owner.Set(&a)
	h.Frame()
	assertDisclosureIdle(t, h)
	if h.HasText("one.go") || bytes.Equal(initial, ftCloneRect(h.Image(), r)) {
		t.Fatal("previous owner did not return collapsed")
	}
}

func TestDisclosureVirtualRows(t *testing.T) {
	st := filetree.State{}
	for i := range 1000 {
		name := fmt.Sprintf("dir-%d", i)
		st.Nodes = append(st.Nodes, &filetree.FileNode{
			ID: name, Name: name, Path: "/" + name, Directory: true, Loaded: true,
			Children: []*filetree.FileNode{{ID: name + "-child", Name: "child", Path: "/" + name + "/child"}},
		})
	}
	// Keep the native scrollbar flash timer out of the component idle check.
	h := testkit.New(t, func() {
		filetree.FileTree(&st, filetree.Options{Label: prop.Str("Files"), HideHeader: true, Frameless: true, Height: 144})
	},
		testkit.WithPreferences(ui.Preferences{AlwaysShowScrollbars: true}), testkit.WithSize(320, 180))
	h.Frame()
	assertDisclosureIdle(t, h)
	r := disclosureRect(h, "dir-0", false)
	closed := ftCloneRect(h.Image(), r)
	h.ClickAt(r.Center())
	h.Frame()
	budget := testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero, Shaped: testkit.Zero, Restyled: testkit.Zero,
		Bindings: testkit.AtMost(1), Painted: testkit.AtMost(10),
	}
	if delta := h.AssertBudget("one arrow", budget, h.Frame); delta.Painted == 0 || !h.Animating() {
		t.Fatal("expected a moving arrow before scrolling")
	}
	// Scroll over the arrow gutter to avoid the label's tooltip delay.
	h.Scroll(r.Center(), 0, 1200)
	h.Frame()
	assertDisclosureIdle(t, h)
	if h.HasText("dir-0") {
		t.Fatal("first row did not leave the viewport")
	}
	st.Nodes[0].Expanded = false
	st.Invalidate()
	h.Frame()
	assertDisclosureIdle(t, h)
	h.Scroll(r.Center(), 0, -1200)
	h.Frame()
	assertDisclosureIdle(t, h)
	if !h.HasText("dir-0") || !bytes.Equal(closed, ftCloneRect(h.Image(), r)) {
		t.Fatal("first row did not return at its new resting angle")
	}
	// Six rows fit. Expanding all roots leaves just three visible arrows.
	for _, n := range st.Nodes {
		n.Expanded = true
	}
	st.Invalidate()
	h.Frame()
	h.Frame()
	budget.Bindings, budget.Painted = testkit.AtMost(3), testkit.AtMost(18)
	h.AssertBudget("visible arrows", budget, h.Frame)
	for _, label := range []string{"dir-0", "dir-1", "dir-2"} {
		if a := disclosureAngle(t, h, disclosureRect(h, label, false), false); a <= 0 || a >= 90 {
			t.Fatalf("bulk expansion of %s: got %.1f degrees", label, a)
		}
	}
	h.SettleMotion(240 * time.Millisecond)
	assertDisclosureIdle(t, h)
	h.AssertBudget("rest", testkit.Budget{Painted: testkit.Zero, Bindings: testkit.Zero}, h.Frame)
}

func TestFileTreeTrailingClickWithHoverCardDoesNotToggleFolder(t *testing.T) {
	st := outlineTestTree()
	st.Nodes[0].Expanded = false
	var tagEl ui.Element
	h := testkit.New(t, func() {
		tree := filetree.FileTree(&st, filetree.Options{
			Label:       prop.Str("Files"),
			HideHeader:  true,
			Height:      160,
			FolderClick: filetree.FileTreeFolderClickToggle,
			Trailing: func(item filetree.Item) {
				el := ui.Text("meta")
				if item.ID == "src" {
					tagEl = el
				}
			},
		})
		hovercard.HoverCard(tree, hovercard.Options{}, func() {
			ui.Text("Tree details")
		})
	}, testkit.WithSize(320, 180))
	h.Frame()
	if !tagEl.Valid() {
		t.Fatal("missing trailing element")
	}
	h.ClickAt(tagEl.Bounds().Center())
	h.Frame()
	if st.Nodes[0].Expanded {
		t.Fatal("clicking Trailing slot toggled directory when HoverCard shared FileTree root")
	}
}
