package markdown_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMarkdownReaderUsesSemanticReadingSurfaces(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true})
			tok := app.Tokens()
			var state markdownui.State
			h := testkit.New(t, func() {
				markdownui.Reader(&state, "Inline `value`.\n\n~~~go\nvalue := 42\n~~~\n", markdownui.ReaderOptions{})
			}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: true}), testkit.WithHighContrast(true), testkit.WithSize(400, 180))
			h.Frame()

			if th := state.Native.Theme; th.CodeBackground != tok.Surface.Inset || th.TableHeader != tok.Surface.Base ||
				th.CodeBlockBackground != tok.Surface.Inset || th.CodeBlockBorder != tok.Border.Base {
				t.Fatalf("inline code, table, and fence did not adopt reading surfaces: %+v", th)
			}
		})
	}
}

func TestMarkdownGoIdentifierUsesEditorTextInk(t *testing.T) {
	const name = "visibleName"
	var st markdownui.State
	t.Cleanup(st.Reset)
	h := testkit.New(t, func() {
		markdownui.Reader(&st, "```go\n"+name+"\n```", markdownui.ReaderOptions{
			HideHeader: true, CopyCode: true, Height: 180,
		})
	}, testkit.WithSize(420, 220), testkit.WithMode(theme.AppearanceDark))
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceLight, theme.AppearanceBlack} {
		h.SetMode(mode)
		// A lone identifier has no punctuation or keywords to supply ink.
		// Its accessible text and its layout can both survive an invisible span.
		r := h.MustAccessNamed(name).Bounds
		img := h.Image()
		ink := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			bg := img.RGBAAt(int(r.X)-2, y)
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if px := img.RGBAAt(x, y); math.Abs(float64(px.G)-float64(bg.G)) > 60 {
					ink++
				}
			}
		}
		if ink < 12 {
			t.Errorf("mode %v: identifier at %v has only %d visible pixels", mode, r, ink)
		}
	}
}

func TestMarkdownReaderSourceAndNativeCopy(t *testing.T) {
	source := "# 标题\r\n\r\n**结论。**后文  \r\n\r\n- 甲\r\n- 乙\r\n\r\n```go\r\n\tvalue := 42\r\n```\r\n"
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.ReaderOptions{CopySource: true, CopyCode: true})
	}, testkit.WithSize(620, 600))
	h.SetLocale("zh-Hans")
	h.Frame()

	r := h.MustFind("结论。后文")
	h.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	copied := h.Clipboard()
	if !strings.Contains(copied, "结论。后文") || !strings.Contains(copied, "value := 42") || strings.Contains(copied, "```go") {
		t.Fatalf("native copy lost document/code selection: %q", copied)
	}
	h.MustClick("复制原始Markdown")
	if h.Clipboard() != source {
		t.Fatal("original-source copy normalized CRLF or whitespace")
	}
	h.Advance(3 * time.Second)
	h.MustClick("复制代码")
	if !strings.Contains(h.Clipboard(), "value := 42") || strings.Contains(h.Clipboard(), "```go") {
		t.Fatal("native code action did not copy just code")
	}
}

func TestMarkdownReaderAppendThemeAndStreamCompletion(t *testing.T) {
	sourceSig := ui.NewSignal("甲乙丙丁 English text.\n\n")
	streamingSig := ui.NewSignal(true)

	var state markdownui.State
	state.Native.Reveal = &nativemd.Reveal{Unit: nativemd.AtOnce, Fade: -1}

	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.ReaderOptions{
			Streaming: streamingSig.Get,
		})
	}, testkit.WithSize(620, 460))
	h.Frame()

	r := h.MustFind("甲乙丙丁 English text.")
	h.Press(ui.Point{X: r.X, Y: r.Y + 8}, 0)
	h.MoveTo(ui.Point{X: r.X + 28, Y: r.Y + 8})
	h.Release(ui.Point{X: r.X + 28, Y: r.Y + 8})
	h.Key(ui.Cmd, ui.KeyC)
	before := h.Clipboard()
	if before == "" {
		t.Fatal("no native selection")
	}

	sourceSig.Set(sourceSig.Peek() + "追加的 **后文**。\n")
	h.Frame()
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != before {
		t.Fatal("visible stream append lost original selection")
	}

	state.SetStyle(codeblock.CodeStyleCatppuccin)
	state.SetColorMode(codeblock.CodeColorDark)
	h.Frame()
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != before {
		t.Fatal("appearance change lost native selection")
	}

	streamingSig.Set(false)
	h.Frame()
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != before || !ui.Untrack(state.Revealed) {
		t.Fatal("completion replaced native identity/selection")
	}
	if state.Native.Reveal.Unit != nativemd.AtOnce {
		t.Fatal("caller reveal configuration overwritten")
	}
}

