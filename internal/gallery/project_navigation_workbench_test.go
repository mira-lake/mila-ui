package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestProjectNavigationWorkbenchNarrowPreview(t *testing.T) {
	const width, inset = 280, 60
	s := New()
	t.Cleanup(s.Close)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.PaddingX(inset)).Children(func() {
			s.projectNavigationWorkbenchSections().Stages[0].Preview(width)
		})
	}, width+2*inset, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "docs-site")
	if !ok {
		t.Fatal("missing project row")
	}
	if b := row.Bounds; b.X < inset || b.X+b.W > inset+width || b.W <= 0 {
		t.Fatalf("project row outside narrow preview: %+v", b)
	}
}

func TestProjectNavigationWorkbenchRegistrationAndActions(t *testing.T) {
	entry, ok := LookupCatalogCode("WorkspaceTree-01")
	if !ok || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("WorkspaceTree-01 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-01")
	tt := newGalleryTester(t, s.View, 1280, 1900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Collapsed fix/scroll-clip worktree exposes its host node and right-anchored running count badge,
	// empty chore/sandbox stays visible, and Agent/CLI tags stay hidden at rest (hover-only default).
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · east2 · 1 个运行中会话"); !ok {
		t.Fatal("collapsed fix/scroll-clip worktree missing node or running count badge")
	}
	if !tt.HasText("chore/sandbox") {
		t.Fatal("empty 0-session worktree chore/sandbox missing")
	}
	// A command belongs to the clicked session, even when a sibling is selected.
	title := navWorkbenchCopy("zh-Hans", "SessAudit")
	row, found := tt.Find(title)
	if !found {
		t.Fatal("missing audit session")
	}
	tt.RightClickAt(row.Center())
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Gemini · mila-ui") || !tt.HasText("/tag") || !tt.HasText("/info") {
		t.Fatal("missing session command groups or provider header")
	}
	mustClick(t, tt, menuCopy("zh-Hans", "Export"))
	if d := &s.NavWorkbench.Form; d.SelectedID != "wb-sess-routing" || d.LastEvent.Peek() != "导出会话 · "+title {
		t.Fatalf("export changed selection or missed the target: %q, %q", d.SelectedID, d.LastEvent.Peek())
	}
	// Debug lab controls sit above quick display toggles under the Debug & Controls heading.
	debugHeading, okDbg := tt.Find(navWorkbenchCopy("zh-Hans", "DebugControlsTitle"))
	labBtn, okLab := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActNewWorktreeSession"))
	nodeSw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowWorktreeNodesToggle"))
	if !okDbg || !okLab || !ok {
		t.Fatalf("missing workbench control layout elements: debugHeading=%v labBtn=%v nodeSw=%v", okDbg, okLab, ok)
	}
	if !(debugHeading.Y < labBtn.Bounds.Y && labBtn.Bounds.Y < nodeSw.Bounds.Y) {
		t.Fatalf("workbench control order wrong: headingY=%.1f labBtnY=%.1f nodeSwY=%.1f", debugHeading.Y, labBtn.Bounds.Y, nodeSw.Bounds.Y)
	}
	// Toggling ShowWorktreeNodes off hides worktree node badges and updates generated source.
	tt.ClickAt(ui.Point{X: nodeSw.Bounds.X + nodeSw.Bounds.W/2, Y: nodeSw.Bounds.Y + nodeSw.Bounds.H/2})
	tt.Frame()
	if s.NavWorkbench.Form.Prefs.ShowWorktreeNodes() {
		t.Fatal("ShowWorktreeNodesToggle did not toggle off")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · 1 个运行中会话"); !ok {
		t.Fatal("hiding worktree nodes did not drop node name from accessible label")
	}
	// Restore ShowWorktreeNodes=true for subsequent assertions.
	tt.ClickAt(ui.Point{X: nodeSw.Bounds.X + nodeSw.Bounds.W/2, Y: nodeSw.Bounds.Y + nodeSw.Bounds.H/2})
	tt.Frame()
	if _, okA := tt.Find("运行类型：Agent"); okA {
		t.Fatal("Agent runtime tag unexpectedly shown at rest under default RuntimeTagHover mode")
	}
	if _, okC := tt.Find("运行类型：CLI"); okC {
		t.Fatal("CLI runtime tag unexpectedly shown at rest under default RuntimeTagHover mode")
	}

	// Single-clicking an expanded worktree containing the selected session collapses it;
	// after moving the pointer away, its summary count badges must stay visibly rendered.
	if wtBox, ok := tt.Find("feat/session-nav"); ok {
		tt.ClickAt(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
		tt.Frame()
		tt.MoveTo(ui.Point{X: 0, Y: 0})
		tt.Frame()
		if s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded {
			t.Fatal("clicking feat/session-nav did not collapse the worktree")
		}
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · desk · 1 个活跃终端 · 3 个活跃子助手 · 1 个运行中会话 · 有未读回复"); !ok {
			t.Fatal("collapsed feat/session-nav missing rollup summary accessible label")
		}
		shellBadge, okS := tt.Find("1 个活跃终端")
		workerBadge, okW := tt.Find("3 个活跃子助手")
		if !okS || !okW || shellBadge.W <= 0 || workerBadge.W <= 0 {
			t.Fatalf("collapsed feat/session-nav missing rollup badges after pointer leaves: shell=%v worker=%v", okS, okW)
		}
		img := tt.Image()
		bg := img.At(int(workerBadge.X)-2, int(workerBadge.Y+workerBadge.H/2))
		diff := 0
		for py := int(workerBadge.Y); py < int(workerBadge.Y+workerBadge.H); py++ {
			for px := int(workerBadge.X); px < int(workerBadge.X+workerBadge.W); px++ {
				if img.At(px, py) != bg {
					diff++
				}
			}
		}
		if diff == 0 {
			t.Fatal("collapsed feat/session-nav rollup badges faded invisible after pointer left")
		}
		// Re-expand via a distinct single click (past the double-click window) for subsequent assertions.
		tt.Advance(700 * time.Millisecond)
		tt.ClickAt(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
		tt.Frame()
		tt.MoveTo(ui.Point{X: 0, Y: 0})
		tt.Frame()
		if !s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded {
			t.Fatal("re-clicking feat/session-nav did not expand the worktree")
		}
	}

	// Hovering a worktree reveals [Open workspace] to the left of rightmost [+ New session],
	// and clicking [Open workspace] opens the worktree without collapsing it.
	wtBox, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing feat/session-nav row")
	}
	tt.MoveTo(ui.Point{X: wtBox.X + wtBox.W/2, Y: wtBox.Y + wtBox.H/2})
	target := " · " + s.NavWorkbench.Form.Projects[0].Label + " · feat/session-nav"
	openWTBox, okO := tt.Find(navWorkbenchCopy("zh-Hans", "OpenWorktreeAction") + target)
	newWTBox, okN := tt.Find(projectNavigationText("zh-Hans", "new") + target)
	if !okO || !okN || !(openWTBox.X < newWTBox.X) {
		t.Fatalf("worktree tail order wrong (want open < new): open=%v(%+v) new=%v(%+v)", okO, openWTBox, okN, newWTBox)
	}
	tt.ClickAt(ui.Point{X: openWTBox.X + openWTBox.W/2, Y: openWTBox.Y + openWTBox.H/2})
	tt.Frame()
	if s.NavWorkbench.Form.SelectedID != "wb-wt-mila-nav" || !s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded {
		t.Fatalf("worktree tail open action failed or collapsed row: sel=%q exp=%v",
			s.NavWorkbench.Form.SelectedID, s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded)
	}
	tt.MoveTo(ui.Point{X: 0, Y: 0})

	// Toggle "Always show runtime tags" on -> Agent/CLI appear continuously;
	// toggle "Show runtime tags" off -> suppressed completely.
	alwaysSw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "AlwaysShowRuntimeToggle"))
	if !ok {
		t.Fatal("missing AlwaysShowRuntimeToggle switch")
	}
	tt.ClickAt(ui.Point{X: alwaysSw.Bounds.X + alwaysSw.Bounds.W/2, Y: alwaysSw.Bounds.Y + alwaysSw.Bounds.H/2})
	tt.Frame()
	if _, okA := tt.Find("运行类型：Agent"); !okA {
		t.Fatal("AlwaysShowRuntimeToggle did not pin Agent tag visible")
	}
	if _, okC := tt.Find("运行类型：CLI"); !okC {
		t.Fatal("AlwaysShowRuntimeToggle did not pin CLI tag visible")
	}
	showTagSw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowRuntimeTagToggle"))
	if !ok {
		t.Fatal("missing ShowRuntimeTagToggle switch")
	}
	tt.ClickAt(ui.Point{X: showTagSw.Bounds.X + showTagSw.Bounds.W/2, Y: showTagSw.Bounds.Y + showTagSw.Bounds.H/2})
	tt.Frame()
	if _, okA := tt.Find("运行类型：Agent"); okA {
		t.Fatal("ShowRuntimeTagToggle=false did not hide Agent tag")
	}
	if _, okC := tt.Find("运行类型：CLI"); okC {
		t.Fatal("ShowRuntimeTagToggle=false did not hide CLI tag")
	}
	// Restore ShowRuntimeTag=true, Always=false for subsequent action tests.
	tt.ClickAt(ui.Point{X: showTagSw.Bounds.X + showTagSw.Bounds.W/2, Y: showTagSw.Bounds.Y + showTagSw.Bounds.H/2})
	tt.ClickAt(ui.Point{X: alwaysSw.Bounds.X + alwaysSw.Bounds.W/2, Y: alwaysSw.Bounds.Y + alwaysSw.Bounds.H/2})
	tt.Frame()

	// Atomic worktree + session creation adds a new worktree and selects its running session.
	wtBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActNewWorktreeSession"))
	if !ok {
		t.Fatal("missing ActNewWorktreeSession button")
	}
	beforeWTs := len(s.NavWorkbench.Form.Projects[0].Worktrees)
	tt.ClickAt(ui.Point{X: wtBtn.Bounds.X + wtBtn.Bounds.W/2, Y: wtBtn.Bounds.Y + wtBtn.Bounds.H/2})
	tt.Frame()
	if got := len(s.NavWorkbench.Form.Projects[0].Worktrees); got != beforeWTs+1 {
		t.Fatalf("worktrees after atomic create = %d, want %d", got, beforeWTs+1)
	}
	if !tt.HasText("feat/task-01") {
		t.Fatal("newly created worktree branch missing")
	}

	// Batch +3 creation adds another worktree (+2 sessions) and 1 session in main.
	batchBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActBatchThree"))
	if !ok {
		t.Fatal("missing ActBatchThree button")
	}
	beforeMain := len(s.NavWorkbench.Form.Projects[0].Worktrees[0].Sessions)
	tt.ClickAt(ui.Point{X: batchBtn.Bounds.X + batchBtn.Bounds.W/2, Y: batchBtn.Bounds.Y + batchBtn.Bounds.H/2})
	tt.Frame()
	if len(s.NavWorkbench.Form.Projects[0].Worktrees) != beforeWTs+2 || len(s.NavWorkbench.Form.Projects[0].Worktrees[0].Sessions) != beforeMain+1 {
		t.Fatal("batch +3 did not populate new worktree and main session")
	}

	// Hibernate toggle flips newly selected running session to Hibernated and back.
	hibBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActToggleHibernate"))
	if !ok {
		t.Fatal("missing ActToggleHibernate button")
	}
	tt.ClickAt(ui.Point{X: hibBtn.Bounds.X + hibBtn.Bounds.W/2, Y: hibBtn.Bounds.Y + hibBtn.Bounds.H/2})
	tt.Frame()
	lastWT := s.NavWorkbench.Form.Projects[0].Worktrees[len(s.NavWorkbench.Form.Projects[0].Worktrees)-1]
	if lastWT.Sessions[0].Status.Tone != session.Hibernated {
		t.Fatalf("hibernate toggle tone = %q, want hibernated", lastWT.Sessions[0].Status.Tone)
	}

	// Remove selected standalone worktree removes the batch worktree cleanly.
	remWTBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActRemoveWorktree"))
	if !ok {
		t.Fatal("missing ActRemoveWorktree button")
	}
	tt.ClickAt(ui.Point{X: remWTBtn.Bounds.X + remWTBtn.Bounds.W/2, Y: remWTBtn.Bounds.Y + remWTBtn.Bounds.H/2})
	tt.Frame()
	if len(s.NavWorkbench.Form.Projects[0].Worktrees) != beforeWTs+1 {
		t.Fatal("remove worktree did not remove the selected standalone worktree")
	}

	// Toggle ShowWorktrees off flattens to 2 levels without affecting Module state.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowWorktreesToggle"))
	if !ok {
		t.Fatal("missing ShowWorktrees switch")
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	tt.Frame()
	if s.NavWorkbench.Form.Prefs.ShowWorktrees() || s.NavWorkbench.Module.initialized {
		t.Fatal("ShowWorktrees switch leaked out of WorkspaceTree-01 detail state")
	}
	if _, ok := tt.Find("Worktree：feat/session-nav"); !ok {
		t.Fatal("flattened mode missing standalone worktree icon badge")
	}

	detail := s.projectNavigationWorkbenchSections()
	source := detail.resolveCode()
	if detail.BuildCode != nil || source != compiledExample("WorkspaceTree-01") ||
		!strings.Contains(source, "ShowWorktrees:") || !strings.Contains(source, "StatusDotSemantics:") {
		t.Fatalf("unexpected compiled workbench example (dynamic=%v): %s", detail.BuildCode != nil, source)
	}
	if settingsDetail := s.projectNavigationSettingsSections(); settingsDetail.BuildCode != nil || settingsDetail.resolveCode() != compiledExample("WorkspaceTree-02") {
		t.Fatalf("WorkspaceTree-02 expected static compiled example, dynamic=%v", settingsDetail.BuildCode != nil)
	}
}

