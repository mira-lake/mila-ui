package textarea_test

import (
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextAreaKeepsInsetsClearWhileScrolled(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := strings.Repeat("Scrollable text with ascenders and descenders\n", 20)
		var scroll ui.ScrollState
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(320).Padding(12).Children(func() {
				textarea.TextArea(c, &value, textarea.Options{
					Label: "Draft", MinLines: 3, MaxLines: 4,
				}).TrackScroll(&scroll)
			})
		}, 340, 170)
		box, _ := tt.Find("Draft")
		tt.Scroll(box.X+50, box.Y+20, 0, 32)
		if scroll.Y <= 0 {
			t.Fatal("expected an internally scrolled draft")
		}
		inset := theme.TokensFor(theme.Theme(dark)).Surface.Inset
		want := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
		img := tt.Image()
		for dy := 1; dy <= 8; dy++ {
			for x := int(box.X) + 12; x < int(box.X+box.W)-12; x++ {
				for _, y := range []int{int(box.Y) + dy, int(box.Y+box.H) - 1 - dy} {
					if got := img.RGBAAt(x, y); got != want {
						t.Fatalf("dark=%v scroll=%v: text spilled into the inset at (%d,%d): got %v, want %v", dark, scroll.Y, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestTextAreaGrowsForWrappedTextCapsScrollsAndShrinks(t *testing.T) {
	value := ""
	width := float32(320)
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(width).Children(func() {
			c.Key("draft")
			textarea.TextArea(c, &value, textarea.Options{Label: "Draft"}).TrackScroll(&scroll)
		})
	}, 600, 600)
	initial, _ := tt.Find("Draft")
	value = strings.Repeat("多行文字自动折行 ", 12)
	tt.Frame()
	wrapped, _ := tt.Find("Draft")
	if wrapped.H <= initial.H || strings.Contains(value, "\n") {
		t.Fatalf("unbroken paragraph did not grow: initial=%v wrapped=%v", initial, wrapped)
	}
	value = strings.Repeat("正文\n", 40)
	tt.Frame()
	capped, _ := tt.Find("Draft")
	if capped.H < wrapped.H || scroll.MaxY <= 0 {
		t.Fatalf("long draft did not scroll at its cap: bounds=%v scroll=%+v", capped, scroll)
	}
	value += strings.Repeat("extra\n", 40)
	tt.Frame()
	longer, _ := tt.Find("Draft")
	if longer.H != capped.H {
		t.Fatalf("height kept growing: %v -> %v", capped.H, longer.H)
	}
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyHome)
	tt.Scroll(capped.X+capped.W/2, capped.Y+capped.H/2, 0, 150)
	if scroll.Y <= 0 {
		t.Fatal("wheel did not scroll the text inside the editor")
	}
	value = "短文"
	tt.Frame()
	short, _ := tt.Find("Draft")
	if short.H != initial.H {
		t.Fatalf("deletion did not shrink: %v, want %v", short.H, initial.H)
	}
	value = strings.Repeat("word ", 24)
	tt.Frame()
	wide, _ := tt.Find("Draft")
	width = 160
	tt.Frame()
	narrow, _ := tt.Find("Draft")
	if narrow.H <= wide.H || narrow.H > capped.H {
		t.Fatalf("width did not reflow within bounds: wide=%v narrow=%v cap=%v", wide, narrow, capped.H)
	}
}

func TestTextAreaNativeNewlineUndoAndReadOnly(t *testing.T) {
	value := ""
	o := textarea.Options{Label: "Draft", Placeholder: "Write here", MinLines: 4, MaxLines: 4}
	var handle ui.Handle
	submits := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			c.Key("draft")
			textarea.TextArea(c, &value, o).Bind(&handle).OnSubmit(func() { submits++ })
		})
	}, 390, 400)
	initial, _ := tt.Access("Draft")
	if !initial.Multiline || initial.Placeholder != "Write here" || value != "" {
		t.Fatalf("missing native multiline semantics: %+v", initial)
	}
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("中文")
	tt.Key(0, ui.KeyEnter)
	tt.Type("second")
	if value != "中文\nsecond" || submits != 0 {
		t.Fatalf("Enter submitted instead of inserting newline: %q, submits=%d", value, submits)
	}
	// Changing bounds must keep the same editor, focus and native undo history.
	o.MinLines, o.MaxLines = 3, 8
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value == "中文\nsecond" {
		t.Fatal("sizing change discarded native undo")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	if value != "中文\nsecond" {
		t.Fatalf("native redo lost content: %q", value)
	}
	o.ReadOnly, o.Invalid = true, true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("replace")
	readOnly, _ := tt.Access("Draft")
	if !readOnly.ReadOnly || !readOnly.Invalid || tt.Clipboard() != value || value != "中文\nsecond" {
		t.Fatalf("read-only copy/edit contract failed: %+v, %q", readOnly, value)
	}
	o.Disabled = true
	tt.Frame()
	disabled, _ := tt.Access("Draft")
	if !disabled.Disabled {
		t.Fatal("disabled state was not exposed")
	}
	// An explicit caller replacement works even when current text is nonempty.
	o.Disabled = false
	value = "调用方替换正文"
	tt.Frame()
	replaced, _ := tt.Access("Draft")
	if replaced.Value != value {
		t.Fatalf("host replacement was blocked: %+v", replaced)
	}
}

