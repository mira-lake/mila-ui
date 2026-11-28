package card_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestToolCardRunningMotionStopsAndResumes(t *testing.T) {
	for _, kind := range []string{
		"call", "expanded call", "recap", "retry", "pixel outline", "compaction",
		"header", "trailing header", "folded group", "open group", "separated group",
	} {
		t.Run(kind, func(t *testing.T) {
			var group card.ToolGroupState
			var recap card.RecapState
			expanded := true
			var pause string
			var enableAfterChildren bool
			paints := 0
			const clipHeight = 96
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Size(360, clipHeight).Clip().Children(func() {
					var top float32
					if pause == "clip margin" {
						top = clipHeight + 1
					}
					parent := ui.Column(c).Absolute().Top(top).Width(360).Disabled(pause == "ancestor" || enableAfterChildren)
					parent.Children(func() {
						o := card.ToolCallOptions{Name: "Read", Status: "Running", Icon: icons.Terminal(), Busy: true}
						var el ui.Element
						switch kind {
						case "call", "retry", "pixel outline", "compaction":
							o.RetryField = kind == "retry"
							o.PixelOutline = kind == "pixel outline"
							o.CompactionField = kind == "compaction"
							el = card.ToolCall(c, nil, o)
						case "expanded call":
							o.Detail = func() { ui.Text(c, "Details") }
							el = card.ToolCall(c, &expanded, o)
						case "recap":
							el = card.Recap(c, &recap, o)
						case "header":
							el = card.ToolCallHeader(c, nil, o)
						case "trailing header":
							o.TrailingAction = &card.ToolCallAction{Label: "Copy", Icon: icons.Copy(), OnClick: func() {}}
							el = card.ToolCallHeader(c, &expanded, o)
						default:
							style := card.ToolGroupContained
							if kind == "separated group" {
								style = card.ToolGroupSeparated
							}
							el = card.ToolGroup(c, &group, card.ToolGroupOptions{
								Header: o, Style: style, FollowingText: kind == "folded group",
								Rows: func() {
									child := o
									child.Name = "Child"
									card.ToolCall(c, nil, child)
								},
							})
						}
						el.Disabled(pause == "chained")
					})
					if pause == "late parent" {
						parent.Disabled(true)
					} else if enableAfterChildren {
						parent.Disabled(false)
					}
				})
				// Count retained repaints as well as immediate frame requests.
				ui.Box(c).Absolute().Size(1, 1).Draw(func(p *ui.Painter, _ ui.Rect) {
					paints++
					p.After(time.Hour)
				})
			}, 380, 128)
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
				// Isolate the field or leading icon from the status spinner.
				pixels := toolIconRegion
				attempts := 3
				if kind == "retry" || kind == "pixel outline" || kind == "compaction" {
					pixels = func(tt *ui.Tester, r ui.Rect) []byte {
						return regionPixels(tt, int(r.X)+30, int(r.Y)+2, int(r.X+r.W)-12, int(r.Y)+8)
					}
					attempts = 26 // Include the interval between compaction passes.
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
					pause, enableAfterChildren = stop, false
					tt.SetWindowActive(stop != "inactive")
					tt.SetWindowHidden(stop == "hidden")
					tt.Frame()
					before := paints
					still := bytes.Clone(tt.Image().Pix)
					tt.Advance(time.Second)
					if tt.FramePending() || paints != before {
						t.Errorf("paused card scheduled work: pending=%t, extra paints=%d", tt.FramePending(), paints-before)
					}
					tt.Frame()
					if !bytes.Equal(still, tt.Image().Pix) {
						t.Error("unrelated redraw moved a paused card")
					}
					// A host may enable the parent after building its children.
					pause, enableAfterChildren = "", stop == "ancestor"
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
	busy := true
	tt := ui.NewTester(func(c *ui.Context) {
		card.ToolCall(c, nil, card.ToolCallOptions{
			Name: "Read", Status: "Ready", Icon: icons.Layers(), Busy: busy, ActivityMarkerOnly: true,
		})
	}, 310, 60)
	tt.SetWindowActive(false)
	tt.Advance(470 * time.Millisecond)
	busy = false
	tt.SetWindowActive(true)
	if tt.FramePending() {
		t.Fatal("a running icon that was resting in the background started a settle animation")
	}
}

func TestToolCallDisclosureResumesWithEnabledAncestor(t *testing.T) {
	disabled, open := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Disabled(disabled).Children(func() {
			card.ToolCall(c, &open, card.ToolCallOptions{Name: "Read", Detail: func() { ui.Text(c, "Details") }})
		})
	}, 310, 80)
	tt.SetWindowActive(false)
	disabled = false
	tt.Frame()
	open = true
	tt.SetWindowActive(true)
	if !tt.HasText("Details") || !tt.FramePending() {
		t.Fatal("opening on window activation skipped the detail transition")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("resumed detail transition did not finish")
	}
}

func TestToolCallOutlineResumesWithClippedHeader(t *testing.T) {
	var disabled bool
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(300, 55).Clip().Children(func() {
			// Only the sides and bottom edge of the card show in the clip.
			card.ToolCall(c, nil, card.ToolCallOptions{Name: "Read", Busy: true}).
				Absolute().Top(-100).Width(290).Height(140).Disabled(disabled)
		})
	}, 310, 70)
	if !tt.FramePending() {
		t.Fatal("visible outline did not animate")
	}
	disabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabled outline still requested frames")
	}
	disabled = false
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
	for _, kind := range []string{"call", "header", "group"} {
		t.Run(kind, func(t *testing.T) {
			var open, disabled bool
			var group card.ToolGroupState
			busy := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(8).Children(func() {
					o := card.ToolCallOptions{
						Name: "Read", Icon: icons.Terminal(), Busy: busy, Succeeded: !busy,
						Summary: "Waiting", Status: "Running", Detail: func() { ui.Text(c, "Details") },
					}
					if !busy {
						o.Summary, o.Status = "Saved", "Done"
					}
					var e ui.Element
					switch kind {
					case "call":
						e = card.ToolCall(c, &open, o)
					case "header":
						e = card.ToolCallHeader(c, &open, o)
					case "group":
						e = card.ToolGroup(c, &group, card.ToolGroupOptions{
							Header: o, FollowingText: !busy, Rows: o.Detail,
						})
					}
					e.Disabled(disabled).DimDisabled(false)
				})
			}, 420, 136)
			tt.Advance(200 * time.Millisecond)
			busy, open = false, true
			tt.Frame()
			tt.Advance(40 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("completion did not start a transition")
			}
			disabled = true
			tt.Frame()
			if tt.FramePending() || !tt.HasText("Saved") || kind == "group" && tt.HasText("Details") {
				t.Fatalf("disabled transition did not settle: pending=%t, labels=%v", tt.FramePending(), tt.Texts())
			}
			// Re-enable before the original transitions would have completed.
			still := bytes.Clone(tt.Image().Pix)
			disabled = false
			tt.Frame()
			if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("re-enabling replayed an interrupted transition")
			}
		})
	}
}
