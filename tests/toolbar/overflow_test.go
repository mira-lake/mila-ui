package toolbar_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarFoldedMenuFollowsGroupEdits(t *testing.T) {
	var calls []string
	groups := []toolbar.Group{
		{ID: "edit", Label: "Edit", Items: []toolbar.Item{
			{ID: "undo", Label: "Undo", Icon: icons.Play()},
			{ID: "pin", Label: "Pin", Icon: icons.Lock(), Pinned: true},
			{ID: "redo", Label: "Redo", Icon: icons.Play()},
		}},
		{ID: "empty", Label: "Empty"},
		{ID: "files", Label: "Files", Items: []toolbar.Item{
			{ID: "save", Label: "Save", Icon: icons.Play(), OnClick: func() { calls = append(calls, "old") }},
		}},
	}
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			_ = rev.Get()
			return groups
		}, toolbar.Options{Width: 76, MoreLabel: prop.Str("More"),
			OnAction: func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(440, 440), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustAccess(t, tt, ui.RoleButton, "Pin")
	mustClick(t, tt, "More")
	checkMenu := func(want []string) {
		t.Helper()
		var names []string
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleMenuItem || a.Role == ui.RoleGroup && a.Name != "" {
				names = append(names, a.Name)
			}
		}
		if !slices.Equal(names, want) {
			t.Fatalf("menu reading order = %q, want %q", names, want)
		}
	}
	checkMenu([]string{"Edit", "Undo", "Redo", "Files", "Save"})
	panelWidth := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W
	groups[0].Items[1].Label = "Pinned action with a long accessible name that stays inline"
	rev.Set(1)
	tt.Frame()
	if got := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W; got != panelWidth {
		t.Fatalf("inline label changed menu width from %g to %g", panelWidth, got)
	}

	// Reuse both group and item slots while the popup is open.
	groups[0], groups[2] = groups[2], groups[0]
	files, edit := groups[0].Items, groups[2].Items
	files[0], edit[0] = edit[0], files[0]
	save := &edit[0]
	save.Label = "Save workspace changes"
	save.Badge = &badge.Item{Count: 3, Label: "Pending edits"}
	save.Shortcut = &menu.MenuShortcut{Hint: "Shift+S", Modifiers: ui.Shift, Key: ui.KeyS}
	save.OnClick = func() { calls = append(calls, "updated") }
	rev.Set(2)
	tt.Frame()
	checkMenu([]string{"Files", "Undo", "Edit", "Save workspace changes", "Redo"})
	if got := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W; got <= panelWidth {
		t.Fatalf("updated folded entry did not widen the menu: %g to %g", panelWidth, got)
	}
	row := mustAccess(t, tt, ui.RoleMenuItem, "Save workspace changes")
	if row.KeyShortcuts != "Shift+S" && row.KeyShortcuts != "⇧S" {
		t.Fatalf("updated keyboard shortcut = %q", row.KeyShortcuts)
	}
	if !strings.Contains(row.Description, "Pending edits") || !strings.Contains(row.Description, "3") || !tt.HasText("Shift+S") {
		t.Fatalf("updated menu row = %+v", row)
	}

	before := bytes.Clone(tt.Image().Pix)
	save.Icon = icons.Download()
	rev.Set(3)
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("changing the folded icon did not update the open menu")
	}
	mustClick(t, tt, "Save workspace changes")
	if !slices.Equal(calls, []string{"updated", "save"}) {
		t.Fatalf("moved action dispatched %q", calls)
	}
}

