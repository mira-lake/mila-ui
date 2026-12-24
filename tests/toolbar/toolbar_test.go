package toolbar_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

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

func mustAccess(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return info
}

func mustClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %q: %v", name, err)
	}
}

func settleLayout(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; tt.FrameRequested() && i < 8; i++ {
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("layout did not settle")
	}
}

func TestToolbarAdaptiveFitOverflowRestoreAndThresholdStability(t *testing.T) {
	var state toolbar.State
	var actions []string

	makeGroups := func() []toolbar.Group {
		return []toolbar.Group{
			{
				ID:    "session",
				Label: "Session",
				Items: []toolbar.Item{
					{ID: "overview", Label: "Overview", Icon: icons.TableProperties(), Variant: toolbar.VariantSubtle},
					{ID: "run", Label: "Run checks", Icon: icons.Play(), ShowLabel: true},
				},
			},
			{
				ID:    "workspace",
				Label: "Workspace",
				Items: []toolbar.Item{
					{ID: "branch", Label: "Switch branch", Icon: icons.GitBranch(), ShowLabel: true},
					{ID: "logs", Label: "Export logs", Icon: icons.Download(), ShowLabel: true},
					{ID: "archive", Label: "Archive run", Icon: icons.Trash(), ShowLabel: true, Danger: true},
				},
			},
		}
	}

	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			toolbar.Toolbar(&state, makeGroups(), toolbar.Options{
				Label:    prop.Str("Workspace actions"),
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(760, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	settleLayout(t, tt)

	if tt.Timers() != 0 {
		t.Fatalf("initial wide render left a pending timer: %d", tt.Timers())
	}
	mustAccess(t, tt, ui.RoleToolbar, "Workspace actions")
	for _, label := range []string{"Overview", "Run checks", "Switch branch", "Export logs", "Archive run"} {
		mustAccess(t, tt, ui.RoleButton, label)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More actions"); ok {
		t.Fatal("More trigger appeared when all items fit inline")
	}

	// Narrow so trailing items fold into More.
	tt.Resize(300, 320)
	settleLayout(t, tt)
	mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Archive run"); ok {
		t.Fatal("trailing item remained inline on narrow width")
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("More actions") {
		t.Fatal("End did not focus the overflow trigger")
	}
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Archive run")
	tt.Key(0, ui.KeyEscape)
	if state.IsMoreOpen() || !tt.Focused("More actions") {
		t.Fatal("Escape did not return focus to the overflow trigger")
	}

	mustClick(t, tt, "More actions")
	if !state.IsMoreOpen() {
		t.Fatal("expected More menu to open")
	}
	mustAccess(t, tt, ui.RoleMenuItem, "Archive run")
	mustClick(t, tt, "Archive run")
	if state.IsMoreOpen() {
		t.Fatal("activating standard overflow item did not close More")
	}
	if len(actions) != 1 || actions[0] != "archive" {
		t.Fatalf("unexpected action log: %v", actions)
	}

	// Sweep across threshold widths to verify zero oscillation and idle convergence.
	for w := 240; w <= 560; w += 17 {
		tt.Resize(float32(w), 320)
		settleLayout(t, tt)
		h.AssertBudget(fmt.Sprintf("width-%d-idle", w), testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			tt.Advance(250 * time.Millisecond)
		})
		if tt.Timers() != 0 {
			t.Fatalf("width %d left pending timer: %d", w, tt.Timers())
		}
	}

	// Restore full width: More disappears and items return inline.
	tt.Resize(760, 320)
	settleLayout(t, tt)
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More actions"); ok {
		t.Fatal("More trigger lingered after restoring wide width")
	}
	mustAccess(t, tt, ui.RoleButton, "Archive run")
}

func TestToolbarBadgesInlineGrowthOverflowPreservationAndSummaryNonConflation(t *testing.T) {
	var state toolbar.State
	reviewCount := ui.NewSignal(3)
	degraded := ui.NewSignal(true)
	disabledAlert := ui.NewSignal(false)
	summaryMode := ui.NewSignal(toolbar.OverflowSummaryDot)

	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			ui.DynamicOn(summaryMode.Get, func(sum toolbar.OverflowSummary) {
				toolbar.Toolbar(&state, func() []toolbar.Group {
					reviewBadge := badge.Item{
						Count: reviewCount.Get(),
						Tone:  badge.Brand,
						Label: "Pending reviews",
					}
					runnerPresence := badge.PresenceOnline
					if degraded.Get() {
						runnerPresence = badge.PresenceDegraded
					}
					runnerBadge := badge.Item{
						Presence: runnerPresence,
						Dot:      true,
						Anchor:   badge.BottomEnd,
						Overlap:  badge.Circular,
					}
					releaseBadge := badge.Item{
						Text:  "NEW",
						Tone:  badge.Accent,
						Label: "New release ready",
					}
					dis := disabledAlert.Get()
					return []toolbar.Group{
						{
							ID: "ops",
							Items: []toolbar.Item{
								{ID: "overview", Label: "Overview", Icon: icons.TableProperties()},
								{ID: "reviews", Label: "Reviews", Icon: icons.MessageSquare(), ShowLabel: true, Badge: &reviewBadge},
								{ID: "runner", Label: "Runner health", Icon: icons.Terminal(), IconBadge: &runnerBadge, Busy: dis},
								{ID: "release", Label: "Release notes", Icon: icons.Sparkles(), Badge: &releaseBadge, Disabled: dis},
							},
						},
					}
				}, toolbar.Options{
					Label:           prop.Str("Operations"),
					OverflowSummary: sum,
				})
			})
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	settleLayout(t, tt)

	revSmall := mustAccess(t, tt, ui.RoleButton, "Reviews")
	runnerSmall := mustAccess(t, tt, ui.RoleButton, "Runner health")
	if !strings.Contains(revSmall.Description, "3") {
		t.Fatalf("expected inline badge count in accessible description, got %q", revSmall.Description)
	}
	if revSmall.Bounds.X+revSmall.Bounds.W > runnerSmall.Bounds.X {
		t.Fatalf("inline badged button overlapped neighbor: %+v vs %+v", revSmall.Bounds, runnerSmall.Bounds)
	}
	if runnerSmall.Bounds.W != runnerSmall.Bounds.H {
		t.Fatalf("corner presence badge distorted icon-only square button: %+v", runnerSmall.Bounds)
	}

	// Grow count from single digit to 99+ cap: button widens without overlapping neighbor.
	reviewCount.Set(142)
	tt.Frame()
	if !tt.HasText("99+") {
		t.Fatal("expected 99+ capped pill inline")
	}
	revGrown := mustAccess(t, tt, ui.RoleButton, "Reviews")
	runnerShifted := mustAccess(t, tt, ui.RoleButton, "Runner health")
	if revGrown.Bounds.W <= revSmall.Bounds.W {
		t.Fatalf("expected button width to grow for 99+ pill (%v -> %v)", revSmall.Bounds.W, revGrown.Bounds.W)
	}
	if revGrown.Bounds.X+revGrown.Bounds.W > runnerShifted.Bounds.X {
		t.Fatalf("99+ button overlapped neighbor: %+v vs %+v", revGrown.Bounds, runnerShifted.Bounds)
	}

	// Shrink so badged items move into More: More gets semantic dot description, never hidden count.
	tt.Resize(180, 320)
	settleLayout(t, tt)
	moreInfo := mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if !strings.Contains(moreInfo.Description, "Contains actions with active status or notifications") || strings.Contains(moreInfo.Description, "3") {
		t.Fatalf("unexpected More summary description %q", moreInfo.Description)
	}

	mustClick(t, tt, "More actions")
	if !tt.HasText("99+") || !tt.HasText("NEW") {
		t.Fatal("overflow menu lost visible pill badges")
	}
	revMenu := mustAccess(t, tt, ui.RoleMenuItem, "Reviews")
	runnerMenu := mustAccess(t, tt, ui.RoleMenuItem, "Runner health")
	if !strings.Contains(revMenu.Description, "99+") {
		t.Fatalf("overflow Reviews lost accessible badge summary: %q", revMenu.Description)
	}
	if !strings.Contains(strings.ToLower(runnerMenu.Description), "degraded") {
		t.Fatalf("overflow Runner health lost presence description: %q", runnerMenu.Description)
	}
	tt.Key(0, ui.KeyEscape)

	// Clear active badges and make the remaining badged items unavailable.
	reviewCount.Set(0)
	disabledAlert.Set(true)
	tt.Frame()
	morePlain := mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if strings.Contains(morePlain.Description, "Contains actions") || strings.Contains(morePlain.Description, "notifications") {
		t.Fatalf("More showed a summary when only unbadged or unavailable items overflowed: %q", morePlain.Description)
	}

	// Re-enable badges but set OverflowSummaryNone: More suppresses summary while menu keeps badges.
	reviewCount.Set(5)
	disabledAlert.Set(false)
	summaryMode.Set(toolbar.OverflowSummaryNone)
	tt.Frame()
	if strings.Contains(mustAccess(t, tt, ui.RoleMenuButton, "More actions").Description, "Contains actions") {
		t.Fatal("OverflowSummaryNone failed to suppress More summary")
	}
}

func TestToolbarSharedStateSingleActivationSwitchAndDynamicOpenUpdates(t *testing.T) {
	var state toolbar.State
	terminalOpen := ui.NewSignal(true)
	keepAwake := ui.NewSignal(false)
	includeExtra := ui.NewSignal(false)

	clickCounts := map[string]int{}
	actionCounts := map[string]int{}

	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			toolbar.Toolbar(&state, func() []toolbar.Group {
				sessionItems := []toolbar.Item{
					{
						ID:      "overview",
						Label:   "Overview",
						Icon:    icons.TableProperties(),
						Variant: toolbar.VariantSubtle,
						OnClick: func() { clickCounts["overview"]++ },
					},
					{
						ID:      "terminal",
						Label:   "Terminal",
						Icon:    icons.Terminal(),
						Checked: terminalOpen,
						OnClick: func() { clickCounts["terminal"]++ },
					},
				}
				if includeExtra.Get() {
					sessionItems = append(sessionItems, toolbar.Item{
						ID:      "inserted",
						Label:   "Inserted action",
						Icon:    icons.Sparkles(),
						OnClick: func() { clickCounts["inserted"]++ },
					})
				}
				return []toolbar.Group{
					{ID: "main", Items: sessionItems},
					{
						ID: "secondary",
						Items: []toolbar.Item{
							{
								ID:       "side-chat",
								Label:    "Side chat",
								Icon:     icons.MessageSquare(),
								Shortcut: &menu.MenuShortcut{Hint: "Ctrl+;", Modifiers: ui.Ctrl, Key: ui.KeySemicolon},
								OnClick:  func() { clickCounts["side-chat"]++ },
							},
						},
					},
					{
						ID: "prefs",
						Items: []toolbar.Item{
							{
								ID:          "keep-awake",
								Label:       "Keep computer awake",
								Description: "Only for this session",
								Checked:     keepAwake,
								Switch:      true,
								OnClick:     func() { clickCounts["keep-awake"]++ },
							},
						},
					},
				}
			}, toolbar.Options{
				Label:    prop.Str("Session controls"),
				OnAction: func(id string) { actionCounts[id]++ },
			})
		})
	}, testkit.WithSize(520, 340), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	settleLayout(t, tt)

	// Inline Toggle & Switch single-activation check.
	if !mustAccess(t, tt, ui.RoleToggleButton, "Terminal").Checked {
		t.Fatal("expected initial Terminal toggle checked")
	}
	mustClick(t, tt, "Terminal")
	if terminalOpen.Peek() || clickCounts["terminal"] != 1 || actionCounts["terminal"] != 1 {
		t.Fatalf("inline toggle expected false & 1 call, got on=%v clicks=%d actions=%d", terminalOpen.Peek(), clickCounts["terminal"], actionCounts["terminal"])
	}

	mustClick(t, tt, "Keep computer awake")
	if !keepAwake.Peek() || clickCounts["keep-awake"] != 1 || actionCounts["keep-awake"] != 1 {
		t.Fatalf("inline switch expected true & 1 call, got on=%v clicks=%d actions=%d", keepAwake.Peek(), clickCounts["keep-awake"], actionCounts["keep-awake"])
	}

	// Narrow so Terminal, Side chat, and Keep computer awake fold into More.
	tt.Resize(120, 340)
	settleLayout(t, tt)
	mustClick(t, tt, "More actions")
	if !state.IsMoreOpen() {
		t.Fatal("expected More open")
	}

	// Switch inside More flips bool once and stays open (KeepOpen).
	if !mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Keep computer awake").Checked {
		t.Fatal("overflow switch did not reflect host true state")
	}
	mustClick(t, tt, "Keep computer awake")
	if keepAwake.Peek() || !state.IsMoreOpen() || clickCounts["keep-awake"] != 2 || actionCounts["keep-awake"] != 2 {
		t.Fatalf("overflow switch flip mismatch: keepAwake=%v open=%v clicks=%d actions=%d", keepAwake.Peek(), state.IsMoreOpen(), clickCounts["keep-awake"], actionCounts["keep-awake"])
	}

	// Mutate item list & locale while More is open, then click Side chat: must dispatch to side-chat, not shifted index!
	includeExtra.Set(true)
	tt.SetLocale("zh-Hans")
	if !state.IsMoreOpen() {
		t.Fatal("More closed unexpectedly during dynamic item/locale update")
	}
	mustAccess(t, tt, ui.RoleMenuButton, "更多操作")
	mustClick(t, tt, "Side chat")
	if clickCounts["side-chat"] != 1 || actionCounts["side-chat"] != 1 || clickCounts["inserted"] != 0 {
		t.Fatalf("dynamic update dispatched wrong item: clicks=%v actions=%v", clickCounts, actionCounts)
	}
}