func TestMarkdownReaderPacingPauseAndHiddenSettling(t *testing.T) {
	var state markdownui.State
	state.Native.Reveal = &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: time.Second, Fade: time.Second}
	sourceSig := ui.NewSignal(strings.Repeat("Some words of a reply. ", 20))
	hiddenSig := ui.NewSignal(false)
	doneSig := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Hidden(hiddenSig).Children(func() {
			markdownui.Reader(&state, sourceSig, markdownui.ReaderOptions{
				Streaming: func() bool { return !doneSig.Get() },
				Paused:    hiddenSig.Get,
			})
			ui.Show(func() bool { return doneSig.Get() && state.Revealed() }, func() {
				ui.Text("visually delivered")
			})
		})
	}, testkit.WithSize(620, 500))
	h.Frame()

	if h.HasText("visually delivered") {
		t.Fatal("visual delivery invented host completion")
	}
	doneSig.Set(true)
	h.Frame()
	if h.HasText("visually delivered") {
		t.Fatal("visual delivery skipped native pacing/fade")
	}
	h.Advance(3 * time.Second)
	if !h.HasText("visually delivered") {
		t.Fatal("native reveal never settled")
	}

	doneSig.Set(false)
	sourceSig.Set(sourceSig.Peek() + "More text waiting to reveal. ")
	h.Frame()
	hiddenSig.Set(true)
	h.Frame()
	h.Advance(time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("hidden streaming reader kept requesting frames: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
	}
	if state.Native.Reveal.Unit != nativemd.ByWord {
		t.Fatal("pause replaced host reveal config")
	}
}

func TestMarkdownReaderCallbacksAnchorsAndUnknownCode(t *testing.T) {
	var state markdownui.State
	last := ""
	calls := 0
	anchorSig := ui.NewSignal("")
	state.Native.OnLink = func(dest string) bool { last = dest; return true }
	state.Native.CodeBlock = func(b *nativemd.CodeBlockView) { calls++; b.Body() }
	state.Native.Anchor = anchorSig.Get

	source := "[Host link](https://example.test/original)\n\n```unknown-language\nplain content\n```\n\n" +
		strings.Repeat("Paragraph.\n\n", 30) + "## Target heading\n\nAt the target.\n"
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.ReaderOptions{Height: 220})
	}, testkit.WithSize(620, 300))
	h.Frame()

	link := h.MustFind("Host link")
	h.ClickAt(ui.Point{X: link.X + 4, Y: link.Y + link.H/2})
	h.Frame()
	if last != "https://example.test/original" || calls == 0 {
		t.Fatalf("host native callbacks overwritten: link=%q code calls=%d", last, calls)
	}
	anchorSig.Set("target-heading")
	h.Frame()
	h.Frame()
	if ui.Untrack(state.Scroll().Y) <= 0 {
		t.Fatal("native heading request did not scroll original owner")
	}
}

func TestMarkdownFileLinkReadingColors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		host   theme.AppearanceMode
		mode   codeblock.CodeColorMode
		custom *nativemd.Theme
	}{
		{"light-reader", theme.AppearanceDark, codeblock.CodeColorLight, nil},
		{"dark-reader", theme.AppearanceLight, codeblock.CodeColorDark, nil},
		{"custom-ink", theme.AppearanceLight, codeblock.CodeColorLight, &nativemd.Theme{Text: s.RGB(123, 23, 88)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdownui.State
			t.Cleanup(state.Reset)
			const path = "src/main.go:42"
			h := testkit.New(t, func() {
				markdownui.Reader(&state, "Introduction\n\n[Implementation](src/main.go:42)\n\n`src/main.go:42`", markdownui.ReaderOptions{
					HideHeader: true, ColorMode: tc.mode, Theme: tc.custom,
					FileLinks: &markdownui.FileLinks{
						CodeTarget: func(code string) string { return code },
						FileLabel:  func(dest string) string { return dest },
						OnOpen:     func(string) {},
					},
				})
			}, testkit.WithSize(480, 260), testkit.WithMode(tc.host))
			h.Frame()
			tok := theme.TokensFor(ui.Untrack(state.ResolvedTheme))
			ink := tok.Text.Primary
			if tc.custom != nil {
				ink = tc.custom.Text
			}
			for _, label := range []string{"Implementation", path} {
				r := h.MustAccessByRole(ui.RoleLink, label).Bounds
				if h.CountColorIn(r, ink, 28) < 10 {
					t.Errorf("link %q did not use reader ink %v", label, ink)
				}
			}
			r := h.MustFind("Implementation")
			h.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
			h.Frame()
			h.Advance(time.Second)
			h.Frame()
			tip := h.MustAccessByRole(ui.RoleTooltip, path).Bounds
			if h.CountColorIn(tip, tok.Surface.Inverse, 10) < 100 {
				t.Error("file tooltip did not contrast with the reading surface")
			}
		})
	}
}

