package diffviewer_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAutomaticBlackDiffRetainsNativeChangeCues(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	tok := theme.TokensFor(parent)
	background := tok.Surface.Inset
	surface := color.RGBA{R: background.R, G: background.G, B: background.B, A: 255}
	for _, tc := range []struct {
		name       string
		layout     editor.DiffLayout
		indicators editor.DiffIndicators
	}{
		{"split bars", editor.DiffSplit, editor.DiffBars},
		{"unified bars", editor.DiffUnified, editor.DiffBars},
		{"split signs", editor.DiffSplit, editor.DiffClassic},
		{"unified signs", editor.DiffUnified, editor.DiffClassic},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := editor.DiffState{
				Old:    editor.NewBuffer("package config\nvar timeout = 10\n"),
				New:    editor.NewBuffer("package config\nvar timeout = 30\n"),
				Inline: editor.DiffInlineChar, Layout: tc.layout, Indicators: tc.indicators,
			}
			for _, b := range []*editor.Buffer{d.Old, d.New} {
				b.SetLanguage(editor.LanguageNamed("go"))
			}
			rev := ui.NewSignal(uint64(0))
			tt := tester(t, func() {
				ui.Current().SetTheme(parent)
				diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Height: 130, HideHeader: true, HideStatus: true})
			}, 600, 150)
			img := tt.Image()
			// Unchanged row 0 and blank panel area remain pure black (#000000) on OLED.
			for _, p := range [][2]int{{245, 10}, {545, 10}, {245, 95}, {545, 95}} {
				if got := img.RGBAAt(p[0], p[1]); got != surface {
					t.Errorf("unchanged/panel pixel at %v = %v, want pure black %v", p, got, surface)
				}
			}
			// Changed rows receive a restrained dark red/green full-row tint on OLED.
			delRow := img.RGBAAt(245, 30)
			if delRow == surface || delRow.R <= delRow.G || delRow.R <= delRow.B || delRow.R > 36 {
				t.Errorf("OLED deleted row pixel = %v, want restrained dark red tint", delRow)
			}
			addY := 30
			if tc.layout == editor.DiffUnified {
				addY = 51
			}
			addRow := img.RGBAAt(545, addY)
			if addRow == surface || addRow.G <= addRow.R || addRow.G <= addRow.B || addRow.G > 36 {
				t.Errorf("OLED added row pixel = %v, want restrained dark green tint", addRow)
			}
			// The narrow indicator regions still contain distinct deletion
			// and addition ink in both native modes. Include the signs after
			// the gutter when testing DiffClassic.
			matches := func(pixel color.RGBA, ink st.Color) bool {
				// Antialiased glyphs over black retain the ink's channel ratios.
				peak := max(ink.R, ink.G, ink.B)
				coverage := float32(max(pixel.R, pixel.G, pixel.B)) / float32(peak)
				if coverage < .45 {
					return false
				}
				near := func(got, want uint8) bool {
					delta := float32(got) - float32(want)*coverage
					return delta >= -3 && delta <= 3
				}
				return near(pixel.R, ink.R) && near(pixel.G, ink.G) && near(pixel.B, ink.B)
			}
			red, green := false, false
			newX, newY := 301, 20
			if tc.layout == editor.DiffUnified {
				newX, newY = 1, 41
			}
			for y := 20; y < 40; y++ {
				for x := 1; x < 44; x++ {
					old, new := img.RGBAAt(x, y), img.RGBAAt(newX+x-1, newY+y-20)
					red = red || matches(old, tok.Diff.DeletedText)
					green = green || matches(new, tok.Diff.AddedText)
				}
			}
			if !red || !green {
				t.Errorf("native indicator ink missing: deletion %t, addition %t", red, green)
			}
			// The character highlight changes pixels only near the code.
			d.Inline = editor.DiffInlineNone
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			plain := tt.Image()
			changed := 0
			for y := 20; y < 65; y++ {
				for x := 1; x < 599; x++ {
					if img.RGBAAt(x, y) != plain.RGBAAt(x, y) {
						changed++
					}
				}
			}
			if changed == 0 || changed > 1200 {
				t.Errorf("intraline paint changed %d pixels, want localized change", changed)
			}
			// Selection still runs through the native editor and clipboard.
			focusNativeCode(t, tt, "New text")
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(ui.Ctrl, ui.KeyC)
			if got := tt.Clipboard(); got != d.New.String() {
				t.Errorf("native text selection copied %q, want %q", got, d.New.String())
			}
		})
	}
}

