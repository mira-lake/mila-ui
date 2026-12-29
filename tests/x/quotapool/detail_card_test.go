package quotapool_test

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestRailBrowseImmediatelyAndDebounceRefresh(t *testing.T) {
	var state quotapool.RailState
	var refreshes, changes []string
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{
				OnRefresh:    func(pool quotapool.Pool) { refreshes = append(refreshes, pool.ID) },
				OnOpenChange: func(id string, _ bool) { changes = append(changes, id) },
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	for _, label := range []string{"Aurora", "Beacon", "Canyon"} {
		hoverButton(t, tt, label)
		tt.Advance(200 * time.Millisecond)
	}
	if state.OpenID() != "" || len(refreshes) != 0 {
		t.Fatalf("closed rail opened or refreshed on hover: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
	if err := tt.Click("Aurora"); err != nil {
		t.Fatal(err)
	}
	for _, pool := range samplePools()[1:4] {
		hoverButton(t, tt, pool.Label)
		if _, ok := tt.AccessByRole(ui.RoleDialog, pool.Label); !ok || state.OpenID() != pool.ID || !state.Pinned() {
			t.Fatalf("hover over %q did not immediately switch: open=%q", pool.Label, state.OpenID())
		}
		tt.Advance(45 * time.Millisecond)
	}
	if !slices.Equal(changes, []string{"aurora", "beacon", "canyon", "delta"}) || !slices.Equal(refreshes, []string{"aurora"}) {
		t.Fatalf("cards should follow the sweep without refreshing each pool: changes=%v, refreshes=%v", changes, refreshes)
	}

	// Entering the card keeps the pending refresh for that pool.
	hoverButton(t, tt, "Beacon")
	tt.Advance(45 * time.Millisecond)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon detail card")
	}
	tt.MoveTo(ui.Point{X: dialog.Bounds.X + 20, Y: dialog.Bounds.Y + 20})
	tt.Advance(130 * time.Millisecond)
	if state.OpenID() != "beacon" || !slices.Equal(refreshes, []string{"aurora", "beacon"}) {
		t.Fatalf("only the settled card should refresh: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
	sibling, _ := tt.AccessByRole(ui.RoleButton, "Canyon")
	x, y := sibling.Bounds.X+sibling.Bounds.W/2, sibling.Bounds.Y+sibling.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(210 * time.Millisecond)
	if state.OpenID() != "beacon" || len(refreshes) != 2 {
		t.Fatal("a held press must not turn into a hover switch before click release")
	}
	tt.Release(ui.Point{X: x, Y: y})
	if state.OpenID() != "canyon" || !slices.Equal(refreshes, []string{"aurora", "beacon", "canyon"}) {
		t.Fatalf("click did not switch and refresh immediately: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}

	hoverButton(t, tt, "Delta")
	if err := tt.Click("Refresh quota"); err != nil {
		t.Fatal(err)
	}
	wantRefreshes := []string{"aurora", "beacon", "canyon", "delta"}
	if !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("manual refresh should fire immediately: refreshes=%v", refreshes)
	}
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("manual refresh should consume the pending request: refreshes=%v", refreshes)
	}

	hoverButton(t, tt, "Aurora")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if state.OpenID() != "" || !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("closing a freshly switched card should cancel its pending refresh: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
}

func TestRailHiddenRouteCancelsRefreshAtDeadline(t *testing.T) {
	var state quotapool.RailState
	var refreshes []string
	pools := samplePools()
	hidden := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				OnRefresh: func(pool quotapool.Pool) { refreshes = append(refreshes, pool.ID) },
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	if err := tt.Click("Aurora"); err != nil {
		t.Fatal(err)
	}
	hoverButton(t, tt, "Beacon")
	if state.OpenID() != "beacon" {
		t.Fatalf("expected the Beacon card to switch before refreshing: open=%q", state.OpenID())
	}
	// MoveTo and Advance each include an extra 16 ms frame.
	tt.Advance((139 - 32) * time.Millisecond)
	hidden.Set(true)
	tt.Advance(time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(refreshes, []string{"aurora"}) || state.OpenID() != "" {
		t.Fatalf("hiding at the refresh deadline should retire the card and request: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
}

func TestRailBrowseGapRefreshAndDelayedClose(t *testing.T) {
	var state quotapool.RailState
	refreshes := 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{
				OnRefresh: func(quotapool.Pool) { refreshes++ },
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(220, 360), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Aurora"); err != nil {
		t.Fatal(err)
	}
	hoverButton(t, tt, "Beacon")
	tt.Advance(200 * time.Millisecond)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon detail card")
	}
	if r := dialog.Bounds; r.X < 11.5 || r.X+r.W > 208.5 || r.Y < 11.5 || r.Y+r.H > 348.5 {
		t.Fatalf("narrow-window card escaped viewport margins: %+v", r)
	}
	icon, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	sibling, _ := tt.AccessByRole(ui.RoleButton, "Canyon")
	tt.MoveTo(ui.Point{X: icon.Bounds.X + icon.Bounds.W/2, Y: (icon.Bounds.Y + icon.Bounds.H + sibling.Bounds.Y) / 2})
	tt.Advance(320 * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatal("the gap between pool icons should still count as rail hover")
	}
	gapX := (icon.Bounds.X + icon.Bounds.W + dialog.Bounds.X) / 2
	tt.MoveTo(ui.Point{X: gapX, Y: icon.Bounds.Y + icon.Bounds.H/2})
	tt.Advance(60 * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatal("detail closed while crossing the gap")
	}
	if err := tt.Click("Refresh quota"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(320 * time.Millisecond)
	if state.OpenID() != "beacon" || refreshes != 3 {
		t.Fatalf("card didn't remain usable on entry: open=%q, refreshes=%d", state.OpenID(), refreshes)
	}

	tt.MoveTo(ui.Point{X: 185, Y: 330})
	tt.Advance((130 - 32) * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatal("card closed before the pointer leave grace period")
	}
	tt.Advance(30 * time.Millisecond)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatal("card stayed open after leaving the rail and card")
	}
}

func TestRailPointerExitFades(t *testing.T) {
	var state quotapool.RailState
	background := s.RGBA(12, 22, 26, 1)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(background)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(540, 360), testkit.WithoutTheme())
	tt.SetLocale("en")
	canvas := tt.Image()
	if err := tt.Click("Beacon"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	card, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing open Beacon card")
	}
	x, y := int(card.Bounds.X+8), int(card.Bounds.Y+card.Bounds.H/2)
	open := tt.Image().RGBAAt(x, y)

	tt.MoveTo(ui.Point{X: 480, Y: 300})
	tt.Advance(195 * time.Millisecond)
	if state.OpenID() != "" {
		t.Fatalf("pointer exit should already be fading: open=%q", state.OpenID())
	}
	fading := tt.Image().RGBAAt(x, y)
	tt.Advance(100 * time.Millisecond)
	closed := tt.Image().RGBAAt(x, y)
	if blank := canvas.RGBAAt(x, y); closed != blank || fading == open || fading == closed {
		t.Fatalf("expected a fade toward the background: open=%v fading=%v closed=%v background=%v", open, fading, closed, blank)
	}
}

func TestRailKeyboardFocusHoldsCardAndEscapeRestoresTrigger(t *testing.T) {
	var state quotapool.RailState
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{
				OnRefresh: func(quotapool.Pool) {},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 450, Y: 270})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Aurora") {
		t.Fatal("Tab did not focus the first pool")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(350 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Refresh quota") {
		t.Fatal("Tab from the keyboard-opened card did not reach the refresh control")
	}
	hoverButton(t, tt, "Beacon")
	tt.Advance(350 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 450, Y: 270})
	tt.Advance(350 * time.Millisecond)
	if state.OpenID() != "aurora" || !tt.Focused("Refresh quota") {
		t.Fatal("pointer activity displaced focus from the open card")
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || !tt.Focused("Aurora") {
		t.Fatalf("Escape did not close and restore trigger focus: open=%q", state.OpenID())
	}
}

func TestRailClickPinHoverToggleAndEscape(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	openOnHover := ui.NewSignal(false)
	variant := ui.NewSignal(quotapool.VariantCornerBadge)
	var lastID string
	var lastPinned bool

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.DynamicOn(func() [2]int {
				hoverBit := 0
				if openOnHover.Get() {
					hoverBit = 1
				}
				return [2]int{int(variant.Get()), hoverBit}
			}, func(cfg [2]int) {
				quotapool.Rail(&state, pools, quotapool.RailOptions{
					Variant:     quotapool.Variant(cfg[0]),
					AlignBottom: true,
					OpenOnHover: cfg[1] != 0,
					OnOpenChange: func(id string, pinned bool) {
						lastID, lastPinned = id, pinned
					},
				})
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	defer state.Reset()

	// Hover with OpenOnHover=false must NOT open the detail card.
	hoverButton(t, tt, "Beacon")
	tt.Advance(400 * time.Millisecond)
	if state.OpenID() != "" || tt.HasText("Weekly quota") {
		t.Fatalf("hover should not open detail card when OpenOnHover is false: open=%q", state.OpenID())
	}

	// Click always opens and pins the detail card.
	tt.Click("Beacon")
	if state.OpenID() != "beacon" || !state.Pinned() || lastID != "beacon" || !lastPinned {
		t.Fatalf("click should open and pin Beacon: state=%+v last=(%q,%v)", state, lastID, lastPinned)
	}
	if !tt.HasText("Weekly quota") || !tt.HasText("8%") {
		t.Fatal("opened detail card missing Beacon window readings")
	}

	// Clicking another pool switches directly to it and keeps it pinned.
	tt.Click("Canyon")
	if state.OpenID() != "canyon" || !state.Pinned() {
		t.Fatalf("clicking sibling pool should switch pinned card: state=%+v", state)
	}
	if !tt.HasText("Monthly quota") {
		t.Fatal("Canyon 3-window detail card missing Monthly quota")
	}

	// Escape dismisses and returns focus to the trigger.
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("Escape should dismiss detail card: state=%+v", state)
	}
	if !tt.Focused("Canyon") {
		t.Fatal("Escape dismissal should return keyboard focus to the Canyon pool trigger")
	}

	// Enable OpenOnHover: hover opens an unpinned preview after a dwell.
	openOnHover.Set(true)
	variant.Set(quotapool.VariantSubmergedLogo)
	tt.Frame()
	hoverButton(t, tt, "Aurora")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID() != "aurora" || state.Pinned() {
		t.Fatalf("hover with OpenOnHover=true should open unpinned card: state=%+v", state)
	}
	if !tt.HasText("Secondary bucket") {
		t.Fatal("Aurora hover detail card missing Secondary bucket")
	}

	// The open preview also follows a sibling hover immediately.
	hoverButton(t, tt, "Beacon")
	if state.OpenID() != "beacon" || state.Pinned() {
		t.Fatalf("sibling hover should switch the preview immediately: state=%+v", state)
	}

	// Disabling OpenOnHover while an unpinned card is open closes it immediately.
	openOnHover.Set(false)
	tt.Frame()
	if state.OpenID() != "" {
		t.Fatalf("disabling OpenOnHover should dismiss unpinned hover preview: open=%q", state.OpenID())
	}

	// Clicking the same pinned pool toggles it closed.
	clickPool(t, tt, "Delta")
	if state.OpenID() != "delta" || !state.Pinned() {
		t.Fatalf("expected Delta pinned, got %+v", state)
	}
	clickPool(t, tt, "Delta")
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("clicking active pinned pool should toggle closed, got %+v", state)
	}
}

func TestRailEscapeAndClickCloseSuppressHoverReopen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Reset()
	refreshCalls := 0

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				AlignBottom: true,
				OpenOnHover: true,
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
				},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// 1. Hover-open Beacon, keep pointer on Beacon, press Escape -> must stay closed!
	hoverButton(t, tt, "Beacon")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID() != "beacon" || state.Pinned() {
		t.Fatalf("expected hover-open Beacon, got %+v", state)
	}
	beforeEscRefresh := refreshCalls
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("Escape while pointer stays on Beacon must keep card closed: state=%+v", state)
	}
	if refreshCalls != beforeEscRefresh {
		t.Fatalf("Escape should not re-trigger refresh while pointer stays on icon: before=%d after=%d", beforeEscRefresh, refreshCalls)
	}

	// Moving directly to sibling Canyon still allows quick switch.
	hoverButton(t, tt, "Canyon")
	tt.Advance(200 * time.Millisecond)
	if state.OpenID() != "canyon" {
		t.Fatalf("moving to sibling after Escape should open sibling: state=%+v", state)
	}

	// 2. Pin Beacon via click, click Beacon again to close while pointer stays on Beacon -> stays closed after 400ms!
	tt.Click("Beacon")
	if state.OpenID() != "beacon" || !state.Pinned() {
		t.Fatalf("expected pinned Beacon, got %+v", state)
	}
	beforeToggleRefresh := refreshCalls
	clickPool(t, tt, "Beacon")
	tt.Advance(400 * time.Millisecond)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("clicking pinned Beacon to close while pointer stays on icon must not reopen: state=%+v", state)
	}
	if refreshCalls != beforeToggleRefresh {
		t.Fatalf("toggle close must not re-open/refresh after hover delay: before=%d after=%d", beforeToggleRefresh, refreshCalls)
	}

	// Moving pointer away and back onto Beacon re-enables hover opening.
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	tt.Frame()
	hoverButton(t, tt, "Beacon")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatalf("re-entering Beacon after leaving should allow hover open again: state=%+v", state)
	}
}