func TestTextAreaFixedHeightKeepsFullDraft(t *testing.T) {
	value := "short"
	o := textarea.Options{Label: "Draft", MinLines: 4, MaxLines: 4}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() { textarea.TextArea(c, &value, o) })
	}, 390, 400)
	before, _ := tt.Find("Draft")
	value = strings.Repeat("long draft\n", 50)
	tt.Frame()
	after, _ := tt.Access("Draft")
	if before.H != after.Bounds.H || after.Value != value {
		t.Fatal("fixed height grew or truncated the draft")
	}
}

func TestTextAreaLineBounds(t *testing.T) {
	opts := textarea.Options{Label: "Draft"}
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() { textarea.TextArea(c, &value, opts) })
	}, 390, 500)
	height := func(t *testing.T, valueToSet string, minLines, maxLines int) float32 {
		t.Helper()
		value, opts.MinLines, opts.MaxLines = valueToSet, minLines, maxLines
		tt.Frame()
		editor, ok := tt.Access("Draft")
		if !ok || editor.Value != valueToSet || value != valueToSet {
			t.Fatalf("line bounds changed the host's draft: editor=%+v value=%q", editor, value)
		}
		return editor.Bounds.H
	}
	draft := strings.Repeat("e\u0301 👩‍💻\n", 20)
	for _, tc := range []struct {
		name               string
		value              string
		minLines, maxLines int
		wantLines          int
	}{
		{"default minimum", "", -1, 0, 3},
		{"default maximum", draft, 0, -1, 8},
		{"maximum below minimum", draft, 4, 2, 4},
		{"default maximum below minimum", "", 9, 0, 9},
		{"trailing blank line", "正文\n", 1, 8, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := height(t, tc.value, tc.minLines, tc.maxLines)
			want := height(t, "", tc.wantLines, tc.wantLines)
			if got != want {
				t.Fatalf("height = %v, want %v", got, want)
			}
		})
	}
}

