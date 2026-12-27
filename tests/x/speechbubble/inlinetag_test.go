package speechbubble_test

import (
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

func makeTag(text, token, id string, kind speechbubble.InlineTagKind, detail string) speechbubble.InlineTag {
	start := strings.Index(text, token)
	return speechbubble.InlineTag{
		ID:     id,
		Start:  start,
		End:    start + len(token),
		Kind:   kind,
		Detail: detail,
	}
}

func TestInlineTagsRenderFourKindsAndCopyFidelity(t *testing.T) {
	body := "/review Run $visual-review on @x/speechbubble/inlinetag.go and @internal/gallery/ with [Image #1] and [Paste #1]."
	tags := []speechbubble.InlineTag{
		makeTag(body, "/review", "cmd", speechbubble.TagCommand, "Slash command"),
		makeTag(body, "$visual-review", "skill", speechbubble.TagSkill, "Visual review skill"),
		makeTag(body, "@x/speechbubble/inlinetag.go", "file", speechbubble.TagReference, "File reference"),
		makeTag(body, "@internal/gallery/", "dir", speechbubble.TagReference, "Directory reference"),
		makeTag(body, "[Image #1]", "img", speechbubble.TagAttachment, "1440x900 PNG"),
		makeTag(body, "[Paste #1]", "paste", speechbubble.TagAttachment, "42 lines snippet"),
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(body),
				InlineTags: tags,
			})
		})
	}, testkit.WithSize(720, 400))
	tt.Frame()

	for _, want := range []string{"/review", "$visual-review", "@x/speechbubble/inlinetag.go", "@internal/gallery/", "[Image #1]", "[Paste #1]"} {
		r, ok := tt.Find(want)
		if !ok || r.W <= 0 || r.H <= 0 {
			t.Fatalf("inline tag %q missing or empty bounds: ok=%v rect=%+v", want, ok, r)
		}
	}

	// Select all text inside the bubble and verify copy restores original text without U+FFFC.
	firstTag, _ := tt.Find("/review")
	tt.ClickAt(ui.Point{X: firstTag.X + firstTag.W + 6, Y: firstTag.Y + firstTag.H/2})
	tt.Command("selectAll")
	tt.Command("copy")
	if got := tt.Clipboard(); got != body {
		t.Fatalf("copied %q, want original %q", got, body)
	}
}

func TestInlineTagsZeroValuePlainTextFallback(t *testing.T) {
	body := "Plain message without any inline tags."
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{Text: prop.Str(body)})
		})
	}, testkit.WithSize(640, 300))
	tt.Frame()
	if !tt.HasText(body) {
		t.Fatalf("expected plain text %q, got %v", body, tt.Texts())
	}
}

func TestInlineTagsInvalidOutOfRangeOverlappingUnsorted(t *testing.T) {
	body := "中文前缀 /plan 检查 @x/speechbubble/bubble.go 完成"
	planStart := strings.Index(body, "/plan")
	refStart := strings.Index(body, "@x/speechbubble/bubble.go")
	var clicked []string

	tags := []speechbubble.InlineTag{
		// Unsorted: ref appears before cmd in slice.
		{ID: "ref", Start: refStart, End: refStart + len("@x/speechbubble/bubble.go"), Kind: speechbubble.TagReference, Label: "bubble.go"},
		// Invalid negative start.
		{ID: "neg", Start: -1, End: 3, Kind: speechbubble.TagCommand},
		// Invalid reversed/empty range.
		{ID: "empty", Start: planStart, End: planStart, Kind: speechbubble.TagCommand},
		// Out of range end.
		{ID: "oob", Start: planStart, End: len(body) + 10, Kind: speechbubble.TagCommand},
		// Mid-UTF-8 boundary (splits 3-byte Chinese rune at index 1).
		{ID: "bad-utf8", Start: 1, End: 4, Kind: speechbubble.TagSkill},
		// Valid command.
		{ID: "cmd", Start: planStart, End: planStart + len("/plan"), Kind: speechbubble.TagCommand},
		// Overlapping with cmd (must be ignored).
		{ID: "overlap", Start: planStart + 1, End: planStart + len("/plan") + 2, Kind: speechbubble.TagSkill, Label: "OVERLAP"},
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(body),
				InlineTags: tags,
				OnInlineTagClick: func(tag speechbubble.InlineTag) {
					clicked = append(clicked, tag.ID)
				},
			})
		})
	}, testkit.WithSize(640, 300))
	tt.Frame()

	if _, ok := tt.Find("OVERLAP"); ok {
		t.Fatal("overlapping tag should have been ignored")
	}
	if err := tt.Click("/plan"); err != nil {
		t.Fatalf("click /plan: %v", err)
	}
	if err := tt.Click("bubble.go"); err != nil {
		t.Fatalf("click custom label bubble.go: %v", err)
	}
	if len(clicked) != 2 || clicked[0] != "cmd" || clicked[1] != "ref" {
		t.Fatalf("clicked = %v, want [cmd ref]", clicked)
	}
}

