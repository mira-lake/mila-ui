package status_test

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	statusui "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatePresentationMethods(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		var checked bool
		rev := ui.NewSignal(0)
		tt := testkit.New(t, func() {
			c := ui.Current()
			tokens := theme.TokensOf()
			ui.Effect(func() {
				_ = rev.Get()
				loc := c.Locale()
				if loc == "" {
					return
				}
				tok := tokens.Get()
				for _, tc := range []struct {
					state  statusui.State
					en, zh string
					glyph  *ui.SVG
					color  s.Color
				}{
					{statusui.Unknown, "Status unknown", "状态未知", icons.Minus(), tok.Status.Neutral.Mark},
					{statusui.Pending, "Pending", "等待中", icons.Clock(), tok.Status.Neutral.Mark},
					{statusui.Running, "In progress", "处理中", icons.LoaderCircle(), tok.Action.InlineText},
					{statusui.Done, "Completed", "已完成", icons.Check(), tok.Status.Success.Mark},
					{statusui.Failed, "Failed", "失败", icons.X(), tok.Status.Danger.Mark},
					{255, "Status unknown", "状态未知", icons.Minus(), tok.Status.Neutral.Mark},
				} {
					want := tc.en
					if locale == "zh-Hans" {
						want = tc.zh
					}
					if tc.state.Text() != want || tc.state.Glyph() != tc.glyph || tc.state.Color(tok) != tc.color || tc.state.Color(nil) != tc.color {
						t.Errorf("state %d (%s): got %q, glyph %p, color %v; want %q, %p, %v",
							tc.state, locale, tc.state.Text(), tc.state.Glyph(), tc.state.Color(tok), want, tc.glyph, tc.color)
					}
				}
				checked = true
			})
		}, testkit.WithSize(300, 100))
		tt.SetLocale(locale)
		rev.Set(1)
		tt.Frame()
		if !checked {
			t.Fatalf("locale %s check did not run", locale)
		}
	}
}

func TestStatusIndicatorNamesShapesAndNoninteractiveSemantics(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			stateSig := ui.NewSignal(statusui.Unknown)
			reduced := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(220)).Children(func() {
					ui.Button("Before")
					theme.WithReducedMotion(reduced, func() {
						statusui.Indicator(stateSig.Get, statusui.StatusIndicatorOptions{
							Label: prop.Str("Rename"),
						}).Key("rename")
					})
					ui.Button("After")
				})
			}, testkit.WithSize(390, 400), testkit.WithMode(mode))
			tt.SetLocale(locale)
			tt.Frame()

			allStates := []statusui.State{statusui.Unknown, statusui.Pending, statusui.Running, statusui.Done, statusui.Failed, 255}
			labels := []string{"状态未知", "等待中", "处理中", "已完成", "失败", "状态未知"}
			if locale == "en" {
				labels = []string{"Status unknown", "Pending", "In progress", "Completed", "Failed", "Status unknown"}
			}
			var original ui.Rect
			for i, next := range allStates {
				stateSig.Set(next)
				tt.Frame()
				name := "Rename，" + labels[i]
				if locale == "en" {
					name = "Rename, " + labels[i]
				}
				st, ok := tt.AccessByRole(ui.RoleStatus, name)
				if !ok || st.Focusable || st.Checked || st.Busy || st.Bounds.W <= 0 || st.Bounds.H < 24 {
					t.Fatalf("status lost noninteractive semantics: %s %+v", name, st)
				}
				if i == 0 {
					original = st.Bounds
				} else if st.Bounds != original {
					t.Fatalf("state changed the label/marker slot: %v -> %v", original, st.Bounds)
				}
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Before") {
				t.Fatal("first button did not take focus")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") {
				t.Fatal("indicator inserted a Tab stop")
			}
		}
	}
}

