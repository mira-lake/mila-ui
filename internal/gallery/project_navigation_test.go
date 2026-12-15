package gallery

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const projectTestFrame = 16 * time.Millisecond

func TestProjectNavigationMatchesModelSelectorProviderIcons(t *testing.T) {
	providers := composerToolbarExecutionProviders("en")
	d := newProjectNavigationForm()
	for _, project := range d.Nodes {
		for _, conversation := range project.Children {
			providerID := "codex"
			switch conversation.ID {
			case "conversation-review", "conversation-release":
				providerID = "gemini-pro"
			case "conversation-notes", "conversation-docs":
				providerID = "claudeAgent"
			}
			index := slices.IndexFunc(providers, func(p composer.ExecutionProvider) bool { return p.ID == providerID })
			if index < 0 || conversation.Icon != providers[index].Icon {
				t.Errorf("%s does not use the %s icon from ModelSelector", conversation.ID, providerID)
			}
		}
	}
	code := sidebarFormCode(projectNavigationFormIndex, &d.sidebarForm, "en")
	if strings.Contains(code, `brands.Must("codex")`) || !strings.Contains(code, `brands.Must("openai")`) {
		t.Fatal("copied usage does not use the OpenAI glyph for Codex")
	}
}

func TestProjectNavigationLongTitlesAndResidency(t *testing.T) {
	for _, width := range []int{280, 352} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/dark=%t", width, dark), func(t *testing.T) {
				d := newProjectNavigationForm()
				var idleText, offlineText string
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					idleText = status.SessionStatusText(status.SessionIdle)
					offlineText = status.SessionStatusText(status.SessionOffline)
					d.render(false)
				}, float32(width), 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				label := d.ItemLabels["conversation-tests"]
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label+" · "+idleText)
				if !ok || row.Bounds.H != compactSidebarRowHeight {
					t.Fatal("long title lost its full accessible name or single row height")
				}
				text, ok := tt.Find(label)
				if !ok || text.X+text.W > row.Bounds.X+row.Bounds.W-40 {
					t.Fatal("long title overlaps the reserved status area")
				}
				shot(t, tt, fmt.Sprintf("long-title-%d-dark-%t", width, dark))
				x, y := int(row.Bounds.X+row.Bounds.W-30), int(row.Bounds.Y+row.Bounds.H/2)
				_, ok = tt.AccessByRole(ui.RoleTreeItem, "展开更多 · 2 · 隐藏的未读会话 · 1")
				if !ok {
					t.Fatal("More lost its accessible hidden-unread count")
				}
				count, ok := tt.Find("1")
				if !ok || math.Abs(float64(count.X+count.W/2-float32(x))) > 1 {
					t.Fatalf("hidden-unread count and resident dot are in different columns: count=%+v dot=%d", count, x)
				}
				resident := tt.Image().RGBAAt(x, y)
				if resident == tt.Image().RGBAAt(x, y+6) {
					t.Fatal("resident idle conversation lost its solid gray dot")
				}
				d.Observations["conversation-tests"] = projectNavObservation{Tone: status.SessionOffline}
				d.changed.Notify()
				tt.Frame()
				offline, ok := tt.AccessByRole(ui.RoleTreeItem, label+" · "+offlineText)
				if !ok || offline.Bounds != row.Bounds || tt.Image().RGBAAt(x, y) != tt.Image().RGBAAt(x, y+6) {
					t.Fatal("released observation retained a hollow dot or changed the row geometry")
				}
				tt.MoveTo(ui.Point{X: text.X + 10, Y: text.Y + text.H/2})
				hoverText, ok := tt.Find(label)
				if !ok || hoverText != text {
					t.Fatalf("long title shifted on hover: before=%+v after=%+v", text, hoverText)
				}
				action, ok := tt.Find(projectNavigationText("zh-Hans", "archive") + " · " + label)
				if !ok || action.X <= hoverText.X+hoverText.W || action.X+action.W > row.Bounds.X+row.Bounds.W {
					t.Fatal("long title displaced or covered the archive action")
				}
				if math.Abs(float64(action.X+action.W/2-float32(x))) > 1 {
					t.Fatalf("archive action and resting status dot do not share a centerline: action=%+v dot=%d", action, x)
				}
				shot(t, tt, fmt.Sprintf("long-title-%d-dark-%t-hover", width, dark))
			})
		}
	}
}

func TestProjectNavigationTailRevealsAndArchivesOriginalRow(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			d := newProjectNavigationForm()
			const id = "conversation-review"
			var statusLabel string
			tt := newGalleryTester(t, func() {
				statusLabel = status.SessionStatusText(status.SessionWaiting)
				d.render(false)
			}, 280, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.SetDirection(direction)
			label := d.ItemLabels[id]
			rowName := label + " · " + statusLabel
			archive := projectNavigationText("en", "archive") + " · " + label
			dot, ok := tt.Find(statusLabel)
			if !ok {
				t.Fatal("resting row is missing its status")
			}
			x, y := dot.X+dot.W/2, dot.Y+dot.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			if _, ok := tt.Find(archive); !ok {
				t.Fatal("moving into the tail did not reveal its action")
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, rowName); !ok {
				t.Fatal("row lost its status when the action replaced the dot")
			}
			tt.ClickAt(ui.Point{X: x, Y: y})
			if d.Archives[id].Phase() != button.UndoPending || d.Selected != "conversation-spacing" || d.Last != "" {
				t.Fatal("tail press did not start archive for the original row without navigating")
			}
			// Reorder the original rows while the undo window is mounted.
			children := d.Nodes[0].Children
			children[1], children[3] = children[3], children[1]
			d.changed.Notify()
			tt.Frame()
			tt.MoveTo(ui.Point{X: 0, Y: 0})
			tt.Advance(3100 * time.Millisecond)
			tt.Advance(time.Millisecond)
			if d.Last != "archive · "+id || !d.Archived[id] || d.Archived["conversation-tests"] {
				t.Fatalf("reordered archive lost its original ID: last=%q archived=%v", d.Last, d.Archived)
			}
		})
	}
}