func TestInlineTagsClickKeyboardDisabledAndReadOnly(t *testing.T) {
	body := "Run /plan with $skill and [Image #1]"
	tags := []speechbubble.InlineTag{
		makeTag(body, "/plan", "cmd", speechbubble.TagCommand, "Plan command"),
		{
			ID:       "skill",
			Start:    strings.Index(body, "$skill"),
			End:      strings.Index(body, "$skill") + len("$skill"),
			Kind:     speechbubble.TagSkill,
			Detail:   "Disabled skill",
			Disabled: true,
		},
		makeTag(body, "[Image #1]", "img", speechbubble.TagAttachment, "Image detail"),
	}

	var clicked []speechbubble.InlineTag
	readOnly := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			ui.DynamicOn(readOnly.Get, func(ro bool) {
				var onClick func(speechbubble.InlineTag)
				if !ro {
					onClick = func(tag speechbubble.InlineTag) {
						clicked = append(clicked, tag)
					}
				}
				speechbubble.Bubble(speechbubble.Options{
					Text:             prop.Str(body),
					InlineTags:       tags,
					OnInlineTagClick: onClick,
				})
			})
		})
	}, testkit.WithSize(640, 300))
	tt.Frame()

	// Clicking enabled tag fires callback.
	if err := tt.Click("/plan"); err != nil {
		t.Fatalf("click /plan: %v", err)
	}
	if len(clicked) != 1 || clicked[0].ID != "cmd" || clicked[0].Kind != speechbubble.TagCommand {
		t.Fatalf("unexpected click payload: %+v", clicked)
	}

	// Clicking disabled tag does not fire callback.
	if r, ok := tt.Find("$skill"); ok {
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if len(clicked) != 1 {
		t.Fatalf("disabled tag should not fire callback: %+v", clicked)
	}

	// Keyboard Tab reaches enabled tag and Enter activates it.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("[Image #1]") && !tt.Focused("/plan") {
		tt.Key(0, ui.KeyTab)
	}
	before := len(clicked)
	tt.Key(0, ui.KeyEnter)
	if len(clicked) != before+1 {
		t.Fatalf("expected Enter to activate focused inline tag; clicks before=%d after=%d", before, len(clicked))
	}

	// Read-only mode (OnInlineTagClick == nil) ignores clicks and removes keyboard focusability.
	readOnly.Set(true)
	tt.Frame()
	if r, ok := tt.Find("/plan"); ok {
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if len(clicked) != before+1 {
		t.Fatalf("read-only tag should not fire callback")
	}
}