func TestTextAreaHostValueAndComposition(t *testing.T) {
	const initial = "e\u0301 👩‍💻"
	value := initial
	var changes []string
	var composing bool
	opts := textarea.Options{Label: "Draft", MinLines: 1}
	tt := ui.NewTester(func(c *ui.Context) {
		editor := textarea.TextArea(c.Key("draft"), &value, opts)
		composing = editor.Composing()
		editor.OnChange(func() { changes = append(changes, value) })
	}, 420, 400)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("zhong", 5)
	opts.Invalid, opts.MaxLines = true, 4
	tt.Frame()
	if !composing || !tt.Focused("Draft") || value != initial || len(changes) != 0 {
		t.Fatalf("preedit leaked into the host or lost focus: composing=%t value=%q changes=%q", composing, value, changes)
	}
	tt.Type("中")
	if composing || value != initial+"中" || len(changes) != 1 || changes[0] != value {
		t.Fatalf("commit did not notify once: composing=%t value=%q changes=%q", composing, value, changes)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value != initial {
		t.Fatalf("one undo did not restore the previous draft: %q", value)
	}

	tt.Compose("wen", 3)
	changes = nil
	value = "宿主替换\n第二行"
	tt.Frame()
	if composing || !tt.Focused("Draft") || value != "宿主替换\n第二行" || len(changes) != 0 {
		t.Fatalf("host replacement lost ownership: composing=%t value=%q changes=%q", composing, value, changes)
	}
}

func TestTextAreaEditorStopsTakingInputWhenDisabledOrUnmounted(t *testing.T) {
	first, second := "first", "second"
	showFirst := true
	firstOpts := textarea.Options{Label: "First"}
	tt := ui.NewTester(func(c *ui.Context) {
		if showFirst {
			textarea.TextArea(c.Key("first"), &first, firstOpts)
		}
		textarea.TextArea(c.Key("second"), &second, textarea.Options{Label: "Second"})
	}, 400, 400)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("pending", 7)
	firstOpts.Disabled = true
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("disabled editor still owns native input")
	}
	tt.Type("blocked")
	firstOpts.Disabled = false
	tt.Frame()
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Compose("pending", 7)
	showFirst = false
	tt.Frame()
	tt.Frame()
	tt.Type("unmounted")
	if first != "first" || second != "second" {
		t.Fatalf("input reached a disabled, absent or unfocused editor: first=%q second=%q", first, second)
	}
	showFirst = true
	tt.Frame()
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if first != "first" || second != "second!" {
		t.Fatalf("editor identity leaked after remount: first=%q second=%q", first, second)
	}
}

