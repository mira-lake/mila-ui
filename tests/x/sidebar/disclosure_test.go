package sidebar_test

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// hostChanges publishes edits to caller-owned slices on the window thread.
type hostChanges struct {
	window  *ui.Context
	changed *ui.Signal[struct{}]
}

func (h *hostChanges) track() {
	if h.changed == nil {
		h.window = ui.Current()
		h.changed = ui.NewSignal(struct{}{})
	}
	h.changed.Get()
}
func (h *hostChanges) refresh() { h.changed.Notify() }
func (h *hostChanges) publish() { h.window.Post(h.refresh) }

func TestSidebarBranchDisclosureOptionDoesNotChangeLeafActivation(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "items", Label: "Items", Selectable: true, Children: []sidebar.SidebarNode{{ID: "child", Label: "Child"}}},
	}
	calls := 0
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			SeparateBranchDisclosure: true, SelectedID: prop.Str("items"), OnSelect: func(string) { defer data.refresh(); calls++ },
		}).Style(style.Width(260)).Style(style.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(300, 340)).Tester
	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("selectable branch did not notify on repeat activation: %d calls", calls)
	}
	nodes[0].Children = nil
	data.publish()
	tt.Frame()
	if err := tt.Click("Items"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("branch-only repeat activation survived the change to a leaf: %d calls", calls)
	}
}

func TestSidebarDisabledRowActionDoesNotTrapTab(t *testing.T) {
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "item", Label: "Item"}}, sidebar.Options{
			Label: prop.Str("Navigation"), SelectedID: prop.Str("item"),
			Trailing: func(_ string, row ui.Element) {
				sidebar.StyleRowAction(row, ui.Button("Unavailable action").Disabled(true), false)
			},
		}).Style(style.Width(260)).Style(style.Height(240))
		ui.Button("After sidebar")
	}, testkit.WithoutTheme(), testkit.WithSize(300, 340)).Tester
	if err := tt.Click("Item"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After sidebar") {
		t.Fatal("disabled trailing action intercepted Tab from the row")
	}
}

func TestSidebarTabRevealsActionAfterPointerLeavesFocusedRow(t *testing.T) {
	var actionFocused bool
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, []sidebar.SidebarNode{{ID: "item", Label: "Item"}}, sidebar.Options{
			Label: prop.Str("Navigation"), SelectedID: prop.Str("item"),
			Trailing: func(_ string, row ui.Element) {
				action := sidebar.StyleRowAction(row, ui.Button("Item action"), false)
				action.OnFocus(func(in bool) { actionFocused = in })
			},
		}).Style(style.Width(260)).Style(style.Height(240))
		ui.Button("After sidebar")
	}, testkit.WithoutTheme(), testkit.WithSize(300, 340)).Tester
	if err := tt.Click("Item"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 290, Y: 320})
	tt.Key(0, ui.KeyTab)
	if !actionFocused {
		t.Fatal("Tab could not reveal the action after pointer exit")
	}
}