func TestInlineTagsDisclosureCollapsedInertAndExpand(t *testing.T) {
	body := "/review Check @x/speechbubble/inlinetag.go\n\n" + strings.Repeat("Long message line to trigger disclosure folding.\n", 8)
	tags := []speechbubble.InlineTag{
		makeTag(body, "/review", "cmd", speechbubble.TagCommand, "Review"),
		makeTag(body, "@x/speechbubble/inlinetag.go", "file", speechbubble.TagReference, "File"),
	}
	expanded := ui.NewSignal(false)
	clicks := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:         prop.Str(body),
				PreviewLines: 3,
				Expanded:     expanded,
				InlineTags:   tags,
				OnInlineTagClick: func(speechbubble.InlineTag) {
					clicks++
				},
			})
		})
	}, testkit.WithSize(520, 600))
	tt.Frame()
	tt.Frame()

	// Collapsed preview must keep inline tags inert.
	if r, ok := tt.Find("/review"); ok {
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if clicks != 0 {
		t.Fatalf("collapsed inline tag fired %d clicks, want 0", clicks)
	}

	// Expand and verify inline tag becomes interactive after the disclosure transition settles.
	expanded.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("/review"); err != nil {
		t.Fatalf("click expanded /review: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("expanded inline tag clicks = %d, want 1", clicks)
	}
}

func TestInlineTagsNarrow390NoOverflowAndLineHeight(t *testing.T) {
	longRef := "@packages/conversation/components/messages/speech-bubble-inline-tag-renderer.go"
	body := "Inspect " + longRef + " in narrow layout."
	tags := []speechbubble.InlineTag{
		makeTag(body, longRef, "long-ref", speechbubble.TagReference, longRef),
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(body),
				InlineTags: tags,
			})
		})
	}, testkit.WithSize(390, 400))
	tt.Frame()
	tt.Frame()

	r, ok := tt.Find(longRef)
	if !ok {
		t.Fatalf("long inline tag not found")
	}
	if r.X < 0 || r.X+r.W > 390 {
		t.Fatalf("long inline tag overflowed 390px viewport: %+v", r)
	}

	// Verify single-line height with inline tag stays within body line height budget.
	plainTT := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{Text: prop.Str("Run command now")})
		})
	}, testkit.WithSize(640, 200))
	plainTT.Frame()
	plainRect, _ := plainTT.Find("Run command now")

	tagBody := "Run /plan now"
	tagTT := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(tagBody),
				InlineTags: []speechbubble.InlineTag{makeTag(tagBody, "/plan", "cmd", speechbubble.TagCommand, "")},
			})
		})
	}, testkit.WithSize(640, 200))
	tagTT.Frame()
	tagRect, ok := tagTT.Find("/plan")
	if !ok {
		t.Fatalf("inline tag /plan not found")
	}
	if tagRect.H > plainRect.H+1 {
		t.Fatalf("inline tag height %v exceeds plain line height %v", tagRect.H, plainRect.H)
	}
}

func TestInlineTagsQueuedOLEDUnframedRTLAndHiddenWindow(t *testing.T) {
	body := "/plan Check @x/speechbubble/ with [Image #1]"
	tags := []speechbubble.InlineTag{
		makeTag(body, "/plan", "cmd", speechbubble.TagCommand, "Command"),
		makeTag(body, "@x/speechbubble/", "dir", speechbubble.TagReference, "Directory"),
		makeTag(body, "[Image #1]", "img", speechbubble.TagAttachment, "Image"),
	}
	for _, tc := range []struct {
		name     string
		mode     theme.AppearanceMode
		queued   bool
		unframed bool
		rtl      bool
	}{
		{"light-queued", theme.AppearanceLight, true, false, false},
		{"dark-unframed", theme.AppearanceDark, false, true, false},
		{"oled-queued", theme.AppearanceBlack, true, false, false},
		{"rtl-light", theme.AppearanceLight, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				col := ui.Column().Style(s.Size(s.Fill), s.Padding(16))
				if tc.rtl {
					col.Direction(ui.RightToLeft)
				}
				col.Children(func() {
					speechbubble.Bubble(speechbubble.Options{
						Text:             prop.Str(body),
						Queued:           prop.Flag(tc.queued),
						Unframed:         tc.unframed,
						InlineTags:       tags,
						OnInlineTagClick: func(speechbubble.InlineTag) {},
					})
				})
			}, testkit.WithSize(480, 320))
			tt.Frame()
			if _, ok := tt.Find("/plan"); !ok {
				t.Fatalf("tag /plan missing in mode %s", tc.name)
			}
			tt.SetWindowHidden(true)
			tt.Frame()
			tt.SetWindowHidden(false)
			tt.Frame()
		})
	}
}