func TestTextAreaBorderlessTransparentNoMaskAutoGrowScrollAndHooks(t *testing.T) {
	surface := ui.Hex("#203040")
	wantSurface := color.RGBA{R: surface.R, G: surface.G, B: surface.B, A: 255}
	highlight := ui.Hex("#f59e0b")

	value := ""
	invalid := false
	var handle ui.Handle
	var scroll ui.ScrollState
	var changes []string
	var pasted []string
	var enterIntercepted int
	var composing bool
	var ranges []ui.TextRange

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(300).Padding(16).Background(surface).Children(func() {
			c.Key("embedded")
			ed := textarea.TextArea(c, &value, textarea.Options{
				Label:       "Prompt",
				Placeholder: "Ask anything",
				MinLines:    1,
				MaxLines:    4,
				Invalid:     invalid,
				Borderless:  true,
			}).Bind(&handle).TrackScroll(&scroll).
				OnChange(func() { changes = append(changes, value) }).
				OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEnter && k.Mods == 0 {
						enterIntercepted++
						return true
					}
					return false
				}).
				OnPaste(func(text string) bool {
					pasted = append(pasted, text)
					return true
				})
			if len(ranges) > 0 {
				ed.TextRanges(ranges...)
			}
			composing = ed.Composing()
		})
	}, 360, 260)

	initial, ok := tt.Find("Prompt")
	if !ok {
		t.Fatal("borderless textarea not found")
	}
	// Unfocused: transparent face and no border on all four corners.
	img := tt.Image()
	for _, pt := range [][2]int{
		{int(initial.X), int(initial.Y)},
		{int(initial.X + initial.W - 1), int(initial.Y)},
		{int(initial.X), int(initial.Y + initial.H - 1)},
		{int(initial.X + initial.W - 1), int(initial.Y + initial.H - 1)},
	} {
		if got := img.RGBAAt(pt[0], pt[1]); got != wantSurface {
			t.Fatalf("unfocused borderless corner (%d,%d) painted %v, want parent surface %v", pt[0], pt[1], got, wantSurface)
		}
	}

	if err := tt.Click("Prompt"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Prompt") {
		t.Fatal("borderless textarea did not take focus")
	}

	// Focused + Invalid: no border, no focus ring outside the box, and no Inset fill.
	// (x == initial.X holds the blinking caret when Padding is 0.)
	invalid = true
	tt.Frame()
	if info, ok := tt.Access("Prompt"); !ok || !info.Invalid || !info.Multiline {
		t.Fatalf("borderless invalid semantics missing: %+v found=%v", info, ok)
	}
	img = tt.Image()
	for _, pt := range [][2]int{
		{int(initial.X) - 2, int(initial.Y) - 2},
		{int(initial.X + initial.W/2), int(initial.Y) - 2},
		{int(initial.X + initial.W + 1), int(initial.Y + initial.H/2)},
		{int(initial.X + initial.W - 1), int(initial.Y)},
		{int(initial.X + initial.W - 1), int(initial.Y + initial.H - 1)},
		{int(initial.X + initial.W/2), int(initial.Y)},
	} {
		if got := img.RGBAAt(pt[0], pt[1]); got != wantSurface {
			t.Fatalf("focused invalid borderless pixel (%d,%d) painted %v, want parent surface %v", pt[0], pt[1], got, wantSurface)
		}
	}

	// Native OnTextKey, Shift+Enter newline, OnChange, OnPaste, Composing all work directly.
	tt.Type("hello")
	tt.Key(0, ui.KeyEnter)
	if enterIntercepted != 1 || value != "hello" {
		t.Fatalf("OnTextKey failed: intercepted=%d value=%q", enterIntercepted, value)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("world")
	if value != "hello\nworld" || len(changes) == 0 {
		t.Fatalf("Shift+Enter or OnChange failed: value=%q changes=%q", value, changes)
	}
	tt.SetClipboard("pasted-snippet")
	tt.Key(ui.Ctrl, ui.KeyV)
	if len(pasted) != 1 || pasted[0] != "pasted-snippet" || value != "hello\nworld" {
		t.Fatalf("OnPaste interception failed: pasted=%q value=%q", pasted, value)
	}
	tt.Compose("ni", 2)
	if !composing {
		t.Fatal("Composing() did not report active IME composition on borderless editor")
	}
	tt.Compose("", 0)

	// TextRanges highlight renders directly on the borderless editor.
	beforeRange := append([]byte(nil), tt.Image().Pix...)
	ranges = []ui.TextRange{{Start: 0, End: 5, Color: highlight, Weight: 600}}
	tt.Frame()
	img = tt.Image()
	if string(beforeRange) == string(img.Pix) {
		t.Fatal("TextRanges styling did not change rendered pixels in borderless mode")
	}
	foundHighlight := false
	for y := int(initial.Y); y < int(initial.Y+initial.H) && !foundHighlight; y++ {
		for x := int(initial.X); x < int(initial.X+initial.W); x++ {
			got := img.RGBAAt(x, y)
			if got.R > got.B+40 && got != wantSurface {
				foundHighlight = true
				break
			}
		}
	}
	if !foundHighlight {
		t.Fatal("TextRanges color did not tint glyphs in borderless mode")
	}
	ranges = nil

	// Visual wrapping, auto-grow up to MaxLines, internal scroll, and no Inset scroll mask.
	value = strings.Repeat("wrapped borderless content line ", 6)
	tt.Frame()
	wrapped, _ := tt.Find("Prompt")
	if wrapped.H <= initial.H {
		t.Fatalf("borderless editor did not auto-grow: initial=%v wrapped=%v", initial, wrapped)
	}
	value = strings.Repeat("line\n", 16)
	tt.Frame()
	capped, _ := tt.Find("Prompt")
	if scroll.MaxY <= 0 {
		t.Fatalf("borderless editor did not enable internal scroll at cap: bounds=%v scroll=%+v", capped, scroll)
	}
	tt.Scroll(capped.X+capped.W/2, capped.Y+capped.H/2, 0, 48)
	if scroll.Y <= 0 {
		t.Fatal("wheel did not scroll borderless editor")
	}
	inset := theme.TokensFor(theme.Theme(true)).Surface.Inset
	insetRGBA := color.RGBA{R: inset.R, G: inset.G, B: inset.B, A: 255}
	img = tt.Image()
	for x := int(capped.X) + 12; x < int(capped.X+capped.W)-12; x++ {
		if got := img.RGBAAt(x, int(capped.Y)+2); got == insetRGBA {
			t.Fatalf("borderless editor painted an Inset scroll mask pixel %v at (%d,%d)", got, x, int(capped.Y)+2)
		}
	}
}