func TestProjectNavigationStatusControlsFitOneRow(t *testing.T) {
	var d navWorkbenchDemo
	d.init("en")
	t.Cleanup(d.close)
	tt := newGalleryTester(t, func() {
		renderNavWorkbenchSideControls(&d, nil)
	}, 760, 1600, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	for _, pair := range [][2]string{{"Full", "Minimal"}, {"Standard", "Mono"}} {
		first, ok := tt.AccessByRole(ui.RoleRadio, pair[0])
		last, found := tt.AccessByRole(ui.RoleRadio, pair[1])
		if !ok || !found || first.Bounds.Y != last.Bounds.Y {
			t.Errorf("%s and %s should share a row: %v, %v", pair[0], pair[1], first.Bounds, last.Bounds)
		}
	}
}

func TestProjectNavigationWorkbenchCompactMetricsPreserved(t *testing.T) {
	var d navWorkbenchDemo
	d.init("zh-Hans")
	if got := d.SessionMeta["wb-sess-audit"].Values["activity"]; got != "6m ago" {
		t.Fatalf("wb-sess-audit activity = %q, want compact 6m ago", got)
	}
	if got := d.SessionMeta["wb-sess-guide"].Values["activity"]; got != "1h ago" {
		t.Fatalf("wb-sess-guide activity = %q, want compact 1h ago", got)
	}
	var hoverDemo sessionHoverCardsDemo
	hoverDemo.init()
	sample, _ := hoverDemo.ensureSample("zh-Hans")
	if gitVal := sample.values["git"]; !strings.Contains(gitVal, "4 files") {
		t.Fatalf("zh-Hans hover card git summary = %q, want compact 4 files", gitVal)
	}
	sampleEN, _ := hoverDemo.ensureSample("en")
	if gitVal := sampleEN.values["git"]; !strings.Contains(gitVal, "4 files") {
		t.Fatalf("en hover card git summary = %q, want 4 files", gitVal)
	}
}

func TestProjectNavigationWorkbenchKeepsDeadlinesAndReleasesOverlays(t *testing.T) {
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	shown := ui.NewSignal(true)
	var post func(func())
	tt := newGalleryTester(t, func() {
		post = ui.Current().Post
		ui.Show(shown, func() { renderNavWorkbenchPane(&d, nil, false) })
	}, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	const locale = "zh-Hans"
	move := func(key string) {
		t.Helper()
		r, ok := tt.Find(navWorkbenchCopy(locale, key))
		if !ok {
			t.Fatalf("missing session %s", key)
		}
		tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
	}
	move("SessRouting")
	hoverDue, ok := tt.NextTimer()
	if !ok {
		t.Fatal("no hover dwell")
	}
	tt.Advance(200 * time.Millisecond)
	post(func() { d.Projects[1].Worktrees[0].Sessions[0].Status.Unread = true; d.Filter.Invalidate() })
	tt.Advance(0)
	remaining, ok := tt.NextTimer()
	if !ok || remaining != hoverDue-200*time.Millisecond-2*projectTestFrame {
		t.Fatalf("dwell changed after update: before=%v after=%v", hoverDue, remaining)
	}
	tt.Advance(remaining - projectTestFrame - time.Millisecond)
	if d.HoverScope.Open() {
		t.Fatal("session card opened before the dwell deadline")
	}
	tt.Advance(time.Millisecond)
	if d.HoverScope.ActiveID() != "wb-sess-routing" {
		t.Fatalf("unrelated project update restarted dwell: %q", d.HoverScope.ActiveID())
	}
	post(func() { d.Filter.SearchQuery = "滚动裁剪"; d.Filter.Invalidate() })
	tt.Frame()
	if d.HoverScope.Open() {
		t.Fatal("filtered session retained its overlay")
	}
	post(d.Filter.ClearSearch)
	tt.Frame()
	move("SessAudit")
	if err := tt.Click(projectNavigationText(locale, "archive") + " · " + navWorkbenchCopy(locale, "SessAudit")); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 910, Y: 610})
	tt.Advance(time.Second)
	post(func() { d.Projects[1].Worktrees[0].Sessions[0].Status.Unread = false; d.Filter.Invalidate() })
	tt.Advance(0)
	// Click, MoveTo and the three advances end with a tester frame each.
	tt.Advance(1499*time.Millisecond - 5*projectTestFrame)
	if d.Archived["wb-sess-audit"] {
		t.Fatal("archive committed early")
	}
	tt.Advance(time.Millisecond)
	// Run the commit posted after the deadline layout.
	tt.Frame()
	if !d.Archived["wb-sess-audit"] || d.SelectedID != "wb-sess-routing" {
		t.Fatal("unrelated edit restarted archive or stole selection")
	}
	if d.Archives["wb-sess-audit"].Phase() != undobutton.Succeeded || !tt.HasText(navWorkbenchCopy(locale, "SessAudit")) {
		t.Fatal("archive lost its receipt or removed the session before feedback")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.HasText(navWorkbenchCopy(locale, "SessAudit")) {
		t.Fatal("settled session remained mounted")
	}
	move("SessRouting")
	tt.Advance(400 * time.Millisecond)
	if !d.HoverScope.Open() {
		t.Fatal("hover card did not reopen")
	}
	post(func() { shown.Set(false) })
	tt.Frame()
	tt.Advance(time.Second)
	if d.HoverScope.Open() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("hidden tree kept overlay or timer: %d", tt.Timers())
	}
	post(func() { shown.Set(true) })
	tt.Frame()
	if tt.HasText(navWorkbenchCopy(locale, "SessAudit")) || !tt.HasText(navWorkbenchCopy(locale, "SessRouting")) {
		t.Fatal("returning to workspace lost accepted archive or active session")
	}
}

