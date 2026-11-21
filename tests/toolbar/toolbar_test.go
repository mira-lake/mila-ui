package toolbar_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func mustAccess(t *testing.T, tt *ui.Tester, role ui.Role, name string) ui.AccessInfo {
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

func TestToolbarAdaptiveFitOverflowRestoreAndThresholdStability(t *testing.T) {
	var state toolbar.State
	builds := 0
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

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			toolbar.Toolbar(c, &state, makeGroups(), toolbar.Options{
				Label:        "Workspace actions",
				ReduceMotion: true,
				OnAction:     func(id string) { actions = append(actions, id) },
			})
		})
	}, 760, 320)
	tt.SetLocale("en")

	if tt.FramePending() {
		t.Fatal("initial wide render left a pending animation frame")
	}
	mustAccess(t, tt, ui.RoleToolbar, "Workspace actions")
	for _, label := range []string{"Overview", "Run checks", "Switch branch", "Export logs", "Archive run"} {
		mustAccess(t, tt, ui.RoleButton, label)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More actions"); ok {
		t.Fatal("More trigger appeared when all items fit inline")
	}

	// Narrow so trailing items fold into More.
	tt.SetSize(300, 320)
	if tt.FramePending() {
		t.Fatal("narrow resize left a pending animation frame")
	}
	mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Archive run"); ok {
		t.Fatal("trailing item remained inline on narrow width")
	}

	mustClick(t, tt, "More actions")
	if !state.MoreOpen {
		t.Fatal("expected More menu to open")
	}
	mustAccess(t, tt, ui.RoleMenuItem, "Archive run")
	mustClick(t, tt, "Archive run")
	if state.MoreOpen {
		t.Fatal("activating standard overflow item did not close More")
	}
	if len(actions) != 1 || actions[0] != "archive" {
		t.Fatalf("unexpected action log: %v", actions)
	}

	// Sweep across threshold widths to verify zero oscillation and idle convergence.
	for w := 240; w <= 560; w += 17 {
		tt.SetSize(w, 320)
		if tt.FramePending() {
			t.Fatalf("width %d left pending frame", w)
		}
		before := builds
		tt.Advance(250 * time.Millisecond)
		if builds != before {
			t.Fatalf("width %d scheduled %d idle rebuilds", w, builds-before)
		}
	}

	// Restore full width: More disappears and items return inline.
	tt.SetSize(760, 320)
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More actions"); ok {
		t.Fatal("More trigger lingered after restoring wide width")
	}
	mustAccess(t, tt, ui.RoleButton, "Archive run")
}

func TestToolbarBadgesInlineGrowthOverflowPreservationAndSummaryNonConflation(t *testing.T) {
	var state toolbar.State
	reviewCount := 3
	degraded := true
	disabledAlert := false
	summaryMode := toolbar.OverflowSummaryDot

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			reviewBadge := badge.BadgeOptions{
				Count: reviewCount,
				Tone:  badge.BadgeBrand,
				Label: "Pending reviews",
			}
			runnerPresence := badge.PresenceOnline
			if degraded {
				runnerPresence = badge.PresenceDegraded
			}
			runnerBadge := badge.PresenceBadge(runnerPresence)
			releaseBadge := badge.BadgeOptions{
				Text:  "NEW",
				Tone:  badge.BadgeAccent,
				Label: "New release ready",
			}
			groups := []toolbar.Group{
				{
					ID: "ops",
					Items: []toolbar.Item{
						{ID: "overview", Label: "Overview", Icon: icons.TableProperties()},
						{ID: "reviews", Label: "Reviews", Icon: icons.MessageSquare(), ShowLabel: true, Badge: &reviewBadge},
						{ID: "runner", Label: "Runner health", Icon: icons.Terminal(), IconBadge: &runnerBadge, Busy: disabledAlert},
						{ID: "release", Label: "Release notes", Icon: icons.Sparkles(), Badge: &releaseBadge, Disabled: disabledAlert},
					},
				},
			}
			toolbar.Toolbar(c, &state, groups, toolbar.Options{
				Label:           "Operations",
				OverflowSummary: summaryMode,
				ReduceMotion:    true,
			})
		})
	}, 640, 320)
	tt.SetLocale("en")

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
	reviewCount = 142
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
	tt.SetSize(180, 320)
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
	reviewCount = 0
	disabledAlert = true
	tt.Frame()
	morePlain := mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if strings.Contains(morePlain.Description, "Contains actions") || strings.Contains(morePlain.Description, "notifications") {
		t.Fatalf("More showed a summary when only unbadged or unavailable items overflowed: %q", morePlain.Description)
	}

	// Re-enable badges but set OverflowSummaryNone: More suppresses summary while menu keeps badges.
	reviewCount = 5
	disabledAlert = false
	summaryMode = toolbar.OverflowSummaryNone
	tt.Frame()
	if strings.Contains(mustAccess(t, tt, ui.RoleMenuButton, "More actions").Description, "Contains actions") {
		t.Fatal("OverflowSummaryNone failed to suppress More summary")
	}
}

