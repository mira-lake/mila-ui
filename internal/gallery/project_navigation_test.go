package gallery

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					idleText = status.SessionStatusText(c, status.SessionIdle)
					offlineText = status.SessionStatusText(c, status.SessionOffline)
					d.render(c, false)
				}, width, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
				d.Observations["conversation-tests"] = status.SessionStatusOptions{Tone: status.SessionOffline}
				tt.Frame()
				offline, ok := tt.AccessByRole(ui.RoleTreeItem, label+" · "+offlineText)
				if !ok || offline.Bounds != row.Bounds || tt.Image().RGBAAt(x, y) != tt.Image().RGBAAt(x, y+6) {
					t.Fatal("released observation retained a hollow dot or changed the row geometry")
				}
				tt.Move(text.X+10, text.Y+text.H/2)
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
			tt := ui.NewTesterWith(func(c *ui.Context) {
				statusLabel = status.SessionStatusText(c, status.SessionWaiting)
				d.render(c, false)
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
			tt.Move(x, y)
			if _, ok := tt.Find(archive); !ok {
				t.Fatal("moving into the tail did not reveal its action")
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, rowName); !ok {
				t.Fatal("row lost its status when the action replaced the dot")
			}
			tt.ClickAt(x, y)
			if d.Archives[id].Phase() != button.UndoPending || d.Selected != "conversation-spacing" || d.Last != "" {
				t.Fatal("tail press did not start archive for the original row without navigating")
			}
			// Reorder the original rows while the undo window is mounted.
			children := d.Nodes[0].Children
			children[1], children[3] = children[3], children[1]
			tt.Frame()
			tt.Move(0, 0)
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
	visible := true
	d.localize("zh-Hans")
	d.ShowAll["project-studio"] = true
	for i := 0; i < 24; i++ {
		id, label := fmt.Sprintf("live-%d", i), fmt.Sprintf("会话 %02d", i)
		d.Nodes[0].Children = append(d.Nodes[0].Children, sidebar.SidebarNode{ID: id, Label: label})
		d.ItemLabels[id] = label
		d.Observations[id] = status.SessionStatusOptions{Tone: status.SessionIdle}
	}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		if visible {
			d.render(c, false)
		}
	}, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Scroll(180, 250, 0, 520)
	beforeScroll := d.Scroll.Y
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
		d.Observations["live-5"] = status.SessionStatusOptions{Tone: tone, Unread: i != 2}
		tt.Frame()
		after, ok := tt.Find("会话 05")
		if !ok || after != anchor || d.Scroll.Y != beforeScroll || d.Selected != "conversation-spacing" {
			t.Fatal("live observations moved the viewport, row or current conversation")
		}
		for j, n := range d.Nodes[0].Children {
			if n.ID != before[j] {
				t.Fatal("live observation reordered conversations")
			}
		}
	}
	visible = false
	tt.Frame()
	visible = true
	tt.Frame()
	after, ok := tt.Find("会话 05")
	if !ok || after != anchor || d.Scroll.Y != beforeScroll {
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
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(tc.route)
			tt := ui.NewTester(s.View, 1280, 900)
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
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := ui.NewTesterWith(s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
		locale, heading, link, copy string
		width                       int
		keyboard                    bool
	}{
		{"zh-Hans", "复用组件", "带前置图标与树线的侧边栏 · Sidebar-09", "复制代码", 1440, false},
		{"en", "Used components", "Connected Sidebar with Leading Icons · Sidebar-09", "Copy code", 390, true},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			const origin = "#components/ProjectNavigation-01?q=ProjectNavigation-01"
			s.RestoreBrowserLocation(origin)
			tt := ui.NewTesterWith(s.View, tc.width, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(tc.locale)
			mustClick(t, tt, "studio-app")
			d := s.projectNavigation.detail
			doc := s.documentState()
			tt.Scroll(float32(tc.width)/2, 790, 0, 320)
			setting, hasSetting := tt.AccessByRole(ui.RoleCheckBox, navCopy(tc.locale, "Disabled"))
			heading, hasHeading := tt.AccessByRole(ui.RoleHeading, tc.heading)
			link, hasLink := tt.AccessByRole(ui.RoleLink, tc.link)
			code, hasCode := tt.Find(tc.copy)
			if !hasSetting || !hasHeading || !hasLink || !hasCode || link.Offscreen || !link.Focusable ||
				setting.Bounds.Y >= heading.Bounds.Y || heading.Bounds.Y >= link.Bounds.Y || link.Bounds.Y >= code.Y {
				t.Fatalf("expected visible reuse link between settings and code: setting=%+v heading=%+v link=%+v code=%+v", setting, heading, link, code)
			}
			offset := doc.Scroll.Y
			if offset <= 0 {
				t.Fatal("detail did not scroll")
			}
			if tc.keyboard {
				tt.ClickAt(setting.Bounds.X+setting.Bounds.W/2, setting.Bounds.Y+setting.Bounds.H/2)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused(tc.link) {
					t.Fatal("Tab from the demo settings did not reach the reuse link")
				}
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.ClickAt(link.Bounds.X+link.Bounds.W/2, link.Bounds.Y+link.Bounds.H/2)
			}
			if s.BrowserLocation() != "#components/Sidebar-09" || !tt.HasText(navCopy(tc.locale, "components")) {
				t.Fatalf("reuse link opened %q", s.BrowserLocation())
			}
			s.BrowserBack()
			tt.Frame()
			if s.BrowserLocation() != origin || s.documentState() != doc || doc.Scroll.Y != offset || s.projectNavigation.detail != d || d.Nodes[0].Expanded {
				t.Fatalf("back lost the source query, scroll or disclosure: route=%q scroll=%g open=%v", s.BrowserLocation(), doc.Scroll.Y, d.Nodes[0].Expanded)
			}
			s.BrowserForward()
			tt.Frame()
			if s.BrowserLocation() != "#components/Sidebar-09" {
				t.Fatal("forward did not reopen the reused component")
			}
		})
	}
}

