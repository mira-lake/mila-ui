package sidebar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func makeLongSidebarNodes(groups, itemsPerGroup int, open []bool) []sidebar.SidebarNode {
	nodes := make([]sidebar.SidebarNode, 0, groups)
	for g := range groups {
		children := make([]sidebar.SidebarNode, 0, itemsPerGroup)
		for i := range itemsPerGroup {
			id := fmt.Sprintf("item-%d-%d", g, i)
			children = append(children, sidebar.SidebarNode{
				ID:    id,
				Label: fmt.Sprintf("Item %d-%d", g, i),
			})
		}
		nodes = append(nodes, sidebar.SidebarNode{
			ID:       fmt.Sprintf("group-%d", g),
			Label:    fmt.Sprintf("Group %d", g),
			Section:  true,
			Open:     &open[g],
			Children: children,
		})
	}
	return nodes
}

func TestSidebarRevealSelectedScrollsOwnPaneAndRespectsManualScroll(t *testing.T) {
	open := []bool{true, true, true, true}
	nodes := makeLongSidebarNodes(4, 10, open)
	selected := "item-3-8"
	navScroll, outerScroll := ui.NewScrollState(), ui.NewScrollState()
	mounted := true
	builds := 0

	var data hostChanges
	tt := testkit.New(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(false))
		ui.ScrollView().Key("outer").Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outerScroll).Children(func() {
			ui.Box().Style(s.Height(120))
			ui.Show(func() bool { data.track(); return mounted }, func() {

				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return nodes
				}, sidebar.Options{
					Label:          prop.Str("Navigation"),
					SelectedID:     func() string { data.track(); return selected },
					Scroll:         navScroll,
					RevealSelected: true,
				}).Style(s.Width(260)).Style(s.Height(260))
			})
			ui.Box().Style(s.Height(900))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(400, 500), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	tt.Frame()

	// 1. Initial off-screen selection reveals into view without moving the outer scroll pane.
	if navScroll.Y() <= 0 {
		t.Fatalf("off-screen initial selection did not scroll sidebar: navScroll.Y()=%g", navScroll.Y())
	}
	if outerScroll.Y() != 0 {
		t.Fatalf("sidebar reveal scrolled outer ancestor container: outerScroll.Y()=%g", outerScroll.Y())
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 3-8")
	if !ok {
		t.Fatal("missing selected item 3-8")
	}
	if row.Bounds.Y < 120 || row.Bounds.Y+row.Bounds.H > 380 {
		t.Fatalf("selected row not inside sidebar viewport [120, 380]: %+v", row.Bounds)
	}

	// Settled state must not keep rebuilding.
	afterReveal := builds
	tt.Advance(500 * time.Millisecond)
	if builds != afterReveal {
		t.Fatalf("settled sidebar kept rebuilding: %d -> %d", afterReveal, builds)
	}

	// 2. Selecting an already-visible neighbor keeps scroll position completely still.
	beforeVisibleSelect := navScroll.Y()
	selected = "item-3-7"
	data.publish()
	tt.Frame()
	tt.Frame()
	if navScroll.Y() != beforeVisibleSelect {
		t.Fatalf("selecting an already-visible row moved scroll from %g to %g", beforeVisibleSelect, navScroll.Y())
	}

	// 3. Manual scrolling away is never overridden while SelectedID stays unchanged.
	navScroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if navScroll.Y() != 0 {
		t.Fatalf("manual scroll was overridden without selection change: %g", navScroll.Y())
	}

	// 4. Unmounting and remounting (drawer close/reopen) reveals current off-screen selection again.
	mounted = false
	data.publish()
	tt.Frame()
	mounted = true
	data.publish()
	tt.Frame()
	tt.Frame()
	if navScroll.Y() <= 0 {
		t.Fatalf("remounted sidebar drawer did not reveal off-screen selection: %g", navScroll.Y())
	}
	if outerScroll.Y() != 0 {
		t.Fatalf("remounted sidebar moved outer scroll: %g", outerScroll.Y())
	}

	// 5. Jumping back to the top item scrolls back near zero.
	selected = "item-0-0"
	data.publish()
	tt.Frame()
	tt.Frame()
	if navScroll.Y() > 8 {
		t.Fatalf("jumping to top item left sidebar scrolled at %g", navScroll.Y())
	}
}

