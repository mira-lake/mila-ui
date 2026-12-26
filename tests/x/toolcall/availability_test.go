package toolcall_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCardRunningMotionStopsAndResumes(t *testing.T) {
	for _, kind := range []string{
		"call", "expanded call", "trailing call", "recap", "retry", "compaction",
		"folded group", "open group", "separated group",
	} {
		t.Run(kind, func(t *testing.T) {
			group := toolcall.NewGroupState()
			recap := toolcall.NewRecapState()
			expanded := ui.NewSignal(true)
			pause := ui.NewSignal("")
			const clipHeight = 96
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(360), s.Height(clipHeight), s.Overflow(s.Clip)).Children(func() {
					parent := ui.Column().
						Disabled(func() bool {
							p := pause.Get()
							return p == "ancestor" || p == "late parent"
						}).
						Style(
							s.Position(s.Absolute),
							s.Width(360),
							s.Dynamic(func() s.Attr {
								if pause.Get() == "clip margin" {
									return s.Top(clipHeight + 1)
								}
								return s.Top(0)
							}),
						)
					parent.Children(func() {
						o := toolcall.Options{Name: prop.Str("Read"), Status: prop.Str("Running"), Icon: icons.Terminal(), Busy: prop.True}
						var el ui.Element
						switch kind {
						case "call", "retry", "compaction":
							o.RetryField = prop.Flag(kind == "retry")
							o.CompactionField = prop.Flag(kind == "compaction")
							el = toolcall.ToolCall(nil, o)
						case "expanded call":
							o.Detail = func() { ui.Text("Details") }
							el = toolcall.ToolCall(expanded, o)
						case "trailing call":
							o.Detail = func() { ui.Text("Details") }
							o.TrailingAction = func() *toolcall.Action {
								return &toolcall.Action{Label: "Copy", Icon: icons.Copy(), OnClick: func() {}}
							}
							el = toolcall.ToolCall(expanded, o)
						case "recap":
							el = toolcall.Recap(recap, o)
						default:
							style := toolcall.GroupContained
							if kind == "separated group" {
								style = toolcall.GroupSeparated
							}
							el = toolcall.Group(group, toolcall.GroupOptions{
								Header: o, Style: style, FollowingText: prop.Flag(kind == "folded group"),
								Rows: func() {
									child := o
									child.Name = prop.Str("Child")
									toolcall.ToolCall(nil, child)
								},
							})
						}
						el.Disabled(func() bool { return pause.Get() == "chained" })
					})
				})
			}, testkit.WithSize(380, 128))
			tt := h.Tester
			moving := func(t *testing.T) {
				t.Helper()
				label := "Read  Running"
				if kind == "open group" || kind == "separated group" {
					label = "Child  Running"
				}
				head, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing running heading %q", label)
				}
				pixels := toolIconRegion
				attempts := 3
				if kind == "retry" || kind == "compaction" {
					pixels = func(tt *ui.Tester, r ui.Rect) []byte {
						return regionPixels(tt, int(r.X)+30, int(r.Y)+2, int(r.X+r.W)-12, int(r.Y)+8)
					}
					attempts = 26
				}
				before := pixels(tt, head)
				for range attempts {
					tt.Advance(150 * time.Millisecond)
					if !bytes.Equal(before, pixels(tt, head)) {
						return
					}
				}
				t.Fatal("visible running effect stayed still")
			}
			moving(t)
			for _, stop := range []string{"ancestor", "late parent", "chained", "inactive", "hidden", "clip margin"} {
				t.Run(stop, func(t *testing.T) {
					pause.Set(stop)
					tt.SetWindowActive(stop != "inactive")
					tt.SetWindowHidden(stop == "hidden")
					tt.Frame()
					if (kind == "retry" || kind == "compaction") && stop == "hidden" {
						// Delegated pixel field in ui/button uses Painter.RepaintAfter(41ms);
						// allow its single non-renewing tail tick to expire on hide.
						if tt.FrameRequested() {
							t.Errorf("paused pixel field requested immediate frame on hide")
						}
						tt.Advance(60 * time.Millisecond)
					}
					if tt.FrameRequested() || tt.Timers() != 0 {
						t.Errorf("paused card scheduled work at first observation point: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
					}
					still := bytes.Clone(tt.Image().Pix)
					tt.Advance(time.Second)
					if tt.FrameRequested() || tt.Timers() != 0 {
						t.Errorf("paused card renewed work after advance: req=%t timers=%d", tt.FrameRequested(), tt.Timers())
					}
					tt.Frame()
					if !bytes.Equal(still, tt.Image().Pix) {
						t.Error("unrelated redraw moved a paused card")
					}
					pause.Set("")
					tt.SetWindowActive(true)
					tt.SetWindowHidden(false)
					tt.Frame()
					moving(t)
				})
			}
		})
	}
}