func TestProjectNavigationWorkbenchResetRetiresPreviousTarget(t *testing.T) {
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	var post func(func())
	tt := newGalleryTester(t, func() {
		post = ui.Current().Post
		renderNavWorkbenchPane(&d, nil, false)
	}, 930, 650, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	const locale = "zh-Hans"
	const id = "wb-sess-routing"
	title := navWorkbenchCopy(locale, "SessRouting")
	if err := tt.Hover(title); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(projectNavigationText(locale, "archive") + " · " + title); err != nil {
		t.Fatal(err)
	}
	prior := d.Archives[id]
	if prior == nil || prior.Phase() != undobutton.Pending {
		t.Fatal("did not start archive")
	}
	previousScroll := d.Scroll
	tt.MoveTo(ui.Point{X: 890, Y: 590})
	post(func() { d.reset(locale) })
	tt.Frame()
	if d.Scroll == previousScroll || prior.Phase() != undobutton.Idle || d.Archives[id] == nil || d.Archives[id] == prior {
		t.Fatal("replacement workspace kept a previous row owner")
	}
	tt.Advance(3 * time.Second)
	if d.SelectedID != id || d.Archived[id] || !tt.HasText(title) || d.LastEvent.Peek() != "" || tt.Timers() != 0 {
		t.Fatalf("late receipt reached a replacement session: event=%q timers=%d", d.LastEvent.Peek(), tt.Timers())
	}
	if err := tt.Click(navWorkbenchCopy(locale, "SessGuide")); err != nil {
		t.Fatal(err)
	}
	if d.SelectedID != "wb-sess-guide" || !d.Projects[0].Worktrees[1].Sessions[0].Status.Unread {
		t.Fatal("new selection acknowledged a session in another project")
	}
}

func TestProjectNavigationMainActionsTargetTheirProject(t *testing.T) {
	for _, pi := range []int{0, 1} {
		t.Run(fmt.Sprint(pi), func(t *testing.T) {
			var d navWorkbenchDemo
			t.Cleanup(d.close)
			tt := newGalleryTester(t, func() {
				renderNavWorkbenchPane(&d, nil, false)
			}, 900, 700, ui.TesterOptions{ReduceMotion: true})
			p := &d.Projects[pi]
			w := &p.Worktrees[0]
			other := &d.Projects[1-pi].Worktrees[0]
			if w.Branch != "main" || other.Branch != w.Branch {
				t.Fatal("expected two main worktrees")
			}
			first, untouched := w.Sessions[0].ID, other.Sessions[0].ID
			count, otherCount := len(w.Sessions), len(other.Sessions)
			action := func(label string) ui.Rect {
				t.Helper()
				name := label + " · " + p.Label + " · " + w.Branch
				r, ok := tt.Find(name)
				if !ok || r.Empty() {
					t.Fatalf("missing worktree action %q", name)
				}
				// A tree item is a leaf in the accessibility tree. Check the
				// description on the item that actually contains this button.
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleTreeItem && !a.Offscreen && !a.Disabled && a.Bounds.Contains(r.Center()) &&
						strings.HasPrefix(a.Name, w.Branch) && strings.Contains(a.Description, p.Label) && strings.Contains(a.Description, label) {
						return r
					}
				}
				t.Fatalf("missing accessible row for %q at %v", name, r)
				return ui.Rect{}
			}
			open := action(navWorkbenchCopy("zh-Hans", "OpenWorktreeAction"))
			create := action(projectNavigationText("zh-Hans", "new"))
			if open.X >= create.X {
				t.Fatalf("worktree actions are out of order: %v %v", open, create)
			}
			tt.MoveTo(ui.Point{X: open.X - 36, Y: open.Center().Y})
			tt.ClickAt(open.Center())
			if d.SelectedID != w.ID || !w.Expanded || len(w.Sessions) != count || len(other.Sessions) != otherCount {
				t.Fatalf("open targeted the wrong worktree: %q", d.SelectedID)
			}
			tt.ClickAt(create.Center())
			if len(w.Sessions) != count+1 || w.Sessions[0].ID != d.SelectedID || w.Sessions[1].ID != first ||
				!w.Expanded || len(other.Sessions) != otherCount || other.Sessions[0].ID != untouched || !other.Expanded {
				t.Fatalf("new session targeted the wrong worktree: %q", d.SelectedID)
			}
		})
	}
}

