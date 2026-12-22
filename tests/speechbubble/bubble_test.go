package speechbubble_test

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBubblePlacementAndContentWidth(t *testing.T) {
	for _, align := range []speechbubble.Alignment{speechbubble.End, speechbubble.Start, speechbubble.Center} {
		t.Run(fmt.Sprint(align), func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{Text: prop.Str("A short message"), Metadata: prop.Str("Turn 73"), Alignment: align})
				})
			}, testkit.WithSize(800, 400))
			tt.Frame()
			text, ok := tt.Find("A short message")
			if !ok || text.W <= 0 || text.H <= 0 || text.W >= 300 {
				t.Fatalf("short body should fit its content: %+v", text)
			}
			left, right := text.X-17, text.X+text.W+17
			switch align {
			case speechbubble.End:
				if math.Abs(float64(right-780)) > 1 {
					t.Fatalf("trailing edge = %v, want 780", right)
				}
			case speechbubble.Start:
				if math.Abs(float64(left-20)) > 1 {
					t.Fatalf("leading edge = %v, want 20", left)
				}
			case speechbubble.Center:
				if math.Abs(float64((left+right)/2-400)) > 1 {
					t.Fatalf("center = %v, want 400", (left+right)/2)
				}
			}
		})
	}
}

func TestBubbleSideActionRevealAndFocus(t *testing.T) {
	const message = "Short"
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text: prop.Str(message),
				SideAction: func() {
					button.CopyButton("Copy message", message, button.CopyButtonOptions{
						Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
					})
				},
			})
		})
	}, testkit.WithSize(420, 160))
	tt.Frame()
	text, ok := tt.Find(message)
	copyBox, found := tt.Find("Copy message")
	if !ok || !found || copyBox.X+copyBox.W >= text.X-17 || copyBox.Y < text.Y-1 ||
		math.Abs(float64(text.X+text.W+17-404)) > 1 {
		t.Fatalf("side action or short message misplaced: %v %v", copyBox, text)
	}
	action := func() *image.RGBA { return testkit.CropRGBA(tt.Image(), copyBox) }
	hidden := action()
	check := func(visible bool) {
		t.Helper()
		if changed := testkit.DiffPixels(hidden, action()); (changed != 0) != visible {
			t.Fatalf("copy visible = %v, want %v", changed != 0, visible)
		}
		if body, _ := tt.Find(message); body != text {
			t.Fatalf("message moved from %v to %v", text, body)
		}
	}
	tt.MoveTo(ui.Point{X: 24, Y: text.Y + 5})
	check(false)
	tt.MoveTo(ui.Point{X: text.X + 1, Y: text.Y + 5})
	check(true)
	tt.MoveTo(ui.Point{X: copyBox.X + copyBox.W + 1, Y: text.Y + 5})
	check(true)
	tt.MoveTo(ui.Point{})
	check(false)
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, NoHover: true})
	check(true)
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerFine})
	check(false)
	tt.Key(0, ui.KeyTab)
	check(true)
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != message {
		t.Fatalf("keyboard copy = %q", tt.Clipboard())
	}
}

func TestBubbleSideActionLeavesRoomForInlineTag(t *testing.T) {
	ref := "@project/" + strings.Repeat("long-path/", 8) + "main.go"
	for _, align := range []speechbubble.Alignment{speechbubble.End, speechbubble.Start, speechbubble.Center} {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				speechbubble.Bubble(speechbubble.Options{
					Text:       prop.Str(ref),
					Alignment:  align,
					InlineTags: []speechbubble.InlineTag{makeTag(ref, ref, "ref", speechbubble.TagReference, ref)},
					SideAction: func() {
						button.CopyButton("Copy", ref, button.CopyButtonOptions{
							Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
						})
					},
				})
			})
		}, testkit.WithSize(280, 200))
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			tt.SetDirection(dir)
			tt.Frame()
			tt.Frame()
			tag, ok := tt.Find(ref)
			copyBox, found := tt.Find("Copy")
			before := (align == speechbubble.End) == (dir == ui.LeftToRight)
			if !ok || !found || tag.W <= 0 || tag.X < 16 || tag.X+tag.W > 264 ||
				copyBox.X < 16 || copyBox.X+copyBox.W > 264 ||
				(before && copyBox.X+copyBox.W >= tag.X) || (!before && tag.X+tag.W >= copyBox.X) {
				t.Errorf("alignment %v direction %v: tag %v, action %v", align, dir, tag, copyBox)
			}
		}
	}
}