func TestSidebarRevealWaitsQuietlyForFoldedBranchAndWorksWithoutHostScroll(t *testing.T) {
	open := []bool{true, false, false}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-2-9"
	builds := 0

	var data hostChanges
	tt := testkit.New(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:          prop.Str("Navigation"),
			SelectedID:     func() string { data.track(); return selected },
			RevealSelected: true,
		}).Style(s.Width(260)).Style(s.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 320), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// Hidden inside folded branch: must not spin frames.
	settled := builds
	tt.Advance(400 * time.Millisecond)
	if builds != settled {
		t.Fatalf("folded selected item spun frames: %d -> %d", settled, builds)
	}

	// Unfolding the target branch reveals it using the internal fallback scroller.
	open[2] = true
	data.publish()
	tt.Frame()
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 2-9")
	if !ok {
		t.Fatal("unfolded selected row missing")
	}
	if row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 240 {
		t.Fatalf("unfolded row not revealed into fallback scroller viewport [0, 240]: %+v", row.Bounds)
	}
}

func TestSidebarRevealSmoothAnimationSettlesToIdle(t *testing.T) {
	open := []bool{true, true, true}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-0-0"
	navScroll := ui.NewScrollState()
	builds := 0

	var data hostChanges
	tt := testkit.New(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:          prop.Str("Navigation"),
			SelectedID:     func() string { data.track(); return selected },
			Scroll:         navScroll,
			RevealSelected: true,
		}).Style(s.Width(260)).Style(s.Height(220))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300)).Tester
	tt.Frame()

	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if navScroll.Y() <= 0 {
		t.Fatalf("smooth reveal did not scroll down to item-2-10: %g", navScroll.Y())
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 2-10")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 220 {
		t.Fatalf("smooth reveal did not land inside viewport [0, 220]: ok=%v bounds=%+v", ok, row.Bounds)
	}
	if navScroll.Scrolling() {
		t.Fatal("smooth scroll glide remained active after settling")
	}
	settled := builds
	tt.Advance(500 * time.Millisecond)
	if builds != settled {
		t.Fatalf("smooth reveal did not settle to idle: %d -> %d", settled, builds)
	}
}

func TestSidebarRevealHaltsInFlightGlideOnReversalAndUnmount(t *testing.T) {
	open := []bool{true, true, true}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-0-0"
	navScroll := ui.NewScrollState()
	mounted := true

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Show(func() bool { data.track(); return mounted }, func() {

			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				data.track()
				return nodes
			}, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     func() string { data.track(); return selected },
				Scroll:         navScroll,
				RevealSelected: true,
			}).Style(s.Width(260)).Style(s.Height(220))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300)).Tester
	tt.Frame()

	// Jump far down to start a smooth glide, then immediately reverse to item-0-0
	// while item-0-0 is still comfortably visible near the top.
	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	selected = "item-0-0"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 0-0")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 220 {
		t.Fatalf("in-flight glide dragged reversed selection out of view: ok=%v bounds=%+v scrollY=%g", ok, row.Bounds, navScroll.Y())
	}
	if navScroll.Scrolling() {
		t.Fatal("reversed reveal left prior glide running")
	}

	// Start another glide toward the bottom, unmount mid-flight (drawer closed),
	// switch back to top item, and remount sharing navScroll.
	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	mounted = false
	data.publish()
	tt.Frame()
	selected = "item-0-0"
	navScroll.ScrollTo(0, 0)
	mounted = true
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	row, ok = tt.AccessByRole(ui.RoleTreeItem, "Item 0-0")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 220 {
		t.Fatalf("unmounted glide survived drawer reopen: ok=%v bounds=%+v scrollY=%g", ok, row.Bounds, navScroll.Y())
	}

	// Same unmount mid-flight without resetting navScroll.Y(): reopening with
	// item-0-0 still cancels the old bottom destination and snaps item-0-0 into view.
	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	mounted = false
	data.publish()
	tt.Frame()
	selected = "item-0-0"
	mounted = true
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)

	row, ok = tt.AccessByRole(ui.RoleTreeItem, "Item 0-0")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 220 {
		t.Fatalf("unmounted glide without scroll reset survived drawer reopen: ok=%v bounds=%+v scrollY=%g", ok, row.Bounds, navScroll.Y())
	}
}