func TestMarkdownFileLinksPreserveNativeHandlers(t *testing.T) {
	var state markdownui.State
	defer state.Reset()
	var actions []string
	state.Native.CodeLink = func(code string) (string, bool) { return "symbol:" + code, true }
	state.Native.OnLink = func(dest string) bool { actions = append(actions, "host "+dest); return true }
	state.Native.Preview = func(dest string) func(ui.Element) {
		return func(ui.Element) { ui.Text("inspect " + dest) }
	}
	links := &markdownui.FileLinks{
		CodeTarget: func(code string) string { return code },
		FileLabel: func(dest string) string {
			if dest == "file.go" {
				return "src/file.go"
			}
			return ""
		},
		OnOpen: func(dest string) { actions = append(actions, "open "+dest) },
	}
	h := testkit.New(t, func() {
		markdownui.Reader(&state, "`symbol`\n\n`file.go`\n\n[notes](#heading)", markdownui.ReaderOptions{FileLinks: links})
	}, testkit.WithSize(480, 280))
	h.Frame()
	for _, label := range []string{"symbol", "file.go", "notes"} {
		r := h.MustFind(label)
		pt := ui.Point{X: r.X + 5, Y: r.Y + r.H/2}
		if label == "symbol" {
			h.MoveTo(pt)
			h.Frame()
			h.Advance(time.Second)
			h.Frame()
			h.MustFind("inspect symbol:symbol")
		}
		h.ClickAt(pt)
		h.Frame()
	}
	if got := strings.Join(actions, ","); got != "host symbol:symbol,open file.go,host #heading" {
		t.Fatalf("link routing: %q", got)
	}
	if dest, ok := state.Native.CodeLink("file.go"); !ok || dest != "symbol:file.go" {
		t.Fatal("overwrote native code resolver")
	}
}

func TestMarkdownReaderFenceCopyWaitsForClose(t *testing.T) {
	var state markdownui.State
	state.Native.Reveal = &nativemd.Reveal{Unit: nativemd.AtOnce, Fade: -1}
	sourceSig := ui.NewSignal("```go\nvalue := 42\n")
	streamingSig := ui.NewSignal(true)

	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.ReaderOptions{
			CopyCode:  true,
			Streaming: streamingSig.Get,
		})
	}, testkit.WithSize(620, 400))
	h.SetLocale("en")
	h.Frame()

	a := h.MustAccessByRole(ui.RoleButton, "Copy code")
	if !a.Disabled {
		t.Fatal("unfinished fence offered a complete-code copy")
	}
	sourceSig.Set(sourceSig.Peek() + "```\n")
	streamingSig.Set(false)
	h.Frame()
	a = h.MustAccessByRole(ui.RoleButton, "Copy code")
	if a.Disabled {
		t.Fatal("closed fence copy stayed disabled")
	}
}

func BenchmarkMarkdownReaderCached(b *testing.B) {
	for _, n := range []int{20, 200} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var state markdownui.State
			source := strings.Repeat("## Heading\n\nA paragraph with **strong text**, 中文🙂 and `code`.\n\n", n)
			h := testkit.New(b, func() {
				markdownui.Reader(&state, source, markdownui.ReaderOptions{Height: 280})
			}, testkit.WithSize(620, 420))
			h.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				h.Frame()
			}
		})
	}
}