func TestStatusIndicatorCompletionWhileHiddenSettlesBeforeShowing(t *testing.T) {
	stateSig := ui.NewSignal(statusui.Running)
	hiddenSig := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Hidden(hiddenSig).Children(func() {
			statusui.Indicator(stateSig.Get, statusui.StatusIndicatorOptions{}).Key("operation")
		})
	}, testkit.WithSize(300, 100))

	hiddenSig.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("hidden status is still exposed")
	}
	stateSig.Set(statusui.Done)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("hidden completion scheduled reveal frames")
	}

	hiddenSig.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已完成"); !ok || tt.FrameRequested() || tt.Animating() {
		t.Fatal("showing a completed status did not settle immediately")
	}
	completed := bytes.Clone(tt.Image().Pix)
	tt.AssertBudget("settled hidden completion stays idle", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Painted: testkit.Zero,
	}, func() {
		tt.Advance(200 * time.Millisecond)
	})
	if !bytes.Equal(completed, tt.Image().Pix) {
		t.Fatal("showing a completed status altered pixels without input")
	}
}

func TestStatusIndicatorMotionNeverCompletesTheHostTask(t *testing.T) {
	stateSig := ui.NewSignal(statusui.Running)
	mountedSig := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mountedSig, func() {
			statusui.Indicator(stateSig.Get, statusui.StatusIndicatorOptions{}).Key("operation")
		})
	}, testkit.WithSize(300, 100))
	if _, ok := tt.AccessByRole(ui.RoleProgress, ""); ok {
		t.Fatal("decorative spinner announced a second status")
	}
	before := bytes.Clone(tt.Image().Pix)
	tt.AssertBudget("running indicator animates through paint alone", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero,
	}, func() {
		tt.Advance(100 * time.Millisecond)
	})
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("running indicator did not animate")
	}
	tt.Advance(5 * time.Second)
	if stateSig.Peek() != statusui.Running || !tt.HasText("处理中") {
		t.Fatal("elapsed animation time completed a task")
	}
	stateSig.Set(statusui.Done)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已完成"); !ok {
		t.Fatal("completion semantics waited for the animation")
	}
	entering := append([]byte(nil), tt.Image().Pix...)
	tt.AssertBudget("done reveal animates through paint alone", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero,
	}, func() {
		tt.Advance(300 * time.Millisecond)
	})
	if bytes.Equal(entering, tt.Image().Pix) {
		t.Fatal("completion transition did not reveal the check")
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("completed status kept requesting animation frames")
	}
	completed := bytes.Clone(tt.Image().Pix)
	stateSig.Set(statusui.Failed)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("失败") || stateSig.Peek() != statusui.Failed || tt.FrameRequested() || tt.Animating() {
		t.Fatal("terminal failure changed or kept a spinner active")
	}
	mountedSig.Set(false)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	stateSig.Set(statusui.Done)
	mountedSig.Set(true)
	tt.SettleFrames(2)
	if tt.FrameRequested() || tt.Animating() || !bytes.Equal(completed, tt.Image().Pix) {
		t.Fatal("remounting an already completed task replayed the reveal")
	}
}

func TestStatusIndicatorReducedMotionAndWrapping(t *testing.T) {
	for _, system := range []bool{false, true} {
		scoped := ui.NewSignal(!system)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(140)).Children(func() {
				theme.WithReducedMotion(scoped, func() {
					statusui.Indicator(func() statusui.State { return statusui.Running }, statusui.StatusIndicatorOptions{
						Label: prop.Str(strings.Repeat("较长的任务名称", 5)),
					})
				})
			})
		}, testkit.WithSize(160, 400), testkit.WithReduceMotion(system))
		tt.Advance(300 * time.Millisecond)
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(time.Second)
		if !bytes.Equal(before, tt.Image().Pix) || tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatal("reduced motion kept the running marker animated")
		}
		st, ok := tt.AccessByRole(ui.RoleStatus, strings.Repeat("较长的任务名称", 5)+"，处理中")
		if !ok || st.Bounds.H <= 24 || st.Bounds.X+st.Bounds.W > 160 {
			t.Fatalf("long task label did not wrap within its parent: %+v", st)
		}
	}
}

