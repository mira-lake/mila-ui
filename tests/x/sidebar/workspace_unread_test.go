package sidebar_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func absDiff8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func hasNearColor(img *image.RGBA, rect ui.Rect, target style.Color, tol int) bool {
	if img == nil || rect.W <= 0 || rect.H <= 0 {
		return false
	}
	b := img.Bounds()
	x0 := max(b.Min.X, int(rect.X))
	y0 := max(b.Min.Y, int(rect.Y))
	x1 := min(b.Max.X, int(rect.X+rect.W))
	y1 := min(b.Max.Y, int(rect.Y+rect.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if absDiff8(c.R, target.R) <= tol && absDiff8(c.G, target.G) <= tol && absDiff8(c.B, target.B) <= tol &&
				int(c.G)-int(c.R) >= 24 && int(c.G)-int(c.B) >= 12 {
				return true
			}
		}
	}
	return false
}

func cropBytes(img *image.RGBA, rect ui.Rect) []byte {
	b := img.Bounds()
	x0 := max(b.Min.X, int(rect.X))
	y0 := max(b.Min.Y, int(rect.Y))
	x1 := min(b.Max.X, int(rect.X+rect.W))
	y1 := min(b.Max.Y, int(rect.Y+rect.H))
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}

func leadingIconRect(rowBounds ui.Rect, width float32) ui.Rect {
	return ui.Rect{X: rowBounds.X, Y: rowBounds.Y, W: min(width, rowBounds.W), H: rowBounds.H}
}