func TestToolbarFoldedCallbackUsesBuiltItem(t *testing.T) {
	var calls []string
	groups := []toolbar.Group{{Items: make([]toolbar.Item, 1)}}
	h := testkit.New(t, func() {
		groups[0].Items[0] = toolbar.Item{ID: "open", Label: "Open document", OnClick: func() { calls = append(calls, "built") }}
		toolbar.Toolbar(nil, groups, toolbar.Options{Width: 28, MoreLabel: prop.Str("More"),
			OnAction: func(id string) { calls = append(calls, id) },
		})
		// Overwrite the caller slice immediately after Toolbar returns.
		groups[0].Items[0] = toolbar.Item{ID: "other", OnClick: func() { calls = append(calls, "overwritten") }}
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	mustClick(t, tt, "Open document")
	if !slices.Equal(calls, []string{"built", "open"}) {
		t.Fatalf("activation after buffer reuse dispatched %q", calls)
	}
}

func TestToolbarFoldedActivationAfterHostReplacement(t *testing.T) {
	var state toolbar.State
	owner := ui.NewSignal(&state)
	var calls []string
	groups := []toolbar.Group{{Items: []toolbar.Item{
		{ID: "open", Label: "Open document", OnClick: func() { calls = append(calls, "old") }},
	}}}
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(st *toolbar.State) {
			toolbar.Toolbar(st, func() []toolbar.Group {
				_ = rev.Get()
				return groups
			}, toolbar.Options{
				Width:     28,
				MoreLabel: prop.Str("More"),
				OnAction:  func(id string) { calls = append(calls, id) },
			})
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	r := mustAccess(t, tt, ui.RoleMenuItem, "Open document").Bounds
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(pt, 0)
	owner.Set(nil)
	groups[0].Items[0].OnClick = func() { calls = append(calls, "new") }
	rev.Set(1)
	tt.Frame()
	tt.Release(pt)
	if state.IsMoreOpen() || len(calls) != 0 {
		t.Fatalf("replaced host open=%t, calls=%q", state.IsMoreOpen(), calls)
	}
	mustClick(t, tt, "More")
	mustClick(t, tt, "Open document")
	if !slices.Equal(calls, []string{"new", "open"}) {
		t.Fatalf("new host dispatched %q", calls)
	}
}

func TestToolbarScrolledMenuActivatesUpdatedItemByKey(t *testing.T) {
	var calls []string
	items := make([]toolbar.Item, 24)
	for i := range items {
		id := fmt.Sprintf("Command %d", i)
		items[i] = toolbar.Item{ID: id, Label: id, OnClick: func() { calls = append(calls, id) }}
	}
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			_ = rev.Get()
			return []toolbar.Group{{ID: "commands", Items: items}}
		}, toolbar.Options{
			Width: 32, MenuMaxHeight: 124, MoreLabel: prop.Str("More"),
			OnAction: func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	panel := mustAccess(t, tt, ui.RoleMenu, "More").Bounds
	tt.Wheel(ui.Point{X: panel.X + panel.W/2, Y: panel.Y + panel.H/2}, 0, 1000, false, 0)
	tt.Key(0, ui.KeyEnd)
	last := len(items) - 1
	id := items[last].ID
	items[last], items[last-1] = items[last-1], items[last]
	items[last-1].Label = "Updated command"
	items[last-1].OnClick = func() { calls = append(calls, "updated") }
	rev.Set(1)
	tt.Frame()
	row := mustAccess(t, tt, ui.RoleMenuItem, "Updated command")
	if row.Offscreen || row.Bounds.H == 0 {
		t.Fatalf("updated command not visible in scrolled popup: %+v", row)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(calls, []string{"updated", id}) {
		t.Fatalf("keyboard confirmation dispatched %q, want updated %q", calls, id)
	}
}

func TestToolbarFoldedBadgePriorityAndManualOverride(t *testing.T) {
	danger := badge.Item{Dot: true, Tone: badge.Danger}
	warning := badge.Item{Dot: true, Tone: badge.Warning}
	other := badge.Item{Dot: true, Tone: badge.Warning, Color: s.Hex("#776655")}
	groups := []toolbar.Group{{Items: []toolbar.Item{
		{ID: "muted", Label: "Unavailable", Disabled: true, Badge: &danger},
		{ID: "pin", Label: "Pin", Icon: icons.Lock(), Pinned: true, IconBadge: &danger},
		{ID: "busy", Label: "Working", Busy: true, Badge: &danger},
		{ID: "check", Label: "Check", IconBadge: &warning, Badge: &other},
		{ID: "later", Label: "Later", Badge: &other},
	}}}
	moreBadge := ui.NewSignal[*badge.Item](nil)
	summary := ui.NewSignal(toolbar.OverflowSummaryDot)
	h := testkit.New(t, func() {
		ui.DynamicOn(summary.Get, func(sum toolbar.OverflowSummary) {
			toolbar.Toolbar(nil, groups, toolbar.Options{
				Width:           76,
				MoreLabel:       prop.Str("More"),
				MoreBadge:       moreBadge.Get,
				OverflowSummary: sum,
			})
		})
	}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
	tt := h.Tester
	auto := bytes.Clone(tt.Image().Pix)
	moreBadge.Set(&warning)
	tt.Frame()
	if !bytes.Equal(auto, tt.Image().Pix) {
		t.Fatal("automatic summary differs from the first enabled folded warning")
	}
	moreBadge.Set(&badge.Item{Text: "Manual", Label: "Override"})
	summary.Set(toolbar.OverflowSummaryNone)
	tt.Frame()
	if !strings.Contains(mustAccess(t, tt, ui.RoleMenuButton, "More").Description, "Override") || !tt.HasText("Manual") {
		t.Fatal("manual badge missing with automatic summary off")
	}
	moreBadge.Set(nil)
	tt.Frame()
	if bytes.Equal(auto, tt.Image().Pix) || tt.HasText("Manual") {
		t.Fatal("turning the summary off did not clear the More badge")
	}
}

func TestToolbarOverflowDisabledRowKeepsExternalFocus(t *testing.T) {
	text := ui.NewSignal("editor")
	clicks := 0
	groups := []toolbar.Group{{
		ID: "g",
		Items: []toolbar.Item{
			{ID: "first", Label: "First", OnClick: func() { clicks++ }},
			{ID: "second", Label: "Second", OnClick: func() { clicks++ }},
			{ID: "locked", Label: "LockedRow", Disabled: true, OnClick: func() { clicks++ }},
		},
	}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.TextInput(text).Label("ExternalInput").Style(s.Width(200))
			toolbar.Toolbar(nil, groups, toolbar.Options{
				Width:     36,
				MoreLabel: prop.Str("More"),
				OnAction:  func(string) { clicks++ },
			})
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	tt := h.Tester

	h.MustClick("More")
	locked := mustAccess(t, tt, ui.RoleMenuItem, "LockedRow")
	if !locked.Disabled {
		t.Fatal("expected LockedRow in overflow menu to be disabled")
	}

	h.MustFocus("ExternalInput")
	tt.ClickAt(locked.Bounds.Center())
	if !tt.Focused("ExternalInput") {
		t.Fatal("clicking disabled toolbar overflow row stole focus from external input")
	}
	if clicks != 0 {
		t.Fatalf("disabled toolbar overflow row fired %d click(s)", clicks)
	}
}

func TestToolbarOverflowKeepOpenClickTransfersKeyboardFocus(t *testing.T) {
	for _, touch := range []bool{false, true} {
		name := "mouse"
		if touch {
			name = "touch"
		}
		t.Run(name, func(t *testing.T) {
			aOn := ui.NewSignal(false)
			bOn := ui.NewSignal(false)
			groups := []toolbar.Group{{
				ID: "g",
				Items: []toolbar.Item{
					{ID: "first", Label: "FirstToggle", Checked: aOn, KeepOpen: true},
					{ID: "second", Label: "SecondToggle", Checked: bOn, KeepOpen: true},
				},
			}}
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, groups, toolbar.Options{
					Width:     36,
					MoreLabel: prop.Str("More"),
				})
			}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
			tt := h.Tester

			h.MustClick("More")
			tt.Key(0, ui.KeyHome)
			tt.Frame()
			first := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "FirstToggle")
			second := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "SecondToggle")
			if !first.Focused {
				t.Fatalf("Home did not focus FirstToggle: %+v", first)
			}

			// Click/tap KeepOpen toggle B directly (without moving pointer over B first for touch).
			ptB := second.Bounds.Center()
			if touch {
				tt.Press(ptB, 0)
				tt.Release(ptB)
			} else {
				tt.ClickAt(ptB)
			}
			tt.Frame()
			if aOn.Peek() || !bOn.Peek() {
				t.Fatalf("clicking SecondToggle gave a=%v b=%v, want false/true", aOn.Peek(), bOn.Peek())
			}

			// Space must operate on focused SecondToggle (toggling B back off), NOT stale FirstToggle.
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if aOn.Peek() || bOn.Peek() {
				t.Fatalf("Space after clicking SecondToggle toggled stale row: a=%v b=%v, want false/false", aOn.Peek(), bOn.Peek())
			}
		})
	}
}

func TestToolbarOverflowPanelFitsBadgedRowAndTracksUpdates(t *testing.T) {
	const targetLabel = "Release notes"
	releaseBadge := ui.NewSignal[*badge.Item](&badge.Item{Text: "NEW", Tone: badge.Accent, Label: "New release ready"})
	alertBadge := ui.NewSignal[*badge.Item](&badge.Item{Dot: true, Tone: badge.Danger, Label: "Unread alert"})
	useIcon := ui.NewSignal(true)
	iconFallbackBadge := ui.NewSignal[*badge.Item](nil)
	explicitMenuW := ui.NewSignal[float32](0)
	var clicks []string
	var ctx *ui.Context

	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.DynamicOn(explicitMenuW.Get, func(menuW float32) {
			toolbar.Toolbar(nil, func() []toolbar.Group {
				var icon *ui.SVG
				if useIcon.Get() {
					icon = icons.Sparkles()
				}
				return []toolbar.Group{
					{
						ID:    "triage",
						Label: "Triage & Nodes",
						Items: []toolbar.Item{
							{ID: "reviews", Label: "Reviews", Icon: icons.MessageSquare(), ShowLabel: true, Badge: &badge.Item{Count: 3, Tone: badge.Brand}},
							{ID: "runner", Label: "Runner health", Icon: icons.Server(), ShowLabel: true, IconBadge: &badge.Item{Presence: badge.PresenceDegraded, Dot: true}},
						},
					},
					{
						ID:    "signals",
						Label: "Signals",
						Items: []toolbar.Item{
							{ID: "alerts", Label: "Alerts", Icon: icons.Bell(), IconBadge: alertBadge.Get()},
							{ID: "release-notes", Label: targetLabel, Icon: icon, ShowLabel: true, IconBadge: iconFallbackBadge.Get(), Badge: releaseBadge.Get()},
						},
					},
				}
			}, toolbar.Options{
				Width:     232,
				MenuWidth: menuW,
				Chrome:    true,
				MoreLabel: prop.Str("More"),
				OnAction:  func(id string) { clicks = append(clicks, id) },
			})
		})
	}, testkit.WithSize(720, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	tok := theme.TokensFor(ctx.Theme())
	fullLabelW := ctx.ShapeText(targetLabel, s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Body)), 0).Width

	assertLabelFitsBesideBadge := func(t *testing.T, badgeText string, hasLeadSlot bool) {
		t.Helper()
		row := mustAccess(t, tt, ui.RoleMenuItem, targetLabel).Bounds
		badgeBox, ok := tt.Find(badgeText)
		if !ok {
			t.Fatalf("missing badge text %q", badgeText)
		}
		labelStart := row.X + 10 // row horizontal padding
		if hasLeadSlot {
			labelStart += theme.IconDefault + theme.SpaceInline
		}
		badgeLeft := badgeBox.X - 4 // small multi-char pill padX
		availLabelW := badgeLeft - theme.SpaceInline - labelStart
		if availLabelW < fullLabelW {
			t.Fatalf("badge %q: available label width %.2f < shaped full width %.2f (row=%+v, badgeText=%+v)",
				badgeText, availLabelW, fullLabelW, row, badgeBox)
		}
	}

	mustClick(t, tt, "More")
	assertLabelFitsBesideBadge(t, "NEW", true)
	panelWithBadgeW := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W

	// Pixel comparison against an unconstrained explicit wide panel confirms no ellipsis was painted.
	cropLabel := func() []byte {
		row := mustAccess(t, tt, ui.RoleMenuItem, targetLabel).Bounds
		img := tt.Image()
		x0 := int(row.X + 10 + theme.IconDefault + theme.SpaceInline)
		x1 := min(img.Bounds().Max.X, x0+int(fullLabelW)+2)
		y0, y1 := int(row.Y+4), int(row.Y+row.H-4)
		var out []byte
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := img.RGBAAt(x, y)
				out = append(out, p.R, p.G, p.B, p.A)
			}
		}
		return out
	}
	autoPixels := cropLabel()

	// Explicit MenuWidth stays authoritative and gives the unconstrained pixel reference.
	explicitMenuW.Set(260)
	tt.Frame()
	mustClick(t, tt, "More")
	if got := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W; got != 260 {
		t.Fatalf("explicit MenuWidth = %g, want 260", got)
	}
	widePixels := cropLabel()
	if !bytes.Equal(autoPixels, widePixels) {
		t.Fatalf("auto-sized label pixels differed from unconstrained 260-DIP menu (likely truncated/ellipsized)")
	}

	// Return to auto-sizing and test live badge updates, hiding, no-badge, icon overlay, and iconless fallback.
	explicitMenuW.Set(0)
	tt.Frame()
	mustClick(t, tt, "More")

	// Updating badge text widens the open panel to keep the full label visible.
	releaseBadge.Set(&badge.Item{Text: "RELEASED", Tone: badge.Accent})
	tt.Frame()
	assertLabelFitsBesideBadge(t, "RELEASED", true)
	if got := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W; got <= panelWithBadgeW {
		t.Fatalf("wider badge text did not widen panel: %g -> %g", panelWithBadgeW, got)
	}

	// Hiding the badge drops the extra badge width and matches a nil badge.
	releaseBadge.Set(&badge.Item{Text: "RELEASED", Tone: badge.Accent, Invisible: true})
	tt.Frame()
	hiddenBadgeW := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W
	if hiddenBadgeW >= panelWithBadgeW {
		t.Fatalf("hidden badge kept wide panel: hidden=%g, visible=%g", hiddenBadgeW, panelWithBadgeW)
	}
	releaseBadge.Set(nil)
	tt.Frame()
	noBadgeW := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W
	if hiddenBadgeW != noBadgeW {
		t.Fatalf("hidden badge width %g != no-badge width %g", hiddenBadgeW, noBadgeW)
	}

	// Icon overlay badge on an icon row must not add extra inline badge width.
	iconFallbackBadge.Set(&badge.Item{Text: "HOT", Tone: badge.Danger})
	tt.Frame()
	overlayW := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W
	if overlayW != noBadgeW {
		t.Fatalf("icon-overlay IconBadge widened panel from %g to %g", noBadgeW, overlayW)
	}

	// Removing the icon promotes IconBadge into the inline fallback slot and widens the panel so the label fits.
	useIcon.Set(false)
	tt.Frame()
	assertLabelFitsBesideBadge(t, "HOT", true) // sibling Alerts still keeps group leadSlot
	if got := mustAccess(t, tt, ui.RoleMenu, "More").Bounds.W; got <= noBadgeW {
		t.Fatalf("iconless fallback IconBadge did not widen panel: %g -> %g", noBadgeW, got)
	}

	// Restore icon + NEW badge and verify narrow viewport clamping and activation still work.
	useIcon.Set(true)
	iconFallbackBadge.Set(nil)
	releaseBadge.Set(&badge.Item{Text: "NEW", Tone: badge.Accent})
	tt.Resize(160, 400)
	tt.Frame()
	narrowPanel := mustAccess(t, tt, ui.RoleMenu, "More").Bounds
	if narrowPanel.W > 136 {
		t.Fatalf("narrow window panel width = %g, want <= 136", narrowPanel.W)
	}
	mustClick(t, tt, targetLabel)
	if !slices.Equal(clicks, []string{"release-notes"}) {
		t.Fatalf("overflow item click dispatched %q, want [release-notes]", clicks)
	}
}

func TestOverflowKeepsRoomForToggleCheck(t *testing.T) {
	checked := ui.NewSignal(false)
	groups := []toolbar.Group{{Items: []toolbar.Item{{
		ID: "toggle", ShowLabel: true, Label: "Show workspace changes", Icon: icons.LayoutGrid(), Checked: checked, KeepOpen: true,
	}}}}
	h := testkit.New(t, func() { toolbar.Toolbar(nil, groups, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")}) }, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	mustClick(t, h.Tester, "More")
	panel := func() ui.Rect { return mustAccess(t, h.Tester, ui.RoleMenu, "More").Bounds }
	before := panel()
	checked.Set(true)
	h.Frame()
	if after := panel(); after.W != before.W {
		t.Fatalf("toggling an item resized the menu from %v to %v", before, after)
	}
}