func TestToolCallIconFinishesOnWindowActivation(t *testing.T) {
	busy := ui.NewSignal(true)
	h := testkit.New(t, func() {
		toolcall.ToolCall(nil, toolcall.Options{
			Name: prop.Str("Read"), Status: prop.Str("Ready"), Icon: icons.Layers(), Busy: busy.Get, ActivityMarkerOnly: prop.True,
		})
	}, testkit.WithSize(310, 60))
	tt := h.Tester
	tt.SetWindowActive(false)
	tt.Advance(470 * time.Millisecond)
	busy.Set(false)
	tt.SetWindowActive(true)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("a running icon that was resting in the background started a settle animation: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestToolCallDisclosureResumesWithEnabledAncestor(t *testing.T) {
	disabled := ui.NewSignal(true)
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(disabled).Children(func() {
			toolcall.ToolCall(open, toolcall.Options{Name: prop.Str("Read"), Detail: func() { ui.Text("Details") }})
		})
	}, testkit.WithSize(310, 80))
	tt := h.Tester
	tt.SetWindowActive(false)
	disabled.Set(false)
	tt.Frame()
	open.Set(true)
	tt.SetWindowActive(true)
	if !tt.HasText("Details") || (!tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating()) {
		t.Fatal("opening on window activation skipped the detail transition")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("resumed detail transition did not finish")
	}
}

func TestToolCallOutlineResumesWithClippedHeader(t *testing.T) {
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(300), s.Height(55), s.Overflow(s.Clip)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{Name: prop.Str("Read"), Busy: prop.True}).
				Style(s.Position(s.Absolute), s.Top(-100), s.Width(290), s.Height(140)).
				Disabled(disabled)
		})
	}, testkit.WithSize(310, 70))
	tt := h.Tester
	if !tt.FrameRequested() && tt.Timers() == 0 {
		t.Fatal("visible outline did not animate")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("disabled outline still requested frames/timers: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	disabled.Set(false)
	tt.Frame()
	before := bytes.Clone(tt.Image().Pix)
	for range 4 {
		tt.Advance(400 * time.Millisecond)
		if !bytes.Equal(before, tt.Image().Pix) {
			return
		}
	}
	t.Fatal("visible outline stayed still after re-enabling the card")
}

func TestToolCardTransitionsSettleWhenDisabled(t *testing.T) {
	for _, kind := range []string{"call", "group"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			group := toolcall.NewGroupState()
			busy := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
					o := toolcall.Options{
						Name:      prop.Str("Read"),
						Icon:      icons.Terminal(),
						Busy:      busy.Get,
						Succeeded: func() bool { return !busy.Get() },
						Summary: func() string {
							if busy.Get() {
								return "Waiting"
							}
							return "Saved"
						},
						Status: func() string {
							if busy.Get() {
								return "Running"
							}
							return "Done"
						},
						Detail: func() { ui.Text("Details") },
					}
					var e ui.Element
					switch kind {
					case "call":
						e = toolcall.ToolCall(open, o)
					case "group":
						e = toolcall.Group(group, toolcall.GroupOptions{
							Header:        o,
							FollowingText: func() bool { return !busy.Get() },
							Rows:          o.Detail,
						})
					}
					e.Disabled(disabled).DimDisabled(false)
				})
			}, testkit.WithSize(420, 136))
			tt := h.Tester
			tt.Advance(200 * time.Millisecond)
			busy.Set(false)
			open.Set(true)
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			if !tt.FrameRequested() && tt.Timers() == 0 && !tt.Animating() {
				t.Fatal("completion did not start a transition")
			}
			disabled.Set(true)
			tt.Frame()
			// Layout/paint probes settle active transitions after Frame 1 and present on Frame 2.
			tt.Frame()
			if tt.FrameRequested() || tt.Timers() != 0 || !tt.HasText("Saved") || (kind == "group" && tt.HasText("Details")) {
				t.Fatalf("disabled transition did not settle: req=%t timers=%d labels=%v", tt.FrameRequested(), tt.Timers(), tt.Texts())
			}
			still := bytes.Clone(tt.Image().Pix)
			disabled.Set(false)
			tt.Frame()
			tt.Frame()
			if tt.FrameRequested() || tt.Timers() != 0 || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatalf("re-enabling replayed an interrupted transition: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
			}
		})
	}
}
