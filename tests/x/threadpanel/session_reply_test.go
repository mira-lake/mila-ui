package threadpanel_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestSessionReplyFileLinks(t *testing.T) {
	var opened []string
	const path = "src/中文.go:42"
	links := &markdown.FileLinks{
		CodeTarget: func(code string) string { return code },
		FileLabel: func(dest string) string {
			if dest == path || dest == "src/file.go#L8" {
				return "project/" + dest
			}
			return ""
		},
		OnOpen: func(dest string) { opened = append(opened, dest) },
	}
	source := ui.NewSignal("`" + path + "`\n\n`ignore()`")
	streaming := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		threadpanel.SessionReply(nil, source, threadpanel.SessionReplyOptions{
			Streaming: streaming.Get, FileLinks: links,
		})
	}, 660, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	frames := func() { tt.Frame(); tt.Frame(); tt.Frame() }
	point := func(label string) ui.Point {
		t.Helper()
		rect, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q in %q", label, tt.Texts())
		}
		return ui.Point{X: rect.X + 10, Y: rect.Y + rect.H/2}
	}
	frames()
	tt.MoveTo(point(path))
	frames()
	tt.Advance(time.Second)
	frames()
	if !tt.HasExactText("project/"+path) || len(opened) != 0 {
		t.Fatalf("preview: texts=%q opened=%v", tt.Texts(), opened)
	}
	tt.ClickAt(point(path))
	frames()
	source.Set(source.Peek() + "\n\n[inspect](src/file.go#L8)\n\n[site](https://example.test/docs)\n\n```\nsrc/file.go#L8\n```")
	streaming.Set(false)
	frames()
	for _, label := range []string{"ignore()", "inspect", "site", "src/file.go#L8"} {
		tt.ClickAt(point(label))
		frames()
	}
	if len(opened) != 2 || opened[0] != path || opened[1] != "src/file.go#L8" {
		t.Fatalf("opened %q", opened)
	}
	if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.test/docs" {
		t.Fatalf("web links %q", urls)
	}
}

func TestSessionReplyFollowAndReturn(t *testing.T) {
	var canvas threadpanel.SessionCanvasState
	var reader markdown.State
	defer reader.Reset()
	source := ui.NewSignal(strings.Repeat("paragraph\n\n", 24))
	streaming := ui.NewSignal(true)
	visible := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(visible, func() {
			threadpanel.SessionCanvas(&canvas, threadpanel.SessionCanvasOptions{
				LatestLabel: func() string { return "Latest reply" },
				Body: func() {
					threadpanel.SessionReply(&reader, source, threadpanel.SessionReplyOptions{Streaming: streaming.Get})
				},
			})
		})
	}, 640, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	frames := func() { tt.Frame(); tt.Frame(); tt.Frame() }
	frames()
	scroll := canvas.Scroll
	if scroll.MaxY() <= 0 || scroll.Y() != 0 || canvas.AtEnd() {
		t.Fatal("initial reading position")
	}
	if err := tt.Click("Latest reply"); err != nil {
		t.Fatal(err)
	}
	frames()
	if _, ok := tt.Find("Latest reply"); ok {
		t.Fatal("jump button stayed visible at the end")
	}
	before := scroll.MaxY()
	source.Set(source.Peek() + "more text\n\n")
	frames()
	if scroll.MaxY() <= before || scroll.Y() != scroll.MaxY() || !canvas.AtEnd() {
		t.Fatalf("follow: %v of %v, previous %v", scroll.Y(), scroll.MaxY(), before)
	}
	for _, y := range []float32{42, 0} {
		scroll.ScrollTo(0, y)
		frames()
		source.Set(source.Peek() + "another paragraph\n\n")
		frames()
		if scroll.Y() != y {
			t.Fatalf("append moved reading position to %v from %v", scroll.Y(), y)
		}
		visible.Set(false)
		frames()
		source.Set(source.Peek() + "hidden\n\n")
		visible.Set(true)
		frames()
		if scroll.Y() != y {
			t.Fatalf("remount moved reading position to %v from %v", scroll.Y(), y)
		}
	}
	visible.Set(false)
	frames()
	canvas.FollowLatest()
	source.Set(source.Peek() + "last line\n")
	streaming.Set(false)
	visible.Set(true)
	frames()
	if scroll.Y() != scroll.MaxY() {
		t.Fatalf("lost latest after remount: %v/%v", scroll.Y(), scroll.MaxY())
	}
}