func TestBubbleLongTextFooterAndNarrowWidths(t *testing.T) {
	body := strings.Repeat("中文与 English words 123 are readable. ", 12) + "\n\n/workspace/" + strings.Repeat("resource", 22) + ".json"
	for _, dark := range []bool{false, true} {
		for _, width := range []int{240, 360, 1000} {
			t.Run(fmt.Sprintf("%v/%d", dark, width), func(t *testing.T) {
				tt := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
						speechbubble.Bubble(speechbubble.Options{Text: prop.Str(body), Metadata: prop.Str("Turn 73"), Actions: func() {
							button.CopyButton("Copy message", body, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
						}})
					})
				}, testkit.WithSize(float32(width), 1600))
				visible, found := tt.AccessNamed(body)
				text := visible.Bounds
				full, okBody := tt.Find(body)
				if !okBody || full.W != text.W || full.H < text.H {
					t.Fatalf("full body %v, visible %v", full, text)
				}
				meta, _ := tt.Find("Turn 73")
				action, ok := tt.Find("Copy message")
				for _, r := range []ui.Rect{text, meta, action} {
					if r.W <= 0 || r.X < 16 || r.X+r.W > float32(width-16)+1 {
						t.Fatalf("content escaped %d DIP host: %+v", width, r)
					}
				}
				if !found || !ok || text.W > 606 || meta.Y < text.Y+text.H || action.Y < text.Y+text.H {
					t.Fatalf("body/footer geometry: text=%+v meta=%+v action=%+v", text, meta, action)
				}
				if gap := action.X - (meta.X + meta.W); gap < 8 {
					t.Fatalf("footer action has only %g DIP of clearance from metadata", gap)
				}
				if err := tt.Click("Copy message"); err != nil {
					t.Fatal(err)
				}
				if tt.Clipboard() != body {
					t.Fatalf("copy changed the original body: %q", tt.Clipboard())
				}
			})
		}
	}
}

func TestBubbleNativeSelectionAndCustomContent(t *testing.T) {
	clicks := 0
	text := "Original body"
	custom := ui.NewSignal(false)
	source := ui.NewSignal(text)
	var action ui.Element

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Metadata: prop.Str("Turn 73"),
				Content: func() {
					ui.Show(custom, func() {
						ui.Text("Custom body")
						ui.Button("Body action").OnClick(func() { clicks++ })
					}, func() {
						ui.Text(source.Get).PreserveSpaces().Style(s.MinWidth(0)).Selectable()
					})
				},
				Actions: func() {
					ui.Button("Inspect message").Ref(&action).OnClick(func() { clicks++ })
				},
			})
		})
	}, testkit.WithSize(500, 400))
	r, _ := tt.Find(text)
	for range 3 {
		tt.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != text {
		t.Fatalf("body selection included footer or lost text: %q", tt.Clipboard())
	}
	if err := tt.Click("Inspect message"); err != nil {
		t.Fatal(err)
	}
	text = "Updated body"
	source.Set(text)
	tt.Frame()
	if !tt.HasText(text) || clicks != 1 || !action.Focused() {
		t.Fatal("body update lost footer focus or repeated an action")
	}
	custom.Set(true)
	tt.Frame()
	if tt.HasText(text) || !tt.HasText("Custom body") || !action.Focused() {
		t.Fatal("custom body failed to replace text or changed action identity")
	}
	tt.Key(0, ui.KeySpace)
	if clicks != 2 {
		t.Fatal("footer action did not retain keyboard activation")
	}
	if err := tt.Click("Body action"); err != nil {
		t.Fatal(err)
	}
	if clicks != 3 {
		t.Fatal("custom body action did not activate")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("static message continues requesting frames")
	}
}

func TestBubbleWidthDefaultsAndFooterWrap(t *testing.T) {
	for _, cap := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1)), 180} {
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				speechbubble.Bubble(speechbubble.Options{Text: prop.Str("Hi"), MaxWidth: cap, Metadata: prop.Str(strings.Repeat("Supporting metadata ", 8)), Actions: func() {
					ui.Button("Inspect")
					ui.Button("Details")
				}})
			})
		}, testkit.WithSize(240, 700))
		for _, label := range []string{"Hi", "Inspect", "Details"} {
			r, ok := tt.Find(label)
			if !ok || r.X < 16 || r.X+r.W > 224 {
				t.Fatalf("invalid cap %v caused footer overflow: %q %+v", cap, label, r)
			}
		}
	}
}