func TestProjectNavigationLiveUpdatesKeepOrderAndScroll(t *testing.T) {
	d := newProjectNavigationForm()
	visible := ui.NewSignal(true)

	d.localize("zh-Hans")
	d.ShowAll["project-studio"] = true
	for i := 0; i < 24; i++ {
		id, label := fmt.Sprintf("live-%d", i), fmt.Sprintf("会话 %02d", i)
		d.Nodes[0].Children = append(d.Nodes[0].Children, sidebar.SidebarNode{ID: id, Label: label})
		d.ItemLabels[id] = label
		d.Observations[id] = projectNavObservation{Tone: status.SessionIdle}
	}
	tt := newGalleryTester(t, func() {
		ui.Show(visible, func() { d.render(false) })
	}, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Scroll(ui.Point{X: 180, Y: 250}, 0, 520)
	beforeScroll := d.scroll.Y()
	if beforeScroll <= 0 {
		t.Fatal("long list did not retain its actual scroll offset")
	}
	anchor, ok := tt.Find("会话 05")
	if !ok {
		t.Fatal("visible anchor missing")
	}
	before := make([]string, len(d.Nodes[0].Children))
	for i, n := range d.Nodes[0].Children {
		before[i] = n.ID
	}
	for i, tone := range []status.SessionTone{status.SessionRunning, status.SessionWaiting, status.SessionIdle} {
		d.Observations["live-5"] = projectNavObservation{Tone: tone, Unread: i != 2}
		d.changed.Notify()
		tt.Frame()
		after, ok := tt.Find("会话 05")
		if !ok || after != anchor || d.scroll.Y() != beforeScroll || d.Selected != "conversation-spacing" {
			t.Fatal("live observations moved the viewport, row or current conversation")
		}
		for j, n := range d.Nodes[0].Children {
			if n.ID != before[j] {
				t.Fatal("live observation reordered conversations")
			}
		}
	}
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	tt.Frame()
	after, ok := tt.Find("会话 05")
	if !ok || after != anchor || d.scroll.Y() != beforeScroll {
		t.Fatal("returning to the list reset its reading position")
	}
}

func TestProjectNavigationFixturesFollowGalleryRoutes(t *testing.T) {
	for _, tc := range []struct {
		route    string
		sessions [3]int // Detail, module, card.
	}{
		{"#components/Button-01", [3]int{}},
		{"#components/Sidebar-01", [3]int{}},
		{"#components/Sidebar-08", [3]int{}},
		{"#components/ProjectNavigation-01", [3]int{8, 0, 0}},
		{"#components/module/projects-sessions", [3]int{0, 8, 0}},
		{"#components?q=ProjectNavigation-01", [3]int{0, 0, 8}},
	} {
		t.Run(tc.route, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(tc.route)
			tt := newGalleryTester(t, s.View, 1280, 900)
			if s.BrowserLocation() != tc.route {
				t.Fatalf("opened %s, want %s", s.BrowserLocation(), tc.route)
			}
			project := s.projectNavigation
			var got [3]int
			for i, form := range []*projectNavigationForm{project.detail, project.module, project.preview} {
				if form == nil {
					continue
				}
				for _, node := range form.Nodes {
					got[i] += len(node.Children)
				}
				if tc.sessions[i] == 0 {
					t.Fatalf("unused project presentation %d initialized", i)
				}
			}
			t.Logf("project conversations [detail module card] = %v", got)
			if got != tc.sessions {
				t.Fatalf("want %v", tc.sessions)
			}
			if got != [3]int{} && (!tt.HasText("studio-app") || s.sidebarForms != nil) {
				t.Fatal("project route did not render independently of the ordinary sidebar examples")
			}
		})
	}
}

func TestProjectNavigationPresentationsRetainSeparateOwners(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, projectNavigationText("en", "conversation-review"))
	mustClick(t, tt, galleryText("en", "projectNavigationmore", map[string]any{"count": 2}))
	s.RestoreBrowserLocation("#components/module/projects-sessions")
	tt.Frame()
	mustClick(t, tt, projectNavigationText("en", "conversation-notes"))

	s.RestoreBrowserLocation("#components?q=ProjectNavigation-01")
	tt.Frame()
	mustClick(t, tt, "studio-app")
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt.Frame()
	detail, module, preview := s.projectNavigation.detail, s.projectNavigation.module, s.projectNavigation.preview
	if detail.Selected != "conversation-review" || module.Selected != "conversation-notes" || preview.Selected != "conversation-spacing" {
		t.Fatalf("selected IDs after return: detail=%q module=%q card=%q", detail.Selected, module.Selected, preview.Selected)
	}
	if !detail.Nodes[0].Expanded || !module.Nodes[0].Expanded || preview.Nodes[0].Expanded ||
		!detail.ShowAll["project-studio"] || module.ShowAll["project-studio"] || preview.ShowAll["project-studio"] ||
		!tt.HasText(projectNavigationText("en", "less")) {
		t.Fatal("returning to the detail lost or shared the project disclosure or conversation window")
	}
	if module.Observations["conversation-notes"].Unread || !detail.Observations["conversation-notes"].Unread || !preview.Observations["conversation-notes"].Unread {
		t.Fatal("module read receipt escaped its presentation")
	}
}

func TestProjectNavigationReuseLinkOpensIconTreeSidebar(t *testing.T) {
	for _, tc := range []struct {
		locale, heading, copy string
		width                 int
	}{
		{"zh-Hans", "复用组件", "复制", 1440},
		{"en", "Used components", "Copy", 390},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			const origin = "#components/ProjectNavigation-01?q=ProjectNavigation-01"
			s.RestoreBrowserLocation(origin)
			tt := newGalleryTester(t, s.View, float32(tc.width), 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			mustClick(t, tt, "studio-app")
			doc := s.documentState()
			tt.Scroll(ui.Point{X: float32(tc.width) / 2, Y: 790}, 0, 320)
			setting, hasSetting := tt.AccessByRole(ui.RoleCheckBox, navCopy(tc.locale, "Disabled"))
			_, hasHeading := tt.AccessByRole(ui.RoleHeading, tc.heading)
			code, hasCode := tt.Find(tc.copy)
			if !hasSetting || hasHeading || !hasCode || setting.Bounds.Y >= code.Y {
				t.Fatalf("expected settings above Go code with reuse section omitted: setting=%+v hasHeading=%v code=%+v", setting, hasHeading, code)
			}
			if doc.Scroll.Y() <= 0 {
				t.Fatal("detail did not scroll")
			}
		})
	}
}

func TestProjectNavigationArchiveCurrentReturnsHomeAfterAcceptance(t *testing.T) {
	d := newProjectNavigationForm()
	tt := newGalleryTester(t, func() {
		motion.Adopt(motion.Policy{ReduceMotion: true})
		d.render(false)
	}, 352, 540)
	label := d.ItemLabels["conversation-spacing"]
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("current conversation missing")
	}
	tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
	if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if d.Selected != "conversation-spacing" || d.Last != "" {
		t.Fatal("pending archive left the current conversation")
	}
	if err := tt.Click(projectNavigationText("zh-Hans", "undo") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if d.Selected != "conversation-spacing" || d.Last != "" {
		t.Fatal("canceled archive navigated home")
	}
	if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2500 * time.Millisecond)
	if d.Selected != "" || d.Last != "home · conversation-spacing" || d.Changes != 0 {
		t.Fatal("accepted archive did not return home without selecting another conversation")
	}
	tt.Advance(time.Second)
	if !d.ArchiveReflowUntil.IsZero() {
		t.Fatal("reduced-motion archive scheduled a reflow transition")
	}
}

