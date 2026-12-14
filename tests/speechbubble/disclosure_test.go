package speechbubble_test

import (
	"bytes"
	"fmt"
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

func TestBubbleDefaultDisclosureFoldsAttachmentsAndKeepsOriginalCopy(t *testing.T) {
	body := ui.NewSignal(strings.Repeat("Keep this original line.\n", 9))
	expanded := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text: body.Get, Expanded: expanded, Metadata: prop.Str("Turn 8"),
				Attachments: func() {
					speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("notes.pdf"), Metadata: prop.Str("24 KB")})
				},
				Actions: func() { button.CopyButton("Copy original", body, button.CopyButtonOptions{}) },
			})
		})
	}, testkit.WithSize(390, 900))
	tt.SetLocale("en")
	tt.Advance(time.Second)
	before, ok := tt.Find("Turn 8")
	_, attachmentVisible := tt.AccessByRole(ui.RoleGroup, "notes.pdf")
	if !ok || !tt.HasText("Show all") || expanded.Peek() || attachmentVisible {
		t.Fatal("long message did not fold its attachment together with the body")
	}
	if err := tt.Click("Copy original"); err != nil || tt.Clipboard() != body.Peek() {
		t.Fatal("folded copy lost the original body", err)
	}
	if err := tt.Click("Show all"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	after, _ := tt.Find("Turn 8")
	_, attachmentVisible = tt.AccessByRole(ui.RoleGroup, "notes.pdf")
	if !expanded.Peek() || !attachmentVisible || after.Y <= before.Y || !tt.HasText("Show less") {
		t.Fatal("disclosure did not reveal the complete body above the attachment")
	}
	body.Set(body.Peek() + "An appended line.")
	tt.Frame()
	if !expanded.Peek() || !tt.HasText("Show less") {
		t.Fatal("message update reset expansion")
	}
	if err := tt.Click("Show less"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	_, attachmentVisible = tt.AccessByRole(ui.RoleGroup, "notes.pdf")
	if expanded.Peek() || !tt.HasText("Turn 8") || attachmentVisible || tt.FrameRequested() {
		t.Fatal("collapse failed to hide the complete body or settle")
	}
}

func TestBubbleDisclosureUsesMeasuredLinesAndRetainsKeyedLocalState(t *testing.T) {
	order := ui.NewSignalFunc([]string{"long", "short"}, nil)
	text := strings.Repeat("长消息 English words retain their full value. ", 12)
	width := ui.NewSignal(float32(200))
	source := ui.NewSignal(text)
	lines := ui.NewSignal(2)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(width.Get)).Children(func() {
			ui.DynamicOn(lines.Get, func(n int) {
				ui.For(order, func(id string) string { return id }, func(id string) {
					speechbubble.Bubble(speechbubble.Options{Text: func() string {
						if id == "long" {
							return source.Get()
						}
						return "Hi"
					}, MaxWidth: 800, PreviewLines: n})
				})
			})
		})
	}, testkit.WithSize(900, 1400))
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Read more"); !ok {
		t.Fatal("wrapped text was not folded")
	}
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	order.Set([]string{"short", "long"})
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Show less") || !tt.HasText("Hi") {
		t.Fatal("keyed reorder lost local expansion")
	}
	source.Set("A few words fit on one line at this width.")
	width.Set(800)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Read more") || tt.HasText("Show less") {
		t.Fatal("short text acquired an unnecessary disclosure")
	}
	width.Set(160)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Show less") {
		t.Fatal("width change lost retained expansion intent")
	}
	lines.Set(-1)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Read more") || tt.HasText("Show less") {
		t.Fatal("negative line budget did not opt out of folding")
	}
}

func TestBubbleShortTextAndFilesShareOneInertPreview(t *testing.T) {
	expanded, count, calls := ui.NewSignal(false), ui.NewSignal(3), 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text: prop.Str("Here are the files."), Expanded: expanded,
				AttachmentCount: 3,
				Attachments: func() {
					ui.DynamicOn(count.Get, func(n int) {
						for i := range n {

							name := []string{"first.pdf", "second.pdf", "third.pdf"}[i]
							speechbubble.Attachment(speechbubble.AttachmentOptions{
								Name: prop.Str(name), OnOpen: func() { calls++ }})
						}
					})
				},
			})
		})
	}, testkit.WithSize(360, 700))
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if !tt.HasText("Show all") {
		t.Fatal("short text with overflowing attachments did not fold")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "first.pdf"); ok {
		t.Fatal("cropped preview exposed an attachment action")
	}
	r, _ := tt.Find("first.pdf")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + 10})
	if calls != 0 {
		t.Fatal("preview executed an attachment action before expansion")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Show all") {
		t.Fatal("Tab entered an inert attachment preview")
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(40 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleButton, "third.pdf"); ok {
		t.Fatal("opening animation exposed an attachment before the complete body was visible")
	}
	tt.Advance(time.Second)
	if !expanded.Peek() {
		t.Fatal("one disclosure did not expand the complete message")
	}
	if err := tt.Click("third.pdf"); err != nil || calls != 1 {
		t.Fatal("expanded attachment did not regain its action", err)
	}
	// A host collapse while a descendant has focus must leave focus reachable.
	expanded.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.Focused("Show all") {
		t.Fatal("collapse stranded focus inside the hidden content")
	}
	count.Set(1)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Show all") || tt.HasText("Show less") || tt.HasText("1 attachment") {
		t.Fatal("a short message with one small attachment was unnecessarily folded")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "first.pdf"); !ok || tt.FrameRequested() {
		t.Fatal("short complete message did not restore its action or settle")
	}
}