func TestToolbarSharedStateSingleActivationSwitchAndDynamicOpenUpdates(t *testing.T) {
	var state toolbar.State
	terminalOpen := true
	keepAwake := false
	includeExtra := false

	clickCounts := map[string]int{}
	actionCounts := map[string]int{}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(12).Children(func() {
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
					Checked: &terminalOpen,
					OnClick: func() { clickCounts["terminal"]++ },
				},
			}
			if includeExtra {
				sessionItems = append(sessionItems, toolbar.Item{
					ID:      "inserted",
					Label:   "Inserted action",
					Icon:    icons.Sparkles(),
					OnClick: func() { clickCounts["inserted"]++ },
				})
			}
			groups := []toolbar.Group{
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
							Checked:     &keepAwake,
							Switch:      true,
							OnClick:     func() { clickCounts["keep-awake"]++ },
						},
					},
				},
			}
			toolbar.Toolbar(c, &state, groups, toolbar.Options{
				Label:        "Session controls",
				ReduceMotion: true,
				OnAction:     func(id string) { actionCounts[id]++ },
			})
		})
	}, 520, 340)
	tt.SetLocale("en")

	// Inline Toggle & Switch single-activation check.
	if !mustAccess(t, tt, ui.RoleToggleButton, "Terminal").Checked {
		t.Fatal("expected initial Terminal toggle checked")
	}
	mustClick(t, tt, "Terminal")
	if terminalOpen || clickCounts["terminal"] != 1 || actionCounts["terminal"] != 1 {
		t.Fatalf("inline toggle expected false & 1 call, got on=%v clicks=%d actions=%d", terminalOpen, clickCounts["terminal"], actionCounts["terminal"])
	}

	mustClick(t, tt, "Keep computer awake")
	if !keepAwake || clickCounts["keep-awake"] != 1 || actionCounts["keep-awake"] != 1 {
		t.Fatalf("inline switch expected true & 1 call, got on=%v clicks=%d actions=%d", keepAwake, clickCounts["keep-awake"], actionCounts["keep-awake"])
	}

	// Narrow so Terminal, Side chat, and Keep computer awake fold into More.
	tt.SetSize(120, 340)
	mustClick(t, tt, "More actions")
	if !state.MoreOpen {
		t.Fatal("expected More open")
	}

	// Switch inside More flips bool once and stays open (KeepOpen).
	if !mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Keep computer awake").Checked {
		t.Fatal("overflow switch did not reflect host true state")
	}
	mustClick(t, tt, "Keep computer awake")
	if keepAwake || !state.MoreOpen || clickCounts["keep-awake"] != 2 || actionCounts["keep-awake"] != 2 {
		t.Fatalf("overflow switch flip mismatch: keepAwake=%v open=%v clicks=%d actions=%d", keepAwake, state.MoreOpen, clickCounts["keep-awake"], actionCounts["keep-awake"])
	}

	// Mutate item list & locale while More is open, then click Side chat: must dispatch to side-chat, not shifted index!
	includeExtra = true
	tt.SetLocale("zh-Hans")
	if !state.MoreOpen {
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

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(12).Children(func() {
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
									Items: []menu.MenuEntry{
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
			toolbar.Toolbar(c, &state, groups, toolbar.Options{
				Label:        "Pipeline toolbar",
				ReduceMotion: true,
				OnAction:     func(id string) { dispatched = append(dispatched, id) },
			})
		})
	}, 620, 340)
	tt.SetLocale("en")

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
	tt.SetSize(290, 340)
	mustAccess(t, tt, ui.RoleButton, "Run pipeline")
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Target"); ok {
		t.Fatal("expected unpinned Target to overflow ahead of pinned Run pipeline")
	}
	if !tt.Focused("More actions") {
		t.Fatal("expected focus to recover to More actions when focused item overflowed")
	}

	// Open More with Enter, navigate into cascading Target submenu, and invoke Staging.
	tt.Key(0, ui.KeyEnter)
	if !state.MoreOpen {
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
	if state.MoreOpen {
		t.Fatal("activating cascading submenu item did not close More")
	}
}