func TestProjectNavigationAcceptedArchiveSurvivesFolding(t *testing.T) {
	d := newProjectNavigationForm()
	const id = "conversation-review"
	var waitLabel string
	tt := newGalleryTester(t, func() {
		waitLabel = status.SessionStatusText(status.SessionWaiting)
		d.render(false)
	}, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	label := d.ItemLabels[id]
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("conversation missing")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2500 * time.Millisecond)
	if d.Archives[id].Phase() != button.UndoSucceeded || !tt.HasText(label) {
		t.Fatal("expected the accepted archive to show its success feedback")
	}
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, label+" · "+waitLabel); !ok || !row.Disabled {
		t.Fatal("archived destination should be unavailable during its visible feedback")
	}
	for range 2 {
		if err := tt.Click("studio-app"); err != nil {
			t.Fatal(err)
		}
	}
	if tt.HasText(label) || slices.ContainsFunc(d.Nodes[0].Children, func(n sidebar.SidebarNode) bool { return n.ID == id }) {
		t.Fatal("folding during success feedback restored an already archived conversation")
	}
	if !tt.HasText(d.ItemLabels["conversation-docs"]) || d.Selected != "conversation-spacing" {
		t.Fatal("archive removal lost the fifth-row replacement or changed the current destination")
	}
}

func TestProjectNavigationCompositionAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			s := New()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/ProjectNavigation-01")
			tt := newGalleryTester(t, s.View, float32(width), 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			d := s.projectNavigation.detail
			if !tt.HasText("studio-app") || !tt.HasText("侧栏留白与层级") {
				t.Fatal("project/conversation composition is absent")
			}
			if r, ok := tt.Find("studio-app"); ok {
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			} else {
				t.Fatal("project missing")
			}
			if err := tt.Click("新建会话 · studio-app"); err != nil {
				t.Fatal(err)
			}
			if d.Last != "new · project-studio" || !d.Nodes[0].Expanded || d.Changes != 0 {
				t.Fatal("project action folded or selected its row")
			}
			if r, ok := tt.Find("设计记录与整理"); ok {
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			} else {
				t.Fatal("conversation missing")
			}
			if err := tt.Click("归档 · 设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if d.Archives["conversation-notes"].Phase() != button.UndoPending || d.Last != "new · project-studio" || d.Selected != "conversation-spacing" || !d.Observations["conversation-notes"].Unread {
				t.Fatal("archive action changed selection or acknowledged unread")
			}
			if err := tt.Click("撤销归档 · 设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if s.projectNavigation.preview != nil {
				t.Fatal("detail actions leaked into the card preview")
			}
			original := d.Observations["conversation-guide"]
			delete(d.Observations, "conversation-guide")
			d.changed.Notify()
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if r, ok := tt.Find("使用指南"); ok {
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			} else {
				t.Fatalf("expanded=%t label=%q", d.Nodes[1].Expanded, d.ItemLabels["conversation-guide"])
			}
			if err := tt.Click("归档 · 使用指南"); err != nil {
				t.Fatal(err)
			}
			if d.Archives["conversation-guide"].Phase() != button.UndoPending || d.Selected != "conversation-spacing" {
				t.Fatal("a conversation without observations lost its archive action")
			}
			if err := tt.Click("撤销归档 · 使用指南"); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.Find("新建会话 · 使用指南"); ok {
				t.Fatal("unknown conversation exposed a project action")
			}
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			d.Observations["conversation-guide"] = original
			d.changed.Notify()
			tt.Frame()
			tt.MoveTo(ui.Point{X: float32(width) - 2, Y: 60})
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-rest", width, dark))
			row, _ := tt.AccessByRole(ui.RoleTreeItem, "studio-app")
			tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-project-hover", width, dark))
			r, ok := tt.Find("设计记录与整理")
			if !ok {
				t.Fatal("conversation missing after actions")
			}
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-session-hover", width, dark))
			tt.Close()
			s.Close()
		}
	}
}

func TestProjectNavigationStatusPaintsWithoutRebuildAndStopsHidden(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 900)
	tt.Advance(time.Second)
	before, painted := builds, tt.Stats().Painted
	tt.Advance(2 * time.Second)
	if builds != before || tt.Stats().Painted <= painted || (!tt.FrameRequested() && tt.Timers() == 0) {
		t.Fatal("the composed running status stopped or rebuilt the view")
	}
	s.RestoreBrowserLocation("#components/Sidebar-07")
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("hidden project list kept requesting frames")
	}
}

