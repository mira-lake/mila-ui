package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

func TestProjectNavigationRowElementsRegistrationAndConservation(t *testing.T) {
	entry, ok := LookupCatalogCode("ProjectNavigation-02")
	if !ok || entry.Index != 794 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-02 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-02")
	tt := newGalleryTester(t, s.View, 1280, 1200)

	// Collapsed by default: trailing order is left-to-right [active shells] -> [purple workers] -> [blue running].
	shellInfo, okS := tt.AccessByRole(ui.RoleGroup, "1 个活跃终端")
	workerInfo, okW := tt.AccessByRole(ui.RoleGroup, "3 个活跃子助手")
	runInfo, okR := tt.AccessByRole(ui.RoleGroup, "1 个运行中会话")
	if !okS || !okW || !okR {
		t.Fatalf("collapsed worktree missing count badges: shell=%v worker=%v run=%v", okS, okW, okR)
	}
	if !(shellInfo.Bounds.X < workerInfo.Bounds.X && workerInfo.Bounds.X < runInfo.Bounds.X) {
		t.Fatalf("collapsed badge order wrong (want shell < worker < running): shell=%.1f worker=%.1f run=%.1f",
			shellInfo.Bounds.X, workerInfo.Bounds.X, runInfo.Bounds.X)
	}
	gapSW := workerInfo.Bounds.X - (shellInfo.Bounds.X + shellInfo.Bounds.W)
	gapWR := runInfo.Bounds.X - (workerInfo.Bounds.X + workerInfo.Bounds.W)
	if diff := gapSW - gapWR; diff < -0.5 || diff > 0.5 {
		t.Fatalf("collapsed badge spacing uneven: shell->worker=%.1f worker->run=%.1f", gapSW, gapWR)
	}
	if diff := workerInfo.Bounds.W - runInfo.Bounds.W; diff < -0.5 || diff > 0.5 {
		t.Fatalf("single-digit badge widths mismatched: worker=%.1f run=%.1f", workerInfo.Bounds.W, runInfo.Bounds.W)
	}
	collapsedShellX := shellInfo.Bounds.X

	// Expand via switch: running count unfolds off the worktree row onto child rows while active shell stays fixed in Slot 3.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navRowsCopy("zh-Hans", "ExpandedToggle"))
	if !ok {
		t.Fatal("missing ExpandedToggle switch")
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	tt.Frame()
	if !s.NavRows.Form.Expanded.Peek() || s.NavRows.Module.initialized {
		t.Fatal("expand toggle leaked out of ProjectNavigation-02 form state")
	}
	expandedShellInfo, okES := tt.AccessByRole(ui.RoleGroup, "1 个活跃终端")
	if !okES {
		t.Fatal("expanded worktree missing active shell badge")
	}
	if dx := expandedShellInfo.Bounds.X - collapsedShellX; dx < -0.5 || dx > 0.5 {
		t.Fatalf("active shell badge jumped horizontally on expand: collapsed=%.1f expanded=%.1f", collapsedShellX, expandedShellInfo.Bounds.X)
	}
	agentTag, okA := tt.AccessByRole(ui.RoleGroup, "运行类型：Agent")
	cliTag, okC := tt.AccessByRole(ui.RoleGroup, "运行类型：CLI")
	if !okA || !okC {
		t.Fatalf("expanded session rows missing runtime tags: agent=%v cli=%v", okA, okC)
	}
	agentRight := agentTag.Bounds.X + agentTag.Bounds.W
	cliRight := cliTag.Bounds.X + cliTag.Bounds.W
	shellRight := expandedShellInfo.Bounds.X + expandedShellInfo.Bounds.W
	if d := agentRight - cliRight; d < -1 || d > 1 {
		t.Fatalf("Agent and CLI trailing edges misaligned: agentRight=%.1f cliRight=%.1f", agentRight, cliRight)
	}
	if d := shellRight - agentRight; d < -1 || d > 1 {
		t.Fatalf("Shell badge and Agent tag trailing edges misaligned: shellRight=%.1f agentRight=%.1f", shellRight, agentRight)
	}
	if detail := s.projectNavigationRowsDetail(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("ProjectNavigation-02") {
		t.Fatalf("ProjectNavigation-02 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func TestProjectNavigationRowElementsCompiledExampleStatic(t *testing.T) {
	s := New()
	defer s.Close()
	want := compiledExample("ProjectNavigation-02")
	s.NavRows.Form.init()
	s.NavRows.Form.Expanded.Set(true)
	s.NavRows.Form.QueuePaused.Set(false)
	for _, locale := range []string{"en", "zh-Hans"} {
		s.locale = locale
		detail := s.projectNavigationRowsDetail()
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("ProjectNavigation-02 (%s) expected static compiled example, dynamic=%v", locale, detail.BuildCode != nil)
		}
	}
}

func TestProjectNavigationRowElementsCollapsedUnreadCue(t *testing.T) {
	var d navRowsDemo
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := theme.TokensFor(app.Theme)
	wantGreen := session.UnreadInk(&tok, session.DotStandard)
	hasGreen := func(tt *ui.Tester, rect ui.Rect) bool {
		img := tt.Image()
		b := img.Bounds()
		x0 := max(b.Min.X, int(rect.X))
		x1 := min(b.Max.X, int(rect.X+rect.W))
		y0 := max(b.Min.Y, int(rect.Y))
		y1 := min(b.Max.Y, int(rect.Y+rect.H))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				c := img.RGBAAt(x, y)
				dr := int(c.R) - int(wantGreen.R)
				dg := int(c.G) - int(wantGreen.G)
				db := int(c.B) - int(wantGreen.B)
				if dr < 0 {
					dr = -dr
				}
				if dg < 0 {
					dg = -dg
				}
				if db < 0 {
					db = -db
				}
				if dr <= 32 && dg <= 32 && db <= 32 && int(c.G)-int(c.R) >= 24 && int(c.G)-int(c.B) >= 12 {
					return true
				}
			}
		}
		return false
	}

	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(app)
		renderNavRowsPreview(&d, false)
	}, 400, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	mainRect, okM := tt.Find("main")
	btn, okB := tt.AccessByRole(ui.RoleButton, "feat/session-nav")
	if !okM || !okB {
		t.Fatalf("missing row elements worktrees: main=%v featBtn=%v", okM, okB)
	}
	mainIconRect := ui.Rect{X: mainRect.X - 24, Y: mainRect.Y - 6, W: 24, H: mainRect.H + 12}
	featIconRect := ui.Rect{X: btn.Bounds.X + btn.Bounds.W, Y: btn.Bounds.Y - 6, W: 24, H: btn.Bounds.H + 12}
	if hasGreen(tt, mainIconRect) {
		t.Fatal("read main worktree row unexpectedly lit branch icon green")
	}
	if !hasGreen(tt, featIconRect) {
		t.Fatal("collapsed feat/session-nav with unread child did not light branch icon with UnreadInk")
	}
	if !strings.Contains(btn.Description, "有未读回复") {
		t.Fatalf("collapsed branch description = %q", btn.Description)
	}
	tt.SetLocale("en")
	btn, okB = tt.AccessByRole(ui.RoleButton, "feat/session-nav")
	if !okB || !strings.Contains(btn.Description, "Unread replies") {
		t.Fatalf("English branch description = %q", btn.Description)
	}
	// Expand feat/session-nav: branch icon returns to muted while child session carries unread.
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if hasGreen(tt, featIconRect) {
		t.Fatal("expanded feat/session-nav kept branch icon green")
	}
	if btn, ok := tt.AccessByRole(ui.RoleButton, "feat/session-nav"); !ok || btn.Description != "feat/session-nav" {
		t.Fatalf("expanded branch kept unread description %q", btn.Description)
	}
}

func TestProjectNavigationHoverCardsRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("ProjectNavigation-03")
	if !ok || entry.Index != 795 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-03 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-03")
	tt := newGalleryTester(t, s.View, 1280, 1200)

	// Hover clean Session trigger for 380ms slow dwell -> opens interactive SessionHoverCard.
	sessTrigger, ok := tt.AccessByRole(ui.RoleButton, navHoverCopy("zh-Hans", "TriggerSession"))
	if !ok {
		t.Fatal("missing Session hover trigger button")
	}
	tt.MoveTo(ui.Point{X: sessTrigger.Bounds.X + sessTrigger.Bounds.W/2, Y: sessTrigger.Bounds.Y + sessTrigger.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
	if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
		t.Fatalf("active hover card = %q, want session-routing", s.SessionHoverCards.Form.Scope.ActiveID())
	}

	// Click sole interactive action inside the floating RoleDialog -> records feedback and closes card.
	dialog, ok := tt.AccessByRole(ui.RoleDialog, navHoverCopy("zh-Hans", "SessionRoutingTitle"))
	if !ok || dialog.Bounds.W <= 0 || dialog.Bounds.H <= 0 {
		t.Fatalf("missing floating interactive SessionHoverCard RoleDialog: ok=%v bounds=%+v", ok, dialog.Bounds)
	}
	var action ui.Point
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "打开协作面板" && dialog.Bounds.Contains(n.Bounds.Center()) {
			action = n.Bounds.Center()
			break
		}
	}
	if action == (ui.Point{}) || !tt.HasText("活跃") || !tt.HasText("累计") {
		t.Fatal("missing collaboration action or subagent captions")
	}
	tt.MoveTo(action)
	tt.Frame()
	tt.ClickAt(action)
	tt.Frame()
	if s.SessionHoverCards.Form.OpenCount.Peek() != 1 || s.SessionHoverCards.Form.Scope.IsOpen() {
		t.Fatalf("in-card family action failed: openCount=%d isOpen=%v",
			s.SessionHoverCards.Form.OpenCount.Peek(), s.SessionHoverCards.Form.Scope.IsOpen())
	}
	feedback := navHoverCopy("zh-Hans", "FamilyOpenedPrefix") + " · " + navHoverCopy("zh-Hans", "SessionRoutingTitle") + " (#1)"
	if message, ok := tt.AccessByRole(ui.RoleStatus, feedback); !ok || message.Offscreen || message.Bounds.Y > sessTrigger.Bounds.Y+100 {
		t.Fatal("expected visible collaboration feedback next to the session trigger")
	}
	tt.SetLocale("en")
	tt.Frame()
	translated := navHoverCopy("en", "FamilyOpenedPrefix") + " · " + navHoverCopy("en", "SessionRoutingTitle") + " (#1)"
	if message, ok := tt.AccessByRole(ui.RoleStatus, translated); !ok || message.Offscreen {
		t.Fatal("existing collaboration feedback should follow the current language")
	}
	mustClick(t, tt, navSettingsCopy("en", "Reset"))
	if s.SessionHoverCards.Form.OpenCount.Peek() != 0 || !tt.HasText(navHoverCopy("en", "HoverHint")) {
		t.Fatal("reset did not restore the hover hint after opening the collaboration panel")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// Warm-handoff segmented control displays a visible row label alongside sibling settings rows.
	if !tt.HasText(navHoverCopy("zh-Hans", "WarmLabel")) {
		t.Fatal("ProjectNavigation-03 missing visible WarmLabel for warm-handoff segmented control")
	}

	// Toggle master switch off suppresses hover without affecting Module state.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navHoverCopy("zh-Hans", "EnableSlowHover"))
	if !ok {
		t.Fatal("missing EnableSlowHover switch")
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	tt.Frame()
	if s.SessionHoverCards.Form.Enabled.Peek() || s.SessionHoverCards.Module.initialized {
		t.Fatal("slow hover switch leaked out of ProjectNavigation-03 detail state")
	}

	detail := s.projectNavigationHoverDetail()
	source := detail.resolveCode()
	if detail.BuildCode != nil || source != compiledExample("ProjectNavigation-03") ||
		!strings.Contains(source, "hovercard.SlowOpenDelay") ||
		!strings.Contains(source, `orderedFields([]string{"node", "worktree", "git", "queue"})`) {
		t.Fatalf("unexpected compiled hover example (dynamic=%v): %s", detail.BuildCode != nil, source)
	}
	if len(*s.SessionHoverCards.Form.Fields.Peek()) != 8 || (*s.SessionHoverCards.Form.Fields.Peek())[6].id != "context" || (*s.SessionHoverCards.Form.Fields.Peek())[7].id != "plan" {
		t.Fatalf("unexpected default hover field pool: %+v", *s.SessionHoverCards.Form.Fields.Peek())
	}

	s.RestoreBrowserLocation("#components/module/projects-sessions")
	tt.Frame()
	if !s.SessionHoverCards.Module.Enabled.Peek() {
		t.Fatal("module inherited detail's disabled hover setting")
	}
}

func TestProjectNavigationHoverCardsLayoutsAndEvidence(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, appearance := range modes {
		for _, route := range []string{"ProjectNavigation-02", "ProjectNavigation-03"} {
			s := New()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance.mode}))
			s.RestoreBrowserLocation("#components/" + route)
			tt := newGalleryTester(t, s.View, 1280, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Advance(time.Second)

			if route == "ProjectNavigation-03" {
				sessTrigger, ok := tt.AccessByRole(ui.RoleButton, navHoverCopy("zh-Hans", "TriggerSession"))
				if !ok {
					t.Fatalf("%s: missing Session trigger button", appearance.name)
				}
				tt.MoveTo(ui.Point{X: sessTrigger.Bounds.X + sessTrigger.Bounds.W/2, Y: sessTrigger.Bounds.Y + sessTrigger.Bounds.H/2})
				tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
				if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
					t.Fatalf("%s: session card did not open", appearance.name)
				}
				wtTrigger, ok := tt.AccessByRole(ui.RoleButton, navHoverCopy("zh-Hans", "TriggerWorktree"))
				if !ok {
					t.Fatalf("%s: missing Worktree trigger button", appearance.name)
				}
				tt.MoveTo(ui.Point{X: wtTrigger.Bounds.X + wtTrigger.Bounds.W/2, Y: wtTrigger.Bounds.Y + wtTrigger.Bounds.H/2})
				tt.Advance(hovercard.SlowWarmDelay + 30*time.Millisecond)
				if s.SessionHoverCards.Form.Scope.ActiveID() != "wt-session-nav" {
					t.Fatalf("%s: worktree card did not open on warm handoff", appearance.name)
				}
			}

			if dir := os.Getenv("MILA_NAV_HOVER_EVIDENCE"); dir != "" {
				name := fmt.Sprintf("split-%s-%s.png", appearance.name, route)
				f, err := os.Create(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				err, closeErr := png.Encode(f, tt.Image()), f.Close()
				if err != nil || closeErr != nil {
					t.Fatalf("capture %s failed: %v %v", name, err, closeErr)
				}
				if route == "ProjectNavigation-02" {
					sw, ok := tt.AccessByRole(ui.RoleSwitch, navRowsCopy("zh-Hans", "ExpandedToggle"))
					if !ok {
						t.Fatalf("%s: missing ExpandedToggle switch", appearance.name)
					}
					tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
					tt.Advance(200 * time.Millisecond)
					expName := fmt.Sprintf("split-%s-%s-expanded.png", appearance.name, route)
					ef, err := os.Create(filepath.Join(dir, expName))
					if err != nil {
						t.Fatal(err)
					}
					err, closeErr = png.Encode(ef, tt.Image()), ef.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("capture %s failed: %v %v", expName, err, closeErr)
					}
				}
			}
			tt.Close()
			s.Close()
		}
	}
}