func TestToolbarPinnedRetentionSubmenuCascadeKeyboardAndFocusRecovery(t *testing.T) {
	var state toolbar.State
	var dispatched []string

	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			groups := []toolbar.Group{
				{
					ID: "edit",
					Items: []toolbar.Item{
						{ID: "format", Label: "Format", Icon: icons.SlidersHorizontal(), ShowLabel: true},
						{ID: "disabled", Label: "Locked", Icon: icons.Lock(), Disabled: true},
						{
							ID:        "target",
							Label:     "Target",
							Icon:      icons.Folder(),
							ShowLabel: true,
							Children: []menu.MenuGroup{
								{
									ID: "envs",
									Items: []menu.Entry{
										{ID: "target:staging", Label: "Staging"},
										{ID: "target:prod", Label: "Production"},
									},
								},
							},
						},
					},
				},
				{
					ID: "primary",
					Items: []toolbar.Item{
						{
							ID:        "deploy",
							Label:     "Run pipeline",
							Icon:      icons.Play(),
							ShowLabel: true,
							Pinned:    true,
							Variant:   toolbar.VariantPrimary,
						},
					},
				},
			}
			toolbar.Toolbar(&state, groups, toolbar.Options{
				Label:    prop.Str("Pipeline toolbar"),
				OnAction: func(id string) { dispatched = append(dispatched, id) },
			})
		})
	}, testkit.WithSize(620, 340), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	settleLayout(t, tt)

	// Roving focus skips disabled item and reaches Target & Run pipeline.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Format") {
		t.Fatal("expected Tab to focus first enabled toolbar item Format")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Target") {
		t.Fatal("expected Right arrow to skip disabled Locked and focus Target")
	}

	// Narrow to medium width: unpinned Target folds into More while Pinned "Run pipeline" stays inline!
	// Because Target had focus and folded into More, focus must recover onto More actions.
	tt.Resize(290, 340)
	settleLayout(t, tt)
	mustAccess(t, tt, ui.RoleButton, "Run pipeline")
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Target"); ok {
		t.Fatal("expected unpinned Target to overflow ahead of pinned Run pipeline")
	}
	if !tt.Focused("More actions") {
		t.Fatal("expected focus to recover to More actions when focused item overflowed")
	}

	// Open More with Enter, navigate into cascading Target submenu, and invoke Staging.
	tt.Key(0, ui.KeyEnter)
	if !state.IsMoreOpen() {
		t.Fatal("Enter on focused More trigger did not open overflow menu")
	}
	mustAccess(t, tt, ui.RoleMenuItem, "Target")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")
	tt.Key(0, ui.KeyEnter)
	if len(dispatched) != 1 || dispatched[0] != "target:staging" {
		t.Fatalf("expected cascading submenu action target:staging, got %v", dispatched)
	}
	if state.IsMoreOpen() {
		t.Fatal("activating cascading submenu item did not close More")
	}
}