func TestDiffTintFollowsAppearanceAndIndicatorMode(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	d := &editor.DiffState{}
	var o diffviewer.Options
	rev := ui.NewSignal(uint64(0))
	styleVer := ui.NewSignal(0)
	var ctx *ui.Context
	tt := tester(t, func() {
		ctx = ui.Current()
		ui.Current().SetTheme(parent)
		ui.DynamicOn(styleVer.Get, func(int) {
			diffviewer.DiffViewer(d, diffviewer.Options{Revision: rev.Get, Theme: o.Theme, Style: o.Style, ColorMode: o.ColorMode})
		})
	}, 440, 400)
	check := func(name string, want bool) {
		t.Helper()
		rev.Set(rev.Peek() + 1)
		styleVer.Set(styleVer.Peek() + 1)
		tt.Frame()
		if d.NoBackground != want {
			t.Errorf("%s: native NoBackground = %t, want %t", name, d.NoBackground, want)
		}
	}
	check("automatic black keeps restrained row tint", false)
	d.Indicators = editor.DiffNoIndicators
	check("background is the only line indicator", false)
	d.Indicators = editor.DiffClassic
	check("classic indicators keep restrained row tint", false)
	o.Theme = &editor.Theme{Background: st.Hex("#020304")}
	check("explicit palette", false)
	if d.Theme != o.Theme {
		t.Fatal("explicit palette was replaced")
	}
	o.Theme = nil
	o.ColorMode = codeblock.CodeColorDark
	check("explicit dark", false)
	o.ColorMode = codeblock.CodeColorLight
	check("explicit light", false)
	o.ColorMode = codeblock.CodeColorAuto
	o.Style = codeblock.CodeStyleCatppuccin
	check("named style", false)
	o.Style = codeblock.CodeStyleMila
	d.NoBackground = true
	check("host-disabled tint", true)
	parent = theme.Theme(false)
	ctx.SetTheme(parent)
	check("host-disabled tint on light", true)
	d.NoBackground = false
	check("host-restored tint on light", false)
}

func TestAutomaticBlackDiffPreservesCallerNoBackgroundPreference(t *testing.T) {
	parent := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	var defaultState, hostDisabled editor.DiffState
	hostDisabled.NoBackground = true
	mounted := ui.NewSignal(true)
	tt := tester(t, func() {
		ui.Current().SetTheme(parent)
		ui.Show(mounted, func() {
			diffviewer.DiffViewer(&defaultState, diffviewer.Options{})
			diffviewer.DiffViewer(&hostDisabled, diffviewer.Options{})
		})
	}, 450, 440)
	if defaultState.NoBackground || !hostDisabled.NoBackground {
		t.Fatalf("unexpected NoBackground state: default=%v host=%v", defaultState.NoBackground, hostDisabled.NoBackground)
	}
	mounted.Set(false)
	for range 3 {
		tt.Frame()
	}
	if defaultState.NoBackground || !hostDisabled.NoBackground {
		t.Fatalf("unmount changed tint preference: default=%v host=%v", defaultState.NoBackground, hostDisabled.NoBackground)
	}
}

func TestDiffViewerGutterContinuityAcrossAppearances(t *testing.T) {
	nearColor := func(a, b color.RGBA) bool {
		diff := func(x, y uint8) int {
			d := int(x) - int(y)
			if d < 0 {
				return -d
			}
			return d
		}
		return diff(a.R, b.R) <= 2 && diff(a.G, b.G) <= 2 && diff(a.B, b.B) <= 2
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
			name := string(mode) + "/split"
			if layout == editor.DiffUnified {
				name = string(mode) + "/unified"
			}
			t.Run(name, func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				d := editor.DiffState{
					Old:    editor.NewBuffer("package config\nvar timeout = 10\n"),
					New:    editor.NewBuffer("package config\nvar timeout = 30\n"),
					Layout: layout,
				}
				tt := tester(t, func() {
					ui.Current().SetTheme(app.Theme)
					diffviewer.DiffViewer(&d, diffviewer.Options{Height: 130, HideHeader: true, HideStatus: true})
				}, 600, 150)
				img := tt.Image()
				// Row 1 is deleted on the left pane (or unified top); compare gutter blank (x=8)
				// and the final gutter pixels right before the code seam (x=42..44) to code blank (x=245).
				delGutter := img.RGBAAt(8, 30)
				delSeam := img.RGBAAt(43, 30)
				delCode := img.RGBAAt(245, 30)
				if !nearColor(delGutter, delCode) || !nearColor(delSeam, delCode) {
					t.Errorf("deleted gutter (%v) / seam (%v) != code row (%v)", delGutter, delSeam, delCode)
				}
				if layout == editor.DiffSplit {
					addGutter := img.RGBAAt(308, 30)
					addSeam := img.RGBAAt(343, 30)
					addCode := img.RGBAAt(545, 30)
					if !nearColor(addGutter, addCode) || !nearColor(addSeam, addCode) {
						t.Errorf("added split gutter (%v) / seam (%v) != code row (%v)", addGutter, addSeam, addCode)
					}
				} else {
					addGutter := img.RGBAAt(8, 51)
					addSeam := img.RGBAAt(43, 51)
					addCode := img.RGBAAt(545, 51)
					if !nearColor(addGutter, addCode) || !nearColor(addSeam, addCode) {
						t.Errorf("added unified gutter (%v) / seam (%v) != code row (%v)", addGutter, addSeam, addCode)
					}
				}
			})
		}
	}
}