func TestWorkspaceTreeCollapsedUnreadNearestAncestorAndInteraction(t *testing.T) {
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p-git", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-1", Title: "Main unread", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle, Unread: true}},
					},
				},
				{
					ID: "wt-feat", Branch: "feat/nav", Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-2", Title: "Feat unread", ProviderIcon: icons.Terminal(), Runtime: session.RuntimeAgent, ActiveWorkers: 2, Status: sidebar.SessionStatus{Tone: session.Running, Unread: true, QueuePaused: true}},
						{ID: "s-3", Title: "Feat read", ProviderIcon: icons.Bot(), Runtime: session.RuntimeCLI, Status: sidebar.SessionStatus{Tone: session.Hibernated}},
					},
				},
			},
		},
		{
			ID: "p-custom", Label: "custom-repo", Icon: icons.Cpu(), Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wt-main-2", Branch: "main", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-dup-1", Title: "Urgent no unread", ProviderIcon: icons.Bot(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Error}},
						{ID: "s-dup-2", Title: "Waiting no unread", ProviderIcon: icons.Bot(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Waiting}},
					},
				},
			},
		},
		{
			ID: "p-direct", Label: "Notes", Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{ID: "s-direct", Title: "Legacy unread", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Unread}},
			},
		},
	}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := theme.TokensFor(app.Theme)
	wantGreen := session.UnreadInk(&tok, session.DotStandard)

	selectedID := "s-2"
	selectCalls := 0
	var data hostChanges
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return projects
		}, sidebar.WorkspaceTreeOptions{
			Label:           prop.Str("Workspace"),
			SelectedID:      func() string { data.track(); return selectedID },
			ShowWorktrees:   true,
			OnSelectSession: func(_, _, id string) { selectCalls++; selectedID = id; data.refresh() },
		}).Style(style.Width(340)).Style(style.Height(520))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 540), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")

	// 1. Both layers expanded: neither project nor worktree carries unread ink or label.
	projRow, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui")
	if !ok {
		t.Fatal("expanded project should keep plain label without unread suffix")
	}
	featRow, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav · 1 active shell")
	if !ok {
		t.Fatal("expanded worktree should keep plain label without unread suffix")
	}
	img := tt.Image()
	if hasNearColor(img, leadingIconRect(projRow.Bounds, 34), wantGreen, 32) {
		t.Fatal("expanded project icon must not light up with unread ink")
	}
	if hasNearColor(img, leadingIconRect(featRow.Bounds, 46), wantGreen, 32) {
		t.Fatal("expanded worktree branch icon must not light up with unread ink")
	}

	// 2. Collapse feat/nav via click: does NOT acknowledge read; branch icon lights up,
	// project icon stays unlit, accessible label reports unread, and row height stays 30 DIP.
	tt.ClickAt(testkit.AccessCenter(featRow))
	tt.Frame()
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Frame()
	if selectCalls != 0 || !projects[0].Worktrees[1].Sessions[0].Status.Unread {
		t.Fatal("collapsing a worktree must never acknowledge unread")
	}
	featCollapsed, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/nav · 1 active shell · 2 active subagents · 1 running session · Unread replies")
	if !ok {
		t.Fatal("collapsed feat/nav missing unread accessible label")
	}
	if featCollapsed.Bounds.H != featRow.Bounds.H {
		t.Fatalf("collapsed unread worktree height changed: %.1f -> %.1f", featRow.Bounds.H, featCollapsed.Bounds.H)
	}
	img = tt.Image()
	if !hasNearColor(img, leadingIconRect(featCollapsed.Bounds, 46), wantGreen, 32) {
		t.Fatal("collapsed worktree branch icon did not light up with unread green while containing selected session")
	}
	if hasNearColor(img, leadingIconRect(projRow.Bounds, 34), wantGreen, 32) {
		t.Fatal("open project icon must not duplicate collapsed worktree unread")
	}

	// Hovering and directly selecting the collapsed worktree must NOT swallow unread green.
	tt.MoveTo(testkit.AccessCenter(featCollapsed))
	tt.Frame()
	if !hasNearColor(tt.Image(), leadingIconRect(featCollapsed.Bounds, 46), wantGreen, 32) {
		t.Fatal("hovering collapsed worktree swallowed unread green")
	}
	selectedID = "wt-feat"
	data.publish()
	tt.Frame()
	if !hasNearColor(tt.Image(), leadingIconRect(featCollapsed.Bounds, 46), wantGreen, 32) {
		t.Fatal("selecting collapsed worktree swallowed unread green")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})

	// 3. Collapse mila-ui project: folder icon lights up, accessible label reports running,
	// hover does not swallow it, and sibling project with identical branch name "main" stays unlit.
	tt.ClickAt(testkit.AccessCenter(projRow))
	tt.Frame()
	tt.MoveTo(ui.Point{X: 0, Y: 0})
	tt.Frame()
	projCollapsed, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · Running")
	if !ok {
		t.Fatal("collapsed project missing running accessible label")
	}
	if projCollapsed.Bounds.H != projRow.Bounds.H {
		t.Fatalf("collapsed unread project height changed: %.1f -> %.1f", projRow.Bounds.H, projCollapsed.Bounds.H)
	}
	if !hasNearColor(tt.Image(), leadingIconRect(projCollapsed.Bounds, 34), wantGreen, 32) {
		t.Fatal("collapsed project folder icon did not light up with unread green")
	}
	tt.MoveTo(testkit.AccessCenter(projCollapsed))
	tt.Frame()
	if !hasNearColor(tt.Image(), leadingIconRect(projCollapsed.Bounds, 34), wantGreen, 32) {
		t.Fatal("hovering collapsed project swallowed unread green")
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})

	// zh-Hans locale reuses the localized running phrase.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · 运行中"); !ok {
		t.Fatal("collapsed project missing zh-Hans running label")
	}
	tt.SetLocale("en")
	tt.Frame()

	// 4. Error/Waiting without unread does NOT light up custom-repo; custom project.Icon lights up
	// when a new unread reply arrives while collapsed; non-Git direct project lights up with legacy ToneUnread.
	projects[1].Expanded = false
	projects[2].Expanded = false
	data.publish()
	tt.Frame()
	customCollapsed, ok := tt.AccessByRole(ui.RoleTreeItem, "custom-repo · Needs attention")
	if !ok {
		t.Fatal("project with only error/waiting sessions should not show unread label")
	}
	if hasNearColor(tt.Image(), leadingIconRect(customCollapsed.Bounds, 34), wantGreen, 32) {
		t.Fatal("project with only error/waiting sessions must not light up green")
	}
	directCollapsed, ok := tt.AccessByRole(ui.RoleTreeItem, "Notes · Unread replies")
	if !ok || !hasNearColor(tt.Image(), leadingIconRect(directCollapsed.Bounds, 34), wantGreen, 32) {
		t.Fatal("collapsed non-Git project with legacy ToneUnread did not light up")
	}

	// Dynamic arrival while collapsed lights up custom project.Icon.
	projects[1].Worktrees[0].Sessions[0].Status.Unread = true
	data.publish()
	tt.Frame()
	customUnread, ok := tt.AccessByRole(ui.RoleTreeItem, "custom-repo · Needs attention")
	if !ok || !hasNearColor(tt.Image(), leadingIconRect(customUnread.Bounds, 34), wantGreen, 32) {
		t.Fatal("custom project.Icon did not light up on dynamic unread arrival while collapsed")
	}

	// 5. Partial read keeps collapsed mila-ui lit; marking second session Exiting clears it.
	projects[0].Worktrees[0].Sessions[0].Status.Unread = false
	data.publish()
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · Running"); !ok || !hasNearColor(tt.Image(), leadingIconRect(row.Bounds, 34), wantGreen, 32) {
		t.Fatal("partial read cleared collapsed project unread while another session remained unread")
	}
	projects[0].Worktrees[1].Sessions[0].Exiting = true
	data.publish()
	tt.Frame()
	projRead, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui")
	if !ok || hasNearColor(tt.Image(), leadingIconRect(projRead.Bounds, 34), wantGreen, 32) {
		t.Fatal("exiting unread session kept collapsed project lit")
	}
}

