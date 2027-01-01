package gallery

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestProjectNavigationFiveRowWindowAndDisclosure(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Sidebar-10")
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
	// Folding via Show less does not cancel an in-progress archive: it commits and removes the row while folded.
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
	tt.Advance(3200 * time.Millisecond)
	if !d.Archived["conversation-docs"] || len(d.Nodes[0].Children) != 6 || !d.Observations["conversation-docs"].Unread {
		t.Fatalf("folded archive did not commit and remove row: archived=%v children=%d unread=%v",
			d.Archived["conversation-docs"], len(d.Nodes[0].Children), d.Observations["conversation-docs"].Unread)
	}
	moreOne := galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 1})
	// Each project keeps its own disclosure preference; original group closure also persists.
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	if d.Nodes[0].Expanded || exact(moreOne) {
		t.Fatal("the group ignored its original disclosure state")
	}
	first, firstOK := tt.AccessByRole(ui.RoleTreeItem, "studio-app · 需要处理")
	next, nextOK := tt.AccessByRole(ui.RoleTreeItem, "docs-site")
	if !firstOK || !nextOK || next.Bounds.Y-first.Bounds.Y-first.Bounds.H != 6 {
		t.Fatalf("expected a 6-DIP gap between collapsed projects, first=%+v next=%+v", first.Bounds, next.Bounds)
	}
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	if !exact(moreOne) || d.ShowAll["project-studio"] {
		t.Fatal("reopening a project lost its five-row preference")
	}
	// At the boundary, five conversations need no extra control.
	d.Nodes[0].Children = d.Nodes[0].Children[:5]
	d.changed.Notify()
	tt.Frame()
	if exact(moreOne) || exact(projectNavigationText("zh-Hans", "less")) {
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
				s.RestoreBrowserLocation("#components/Sidebar-10")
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
				tt.Advance(3200 * time.Millisecond)
				if !d.Archived["conversation-docs"] || len(d.Nodes[0].Children) != 6 || !d.Observations["conversation-docs"].Unread {
					t.Fatalf("an animated exit did not commit and settle its archive: archived=%v children=%d",
						d.Archived["conversation-docs"], len(d.Nodes[0].Children))
				}
				moreOne := galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 1})
				// Measure the settled six-row open bounds as the reduced-motion baseline.
				if err := tt.Click(moreOne); err != nil {
					t.Fatal(err)
				}
				tt.Advance(300 * time.Millisecond)
				openBounds, ok = tt.Find(less)
				if !ok || tt.FrameRequested() {
					t.Fatal("missing settled collapse control on six-row expanded list")
				}
				if err := tt.Click(less); err != nil {
					t.Fatal(err)
				}
				tt.Advance(300 * time.Millisecond)
				if tt.FrameRequested() {
					t.Fatal("six-row collapse did not settle")
				}
				for range 6 {
					label := moreOne
					if d.ShowAll["project-studio"] {
						label = less
					}
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					tt.Advance(25 * time.Millisecond)
				}
				tt.Advance(300 * time.Millisecond)
				if d.ShowAll["project-studio"] || d.Selected != "conversation-spacing" || d.Changes != 0 || !d.Observations["conversation-notes"].Unread || !d.Observations["conversation-docs"].Unread || tt.FrameRequested() {
					t.Fatal("reversing more/less lost state or leaked animation")
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				if err := tt.Click(moreOne); err != nil {
					t.Fatal(err)
				}
				// The control must be in its final six-row position on the click frame.
				// A posted hover update can follow as a new row enters under the pointer.
				if r, ok := tt.Find(less); !ok || r != openBounds {
					t.Fatalf("reduced motion left an intermediate position: got %v, want %v", r, openBounds)
				}
				tt.Frame()
				if r, ok := tt.Find(less); !ok || r != openBounds || tt.FrameRequested() {
					t.Fatalf("reduced motion left list transitions running: got %v, want %v, frameRequested=%v", r, openBounds, tt.FrameRequested())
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
		t.Fatalf("Sidebar-10 did not scroll: scrollY=%g", d.scroll.Y())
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
	source := compiledExample("Sidebar-10")
	if strings.Count(source, "GuideGroupGap:") != 1 || !strings.Contains(source, "6,") || strings.Contains(source, "style.Margin(6, 0, 0, 0)") {
		t.Fatal("compiled project list lost the tree group gap")
	}
	if !strings.Contains(source, "disabled := false") || !strings.Contains(source, ".Disabled(disabled)") {
		t.Fatal("compiled project list lost its disabled binding")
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
	source := `package input_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	sidebarexamples "github.com/mira-lake/mila-ui/examples/sidebar"
	"github.com/mira-lake/mila-ui/ui/undobutton"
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
			var model sidebarexamples.ProjectNavModel
			const id = "conversation-review"
			selectedID := ui.NewSignal(id)
			home, reads := 0, 0
			requestHome := func() { home++ }
			confirmOriginalRead := func(string) { reads++ }
			navigateOriginalDestination := func(key string) { selectedID.Set(key) }
			requestOriginalObject := func(key, action string) { t.Fatalf("unexpected %s on %s", action, key) }
			target := id
			var receipts []func(error)
			var tickets []uint64
			requestArchive := func(key string, ticket uint64, complete func(error)) {
				if key != target || ticket == 0 || slices.Contains(tickets, ticket) { t.Fatalf("bad request %s %d", key, ticket) }
				tickets = append(tickets, ticket)
				receipts = append(receipts, complete)
			}
			tt := ui.NewTesterWith(func() {
				model.WatchArchives()
` + compiledExample("Sidebar-10") + `
			}, 390, 720, ui.TesterOptions{ReduceMotion: true})
			defer check(t, tt)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil { t.Fatal(err) }
			}
			contains := func(id string) bool {
				for _, p := range model.Nodes {
					for _, n := range p.Children {
						if n.ID == id { return true }
					}
				}
				return false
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
				nextNodes := slices.Clone(model.Nodes)
				nextNodes[0].Children = slices.Clone(model.Nodes[0].Children)
				model.ReplaceSource(nextNodes)
				tt.Frame()
				receipts[0](nil)
				if selectedID.Peek() != id || home != 0 || model.ArchiveState(id).Phase() != undobutton.Idle {
					t.Fatalf("replacement inherited an earlier request: phase=%v", model.ArchiveState(id).Phase())
				}
				send(2)
				receipts[1](nil)
				tt.Advance(600 * time.Millisecond)
				if contains(id) || model.Archives[id] != nil || selectedID.Peek() != "" || home != 1 || tt.HasText(title) {
					t.Fatal("fresh request did not archive and clean up the replacement")
				}
				return
			}
			if scenario == "siblings" {
				target = "conversation-spacing"
				send(2)
			}
			click("studio-app")
			if tt.HasText(title) || model.ArchiveState(id).Phase() != undobutton.Committing { t.Fatal("folded row lost its committing state") }
			switch scenario {
			case "siblings":
				receipts[1](nil)
				tt.Advance(650 * time.Millisecond)
				if contains(target) || model.Archives[target] != nil || model.ArchiveState(id).Phase() != undobutton.Committing || selectedID.Peek() != id || home != 0 || model.Nodes[0].Children[0].ID != id {
					t.Fatal("first receipt did not compact the original list independently")
				}
				receipts[0](nil)
				tt.Advance(650 * time.Millisecond)
				click("studio-app")
			case "replacement":
				nextNodes := slices.Clone(model.Nodes)
				nextNodes[0].Children = slices.Clone(model.Nodes[0].Children)
				model.ReplaceSource(nextNodes)
				tt.Frame()
				receipts[0](nil)
				click("studio-app")
				if selectedID.Peek() != id || home != 0 || !tt.HasText(title) || model.ArchiveState(id).Phase() != undobutton.Idle {
					t.Fatalf("replacement with same ID changed: selection=%q home=%d visible=%v phase=%v", selectedID.Peek(), home, tt.HasText(title), model.ArchiveState(id).Phase())
				}
				return
			case "retry":
				receipts[0](errors.New("temporary failure"))
				click("studio-app")
				if err := tt.Hover(model.Labels[target]); err != nil { t.Fatal(err) }
				click("失败，重试")
				tt.Advance(2500 * time.Millisecond)
				if len(receipts) != 2 { t.Fatalf("retry sent %d requests, want 2", len(receipts)) }
				receipts[0](nil)
				if selectedID.Peek() != id || home != 0 || model.ArchiveState(id).Phase() != undobutton.Committing {
					t.Fatal("earlier request won over new attempt")
				}
				receipts[1](nil)
				tt.Advance(time.Second)
			case "duplicate":
				receipts[0](errors.New("not accepted"))
				receipts[0](nil)
				click("studio-app")
				if model.ArchiveState(id).Phase() != undobutton.Failed || selectedID.Peek() != id || home != 0 || !tt.HasText(title) {
					t.Fatal("duplicate receipt reversed a failure")
				}
				return
			default:
				if scenario == "new trigger" {
					click("studio-app")
					if !tt.HasText(title) || model.ArchiveState(id).Phase() != undobutton.Committing {
						t.Fatal("replacement trigger did not reconnect to the pending request")
					}
					click("studio-app")
				}
				receipts[0](nil)
				receipts[0](nil)
				tt.Advance(650 * time.Millisecond)
				click("studio-app")
			}
			if contains(id) || model.Archives[id] != nil || selectedID.Peek() != "" || home != 1 || tt.HasText(title) {
				t.Fatalf("archive not applied and cleaned up exactly once: contains=%v retained=%v selection=%q home=%d", contains(id), model.Archives[id] != nil, selectedID.Peek(), home)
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
` + compiledExample("WorkspaceTree-01") + `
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

func TestProjectNavigationArchiveKeyboardFocus(t *testing.T) {
	d := newProjectNavigationForm()
	tt := newGalleryTester(t, func() { d.render(false) }, 352, 540, reducedMotionTesterOptions)
	mustClick(t, tt, d.ItemLabels["conversation-notes"])
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(2500 * time.Millisecond)
	tt.Advance(600 * time.Millisecond)
	if !d.Archived["conversation-review"] {
		t.Fatal("archive was not committed")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused(d.ItemLabels["conversation-tests"]) {
		t.Fatal("arrow navigation lost after archive")
	}
}

func TestProjectNavigationPointerUndoRestoresStatus(t *testing.T) {
	d := newProjectNavigationForm()
	tt := newGalleryTester(t, func() { d.render(false) }, 352, 540, reducedMotionTesterOptions)
	label := d.ItemLabels["conversation-review"]
	row, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing row")
	}
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	pixels := func() []byte { return bytes.Clone(galleryRegionPixels(tt, 280, int(row.Y), 345, int(row.Y+row.H))) }
	before := pixels()
	tt.MoveTo(row.Center())
	mustClick(t, tt, projectNavigationText("zh-Hans", "archive")+" · "+label)
	tt.Advance(time.Second)
	mustClick(t, tt, projectNavigationText("zh-Hans", "undo")+" · "+label)
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	if !bytes.Equal(before, pixels()) {
		t.Fatal("undo left an action over the status dot")
	}
}

func TestProjectNavigationArchiveFocusBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name  string
		index int
		back  bool
		want  string
	}{
		{"last before more", 4, false, "conversation-tests"},
		{"return to row", 1, true, "conversation-notes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newProjectNavigationForm()
			d.Nodes[0].Children = d.Nodes[0].Children[:6]
			tt := newGalleryTester(t, func() { d.render(false) }, 352, 540, reducedMotionTesterOptions)
			id := d.Nodes[0].Children[tc.index].ID
			if err := tt.Focus(d.ItemLabels[id]); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if tc.back {
				tt.Key(ui.Shift, ui.KeyTab)
				if !tt.Focused(d.ItemLabels[id]) {
					t.Fatal("did not return to row")
				}
			}
			tt.Advance(2500 * time.Millisecond)
			tt.Advance(600 * time.Millisecond)
			if !d.Archived[id] {
				t.Fatal("not archived")
			}
			if !tt.Focused(d.ItemLabels[tc.want]) {
				t.Fatalf("focus did not move to %s", tc.want)
			}
		})
	}
}

func TestProjectNavigationCollapsedStatusBeyondWindow(t *testing.T) {
	d := newProjectNavigationForm()
	d.Nodes[0].Expanded = false
	for _, n := range d.Nodes[0].Children[:5] {
		d.Observations[n.ID] = projectNavObservation{Tone: session.Idle}
	}
	tt := newGalleryTester(t, func() { d.render(false) }, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	check := func(want string) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, want); !ok {
			t.Errorf("missing project %q", want)
		}
	}
	check("studio-app · 需要处理")
	d.Archived["conversation-docs"] = true
	d.changed.Notify()
	tt.Frame()
	check("studio-app · 运行中")
	d.Observations["conversation-performance"] = projectNavObservation{Tone: session.Unread}
	d.changed.Notify()
	tt.Frame()
	check("studio-app · 有未读回复")
	if err := tt.Click("studio-app"); err != nil {
		t.Fatal(err)
	}
	check("studio-app")
}

func TestProjectNavigationCollapsedDotYieldsToAction(t *testing.T) {
	d := newProjectNavigationForm()
	d.Nodes[0].Expanded = false
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := newGalleryTester(t, func() { ui.Current().SetTheme(app.Theme); d.render(false) }, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "studio-app · 需要处理")
	if !ok {
		t.Fatal("missing folded project")
	}
	x, y := int(row.Bounds.X+row.Bounds.W-16-projectNavigationActionWidth/2), int(row.Bounds.Center().Y)
	check := func(wantDot bool) {
		t.Helper()
		tt.Frame()
		c := tt.Image().RGBAAt(x, y)
		ink := app.Tokens().Status.Warning.Mark
		if got := c.R == ink.R && c.G == ink.G && c.B == ink.B; got != wantDot {
			t.Errorf("tail pixel %v, want dot=%v", c, wantDot)
		}
	}
	check(true)
	made := tt.Stats().Made
	tt.MoveTo(row.Bounds.Center())
	check(false)
	tt.MoveTo(ui.Point{})
	check(true)
	if got := tt.Stats().Made - made; got != 0 {
		t.Errorf("hover remounted %d elements", got)
	}
	if err := tt.Click("docs-site"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{})
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("studio-app") {
		t.Fatal("keyboard focus missed project")
	}
	check(false)
	tt.Key(0, ui.KeyDown)
	check(true)
}