func TestDiffViewerExitingGutterIgnoresReusedState(t *testing.T) {
	show := ui.NewSignal(true)
	d := editor.DiffState{Old: editor.NewBuffer("one\nbefore\n"), New: editor.NewBuffer("one\nafter\n"), Layout: editor.DiffUnified}
	exit := &ui.Transition{Animation: ui.Animation{Duration: theme.DurationNormal}, Opacity: true}
	h := testkit.New(t, func() {
		ui.Show(show, func() {
			ui.Column().Style(st.Width(st.Fill), st.Exit(st.Opacity(0)), ui.Animate(exit)).Children(func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Height: 130, HideHeader: true, HideStatus: true})
			})
		})
	}, testkit.WithSize(600, 160))
	closeFrame := func(change bool) color.RGBA {
		show.Set(false)
		if change {
			alternate := *d.Theme
			alternate.Deleted = alternate.Added
			d.Theme = &alternate
		}
		h.Frame()
		im := h.Image()
		if im.RGBAAt(8, 30) == im.RGBAAt(8, 50) {
			t.Fatal("expected the exiting deletion and addition to remain visible")
		}
		return im.RGBAAt(8, 30)
	}
	testkit.Settle(t, h, 120)
	want := closeFrame(false)
	show.Set(true)
	testkit.Settle(t, h, 120)
	if got := closeFrame(true); got != want {
		t.Fatalf("a later theme repainted the exiting gutter: %v, want %v", got, want)
	}
}

func TestDiffViewerAsyncLargeEditUpdatesStatsAndGutter(t *testing.T) {
	var oldBuf, newBuf strings.Builder
	for i := 1; i <= 5500; i++ {
		fmt.Fprintf(&oldBuf, "const line_%05d = %d;\n", i, i)
		fmt.Fprintf(&newBuf, "const line_%05d = %d;\n", i, i)
	}
	d := &editor.DiffState{
		Old: editor.NewBuffer(oldBuf.String()),
		New: editor.NewBuffer(newBuf.String()),
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(d, diffviewer.Options{Title: prop.Str("large.ts"), Controls: true, Height: 220})
	}, 640, 320)
	tt.SetLocale("en")
	waitReady := func() {
		t.Helper()
		testkit.WaitUntil(t, nil, 5*time.Second, func() bool {
			if tt.FrameRequested() {
				tt.Frame()
			}
			return !d.Comparing()
		})
		tt.Frame()
	}
	waitReady()
	if !tt.HasText("No changes") || tt.HasText("0 / 0") {
		t.Fatal("identical buffers should report no changes in the toolbar")
	}
	// Replace the entire mounted buffer so diffModel triggers an async full comparison.
	d.New.Reset(strings.Replace(newBuf.String(), "const line_00001 = 1;", "const line_00001 = 999;", 1))
	tt.Frame()
	waitReady()
	if tt.HasText("No changes") || (!tt.HasText("0 / 1") && !tt.HasText("1 / 1")) {
		t.Fatal("mounted large diff kept stale hunk count after async comparison completed")
	}
	if !tt.HasText("+1") || !tt.HasText("−1") {
		t.Fatal("mounted large diff kept stale stats after async comparison completed")
	}
}

