package speechbubble_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBubbleDefaultDisclosureFoldsAttachmentsAndKeepsOriginalCopy(t *testing.T) {
	body := strings.Repeat("Keep this original line.\n", 9)
	expanded := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("message")
			speechbubble.Bubble(c, speechbubble.Options{
				Text: body, Expanded: &expanded, Metadata: "Turn 8",
				Attachments: func() {
					speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: "notes.pdf", Metadata: "24 KB"})
				},
				Actions: func() { button.CopyButton(c, "Copy original", body, button.CopyButtonOptions{}) },
			})
		})
	}, 390, 900)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	before, ok := tt.Find("Turn 8")
	_, attachmentVisible := tt.AccessByRole(ui.RoleGroup, "notes.pdf")
	if !ok || !tt.HasText("Show all") || expanded || attachmentVisible {
		t.Fatal("long message did not fold its attachment together with the body")
	}
	if err := tt.Click("Copy original"); err != nil || tt.Clipboard() != body {
		t.Fatal("folded copy lost the original body", err)
	}
	if err := tt.Click("Show all"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	after, _ := tt.Find("Turn 8")
	_, attachmentVisible = tt.AccessByRole(ui.RoleGroup, "notes.pdf")
	if !expanded || !attachmentVisible || after.Y <= before.Y || !tt.HasText("Show less") {
		t.Fatal("disclosure did not reveal the complete body above the attachment")
	}
	body += "An appended line."
	tt.Frame()
	if !expanded || !tt.HasText("Show less") {
		t.Fatal("message update reset expansion")
	}
	if err := tt.Click("Show less"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	_, attachmentVisible = tt.AccessByRole(ui.RoleGroup, "notes.pdf")
	if expanded || !tt.HasText("Turn 8") || attachmentVisible || tt.FramePending() {
		t.Fatal("collapse failed to hide the complete body or settle")
	}
}

func TestBubbleDisclosureUsesMeasuredLinesAndRetainsKeyedLocalState(t *testing.T) {
	order := []string{"long", "short"}
	text := strings.Repeat("长消息 English words retain their full value. ", 12)
	width := float32(200)
	lines := 2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			for _, id := range order {
				c.Key(id)
				body := "Hi"
				if id == "long" {
					body = text
				}
				speechbubble.Bubble(c, speechbubble.Options{Text: body, MaxWidth: width, PreviewLines: lines})
			}
		})
	}, 900, 1400)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Read more"); !ok {
		t.Fatal("wrapped text was not folded")
	}
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	order[0], order[1] = order[1], order[0]
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Show less") || !tt.HasText("Hi") {
		t.Fatal("keyed reorder lost local expansion")
	}
	text, width, lines = "A few words fit on one line at this width.", 800, 2
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Read more") || tt.HasText("Show less") {
		t.Fatal("short text acquired an unnecessary disclosure")
	}
	width = 160
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Show less") {
		t.Fatal("width change lost retained expansion intent")
	}
	lines = -1
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Read more") || tt.HasText("Show less") {
		t.Fatal("negative line budget did not opt out of folding")
	}
}

func TestBubbleShortTextAndFilesShareOneInertPreview(t *testing.T) {
	expanded, count, calls := false, 3, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			c.Key("message")
			speechbubble.Bubble(c, speechbubble.Options{
				Text: "Here are the files.", Expanded: &expanded,
				AttachmentCount: count,
				Attachments: func() {
					for i := range count {
						c.Key(i)
						name := []string{"first.pdf", "second.pdf", "third.pdf"}[i]
						speechbubble.Attachment(c, speechbubble.AttachmentOptions{
							Name: name, OnOpen: func() { calls++ },
						})
					}
				},
			})
		})
	}, 360, 700)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if !tt.HasText("Show all") {
		t.Fatal("short text with overflowing attachments did not fold")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "first.pdf"); ok {
		t.Fatal("cropped preview exposed an attachment action")
	}
	r, _ := tt.Find("first.pdf")
	tt.ClickAt(r.X+r.W/2, r.Y+10)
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
	if !expanded {
		t.Fatal("one disclosure did not expand the complete message")
	}
	if err := tt.Click("third.pdf"); err != nil || calls != 1 {
		t.Fatal("expanded attachment did not regain its action", err)
	}
	// A host collapse while a descendant has focus must leave focus reachable.
	expanded = false
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.Focused("Show all") {
		t.Fatal("collapse stranded focus inside the hidden content")
	}
	count = 1
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Show all") || tt.HasText("Show less") || tt.HasText("1 attachment") {
		t.Fatal("a short message with one small attachment was unnecessarily folded")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "first.pdf"); !ok || tt.FramePending() {
		t.Fatal("short complete message did not restore its action or settle")
	}
}

func TestBubbleCompleteContentCanOptOutFromInitialLayout(t *testing.T) {
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		speechbubble.Bubble(c, speechbubble.Options{
			Text: "All files", PreviewLines: -1,
			Attachments: func() {
				for _, name := range []string{"first.pdf", "second.pdf", "third.pdf"} {
					c.Key(name)
					speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: name, OnOpen: func() { calls++ }})
				}
			},
		})
	}, 360, 700)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if tt.HasText("Show all") || tt.HasText("Show less") {
		t.Fatal("opted-out complete message acquired a disclosure")
	}
	if err := tt.Click("third.pdf"); err != nil || calls != 1 {
		t.Fatal("initial full layout hid or disabled an attachment", err)
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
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
			expanded := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(16).Background(app.Tokens().Surface.Canvas).Children(func() {
					c.Key("message")
					speechbubble.Bubble(c, speechbubble.Options{
						Text: body, Expanded: &expanded,
						Attachments: func() {
							speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: "notes.pdf", Metadata: "24 KB"})
						},
					})
				})
			}, 390, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
			tt.Move(cx, cy)
			hoverPix, hoverBounds := sample()
			if hoverBounds != restBounds {
				t.Fatalf("hover shifted disclosure bounds: %+v -> %+v", restBounds, hoverBounds)
			}
			if bytes.Equal(restPix, hoverPix) {
				t.Fatal("hover produced no visual feedback on disclosure toggle")
			}
			tt.Press(cx, cy)
			pressPix, pressBounds := sample()
			if pressBounds != restBounds {
				t.Fatalf("press shifted disclosure bounds: %+v -> %+v", restBounds, pressBounds)
			}
			if bytes.Equal(hoverPix, pressPix) {
				t.Fatal("press produced no distinct visual feedback on disclosure toggle")
			}
			tt.Release(cx, cy)
			if !expanded {
				t.Fatal("releasing toggle did not expand message")
			}
		})
	}
}

func TestDisclosureShapingCacheUpdatesAcrossLocaleAndAttachments(t *testing.T) {
	expanded := false
	attachmentCount := 0
	longText := strings.Repeat("Long message line to trigger speechbubble disclosure.\n", 14)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		c.SetTheme(app.Theme)
		speechbubble.Bubble(c.Key("bubble"), speechbubble.Options{
			Expanded:        &expanded,
			PreviewLines:    4,
			AttachmentCount: attachmentCount,
			Content:         func() { ui.Text(c, longText).MinWidth(0) },
		})
	}, 360, 420)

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
	attachmentCount = 2
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show all"); !ok {
		t.Fatal("expected attachment-aware disclosure button label")
	}
}
