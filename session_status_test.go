package mila_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestSessionStatusNamesGeometryAndIndependentUnread(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, locale := range []string{"zh-Hans", "en"} {
			tone, unread := mila.SessionRunning, false
			label := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Row(c).Padding(12).Gap(12).AlignItems(ui.Center).Children(func() {
					mila.SessionProgramTag(c, "Codex", unread)
					label = mila.SessionStatusText(c, tone)
					mila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: tone, Unread: unread, ReduceMotion: true})
				})
			}, 240, 80)
			tt.SetLocale(locale)
			var slot ui.Rect
			images := map[mila.SessionTone][]byte{}
			for _, next := range []mila.SessionTone{mila.SessionRunning, mila.SessionWaiting, mila.SessionInterrupting, mila.SessionAgents, mila.SessionUnread, mila.SessionIdle, mila.SessionOffline, mila.SessionError, mila.SessionUnknown, "", "future"} {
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
			if bytes.Equal(images[mila.SessionUnknown], images[mila.SessionOffline]) || bytes.Equal(images[mila.SessionWaiting], images[mila.SessionInterrupting]) {
				t.Fatal("unknown/released or waiting/interrupt-pending lost their static shape distinction")
			}
			if !bytes.Equal(images[""], images[mila.SessionUnknown]) || !bytes.Equal(images["future"], images[mila.SessionUnknown]) {
				t.Fatal("an absent or unsupported observation became known idle")
			}
			tone = mila.SessionRunning
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			unread = true
			tt.Frame()
			if !bytes.Equal(images[mila.SessionRunning], sessionStatusPixels(tt, slot)) || bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("unread replaced the running dot or failed to change the independent program tag")
			}
			if tone != mila.SessionRunning || !unread {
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
	for _, tone := range []mila.SessionTone{mila.SessionRunning, mila.SessionInterrupting} {
		builds, visible, unread := 0, true, true
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			if visible {
				mila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: tone, Unread: unread})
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
			mila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: mila.SessionInterrupting, ReduceMotion: !system})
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
			mila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: mila.SessionRunning})
		})
	}, 60, 40)
	offscreen.Advance(time.Second)
	if offscreen.FramePending() {
		t.Fatal("an offscreen status marker kept requesting frames")
	}
}

func TestSessionSidebarSelectionDoesNotAcknowledgeUnread(t *testing.T) {
	projects := []mila.SessionProject{{ID: "project", Name: "Project", Expanded: true, Sessions: []mila.SessionItem{{ID: "original", Title: "Original", Program: "Codex", Tone: mila.SessionRunning, Unread: true}}}}
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		mila.SessionSidebar(c, projects, mila.SessionSidebarOptions{SelectedID: selected, ReduceMotion: true, OnSelect: func(id string) { selected = id }}).Width(320).Height(500)
	}, 340, 520)
	if err := tt.Click("Original · 未读"); err != nil {
		t.Fatal(err)
	}
	if selected != "original" || !projects[0].Sessions[0].Unread || projects[0].Sessions[0].Tone != mila.SessionRunning {
		t.Fatal("selecting a session changed unread or execution facts")
	}
	// Native tree items expose their own label, while their visual children
	// remain part of that item rather than separate accessible groups.
	if !tt.HasText("Codex") {
		t.Fatal("the actual sidebar did not use the shared unread program tag")
	}
}

func TestSessionSidebarLongLabelsPreserveStatusInk(t *testing.T) {
	projects := []mila.SessionProject{{ID: "p", Name: "Project", Expanded: true, Sessions: []mila.SessionItem{{ID: "s", Title: "Short", Program: "Codex", Tone: mila.SessionRunning}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		mila.SessionSidebar(c, projects, mila.SessionSidebarOptions{ReduceMotion: true}).Width(280).Height(400)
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