func TestProjectNavigationArchiveUndoAndLifecycle(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := s.projectNavigation.detail
	initialCount := len(d.Nodes[0].Children)
	reveal := func() {
		t.Helper()
		r, ok := tt.Find("复核组件交互")
		if !ok {
			t.Fatal("conversation missing")
		}
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	start := func() {
		t.Helper()
		reveal()
		if err := tt.Click("归档 · 复核组件交互"); err != nil {
			t.Fatal(err)
		}
	}
	state := func() *button.UndoButtonState { return d.Archives["conversation-review"] }
	start()
	tt.MoveTo(ui.Point{X: 1438, Y: 60})
	tt.Advance(time.Second)
	if state().Phase() != button.UndoPending || d.Last != "" {
		t.Fatal("pointer leave canceled or committed the undo window")
	}
	shot(t, tt, "archive-pending-outside")
	if err := tt.Click("撤销归档 · 复核组件交互"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" || d.Selected != "conversation-spacing" {
		t.Fatal("undo committed or changed navigation")
	}
	start()
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" {
		t.Fatal("collapsed project submitted its hidden archive")
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	start()
	d.Disabled = true
	d.changed.Notify()
	tt.Frame()
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" {
		t.Fatal("disabled archive committed")
	}
	d.Disabled = false
	d.changed.Notify()
	tt.Frame()
	reveal()
	// Focusing the selected row then moving down uses the native tree keyboard path.
	if err := tt.Click("侧栏留白与层级"); err != nil {
		t.Fatal(err)
	}
	beforeKeyboard := d.Last
	tt.MoveTo(ui.Point{X: 1438, Y: 60})
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if state().Phase() != button.UndoPending {
		t.Fatal("keyboard did not start archive")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != beforeKeyboard || d.Selected != "conversation-spacing" {
		t.Fatal("keyboard undo committed or navigated")
	}
	start()
	// Click and Advance each include a 16 ms tester frame.
	tt.Advance(2499*time.Millisecond - 2*projectTestFrame)
	if state().Phase() != button.UndoPending {
		t.Fatal("archive submitted early")
	}
	tt.Advance(time.Millisecond)
	if state().Phase() != button.UndoSucceeded || d.Last != "archive · conversation-review" || !tt.HasText("复核组件交互") {
		t.Fatal("archive lost its receipt or removed before feedback")
	}
	shot(t, tt, "archive-success")
	tt.Advance(600 * time.Millisecond)
	tt.Advance(time.Millisecond)
	_, reviewShown := tt.Find("复核组件交互")
	_, selectedShown := tt.Find("侧栏留白与层级")
	if reviewShown || len(d.Nodes[0].Children) != initialCount-1 || !selectedShown || d.Selected != "conversation-spacing" {
		t.Fatalf("archive exit: visible=%t children=%d selected=%s removed=%v", reviewShown, len(d.Nodes[0].Children), d.Selected, d.Archived)
	}
	if err := tt.Click(holdCopy("zh-Hans", "Reset")); err != nil {
		t.Fatal(err)
	}
	_, restored := tt.Find("复核组件交互")
	if len(d.Nodes[0].Children) != initialCount || !restored || len(d.Archived) != 0 {
		t.Fatal("reset did not restore the demonstration")
	}
}

func TestProjectNavigationUnreadReadReceiptAndExecution(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%t", dark), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/ProjectNavigation-01")
			tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			d := s.projectNavigation.detail
			title := "侧栏留白与层级"
			row, ok := tt.AccessByRole(ui.RoleTreeItem, title+" · 正在执行 · 有未读回复")
			if !ok {
				t.Fatal("running and unread were not both announced")
			}
			text, ok := tt.Find(title)
			if !ok {
				t.Fatal("conversation title missing")
			}
			icon := ui.Rect{X: text.X - 24, Y: text.Y + (text.H-16)/2, W: 16, H: 16}
			dot := ui.Rect{X: row.Bounds.X + row.Bounds.W - 36, Y: row.Bounds.Y + row.Bounds.H/2 - 7, W: 12, H: 14}
			pixels := func(r ui.Rect) []byte {
				var out []byte
				img := tt.Image()
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						v := img.RGBAAt(x, y)
						out = append(out, v.R, v.G, v.B, v.A)
					}
				}
				return out
			}
			unreadIcon, runningDot := pixels(icon), pixels(dot)
			shot(t, tt, fmt.Sprintf("unread-running-dark-%t", dark))
			for range 2 {
				if err := tt.Click("studio-app"); err != nil {
					t.Fatal(err)
				}
			}
			tt.MoveTo(ui.Point{X: 1438, Y: 60})
			if !d.Observations["conversation-spacing"].Unread || d.Selected != "conversation-spacing" {
				t.Fatal("folding acknowledged the reply")
			}
			tt.ClickAt(ui.Point{X: icon.X + icon.W/2, Y: icon.Y + icon.H/2})
			tt.MoveTo(ui.Point{X: 1438, Y: 60})
			observation := d.Observations["conversation-spacing"]
			if observation.Unread || d.Changes != 0 {
				t.Fatal("opening the already-current row did not clear unread independently of navigation")
			}
			readRow, ok := tt.AccessByRole(ui.RoleTreeItem, title+" · 正在执行")
			if !ok || readRow.Bounds != row.Bounds {
				t.Fatal("read update moved or renamed the running session incorrectly")
			}
			if bytes.Equal(unreadIcon, pixels(icon)) || !bytes.Equal(runningDot, pixels(dot)) {
				t.Fatal("unread did not independently change the provider mark while retaining the blue execution dot")
			}
			if d.Nodes[0].Children[0].IconColor != style.Transparent {
				t.Fatal("confirmed read retained the unread override")
			}
			shot(t, tt, fmt.Sprintf("read-running-dark-%t", dark))
			observation.Unread, observation.Tone = true, status.SessionWaiting
			d.Observations["conversation-spacing"] = observation
			d.changed.Notify()
			tt.Frame()
			if !bytes.Equal(unreadIcon, pixels(icon)) || bytes.Equal(runningDot, pixels(dot)) {
				t.Fatal("waiting replaced unread or failed to change primary status")
			}
			shot(t, tt, fmt.Sprintf("unread-waiting-dark-%t", dark))
			tt.Key(0, ui.KeyEnter)
			if o := d.Observations["conversation-spacing"]; o.Unread || o.Tone != status.SessionWaiting {
				t.Fatal("keyboard opening failed to clear unread or erased waiting")
			}
			if err := tt.Click("设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if o := d.Observations["conversation-notes"]; o.Unread || o.Tone != status.SessionIdle {
				t.Fatal("opening idle unread did not restore its idle state")
			}
			d.Observations["conversation-notes"] = projectNavObservation{Tone: status.SessionUnread}
			d.changed.Notify()
			tt.Frame()
			if err := tt.Click("设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if o := d.Observations["conversation-notes"]; o.Unread || o.Tone != status.SessionIdle {
				t.Fatal("explicit unread tone survived read acknowledgement")
			}
		})
	}
}