func TestSidebarRevealEpochAndOnToggle(t *testing.T) {
	open := []bool{true, true, true}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-2-10"
	var state sidebar.State
	navScroll := ui.NewScrollState()
	type toggleEvent struct {
		id   string
		open bool
	}
	var toggles []toggleEvent

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(&state, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:          prop.Str("Navigation"),
			SelectedID:     func() string { data.track(); return selected },
			RevealSelected: true,
			Scroll:         navScroll,
			OnToggle: func(id string, isOpen bool) {
				toggles = append(toggles, toggleEvent{id: id, open: isOpen})
			},
		}).Style(s.Width(260)).Style(s.Height(220))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	tt.Frame()
	if navScroll.Y() <= 0 {
		t.Fatalf("initial off-screen selection did not scroll: %g", navScroll.Y())
	}

	// Manual scroll away stays untouched on ordinary redraws, then State.RevealSelected re-reveals same SelectedID.
	navScroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	if navScroll.Y() != 0 {
		t.Fatalf("ordinary redraw overrode manual scroll: %g", navScroll.Y())
	}
	state.RevealSelected()
	tt.Frame()
	tt.Frame()
	if navScroll.Y() <= 0 {
		t.Fatalf("State.RevealSelected did not re-reveal same SelectedID: %g", navScroll.Y())
	}

	// Click a section header and use keyboard Left/Right to verify OnToggle fires accurately.
	navScroll.ScrollTo(0, 0)
	tt.Frame()
	if err := tt.Click("Group 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyLeft)
	want := []toggleEvent{
		{id: "group-0", open: false},
		{id: "group-0", open: true},
		{id: "group-0", open: false},
	}
	if len(toggles) != len(want) {
		t.Fatalf("OnToggle events = %+v, want %+v", toggles, want)
	}
	for i := range want {
		if toggles[i] != want[i] {
			t.Fatalf("OnToggle[%d] = %+v, want %+v", i, toggles[i], want[i])
		}
	}
}

func TestSidebarRevealYieldsToManualWheelDuringWaitFrame(t *testing.T) {
	open := []bool{true, true, true}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-0-0"
	navScroll := ui.NewScrollState()

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:          prop.Str("Navigation"),
			SelectedID:     func() string { data.track(); return selected },
			Scroll:         navScroll,
			RevealSelected: true,
		}).Style(s.Width(260)).Style(s.Height(220))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	tt.Frame()

	// Change selection (arms waitCommit on Frame 1), then user scrolls via wheel
	// before the reveal commit frame fires.
	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Scroll(ui.Point{X: 120, Y: 120}, 0, 120)
	manualY := navScroll.Y()
	if manualY <= 0 {
		t.Fatalf("wheel input did not scroll sidebar: %g", manualY)
	}
	tt.Frame()
	tt.Frame()
	if navScroll.Y() != manualY {
		t.Fatalf("queued reveal overrode user wheel scroll during wait frame: %g -> %g", manualY, navScroll.Y())
	}
}

func TestSidebarRevealSnapsMidGlideWhenReduceMotionTurnsOn(t *testing.T) {
	open := []bool{true, true, true}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-0-0"
	navScroll := ui.NewScrollState()

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:          prop.Str("Navigation"),
			SelectedID:     func() string { data.track(); return selected },
			Scroll:         navScroll,
			RevealSelected: true,
		}).Style(s.Width(260)).Style(s.Height(220))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300)).Tester
	tt.Frame()

	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if !navScroll.Scrolling() {
		t.Fatal("expected smooth reveal glide to be running")
	}

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if navScroll.Scrolling() {
		t.Fatal("turning on ReduceMotion mid-glide did not snap and settle immediately")
	}
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 2-10")
	if !ok || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 220 {
		t.Fatalf("snapped row outside viewport after ReduceMotion toggle: ok=%v bounds=%+v", ok, row.Bounds)
	}
}

func TestSidebarRevealScrollStateSwapPreservesExternalGlide(t *testing.T) {
	open := []bool{true, true, true}
	nodes := makeLongSidebarNodes(3, 12, open)
	selected := "item-0-0"
	scrollA, scrollB := ui.NewScrollState(), ui.NewScrollState()
	activeScroll := scrollA

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.DynamicOn(func() *ui.ScrollState { data.track(); return activeScroll }, func(sc *ui.ScrollState) {
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				data.track()
				return nodes
			}, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     func() string { data.track(); return selected },
				Scroll:         sc,
				RevealSelected: true,
			}).Style(s.Width(260)).Style(s.Height(220))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(320, 300)).Tester
	tt.Frame()

	// Start a reveal glide on scrollA, then swap to scrollB (which has a real
	// MaxY and its own caller-initiated glide) and clear selection.
	selected = "item-2-10"
	data.publish()
	tt.Frame()
	tt.Frame()
	tt.Advance(20 * time.Millisecond)

	scrollB.ScrollTo(0, 260, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear})
	activeScroll = scrollB
	selected = ""
	data.publish()
	tt.Frame()
	tt.Advance(250 * time.Millisecond)

	if scrollB.Y() < 200 {
		t.Fatalf("swapping ScrollState halted caller-owned glide on scrollB: scrollB.Y()=%g", scrollB.Y())
	}
}