func TestToolbarPinnedCompactFallbackAndChromeBudget(t *testing.T) {
	width := float32(300)
	var state toolbar.State
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "run", Label: "Run pipeline", Icon: icons.Play(), ShowLabel: true, Pinned: true, OnClick: func() { calls++ }},
			{ID: "other", Label: "Secondary command", ShowLabel: true},
		}}}, toolbar.Options{Label: "Actions", Width: width, Chrome: true, ReduceMotion: true})
	}, 640, 320)
	tt.SetLocale("en")
	full := mustAccess(t, tt, ui.RoleButton, "Run pipeline").Bounds.W
	width = 140
	tt.Frame()
	compact := mustAccess(t, tt, ui.RoleButton, "Run pipeline")
	if compact.Bounds.W >= full {
		t.Fatal("pinned action did not compact")
	}
	bar := mustAccess(t, tt, ui.RoleToolbar, "Actions")
	more := mustAccess(t, tt, ui.RoleMenuButton, "More actions")
	if bar.Bounds.W >= width || more.Bounds.X+more.Bounds.W > bar.Bounds.X+bar.Bounds.W {
		t.Fatal("Chrome did not wrap its contents within budget")
	}
	mustClick(t, tt, "Run pipeline")
	if calls != 1 {
		t.Fatalf("compact action invoked %d times", calls)
	}
	width = 60
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Run pipeline"); ok {
		t.Fatal("pinned icon should overflow when even compact width cannot fit")
	}
	mustClick(t, tt, "More actions")
	mustAccess(t, tt, ui.RoleMenuItem, "Run pipeline")
	tt.Key(0, ui.KeyEscape)
	width = 300
	tt.Frame()
	if got := mustAccess(t, tt, ui.RoleButton, "Run pipeline").Bounds.W; got != full {
		t.Fatalf("widening did not restore label width: %v != %v", got, full)
	}
}

func TestToolbarChildMenuContentWidthAndOverride(t *testing.T) {
	for _, overflow := range []bool{false, true} {
		for _, requested := range []float32{0, 232} {
			t.Run(fmt.Sprintf("overflow=%v/width=%v", overflow, requested), func(t *testing.T) {
				checked := true
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					w := float32(500)
					if overflow {
						w = 60
					}
					toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "targets", Items: []toolbar.Item{{ID: "target", Label: "Target", Icon: icons.Folder(), ShowLabel: true, Children: []menu.MenuGroup{{ID: "env", Label: "Environment", Items: []menu.MenuEntry{{ID: "stage", Label: "Staging", Checked: &checked}}}}}}}}, toolbar.Options{Width: w, MenuWidth: requested, ReduceMotion: true, OnAction: func(string) {}})
				}, 720, 400)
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
			active := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "events", Items: []toolbar.Item{{
					ID: "thought", Label: "Thinking", Checked: &active, Variant: toolbar.VariantFilter,
					Badge: &badge.BadgeOptions{Count: 117, Max: badge.BadgeNoMax},
				}}}}, toolbar.Options{Label: "Categories"})
			}, 360, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Move(340, 95)
			const name = "Thinking 117"
			box := mustAccess(t, tt, ui.RoleToggleButton, name).Bounds
			// Sample the empty top inset and the center of the underline, away from glyphs.
			x := int(box.X + box.W/2)
			top, line := int(box.Y+2), int(box.Y+box.H-4)
			topWas, lineWas := tt.Image().RGBAAt(x, top), tt.Image().RGBAAt(x, line)
			active = true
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
	checked := true
	width := float32(300)
	// Children take precedence over switch behavior in both placements.
	switchFlag := false
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{
			{ID: "target", Label: "Execution target", Checked: &checked, Switch: switchFlag,
				Children: []menu.MenuGroup{{ID: "env", Items: []menu.MenuEntry{{ID: "prod", Label: "Production"}}}}},
		}}}, toolbar.Options{Width: width, MoreLabel: "More", ReduceMotion: true})
	}, 400, 240)
	width = mustAccess(t, tt, ui.RoleMenuButton, "Execution target").Bounds.W
	switchFlag = true
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenuButton, "Execution target")
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); ok {
		t.Fatal("submenu overflowed because its unused switch track was measured")
	}
}