func TestToolbarPinnedCompactFallbackAndChromeBudget(t *testing.T) {
	width := ui.NewSignal[float32](300)
	var state toolbar.State
	calls := 0
	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.DynamicOn(width.Get, func(w float32) {
			toolbar.Toolbar(&state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run pipeline", Icon: icons.Play(), ShowLabel: true, Pinned: true, OnClick: func() { calls++ }},
				{ID: "other", Label: "Secondary command", ShowLabel: true},
			}}}, toolbar.Options{Label: prop.Str("Actions"), Width: w, Chrome: true})
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	full := mustAccess(t, tt, ui.RoleButton, "Run pipeline").Bounds.W
	width.Set(140)
	tt.Frame()
	compact := mustAccess(t, tt, ui.RoleButton, "Run pipeline")
	if compact.Bounds.W >= full {
		t.Fatal("pinned action did not compact")
	}
	bar := mustAccess(t, tt, ui.RoleToolbar, "Actions")
	more := mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if bar.Bounds.W >= 140 || more.Bounds.X+more.Bounds.W > bar.Bounds.X+bar.Bounds.W {
		t.Fatal("Chrome did not wrap its contents within budget")
	}
	mustClick(t, tt, "Run pipeline")
	if calls != 1 {
		t.Fatalf("compact action invoked %d times", calls)
	}
	width.Set(60)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Run pipeline"); ok {
		t.Fatal("pinned icon should overflow when even compact width cannot fit")
	}
	mustClick(t, tt, "More actions")
	mustAccess(t, tt, ui.RoleMenuItem, "Run pipeline")
	tt.Key(0, ui.KeyEscape)
	width.Set(300)
	tt.Frame()
	if got := mustAccess(t, tt, ui.RoleButton, "Run pipeline").Bounds.W; got != full {
		t.Fatalf("widening did not restore label width: %v != %v", got, full)
	}
}