func TestRailEscapeClosesHoverPreviewWithVisibleTooltip(t *testing.T) {
	var state quotapool.RailState
	pools := samplePools()
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				OpenOnHover: true,
				OnRefresh:   func(quotapool.Pool) {},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hoverButton(t, tt, "Beacon")
	tt.Advance(210 * time.Millisecond)
	if state.OpenID() != "beacon" || state.Pinned() {
		t.Fatalf("expected the unfocused hover preview: open=%q pinned=%t", state.OpenID(), state.Pinned())
	}
	hoverButton(t, tt, "Refresh quota")
	tt.Advance(700 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected the refresh tooltip to be visible before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || !tt.Focused("Beacon") {
		t.Fatalf("first Escape should bypass the tooltip, close the preview and restore focus: open=%q", state.OpenID())
	}
}

func TestRailLifecycleDisabledAncestorUnmountAndStateSwap(t *testing.T) {
	pools := samplePools()
	var state1, state2 quotapool.RailState
	defer state1.Reset()
	defer state2.Reset()

	activeState := ui.NewSignal(&state1)
	mounted := ui.NewSignal(true)
	ancestorDisabled := ui.NewSignal(false)
	disableBeacon := ui.NewSignal(false)
	refreshCalls := 0

	tt := testkit.New(t, func() {
		viewPools := func() []quotapool.Pool {
			viewPools := make([]quotapool.Pool, len(pools))
			copy(viewPools, pools)
			if disableBeacon.Get() {
				viewPools[1].Disabled = true
			}
			return viewPools
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(ancestorDisabled).Style(s.Background(s.Palette.Background)).Children(func() {
			ui.Show(mounted, func() {
				ui.DynamicOn(activeState.Get, func(st *quotapool.RailState) {
					quotapool.Rail(st, viewPools, quotapool.RailOptions{
						AlignBottom: true,
						OnRefresh: func(p quotapool.Pool) {
							refreshCalls++
						},
					})
				})
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open Beacon, then disable ancestor -> popover must close immediately and refresh button must not be clickable.
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected Beacon open, got %q", state1.OpenID())
	}
	ancestorDisabled.Set(true)
	// Inherited native state is committed after paint.
	tt.SettleFrames(2)
	if state1.OpenID() != "" {
		t.Fatalf("disabling ancestor must dismiss open popover: open=%q", state1.OpenID())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); ok {
		t.Fatal("overlay dialog remained mounted after ancestor became disabled")
	}

	// Re-enable ancestor, open Beacon, then disable Beacon pool -> popover must close immediately.
	ancestorDisabled.Set(false)
	tt.SettleFrames(2)
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected Beacon re-opened, got %q", state1.OpenID())
	}
	disableBeacon.Set(true)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("disabling active pool must dismiss open popover: open=%q", state1.OpenID())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); ok {
		t.Fatal("overlay dialog remained mounted after active pool became disabled")
	}

	// Re-enable Beacon, open it, unmount Rail -> unmount cleanup must retire state so remounting does not resurrect old card.
	disableBeacon.Set(false)
	tt.Frame()
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected Beacon open before unmount, got %q", state1.OpenID())
	}
	mounted.Set(false)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("unmounting Rail must retire RailState via unmount cleanup: open=%q", state1.OpenID())
	}
	mounted.Set(true)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("remounting Rail must not resurrect old open card: open=%q", state1.OpenID())
	}

	// Open with state1, swap to state2 -> unmount cleanup retires state1; pre-open state2 must NOT falsely trigger OnRefresh.
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected state1 open before swap, got %q", state1.OpenID())
	}
	state2.Open("aurora")
	beforeSwapRefresh := refreshCalls
	activeState.Set(&state2)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("swapping RailState must close previous state1: open=%q", state1.OpenID())
	}
	if refreshCalls != beforeSwapRefresh {
		t.Fatalf("swapping in an already-open RailState must not fire OnRefresh: before=%d after=%d", beforeSwapRefresh, refreshCalls)
	}
}