func TestSidebarAccordionOnToggleObservesFinalState(t *testing.T) {
	open := []bool{true, false}
	nodes := makeLongSidebarNodes(2, 3, open)
	sawBothOpen := false

	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			Label:     prop.Str("Accordion"),
			Accordion: true,
			OnToggle: func(_ string, _ bool) {
				if open[0] && open[1] {
					sawBothOpen = true
				}
			},
		}).Style(s.Width(260)).Style(s.Height(300))
	}, testkit.WithoutTheme(), testkit.WithSize(320, 320), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	if err := tt.Click("Group 1"); err != nil {
		t.Fatal(err)
	}
	if sawBothOpen {
		t.Fatal("OnToggle observed both accordion branches open at once")
	}
	if open[0] || !open[1] {
		t.Fatalf("accordion did not switch cleanly: open=%v", open)
	}
}

func TestVisibleSelectionNeedsNoFollowUpFrame(t *testing.T) {
	nodes := makeLongSidebarNodes(1, 10, []bool{true})
	selected := ui.NewSignal("item-0-0")
	scroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			SelectedID: selected.Get, RevealSelected: true, Scroll: scroll,
		}).Style(s.Width(260), s.Height(220))
	}, testkit.WithSize(320, 300), testkit.WithReduceMotion(true)).Tester
	tt.Advance(time.Second)
	selected.Set("item-0-1")
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 || scroll.Y() != 0 || scroll.Scrolling() {
		t.Fatalf("visible selection scheduled work: requested=%v timers=%d scroll=%v", tt.FrameRequested(), tt.Timers(), scroll.Y())
	}
}