func TestTextAreaFillHeightFillsContainerAndScrollsInternally(t *testing.T) {
	value := "short"
	var scroll ui.ScrollState
	bounded := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		col := ui.Column(c).Width(320)
		if bounded {
			col.Height(320)
		}
		col.Children(func() {
			ui.Box(c).Height(40).Shrink(0)
			c.Key("expanded")
			textarea.TextArea(c, &value, textarea.Options{
				Label:      "Expanded",
				MinLines:   2,
				MaxLines:   4,
				Borderless: true,
				FillHeight: true,
			}).TrackScroll(&scroll)
			ui.Box(c).Height(44).Shrink(0)
		})
	}, 360, 400)

	const wantFilledH = float32(320 - 40 - 44)
	shortBox, ok := tt.Find("Expanded")
	if !ok || shortBox.H != wantFilledH {
		t.Fatalf("FillHeight short draft bounds = %+v, want H=%v", shortBox, wantFilledH)
	}

	value = strings.Repeat("expanded draft line\n", 40)
	tt.Frame()
	longBox, _ := tt.Find("Expanded")
	if longBox.H != wantFilledH || scroll.MaxY <= 0 {
		t.Fatalf("FillHeight long draft did not stay bounded and scroll: bounds=%+v scroll=%+v", longBox, scroll)
	}
	tt.Scroll(longBox.X+longBox.W/2, longBox.Y+longBox.H/2, 0, 120)
	if scroll.Y <= 0 {
		t.Fatal("FillHeight editor did not scroll via wheel")
	}

	// Unbounded parent falls back cleanly to MinLines/MaxLines without collapsing to zero.
	bounded = false
	tt.Frame()
	fallback, _ := tt.Find("Expanded")
	if fallback.H <= 0 || fallback.H >= wantFilledH {
		t.Fatalf("unbounded FillHeight fallback bounds = %+v, want positive bounded line height < %v", fallback, wantFilledH)
	}
}

func TestTextAreaStandaloneInvalidBorderUsesDangerColor(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, ao := range appearances {
		name := string(ao.Mode)
		if ao.HighContrast {
			name += "-hc"
		}
		t.Run(name, func(t *testing.T) {
			app := theme.NewAppearance(ao)
			tok := app.Tokens()
			value := "draft"
			refVal := "draft"
			invalid := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Width(300).Padding(16).Gap(12).Background(tok.Surface.Canvas).Children(func() {
					c.Key("ref")
					input.Input(c, &refVal, input.Options{
						Label:   "Reference",
						Invalid: true,
					})
					c.Key("notes")
					textarea.TextArea(c, &value, textarea.Options{
						Label:   "Notes",
						Invalid: invalid,
					})
				})
			}, 340, 260)

			refBox, ok := tt.Find("Reference")
			if !ok {
				t.Fatal("reference invalid input not found")
			}
			box, ok := tt.Find("Notes")
			if !ok {
				t.Fatal("standalone textarea not found")
			}
			wantMark := color.RGBA{R: tok.Status.Danger.Mark.R, G: tok.Status.Danger.Mark.G, B: tok.Status.Danger.Mark.B, A: tok.Status.Danger.Mark.A}
			borderX, borderY := int(box.X+box.W/2), int(box.Y)
			if got := tt.Image().RGBAAt(borderX, borderY); got == wantMark {
				t.Fatalf("valid textarea unexpectedly painted danger mark border %v", got)
			}

			invalid = true
			tt.Frame()
			info, _ := tt.Access("Notes")
			if !info.Invalid {
				t.Fatal("invalid semantics missing")
			}
			img := tt.Image()
			// input.Input returns its inner TextInputBase inside a 1-DIP bordered frame.
			refBorder := img.RGBAAt(int(refBox.X+refBox.W/2), int(refBox.Y)-1)
			gotBorder := img.RGBAAt(borderX, borderY)
			if gotBorder != wantMark || gotBorder != refBorder {
				t.Fatalf("invalid textarea border = %v, reference input = %v, want Status.Danger.Mark %v", gotBorder, refBorder, wantMark)
			}
		})
	}
}