func TestProjectNavigationFiveRowWindowAndDisclosure(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := newGalleryTester(t, s.View, 1440, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := s.projectNavigation.detail
	exact := func(label string) bool { _, ok := tt.Find(label); return ok }
	more := galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 2})
	if len(d.Nodes[0].Children) != 7 || !exact(more) || exact("整理组件文档") || exact("滚动与性能复核") {
		t.Fatal("initial five-seat projection changed original data or exposed hidden rows")
	}
	control, ok := tt.AccessByRole(ui.RoleTreeItem, more+" · "+galleryText("zh-Hans", "projectNavigationhiddenUnread", map[string]any{"count": 1}))
	if !ok {
		t.Fatal("hidden unread summary is missing from the more control")
	}
	next, ok := tt.AccessByRole(ui.RoleTreeItem, "docs-site")
	if !ok || next.Bounds.Y-control.Bounds.Y-control.Bounds.H != 12 {
		t.Fatalf("expected a 12-DIP gap below the expanded project, last=%+v next=%+v", control.Bounds, next.Bounds)
	}
	if err := tt.Click(more); err != nil {
		t.Fatal(err)
	}
	if !d.ShowAll["project-studio"] || !exact("整理组件文档") || !exact("滚动与性能复核") || d.Selected != "conversation-spacing" || d.Changes != 0 {
		t.Fatal("show more navigated or failed to reveal the original conversations")
	}
	// The last conversation becomes current; closing the window must retain it in seat five.
	if err := tt.Click("滚动与性能复核"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(projectNavigationText("zh-Hans", "less")); err != nil {
		t.Fatal(err)
	}
	if d.Selected != "conversation-performance" || d.ShowAll["project-studio"] || !exact("滚动与性能复核") || exact("发布计划与验收") || exact("整理组件文档") || d.Changes != 1 {
		t.Fatal("the current conversation did not consume one of the original five seats")
	}
	// Moving to a destination outside the window's control remains native keyboard navigation.
	if err := tt.Click("滚动与性能复核"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused(more) {
		t.Fatal("the more command is absent from the tree's keyboard path")
	}
	tt.Key(0, ui.KeyEnter)
	if !d.ShowAll["project-studio"] || d.Changes != 1 {
		t.Fatal("keyboard more command navigated")
	}
	// Hiding an in-progress archive cancels that original attempt.
	r, ok := tt.Find("整理组件文档")
	if !ok {
		t.Fatal("expanded conversation missing")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := tt.Click("归档 · 整理组件文档"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(projectNavigationText("zh-Hans", "less")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if d.Archives["conversation-docs"].Phase() != button.UndoIdle || d.Archived["conversation-docs"] || !d.Observations["conversation-docs"].Unread {
		t.Fatal("collapsing the window submitted a hidden archive or acknowledged its reply")
	}
	// Each project keeps its own disclosure preference; original group closure also persists.
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	if d.Nodes[0].Expanded || exact(more) {
		t.Fatal("the group ignored its original disclosure state")
	}
	first, firstOK := tt.AccessByRole(ui.RoleTreeItem, "studio-app")
	next, nextOK := tt.AccessByRole(ui.RoleTreeItem, "docs-site")
	if !firstOK || !nextOK || next.Bounds.Y-first.Bounds.Y-first.Bounds.H != 6 {
		t.Fatalf("expected a 6-DIP gap between collapsed projects, first=%+v next=%+v", first.Bounds, next.Bounds)
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	if !exact(more) || d.ShowAll["project-studio"] {
		t.Fatal("reopening a project lost its five-row preference")
	}
	// At the boundary, five conversations need no extra control.
	d.Nodes[0].Children = d.Nodes[0].Children[:5]
	d.changed.Notify()
	tt.Frame()
	if exact(more) || exact(projectNavigationText("zh-Hans", "less")) {
		t.Fatal("show-more control remained at exactly five conversations")
	}
}

func TestProjectNavigationMoreMotionAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/dark=%t", width, dark), func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/ProjectNavigation-01")
				d := projectNavigationExample(&s.projectNavigation.detail)
				// Freeze the status painter while testing the finite list transitions.
				for id, o := range d.Observations {
					o.ReduceMotion = true
					d.Observations[id] = o
				}
				tt := newGalleryTester(t, s.View, float32(width), 1100)
				more := galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 2})
				less := projectNavigationText("zh-Hans", "less")
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-closed", width, dark))
				if err := tt.Click(more); err != nil {
					t.Fatal(err)
				}
				tt.Advance(80 * time.Millisecond)
				partial := bytes.Clone(tt.Image().Pix)
				if !tt.FrameRequested() {
					t.Fatal("more appeared without a finite transition")
				}
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-opening", width, dark))
				tt.Advance(250 * time.Millisecond)
				if bytes.Equal(partial, tt.Image().Pix) || tt.FrameRequested() {
					t.Fatal("more did not animate to a settled list")
				}
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-open", width, dark))
				openBounds, ok := tt.Find(less)
				if !ok {
					t.Fatal("missing collapse control on expanded list")
				}
				r, ok := tt.Find("整理组件文档")
				if !ok {
					t.Fatal("expanded archive target missing")
				}
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				if err := tt.Click("归档 · 整理组件文档"); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click(less); err != nil {
					t.Fatal(err)
				}
				if _, ok := tt.Find("整理组件文档"); ok {
					t.Fatal("an exiting conversation remains interactive")
				}
				tt.Advance(80 * time.Millisecond)
				partial = bytes.Clone(tt.Image().Pix)
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-closing", width, dark))
				tt.Advance(250 * time.Millisecond)
				if bytes.Equal(partial, tt.Image().Pix) || tt.FrameRequested() {
					t.Fatal("less did not settle")
				}
				tt.Advance(3 * time.Second)
				if d.Archives["conversation-docs"].Phase() != button.UndoIdle || d.Archived["conversation-docs"] || !d.Observations["conversation-docs"].Unread {
					t.Fatal("an animated exit submitted its hidden archive")
				}
				for range 6 {
					label := more
					if d.ShowAll["project-studio"] {
						label = less
					}
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					tt.Advance(25 * time.Millisecond)
				}
				tt.Advance(300 * time.Millisecond)
				if d.ShowAll["project-studio"] || d.Selected != "conversation-spacing" || d.Changes != 0 || !d.Observations["conversation-docs"].Unread || tt.FrameRequested() {
					t.Fatal("reversing more/less lost state or leaked animation")
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				if err := tt.Click(more); err != nil {
					t.Fatal(err)
				}
				// The control must be in its final position on the click frame.
				// A posted hover update can follow as a new row enters under the pointer.
				if r, ok := tt.Find(less); !ok || r != openBounds {
					t.Fatalf("reduced motion left an intermediate position: got %v, want %v", r, openBounds)
				}
				tt.Frame()
				if r, ok := tt.Find(less); !ok || r != openBounds || tt.FrameRequested() {
					t.Fatal("reduced motion left list transitions running")
				}
			})
		}
	}
}