func TestSidebarUserExpandScrollsFirstChildIntoViewWithoutMountJump(t *testing.T) {
	open := []bool{true, false}
	nodes := []sidebar.SidebarNode{
		{
			ID:    "top",
			Label: "Top group",
			Open:  &open[0],
			Children: []sidebar.SidebarNode{
				{ID: "t0", Label: "Top 0"},
				{ID: "t1", Label: "Top 1"},
				{ID: "t2", Label: "Top 2"},
				{ID: "t3", Label: "Top 3"},
			},
		},
		{
			ID:    "resources",
			Label: "Resources",
			Open:  &open[1],
			Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files"},
				{ID: "archive", Label: "Archive"},
				{ID: "logs", Label: "Logs"},
			},
		},
	}
	navScroll := ui.NewScrollState()
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:      prop.Str("Navigation"),
			SelectedID: prop.Str("t0"),
			Scroll:     navScroll,
		}).Style(s.Width(260), s.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(300, 280), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	tt.Frame()

	// 1. Initial mount with expanded top branch must never jump scroll.
	if navScroll.Y() != 0 {
		t.Fatalf("initial mount jumped scroll to %g", navScroll.Y())
	}

	// 2. Host state restore opening Resources must not auto-scroll.
	open[1] = true
	data.publish()
	tt.Frame()
	tt.Frame()
	if navScroll.Y() != 0 {
		t.Fatalf("host-restored expand unexpectedly jumped scroll to %g", navScroll.Y())
	}
	open[1] = false
	data.publish()
	tt.Frame()
	tt.Frame()

	// 3. User click on Resources expands and scrolls its first child into view
	// while keeping the parent header visible inside the viewport.
	if err := tt.Click("Resources"); err != nil {
		t.Fatalf("click Resources: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if navScroll.Y() <= 0 {
		t.Fatalf("user click expand did not scroll first child into view: scrollY=%g", navScroll.Y())
	}
	parentRow, okP := tt.AccessByRole(ui.RoleTreeItem, "Resources")
	firstChild, okC := tt.AccessByRole(ui.RoleTreeItem, "Files")
	if !okP || !okC {
		t.Fatal("missing expanded parent or first child")
	}
	if firstChild.Bounds.Y < 0 || firstChild.Bounds.Y+firstChild.Bounds.H > 240 {
		t.Fatalf("first child not inside viewport [0, 240]: %+v", firstChild.Bounds)
	}
	if parentRow.Bounds.Y < 0 {
		t.Fatalf("expanding scrolled parent header above viewport: %+v", parentRow.Bounds)
	}

	// 4. User keyboard Right expand also scrolls the first child into view.
	if err := tt.Click("Resources"); err != nil {
		t.Fatalf("collapse Resources: %v", err)
	}
	navScroll.ScrollTo(0, 0)
	tt.Frame()
	if err := tt.Focus("Resources"); err != nil {
		t.Fatalf("focus Resources: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	firstChild, okC = tt.AccessByRole(ui.RoleTreeItem, "Files")
	if !okC || navScroll.Y() <= 0 || firstChild.Bounds.Y+firstChild.Bounds.H > 240 {
		t.Fatalf("keyboard expand did not scroll first child into view: scrollY=%g child=%+v", navScroll.Y(), firstChild.Bounds)
	}
}

func TestSidebarUserExpandScrollsFirstChildSmoothlyWithoutReducedMotion(t *testing.T) {
	t.Run("standard-smooth-glide", func(t *testing.T) {
		nodes := []sidebar.SidebarNode{
			{
				ID:       "top",
				Label:    "Top group",
				Expanded: true,
				Children: []sidebar.SidebarNode{
					{ID: "t0", Label: "Top 0"},
					{ID: "t1", Label: "Top 1"},
					{ID: "t2", Label: "Top 2"},
					{ID: "t3", Label: "Top 3"},
				},
			},
			{
				ID:    "resources",
				Label: "Resources",
				Children: []sidebar.SidebarNode{
					{ID: "files", Label: "Files"},
					{ID: "archive", Label: "Archive"},
					{ID: "logs", Label: "Logs"},
				},
			},
		}
		navScroll := ui.NewScrollState()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:      prop.Str("Navigation"),
				SelectedID: prop.Str("t0"),
				Scroll:     navScroll,
			}).Style(s.Width(260), s.Height(240))
		}, testkit.WithoutTheme(), testkit.WithSize(300, 280), testkit.WithReduceMotion(false)).Tester
		tt.Frame()
		tt.Frame()

		if err := tt.Click("Resources"); err != nil {
			t.Fatalf("click Resources: %v", err)
		}
		tt.Frame()
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		midScrolling := navScroll.Scrolling()
		midY := navScroll.Y()

		tt.Advance(500 * time.Millisecond)
		endY := navScroll.Y()
		if !midScrolling || midY <= 0 || midY >= endY {
			t.Fatalf("non-reduced expand did not smoothly glide first child into view: midScrolling=%v midY=%g endY=%g", midScrolling, midY, endY)
		}
		if navScroll.Scrolling() {
			t.Fatal("smooth expand glide stayed active after settling")
		}
		parentRow, okP := tt.AccessByRole(ui.RoleTreeItem, "Resources")
		firstChild, okC := tt.AccessByRole(ui.RoleTreeItem, "Files")
		if !okP || !okC {
			t.Fatal("missing expanded parent or first child")
		}
		if firstChild.Bounds.Y < 0 || firstChild.Bounds.Y+firstChild.Bounds.H > 240 {
			t.Fatalf("first child outside viewport [0, 240] after smooth expand: %+v", firstChild.Bounds)
		}
		if parentRow.Bounds.Y < 0 {
			t.Fatalf("smooth expand scrolled parent above viewport: %+v", parentRow.Bounds)
		}
	})

	t.Run("accordion-animated-waits-and-scrolls", func(t *testing.T) {
		nodes := []sidebar.SidebarNode{
			{ID: "leaf0", Label: "Overview"},
			{ID: "leaf1", Label: "Activity"},
			{ID: "leaf2", Label: "Deployments"},
			{
				ID:       "top",
				Label:    "Top group",
				Expanded: true,
				Children: []sidebar.SidebarNode{
					{ID: "t0", Label: "Top 0"},
				},
			},
			{
				ID:    "resources",
				Label: "Resources",
				Children: []sidebar.SidebarNode{
					{ID: "files", Label: "Files"},
					{ID: "archive", Label: "Archive"},
					{ID: "logs", Label: "Logs"},
				},
			},
		}
		navScroll := ui.NewScrollState()
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     prop.Str("leaf0"),
				AnimateChanges: true,
				Accordion:      true,
				Scroll:         navScroll,
			}).Style(s.Width(260), s.Height(225))
		}, testkit.WithoutTheme(), testkit.WithSize(300, 280), testkit.WithReduceMotion(false)).Tester
		tt.Frame()
		tt.Frame()

		if err := tt.Click("Resources"); err != nil {
			t.Fatalf("click Resources: %v", err)
		}
		tt.Advance(80 * time.Millisecond)
		if navScroll.Scrolling() || navScroll.Y() != 0 {
			t.Fatalf("animated accordion started scrolling before DisclosureReveal finished: scrolling=%v y=%g", navScroll.Scrolling(), navScroll.Y())
		}
		tt.Advance(150 * time.Millisecond)
		if !navScroll.Scrolling() {
			t.Fatalf("expected smooth first-child scroll glide after DisclosureReveal settled: y=%g", navScroll.Y())
		}
		tt.Advance(500 * time.Millisecond)
		if navScroll.Scrolling() {
			t.Fatal("animated accordion first-child glide remained active after settling")
		}
		if navScroll.Y() <= 0 {
			t.Fatalf("animated accordion did not scroll clipped first child into view: scrollY=%g", navScroll.Y())
		}
		parentRow, okP := tt.AccessByRole(ui.RoleTreeItem, "Resources")
		firstChild, okC := tt.AccessByRole(ui.RoleTreeItem, "Files")
		if !okP || !okC {
			t.Fatal("missing accordion parent or first child")
		}
		if firstChild.Bounds.Y < 0 || firstChild.Bounds.Y+firstChild.Bounds.H > 225 {
			t.Fatalf("animated accordion first child outside viewport [0, 225]: %+v", firstChild.Bounds)
		}
		if parentRow.Bounds.Y < 0 {
			t.Fatalf("animated accordion scrolled parent above viewport: %+v", parentRow.Bounds)
		}
	})
}