func TestTextAreaExplicitAndInheritedDisabledUseSharedDisabledFace(t *testing.T) {
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	for _, ao := range appearances {
		name := string(ao.Mode)
		if ao.HighContrast {
			name += "-hc"
		}
		t.Run(name, func(t *testing.T) {
			app := theme.NewAppearance(ao)
			tok := app.Tokens()
			explicitVal, inheritedVal, refVal := "", "", ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Width(300).Padding(16).Gap(12).Background(tok.Surface.Canvas).Children(func() {
					c.Key("ref-disabled")
					input.Input(c, &refVal, input.Options{Label: "Disabled Input", Disabled: true})
					c.Key("explicit-disabled")
					textarea.TextArea(c, &explicitVal, textarea.Options{Label: "Explicit Disabled", Disabled: true, Invalid: true})
					ui.Column(c).FillWidth().Disabled(true).DimDisabled(false).Children(func() {
						c.Key("inherited-disabled")
						textarea.TextArea(c, &inheritedVal, textarea.Options{Label: "Inherited Disabled", Invalid: true})
					})
				})
			}, 340, 380)

			refBox, okRef := tt.Find("Disabled Input")
			expBox, okExp := tt.Find("Explicit Disabled")
			inhBox, okInh := tt.Find("Inherited Disabled")
			if !okRef || !okExp || !okInh {
				t.Fatalf("missing controls: ref=%t exp=%t inh=%t", okRef, okExp, okInh)
			}

			img := tt.Image()
			wantSurface := color.RGBA{R: tok.Disabled.Surface.R, G: tok.Disabled.Surface.G, B: tok.Disabled.Surface.B, A: tok.Disabled.Surface.A}
			refBorder := img.RGBAAt(int(refBox.X+refBox.W/2), int(refBox.Y)-1)
			refFace := img.RGBAAt(int(refBox.X+refBox.W/2), int(refBox.Y+refBox.H/2))
			wantDangerMark := color.RGBA{R: tok.Status.Danger.Mark.R, G: tok.Status.Danger.Mark.G, B: tok.Status.Danger.Mark.B, A: tok.Status.Danger.Mark.A}

			for _, tc := range []struct {
				label string
				box   ui.Rect
			}{
				{"explicit", expBox},
				{"inherited", inhBox},
			} {
				midX := int(tc.box.X + tc.box.W/2)
				borderPx := img.RGBAAt(midX, int(tc.box.Y))
				topMaskPx := img.RGBAAt(midX, int(tc.box.Y)+4)
				bodyPx := img.RGBAAt(midX, int(tc.box.Y+tc.box.H/2))
				bottomMaskPx := img.RGBAAt(midX, int(tc.box.Y+tc.box.H)-4)
				if borderPx != refBorder || borderPx == wantDangerMark {
					t.Errorf("%s disabled border = %v, want shared disabled input border %v (not danger %v)", tc.label, borderPx, refBorder, wantDangerMark)
				}
				if bodyPx != wantSurface || bodyPx != refFace {
					t.Errorf("%s disabled face = %v, ref = %v, want Disabled.Surface %v", tc.label, bodyPx, refFace, wantSurface)
				}
				if topMaskPx != wantSurface || bottomMaskPx != wantSurface {
					t.Errorf("%s disabled spill mask = (top=%v, bottom=%v), want Disabled.Surface %v", tc.label, topMaskPx, bottomMaskPx, wantSurface)
				}
			}
		})
	}
}