func TestProjectNavigationWorkbenchRowActionsRejectSecondaryHijack(t *testing.T) {
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	tt := newGalleryTester(t, func() {
		renderNavWorkbenchPane(&d, nil, false)
	}, 900, 700, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()

	p0 := &d.Projects[0]
	w0 := &p0.Worktrees[0]
	projRow, ok := tt.Find(p0.Label)
	if !ok {
		t.Fatal("missing target project row")
	}
	tt.MoveTo(projRow.Center())
	tt.Frame()
	projNewBtn, ok := tt.Find(projectNavigationText("en", "new") + " · " + p0.Label)
	if !ok {
		t.Fatal("missing project tail new-session action")
	}
	wtOpenBtn, ok := tt.Find(navWorkbenchCopy("en", "OpenWorktreeAction") + " · " + p0.Label + " · " + w0.Branch)
	if !ok {
		t.Fatal("missing worktree open action")
	}
	wtNewBtn, ok := tt.Find(projectNavigationText("en", "new") + " · " + p0.Label + " · " + w0.Branch)
	if !ok {
		t.Fatal("missing worktree new-session action")
	}
	wtAnchor := ui.Point{X: wtOpenBtn.X - 36, Y: wtOpenBtn.Center().Y}

	seqBefore := d.NextSeq
	selBefore := d.SelectedID
	for _, secondary := range []int{1, 2} {
		for _, target := range []struct {
			name   string
			anchor ui.Point
			btn    ui.Rect
		}{
			{"project-new", projRow.Center(), projNewBtn},
			{"worktree-open", wtAnchor, wtOpenBtn},
			{"worktree-new", wtAnchor, wtNewBtn},
		} {
			tt.MoveTo(target.anchor)
			tt.Frame()
			tt.Press(target.anchor, 0)
			tt.PressButton(target.btn.Center(), secondary, 1)
			tt.Release(target.btn.Center())
			tt.ReleaseButton(target.btn.Center(), secondary)
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if d.NextSeq != seqBefore || d.SelectedID != selBefore || d.LastEvent.Peek() != "" {
				t.Fatalf("button %d hijacked %s: seq=%d->%d selected=%q->%q event=%q",
					secondary, target.name, seqBefore, d.NextSeq, selBefore, d.SelectedID, d.LastEvent.Peek())
			}
		}
	}

	// Normal primary click on project tail action still creates a session cleanly.
	tt.MoveTo(projRow.Center())
	tt.Frame()
	tt.ClickAt(projNewBtn.Center())
	if d.NextSeq != seqBefore+1 {
		t.Fatalf("normal click on project tail action did not create session: seq=%d->%d", seqBefore, d.NextSeq)
	}
}

func TestProjectNavigationWorkbenchNewSessionMenuProgram(t *testing.T) {
	var d navWorkbenchDemo
	d.init("en")
	for _, want := range []string{"Codex", "Claude", "Gemini"} {
		d.createSessionInTarget("en", d.Projects[0].ID, d.Projects[0].Worktrees[0].ID)
		wt := &d.Projects[0].Worktrees[0]
		if got := d.ensureSessionMeta(wt.Sessions[0], wt).Program; got != want {
			t.Fatalf("session %q menu program = %q, want %q", wt.Sessions[0].ID, got, want)
		}
	}
}

func TestProjectNavigationWorkbenchCollapsedUnreadFlow(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorkspaceTree-01")
	tt := newGalleryTester(t, s.View, 1280, 1900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	d := &s.NavWorkbench.Form
	// Initial state: main and feat/session-nav each have one unread session;
	// wb-sess-routing starts selected without being marked read.
	if d.SelectedID != "wb-sess-routing" ||
		!d.Projects[0].Worktrees[0].Sessions[0].Status.Unread ||
		!d.Projects[0].Worktrees[1].Sessions[0].Status.Unread {
		t.Fatal("initial workbench fixture must keep both main and feat/session-nav unread while routing is selected")
	}

	// Collapse mila-ui project -> folder row surfaces unread; docs-site and notes stay clear.
	projRow, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui")
	if !ok {
		t.Fatal("missing expanded mila-ui project row")
	}
	tt.ClickAt(projRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · 运行中"); !ok {
		t.Fatal("collapsed mila-ui project missing running accessible label")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "docs-site"); !ok {
		t.Fatal("docs-site unexpectedly gained unread label")
	}

	// Expand mila-ui again -> project clears; collapsing main & feat/session-nav lights both branches.
	tt.ClickAt(projRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui"); !ok {
		t.Fatal("re-expanded mila-ui kept unread label")
	}
	mainRow, okM := tt.AccessByRole(ui.RoleTreeItem, "main · west1")
	navRow, okN := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · desk · 1 个活跃终端")
	if !okM || !okN {
		t.Fatalf("missing expanded worktree rows: main=%v nav=%v", okM, okN)
	}
	tt.ClickAt(mainRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "main · west1 · 1 个活跃子助手 · 有未读回复"); !ok {
		t.Fatal("collapsed main worktree missing unread label")
	}
	navRow, okN = tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · desk · 1 个活跃终端")
	if !okN {
		t.Fatal("missing feat/session-nav after collapsing main")
	}
	tt.ClickAt(navRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · desk · 1 个活跃终端 · 3 个活跃子助手 · 1 个运行中会话 · 有未读回复"); !ok {
		t.Fatal("collapsed feat/session-nav worktree missing unread label")
	}
	tt.Advance(700 * time.Millisecond)
	mainCollapsed, _ := tt.AccessByRole(ui.RoleTreeItem, "main · west1 · 1 个活跃子助手 · 有未读回复")
	tt.ClickAt(mainCollapsed.Bounds.Center())
	tt.Frame()
	navCollapsed, _ := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · desk · 1 个活跃终端 · 3 个活跃子助手 · 1 个运行中会话 · 有未读回复")
	tt.ClickAt(navCollapsed.Bounds.Center())
	tt.Frame()

	// Click main's unread session -> clears only main's unread; mila-ui & feat/session-nav still report unread.
	auditRow, ok := tt.Find(navWorkbenchCopy("zh-Hans", "SessAudit"))
	if !ok {
		t.Fatal("missing main unread session")
	}
	tt.ClickAt(auditRow.Center())
	tt.Frame()
	if d.Projects[0].Worktrees[0].Sessions[0].Status.Unread || !d.Projects[0].Worktrees[1].Sessions[0].Status.Unread {
		t.Fatal("reading main session must clear only main while preserving feat/session-nav unread")
	}
	// Collapsing main is now clear; collapsing mila-ui still shows unread for feat/session-nav.
	mainRow, _ = tt.AccessByRole(ui.RoleTreeItem, "main · west1")
	tt.ClickAt(mainRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "main · west1 · 1 个活跃子助手"); !ok {
		t.Fatal("read collapsed main worktree still reported unread")
	}
	tt.ClickAt(projRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · 运行中"); !ok {
		t.Fatal("collapsed mila-ui lost the active session status after a partial read")
	}

	// Re-expand mila-ui and click feat/session-nav's unread session: clears unread while preserving Running + QueuePaused.
	tt.ClickAt(projRow.Bounds.Center())
	tt.Frame()
	routingRow, ok := tt.Find(navWorkbenchCopy("zh-Hans", "SessRouting"))
	if !ok {
		t.Fatal("missing feat/session-nav unread session")
	}
	tt.ClickAt(routingRow.Center())
	tt.Frame()
	routing := d.Projects[0].Worktrees[1].Sessions[0]
	if routing.Status.Unread || routing.Status.Tone != session.Running || !routing.Status.QueuePaused {
		t.Fatalf("reading routing session altered execution state: %+v", routing.Status)
	}
	// Reading the last reply does not end execution.
	tt.ClickAt(projRow.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "mila-ui · 运行中"); !ok || sidebar.HasUnreadSessions(d.Projects) {
		t.Fatal("expected running sessions without unread replies")
	}

	// Reset restores both unread sessions and initial selected state.
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, navSettingsCopy("zh-Hans", "Reset"))
	if !ok {
		t.Fatal("missing Reset button")
	}
	tt.ClickAt(resetBtn.Bounds.Center())
	tt.Frame()
	if d.SelectedID != "wb-sess-routing" ||
		!d.Projects[0].Worktrees[0].Sessions[0].Status.Unread ||
		!d.Projects[0].Worktrees[1].Sessions[0].Status.Unread {
		t.Fatal("Reset did not restore both unread sessions and initial selection")
	}
}

func TestProjectNavigationWorkbenchSessionArchiveHoldAndTailUndo(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		t.Run(language, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/WorkspaceTree-01")
			tt := newGalleryTester(t, s.View, 1280, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(language)
			tt.Frame()

			d := &s.NavWorkbench.Form
			title := navWorkbenchCopy(language, "SessAudit")
			row, found := tt.Find(title)
			if !found {
				t.Fatalf("missing session %q", title)
			}
			tt.RightClickAt(row.Center())
			tt.Advance(200 * time.Millisecond)

			holdLabel := menuCopy(language, "HoldArchive")
			item, ok := tt.AccessByRole(ui.RoleMenuItem, holdLabel)
			if !ok {
				t.Fatalf("missing %q in workbench session context menu", holdLabel)
			}
			p := item.Bounds.Center()
			// Short click must keep menu open and leave the session untouched.
			tt.ClickAt(p)
			if !d.SessionMenus["wb-sess-audit"].IsContextOpen() || !tt.HasText(title) || d.LastEvent.Peek() != "" {
				t.Fatalf("short click archived or closed menu: open=%v event=%q", d.SessionMenus["wb-sess-audit"].IsContextOpen(), d.LastEvent.Peek())
			}
			// Early release at 599ms cancels.
			tt.Press(p, 0)
			tt.Advance((599 - 2*16) * time.Millisecond)
			tt.Release(p)
			if !d.SessionMenus["wb-sess-audit"].IsContextOpen() || !tt.HasText(title) || d.LastEvent.Peek() != "" {
				t.Fatalf("early release archived or closed menu: open=%v event=%q", d.SessionMenus["wb-sess-audit"].IsContextOpen(), d.LastEvent.Peek())
			}
			// Full 600ms hold archives the original target once without delaying to tail undo.
			tt.Press(p, 0)
			tt.Advance((600 - 2*16) * time.Millisecond)
			tt.Release(p)
			tt.Frame()
			hasTreeRow := func(prefix string) bool {
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleTreeItem && strings.HasPrefix(a.Name, prefix) {
						return true
					}
				}
				return false
			}
			wantReceipt := fmt.Sprintf("%s · %s", navWorkbenchCopy(language, "EventRemovedSession"), title)
			if d.SelectedID != "wb-sess-routing" || d.LastEvent.Peek() != wantReceipt || strings.Contains(d.LastEvent.Peek(), holdLabel) || hasTreeRow(title) || d.SessionMenus["wb-sess-audit"] != nil || d.Archives["wb-sess-audit"] != nil {
				t.Fatalf("workbench archive hold mismatch: sel=%q last=%q want=%q rowPresent=%v menu=%v archive=%v", d.SelectedID, d.LastEvent.Peek(), wantReceipt, hasTreeRow(title), d.SessionMenus["wb-sess-audit"], d.Archives["wb-sess-audit"])
			}

			// Row-tail archive icon keeps its 2.5s in-place undo flow untouched.
			routingTitle := navWorkbenchCopy(language, "SessRouting")
			r, ok := tt.Find(routingTitle)
			if !ok {
				t.Fatalf("missing %q", routingTitle)
			}
			tt.MoveTo(r.Center())
			if err := tt.Click(projectNavigationText(language, "archive") + " · " + routingTitle); err != nil {
				t.Fatal(err)
			}
			if st := d.Archives["wb-sess-routing"]; st == nil || st.Phase() != undobutton.Pending {
				t.Fatalf("tail archive did not enter undobutton.Pending: %v", st)
			}
		})
	}
}