func TestMarkdownReaderNormalizesInvalidMeasurementsBeforeCaching(t *testing.T) {
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		var state markdownui.State
		custom := nativemd.Theme{FontSize: invalid, LineHeight: invalid, CodeLineHeight: invalid, CodeBlockPadding: invalid}
		custom.Headings[0].Size = invalid
		source := "# Heading\n\nBody text.\n\n~~~text\ncode block\n~~~"
		h := testkit.New(t, func() {
			markdownui.Reader(&state, source, markdownui.ReaderOptions{
				Height:   invalid,
				BodySize: invalid,
				Theme:    &custom,
			})
		}, testkit.WithSize(400, 400))
		h.Frame()
		resolved := *state.Native.Theme
		h.Frame()
		bounds := h.MustFind("Body text.")
		if !(bounds.H > 0 && bounds.H < 100) ||
			resolved.FontSize != theme.TokensFor(nil).Typography.ReadingSize || resolved.LineHeight != 0 ||
			resolved.CodeLineHeight != 0 || resolved.CodeBlockPadding != 0 || resolved.Headings[0].Size != 0 {
			t.Fatalf("input %v produced invalid or uncached typography: bounds=%+v theme=%+v", invalid, bounds, resolved)
		}
	}
}

func TestMarkdownFenceRadiusDefaultsAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var state markdownui.State
			customSig := ui.NewSignal[*nativemd.Theme](nil)
			h := testkit.New(t, func() {
				ui.DynamicOn(customSig.Get, func(custom *nativemd.Theme) {
					markdownui.Reader(&state, "~~~text\ncode block\n~~~", markdownui.ReaderOptions{
						Theme: custom,
					})
				})
			}, testkit.WithMode(mode), testkit.WithSize(360, 160))
			h.Frame()

			if got := state.Native.Theme.CodeBlockRadius; got != theme.TokensFor(nil).Radius.Card {
				t.Fatalf("%s unset theme radius=%v, want %v", mode, got, theme.TokensFor(nil).Radius.Card)
			}
			customSig.Set(&nativemd.Theme{})
			h.Frame()
			if got := state.Native.Theme.CodeBlockRadius; got != theme.TokensFor(nil).Radius.Card {
				t.Fatalf("%s empty theme radius=%v, want %v", mode, got, theme.TokensFor(nil).Radius.Card)
			}
			customSig.Set(&nativemd.Theme{CodeBlockRadius: 12})
			h.Frame()
			if got := state.Native.Theme.CodeBlockRadius; got != 12 {
				t.Fatalf("%s explicit theme radius=%v, want 12", mode, got)
			}
		})
	}
}

