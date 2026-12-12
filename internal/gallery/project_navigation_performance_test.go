package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The ordinary fixture has two projects and eight conversations, five visible.
func BenchmarkProjectNavigation(b *testing.B) {
	for _, host := range []bool{false, true} {
		name := "control"
		if host {
			name = "detail"
		}
		b.Run(name, func(b *testing.B) {
			d := newProjectNavigationForm()
			s := New()
			b.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/project-session-navigation")
			view := func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(true))
				d.render(false)
			}
			w, h := 352, 540
			if host {
				view = s.View
				w, h = 1280, 900
			}
			tt := newGalleryTester(b, view, float32(w), float32(h), ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

// Paint-driven running marks may repaint, but must not rebuild the host.
func TestProjectNavigationIdleBuilds(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/project-session-navigation")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 900)
	tt.Advance(time.Second)
	before := builds
	work := tt.Stats()
	tt.Advance(2 * time.Second)
	if after := tt.Stats(); builds != before || after.Made != work.Made || after.Measured != work.Measured || after.Painted <= work.Painted {
		t.Fatalf("running status must repaint without remounting or measuring: before=%+v after=%+v builds=%d -> %d", work, after, before, builds)
	}
	t.Logf("visible running marks: %d additional builds over 2s", builds-before)
	d := s.projectNavigation.detail
	for id, o := range d.Observations {
		o.ReduceMotion = true
		d.Observations[id] = o
	}
	d.changed.Notify()
	tt.Frame()
	for _, label := range []string{"studio-app", "studio-app", galleryText("zh-Hans", "projectNavigationmore", map[string]any{"count": 2}), projectNavigationText("zh-Hans", "less")} {
		start := builds
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("%s did not settle", label)
		}
		t.Logf("%s: %d builds through 350ms transition", label, builds-start)
	}
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("finite transition kept building")
	}
	s.RestoreBrowserLocation("#components/" + holdMenuID)
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatal("hidden navigation rebuilt host or retained scheduled work")
	}
}

func TestProjectNavigationSearchRetainsOriginalIndex(t *testing.T) {
	var d navWorkbenchDemo
	t.Cleanup(d.close)
	var post func(func())
	var current *navObjects
	builds := 0
	tt := newGalleryTester(t, func() {
		post = ui.Current().Post
		renderNavWorkbenchPane(&d, nil, false)
		index := ui.NewMemo(func() *navObjects {
			builds++
			return d.navObjects()
		})
		ui.Watch(index.Get, func(v, _ *navObjects) { current = v })
	}, 900, 700, ui.TesterOptions{ReduceMotion: true})
	const locale = "zh-Hans"
	if builds != 1 || current == nil {
		t.Fatalf("initial index builds = %d", builds)
	}
	if err := tt.Click(navWorkbenchCopy(locale, "TopSearchAction")); err != nil {
		t.Fatal(err)
	}
	query := ""
	for _, ch := range "session-nav" {
		tt.Type(string(ch))
		query += string(ch)
		if d.Filter.SearchQuery != query || !tt.HasText("feat/session-nav") {
			t.Fatalf("lost search input or matching row for %q: got %q", query, d.Filter.SearchQuery)
		}
	}
	tt.Key(0, ui.KeyEscape)
	if d.Filter.SearchOpen || d.Filter.SearchQuery != "" {
		t.Fatal("search did not close")
	}
	if err := tt.Click(navWorkbenchCopy(locale, "SessAudit")); err != nil {
		t.Fatal(err)
	}
	const id = "wb-sess-audit"
	if d.SelectedID != id || current.sessions[id].Status.Unread {
		t.Fatal("selection did not update original session")
	}
	if builds != 1 {
		t.Fatalf("search and read receipt rebuilt unchanged index: %d builds", builds)
	}

	previous := current.sessions[id]
	post(func() { d.createSessionInTarget(locale, d.Projects[0].ID, d.Projects[0].Worktrees[0].ID) })
	tt.Frame()
	rows := d.Projects[0].Worktrees[0].Sessions
	if builds != 2 || current.sessions[id] != &rows[1] || current.sessions[id] == previous || current.sessions[rows[0].ID] != &rows[0] {
		t.Fatalf("index missed replacement slice: %d builds", builds)
	}
	post(func() { rows[1].Title = "Revised checklist"; d.Filter.Invalidate() })
	tt.Frame()
	if err := tt.Hover(rows[1].Title); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleDialog, rows[1].Title); !ok || builds != 2 {
		t.Fatalf("hover lost the updated session or reindexed: %d builds", builds)
	}
	if err := tt.Click(projectNavigationText(locale, "archive") + " · " + rows[1].Title); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 880, Y: 680})
	tt.Advance(2500 * time.Millisecond)
	if !rows[1].Exiting || previous.Exiting || builds != 2 {
		t.Fatalf("archive updated a stale row or reindexed early: %d builds", builds)
	}
	tt.Advance(600 * time.Millisecond)
	if current.sessions[id] != nil || builds != 3 {
		t.Fatalf("settled archive retained its row: %d builds", builds)
	}
	post(func() { d.reset(locale) })
	tt.Frame()
	if builds != 4 || current.sessions[id] != &d.Projects[0].Worktrees[0].Sessions[0] {
		t.Fatalf("reset retained a previous source: %d builds", builds)
	}
}