func TestProjectNavigationArchiveCurrentReturnsHomeAfterAcceptance(t *testing.T) {
	d := newProjectNavigationForm()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		d.render(c, false)
	}, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	label := d.ItemLabels["conversation-spacing"]
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("current conversation missing")
	}
	tt.Move(r.X+10, r.Y+r.H/2)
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
}

func TestProjectNavigationAcceptedArchiveSurvivesFolding(t *testing.T) {
	d := newProjectNavigationForm()
	const id = "conversation-review"
	var waitLabel string
	tt := ui.NewTesterWith(func(c *ui.Context) {
		waitLabel = status.SessionStatusText(c, status.SessionWaiting)
		d.render(c, false)
	}, 352, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	label := d.ItemLabels[id]
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("conversation missing")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
			tt := ui.NewTesterWith(s.View, width, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			d := s.projectNavigation.detail
			if !tt.HasText("studio-app") || !tt.HasText("侧栏留白与层级") {
				t.Fatal("project/conversation composition is absent")
			}
			if r, ok := tt.Find("studio-app"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
			if err := tt.Click("docs-site"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if r, ok := tt.Find("使用指南"); ok {
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
			tt.Frame()
			tt.Move(float32(width)-2, 60)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-rest", width, dark))
			row, _ := tt.AccessByRole(ui.RoleTreeItem, "studio-app")
			tt.Move(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-project-hover", width, dark))
			r, ok := tt.Find("设计记录与整理")
			if !ok {
				t.Fatal("conversation missing after actions")
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			shot(t, tt, fmt.Sprintf("project-list-%d-dark-%t-session-hover", width, dark))
			s.Close()
		}
	}
}

func TestProjectNavigationStatusPaintsWithoutRebuildAndStopsHidden(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 900)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || !tt.FramePending() {
		t.Fatal("the composed running status stopped or rebuilt the view")
	}
	s.RestoreBrowserLocation("#components/Sidebar-07")
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden project list kept requesting frames")
	}
}

func TestProjectNavigationArchiveUndoAndLifecycle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := ui.NewTesterWith(s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	d := s.projectNavigation.detail
	initialCount := len(d.Nodes[0].Children)
	reveal := func() {
		t.Helper()
		r, ok := tt.Find("复核组件交互")
		if !ok {
			t.Fatal("conversation missing")
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
	tt.Move(1438, 60)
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
	tt.Frame()
	tt.Advance(3 * time.Second)
	if state().Phase() != button.UndoIdle || d.Last != "" {
		t.Fatal("disabled archive committed")
	}
	d.Disabled = false
	tt.Frame()
	reveal()
	// Focusing the selected row then moving down uses the native tree keyboard path.
	if err := tt.Click("侧栏留白与层级"); err != nil {
		t.Fatal(err)
	}
	beforeKeyboard := d.Last
	tt.Move(1438, 60)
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
	tt.Advance(2499 * time.Millisecond)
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
			defer s.Close()
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/ProjectNavigation-01")
			tt := ui.NewTesterWith(s.View, 1440, 1000, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						v := tt.Image().RGBAAt(x, y)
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
			tt.Move(1438, 60)
			if !d.Observations["conversation-spacing"].Unread || d.Selected != "conversation-spacing" {
				t.Fatal("folding acknowledged the reply")
			}
			tt.ClickAt(icon.X+icon.W/2, icon.Y+icon.H/2)
			tt.Move(1438, 60)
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
			if d.Nodes[0].Children[0].IconColor != ui.Transparent {
				t.Fatal("confirmed read retained the unread override")
			}
			shot(t, tt, fmt.Sprintf("read-running-dark-%t", dark))
			observation.Unread, observation.Tone = true, status.SessionWaiting
			d.Observations["conversation-spacing"] = observation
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
			d.Observations["conversation-notes"] = status.SessionStatusOptions{Tone: status.SessionUnread}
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
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-01")
	tt := ui.NewTesterWith(s.View, 1440, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
				defer s.Close()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/ProjectNavigation-01")
				d := projectNavigationExample(&s.projectNavigation.detail)
				// Freeze the status painter while testing the finite list transitions.
				for id, o := range d.Observations {
					o.ReduceMotion = true
					d.Observations[id] = o
				}
				tt := ui.NewTester(s.View, width, 1100)
				more := galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 2})
				less := projectNavigationText("zh-Hans", "less")
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-closed", width, dark))
				if err := tt.Click(more); err != nil {
					t.Fatal(err)
				}
				tt.Advance(80 * time.Millisecond)
				partial := bytes.Clone(tt.Image().Pix)
				if !tt.FramePending() {
					t.Fatal("more appeared without a finite transition")
				}
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-opening", width, dark))
				tt.Advance(250 * time.Millisecond)
				if bytes.Equal(partial, tt.Image().Pix) || tt.FramePending() {
					t.Fatal("more did not animate to a settled list")
				}
				shot(t, tt, fmt.Sprintf("more-%d-dark-%t-open", width, dark))
				r, ok := tt.Find("整理组件文档")
				if !ok {
					t.Fatal("expanded archive target missing")
				}
				tt.Move(r.X+r.W/2, r.Y+r.H/2)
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
				if bytes.Equal(partial, tt.Image().Pix) || tt.FramePending() {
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
				if d.ShowAll["project-studio"] || d.Selected != "conversation-spacing" || d.Changes != 0 || !d.Observations["conversation-docs"].Unread || tt.FramePending() {
					t.Fatal("reversing more/less lost state or leaked animation")
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				if err := tt.Click(more); err != nil {
					t.Fatal(err)
				}
				if tt.FramePending() {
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
	}
	var paneBox ui.Rect
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Fill().Background(c.Theme().Surface).Padding(24).Children(func() {
			d.render(c, false)
		})
	}, 420, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(200 * time.Millisecond)
	shot(t, tt, "pn01-scroll-0")

	// Scroll partially so the first project row crosses the top border of the 360-DIP pane.
	tt.Scroll(180, 200, 0, 28)
	tt.Frame()
	shot(t, tt, "pn01-scroll-28")
	if d.Scroll.Y <= 0 {
		t.Fatalf("ProjectNavigation-01 did not scroll: scrollY=%g", d.Scroll.Y)
	}
	tt.Scroll(180, 200, 0, 120)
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
			if d.LastEvent != want {
				t.Fatalf("locale=%s action=%s LastEvent = %q, want %q", locale, tc.action, d.LastEvent, want)
			}
		}
	}
}