func TestWorkspaceTreeCollapsedUnreadMonochromeSaturationAndFlatMode(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			projects := []sidebar.WorkspaceProject{
				{
					ID: "p1", Label: "mila-ui", Expanded: false,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID: "w1", Branch: "feat/mono", Expanded: false,
							Sessions: []sidebar.WorkspaceSession{
								{ID: "s1", Title: "Unread", ProviderIcon: icons.Bot(), Status: sidebar.SessionStatus{Tone: session.Idle, Unread: true}},
							},
						},
					},
				},
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			sat := session.DotStandard
			sem := session.DotFull
			showWT := true
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				ui.DynamicOn(func() [3]uint8 {
					data.track()
					sw := uint8(0)
					if showWT {
						sw = 1
					}
					return [3]uint8{uint8(sem), uint8(sat), sw}
				}, func(k [3]uint8) {
					sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
						data.track()
						return projects
					}, sidebar.WorkspaceTreeOptions{
						Label:               prop.Str("Workspace"),
						ShowWorktrees:       k[2] != 0,
						StatusDotSemantics:  session.DotSemantics(k[0]),
						StatusDotSaturation: session.DotSaturation(k[1]),
					}).Style(style.Width(320)).Style(style.Height(200)).Style(style.Background(app.Theme.Background))
				})
			}, testkit.WithoutTheme(), testkit.WithSize(340, 220), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")

			projRow, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · Unread replies")
			if !ok {
				t.Fatal("missing collapsed unread project")
			}
			stdPix := cropBytes(tt.Image(), projRow.Bounds)

			sat = session.DotSoft
			data.publish()
			tt.Frame()
			softPix := cropBytes(tt.Image(), projRow.Bounds)
			if bytes.Equal(stdPix, softPix) {
				t.Fatal("DotSoft collapsed project rendered identically to DotStandard")
			}

			// Monochrome mode: collapsed project stays visually distinct from read both at rest and on hover
			// under both DotFull and DotMinimal.
			for _, sMode := range []session.DotSemantics{session.DotFull, session.DotMinimal} {
				sem = sMode
				sat = session.DotMonochrome
				projects[0].Worktrees[0].Sessions[0].Status.Unread = true
				data.publish()
				tt.Frame()
				unreadRow, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · Unread replies")
				if !ok {
					t.Fatalf("sem=%d: missing monochrome unread project", sMode)
				}
				unreadRest := cropBytes(tt.Image(), unreadRow.Bounds)
				tt.MoveTo(testkit.AccessCenter(unreadRow))
				tt.Frame()
				unreadHover := cropBytes(tt.Image(), unreadRow.Bounds)
				tt.MoveTo(ui.Point{X: 0, Y: 0})

				projects[0].Worktrees[0].Sessions[0].Status.Unread = false
				data.publish()
				tt.Frame()
				readRow, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui")
				if !ok {
					t.Fatalf("sem=%d: missing monochrome read project", sMode)
				}
				readRest := cropBytes(tt.Image(), readRow.Bounds)
				tt.MoveTo(testkit.AccessCenter(readRow))
				tt.Frame()
				readHover := cropBytes(tt.Image(), readRow.Bounds)
				tt.MoveTo(ui.Point{X: 0, Y: 0})

				if bytes.Equal(unreadRest, readRest) {
					t.Fatalf("sem=%d: monochrome collapsed project unread not distinguishable at rest", sMode)
				}
				if bytes.Equal(unreadHover, readHover) {
					t.Fatalf("sem=%d: monochrome collapsed project unread swallowed on hover", sMode)
				}
				if unreadRow.Bounds.H != readRow.Bounds.H {
					t.Fatalf("sem=%d: monochrome project row height changed: %.1f -> %.1f", sMode, readRow.Bounds.H, unreadRow.Bounds.H)
				}
			}

			// Monochrome collapsed worktree also stays distinct from read both at rest and on hover.
			projects[0].Expanded = true
			projects[0].Worktrees[0].Expanded = false
			projects[0].Worktrees[0].Sessions[0].Status.Unread = true
			data.publish()
			tt.Frame()
			wtUnread, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/mono · Unread replies")
			if !ok {
				t.Fatal("missing monochrome unread worktree")
			}
			wtUnreadRest := cropBytes(tt.Image(), wtUnread.Bounds)
			tt.MoveTo(testkit.AccessCenter(wtUnread))
			tt.Frame()
			wtUnreadHover := cropBytes(tt.Image(), wtUnread.Bounds)
			tt.MoveTo(ui.Point{X: 0, Y: 0})

			projects[0].Worktrees[0].Sessions[0].Status.Unread = false
			data.publish()
			tt.Frame()
			wtRead, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/mono")
			if !ok {
				t.Fatal("missing monochrome read worktree")
			}
			wtReadRest := cropBytes(tt.Image(), wtRead.Bounds)
			tt.MoveTo(testkit.AccessCenter(wtRead))
			tt.Frame()
			wtReadHover := cropBytes(tt.Image(), wtRead.Bounds)
			tt.MoveTo(ui.Point{X: 0, Y: 0})

			if bytes.Equal(wtUnreadRest, wtReadRest) || bytes.Equal(wtUnreadHover, wtReadHover) {
				t.Fatal("monochrome collapsed worktree unread not distinguishable at rest or hover")
			}

			// Flattened mode: open project must NOT show unread even while wt.Expanded==false; collapsed project MUST.
			projects[0].Worktrees[0].Sessions[0].Status.Unread = true
			showWT = false
			data.publish()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui"); !ok {
				t.Fatal("open flattened project must not report unread")
			}
			projects[0].Expanded = false
			data.publish()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · Unread replies"); !ok {
				t.Fatal("collapsed flattened project did not report unread")
			}
		})
	}
}