func TestTextAreaControlSmallScrollMaskAndBorderlessFillHeight(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	smallScrollVal := strings.Repeat("Compact multiline line with ascenders and descenders\n", 15)
	singleSmall := "one"
	singleMed := "one"
	borderlessVal := "x"
	fillVal := "y"
	var smallScroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			c.Key("med-1")
			textarea.TextArea(c, &singleMed, textarea.Options{Label: "MediumOne", MinLines: 1, MaxLines: 1})
			c.Key("small-1")
			textarea.TextArea(c, &singleSmall, textarea.Options{Label: "SmallOne", Size: theme.ControlSmall, MinLines: 1, MaxLines: 1})
			c.Key("small-scroll")
			textarea.TextArea(c, &smallScrollVal, textarea.Options{Label: "SmallScroll", Size: theme.ControlSmall, MinLines: 2, MaxLines: 3}).TrackScroll(&smallScroll)
			c.Key("borderless-small")
			textarea.TextArea(c, &borderlessVal, textarea.Options{Label: "BorderlessSmall", Size: theme.ControlSmall, Borderless: true, MinLines: 1, MaxLines: 1})
			ui.Column(c).Height(22).Children(func() {
				c.Key("fill-small")
				textarea.TextArea(c, &fillVal, textarea.Options{Label: "FillSmall", Size: theme.ControlSmall, FillHeight: true, MinLines: 1, MaxLines: 1})
			})
		})
	}, 320, 340)

	medBox, ok1 := tt.Find("MediumOne")
	smallBox, ok2 := tt.Find("SmallOne")
	if !ok1 || !ok2 {
		t.Fatalf("missing Medium/Small textareas: med=%v small=%v", ok1, ok2)
	}
	if smallBox.H < theme.ControlHeightSmall-0.5 || smallBox.H >= medBox.H {
		t.Fatalf("ControlSmall 1-line height = %.1f, want >= %.0f and < Medium (%.1f)", smallBox.H, theme.ControlHeightSmall, medBox.H)
	}

	borderlessBox, ok := tt.Find("BorderlessSmall")
	if !ok {
		t.Fatal("missing BorderlessSmall")
	}
	if borderlessBox.H >= theme.ControlHeightSmall {
		t.Fatalf("Borderless+ControlSmall was forced to button height: got %.1f", borderlessBox.H)
	}

	fillBox, ok := tt.Find("FillSmall")
	if !ok {
		t.Fatal("missing FillSmall")
	}
	if fillBox.H > 22.5 {
		t.Fatalf("FillHeight+ControlSmall was forced above parent 22px height: got %.1f", fillBox.H)
	}

	scrollBox, ok := tt.Find("SmallScroll")
	if !ok {
		t.Fatal("missing SmallScroll")
	}
	tt.Scroll(scrollBox.X+40, scrollBox.Y+20, 0, 32)
	if smallScroll.Y <= 0 {
		t.Fatal("SmallScroll did not scroll internally")
	}
	img := tt.Image()
	wantMask := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
	for _, y := range []int{int(scrollBox.Y) + 2, int(scrollBox.Y+scrollBox.H) - 3} {
		for x := int(scrollBox.X) + 12; x < int(scrollBox.X+scrollBox.W)-24; x += 8 {
			if got := img.RGBAAt(x, y); got != wantMask {
				t.Fatalf("ControlSmall scroll mask leaked at (%d,%d): got %v, want %v", x, y, got, wantMask)
			}
		}
	}
}
