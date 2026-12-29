package sessioncanvas_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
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
		sessioncanvas.Reply(nil, source, sessioncanvas.ReplyOptions{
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
	var canvas sessioncanvas.State
	var reader markdown.State
	defer reader.Reset()
	source := ui.NewSignal(strings.Repeat("paragraph\n\n", 24))
	streaming := ui.NewSignal(true)
	visible := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(visible, func() {
			sessioncanvas.Canvas(&canvas, sessioncanvas.Options{
				LatestLabel: func() string { return "Latest reply" },
				Body: func() {
					sessioncanvas.Reply(&reader, source, sessioncanvas.ReplyOptions{Streaming: streaming.Get})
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

func TestSessionReplyDragHoldsReadingPosition(t *testing.T) {
	for _, kind := range []string{"canvas", "list", "canvas reveal", "list reveal"} {
		t.Run(kind, func(t *testing.T) {
			var canvas sessioncanvas.State
			canvas.FollowLatest()
			source := ui.NewSignal(strings.Repeat("paragraph\n\n", 20) + "select this phrase\n\nlast line")
			body := func() {
				sessioncanvas.Reply(nil, source, sessioncanvas.ReplyOptions{Streaming: func() bool { return true }})
			}
			tt := panelTester(t, func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				if strings.HasPrefix(kind, "list") {
					items := make([]int, 60)
					for i := range items {
						items[i] = i
					}
					sessioncanvas.ListCanvas(&canvas, items, func(n int) int { return n }, func(n int) {
						if n == 59 {
							body()
						} else {
							ui.Textf("Prompt %d", n).Style(s.Height(110))
						}
					}, sessioncanvas.Options{BodyPaddingTop: 56, Companion: sessioncanvas.CompanionOptions{Cards: companionTestCards(func() { ui.Text("Card") })}})
				} else {
					sessioncanvas.Canvas(&canvas, sessioncanvas.Options{Body: body})
				}
			}, 820, 491, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: !strings.HasSuffix(kind, "reveal")}})
			frames := func() {
				for range 3 {
					tt.Frame()
				}
			}
			tt.Advance(3 * time.Second)
			frames()
			y := canvas.Scroll.Y()
			b, ok := tt.Find("select this phrase")
			if !ok || !canvas.AtEnd() || y <= 0 {
				t.Fatal("missing text at end")
			}
			p := ui.Point{X: b.X + 1, Y: b.Center().Y}
			tt.Press(p, 0)
			p.X += 40
			tt.MoveTo(p)
			frames()
			source.Set(source.Peek() + " continues on the same line\n\n" + strings.Repeat("new line\n\n", 5))
			for i := range 40 {
				tt.Frame()
				if got, ok := tt.Find("select this phrase"); !ok || !almostEqual(got.Y, b.Y, 1) {
					t.Fatalf("frame %d moved text from %v to %v (scroll %v -> %v)", i, b.Y, got.Y, y, canvas.Scroll.Y())
				}
			}
			checkReadingIdle(t, tt)
			p.X += 10
			tt.MoveTo(p)
			tt.Release(p)
			frames()
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got == "" || !strings.HasPrefix("select this phrase", got) {
				t.Errorf("drag copied %q", got)
			}
			source.Set(source.Peek() + "another\n\n")
			frames()
			if got, ok := tt.Find("select this phrase"); !ok || !almostEqual(got.Y, b.Y, 1) || canvas.AtEnd() {
				t.Fatal("reading position lost after release")
			}
		})
	}
}

func TestSessionReplyDragOwnership(t *testing.T) {
	for _, list := range []bool{false, true} {
		for _, end := range []string{"outside", "unmount", "switch", "blur", "click", "double", "cancel", "release", "scroll", "away"} {
			name := end
			if list {
				name = "list/" + end
			}
			t.Run(name, func(t *testing.T) {
				var a, b sessioncanvas.State
				shown, mounted := ui.NewSignal(true), ui.NewSignal(true)
				prefix := strings.Repeat("line\n\n", 20)
				source := ui.NewSignal("")
				tt := panelTester(t, func() {
					sibling := func(state *sessioncanvas.State, label string) {
						ui.Column().Style(s.Width(380), s.Height(s.Fill)).Children(func() {
							ui.Show(func() bool { return shown.Get() || state == &b }, func() {
								body := func() {
									read := func() string { return prefix + label + "\n\nlast\n\n" + source.Get() }
									sessioncanvas.Reply(nil, read, sessioncanvas.ReplyOptions{Streaming: func() bool { return true }})
								}
								visible := func() bool { return mounted.Get() || state == &b }
								if list {
									sessioncanvas.ListCanvas(state, func() []int {
										if visible() {
											return []int{1}
										}
										return nil
									}, func(i int) int { return i }, func(int) { body() }, sessioncanvas.Options{})
								} else {
									sessioncanvas.Canvas(state, sessioncanvas.Options{Body: func() { ui.Show(visible, body) }})
								}
							})
						})
					}
					ui.Row().Style(s.Size(s.Fill)).Children(func() {
						sibling(&a, "First reader")
						sibling(&b, "Second reader")
					})
				}, 760, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				frames := func() {
					for range 3 {
						tt.Frame()
					}
				}
				frames()
				a.FollowLatest()
				b.FollowLatest()
				frames()
				rect, ok := tt.Find("First reader")
				if !ok || !a.AtEnd() || !b.AtEnd() {
					t.Fatal("not at end")
				}
				if end == "away" {
					tt.Scroll(a.ScrollBounds().Center(), 0, -12)
					rect, ok = tt.Find("First reader")
					if !ok || a.AtEnd() {
						t.Fatal("reader did not leave bottom")
					}
				}
				p := ui.Point{X: rect.X + 2, Y: rect.Center().Y}
				if end == "double" {
					tt.PressButton(p, 0, 2)
				} else {
					tt.Press(p, 0)
				}
				if end != "click" && end != "double" {
					p.X += 34
					tt.MoveTo(p)
				}
				frames()
				if end == "double" || end == "click" || end == "away" {
					checkReadingIdle(t, tt)
				} else if !tt.FrameRequested() {
					t.Fatal("drag at end did not hold the track")
				}
				switch end {
				case "away":
					tt.Release(p)
					tt.Scroll(a.ScrollBounds().Center(), 0, 12)
				case "release":
					tt.Release(p)
				case "cancel":
					tt.CancelPress()
				case "scroll":
					tt.Scroll(p, 0, -50)
					checkReadingIdle(t, tt)
					tt.Release(p)
					tt.Scroll(p, 0, 50)
				case "outside":
					before := a.Scroll.Y()
					source.Set(source.Peek() + "line\n\n")
					frames()
					if a.Scroll.Y() != before || !b.AtEnd() {
						t.Fatal("drag did not stay local")
					}
					checkReadingIdle(t, tt)
					tt.Release(b.ScrollBounds().Center())
					frames()
					if a.Scroll.Y() != before {
						t.Fatal("release outside the track moved the reading position")
					}
					tt.Scroll(a.ScrollBounds().Center(), 0, 300)
				case "unmount":
					mounted.Set(false)
					checkReadingIdle(t, tt)
					tt.Release(p)
					mounted.Set(true)
				case "switch":
					shown.Set(false)
					checkReadingIdle(t, tt)
					tt.Release(p)
					shown.Set(true)
				case "blur":
					tt.SetFocused(false)
					checkReadingIdle(t, tt)
					tt.SetFocused(true)
				case "click", "double":
					source.Set(source.Peek() + "line\n\n")
					frames()
					if !a.AtEnd() {
						t.Fatal("simple press suspended follow")
					}
					tt.Release(p)
				}
				checkReadingIdle(t, tt)
				y := a.Scroll.Y()
				source.Set(source.Peek() + "line\n\n")
				frames()
				checkReadingIdle(t, tt)
				if !a.AtEnd() || a.Scroll.Y() <= y || !b.AtEnd() {
					t.Fatalf("follow did not resume: %v -> %v of %v", y, a.Scroll.Y(), a.Scroll.MaxY())
				}
			})
		}
	}
}

func TestSessionReplyDragDuringGrowth(t *testing.T) {
	for _, kind := range []string{"canvas", "list"} {
		for _, growth := range []string{"sibling", "reveal", "wheel", "external", "keyboard"} {
			t.Run(kind+"/"+growth, func(t *testing.T) {
				var canvas sessioncanvas.State
				canvas.FollowLatest()
				source := ui.NewSignal("Last line")
				body := func(i int) {
					switch i {
					case 8:
						sessioncanvas.Reply(nil, "Select this message", sessioncanvas.ReplyOptions{})
					case 9:
						sessioncanvas.Reply(nil, source, sessioncanvas.ReplyOptions{Streaming: func() bool { return true }})
					default:
						ui.Textf("Prompt %d", i).Style(s.Height(110))
					}
				}
				tt := panelTester(t, func() {
					theme.Adopt(ui.NewSignal(theme.AppearanceLight))
					if kind == "list" {
						sessioncanvas.ListCanvas(&canvas, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, func(n int) int { return n }, body, sessioncanvas.Options{})
					} else {
						sessioncanvas.Canvas(&canvas, sessioncanvas.Options{Body: func() {
							for i := range 10 {
								body(i)
							}
						}})
					}
				}, 820, 491, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: growth != "reveal"}})
				tt.Advance(time.Second)
				next := source.Peek() + strings.Repeat(" more", 12) + strings.Repeat("\n\nNext line with several words", 8)
				if growth == "reveal" {
					source.Set(next)
				}
				tt.Frame()
				b, ok := tt.Find("Select this message")
				if !ok || !canvas.AtEnd() || b.Y < 0 {
					t.Fatalf("missing visible message at end: %v", b)
				}
				p := ui.Point{X: b.X + 1, Y: b.Center().Y}
				tt.Press(p, 0)
				p.X += 45
				tt.MoveTo(p)
				for i := range 3 {
					if got, ok := tt.Find("Select this message"); !ok || !almostEqual(got.Y, b.Y, 1) {
						t.Fatalf("reveal frame %d moved selection: %v -> %v", i, b.Y, got.Y)
					}
					tt.Frame()
				}
				if growth == "external" || growth == "keyboard" {
					if growth == "external" {
						canvas.Scroll.ScrollTo(0, canvas.Scroll.Y()-64)
					} else {
						tt.Key(0, ui.KeyUp)
					}
					tt.Frame()
					if canvas.AtEnd() {
						t.Fatal("scroll did not take over")
					}
					tt.Release(p)
					return
				}
				if growth == "wheel" {
					tt.Scroll(p, 0, -64)
					if got, _ := tt.Find("Select this message"); !almostEqual(got.Y, b.Y+64, 1) {
						t.Fatalf("manual scroll ignored: %v -> %v", b.Y, got.Y)
					}
					tt.Scroll(p, 0, 64)
				}
				if growth != "reveal" {
					source.Set(next)
				}
				for i := range 48 {
					tt.Frame()
					if got, ok := tt.Find("Select this message"); growth != "wheel" && (!ok || !almostEqual(got.Y, b.Y, 1)) {
						t.Fatalf("frame %d moved selection: %v -> %v", i, b.Y, got.Y)
					}
				}
				tt.Release(p)
				if growth == "wheel" {
					if !canvas.AtEnd() {
						t.Fatal("scrolling to end did not resume follow")
					}
				} else if canvas.AtEnd() {
					t.Fatal("no growth during drag")
				}
			})
		}
	}
}

func checkReadingIdle(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(time.Second)
	for range 3 {
		tt.Frame()
	}
	requested := 0
	for range 8 {
		tt.Frame()
		if tt.FrameRequested() {
			requested++
		}
	}
	if requested != 0 {
		t.Errorf("idle track requested %d of 8 frames", requested)
	}
}

func startReplySelection(t *testing.T) (*testkit.Harness, *sessioncanvas.State, *ui.Signal[string], ui.Point) {
	t.Helper()
	var state sessioncanvas.State
	state.FollowLatest()

	source := ui.NewSignal("FIRST LINE\n\nEARLY PARAGRAPH\n\n" +
		strings.Repeat("paragraph\n\n", 24) +
		"select this phrase\n\nlast line")

	h := testkit.New(t, func() {
		sessioncanvas.Canvas(&state, sessioncanvas.Options{
			Body: func() {
				sessioncanvas.Reply(nil, source, sessioncanvas.ReplyOptions{
					Streaming: func() bool { return true },
				})
			},
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))

	h.SettleFrames(6)
	b := h.MustFind("select this phrase")
	start := state.Scroll.Y()
	if start < 50 || !state.AtEnd() {
		t.Fatalf("setup Y=%v", start)
	}

	p := ui.Point{X: b.X + 1, Y: b.Center().Y}
	h.Press(p, 0)
	p.X += 40
	h.MoveTo(p)
	h.SettleFrames(2)
	if !h.FrameRequested() {
		t.Fatal("drag did not hold the reading position")
	}

	return h, &state, source, p
}

func TestSelectionScrollsAtTopEdge(t *testing.T) {
	h, state, _, p := startReplySelection(t)
	start := state.Scroll.Y()
	p.Y = state.ScrollBounds().Y + 1
	h.MoveTo(p)
	h.SettleFrames(100)
	h.Release(p)
	h.Key(ui.Cmd, ui.KeyC)

	t.Logf("Y %.3f -> %.3f, bytes=%d",
		start, state.Scroll.Y(), len(h.Clipboard()))

	if state.Scroll.Y() >= start ||
		!strings.Contains(h.Clipboard(), "EARLY PARAGRAPH") {
		t.Fatal("top-edge drag did not reach the early paragraph")
	}
}

func TestSelectionHoldsClampedOffsetAfterShrink(t *testing.T) {
	h, state, source, p := startReplySelection(t)
	initial := state.Scroll.Y()
	full := source.Peek()
	source.Set(strings.TrimSuffix(full, "\n\nlast line"))
	h.SettleFrames(4)
	clamped := state.Scroll.Y()
	if clamped >= initial || !state.AtEnd() {
		t.Fatalf("shrink did not clamp the viewport: %v -> %v", initial, clamped)
	}
	source.Set(full + "\n\nmore")
	h.SettleFrames(4)
	h.Release(p)
	if got := state.Scroll.Y(); !almostEqual(got, clamped, 0.1) || state.AtEnd() {
		t.Fatalf("growth moved the selection from %v to %v", clamped, got)
	}
}

func TestSelectionSlowEdgeScrollDuringGrowth(t *testing.T) {
	h, state, source, p := startReplySelection(t)
	start := state.Scroll.Y()
	// A quarter-DIP step is still inside the native follow threshold.
	p.Y = state.ScrollBounds().Y + 31.5
	source.Set(source.Peek() + "\n\nmore")
	h.MoveTo(p)
	if got := state.Scroll.Y(); got >= start {
		t.Errorf("growth overrode the first edge step: %v -> %v", start, got)
	}
	h.SettleFrames(8)
	h.Release(p)
	if got := state.Scroll.Y(); got >= start || state.Scroll.MaxY() <= start {
		t.Fatalf("expected upward scrolling during growth: %v -> %v (max %v)", start, got, state.Scroll.MaxY())
	}
}
