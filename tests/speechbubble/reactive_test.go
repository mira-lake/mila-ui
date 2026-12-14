package speechbubble_test

import (
	"image"
	"image/color"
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

func TestMessageReplacementRetiresPreview(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(false)
	owner := ui.NewSignal(first)
	body := ui.NewSignal(strings.Repeat("Original\n", 8))
	var card ui.Element
	var released, calls int
	h := testkit.New(t, func() {
		ui.DynamicOn(owner.Get, func(exp *ui.Signal[bool]) {
			speechbubble.Bubble(speechbubble.Options{
				Text: body.Get, Expanded: exp, PreviewLines: 2,
				Attachments: func() {
					ui.OnCleanup(func() { released++ })
					card = speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("Preview"), OnOpen: func() { calls++ }})
				},
			})
		})
	}, testkit.WithSize(640, 500))
	h.SetLocale("en")
	h.Advance(time.Second)
	pt := card.Bounds().Center()
	h.Press(pt, 0)
	old := card
	owner.Set(second)
	h.Release(pt)
	if released != 1 || calls != 0 || old.Valid() {
		t.Fatalf("previous preview released=%d clicks=%d valid=%v", released, calls, old.Valid())
	}
	first.Set(false)
	first.Set(true)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleButton, "Preview"); ok || !h.HasText("Show all") {
		t.Fatal("previous source changed the current preview")
	}
	h.MustClick("Show all")
	h.Advance(time.Second)
	if !second.Peek() {
		t.Fatal("current source did not receive disclosure")
	}
	h.MustClick("Preview")
	if calls != 1 {
		t.Fatal("replacement did not activate")
	}
	h.MoveTo(ui.Point{})
	h.Advance(time.Second)
	if h.Timers() != 0 || h.Animating() || h.FrameRequested() {
		t.Fatal("preview did not settle")
	}
}

func TestAttachmentLiveThumbnailAndIndependentDisable(t *testing.T) {
	bitmap := func(col color.RGBA) ui.ImageSource {
		img := image.NewRGBA(image.Rect(0, 0, 2, 2))
		for y := range 2 {
			for x := range 2 {
				img.SetRGBA(x, y, col)
			}
		}
		return ui.NewBitmap(img)
	}
	red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	preview := ui.NewSignalFunc(bitmap(red), nil)
	external, parent := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	var card ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(parent).Children(func() {
			card = speechbubble.Attachment(speechbubble.AttachmentOptions{
				Name: prop.Str("file.png"), Image: preview.Get, OnOpen: func() { calls++ },
			}).Disabled(external)
		})
	}, testkit.WithSize(400, 160))
	h.MustFocus("file.png")
	id := card.ID()
	check := func(want color.RGBA) {
		h.Frame()
		r := card.Bounds()
		if got := h.Image().RGBAAt(int(r.X+32), int(r.Y+r.H/2)); got != want {
			t.Fatalf("thumbnail color = %v, want %v", got, want)
		}
		if !card.Focused() || id != card.ID() {
			t.Fatal("thumbnail change replaced the card")
		}
	}
	check(red)
	preview.Set(bitmap(blue))
	check(blue)
	preview.Set(nil)
	h.Frame()
	if !card.Focused() {
		t.Fatal("fallback glyph lost focus")
	}
	pt := card.Bounds().Center()
	for _, gate := range []*ui.Signal[bool]{external, parent} {
		other := parent
		if gate == parent {
			other = external
		}
		h.Press(pt, 0)
		gate.Set(true)
		other.Set(true)
		other.Set(false)
		h.Release(pt)
		if calls != 0 || !h.MustAccessByRole(ui.RoleButton, "file.png").Disabled {
			t.Fatal("independent disabled state was lost")
		}
		gate.Set(false)
		h.Frame()
	}
	h.MustClick("file.png")
	if calls != 1 {
		t.Fatal("re-enabled attachment did not open")
	}
}

func TestMessageActionsRejectSecondaryCapture(t *testing.T) {
	const text = "/cmd"
	calls := 0
	h := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{
			Text: prop.Str(text), PreviewLines: -1, InlineTags: []speechbubble.InlineTag{{End: len(text)}},
			OnInlineTagClick: func(speechbubble.InlineTag) { calls++ },
			Attachments: func() {
				speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("File"), OnOpen: func() { calls++ }})
			},
		})
	}, testkit.WithSize(400, 250))
	h.Advance(time.Second)
	a, b := h.MustFind(text).Center(), h.MustFind("File").Center()
	for _, other := range []int{1, 2} {
		for range 2 {
			h.Press(a, 0)
			h.PressButton(b, other, 1)
			h.Release(b)
			h.ReleaseButton(b, other)
			if calls != 0 {
				t.Fatalf("button %d redirected activation", other)
			}
			h.ClickAt(b)
			if calls != 1 {
				t.Fatal("fresh primary click lost")
			}
			calls = 0
			a, b = b, a
		}
	}
}

func TestLongBubbleScrollsWithHost(t *testing.T) {
	open := ui.NewSignal(false)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				speechbubble.Bubble(speechbubble.Options{Expanded: open, Text: prop.Str(strings.Repeat("Long message line.\n", 45)), Metadata: prop.Str("End of message")})
			})
		})
	}, testkit.WithSize(400, 300))
	h.SetLocale("en")
	h.Advance(time.Second)
	h.MustClick("Read more")
	h.Advance(time.Second)
	before := h.MustFind("End of message")
	h.Scroll(ui.Point{X: 290, Y: 100}, 0, 2000)
	h.Advance(time.Second)
	after := h.MustFind("End of message")
	if before.Y <= 300 || after.Y >= before.Y || after.Y+after.H > 300 || scroll.Y() <= 0 {
		t.Fatalf("long body scroll before=%v after=%v", before, after)
	}
}