func TestProjectNavigationScrollClipsInsidePane(t *testing.T) {
	d := newProjectNavigationForm()
	d.ShowAll["project-studio"] = true
	d.Nodes[1].Expanded = true
	for id, o := range d.Observations {
		o.ReduceMotion = true
		d.Observations[id] = o
		d.changed.Notify()
	}
	var paneBox ui.Rect
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Surface), style.Padding(24)).Children(func() {
			d.render(false)
		})
	}, 420, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(200 * time.Millisecond)
	shot(t, tt, "pn01-scroll-0")

	// Scroll partially so the first project row crosses the top border of the 360-DIP pane.
	tt.Scroll(ui.Point{X: 180, Y: 200}, 0, 28)
	tt.Frame()
	shot(t, tt, "pn01-scroll-28")
	if d.scroll.Y() <= 0 {
		t.Fatalf("ProjectNavigation-01 did not scroll: scrollY=%g", d.scroll.Y())
	}
	tt.Scroll(ui.Point{X: 180, Y: 200}, 0, 120)
	tt.Frame()
	shot(t, tt, "pn01-scroll-148")

	// Verify scrolled content stays strictly inside the rounded pane border:
	// neither outside the top/bottom edges nor piercing the 14-DIP rounded corners.
	img := tt.Image()
	bg := img.RGBAAt(4, 4)
	paneBox = ui.Rect{X: 24, Y: 24, W: 340, H: 360}
	for _, corner := range [][2]int{
		{int(paneBox.X) + 1, int(paneBox.Y) + 1},
		{int(paneBox.X+paneBox.W) - 2, int(paneBox.Y) + 1},
		{int(paneBox.X) + 1, int(paneBox.Y+paneBox.H) - 2},
		{int(paneBox.X+paneBox.W) - 2, int(paneBox.Y+paneBox.H) - 2},
	} {
		if got := img.RGBAAt(corner[0], corner[1]); got != bg {
			t.Fatalf("scrolled content pierced rounded corner at (%d,%d): got=%v want=%v", corner[0], corner[1], got, bg)
		}
	}
	for y := 0; y < int(paneBox.Y)-1; y++ {
		for x := int(paneBox.X); x < int(paneBox.X+paneBox.W); x++ {
			if got := img.RGBAAt(x, y); got != bg {
				t.Fatalf("scrolled content leaked above pane top border at (%d,%d): got=%v want=%v", x, y, got, bg)
			}
		}
	}
	for y := int(paneBox.Y + paneBox.H + 1); y < 440; y++ {
		for x := int(paneBox.X); x < int(paneBox.X+paneBox.W); x++ {
			if got := img.RGBAAt(x, y); got != bg {
				t.Fatalf("scrolled content leaked below pane bottom border at (%d,%d): got=%v want=%v", x, y, got, bg)
			}
		}
	}
}

func TestNavWorkbenchWorktreeActionsUseLocalizedCopy(t *testing.T) {
	cases := []struct {
		action sidebar.WorktreeMenuActionID
		key    string
	}{
		{sidebar.WorktreeActionCommit, "ActionCommit"},
		{sidebar.WorktreeActionPublishBranch, "ActionPublish"},
		{sidebar.WorktreeActionPush, "ActionPush"},
		{sidebar.WorktreeActionSyncBase, "ActionSync"},
	}
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, tc := range cases {
			var d navWorkbenchDemo
			d.init(locale)
			proj := d.Projects[0]
			wt := proj.Worktrees[0]
			d.handleWorktreeAction(locale, proj.ID, wt, tc.action)
			wantPrefix := worktreeMenuCopy(locale, tc.key)
			want := fmt.Sprintf("%s · %s", wantPrefix, wt.Branch)
			if strings.Contains(wantPrefix, "menuWorktree") {
				t.Fatalf("locale=%s key=%s resolved to raw key %q", locale, tc.key, wantPrefix)
			}
			if d.LastEvent.Peek() != want {
				t.Fatalf("locale=%s action=%s LastEvent = %q, want %q", locale, tc.action, d.LastEvent.Peek(), want)
			}
		}
	}
}

func TestProjectNavigationSuccessiveArchivesKeepOwnReceipts(t *testing.T) {
	d := newProjectNavigationForm()
	tt := newGalleryTester(t, func() { d.render(false) }, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for _, id := range []string{"conversation-review", "conversation-notes"} {
		label := d.ItemLabels[id]
		row, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing row %q", label)
		}
		tt.MoveTo(ui.Point{X: row.X + 5, Y: row.Y + row.H/2})
		if err := tt.Click(projectNavigationText("zh-Hans", "archive") + " · " + label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(2500 * time.Millisecond)
		if !d.Archived[id] || !tt.HasText(label) {
			t.Fatalf("missing success for %s", id)
		}
		tt.Advance(600 * time.Millisecond)
		if tt.HasText(label) {
			t.Fatalf("settled archive %s remained visible", id)
		}
	}
	if len(d.Nodes[0].Children) != 5 || d.Selected != "conversation-spacing" {
		t.Fatal("receipts changed another row")
	}
}

func TestProjectNavigationExampleGroupSpacing(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		source := projectNavigationUsage(locale, false)
		if strings.Count(source, "GuideGroupGap: 6") != 1 || strings.Contains(source, "style.Margin(6, 0, 0, 0)") {
			t.Fatalf("copied %s project list lost the tree group gap", locale)
		}
		if !strings.Contains(source, "disabled := false") || !strings.Contains(projectNavigationUsage(locale, true), "disabled := true") || !strings.Contains(source, ".Disabled(disabled)") {
			t.Fatalf("copied %s project list lost its disabled setting", locale)
		}
	}
}