func TestSidebarUserExpandPrioritizesFirstChildOverAutoRevealSelected(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		name := "smooth"
		if reduced {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			nodes := []sidebar.SidebarNode{
				{
					ID:       "top",
					Label:    "Top group",
					Expanded: true,
					Children: []sidebar.SidebarNode{
						{ID: "t0", Label: "Top 0"},
						{ID: "t1", Label: "Top 1"},
						{ID: "t2", Label: "Top 2"},
						{ID: "t3", Label: "Top 3"},
					},
				},
				{
					ID:         "resources",
					Label:      "Resources",
					Selectable: true,
					Children: []sidebar.SidebarNode{
						{ID: "files", Label: "Files"},
						{ID: "archive", Label: "Archive"},
						{ID: "logs", Label: "Logs"},
					},
				},
			}
			selected := "t0"
			navScroll := ui.NewScrollState()
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return nodes
				}, sidebar.Options{
					Label:          prop.Str("Navigation"),
					SelectedID:     func() string { data.track(); return selected },
					RevealSelected: true,
					Scroll:         navScroll,
					OnSelect: func(id string) {
						selected = id
						data.refresh()
					},
				}).Style(s.Width(260), s.Height(240))
			}, testkit.WithoutTheme(), testkit.WithSize(300, 280), testkit.WithReduceMotion(reduced)).Tester
			tt.Frame()
			tt.Frame()

			if err := tt.Click("Resources"); err != nil {
				t.Fatalf("click selectable collapsed parent Resources: %v", err)
			}
			tt.Frame()
			tt.Frame()
			if !reduced {
				tt.Advance(500 * time.Millisecond)
			}
			if selected != "resources" {
				t.Fatalf("selected = %q, want %q", selected, "resources")
			}
			if navScroll.Y() <= 0 {
				t.Fatalf("RevealSelected swallowed user expand: scrollY=%g", navScroll.Y())
			}
			parentRow, okP := tt.AccessByRole(ui.RoleTreeItem, "Resources")
			firstChild, okC := tt.AccessByRole(ui.RoleTreeItem, "Files")
			if !okP || !okC {
				t.Fatal("missing selected parent or first child")
			}
			if firstChild.Bounds.Y < 0 || firstChild.Bounds.Y+firstChild.Bounds.H > 240 {
				t.Fatalf("first child outside viewport [0, 240] when clicking selectable parent: %+v", firstChild.Bounds)
			}
			if parentRow.Bounds.Y < 0 {
				t.Fatalf("parent header scrolled above viewport: %+v", parentRow.Bounds)
			}
		})
	}
}