func TestAttachmentCurrentOpenerAndFocusLoss(t *testing.T) {
	var card ui.Element
	var old, newer int
	mode := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.DynamicOn(mode.Get, func(m int) {
				var onOpen func()
				switch m {
				case 1:
					onOpen = func() { old++ }
				case 2:
					onOpen = func() { newer++ }
				}
				card = speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("Report"), OnOpen: onOpen})
			})
			ui.Button("After")
		})
	}, testkit.WithSize(400, 240))
	pt := card.Bounds().Center()
	h.Press(pt, 0)
	h.MustFocus("After")
	h.Release(pt)
	if old != 0 {
		t.Fatal("opened after focus moved away")
	}
	h.Press(pt, 0)
	mode.Set(0)
	h.Release(pt)
	if old != 0 {
		t.Fatal("revoked opener ran")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Report"); ok {
		t.Fatal("read-only card kept its button role")
	}
	mode.Set(2)
	h.Frame()
	h.MustFocus("Report")
	h.Key(0, ui.KeyEnter)
	if newer != 1 {
		t.Fatal("replacement lost keyboard activation")
	}
}

func TestContentBuilderIsolatesSlotLifetimes(t *testing.T) {
	snapshot := ui.NewSignal("Initial body")
	filename := ui.NewSignal("First file")
	var body, card ui.Element
	var bodyCleanups, cardCleanups int
	phase := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.DynamicOn(phase.Get, func(p int) {
			content := func() {
				body = ui.Text(snapshot.Get())
				ui.Text(func() string { return "Live " + snapshot.Get() })
				ui.OnCleanup(func() { bodyCleanups++ })
			}
			if p == 1 {
				content = func() { body = ui.Text("Replacement") }
			}
			speechbubble.Bubble(speechbubble.Options{
				Content: content, PreviewLines: -1, FullWidth: true,
				Attachments: func() {
					card = speechbubble.Attachment(speechbubble.AttachmentOptions{
						Name: prop.Str(filename.Get()), OnOpen: func() {},
						Metadata: func() string { return "Live " + filename.Get() },
					})
					ui.OnCleanup(func() { cardCleanups++ })
				},
			})
		})
	}, testkit.WithSize(420, 300))
	h.MustFocus("First file")
	oldBody, oldCard := body, card
	checkStable := func() {
		t.Helper()
		h.Frame()
		if !oldBody.Valid() || !oldCard.Valid() || body.ID() != oldBody.ID() || card.ID() != oldCard.ID() || !oldCard.Focused() || bodyCleanups != 0 || cardCleanups != 0 {
			t.Errorf("slot replaced: body=%d card=%d focus=%v cleanups=%d/%d", body.ID(), card.ID(), oldCard.Focused(), bodyCleanups, cardCleanups)
		}
	}
	snapshot.Set("Next body")
	checkStable()
	filename.Set("Next file")
	checkStable()
	if !h.HasText("Initial body") || !h.HasText("Live Next body") || !h.HasText("Live Next file") || !h.Focused("First file") {
		t.Fatal("mount snapshots or nested bindings changed lifetime")
	}
	phase.Set(1)
	h.Frame()
	if bodyCleanups != 1 || cardCleanups != 1 || oldBody.Valid() || oldCard.Valid() || !h.HasText("Replacement") || !h.HasText("Next file") || h.HasText("Live Next body") {
		t.Fatalf("builder replacement left stale content or cleanup counts %d/%d", bodyCleanups, cardCleanups)
	}
}

func TestInlineTagLiveFocusRing(t *testing.T) {
	const text = "Before\nRun /plan next\nAfter"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				speechbubble.Bubble(speechbubble.Options{
					Text: prop.Str(text), FullWidth: true, PreviewLines: -1,
					InlineTags:       []speechbubble.InlineTag{makeTag(text, "/plan", "plan", speechbubble.TagCommand, "")},
					OnInlineTagClick: func(speechbubble.InlineTag) {},
				})
			})
		})
	}, testkit.WithSize(440, 240), testkit.WithAppearanceOptions(theme.AppearanceOptions{}))
	h.Key(0, ui.KeyTab)
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack, HighContrast: true}, {Mode: theme.AppearanceLight},
	} {
		h.SetAppearanceOptions(opts)
		info := h.MustAccessByRole(ui.RoleButton, "/plan")
		if !info.Focused {
			t.Fatal("theme change lost tag focus")
		}
		f := h.Tokens().Peek().Focus
		r := info.Bounds
		x, top := int(r.X+r.W/2), int(r.Y-f.Offset-f.Width)
		ink := color.RGBA{R: f.Ring.R, G: f.Ring.G, B: f.Ring.B, A: f.Ring.A}
		img := h.Image()
		for dy := -1; dy <= int(f.Width); dy++ {
			pixel := img.RGBAAt(x, top+dy)
			if (pixel == ink) != (dy >= 0 && dy < int(f.Width)) {
				t.Fatalf("%s tag %v ring at (%d,%d) = %v, want ink %v only in [%d,%d)", opts.Mode, r, x, top+dy, pixel, ink, top, top+int(f.Width))
			}
		}
	}
}