func TestMarkdownReaderFirstOverrideMountOptions(t *testing.T) {
	base := markdownui.ReaderOptions{
		Height:    200,
		FocusRail: true,
		Style:     codeblock.CodeStyleCatppuccin,
		ColorMode: codeblock.CodeColorDark,
	}
	type runs struct{ rail, style, mode int }
	mount := func(t *testing.T, opts markdownui.ReaderOptions) (*markdownui.State, *testkit.Harness, *runs) {
		t.Helper()
		var state markdownui.State
		var count runs
		h := testkit.New(t, func() {
			markdownui.Reader(&state, focusRailTestDoc, opts)
			ui.Effect(func() { _ = state.FocusRail(); count.rail++ })
			ui.Effect(func() { _ = state.Style(); count.style++ })
			ui.Effect(func() { _ = state.ColorMode(); count.mode++ })
		}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}),
			testkit.WithReduceMotion(true), testkit.WithSize(480, 260))
		h.SettleFrames(2)
		if count != (runs{1, 1, 1}) || state.Native.Theme == nil || state.Native.Theme.CodeColors == nil {
			t.Fatalf("expected initialized syntax colors and one effect per option, got %+v", count)
		}
		return &state, h, &count
	}

	// Use a fresh reader per option so a later write cannot mask a missed update.
	override := func(t *testing.T, set func(*markdownui.State), want runs) (*markdownui.State, nativemd.CodeColors) {
		t.Helper()
		state, h, count := mount(t, base)
		before := *state.Native.Theme.CodeColors
		_, block := untrack2(state.FocusRailBlock)
		_, _, visible := untrack3(state.FocusRailRange)
		if th := ui.Untrack(state.ResolvedTheme); th == nil || !th.Dark || !block || !visible {
			t.Fatal("expected an active focus rail in dark mode before the override")
		}
		set(state)
		h.SettleFrames(2)
		if *count != want {
			t.Errorf("first override effects=%+v, want %+v", *count, want)
		}
		set(state)
		if *count != want || h.FrameRequested() {
			t.Errorf("unexpected effects=%+v or pending frame=%v after repeat", *count, h.FrameRequested())
		}
		return state, before
	}

	t.Run("SetFocusRail", func(t *testing.T) {
		state, _ := override(t, func(s *markdownui.State) { s.SetFocusRail(false) }, runs{2, 1, 1})
		_, block := untrack2(state.FocusRailBlock)
		_, _, visible := untrack3(state.FocusRailRange)
		if block || visible {
			t.Fatalf("focus rail still active: block=%t range=%t", block, visible)
		}
	})

	t.Run("SetStyle", func(t *testing.T) {
		opts := base
		opts.Style = codeblock.CodeStyleAuto
		ref, _, _ := mount(t, opts)
		want := *ref.Native.Theme.CodeColors
		state, before := override(t, func(s *markdownui.State) { s.SetStyle(codeblock.CodeStyleAuto) }, runs{1, 2, 1})
		if before == want || state.Native.Theme == nil || state.Native.Theme.CodeColors == nil || *state.Native.Theme.CodeColors != want {
			t.Fatal("first style override did not switch to automatic syntax colors")
		}
		if th := ui.Untrack(state.ResolvedTheme); th == nil || !th.Dark {
			t.Fatal("changing syntax colors also changed the reader's dark mode")
		}
	})

	t.Run("SetColorMode", func(t *testing.T) {
		state, _ := override(t, func(s *markdownui.State) { s.SetColorMode(codeblock.CodeColorAuto) }, runs{1, 1, 2})
		if th := ui.Untrack(state.ResolvedTheme); th == nil || th.Dark {
			t.Fatal("automatic color mode did not restore the light host theme")
		}
	})

	t.Run("RegularChangesNotifyOnce", func(t *testing.T) {
		state, h, count := mount(t, markdownui.ReaderOptions{Height: 200})
		for i, opts := range []markdownui.ReaderOptions{base, {}} {
			set := func() {
				state.SetFocusRail(opts.FocusRail)
				state.SetStyle(opts.Style)
				state.SetColorMode(opts.ColorMode)
			}
			set()
			h.SettleFrames(2)
			want := runs{i + 2, i + 2, i + 2}
			if *count != want {
				t.Fatalf("effects=%+v, want %+v", *count, want)
			}
			set()
			if *count != want || h.FrameRequested() {
				t.Fatalf("repeating options triggered work: effects=%+v frame=%v", *count, h.FrameRequested())
			}
		}
	})
}

func TestMarkdownLinkDefaultNavigation(t *testing.T) {
	for _, files := range []bool{false, true} {
		t.Run(fmt.Sprintf("files=%t", files), func(t *testing.T) {
			var state markdownui.State
			defer state.Reset()
			consume, calls := true, 0
			state.Native.OnLink = func(dest string) bool {
				calls++
				if dest != "#target" {
					t.Fatalf("destination = %q", dest)
				}
				return consume
			}
			opts := markdownui.ReaderOptions{Height: 200}
			if files {
				opts.FileLinks = &markdownui.FileLinks{
					FileLabel: func(string) string { return "" },
					OnOpen:    func(string) { t.Fatal("anchor routed as file") },
				}
			}
			source := "[Jump](#target)\n\n" + strings.Repeat("Line\n\n", 30) + "## Target\n"
			h := testkit.New(t, func() {
				markdownui.Reader(&state, source, opts)
			}, testkit.WithSize(480, 280))
			h.Frame()
			link := h.MustFind("Jump")
			click := func() {
				h.ClickAt(ui.Point{X: link.X + 4, Y: link.Center().Y})
				h.SettleFrames(2)
			}
			click()
			if calls != 1 || ui.Untrack(state.Scroll().Y) != 0 {
				t.Fatal("consumed link ran default navigation or dispatched more than once")
			}
			consume = false
			click()
			if calls != 2 || ui.Untrack(state.Scroll().Y) <= 0 {
				t.Fatal("unhandled link did not reach native anchor navigation exactly once")
			}
		})
	}
}

func TestCheckedTaskContrast(t *testing.T) {
	var st markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&st, "- [x] complete", markdownui.ReaderOptions{})
	}, testkit.WithMode(theme.AppearanceBlack))
	h.SettleFrames(3)
	fill := st.ResolvedTheme().Resolve(st.Native.Theme.Checkbox)
	if ratio := theme.ContrastRatio(theme.SymbolContrastInks()[0], fill); ratio < 3 {
		t.Fatalf("white check against task fill has contrast %.2f", ratio)
	}
}