func TestInlineTagTintConcentrationLevels(t *testing.T) {
	body := "/plan check @x/speechbubble/inlinetag.go"
	tags := []speechbubble.InlineTag{
		makeTag(body, "/plan", "cmd", speechbubble.TagCommand, "Command"),
		makeTag(body, "@x/speechbubble/inlinetag.go", "file", speechbubble.TagReference, "File"),
	}
	for _, tc := range []struct {
		name string
		tint theme.Tint
	}{
		{"default-40", theme.Tint{}},
		{"mono-0", theme.TintPercent(0)},
		{"vivid-100", theme.TintPercent(100)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					speechbubble.Bubble(speechbubble.Options{
						Text:          prop.Str(body),
						InlineTags:    tags,
						InlineTagTint: tc.tint,
					})
				})
			}, testkit.WithSize(480, 240))
			tt.Frame()
			if _, ok := tt.Find("/plan"); !ok {
				t.Fatalf("tag /plan missing for tint %s", tc.name)
			}
		})
	}
	// Verify theme.TintTone math: 0% == neutral, 100% == full accent, unset == 40%.
	tok := theme.TokensFor(theme.Theme(false))
	base := tok.Accent.Teal
	if got := tok.TintTone(base, theme.TintPercent(0)); got != tok.Status.Neutral {
		t.Fatalf("0%% tint = %+v, want neutral %+v", got, tok.Status.Neutral)
	}
	if got := tok.TintTone(base, theme.TintPercent(100)); got != base {
		t.Fatalf("100%% tint = %+v, want base %+v", got, base)
	}
	def := tok.TintTone(base, theme.Tint{})
	exp40 := tok.TintTone(base, theme.TintPercent(40))
	if def != exp40 {
		t.Fatalf("unset tint = %+v, want 40%% %+v", def, exp40)
	}
	// Verify premultiplied Oklab mixing never produces a straight-alpha neon
	// bulge where intermediate percentages (e.g. 75%) exceed 95% or 100%.
	for _, dark := range []bool{false, true} {
		dtok := theme.TokensFor(theme.Theme(dark))
		backdrop := dtok.Surface.Raised
		chroma := func(c s.Color) int {
			comp := theme.Composite(c, backdrop)
			hi := max(int(comp.R), max(int(comp.G), int(comp.B)))
			lo := min(int(comp.R), min(int(comp.G), int(comp.B)))
			return hi - lo
		}
		chroma75 := chroma(dtok.TintTone(dtok.Accent.Teal, theme.TintPercent(75)).Surface)
		chroma95 := chroma(dtok.TintTone(dtok.Accent.Teal, theme.TintPercent(95)).Surface)
		chroma100 := chroma(dtok.TintTone(dtok.Accent.Teal, theme.TintPercent(100)).Surface)
		if chroma75 > chroma95 || chroma95 > chroma100 {
			t.Fatalf("dark=%v surface chroma bulge: 75%%=%d, 95%%=%d, 100%%=%d", dark, chroma75, chroma95, chroma100)
		}
	}
}

func TestInlineTagsDuplicateAndAnonymousKeysNoPanic(t *testing.T) {
	body := "/a /b /c /d /e"
	tags := []speechbubble.InlineTag{
		makeTag(body, "/a", "x", speechbubble.TagCommand, ""),
		makeTag(body, "/b", "x", speechbubble.TagCommand, ""),
		makeTag(body, "/c", "x-1", speechbubble.TagCommand, ""),
		makeTag(body, "/d", "", speechbubble.TagSkill, ""),
		makeTag(body, "/e", "pos-0", speechbubble.TagReference, ""),
	}
	var clicked []string
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(body),
				InlineTags: tags,
				OnInlineTagClick: func(tag speechbubble.InlineTag) {
					clicked = append(clicked, tag.ID)
				},
			})
		})
	}, testkit.WithSize(640, 240))
	tt.Frame()
	if err := tt.Click("/c"); err != nil {
		t.Fatalf("click /c: %v", err)
	}
	if err := tt.Click("/e"); err != nil {
		t.Fatalf("click /e: %v", err)
	}
	if len(clicked) != 2 || clicked[0] != "x-1" || clicked[1] != "pos-0" {
		t.Fatalf("clicked = %v, want [x-1 pos-0]", clicked)
	}
}