func TestProjectNavigationFieldDragKeepsOriginalOwner(t *testing.T) {
	var d sessionHoverCardsDemo
	d.init()
	shown := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(shown, func() {
			renderNavFieldOrder(&d.FieldOrder, d.Fields, d.Reduced, func() bool { return !d.Enabled.Get() })
		})
	}, 500, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	position := func(id string) ui.Point {
		t.Helper()
		r, ok := tt.Find(navHoverCopy("zh-Hans", "Field_"+id))
		if !ok {
			t.Fatalf("missing field %s", id)
		}
		return ui.Point{X: r.X + 8, Y: r.Y + r.H/2}
	}
	from, to := position("node"), position("git")
	tt.Press(from, 0)
	tt.MoveTo(to)
	if !d.FieldOrder.Dragging() || d.FieldOrder.ActiveID() != "node" {
		t.Fatal("field drag did not start")
	}
	d.WarmMode.Set("instant")
	tt.Frame()
	if !d.FieldOrder.Dragging() {
		t.Fatal("unrelated preference canceled drag")
	}
	tt.Release(to)
	tt.Advance(time.Second)
	if (*d.Fields.Peek())[2].id != "node" || (*d.Fields.Peek())[0].id != "worktree" || (*d.Fields.Peek())[1].id != "git" {
		t.Fatalf("drag did not publish the visible field order: %+v", *d.Fields.Peek())
	}
	label := navHoverCopy("zh-Hans", "FieldOrderTitle") + " · " + navHoverCopy("zh-Hans", "Field_node")
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	before := *d.Fields.Peek()
	if before[2].visible || !before[0].visible {
		t.Fatal("switch changed the field formerly in this slot")
	}
	tt.Press(position("worktree"), 0)
	tt.MoveTo(position("queue"))
	if !d.FieldOrder.Dragging() {
		t.Fatal("second drag did not start")
	}
	shown.Set(false)
	tt.Frame()
	tt.Release(to)
	tt.Advance(time.Second)
	if d.FieldOrder.Dragging() || d.FieldOrder.ActiveID() != "" || *d.Fields.Peek() != before || tt.Timers() != 0 {
		t.Fatal("hidden field list kept a drag or committed a late drop")
	}
	shown.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSwitch, label); !ok || *d.Fields.Peek() != before {
		t.Fatal("field order lost after returning")
	}
}