func TestWorkbenchViewMenuExcludesRowOverlays(t *testing.T) {
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	tt := newGalleryTester(t, func() {
		renderNavWorkbenchPane(&d, nil, false)
	}, 960, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	if err := tt.Click("View and filter"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Hover(navWorkbenchCopy("en", "SessRouting")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !d.Filter.ViewMenuOpen || d.HoverScope.Open() {
		t.Fatalf("view menu=%v hover=%q", d.Filter.ViewMenuOpen, d.HoverScope.ActiveID())
	}
}

func TestProjectNavigationWorkbenchArchiveSurvivesCollapseScrollFilterAndPageSwitch(t *testing.T) {
	const locale = "zh-Hans"
	for _, tc := range []struct {
		name     string
		targetID string
		titleKey string
	}{
		{"collapse-selected", "wb-sess-routing", "SessRouting"},
		{"scroll-away", "wb-sess-routing", "SessRouting"},
		{"filter-out", "wb-sess-routing", "SessRouting"},
		{"unmount-pane", "wb-sess-routing", "SessRouting"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d navWorkbenchDemo
			t.Cleanup(d.close)
			shown := ui.NewSignal(true)
			tt := newGalleryTester(t, func() {
				d.watchArchives()
				ui.Show(shown, func() { renderNavWorkbenchPane(&d, nil, false) })
			}, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			// Make the list taller for scroll-away so scrolling actually moves target out of view.
			if tc.name == "scroll-away" {
				for range 4 {
					d.createBatchThree(locale)
				}
				d.openSession(tc.targetID)
				d.Filter.Invalidate()
				tt.Frame()
				d.Scroll.ScrollTo(0, 0)
				tt.Frame()
			}
			title := navWorkbenchCopy(locale, tc.titleKey)
			if d.SelectedID != tc.targetID {
				t.Fatalf("initial selected=%q want %q", d.SelectedID, tc.targetID)
			}
			r, ok := tt.Find(title)
			if !ok {
				t.Fatalf("missing session %q", title)
			}
			tt.MoveTo(r.Center())
			if err := tt.Click(projectNavigationText(locale, "archive") + " · " + title); err != nil {
				t.Fatal(err)
			}
			if d.Archives[tc.targetID].Phase() != undobutton.Pending {
				t.Fatalf("did not start archive countdown: phase=%v", d.Archives[tc.targetID].Phase())
			}

			switch tc.name {
			case "collapse-selected":
				if err := tt.Click("mila-ui"); err != nil {
					t.Fatal(err)
				}
			case "scroll-away":
				d.Scroll.ScrollTo(0, d.Scroll.MaxY())
				tt.Frame()
			case "filter-out":
				d.Filter.SearchQuery = "滚动裁剪"
				d.Filter.Invalidate()
				tt.Frame()
			case "unmount-pane":
				shown.Set(false)
				tt.Frame()
			}

			// Commit at 2.5s and settle at +600ms while still collapsed/scrolled/filtered/unmounted.
			tt.Advance(2500 * time.Millisecond)
			if !d.Archived[tc.targetID] {
				t.Fatalf("%s did not archive session on deadline", tc.name)
			}
			if d.SelectedID == tc.targetID || d.SelectedID == "" {
				t.Fatalf("%s did not navigate selected session to fallback: selected=%q", tc.name, d.SelectedID)
			}
			tt.Advance(700 * time.Millisecond)

			// Row must already be pruned from Projects BEFORE re-expanding/scrolling/clearing filter/remounting.
			if d.findSessionByID(tc.targetID) != nil {
				t.Fatalf("%s did not remove archived session before revealing list", tc.name)
			}

			// Reveal list again and confirm row is absent.
			switch tc.name {
			case "collapse-selected":
				if err := tt.Click("mila-ui"); err != nil {
					t.Fatal(err)
				}
			case "scroll-away":
				d.Scroll.ScrollTo(0, 0)
				tt.Frame()
			case "filter-out":
				d.Filter.ClearSearch()
				tt.Frame()
			case "unmount-pane":
				shown.Set(true)
				tt.Frame()
			}
			if d.findSessionByID(tc.targetID) != nil || tt.HasText(title) {
				t.Fatalf("%s showed archived session after returning", tc.name)
			}
		})
	}
}

func TestProjectNavigationWorkbenchScrollBackResumesProgressAndUndoes(t *testing.T) {
	const locale = "zh-Hans"
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	tt := newGalleryTester(t, func() {
		renderNavWorkbenchPane(&d, nil, false)
	}, 960, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for range 4 {
		d.createBatchThree(locale)
	}
	d.Scroll.ScrollTo(0, 0)
	tt.Frame()

	targetID := "wb-sess-routing"
	title := navWorkbenchCopy(locale, "SessRouting")
	r, ok := tt.Find(title)
	if !ok {
		t.Fatalf("missing %q", title)
	}
	tt.MoveTo(r.Center())
	if err := tt.Click(projectNavigationText(locale, "archive") + " · " + title); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	d.Scroll.ScrollTo(0, d.Scroll.MaxY())
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	d.Scroll.ScrollTo(0, 0)
	tt.Frame()
	if d.Archives[targetID].Phase() != undobutton.Pending {
		t.Fatalf("scrolling back lost Pending phase: %v", d.Archives[targetID].Phase())
	}
	if err := tt.Click(projectNavigationText(locale, "undo") + " · " + title); err != nil {
		t.Fatalf("could not undo after scrolling back: %v", err)
	}
	tt.Advance(3 * time.Second)
	if d.Archived[targetID] || d.findSessionByID(targetID) == nil {
		t.Fatal("undone session was archived after scroll roundtrip")
	}
}

func TestGalleryPageSwitchSettlesArchivesBeforeReturn(t *testing.T) {
	t.Run("Sidebar-10", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Sidebar-10")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		d := projectNavigationExample(&s.projectNavigation.detail)
		r, ok := tt.Find("侧栏留白与层级")
		if !ok {
			t.Fatal("missing conversation-spacing")
		}
		tt.MoveTo(r.Center())
		if err := tt.Click("归档 · 侧栏留白与层级"); err != nil {
			t.Fatal(err)
		}
		// Switch away to another gallery page while countdown is active.
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(3200 * time.Millisecond)
		if len(d.Nodes[0].Children) != 6 {
			t.Fatalf("Sidebar-10 did not prune archived session while on another gallery page: children=%d, want 6", len(d.Nodes[0].Children))
		}
		s.RestoreBrowserLocation("#components/Sidebar-10")
		tt.Frame()
		if _, ok := tt.Find("侧栏留白与层级"); ok {
			t.Fatal("archived session still shown after returning to Sidebar-10")
		}
	})

	t.Run("WorkspaceTree-01", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/WorkspaceTree-01")
		tt := newGalleryTester(t, s.View, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		d := &s.NavWorkbench.Form
		title := navWorkbenchCopy("zh-Hans", "SessRouting")
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("missing %q", title)
		}
		tt.MoveTo(r.Center())
		if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + title); err != nil {
			t.Fatal(err)
		}
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(3200 * time.Millisecond)
		if d.findSessionByID("wb-sess-routing") != nil {
			t.Fatal("WorkspaceTree-01 did not prune archived session while on another gallery page")
		}
		s.RestoreBrowserLocation("#components/WorkspaceTree-01")
		tt.Frame()
		if _, ok := tt.Find(title); ok {
			t.Fatal("archived session still shown after returning to WorkspaceTree-01")
		}
	})
}

func TestGalleryCloseDuringArchiveFeedback(t *testing.T) {
	routing := navWorkbenchCopy("zh-Hans", "SessRouting")
	for _, tc := range []struct {
		page, id, title, mode string
	}{
		{"Sidebar-10", "conversation-spacing", "侧栏留白与层级", "away"},
		{"WorkspaceTree-01", "wb-sess-routing", routing, "mounted"},
		{"WorkspaceTree-01", "wb-sess-routing", routing, "away"},
		{"WorkspaceTree-01", "wb-sess-routing", routing, "direct"},
	} {
		t.Run(tc.page+"/"+tc.mode, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.page)
			var c *ui.Context
			tt := newGalleryTester(t, func() {
				c = ui.Current()
				s.View()
			}, 1280, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r, ok := tt.Find(tc.title)
			if !ok {
				t.Fatalf("missing session %q", tc.title)
			}
			tt.MoveTo(r.Center())
			mustClick(t, tt, "归档 · "+tc.title)
			if tc.mode == "away" {
				s.RestoreBrowserLocation("#components/Button-01")
				tt.Frame()
			}
			tt.Advance(2550 * time.Millisecond)
			d := &s.NavWorkbench.Form
			archived := d.Archived
			if tc.page == "Sidebar-10" {
				archived = s.projectNavigation.detail.Archived
			}
			if !archived[tc.id] {
				t.Fatal("archive did not reach feedback")
			}
			selected := d.SelectedID
			if tc.mode == "direct" {
				s.Close()
			} else {
				// Pending observers flush after Close has released the forms.
				c.Post(s.Close)
			}
			tt.Frame()
			if tc.page == "WorkspaceTree-01" {
				if d.findSessionByID(tc.id) == nil || d.SelectedID != selected {
					t.Fatal("closing the workbench pruned a session or changed selection")
				}
				if len(d.Archived) != 0 {
					t.Fatalf("retained archives after close: %v", d.Archived)
				}
			}
		})
	}
}