func TestProjectNavigationRejectsTransferredPress(t *testing.T) {
	for _, buttonID := range []int{1, 2} {
		t.Run(fmt.Sprint(buttonID), func(t *testing.T) {
			d := newProjectNavigationForm()
			disabled := ui.NewSignal(false)
			tt := newGalleryTester(t, func() {
				ui.Column().Disabled(disabled).Children(func() { d.render(false) })
			}, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			position := func(id string) ui.Point {
				r, ok := tt.Find(d.ItemLabels[id])
				if !ok {
					t.Fatalf("missing target %s", id)
				}
				return r.Center()
			}
			a, b := position("conversation-review"), position("conversation-notes")
			tt.Press(a, 0)
			tt.PressButton(b, buttonID, 1)
			tt.Release(b)
			tt.ReleaseButton(b, buttonID)
			tt.Key(0, ui.KeyEscape)
			if d.Changes != 0 || !d.Observations["conversation-notes"].Unread {
				t.Fatal("transferred release opened a different session")
			}
			tt.Press(b, 0)
			disabled.Set(true)
			tt.Release(b)
			if d.Changes != 0 || !d.Observations["conversation-notes"].Unread {
				t.Fatal("ancestor-disabled release opened a session")
			}
			disabled.Set(false)
			tt.Frame()
			tt.ClickAt(b)
			if d.Selected != "conversation-notes" || d.Changes != 1 || d.Observations["conversation-notes"].Unread {
				t.Fatal("fresh primary press did not recover")
			}
		})
	}
}

func TestProjectNavigationCancelKeepsNextActivation(t *testing.T) {
	for _, event := range []string{"cancel", "middle release", "transferred outside"} {
		t.Run(event, func(t *testing.T) {
			d := newProjectNavigationForm()
			tt := newGalleryTester(t, func() { d.render(false) }, 352, 540, ui.TesterOptions{ReduceMotion: true})
			const id = "conversation-notes"
			r, ok := tt.Find(d.ItemLabels[id])
			if !ok {
				t.Fatal("missing conversation")
			}
			p := r.Center()
			tt.Press(p, 0)
			// Space release takes the direct activation path without sending
			// another key down or pointer press to clear stale rejection.
			tt.KeyPress(0, ui.KeySpace)
			switch event {
			case "cancel":
				tt.CancelPress()
			case "middle release":
				tt.ReleaseButton(p, 2)
			case "transferred outside":
				tt.PressButton(p, 2, 1)
				tt.Release(ui.Point{X: 351, Y: 539})
				tt.ReleaseButton(p, 2)
			}
			if d.Changes != 0 || !d.Observations[id].Unread {
				t.Fatal("a canceled or stolen press opened the row")
			}
			tt.KeyRelease(0, ui.KeySpace)
			if d.Changes != 1 || d.Selected != id || d.Observations[id].Unread {
				t.Fatalf("first direct activation was lost: selection=%q changes=%d", d.Selected, d.Changes)
			}
		})
	}
}

func TestProjectNavigationRowActionsRejectSecondaryHijack(t *testing.T) {
	d := newProjectNavigationForm()
	tt := newGalleryTester(t, func() { d.render(false) }, 352, 540, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")

	other, ok := tt.Find("docs-site")
	if !ok {
		t.Fatal("missing secondary anchor row")
	}
	projectRow, ok := tt.Find("studio-app")
	if !ok {
		t.Fatal("missing project row")
	}
	tt.MoveTo(projectRow.Center())
	newBtn, ok := tt.Find(projectNavigationText("en", "new") + " · studio-app")
	if !ok {
		t.Fatal("missing project new-session row action")
	}
	const unreadID = "conversation-notes"
	convRow, ok := tt.Find(d.ItemLabels[unreadID])
	if !ok {
		t.Fatal("missing unread conversation row")
	}

	for _, secondary := range []int{1, 2} {
		// Hover project row so its inline action is interactive, then primary-press the row
		// and hijack capture onto the row action with a secondary/middle press before primary release.
		tt.MoveTo(projectRow.Center())
		tt.Frame()
		tt.Press(projectRow.Center(), 0)
		tt.PressButton(newBtn.Center(), secondary, 1)
		tt.Release(newBtn.Center())
		tt.ReleaseButton(newBtn.Center(), secondary)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if d.Last != "" {
			t.Fatalf("button %d hijacked project new-session action: last=%q", secondary, d.Last)
		}

		// Primary press elsewhere + secondary/middle press on conversation row + primary release.
		tt.Press(other.Center(), 0)
		tt.PressButton(convRow.Center(), secondary, 1)
		tt.Release(convRow.Center())
		tt.ReleaseButton(convRow.Center(), secondary)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !d.Observations[unreadID].Unread || d.Selected == unreadID {
			t.Fatalf("button %d hijacked conversation mark-read: unread=%v selected=%q", secondary, d.Observations[unreadID].Unread, d.Selected)
		}
	}

	// Normal primary clicks still work cleanly afterwards.
	tt.MoveTo(projectRow.Center())
	tt.Frame()
	tt.ClickAt(newBtn.Center())
	if d.Last != "new · project-studio" {
		t.Fatalf("normal project action click gave last=%q, want new · project-studio", d.Last)
	}
	tt.ClickAt(convRow.Center())
	if d.Observations[unreadID].Unread || d.Selected != unreadID {
		t.Fatalf("normal conversation click did not select/mark-read: unread=%v selected=%q", d.Observations[unreadID].Unread, d.Selected)
	}
}

func TestProjectNavigationCopiedActions(t *testing.T) {
	var demo navWorkbenchDemo
	demo.init("en")
	t.Cleanup(demo.close)
	source := `package input_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCopiedProjectActions(t *testing.T) {
	check := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		tt.Close()
		for _, issues := range [][]string{tt.Untracked(), tt.OwnedWrites(), tt.StoreWrites(), tt.StaticEffects()} {
			if len(issues) > 0 { t.Errorf("binding violation: %s", issues[0]) }
		}
	}
	for _, scenario := range []string{"cancel", "hijack", "folded", "replacement", "visible replacement", "retry", "duplicate", "new trigger", "siblings"} {
		t.Run(scenario, func(t *testing.T) {
			var model struct {
				Nodes []sidebar.SidebarNode
				Observations map[string]sidebar.SessionStatus
				RowMenus map[string]*menu.ActionMenuState
				Archives map[string]*button.UndoButtonState
				Archived map[string]bool
				ShowAll map[string]bool
				Labels map[string]string
			}
			const id = "conversation-review"
			selectedID := id
			home, reads := 0, 0
			requestHome := func() { home++ }
			confirmOriginalRead := func(string) { reads++ }
			navigateOriginalDestination := func(key string) { selectedID = key }
			requestOriginalObject := func(key, action string) { t.Fatalf("unexpected %s on %s", action, key) }
			target := id
			var edited func()
			var receipts []func(error)
			var tickets []uint64
			requestArchive := func(key string, ticket uint64, complete func(error)) {
				if key != target || ticket == 0 || slices.Contains(tickets, ticket) { t.Fatalf("bad request %s %d", key, ticket) }
				tickets = append(tickets, ticket)
				receipts = append(receipts, complete)
			}
			tt := ui.NewTesterWith(func() {
` + projectNavigationUsage("en", false) + `
				edited = changed.Notify
			}, 390, 720, ui.TesterOptions{ReduceMotion: true})
			defer check(t, tt)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil { t.Fatal(err) }
			}
			title := model.Labels[id]
			if scenario == "cancel" {
				r, ok := tt.Find(title)
				if !ok { t.Fatal("no conversation") }
				tt.Press(r.Center(), 0)
				tt.KeyPress(0, ui.KeySpace)
				tt.CancelPress()
				if reads != 0 { t.Fatal("canceled pointer opened conversation") }
				tt.KeyRelease(0, ui.KeySpace)
				if reads != 1 { t.Fatal("lost direct activation after pointer cancel") }
				return
			}
			if scenario == "hijack" {
				other, ok := tt.Find("docs-site")
				if !ok { t.Fatal("no other row") }
				proj, ok := tt.Find("studio-app")
				if !ok { t.Fatal("no project row") }
				conv, ok := tt.Find(title)
				if !ok { t.Fatal("no conversation") }
				tt.MoveTo(proj.Center())
				newBtn, ok := tt.Find("New conversation · studio-app")
				if !ok { t.Fatal("no project action") }
				for _, secondary := range []int{1, 2} {
					tt.MoveTo(proj.Center())
					tt.Frame()
					tt.Press(proj.Center(), 0)
					tt.PressButton(newBtn.Center(), secondary, 1)
					tt.Release(newBtn.Center())
					tt.ReleaseButton(newBtn.Center(), secondary)
					tt.Key(0, ui.KeyEscape)
					tt.Frame()

					tt.Press(other.Center(), 0)
					tt.PressButton(conv.Center(), secondary, 1)
					tt.Release(conv.Center())
					tt.ReleaseButton(conv.Center(), secondary)
					tt.Key(0, ui.KeyEscape)
					tt.Frame()
					if reads != 0 { t.Fatalf("button %d hijacked copied conversation read", secondary) }
				}
				return
			}
			send := func(want int) {
				t.Helper()
				if err := tt.Hover(model.Labels[target]); err != nil { t.Fatal(err) }
				click("Archive · " + model.Labels[target])
				tt.Advance(2500 * time.Millisecond)
				if len(receipts) != want { t.Fatalf("sent %d requests, want %d", len(receipts), want) }
			}
			send(1)
			if scenario == "visible replacement" {
				model.Nodes[0].Children = slices.Clone(model.Nodes[0].Children)
				edited()
				tt.Frame()
				receipts[0](nil)
				if model.Archived[id] || selectedID != id || home != 0 || model.Archives[id].Phase() != button.UndoIdle {
					t.Fatalf("replacement inherited an earlier request: archived=%v phase=%v", model.Archived[id], model.Archives[id].Phase())
				}
				send(2)
				receipts[1](nil)
				tt.Advance(600 * time.Millisecond)
				if !model.Archived[id] || selectedID != "" || home != 1 || tt.HasText(title) {
					t.Fatal("fresh request did not archive the replacement")
				}
				return
			}
			if scenario == "siblings" {
				target = "conversation-spacing"
				send(2)
			}
			click("studio-app")
			if tt.HasText(title) || model.Archives[id].Phase() != button.UndoIdle { t.Fatal("row did not unmount") }
			switch scenario {
			case "siblings":
				receipts[1](nil)
				tt.Frame()
				if !model.Archived[target] || model.Archived[id] || selectedID != id || home != 0 || model.Nodes[0].Children[0].ID != id {
					t.Fatal("first receipt did not compact the original list independently")
				}
				receipts[0](nil)
				click("studio-app")
			case "replacement":
				model.Nodes = slices.Clone(model.Nodes)
				model.Nodes[0].Children = slices.Clone(model.Nodes[0].Children)
				edited()
				tt.Frame()
				receipts[0](nil)
				click("studio-app")
				if model.Archived[id] || selectedID != id || home != 0 || !tt.HasText(title) {
					t.Fatalf("replacement with same ID changed: archived=%v selection=%q home=%d visible=%v", model.Archived[id], selectedID, home, tt.HasText(title))
				}
				return
			case "retry":
				click("studio-app")
				send(2)
				receipts[0](nil)
				if model.Archived[id] || selectedID != id || home != 0 || model.Archives[id].Phase() != button.UndoCommitting {
					t.Fatal("earlier request won over new attempt")
				}
				receipts[1](nil)
				tt.Advance(time.Second)
			case "duplicate":
				receipts[0](errors.New("not accepted"))
				receipts[0](nil)
				click("studio-app")
				if model.Archived[id] || selectedID != id || home != 0 || !tt.HasText(title) {
					t.Fatal("duplicate receipt reversed a failure")
				}
				return
			default:
				if scenario == "new trigger" { model.Archives[id] = new(button.UndoButtonState) }
				receipts[0](nil)
				receipts[0](nil)
				click("studio-app")
			}
			if !model.Archived[id] || selectedID != "" || home != 1 || tt.HasText(title) {
				t.Fatalf("archive not applied exactly once: archived=%v selection=%q home=%d", model.Archived[id], selectedID, home)
			}
		})
	}

	t.Run("workspace", func(t *testing.T) {
		var model struct {
			SelectedID string
			Scroll *ui.ScrollState
			Workspace sidebar.WorkspaceState
			Filter sidebar.WorkspaceFilterState
			Prefs sidebar.WorkspacePrefs
		}
		projects := []sidebar.WorkspaceProject{{
			ID: "project", Label: "Workspace", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{{
				ID: "tree", Branch: "main", Expanded: true, Primary: true,
				Sessions: []sidebar.WorkspaceSession{{ID:"one", Title:"First task"}, {ID:"two", Title:"Second task"}},
			}},
		}}
		visibleProjects := func() []sidebar.WorkspaceProject {
			visible, _ := model.Filter.FilterProjects(projects, model.Prefs)
			return visible
		}
		renderSidebarTopBar := func() {
			sidebar.WorkspaceSectionBar(&model.Filter, projects, sidebar.WorkspaceSectionBarOptions{Prefs:&model.Prefs})
		}
		attachWorktreeHoverAndMenu := func(_ sidebar.WorkspaceProject, w sidebar.WorkspaceWorktree, r ui.Element) {
			sidebar.WorktreeHoverCard(r, sidebar.WorktreeHoverCardOptions{ID:w.ID, Branch:prop.Str(w.Branch)})
		}
		attachSessionHoverAndMenu := func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, r ui.Element) {
			sidebar.SessionHoverCard(r, sidebar.SessionHoverCardOptions{ID:s.ID, Title:prop.Str(s.Title)})
		}
		tt := ui.NewTesterWith(func() {
` + navWorkbenchSource(&demo) + `
		}, 820, 620, ui.TesterOptions{ReduceMotion:true})
		defer check(t, tt)
		selected := func(id, name string) {
			t.Helper()
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleTreeItem && strings.HasPrefix(a.Name, name) && a.Selected && model.SelectedID == id { return }
			}
			t.Errorf("expected selected %q in model and tree, got %q", name, model.SelectedID)
		}
		tt.Key(ui.Alt, ui.Key1)
		selected("one", "First task")
		if err := tt.Click("Second task"); err != nil { t.Fatal(err) }
		selected("two", "Second task")
		r, ok := tt.Find("main")
		if !ok { t.Fatal("missing worktree") }
		tt.ClickCount(r.Center(), 1)
		tt.ClickCount(r.Center(), 2)
		selected("tree", "main")
	})
}
`
	testCopiedUsage(t, source, "TestCopiedProjectActions")
}