func TestInlineTagsAnonymousReplacementCancelsPress(t *testing.T) {
	body := "Run /foo now"
	tags := []speechbubble.InlineTag{
		{Start: strings.Index(body, "/foo"), End: strings.Index(body, "/foo") + len("/foo"), Kind: speechbubble.TagCommand},
	}
	var clicked []string
	rev := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			ui.DynamicOn(rev.Get, func(_ int) {
				curBody := body
				curTags := tags
				speechbubble.Bubble(speechbubble.Options{
					Text:       prop.Str(curBody),
					InlineTags: curTags,
					OnInlineTagClick: func(tag speechbubble.InlineTag) {
						clicked = append(clicked, curBody[tag.Start:tag.End])
					},
				})
			})
		})
	}, testkit.WithSize(480, 200))
	tt.Frame()
	r, ok := tt.Find("/foo")
	if !ok {
		t.Fatal("missing /foo")
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	// Replace anonymous /foo with /bar while pointer is held down.
	body = "Run /bar now"
	tags = []speechbubble.InlineTag{
		{Start: strings.Index(body, "/bar"), End: strings.Index(body, "/bar") + len("/bar"), Kind: speechbubble.TagCommand},
	}
	rev.Set(1)
	tt.Frame()
	tt.Release(ui.Point{X: cx, Y: cy})
	if len(clicked) != 0 {
		t.Fatalf("replacing anonymous tag mid-press should not activate replacement, got %v", clicked)
	}
}

func TestInlineTagsPressThenCollapseOrHideSuppressesClick(t *testing.T) {
	body := "/review Check @x/speechbubble/inlinetag.go\n\n" + strings.Repeat("Long line to trigger disclosure overflow.\n", 8)
	tags := []speechbubble.InlineTag{
		makeTag(body, "/review", "cmd", speechbubble.TagCommand, "Review"),
	}
	expanded := ui.NewSignal(true)
	clicks := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:         prop.Str(body),
				PreviewLines: 3,
				Expanded:     expanded,
				InlineTags:   tags,
				OnInlineTagClick: func(speechbubble.InlineTag) {
					clicks++
				},
			})
		})
	}, testkit.WithSize(520, 600))
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	r, ok := tt.Find("/review")
	if !ok {
		t.Fatal("missing /review")
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	// Press while expanded, collapse before release -> must not fire.
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	expanded.Set(false)
	tt.Frame()
	tt.Release(ui.Point{X: cx, Y: cy})
	if clicks != 0 {
		t.Fatalf("press->collapse->release fired %d clicks, want 0", clicks)
	}

	// Re-expand, press, hide window before release -> must not fire.
	expanded.Set(true)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	r, _ = tt.Find("/review")
	cx, cy = r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Release(ui.Point{X: cx, Y: cy})
	if clicks != 0 {
		t.Fatalf("press->hide->release fired %d clicks, want 0", clicks)
	}

	// Focused chip after SetWindowHidden(true) must not accept Enter.
	tt.SetWindowHidden(false)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if clicks != 0 {
		t.Fatalf("hidden window Enter fired %d clicks, want 0", clicks)
	}
}