func TestToolbarChildMenuContentWidthAndOverride(t *testing.T) {
	for _, overflow := range []bool{false, true} {
		for _, requested := range []float32{0, 232} {
			t.Run(fmt.Sprintf("overflow=%v/width=%v", overflow, requested), func(t *testing.T) {
				checked := ui.NewSignal(true)
				w := float32(500)
				if overflow {
					w = 60
				}
				h := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(false))
					toolbar.Toolbar(nil, []toolbar.Group{{ID: "targets", Items: []toolbar.Item{{ID: "target", Label: "Target", Icon: icons.Folder(), ShowLabel: true, Children: []menu.MenuGroup{{ID: "env", Label: "Environment", Items: []menu.Entry{{ID: "stage", Label: "Staging", Checked: checked}}}}}}}}, toolbar.Options{Width: w, MenuWidth: requested, OnAction: func(string) {}})
				}, testkit.WithSize(720, 400), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.SetLocale("en")
				if overflow {
					mustClick(t, tt, "More actions")
					tt.Key(0, ui.KeyEnd)
					tt.Key(0, ui.KeyRight)
				} else {
					mustClick(t, tt, "Target")
				}
				row := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Staging")
				if requested == 0 && row.Bounds.W > 180 {
					t.Fatalf("short child menu is too wide: %v", row.Bounds.W)
				}
				if requested > 0 && row.Bounds.W < 200 {
					t.Fatalf("explicit width was ignored: %v", row.Bounds.W)
				}
			})
		}
	}
}