func TestSidebarExpandCancelsStaleRevealWhenSelectionBecomesHidden(t *testing.T) {
	makeLongChildren := func(count int) []sidebar.SidebarNode {
		out := make([]sidebar.SidebarNode, count)
		for i := range count {
			out[i] = sidebar.SidebarNode{
				ID:    fmt.Sprintf("item-%d", i),
				Label: fmt.Sprintf("Item %d", i),
			}
		}
		return out
	}

	makeTailLeaves := func(count int) []sidebar.SidebarNode {
		out := make([]sidebar.SidebarNode, count)
		for i := range count {
			out[i] = sidebar.SidebarNode{
				ID:    fmt.Sprintf("tail-%d", i),
				Label: fmt.Sprintf("Tail %d", i),
			}
		}
		return out
	}

	t.Run("empty-branch-cancels-glide-and-pending", func(t *testing.T) {
		openEmpty, openLong := false, true
		nodes := append([]sidebar.SidebarNode{
			{ID: "top-0", Label: "Top 0"},
			{ID: "top-1", Label: "Top 1"},
			{ID: "top-2", Label: "Top 2"},
			{ID: "top-3", Label: "Top 3"},
			{ID: "top-4", Label: "Top 4"},
			{ID: "empty", Label: "Empty", Open: &openEmpty, Children: []sidebar.SidebarNode{}},
			{ID: "long", Label: "Long", Open: &openLong, Children: makeLongChildren(10)},
		}, makeTailLeaves(10)...)
		selected := "top-0"
		navScroll := ui.NewScrollState()
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				data.track()
				return nodes
			}, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     func() string { data.track(); return selected },
				RevealSelected: true,
				Accordion:      true,
				Scroll:         navScroll,
			}).Style(s.Width(260), s.Height(260))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 320), testkit.WithReduceMotion(false)).Tester
		tt.Frame()

		// 1. Start a smooth reveal glide toward a far item inside Long, then expand
		// Empty (closing Long so the selected item becomes hidden).
		selected = "item-9"
		data.publish()
		tt.Frame()
		tt.Frame()
		tt.Advance(8 * time.Millisecond)
		if !navScroll.Scrolling() {
			t.Fatal("expected smooth reveal glide to be running before clicking Empty")
		}
		if err := tt.Click("Empty"); err != nil {
			t.Fatalf("click Empty: %v", err)
		}
		if navScroll.Scrolling() {
			t.Fatal("expanding empty branch while hiding selected item left stale glide running")
		}
		stoppedY := navScroll.Y()
		tt.Advance(500 * time.Millisecond)
		if navScroll.Y() != stoppedY {
			t.Fatalf("stale glide kept scrolling after empty branch hid selection: stoppedY=%g endY=%g", stoppedY, navScroll.Y())
		}

		// 2. Also verify a queued pending reveal (before glide starts) is cancelled
		// when expanding an empty branch hides the selection.
		openEmpty, openLong = false, true
		selected = "top-0"
		navScroll.ScrollTo(0, 0)
		data.publish()
		tt.Frame()
		tt.Frame()

		selected = "item-9"
		data.publish()
		tt.Frame() // arms pending reveal before glide starts
		if err := tt.Click("Empty"); err != nil {
			t.Fatalf("click Empty during pending reveal: %v", err)
		}
		tt.Advance(500 * time.Millisecond)
		if navScroll.Scrolling() || navScroll.Y() != 0 {
			t.Fatalf("stale pending reveal ran after empty branch hid selection: scrolling=%v scrollY=%g", navScroll.Scrolling(), navScroll.Y())
		}
	})

	t.Run("accordion-non-empty-branch-halts-stale-glide", func(t *testing.T) {
		openQuick, openLong := false, true
		nodes := append([]sidebar.SidebarNode{
			{ID: "top-0", Label: "Top 0"},
			{ID: "top-1", Label: "Top 1"},
			{ID: "top-2", Label: "Top 2"},
			{ID: "top-3", Label: "Top 3"},
			{ID: "top-4", Label: "Top 4"},
			{
				ID:    "quick",
				Label: "Quick",
				Open:  &openQuick,
				Children: []sidebar.SidebarNode{
					{ID: "q0", Label: "Quick 0"},
					{ID: "q1", Label: "Quick 1"},
				},
			},
			{ID: "long", Label: "Long", Open: &openLong, Children: makeLongChildren(10)},
		}, makeTailLeaves(10)...)
		selected := "top-0"
		navScroll := ui.NewScrollState()
		var data hostChanges
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(false))
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				data.track()
				return nodes
			}, sidebar.Options{
				Label:          prop.Str("Navigation"),
				SelectedID:     func() string { data.track(); return selected },
				RevealSelected: true,
				AnimateChanges: true,
				Accordion:      true,
				Scroll:         navScroll,
			}).Style(s.Width(260), s.Height(260))
		}, testkit.WithoutTheme(), testkit.WithSize(320, 320), testkit.WithReduceMotion(false)).Tester
		tt.Frame()

		selected = "item-9"
		data.publish()
		tt.Frame()
		tt.Frame()
		tt.Advance(8 * time.Millisecond)
		if !navScroll.Scrolling() {
			t.Fatal("expected smooth reveal glide to be running before clicking Quick")
		}

		// Clicking Quick collapses Long (hiding item-9) and starts Quick's
		// animated expand. The prior glide toward hidden item-9 must stop
		// immediately instead of continuing during Quick's expand animation.
		if err := tt.Click("Quick"); err != nil {
			t.Fatalf("click Quick: %v", err)
		}
		if navScroll.Scrolling() {
			t.Fatal("stale glide toward hidden selection kept running when animated accordion opened Quick")
		}
		afterClickY := navScroll.Y()
		tt.Advance(80 * time.Millisecond)
		if navScroll.Scrolling() || navScroll.Y() > afterClickY+1 {
			t.Fatalf("stale glide continued scrolling during accordion animation: afterClickY=%g midY=%g scrolling=%v",
				afterClickY, navScroll.Y(), navScroll.Scrolling())
		}
		tt.Advance(500 * time.Millisecond)
		if navScroll.Scrolling() || navScroll.Y() > afterClickY+1 {
			t.Fatalf("settled scroll drifted toward hidden selection: afterClickY=%g endY=%g scrolling=%v",
				afterClickY, navScroll.Y(), navScroll.Scrolling())
		}
		firstChild, okC := tt.AccessByRole(ui.RoleTreeItem, "Quick 0")
		if !okC || firstChild.Bounds.Y < 0 || firstChild.Bounds.Y+firstChild.Bounds.H > 260 {
			t.Fatalf("expanded Quick first child not visible: ok=%v bounds=%+v", okC, firstChild.Bounds)
		}
	})
}