// chevronAngleDeg recovers the rendered rotation angle (in degrees, [-180, 180))
// of a non-selectable sidebar branch row's trailing ChevronDown glyph from its
// painted pixels using principal-axis covariance and apex orientation.
func chevronAngleDeg(t *testing.T, img *image.RGBA, row ui.Rect) float64 {
	t.Helper()
	b := img.Bounds()
	cx := int(math.Round(float64(row.X + row.W - 19)))
	cy := int(math.Round(float64(row.Y + row.H/2)))
	x0, x1 := max(b.Min.X, cx-8), min(b.Max.X-1, cx+8)
	y0, y1 := max(b.Min.Y, cy-8), min(b.Max.Y-1, cy+8)

	// Sample the four outer corners of the 17x17 chevron box for row background.
	corners := [4]image.Point{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}}
	var bgR, bgG, bgB float64
	for _, pt := range corners {
		c := img.RGBAAt(pt.X, pt.Y)
		bgR += float64(c.R)
		bgG += float64(c.G)
		bgB += float64(c.B)
	}
	bgR /= 4
	bgG /= 4
	bgB /= 4

	var wSum, sx, sy float64
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := img.RGBAAt(x, y)
			dr := float64(c.R) - bgR
			dg := float64(c.G) - bgG
			db := float64(c.B) - bgB
			d := math.Sqrt(dr*dr + dg*dg + db*db)
			if d <= 8 {
				continue
			}
			wSum += d
			sx += d * float64(x)
			sy += d * float64(y)
		}
	}
	if wSum == 0 {
		t.Fatalf("missing rendered chevron pixels in box [%d..%d, %d..%d] for row %+v", x0, x1, y0, y1, row)
	}
	mx, my := sx/wSum, sy/wSum

	var mxx, myy, mxy float64
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := img.RGBAAt(x, y)
			dr := float64(c.R) - bgR
			dg := float64(c.G) - bgG
			db := float64(c.B) - bgB
			d := math.Sqrt(dr*dr + dg*dg + db*db)
			if d <= 8 {
				continue
			}
			dx, dy := float64(x)-mx, float64(y)-my
			mxx += d * dx * dx
			myy += d * dy * dy
			mxy += d * dx * dy
		}
	}
	mxx /= wSum
	myy /= wSum
	mxy /= wSum

	phi := 0.5 * math.Atan2(2*mxy, mxx-myy)
	cPhi, sPhi := math.Cos(phi), math.Sin(phi)
	var mu21 float64
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := img.RGBAAt(x, y)
			dr := float64(c.R) - bgR
			dg := float64(c.G) - bgG
			db := float64(c.B) - bgB
			d := math.Sqrt(dr*dr + dg*dg + db*db)
			if d <= 8 {
				continue
			}
			dx, dy := float64(x)-mx, float64(y)-my
			u := dx*cPhi + dy*sPhi
			v := -dx*sPhi + dy*cPhi
			mu21 += d * u * u * v
		}
	}
	deg := phi * 180 / math.Pi
	if mu21 > 0 {
		if deg > 0 {
			deg -= 180
		} else {
			deg += 180
		}
	}
	return deg
}

func assertAngleNear(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	diff := math.Mod(got-want+540, 360) - 180
	if math.Abs(diff) > tol {
		t.Fatalf("%s chevron angle = %.1f deg, want %.1f +/- %.1f deg", label, got, want, tol)
	}
}

