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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/modelpicker"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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
			index := slices.IndexFunc(providers, func(p modelpicker.Provider) bool { return p.ID == providerID })
			if index < 0 || conversation.Icon != providers[index].Icon {
				t.Errorf("%s does not use the %s icon from ModelSelector", conversation.ID, providerID)
			}
		}
	}
	code := compiledExample("Sidebar-10")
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
					idleText = session.StatusText(session.Idle)
					offlineText = session.StatusText(session.Offline)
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
				d.Observations["conversation-tests"] = projectNavObservation{Tone: session.Offline}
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
				statusLabel = session.StatusText(session.Waiting)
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
			if d.Archives[id].Phase() != undobutton.Pending || d.Selected != "conversation-spacing" || d.Last != "" {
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
		d.Observations[id] = projectNavObservation{Tone: session.Idle}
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
	for i, tone := range []session.Tone{session.Running, session.Waiting, session.Idle} {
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
		{"#components/Sidebar-10", [3]int{8, 0, 0}},
		{"#components/module/projects-sessions", [3]int{0, 8, 0}},
		{"#components?q=Sidebar-10", [3]int{0, 0, 8}},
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
	s.RestoreBrowserLocation("#components/Sidebar-10")
	tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	mustClick(t, tt, projectNavigationText("en", "conversation-review"))
	mustClick(t, tt, galleryText("en", "projectNavigationmore", map[string]any{"count": 2}))
	s.RestoreBrowserLocation("#components/module/projects-sessions")
	tt.Frame()
	mustClick(t, tt, projectNavigationText("en", "conversation-notes"))

	s.RestoreBrowserLocation("#components?q=Sidebar-10")
	tt.Frame()
	mustClick(t, tt, "studio-app")
	s.RestoreBrowserLocation("#components/Sidebar-10")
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
			const origin = "#components/Sidebar-10?q=Sidebar-10"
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
		waitLabel = session.StatusText(session.Waiting)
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
	if d.Archives[id].Phase() != undobutton.Succeeded || !tt.HasText(label) {
		t.Fatal("expected the accepted archive to show its success feedback")
	}
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, label+" · "+waitLabel); !ok || !row.Disabled {
		t.Fatal("archived destination should be unavailable during its visible feedback")
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	// Success feedback settles even while the project is folded, removing the row before re-expanding.
	tt.Advance(650 * time.Millisecond)
	if slices.ContainsFunc(d.Nodes[0].Children, func(n sidebar.SidebarNode) bool { return n.ID == id }) {
		t.Fatal("settled archive was not removed while project remained folded")
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText(label) || slices.ContainsFunc(d.Nodes[0].Children, func(n sidebar.SidebarNode) bool { return n.ID == id }) {
		t.Fatal("re-expanding restored an already archived conversation")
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
			s.RestoreBrowserLocation("#components/Sidebar-10")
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
			if d.Archives["conversation-notes"].Phase() != undobutton.Pending || d.Last != "new · project-studio" || d.Selected != "conversation-spacing" || !d.Observations["conversation-notes"].Unread {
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
			if d.Archives["conversation-guide"].Phase() != undobutton.Pending || d.Selected != "conversation-spacing" {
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
	s.RestoreBrowserLocation("#components/Sidebar-10")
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
	s.RestoreBrowserLocation("#components/Sidebar-10")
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
	state := func() *undobutton.State { return d.Archives["conversation-review"] }
	start()
	tt.MoveTo(ui.Point{X: 1438, Y: 60})
	tt.Advance(time.Second)
	if state().Phase() != undobutton.Pending || d.Last != "" {
		t.Fatal("pointer leave canceled or committed the undo window")
	}
	shot(t, tt, "archive-pending-outside")
	if err := tt.Click("撤销归档 · 复核组件交互"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(3 * time.Second)
	if state().Phase() != undobutton.Idle || d.Last != "" || d.Selected != "conversation-spacing" {
		t.Fatal("undo committed or changed navigation")
	}
	// Collapsing the project while Pending does not cancel; it commits and removes the row while folded.
	start()
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2500 * time.Millisecond)
	if !d.Archived["conversation-review"] || d.Last != "archive · conversation-review" {
		t.Fatalf("collapsed project did not commit its pending archive: archived=%v last=%q", d.Archived["conversation-review"], d.Last)
	}
	tt.Advance(700 * time.Millisecond)
	if len(d.Nodes[0].Children) != initialCount-1 {
		t.Fatalf("collapsed archive did not remove row before re-expanding: children=%d want=%d", len(d.Nodes[0].Children), initialCount-1)
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	if _, shown := tt.Find("复核组件交互"); shown {
		t.Fatal("archived row reappeared after expanding project")
	}

	// Reset and verify disabling the list does not cancel a started countdown.
	if err := tt.Click(navSettingsCopy("zh-Hans", "Reset")); err != nil {
		t.Fatal(err)
	}
	start()
	d.Disabled = true
	d.changed.Notify()
	tt.Frame()
	tt.Advance(3200 * time.Millisecond)
	if !d.Archived["conversation-review"] || len(d.Nodes[0].Children) != initialCount-1 {
		t.Fatalf("disabled list canceled started archive: archived=%v children=%d", d.Archived["conversation-review"], len(d.Nodes[0].Children))
	}
	d.Disabled = false
	d.changed.Notify()
	tt.Frame()
	if err := tt.Click(navSettingsCopy("zh-Hans", "Reset")); err != nil {
		t.Fatal(err)
	}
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
	if state().Phase() != undobutton.Pending {
		t.Fatal("keyboard did not start archive")
	}
	// Escape no longer cancels; second activation cancels.
	tt.Key(0, ui.KeyEscape)
	if state().Phase() != undobutton.Pending {
		t.Fatal("Escape canceled keyboard archive")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(3 * time.Second)
	if state().Phase() != undobutton.Idle || d.Last != beforeKeyboard || d.Selected != "conversation-spacing" {
		t.Fatal("keyboard second-activation undo committed or navigated")
	}
	start()
	// Click and Advance each include a 16 ms tester frame.
	tt.Advance(2499*time.Millisecond - 2*projectTestFrame)
	if state().Phase() != undobutton.Pending || d.Last != beforeKeyboard {
		t.Fatal("archive submitted early")
	}
	tt.Advance(time.Millisecond)
	if state().Phase() != undobutton.Succeeded || d.Last != "archive · conversation-review" || !tt.HasText("复核组件交互") {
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
	if err := tt.Click(navSettingsCopy("zh-Hans", "Reset")); err != nil {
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
			s.RestoreBrowserLocation("#components/Sidebar-10")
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
			observation.Unread, observation.Tone = true, session.Waiting
			d.Observations["conversation-spacing"] = observation
			d.changed.Notify()
			tt.Frame()
			if !bytes.Equal(unreadIcon, pixels(icon)) || bytes.Equal(runningDot, pixels(dot)) {
				t.Fatal("waiting replaced unread or failed to change primary status")
			}
			shot(t, tt, fmt.Sprintf("unread-waiting-dark-%t", dark))
			tt.Key(0, ui.KeyEnter)
			if o := d.Observations["conversation-spacing"]; o.Unread || o.Tone != session.Waiting {
				t.Fatal("keyboard opening failed to clear unread or erased waiting")
			}
			if err := tt.Click("设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if o := d.Observations["conversation-notes"]; o.Unread || o.Tone != session.Idle {
				t.Fatal("opening idle unread did not restore its idle state")
			}
			d.Observations["conversation-notes"] = projectNavObservation{Tone: session.Unread}
			d.changed.Notify()
			tt.Frame()
			if err := tt.Click("设计记录与整理"); err != nil {
				t.Fatal(err)
			}
			if o := d.Observations["conversation-notes"]; o.Unread || o.Tone != session.Idle {
				t.Fatal("explicit unread tone survived read acknowledgement")
			}
		})
	}
}

func TestProjectNavigationRowElementsSettingsMatchPreviewOrder(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Session-03")
			tt := newGalleryTester(t, s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			shellBadgeLabel := i18n.TextFor(locale, "sessionShellCount", map[string]any{"count": 1})
			workerBadgeLabel := i18n.TextFor(locale, "sessionWorkersActive", map[string]any{"count": 3})
			runningBadgeLabel := i18n.TextFor(locale, "sessionRunningCount", map[string]any{"count": 1})
			shellBadge, okSB := tt.AccessByRole(ui.RoleGroup, shellBadgeLabel)
			workerBadge, okWB := tt.AccessByRole(ui.RoleGroup, workerBadgeLabel)
			runningBadge, okRB := tt.AccessByRole(ui.RoleGroup, runningBadgeLabel)
			if !okSB || !okWB || !okRB {
				t.Fatalf("missing preview badges: shell=%v worker=%v running=%v", okSB, okWB, okRB)
			}
			if !(shellBadge.Bounds.X < workerBadge.Bounds.X && workerBadge.Bounds.X < runningBadge.Bounds.X) {
				t.Fatalf("preview badge order unexpected: shell=%.1f worker=%.1f running=%.1f",
					shellBadge.Bounds.X, workerBadge.Bounds.X, runningBadge.Bounds.X)
			}

			shellsPicker, okS := tt.AccessByRole(ui.RolePopUpButton, navRowsCopy(locale, "ShellsLabel"))
			workersPicker, okW := tt.AccessByRole(ui.RolePopUpButton, navRowsCopy(locale, "WorkersLabel"))
			runningPicker, okR := tt.AccessByRole(ui.RolePopUpButton, navRowsCopy(locale, "RunningLabel"))
			if !okS || !okW || !okR {
				t.Fatalf("missing count pickers: shells=%v workers=%v running=%v", okS, okW, okR)
			}
			if !(shellsPicker.Bounds.X < workersPicker.Bounds.X && workersPicker.Bounds.X < runningPicker.Bounds.X) {
				t.Fatalf("settings picker order does not match preview (want shells < workers < running): shells=%.1f workers=%.1f running=%.1f",
					shellsPicker.Bounds.X, workersPicker.Bounds.X, runningPicker.Bounds.X)
			}
			if math.Abs(float64(shellsPicker.Bounds.Y-workersPicker.Bounds.Y)) > 1 || math.Abs(float64(workersPicker.Bounds.Y-runningPicker.Bounds.Y)) > 1 {
				t.Fatalf("settings pickers did not stay on one horizontal row: shellsY=%.1f workersY=%.1f runningY=%.1f",
					shellsPicker.Bounds.Y, workersPicker.Bounds.Y, runningPicker.Bounds.Y)
			}

			shellsCaption, okSC := tt.Find(navRowsCopy(locale, "ShellsLabel"))
			workersCaption, okWC := tt.Find(navRowsCopy(locale, "WorkersLabel"))
			runningCaption, okRC := tt.Find(navRowsCopy(locale, "RunningLabel"))
			if !okSC || !okWC || !okRC || shellsCaption.Y+shellsCaption.H > shellsPicker.Bounds.Y || workersCaption.Y+workersCaption.H > workersPicker.Bounds.Y || runningCaption.Y+runningCaption.H > runningPicker.Bounds.Y {
				t.Fatalf("missing picker captions: shells=%v workers=%v running=%v", okSC, okWC, okRC)
			}
			if !(shellsCaption.X < workersCaption.X && workersCaption.X < runningCaption.X) {
				t.Fatalf("picker caption order wrong: shells=%.1f workers=%.1f running=%.1f", shellsCaption.X, workersCaption.X, runningCaption.X)
			}

			// Verify real interaction on the reordered pickers updates the corresponding counts.
			tt.ClickAt(shellsPicker.Bounds.Center())
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if s.NavRows.Form.Shells.Peek() != "2" {
				t.Fatalf("shells picker = %q, want 2", s.NavRows.Form.Shells.Peek())
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, i18n.TextFor(locale, "sessionShellCount", map[string]any{"count": 2})); !ok {
				t.Fatal("updated shells count did not reflect in preview badge")
			}
			tt.ClickAt(runningPicker.Bounds.Center())
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if s.NavRows.Form.Running.Peek() != "2" {
				t.Fatalf("running picker = %q, want 2", s.NavRows.Form.Running.Peek())
			}
			if _, ok := tt.AccessByRole(ui.RoleGroup, i18n.TextFor(locale, "sessionRunningCount", map[string]any{"count": 2})); !ok {
				t.Fatal("updated running count did not reflect in preview badge")
			}
			mustClick(t, tt, navSettingsCopy(locale, "Reset"))
			if s.NavRows.Form.Shells.Peek() != "1" || s.NavRows.Form.Workers.Peek() != "3" || s.NavRows.Form.Running.Peek() != "1" {
				t.Fatalf("reset did not restore counts: shells=%q workers=%q running=%q",
					s.NavRows.Form.Shells.Peek(), s.NavRows.Form.Workers.Peek(), s.NavRows.Form.Running.Peek())
			}
		})
	}
}