func TestBubbleUnframedRetainsReadingAndFooter(t *testing.T) {
	body := "Read directly on the conversation canvas."
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text: prop.Str(body), Unframed: true, Alignment: speechbubble.Start,
				Metadata: prop.Str("Assistant · 10:43"),
				Actions: func() {
					button.CopyButton("Copy response", body, button.CopyButtonOptions{})
				},
			})
		})
	}, testkit.WithSize(500, 300))
	text, ok := tt.Find(body)
	if !ok || text.X != 16 || text.Y != 16 {
		t.Fatalf("unframed response retained bubble padding: %+v", text)
	}
	meta, ok := tt.Find("Assistant · 10:43")
	if !ok || meta.Y < text.Y+text.H+8 {
		t.Fatalf("response footer lost its separation: %+v", meta)
	}
	if err := tt.Click("Copy response"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != body {
		t.Fatal("unframed response copy changed its content")
	}
}

func TestSenderCornerFollowsReadingDirection(t *testing.T) {
	palette := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	for _, align := range []speechbubble.Alignment{speechbubble.Start, speechbubble.End, speechbubble.Center} {
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(palette.Theme)
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Background(s.RGB(255, 0, 255))).Children(func() {
				speechbubble.Bubble(speechbubble.Options{Text: prop.Str("Message"), Alignment: align, PreviewLines: -1})
			})
		}, testkit.WithSize(360, 140))
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			tt.SetDirection(dir)
			img := tt.Image()
			box := image.Rectangle{}
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if img.RGBAAt(x, y).G != 0 || img.RGBAAt(x, y).R < 245 {
						box = box.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if box.Empty() {
				t.Fatal("missing bubble surface")
			}
			ink := func(x int) int {
				n := 0
				for dx := range 6 {
					for dy := range 6 {
						if img.RGBAAt(x+dx, box.Max.Y-1-dy).R < 180 {
							n++
						}
					}
				}
				return n
			}
			left, right := ink(box.Min.X), ink(box.Max.X-6)
			leftSender := (align == speechbubble.Start) == (dir == ui.LeftToRight)
			if align == speechbubble.Center && left != right || align != speechbubble.Center && (left == right || (left > right) != leftSender) {
				t.Errorf("alignment %d direction %v: corner coverage %d/%d", align, dir, left, right)
			}
		}
	}
}

func TestBubbleQueuedPresentation(t *testing.T) {
	body := "Follow up after the current reply finishes."
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			palette := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(palette.Theme)
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{Text: prop.Str(body), Queued: prop.True})

					speechbubble.Bubble(speechbubble.Options{Text: prop.Str("Second queued"), Queued: prop.True, Metadata: prop.Str("Waiting #2")})
				})
			}, testkit.WithSize(520, 320))
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText(body) || !tt.HasText("Queued") {
				t.Fatal("queued bubble did not render body and default Queued metadata")
			}
			if !tt.HasText("Waiting #2") {
				t.Fatal("queued bubble did not preserve caller custom Metadata")
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatal("static queued bubble kept requesting frames")
			}
		})
	}
}

func TestUnframedBubbleFillsReadingColumn(t *testing.T) {
	for _, test := range []struct {
		name       string
		width, cap float32
		text       string
		wantWidth  float32
	}{
		{"regular short", theme.ReadingWidthRegular, 0, "Short answer.", theme.ReadingWidthRegular},
		{"wide long", theme.ReadingWidthWide, 0, strings.Repeat("A longer answer. ", 20), theme.ReadingWidthWide},
		{"explicit cap", theme.ReadingWidthWide, theme.ReadingWidthRegular, "Short answer.", theme.ReadingWidthRegular},
		{"nonfinite cap", theme.ReadingWidthWide, float32(math.Inf(1)), "Short answer.", theme.ReadingWidthWide},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(test.width), s.Margin(16)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{
						Unframed: true, FullWidth: true, MaxWidth: test.cap, Alignment: speechbubble.Start,
						PreviewLines: -1, Content: func() { ui.Text(test.text).Style(s.Width(s.Fill)) },
					})
				})
			}, testkit.WithSize(1040, 280))
			tt.Frame()
			bounds, ok := tt.Find(test.text)
			if !ok || bounds.X != 16 || bounds.W != test.wantWidth {
				t.Fatalf("body bounds = %+v, want x=16 and width=%v", bounds, test.wantWidth)
			}
		})
	}
}