func TestStatusSymbolHonorsReducedMotion(t *testing.T) {
	for _, mode := range []struct {
		name          string
		local, system bool
	}{
		{name: "normal"},
		{name: "scoped", local: true},
		{name: "system", system: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			scoped := ui.NewSignal(mode.local)
			tt := testkit.New(t, func() {
				theme.WithReducedMotion(scoped, func() {
					marker := ui.Box().Style(s.Size(24, 24), s.Align(s.Center), s.Justify(s.Center))
					glyph, col := statusui.Running.Glyph(), statusui.Running.Color(nil)
					statusui.Symbol(marker, func() statusui.State { return statusui.Running }, statusui.SymbolOptions{
						Glyph: func() *ui.SVG { return glyph },
						Color: func() s.Color { return col },
						Size:  16,
					})
				})
			}, testkit.WithSize(100, 60), testkit.WithReduceMotion(mode.system))
			first := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if moved := !bytes.Equal(first, tt.Image().Pix); moved != (!mode.local && !mode.system) {
				t.Fatalf("standalone running symbol animated=%t", moved)
			}
		})
	}
}

func BenchmarkStatusIndicatorHiddenCompletion(b *testing.B) {
	stateSig := ui.NewSignal(statusui.Running)
	tt := testkit.New(b, func() {
		ui.Column().Hidden(true).Children(func() {
			statusui.Indicator(stateSig.Get, statusui.StatusIndicatorOptions{})
		})
	}, testkit.WithSize(300, 100))
	b.ReportAllocs()
	for b.Loop() {
		stateSig.Set(statusui.Running)
		tt.Frame()
		stateSig.Set(statusui.Done)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
	}
}

func TestStatusIndicatorSemanticMarkerAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
				tok := theme.ResolveOptions(opts, false)
				var mark s.Color
				backdrop := tok.Surface.Canvas
				if mode == theme.AppearanceBlack {
					backdrop = tok.Surface.Pressed
				}
				reduced := ui.NewSignal(true)
				tt := testkit.New(t, func() {
					mark = statusui.Failed.Color(nil)
					ui.Row().Style(s.Size(s.Fill), s.Padding(8), s.Gap(4), s.Background(backdrop)).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							statusui.Indicator(func() statusui.State { return statusui.Failed }, statusui.StatusIndicatorOptions{}).Label("Failure")
						})
					})
				}, testkit.WithSize(160, 54), testkit.WithAppearanceOptions(opts))
				node, ok := tt.AccessByRole(ui.RoleStatus, "Failure")
				if !ok {
					t.Fatal("missing failed status")
				}
				bg := tt.Image().RGBAAt(int(node.Bounds.X)+12, int(node.Bounds.Y)+4)
				if mode == theme.AppearanceBlack && bg != (color.RGBA{A: 255}) {
					t.Errorf("OLED marker face = %v, want opaque black", bg)
				}
				if mark != tok.Status.Danger.Mark {
					t.Errorf("danger ink = %v, want %v", mark, tok.Status.Danger.Mark)
				}
				if ratio := theme.ContrastRatio(mark, s.RGB(bg.R, bg.G, bg.B)); ratio < theme.ContrastNonText {
					t.Errorf("danger mark contrast = %.2f", ratio)
				}
			})
		}
	}
}