func TestDiffViewerEmptyFilesCenteredNotice(t *testing.T) {
	for _, tc := range []struct {
		locale string
		title  string
		body   string
		equal  string
	}{
		{"zh-Hans", "两侧均为空文件", "旧版本与新版本当前均无内容", "无改动"},
		{"en", "Empty file", "Both sides have no content to compare", "No changes"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			d := &editor.DiffState{Old: editor.NewBuffer(""), New: editor.NewBuffer("")}
			rev := ui.NewSignal(uint64(0))
			tt := tester(t, func() {
				diffviewer.DiffViewer(d, diffviewer.Options{Revision: rev.Get, Controls: true, Title: prop.Str("empty.txt"), Height: 180})
			}, 560, 260)
			tt.SetLocale(tc.locale)
			tt.Frame()
			if !tt.HasText(tc.title) || !tt.HasText(tc.body) || tt.HasText(tc.equal) {
				t.Fatalf("empty diff missing centered notice (%q / %q)", tc.title, tc.body)
			}
			// Equal non-empty buffers must NOT display the empty-file notice.
			d.Old = editor.NewBuffer("same line\n")
			d.New = editor.NewBuffer("same line\n")
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			if tt.HasText(tc.title) || tt.HasText(tc.body) || !tt.HasText(tc.equal) || tt.HasText("0 / 0") {
				t.Fatalf("expected equal state for non-empty buffers, got %v", tt.Texts())
			}
		})
	}
}

func TestDiffViewerSemanticMarkersAndExplicitHighContrastDiff(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true, HighContrastDiff: true})
			d := &editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
			custom := ui.NewSignal[*editor.Theme](nil)
			tt := tester(t, func() {
				ui.Current().SetTheme(app.Theme)
				ui.DynamicOn(custom.Get, func(th *editor.Theme) {
					diffviewer.DiffViewer(d, diffviewer.Options{Theme: th})
				})
			}, 440, 400)
			diff := theme.DiffTokensFor(d.Theme.Background, mode, nil)
			if d.Theme.Added != diff.AddedText || d.Theme.Deleted != diff.DeletedText || d.Theme.Modified != diff.ModifiedText {
				t.Fatalf("managed native theme did not adopt diff marker tokens: %+v", d.Theme)
			}
			managed := d.Theme
			tt.Frame()
			if d.Theme != managed {
				t.Fatal("managed native diff rebuilt an unchanged palette")
			}
			custom.Set(app.Editor)
			tt.Frame()
			if d.Theme != app.Editor || d.Theme.Added == managed.Added || d.Theme.Deleted == managed.Deleted {
				t.Fatal("explicit high-contrast diff palette was not adopted")
			}
			custom.Set(nil)
			tt.Frame()
			if d.Theme.Added != diff.AddedText || d.Theme.Deleted != diff.DeletedText {
				t.Fatal("managed diff markers were not restored after removing the override")
			}
		})
	}
}

func TestDiffScopedFontLeavesCallerFontIntact(t *testing.T) {
	state := editor.DiffState{Old: editor.NewBuffer("one"), New: editor.NewBuffer("two")}
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{MonoFont: "Courier Prime"}})
	var builtFamily string
	state.Annotations = []editor.DiffAnnotation{{Side: editor.DiffNew, Line: 0, Height: 20, Key: "note"}}
	state.RenderAnnotation = func(_ editor.DiffAnnotation) { builtFamily = state.Font.Family; ui.Text("note") }
	mounted := ui.NewSignal(true)
	tt := tester(t, func() {
		theme.AdoptAppearance(app)
		ui.Show(mounted, func() { diffviewer.DiffViewer(&state, diffviewer.Options{}) })
	}, 400, 260)
	if builtFamily != app.Tokens().Typography.MonoFont {
		t.Fatalf("native build used family %q", builtFamily)
	}
	mounted.Set(false)
	tt.Frame()
	if state.Font != (editor.Font{}) {
		t.Fatalf("font after build = %+v", state.Font)
	}
	state.New = editor.NewBuffer("new\nbuffer")
	state.LineTop(editor.DiffNew, 1)
	state.SetScrollY(0)
	state.Font = editor.Font{Family: "Courier", Size: 15}
	mounted.Set(true)
	tt.Frame()
	if state.Font.Family != "Courier" || state.Font.Size != 15 {
		t.Fatalf("explicit font after buffer replacement = %+v", state.Font)
	}
}
