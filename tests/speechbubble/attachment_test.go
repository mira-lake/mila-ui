package speechbubble_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAttachmentBoundsAndAccessibleFilename(t *testing.T) {
	name := strings.Repeat("项目资料-layout-", 10) + ".pdf"
	for _, dark := range []bool{false, true} {
		for _, width := range []int{220, 390} {
			t.Run(fmt.Sprintf("%v/%d", dark, width), func(t *testing.T) {
				calls := 0
				tt := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
						speechbubble.Bubble(speechbubble.Options{Content: func() {
							ui.Column().Style(s.Width(300), s.MaxWidth(s.Percent(100)), s.MinWidth(0)).Children(func() {
								speechbubble.Attachment(speechbubble.AttachmentOptions{
									Name: prop.Str(name), Metadata: prop.Str("1.8 MB"), OnOpen: func() { calls++ },
								})
							})
						}})
					})
				}, testkit.WithSize(float32(width), 250))
				card, ok := tt.AccessByRole(ui.RoleButton, name)
				if !ok || card.Bounds.W <= 0 || card.Bounds.X < 12 || card.Bounds.X+card.Bounds.W > float32(width-12)+1 {
					t.Fatalf("full accessible filename or parent bounds lost: %+v", card)
				}
				if err := tt.Click(name); err != nil {
					t.Fatal(err)
				}
				if calls != 1 {
					t.Fatalf("open calls = %d", calls)
				}
			})
		}
	}
}

func TestAttachmentKeyboardDisabledAndAvailability(t *testing.T) {
	calls := 0
	ready, disabled := ui.NewSignal(false), ui.NewSignal(false)
	var handle ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			meta := func() string {
				if ready.Get() {
					return "24 KB"
				}
				return "Loading…"
			}

			speechbubble.Attachment(speechbubble.AttachmentOptions{
				Name: prop.Str("trace.json"), Metadata: meta,
				OnOpen: func() { calls++ },
			}).Disabled(disabled).Ref(&handle)
			speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("archive.unknown"), Metadata: prop.Str("340 KB")})
		})
	}, testkit.WithSize(320, 240))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("trace.json") {
		t.Fatal("attachment is not keyboard reachable")
	}
	ready.Set(true)
	tt.Frame()
	if !tt.Focused("trace.json") || !tt.HasText("24 KB") {
		t.Fatal("availability update lost focus or metadata")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if calls != 1 {
		t.Fatal("Enter did not open exactly once")
	}
	disabled.Set(true)
	tt.Frame()
	if err := tt.Click("trace.json"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatal("disabled action executed")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "archive.unknown"); ok {
		t.Fatal("attachment without a host action acquired a button")
	}
}

func TestBlackBubbleAndAttachmentFaces(t *testing.T) {
	appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(appearance.Theme)
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{Content: func() {
				ui.Column().Style(s.Width(220)).Children(func() {
					speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("trace.json"), OnOpen: func() {}})
				})
			}})
		})
	}, testkit.WithSize(320, 160))
	card, ok := tt.AccessByRole(ui.RoleButton, "trace.json")
	if !ok {
		t.Fatal("missing attachment")
	}
	r := card.Bounds
	for _, hover := range []bool{false, true} {
		if hover {
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(time.Second)
		}
		img := tt.Image()
		for _, x := range []float32{r.X - 6, r.X + r.W - 8} {
			p := img.RGBAAt(int(x), int(r.Y+r.H/2))
			if p.R != 0 || p.G != 0 || p.B != 0 || p.A != 255 {
				t.Errorf("face at x=%v, hover=%v: %v", x, hover, p)
			}
		}
	}
}