func TestInlineTagsManyChipsSub43WidthAndInheritedDisabled(t *testing.T) {
	// 70 distinct chips must render cleanly across repeated frames without cache thrashing.
	var b strings.Builder
	var tags []speechbubble.InlineTag
	for i := range 70 {
		if i > 0 {
			b.WriteByte(' ')
		}
		tok := strings.Repeat("t", 1) + string(rune('a'+i%26)) + string(rune('0'+i/26))
		start := b.Len()
		b.WriteString(tok)
		tags = append(tags, speechbubble.InlineTag{
			ID:    tok,
			Start: start,
			End:   b.Len(),
			Kind:  speechbubble.InlineTagKind(i % 4),
		})
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:         prop.Str(b.String()),
				PreviewLines: -1,
				InlineTags:   tags,
			})
		})
	}, testkit.WithSize(640, 800))
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("ta0"); !ok {
		t.Fatal("missing first of 70 chips")
	}

	// Sub-43 DIP unframed bubble and disabled ancestor must render cleanly and block clicks.
	body := "Run /very-long-command"
	oneTag := []speechbubble.InlineTag{makeTag(body, "/very-long-command", "cmd", speechbubble.TagCommand, "")}
	clicks := 0
	narrowTT := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(true).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(body),
				Unframed:   true,
				MaxWidth:   25,
				InlineTags: oneTag,
				OnInlineTagClick: func(speechbubble.InlineTag) {
					clicks++
				},
			})
		})
	}, testkit.WithSize(25, 160))
	narrowTT.Frame()
	if r, ok := narrowTT.Find("/very-long-command"); ok {
		if r.W > 26 {
			t.Fatalf("sub-43 chip width %v exceeded 25 DIP bubble", r.W)
		}
		narrowTT.ClickAt(r.Center())
	}
	if clicks != 0 {
		t.Fatalf("disabled ancestor allowed %d clicks, want 0", clicks)
	}
}

func TestInlineTagsCopyUnicodeAstralAndLiteralObjectChar(t *testing.T) {
	body := "中文 🚀 /plan \uFFFC 结尾"
	tags := []speechbubble.InlineTag{
		makeTag(body, "/plan", "cmd", speechbubble.TagCommand, ""),
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(body),
				InlineTags: tags,
			})
		})
	}, testkit.WithSize(640, 200))
	tt.Frame()
	r, ok := tt.Find("/plan")
	if !ok {
		t.Fatal("missing /plan")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W + 4, Y: r.Y + r.H/2})
	tt.Command("selectAll")
	tt.Command("copy")
	if got := tt.Clipboard(); got != body {
		t.Fatalf("copied %q, want %q", got, body)
	}
}

func TestInlineTagsDuplicateIDSwapCancelsPress(t *testing.T) {
	for _, mode := range []string{"pointer", "space"} {
		t.Run(mode, func(t *testing.T) {
			swapped := ui.NewSignal(false)
			var clicks []string
			h := testkit.New(t, func() {
				speechbubble.Bubble(speechbubble.Options{
					Text: prop.Str("aa bb"), PreviewLines: -1,
					InlineTagsReader: func() []speechbubble.InlineTag {
						first, second := "111", "222"
						if swapped.Get() {
							first, second = second, first
						}
						return []speechbubble.InlineTag{{ID: "shared", End: 2, Label: first}, {ID: "shared", Start: 3, End: 5, Label: second}}
					},
					OnInlineTagClick: func(tag speechbubble.InlineTag) { clicks = append(clicks, tag.Label) },
				})
			}, testkit.WithReduceMotion(true))
			h.Frame()
			p := h.MustAccessByRole(ui.RoleButton, "111").Bounds.Center()
			if mode == "pointer" {
				h.Press(p, 0)
			} else {
				h.Key(0, ui.KeyTab)
				if !h.Focused("111") {
					t.Fatal("first tag did not receive focus")
				}
				h.KeyPress(0, ui.KeySpace)
			}
			swapped.Set(true)
			h.Frame()
			if mode == "pointer" {
				h.Release(p)
			} else {
				h.KeyRelease(0, ui.KeySpace)
			}
			if len(clicks) != 0 {
				t.Fatalf("swap activated %v", clicks)
			}
			h.MustClickRole(ui.RoleButton, "222")
			if len(clicks) != 1 || clicks[0] != "222" {
				t.Fatalf("fresh press activated %v", clicks)
			}
		})
	}
}
