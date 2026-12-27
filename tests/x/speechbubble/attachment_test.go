package speechbubble_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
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
	tok := appearance.Tokens()
	wantBlack := color.RGBA{0, 0, 0, 255}
	wantHover := color.RGBA{tok.Action.SecondaryHover.R, tok.Action.SecondaryHover.G, tok.Action.SecondaryHover.B, 255}
	for _, hover := range []bool{false, true} {
		if hover {
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(time.Second)
		}
		img := tt.Image()
		if p := img.RGBAAt(int(r.X-6), int(r.Y+r.H/2)); p != wantBlack {
			t.Errorf("bubble face hover=%v: %v, want pure black", hover, p)
		}
		wantCard := wantBlack
		if hover {
			wantCard = wantHover
		}
		if p := img.RGBAAt(int(r.X+r.W-8), int(r.Y+r.H/2)); p != wantCard {
			t.Errorf("attachment face hover=%v: %v, want %v", hover, p, wantCard)
		}
	}
}

func TestAttachmentCallerOnFocusLeavePreservesClickGuard(t *testing.T) {
	opens, leaves := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(12), s.Gap(8)).Children(func() {
			speechbubble.Attachment(speechbubble.AttachmentOptions{
				Name:   prop.Str("report.pdf"),
				OnOpen: func() { opens++ },
			}).OnFocusLeave(func() { leaves++ })
			ui.Button("Other")
		})
	}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	card := tt.MustAccessByRole(ui.RoleButton, "report.pdf")
	if err := tt.Focus("report.pdf"); err != nil {
		t.Fatalf("focus attachment failed: %v", err)
	}
	pt := ui.Point{X: card.Bounds.X + card.Bounds.W/2, Y: card.Bounds.Y + card.Bounds.H/2}
	tt.Press(pt, 0)
	if err := tt.Focus("Other"); err != nil {
		t.Fatalf("focus Other failed: %v", err)
	}
	tt.Release(pt)
	tt.Frame()

	if leaves == 0 {
		t.Fatal("caller OnFocusLeave did not run")
	}
	if opens != 0 {
		t.Fatalf("caller OnFocusLeave clobbered attachment focus-loss click guard: opens=%d", opens)
	}

	// Press attachment, shift focus away to Other, then restore focus back to
	// attachment before releasing: focus-leave mid-press must still reject open.
	if err := tt.Focus("report.pdf"); err != nil {
		t.Fatalf("refocus attachment failed: %v", err)
	}
	tt.Frame()
	leavesBefore := leaves
	tt.Press(pt, 0)
	if err := tt.Focus("Other"); err != nil {
		t.Fatalf("focus Other failed: %v", err)
	}
	if err := tt.Focus("report.pdf"); err != nil {
		t.Fatalf("return focus to attachment failed: %v", err)
	}
	tt.Release(pt)
	tt.Frame()
	if leaves <= leavesBefore {
		t.Fatal("caller OnFocusLeave did not run on focus-away-and-back press")
	}
	if opens != 0 {
		t.Fatalf("returning focus mid-press reopened attachment on release: opens=%d", opens)
	}

	// A clean subsequent click without focus loss must still open.
	tt.ClickAt(pt)
	tt.Frame()
	if opens != 1 {
		t.Fatalf("fresh click after guarded release did not open: opens=%d, want 1", opens)
	}
}

func TestAttachmentFallbackFollowsType(t *testing.T) {
	name := ui.NewSignal("a.PdF")
	thumbnail := ui.NewSignal[*ui.Bitmap](nil)
	h := testkit.New(t, func() {
		speechbubble.Attachment(speechbubble.AttachmentOptions{
			Name: name.Get,
			Image: func() ui.ImageSource {
				if img := thumbnail.Get(); img != nil {
					return img
				}
				return nil
			},
		})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	if !h.HasExactText("PDF") {
		t.Fatal("missing PDF marker")
	}
	before := h.Stats().Bindings
	name.Set("b.pdf")
	h.Frame()
	if n := h.Stats().Bindings - before; n > 3 {
		t.Errorf("same-type rename ran %d bindings", n)
	}
	thumbnail.Set(ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2))))
	h.Frame()
	if h.HasExactText("PDF") {
		t.Fatal("thumbnail did not replace the marker")
	}
	h.SetMode(theme.AppearanceDark)
	thumbnail.Set(nil)
	h.Frame()
	if !h.HasExactText("PDF") {
		t.Fatal("missing marker after thumbnail removal")
	}
	name.Set("README")
	h.Frame()
	if h.HasExactText("PDF") {
		t.Fatal("stale PDF marker")
	}
}

func TestAttachmentRenameCancelsPress(t *testing.T) {
	name := ui.NewSignal("first.pdf")
	calls := 0
	h := testkit.New(t, func() {
		speechbubble.Attachment(speechbubble.AttachmentOptions{Name: name.Get, OnOpen: func() { calls++ }})
	})
	p := h.MustAccessByRole(ui.RoleButton, name.Peek()).Bounds.Center()
	h.Press(p, 0)
	name.Set("other.pdf")
	h.Frame()
	h.Release(p)
	if calls != 0 {
		t.Fatal("opened renamed attachment on release")
	}
}