func TestStatusSymbolTextShapeCacheHitAndInvalidation(t *testing.T) {
	mounted := ui.NewSignal(true)
	stateSig := ui.NewSignal(statusui.Pending)
	textSig := ui.NewSignal("直")
	colSig := ui.NewSignal(s.RGB(0x28, 0x67, 0xa8))
	var (
		marker ui.Element
		ctx    *ui.Context
	)

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(mounted, func() {
			marker = ui.Box().Style(s.Size(24, 24), s.Align(s.Center), s.Justify(s.Center))
			statusui.Symbol(marker, stateSig.Get, statusui.SymbolOptions{
				Text:  textSig.Get,
				Color: colSig.Get,
				Size:  16,
			})
		})
	}, testkit.WithSize(100, 60), testkit.WithReduceMotion(true))
	t.Cleanup(func() { tt.SetLocale("") })
	tt.SetLocale("zh-Hans")

	textSys := ctx.TextSystem()
	if textSys == nil {
		t.Fatal("missing window TextSystem")
	}

	// Color-only repaint must reuse the cached text layout with zero rebuilds and zero reshaping.
	madeBefore := textSys.LayoutsMade()
	tt.AssertBudget("color change reuses cached text layout", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero,
	}, func() {
		colSig.Set(s.RGB(0xa6, 0x4e, 0x35))
		tt.Frame()
	})
	if got := textSys.LayoutsMade(); got != madeBefore {
		t.Fatalf("color-only repaint reshaped symbol text: LayoutsMade %d -> %d", madeBefore, got)
	}

	// Switching locale on identical CJK text ("直") advances TextSystem.Generation()
	// and must invalidate the cached layout so pixels match a fresh reference render.
	zhCached := tt.SnapshotRGBA()
	genBefore := textSys.Generation()
	madeBefore = textSys.LayoutsMade()
	tt.SetLocale("ja")
	if textSys.Generation() == genBefore {
		t.Fatalf("SetLocale(ja) did not advance TextSystem.Generation (remained %d)", genBefore)
	}
	if textSys.LayoutsMade() <= madeBefore {
		t.Fatalf("SetLocale(ja) kept stale cached symbol text layout: LayoutsMade %d -> %d", madeBefore, textSys.LayoutsMade())
	}
	jaCached := tt.SnapshotRGBA()

	renderRef := func(loc string) *testkit.Harness {
		ref := testkit.New(t, func() {
			m := ui.Box().Style(s.Size(24, 24), s.Align(s.Center), s.Justify(s.Center))
			statusui.Symbol(m, func() statusui.State { return statusui.Pending }, statusui.SymbolOptions{
				Text:  prop.Str("直"),
				Color: func() s.Color { return s.RGB(0xa6, 0x4e, 0x35) },
				Size:  16,
			})
		}, testkit.WithSize(100, 60), testkit.WithReduceMotion(true))
		ref.SetLocale(loc)
		return ref
	}
	zhRef := renderRef("zh-Hans").SnapshotRGBA()
	jaRef := renderRef("ja").SnapshotRGBA()
	if !testkit.ImagesEqual(jaCached, jaRef) {
		t.Fatal("locale-switched status symbol pixels do not match fresh ja reference")
	}
	if !testkit.ImagesEqual(zhRef, jaRef) && testkit.ImagesEqual(zhCached, jaCached) {
		t.Fatal("locale-switched status symbol kept zh-Hans glyph pixels after switching to ja")
	}

	// Exercise cache invalidation across text, RTL, scale, and mode updates, then clean unmount.
	textSig.Set("2")
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.SetScale(2)
	tt.Frame()
	tt.SetMode(theme.AppearanceDark)
	tt.Frame()
	if !marker.Valid() {
		t.Fatal("marker became invalid before unmount")
	}
	testkit.AssertCleanUnmount(t, tt, mounted)
}

func TestAsyncSymbolColor(t *testing.T) {
	var src *ui.AsyncSource[s.Color]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[s.Color]()
		src = supply
		statusui.Symbol(ui.Box().Style(s.Size(32)), func() statusui.State { return statusui.Done }, statusui.SymbolOptions{Color: input.Get})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	src.Resolve(s.RGB(222, 20, 40))
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("first resolved input did not repaint")
	}
}

func TestAsyncTaskMarker(t *testing.T) {
	var src *ui.AsyncSource[statusui.State]
	h := testkit.New(t, func() {
		input, supply := ui.NewAsyncSource[statusui.State]()
		src = supply
		statusui.TaskMarker(input.Get, statusui.TaskMarkerOptions{})
	}, testkit.WithReduceMotion(true))
	h.Frame()
	src.Resolve(statusui.Done)
	h.Frame()
	first := bytes.Clone(h.Image().Pix)
	src.Resolve(statusui.Pending)
	h.Frame()
	src.Resolve(statusui.Done)
	h.Frame()
	if !bytes.Equal(first, h.Image().Pix) {
		t.Fatal("first completed marker differs")
	}
}
