package sidebar_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func BenchmarkNavigationUpdate(b *testing.B) {
	for _, guides := range []bool{false, true} {
		nodes := makeLongSidebarNodes(1, 100, []bool{true})
		for i := range nodes[0].Children {
			n := &nodes[0].Children[i]
			n.TrailingBadge = &badge.Item{Count: 5}
			n.Status = "Active"
		}
		selected := ui.NewSignal("item-0-0")
		scroll := ui.NewScrollState()
		view := func() {
			sidebar.Sidebar(nil, nodes, sidebar.Options{SelectedID: selected.Get, TreeGuides: guides, Scroll: scroll}).Style(s.Width(320), s.Height(400))
		}
		b.Run(fmt.Sprintf("guides=%t", guides), func(b *testing.B) {
			for _, op := range []string{"mount", "select", "scroll"} {
				b.Run(op, func(b *testing.B) {
					show := ui.NewSignal(op != "mount")
					tt := testkit.New(b, func() { ui.Show(show.Get, view) }, testkit.WithReduceMotion(true)).Tester
					tt.Frame()
					tt.Frame()
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						switch op {
						case "mount":
							show.Set(true)
							tt.Frame()
							show.Set(false)
						case "select":
							selected.Set([]string{"item-0-1", "item-0-0"}[i%2])
						case "scroll":
							scroll.ScrollTo(0, float32(i%2+1)*200)
						}
						tt.Frame()
					}
				})
			}
		})
	}
	b.Run("closedMenu", func(b *testing.B) {
		q := ui.NewSignal(0)
		var state menu.ActionMenuState
		tt := testkit.New(b, func() {
			sidebar.SessionActionMenu(&state, sidebar.SessionMenuOptions{ObjectID: "s", CommandMode: true, QueueCommand: func() string { q.Get(); return "Queue" }}, ui.Element{})
		}).Tester
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			q.Set(i + 1)
			tt.Frame()
		}
	})
}

func BenchmarkNavigationCard(b *testing.B) {
	tone := ui.NewSignal(session.Idle)
	tt := testkit.New(b, func() {
		sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{Title: prop.Str("Session"), Status: func() sidebar.SessionStatus { return sidebar.SessionStatus{Tone: tone.Get()} }, OnOpenFamily: func() {}})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tone.Set([]session.Tone{session.Running, session.Idle}[i%2])
		tt.Frame()
	}
}

func BenchmarkNavigationChrome(b *testing.B) {
	show := ui.NewSignal(false)
	tt := testkit.New(b, func() {
		ui.Show(show.Get, func() {
			sidebar.Header(sidebar.HeaderOptions{HideBottomBorder: true})
			sidebar.Footer(sidebar.FooterOptions{HideTopDivider: true})
		})
	}).Tester
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		show.Set(true)
		tt.Frame()
		show.Set(false)
		tt.Frame()
	}
}