func TestRailCallbacksCloseButtonAndProgrammaticOpen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Reset()

	var events []string
	refreshCalls := 0

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				AlignBottom: true,
				OnOpenChange: func(id string, pinned bool) {
					if id == "" {
						events = append(events, "close")
					} else {
						events = append(events, id)
					}
				},
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
				},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Programmatic Open after mount must NOT trigger OnRefresh.
	state.Open("beacon")
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	tt.Advance(350 * time.Millisecond)
	if refreshCalls != 0 {
		t.Fatalf("programmatic state.Open must not trigger OnRefresh, got %d", refreshCalls)
	}
	if state.OpenID() != "beacon" {
		t.Fatal("programmatic opening should remain pinned outside the rail")
	}

	// Clicking header X close button MUST notify OnOpenChange("", false).
	events = nil
	if err := tt.Click("Close quota details"); err != nil {
		t.Fatalf("click close button: %v", err)
	}
	tt.Frame()
	if state.OpenID() != "" {
		t.Fatalf("expected closed after clicking X, got %q", state.OpenID())
	}
	if len(events) != 1 || events[0] != "close" {
		t.Fatalf("expected OnOpenChange close notification on X click, got %v", events)
	}
}

func TestRailShortViewportClampAndScrollOutDismiss(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Reset()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: false,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace")
		})
	}, testkit.WithSize(180, 165), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open the 2nd item (Beacon) inside a tiny 180x165 viewport and verify dialog stays strictly inside bounds.
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon button")
	}
	tt.ClickAt(beacon.Bounds.Center())
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon dialog in short viewport")
	}
	if dlg.Bounds.X < 0 || dlg.Bounds.Y < 0 || dlg.Bounds.X+dlg.Bounds.W > 180.5 || dlg.Bounds.Y+dlg.Bounds.H > 165.5 {
		t.Fatalf("short-viewport detail card overflowed 180x165 window: dlg=%+v", dlg.Bounds)
	}

	if math.Abs(float64(dlg.Bounds.X-12)) > 0.5 || math.Abs(float64(dlg.Bounds.Y-12)) > 0.5 {
		t.Fatalf("narrow dialog lost the viewport inset: %+v", dlg.Bounds)
	}
	// Scroll to the end of the 12-pool rail so Beacon leaves the viewport -> detail card must close.
	state.Scroll().ScrollTo(0, state.Scroll().MaxY())
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.OpenID() != "" {
		t.Fatalf("scrolling anchor out of view must dismiss detail card: open=%q scrollY=%v/%v", state.OpenID(), state.Scroll().Y(), state.Scroll().MaxY())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); ok {
		t.Fatal("dialog stayed mounted after anchor scrolled out of view")
	}
}

func TestRailHoverRefreshResumesOnActivation(t *testing.T) {
	var st quotapool.RailState
	var refreshed []string
	h := testkit.New(t, func() {
		quotapool.Rail(&st, samplePools(), quotapool.RailOptions{OnRefresh: func(p quotapool.Pool) { refreshed = append(refreshed, p.ID) }})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Aurora")
	hoverButton(t, h, "Beacon")
	h.Advance(45 * time.Millisecond)
	h.SetWindowActive(false)
	h.Frame()
	h.Advance(50 * time.Millisecond)
	if st.OpenID() != "beacon" || len(refreshed) != 1 {
		t.Fatalf("inactive open = %q, refreshes = %v", st.OpenID(), refreshed)
	}
	h.SetWindowActive(true)
	h.Frame()
	h.Advance(time.Second)
	if !slices.Equal(refreshed, []string{"aurora", "beacon"}) {
		t.Fatalf("refreshes after resume = %v", refreshed)
	}
}
