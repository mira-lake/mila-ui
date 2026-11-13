package status_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
	"time"
)

func TestSessionStatusNamesGeometryAndIndependentUnread(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, locale := range []string{"zh-Hans", "en"} {
			tone, unread := status.SessionRunning, false
			label := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Row(c).Padding(12).Gap(12).AlignItems(ui.Center).Children(func() {
					status.SessionProgramTag(c, "Codex", unread)
					label = status.SessionStatusText(c, tone)
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Unread: unread, ReduceMotion: true})
				})
			}, 240, 80)
			tt.SetLocale(locale)
			var slot ui.Rect
			images := map[status.SessionTone][]byte{}
			for _, next := range []status.SessionTone{status.SessionRunning, status.SessionWaiting, status.SessionInterrupting, status.SessionAgents, status.SessionUnread, status.SessionIdle, status.SessionOffline, status.SessionError, status.SessionUnknown, "", "future"} {
				tone = next
				tt.Frame()
				info, ok := tt.AccessByRole(ui.RoleStatus, label)
				if !ok || info.Focusable || info.Bounds.W != 12 || info.Bounds.H != 14 {
					t.Fatalf("lost readable noninteractive status %q: %+v", next, info)
				}
				if slot.W == 0 {
					slot = info.Bounds
				} else if info.Bounds != slot {
					t.Fatal("a status change moved the marker slot")
				}
				images[next] = sessionStatusPixels(tt, slot)
			}
			if bytes.Equal(images[status.SessionUnknown], images[status.SessionOffline]) || bytes.Equal(images[status.SessionWaiting], images[status.SessionInterrupting]) {
				t.Fatal("unknown/released or waiting/interrupt-pending lost their static shape distinction")
			}
			if !bytes.Equal(images[""], images[status.SessionUnknown]) || !bytes.Equal(images["future"], images[status.SessionUnknown]) {
				t.Fatal("an absent or unsupported observation became known idle")
			}
			tone = status.SessionRunning
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			unread = true
			tt.Frame()
			if !bytes.Equal(images[status.SessionRunning], sessionStatusPixels(tt, slot)) || bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("unread replaced the running dot or failed to change the independent program tag")
			}
			if tone != status.SessionRunning || !unread {
				t.Fatal("rendering altered the host observations")
			}
		}
	}
}

func sessionStatusPixels(tt *ui.Tester, r ui.Rect) []byte {
	img := tt.Image()
	var pixels []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			color := img.RGBAAt(x, y)
			pixels = append(pixels, color.R, color.G, color.B, color.A)
		}
	}
	return pixels
}

func TestSessionStatusPaintOnlyMotionAndSettling(t *testing.T) {
	for _, tone := range []status.SessionTone{status.SessionRunning, status.SessionInterrupting} {
		builds, visible, unread := 0, true, true
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			if visible {
				status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Unread: unread})
			}
		}, 60, 40)
		initial := builds
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(550 * time.Millisecond)
		if builds != initial || bytes.Equal(before, tt.Image().Pix) || !unread {
			t.Fatal("breathing rebuilt the view, stayed static or acknowledged unread")
		}
		visible = false
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatal("a hidden session marker kept requesting frames")
		}
	}
	for _, system := range []bool{false, true} {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionInterrupting, ReduceMotion: !system})
		}, 60, 40, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(time.Second)
		if !bytes.Equal(before, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("reduced motion was ignored")
		}
	}
	offscreen := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(60, 40).Children(func() {
			ui.Box(c).Height(200).Shrink(0)
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionRunning})
		})
	}, 60, 40)
	offscreen.Advance(time.Second)
	if offscreen.FramePending() {
		t.Fatal("an offscreen status marker kept requesting frames")
	}
}

func TestSessionSidebarSelectionDoesNotAcknowledgeUnread(t *testing.T) {
	projects := []sidebar.SessionProject{{ID: "project", Name: "Project", Expanded: true, Sessions: []sidebar.SessionItem{{ID: "original", Title: "Original", Program: "Codex", Tone: status.SessionRunning, Unread: true}}}}
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{SelectedID: selected, ReduceMotion: true, OnSelect: func(id string) { selected = id }}).Width(320).Height(500)
	}, 340, 520)
	if err := tt.Click("Original · 未读"); err != nil {
		t.Fatal(err)
	}
	if selected != "original" || !projects[0].Sessions[0].Unread || projects[0].Sessions[0].Tone != status.SessionRunning {
		t.Fatal("selecting a session changed unread or execution facts")
	}
	// Native tree items expose their own label, while their visual children
	// remain part of that item rather than separate accessible groups.
	if !tt.HasText("Codex") {
		t.Fatal("the actual sidebar did not use the shared unread program tag")
	}
}

func TestSessionSidebarLongLabelsPreserveStatusInk(t *testing.T) {
	projects := []sidebar.SessionProject{{ID: "p", Name: "Project", Expanded: true, Sessions: []sidebar.SessionItem{{ID: "s", Title: "Short", Program: "Codex", Tone: status.SessionRunning}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		sidebar.SessionSidebar(c, projects, sidebar.SessionSidebarOptions{ReduceMotion: true}).Width(280).Height(400)
	}, 300, 420)
	marker := func() ui.Rect {
		info, ok := tt.AccessByRole(ui.RoleTreeItem, projects[0].Sessions[0].Title)
		if !ok {
			t.Fatal("the original session row is missing")
		}
		r := info.Bounds
		return ui.Rect{X: r.X + r.W - 18, Y: r.Y + (r.H-14)/2, W: 12, H: 14}
	}
	box := marker()
	before := sessionStatusPixels(tt, box)
	projects[0].Sessions[0].Title = strings.Repeat("较长的会话标题", 12)
	tt.Frame()
	if marker() != box || !bytes.Equal(before, sessionStatusPixels(tt, box)) {
		t.Fatal("long session text painted into or displaced the status slot")
	}
	projects[0].Sessions[0].Program = strings.Repeat("较长的程序名称", 8)
	tt.Frame()
	if marker() != box || !bytes.Equal(before, sessionStatusPixels(tt, box)) {
		t.Fatal("long program text painted into or displaced the status slot")
	}
}