func TestSidebarAccordionHeightAndChevronSyncWithReducedMotion(t *testing.T) {
	makeNodes := func() []sidebar.SidebarNode {
		return []sidebar.SidebarNode{
			{
				ID:       "release",
				Label:    "Release",
				Expanded: true,
				Children: []sidebar.SidebarNode{
					{ID: "prod", Label: "Production"},
					{ID: "stage", Label: "Staging"},
					{ID: "canary", Label: "Canary"},
				},
			},
			{
				ID:       "integration",
				Label:    "Integration",
				Expanded: false,
				Children: []sidebar.SidebarNode{
					{ID: "webhooks", Label: "Webhooks"},
				},
			},
			{
				ID:       "alerts",
				Label:    "Alerts",
				Expanded: false,
				Children: []sidebar.SidebarNode{
					{ID: "rules", Label: "Rules"},
				},
			},
		}
	}

	t.Run("animated-motion-sync", func(t *testing.T) {
		nodes := makeNodes()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     prop.Str("prod"),
				AnimateChanges: true,
				Accordion:      true,
			}).Style(style.Width(280), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 400), testkit.WithReduceMotion(false)).Tester

		relStart, okR := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integStart, okI := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if !okR || !okI {
			t.Fatal("missing initial accordion branch rows")
		}
		startImg := tt.Image()
		assertAngleNear(t, "initial Release", chevronAngleDeg(t, startImg, relStart.Bounds), 0, 10)
		assertAngleNear(t, "initial Integration", chevronAngleDeg(t, startImg, integStart.Bounds), -90, 10)

		if err := tt.Click("Integration"); err != nil {
			t.Fatalf("click Integration: %v", err)
		}

		// Early in DisclosureReveal (200ms, EaseOut), both height collapse and
		// chevron rotation must be clearly mid-flight between their start and end poses.
		probe := motion.DisclosureReveal().Duration / 6
		tt.Advance(probe)
		relMid, okR := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integMid, okI := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if !okR || !okI {
			t.Fatal("missing mid-flight accordion branch rows")
		}
		midAnimating := tt.Animating()
		midImg := tt.Image()
		relMidDeg := chevronAngleDeg(t, midImg, relMid.Bounds)
		integMidDeg := chevronAngleDeg(t, midImg, integMid.Bounds)

		// After settling past DisclosureReveal, both row position and chevrons settle.
		tt.Advance(motion.DisclosureReveal().Duration + 100*time.Millisecond)
		relEnd, okR := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integEnd, okI := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if !okR || !okI {
			t.Fatal("missing settled accordion branch rows")
		}
		endImg := tt.Image()
		if integEnd.Bounds.Y >= integStart.Bounds.Y-40 {
			t.Fatalf("Integration did not shift up after Release collapsed: start=%g end=%g", integStart.Bounds.Y, integEnd.Bounds.Y)
		}
		if !midAnimating || math.Abs(float64(integMid.Bounds.Y-integEnd.Bounds.Y)) < 4 || math.Abs(float64(integMid.Bounds.Y-integStart.Bounds.Y)) < 4 {
			t.Fatalf("accordion height did not animate in step with DisclosureReveal: startY=%g midY=%g endY=%g midAnimating=%v",
				integStart.Bounds.Y, integMid.Bounds.Y, integEnd.Bounds.Y, midAnimating)
		}
		if relMidDeg <= -75 || relMidDeg >= -15 {
			t.Fatalf("Release chevron was not mid-rotation during DisclosureReveal: got %.1f deg (want strictly in (-75, -15))", relMidDeg)
		}
		if integMidDeg <= -75 || integMidDeg >= -15 {
			t.Fatalf("Integration chevron was not mid-rotation during DisclosureReveal: got %.1f deg (want strictly in (-75, -15))", integMidDeg)
		}
		assertAngleNear(t, "settled Release", chevronAngleDeg(t, endImg, relEnd.Bounds), -90, 10)
		assertAngleNear(t, "settled Integration", chevronAngleDeg(t, endImg, integEnd.Bounds), 0, 10)
		if tt.Animating() {
			t.Fatal("accordion kept animating after DisclosureReveal completed")
		}
	})

	t.Run("animate-changes-disabled-snaps", func(t *testing.T) {
		nodes := makeNodes()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     prop.Str("prod"),
				AnimateChanges: false,
				Accordion:      true,
			}).Style(style.Width(280), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 400), testkit.WithReduceMotion(false)).Tester

		relStart, _ := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integStart, _ := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		startImg := tt.Image()
		assertAngleNear(t, "initial Release", chevronAngleDeg(t, startImg, relStart.Bounds), 0, 10)
		assertAngleNear(t, "initial Integration", chevronAngleDeg(t, startImg, integStart.Bounds), -90, 10)

		if err := tt.Click("Integration"); err != nil {
			t.Fatalf("click Integration: %v", err)
		}
		relNow, _ := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integNow, _ := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if integNow.Bounds.Y >= integStart.Bounds.Y-40 {
			t.Fatalf("AnimateChanges=false accordion did not snap height immediately: startY=%g nowY=%g", integStart.Bounds.Y, integNow.Bounds.Y)
		}
		nowImg := tt.Image()
		assertAngleNear(t, "snapped Release", chevronAngleDeg(t, nowImg, relNow.Bounds), -90, 10)
		assertAngleNear(t, "snapped Integration", chevronAngleDeg(t, nowImg, integNow.Bounds), 0, 10)
		if tt.Animating() {
			t.Fatal("AnimateChanges=false accordion started an animation")
		}
	})

	t.Run("reduced-motion-snaps", func(t *testing.T) {
		nodes := makeNodes()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     prop.Str("prod"),
				AnimateChanges: true,
				Accordion:      true,
			}).Style(style.Width(280), style.Height(360))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 400), testkit.WithReduceMotion(true)).Tester

		relStart, _ := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integStart, _ := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		startImg := tt.Image()
		assertAngleNear(t, "initial Release", chevronAngleDeg(t, startImg, relStart.Bounds), 0, 10)
		assertAngleNear(t, "initial Integration", chevronAngleDeg(t, startImg, integStart.Bounds), -90, 10)

		if err := tt.Click("Integration"); err != nil {
			t.Fatalf("click Integration: %v", err)
		}
		relNow, _ := tt.AccessByRole(ui.RoleTreeItem, "Release")
		integNow, _ := tt.AccessByRole(ui.RoleTreeItem, "Integration")
		if integNow.Bounds.Y >= integStart.Bounds.Y-40 {
			t.Fatalf("reduced-motion accordion did not snap immediately: startY=%g nowY=%g", integStart.Bounds.Y, integNow.Bounds.Y)
		}
		nowImg := tt.Image()
		assertAngleNear(t, "snapped Release", chevronAngleDeg(t, nowImg, relNow.Bounds), -90, 10)
		assertAngleNear(t, "snapped Integration", chevronAngleDeg(t, nowImg, integNow.Bounds), 0, 10)
		if tt.Animating() {
			t.Fatal("reduced-motion accordion started an animation")
		}
	})
}