func TestBubbleCompleteContentCanOptOutFromInitialLayout(t *testing.T) {
	calls := 0
	tt := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{
			Text: prop.Str("All files"), PreviewLines: -1,
			Attachments: func() {
				for _, name := range []string{"first.pdf", "second.pdf", "third.pdf"} {

					speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str(name), OnOpen: func() { calls++ }})
				}
			},
		})
	}, testkit.WithSize(360, 700))
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if tt.HasText("Show all") || tt.HasText("Show less") {
		t.Fatal("opted-out complete message acquired a disclosure")
	}
	if err := tt.Click("third.pdf"); err != nil || calls != 1 {
		t.Fatal("initial full layout hid or disabled an attachment", err)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("complete message did not settle")
	}
}

func TestBubbleDisclosureOLEDStrokeWithoutLayoutShift(t *testing.T) {
	body := strings.Repeat("Keep this original line.\n", 9)
	for _, opts := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/hc=%t", opts.Mode, opts.HighContrast), func(t *testing.T) {
			app := theme.NewAppearance(opts)
			expanded := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(app.Tokens().Surface.Canvas)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{
						Text: prop.Str(body), Expanded: expanded,
						Attachments: func() {
							speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("notes.pdf"), Metadata: prop.Str("24 KB")})
						},
					})
				})
			}, testkit.WithSize(390, 520), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Advance(time.Second)

			sample := func() ([]byte, ui.Rect) {
				t.Helper()
				btn, ok := tt.AccessByRole(ui.RoleButton, "Show all")
				if !ok {
					t.Fatal("missing disclosure toggle")
				}
				b := btn.Bounds
				img := tt.Image()
				var pix []byte
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
				}
				return pix, b
			}

			restPix, restBounds := sample()
			cx, cy := restBounds.X+restBounds.W/2, restBounds.Y+restBounds.H/2
			tt.MoveTo(ui.Point{X: cx, Y: cy})
			hoverPix, hoverBounds := sample()
			if hoverBounds != restBounds {
				t.Fatalf("hover shifted disclosure bounds: %+v -> %+v", restBounds, hoverBounds)
			}
			if bytes.Equal(restPix, hoverPix) {
				t.Fatal("hover produced no visual feedback on disclosure toggle")
			}
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			pressPix, pressBounds := sample()
			if pressBounds != restBounds {
				t.Fatalf("press shifted disclosure bounds: %+v -> %+v", restBounds, pressBounds)
			}
			if bytes.Equal(hoverPix, pressPix) {
				t.Fatal("press produced no distinct visual feedback on disclosure toggle")
			}
			tt.Release(ui.Point{X: cx, Y: cy})
			if !expanded.Peek() {
				t.Fatal("releasing toggle did not expand message")
			}
		})
	}
}

func TestDisclosureShapingCacheUpdatesAcrossLocaleAndAttachments(t *testing.T) {
	expanded := ui.NewSignal(false)
	attachmentCount := ui.NewSignal(0)
	longText := strings.Repeat("Long message line to trigger speechbubble disclosure.\n", 14)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	tt := testkit.New(t, func() {
		ui.Current().SetTheme(app.Theme)
		ui.DynamicOn(attachmentCount.Get, func(n int) {
			speechbubble.Bubble(speechbubble.Options{
				Expanded:        expanded,
				PreviewLines:    4,
				AttachmentCount: n,
				Content:         func() { ui.Text(longText).Style(s.MinWidth(0)) },
			})
		})
	}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	enBtn, ok := tt.AccessByRole(ui.RoleButton, "Read more")
	if !ok {
		t.Fatal("expected English disclosure button")
	}
	// Repeated frames keep exact cached dimensions.
	tt.Frame()
	enBtn2, ok := tt.AccessByRole(ui.RoleButton, "Read more")
	if !ok || enBtn2.Bounds != enBtn.Bounds {
		t.Fatalf("repeat frame changed disclosure button bounds: %+v -> %+v", enBtn.Bounds, enBtn2.Bounds)
	}

	// Switching locale must invalidate cached label widths.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "展开全文"); !ok {
		t.Fatal("expected zh-Hans disclosure button after locale change")
	}

	// Switching back to English with attachments changes the toggle label and must re-measure cleanly.
	tt.SetLocale("en")
	attachmentCount.Set(2)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show all"); !ok {
		t.Fatal("expected attachment-aware disclosure button label")
	}
}