func TestWorkspaceTreeCollapsedUnreadFilteringVirtualScrollAndSpotlights(t *testing.T) {
	// 1. Filtering respects visible sessions only.
	projects := []sidebar.WorkspaceProject{
		{
			ID: "p1", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "w1", Branch: "feat/filter", Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s-unread", Title: "Agent unread", ProviderIcon: icons.Sparkles(), Runtime: session.RuntimeAgent, Status: sidebar.SessionStatus{Tone: session.Idle, Unread: true}},
						{ID: "s-cli", Title: "CLI read", ProviderIcon: icons.Bot(), Runtime: session.RuntimeCLI, Status: sidebar.SessionStatus{Tone: session.Idle}},
					},
				},
			},
		},
	}
	var filter sidebar.WorkspaceFilterState
	var prefs sidebar.WorkspacePrefs
	ttFilter := testkit.New(t, func() {
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			filter.Track()
			out, _ := filter.FilterProjects(projects, prefs)
			return out
		}, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Filtered"),
			ShowWorktrees: true,
		}).Style(style.Width(320)).Style(style.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(340, 260), testkit.WithReduceMotion(true)).Tester
	ttFilter.SetLocale("en")

	if _, ok := ttFilter.AccessByRole(ui.RoleTreeItem, "feat/filter · Unread replies"); !ok {
		t.Fatal("unfiltered collapsed worktree missing unread label")
	}
	// Filter out Agent sessions -> only read CLI survives; collapse it via override -> no unread!
	prefs.SetRuntimeIncluded(sidebar.WorkspaceRuntimeAgent, false)
	filter.Invalidate()
	ttFilter.Frame()
	wtFiltered, ok := ttFilter.AccessByRole(ui.RoleTreeItem, "feat/filter")
	if !ok {
		t.Fatal("filtered worktree missing")
	}
	ttFilter.ClickAt(testkit.AccessCenter(wtFiltered))
	ttFilter.Frame()
	if _, ok := ttFilter.AccessByRole(ui.RoleTreeItem, "feat/filter"); !ok {
		t.Fatal("collapsed filtered worktree should not report unread when unread session is filtered out")
	}

	// Filter to unread only -> manually collapse matched worktree -> reports unread!
	prefs.ClearFilters()
	prefs.UnreadFilter = sidebar.WorkspaceUnreadOnly
	filter.Invalidate()
	ttFilter.Frame()
	wtOnlyUnread, ok := ttFilter.AccessByRole(ui.RoleTreeItem, "feat/filter")
	if !ok {
		t.Fatal("unread-filtered expanded worktree missing")
	}
	ttFilter.ClickAt(testkit.AccessCenter(wtOnlyUnread))
	ttFilter.Frame()
	if _, ok := ttFilter.AccessByRole(ui.RoleTreeItem, "feat/filter · Unread replies"); !ok {
		t.Fatal("manually collapsed worktree under active unread filter missing unread label")
	}

	// 2. Virtualized (> 48 rows) offscreen unread + Alt / Alt+Shift spotlights never fabricate collapsed unread.
	sessions := make([]sidebar.WorkspaceSession, 60)
	for i := range sessions {
		sessions[i] = sidebar.WorkspaceSession{
			ID: fmt.Sprintf("s-%02d", i), Title: fmt.Sprintf("Session %02d", i),
			ProviderIcon: icons.Bot(), Runtime: session.RuntimeAgent,
			Status: sidebar.SessionStatus{Tone: session.Idle},
		}
	}
	sessions[59].Status.Unread = true // Far offscreen at bottom of virtualized viewport.
	big := []sidebar.WorkspaceProject{
		{
			ID: "p-big", Label: "big-repo", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{ID: "w-big", Branch: "main", Primary: true, Expanded: true, Sessions: sessions},
			},
		},
	}
	// Keep the tree virtualized even when the entire first project is closed.
	for i := range 64 {
		id := fmt.Sprintf("peer-%02d", i)
		big = append(big, sidebar.WorkspaceProject{ID: id, Label: id})
	}
	scroll := ui.NewScrollState()
	jumpForce := false
	peekForce := false
	var data hostChanges
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := theme.TokensFor(app.Theme)
	wantGreen := session.UnreadInk(&tok, session.DotStandard)
	ttVirt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		sidebar.WorkspaceTree(nil, func() []sidebar.WorkspaceProject {
			data.track()
			return big
		}, sidebar.WorkspaceTreeOptions{
			Label:         prop.Str("Virtualized"),
			Scroll:        scroll,
			ShowWorktrees: true,
			Jump: sidebar.WorkspaceJumpOptions{
				Enabled:     prop.True,
				ForceActive: func() bool { data.track(); return jumpForce },
			},
			WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
				Enabled:     prop.True,
				ForceActive: func() bool { data.track(); return peekForce },
			},
		}).Style(style.Width(320)).Style(style.Height(240))
	}, testkit.WithoutTheme(), testkit.WithSize(340, 260), testkit.WithReduceMotion(true)).Tester
	ttVirt.SetLocale("en")

	// Session 59 is scrolled far offscreen, yet expanded project & worktree must NOT show unread.
	if ttVirt.HasText("Session 59") {
		t.Fatal("expected Session 59 to be virtualized offscreen")
	}
	bigProj, okP := ttVirt.AccessByRole(ui.RoleTreeItem, "big-repo")
	bigWT, okW := ttVirt.AccessByRole(ui.RoleTreeItem, "main")
	if !okP || !okW {
		t.Fatalf("offscreen unread leaked into expanded rows: proj=%v wt=%v", okP, okW)
	}
	if hasNearColor(ttVirt.Image(), leadingIconRect(bigProj.Bounds, 34), wantGreen, 32) ||
		hasNearColor(ttVirt.Image(), leadingIconRect(bigWT.Bounds, 46), wantGreen, 32) {
		t.Fatal("scrolling unread session offscreen must not light up expanded project or worktree")
	}

	// Alt jump and Alt+Shift worktree peek on expanded worktree must NOT light up unread.
	jumpForce = true
	data.publish()
	ttVirt.Frame()
	if hasNearColor(ttVirt.Image(), leadingIconRect(bigWT.Bounds, 46), wantGreen, 32) {
		t.Fatal("Alt jump spotlight fabricated unread on expanded worktree")
	}
	jumpForce = false
	peekForce = true
	data.publish()
	ttVirt.Frame()
	if _, ok := ttVirt.AccessByRole(ui.RoleTreeItem, "main"); !ok {
		t.Fatal("Alt+Shift worktree peek fabricated unread label on expanded worktree")
	}
	if hasNearColor(ttVirt.Image(), leadingIconRect(bigWT.Bounds, 46), wantGreen, 32) {
		t.Fatal("Alt+Shift worktree peek fabricated unread green on expanded worktree")
	}
	peekForce = false

	// The collapsed worktree carries the unread state of session 59.
	big[0].Worktrees[0].Expanded = false
	data.publish()
	ttVirt.Frame()
	collWT, ok := ttVirt.AccessByRole(ui.RoleTreeItem, "main · Unread replies")
	if !ok || !hasNearColor(ttVirt.Image(), leadingIconRect(collWT.Bounds, 46), wantGreen, 32) {
		t.Fatal("collapsing virtualized worktree missed offscreen unread session")
	}
	scroll.ScrollTo(0, 1600)
	ttVirt.Frame()
	if ttVirt.HasText("main") || !ttVirt.HasText("peer-40") {
		t.Fatal("scroll did not replace the first worktree with sibling projects")
	}
	scroll.ScrollTo(0, 0)
	ttVirt.Frame()
	ttVirt.Frame() // Lay out the rows mounted by the viewport update.
	collWT, ok = ttVirt.AccessByRole(ui.RoleTreeItem, "main · Unread replies")
	if !ok || !hasNearColor(ttVirt.Image(), leadingIconRect(collWT.Bounds, 46), wantGreen, 32) {
		t.Fatalf("remounted worktree: label=%v bounds=%v y=%v rows=%v", ok, collWT.Bounds, scroll.Y(), ttVirt.Texts())
	}
	// Collapsing the project transfers unread to project row.
	big[0].Expanded = false
	data.publish()
	ttVirt.Frame()
	collProj, ok := ttVirt.AccessByRole(ui.RoleTreeItem, "big-repo · Unread replies")
	if !ok || !hasNearColor(ttVirt.Image(), leadingIconRect(collProj.Bounds, 34), wantGreen, 32) {
		t.Fatal("collapsing virtualized project missed offscreen unread session")
	}
	scroll.ScrollTo(0, 1600)
	ttVirt.Frame()
	if ttVirt.HasText("big-repo") {
		t.Fatal("collapsed project stayed mounted offscreen")
	}
	replacement := append([]sidebar.WorkspaceSession(nil), sessions...)
	replacement[59].Status.Unread = false
	big[0].Worktrees[0].Sessions = replacement
	data.publish()
	ttVirt.Frame()
	scroll.ScrollTo(0, 0)
	ttVirt.Frame()
	ttVirt.Frame()
	collProj, ok = ttVirt.AccessByRole(ui.RoleTreeItem, "big-repo")
	if !ok || hasNearColor(ttVirt.Image(), leadingIconRect(collProj.Bounds, 34), wantGreen, 32) {
		t.Fatal("remounted project kept the previous data source's unread label or icon")
	}
}