func TestSidebarExpandEmptyNestedBranchCancelsPendingAccordionReveal(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{
			ID:       "workspace",
			Label:    "Workspace",
			Fixed:    true,
			Expanded: true,
			Children: []sidebar.SidebarNode{
				{ID: "overview", Label: "Overview"},
				{ID: "empty-nested", Label: "Empty folder", Children: []sidebar.SidebarNode{}},
			},
		},
		{
			ID:       "top",
			Label:    "Top group",
			Expanded: true,
			Children: []sidebar.SidebarNode{
				{ID: "t0", Label: "Top 0"},
			},
		},
		{
			ID:    "resources",
			Label: "Resources",
			Children: []sidebar.SidebarNode{
				{ID: "files", Label: "Files"},
				{ID: "archive", Label: "Archive"},
				{ID: "logs", Label: "Logs"},
			},
		},
	}
	navScroll := ui.NewScrollState()
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			Label:          prop.Str("Navigation"),
			SelectedID:     prop.Str("overview"),
			AnimateChanges: true,
			Accordion:      true,
			Scroll:         navScroll,
		}).Style(s.Width(260), s.Height(225))
	}, testkit.WithoutTheme(), testkit.WithSize(300, 280), testkit.WithReduceMotion(false)).Tester
	tt.Frame()
	tt.Frame()

	// 1. Expand Resources near the bottom of the viewport, arming the delayed
	// accordion first-child reveal timer for Files.
	if err := tt.Click("Resources"); err != nil {
		t.Fatalf("click Resources: %v", err)
	}
	tt.Advance(50 * time.Millisecond)
	if navScroll.Scrolling() || navScroll.Y() != 0 {
		t.Fatalf("expected scroll to wait during DisclosureReveal: scrolling=%v y=%g", navScroll.Scrolling(), navScroll.Y())
	}

	// 2. Before the accordion timer fires, expand an empty nested branch in a
	// non-sibling group. Resources remains open, yet its stale reveal timer must
	// be invalidated so the viewport does not jump later to Resources's first child.
	if err := tt.Click("Empty folder"); err != nil {
		t.Fatalf("click Empty folder: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	if navScroll.Scrolling() || navScroll.Y() != 0 {
		t.Fatalf("expanding empty nested branch failed to cancel pending accordion reveal: scrolling=%v scrollY=%g", navScroll.Scrolling(), navScroll.Y())
	}
}