func TestToolbarFilterSelectionStaysInsideTheHitTarget(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			appearance := theme.NewAppearance(options)
			active := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Current().SetTheme(appearance.Theme)
				toolbar.Toolbar(nil, []toolbar.Group{{ID: "events", Items: []toolbar.Item{{
					ID: "thought", Label: "Thinking", Checked: active, Variant: toolbar.VariantFilter,
					Badge: &badge.Item{Count: 117, Max: badge.NoMax},
				}}}}, toolbar.Options{Label: prop.Str("Categories")})
			}, testkit.WithSize(360, 120), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
			tt := h.Tester
			tt.MoveTo(ui.Point{X: 340, Y: 95})
			const name = "Thinking 117"
			box := mustAccess(t, tt, ui.RoleToggleButton, name).Bounds
			// Sample the empty top inset and the center of the underline, away from glyphs.
			x := int(box.X + box.W/2)
			top, line := int(box.Y+2), int(box.Y+box.H-4)
			topWas, lineWas := tt.Image().RGBAAt(x, top), tt.Image().RGBAAt(x, line)
			active.Set(true)
			tt.Frame()
			checked := mustAccess(t, tt, ui.RoleToggleButton, name)
			if !checked.Checked || checked.Bounds != box || !tt.HasText("117") {
				t.Fatalf("selection moved the target or lost the count: %+v", checked)
			}
			after := tt.Image()
			if after.RGBAAt(x, top) != topWas || after.RGBAAt(x, line) == lineWas {
				t.Fatal("selected category should change its underline while keeping the upper inset clear")
			}

			if options.Mode == theme.AppearanceBlack {
				pixel := after.RGBAAt(x, top)
				if pixel.R != 0 || pixel.G != 0 || pixel.B != 0 {
					t.Fatalf("OLED filter resting face = %v, want black", pixel)
				}
			}
		})
	}
}

func TestToolbarSubmenuFitUsesItsRenderedChevron(t *testing.T) {
	checked := ui.NewSignal(true)
	width := ui.NewSignal[float32](300)
	// Children take precedence over switch behavior in both placements.
	switchFlag := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			toolbar.Toolbar(nil, func() []toolbar.Group {
				return []toolbar.Group{{Items: []toolbar.Item{
					{ID: "target", Label: "Execution target", Checked: checked, Switch: switchFlag.Get(),
						Children: []menu.MenuGroup{{ID: "env", Items: []menu.Entry{{ID: "prod", Label: "Production"}}}}},
				}}}
			}, toolbar.Options{MoreLabel: prop.Str("More")})
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	settleLayout(t, tt)
	width.Set(mustAccess(t, tt, ui.RoleMenuButton, "Execution target").Bounds.W)
	switchFlag.Set(true)
	tt.Frame()
	settleLayout(t, tt)
	mustAccess(t, tt, ui.RoleMenuButton, "Execution target")
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); ok {
		t.Fatal("submenu overflowed because its unused switch track was measured")
	}
}
