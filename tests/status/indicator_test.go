package status_test

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	statusui "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatePresentationMethods(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		var check bool
		tt := ui.NewTester(func(c *ui.Context) {
			if !check {
				return
			}
			tok := theme.TokensFor(c.Theme())
			for _, tc := range []struct {
				state  statusui.State
				en, zh string
				glyph  *ui.SVG
				color  ui.Color
			}{
				{statusui.StatusUnknown, "Status unknown", "状态未知", icons.Minus(), tok.Status.Neutral.Mark},
				{statusui.StatusPending, "Pending", "等待中", icons.Clock(), tok.Status.Neutral.Mark},
				{statusui.StatusRunning, "In progress", "处理中", icons.LoaderCircle(), tok.Action.InlineText},
				{statusui.StatusDone, "Completed", "已完成", icons.Check(), tok.Status.Success.Mark},
				{statusui.StatusFailed, "Failed", "失败", icons.X(), tok.Status.Danger.Mark},
				{255, "Status unknown", "状态未知", icons.Minus(), tok.Status.Neutral.Mark},
			} {
				want := tc.en
				if locale == "zh-Hans" {
					want = tc.zh
				}
				if tc.state.Text(c) != want || tc.state.Glyph() != tc.glyph || tc.state.Color(c) != tc.color {
					t.Errorf("state %d (%s): got %q, glyph %p, color %v; want %q, %p, %v", tc.state, locale, tc.state.Text(c), tc.state.Glyph(), tc.state.Color(c), want, tc.glyph, tc.color)
				}
			}
		}, 300, 100)
		tt.SetLocale(locale)
		check = true
		tt.Frame()
	}
}

func TestStatusIndicatorNamesShapesAndNoninteractiveSemantics(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			state := statusui.StatusUnknown
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Width(220).Children(func() {
					ui.Button(c, "Before")
					c.Key("rename")
					statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: state, Label: "Rename", ReduceMotion: true})
					ui.Button(c, "After")
				})
			}, 390, 400)
			tt.SetLocale(locale)
			states := []statusui.State{statusui.StatusUnknown, statusui.StatusPending, statusui.StatusRunning, statusui.StatusDone, statusui.StatusFailed, 255}
			labels := []string{"状态未知", "等待中", "处理中", "已完成", "失败", "状态未知"}
			if locale == "en" {
				labels = []string{"Status unknown", "Pending", "In progress", "Completed", "Failed", "Status unknown"}
			}
			var original ui.Rect
			for i, next := range states {
				state = next
				tt.Frame()
				name := "Rename，" + labels[i]
				if locale == "en" {
					name = "Rename, " + labels[i]
				}
				status, ok := tt.AccessByRole(ui.RoleStatus, name)
				if !ok || status.Focusable || status.Checked || status.Busy || status.Bounds.W <= 0 || status.Bounds.H < 24 {
					t.Fatalf("status lost noninteractive semantics: %s %+v", name, status)
				}
				if i == 0 {
					original = status.Bounds
				} else if status.Bounds != original {
					t.Fatalf("state changed the label/marker slot: %v -> %v", original, status.Bounds)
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
	state := statusui.StatusRunning
	hidden := false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Hidden(hidden).Children(func() {
			c.Key("operation")
			statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: state})
		})
	}, 300, 100)

	hidden = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, ""); ok {
		t.Fatal("hidden status is still exposed")
	}
	state = statusui.StatusDone
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("hidden completion scheduled view rebuilds")
	}

	hidden = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已完成"); !ok || tt.FramePending() {
		t.Fatal("showing a completed status did not settle immediately")
	}
	completed := bytes.Clone(tt.Image().Pix)
	before := builds
	tt.Advance(200 * time.Millisecond)
	if builds != before || !bytes.Equal(completed, tt.Image().Pix) {
		t.Fatal("showing a completed status requested more rendering")
	}
}

func TestStatusIndicatorMotionNeverCompletesTheHostTask(t *testing.T) {
	state := statusui.StatusRunning
	mounted := true
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if mounted {
			c.Key("operation")
			statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: state})
		}
	}, 300, 100)
	if _, ok := tt.AccessByRole(ui.RoleProgress, ""); ok {
		t.Fatal("decorative spinner announced a second status")
	}
	before := bytes.Clone(tt.Image().Pix)
	beforeBuilds := builds
	tt.Advance(100 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) || builds != beforeBuilds {
		t.Fatal("running indicator did not animate through paint alone")
	}
	tt.Advance(5 * time.Second)
	if state != statusui.StatusRunning || !tt.HasText("处理中") {
		t.Fatal("elapsed animation time completed a task")
	}
	state = statusui.StatusDone
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, "已完成"); !ok {
		t.Fatal("completion semantics waited for the animation")
	}
	entering := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(300 * time.Millisecond)
	if bytes.Equal(entering, tt.Image().Pix) {
		t.Fatal("completion transition did not reveal the check")
	}
	if tt.FramePending() {
		t.Fatal("completed status kept requesting animation frames")
	}
	completed := bytes.Clone(tt.Image().Pix)
	state = statusui.StatusFailed
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("失败") || state != statusui.StatusFailed || tt.FramePending() {
		t.Fatal("terminal failure changed or kept a spinner active")
	}
	mounted = false
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	state = statusui.StatusDone
	mounted = true
	tt.Frame()
	if tt.FramePending() || !bytes.Equal(completed, tt.Image().Pix) {
		t.Fatal("remounting an already completed task replayed the reveal")
	}
}

func TestStatusIndicatorReducedMotionAndWrapping(t *testing.T) {
	for _, system := range []bool{false, true} {
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Width(140).Children(func() {
				statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{
					State: statusui.StatusRunning, Label: strings.Repeat("较长的任务名称", 5), ReduceMotion: !system,
				})
			})
		}, 160, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
		tt.Advance(300 * time.Millisecond)
		before := append([]byte(nil), tt.Image().Pix...)
		tt.Advance(time.Second)
		if !bytes.Equal(before, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("reduced motion kept the running marker animated")
		}
		status, ok := tt.AccessByRole(ui.RoleStatus, strings.Repeat("较长的任务名称", 5)+"，处理中")
		if !ok || status.Bounds.H <= 24 || status.Bounds.X+status.Bounds.W > 160 {
			t.Fatalf("long task label did not wrap within its parent: %+v", status)
		}
	}
}

func TestStatusSymbolHonorsReducedMotion(t *testing.T) {
	for _, mode := range []struct {
		name          string
		local, system bool
	}{
		{name: "normal"},
		{name: "instance", local: true},
		{name: "system", system: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			tt := ui.NewTesterWith(func(c *ui.Context) {
				marker := ui.Box(c).Size(24, 24).Center()
				glyph, color := statusui.StatusRunning.Glyph(), statusui.StatusRunning.Color(c)
				statusui.Symbol(c, marker, statusui.StatusRunning, glyph, "", color, 16, mode.local)
			}, 100, 60, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode.system}})
			first := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if moved := !bytes.Equal(first, tt.Image().Pix); moved != (!mode.local && !mode.system) {
				t.Fatalf("standalone running symbol animated=%t", moved)
			}
		})
	}
}

func BenchmarkStatusIndicatorHiddenCompletion(b *testing.B) {
	state := statusui.StatusRunning
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Hidden(true).Children(func() {
			statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: state})
		})
	}, 300, 100)
	b.ReportAllocs()
	builds = 0
	for b.Loop() {
		state = statusui.StatusRunning
		tt.Frame()
		state = statusui.StatusDone
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
	}
	b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
}

func TestStatusIndicatorSemanticMarkerAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, hc), func(t *testing.T) {
				appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				tok := theme.TokensForAppearance(appearance)
				var mark ui.Color
				backdrop := tok.Surface.Canvas
				if mode == theme.AppearanceBlack {
					backdrop = tok.Surface.Pressed
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					mark = statusui.StatusFailed.Color(c)
					ui.Row(c).Fill().Padding(8).Gap(4).Background(backdrop).Children(func() {
						statusui.StatusIndicator(c, statusui.StatusIndicatorOptions{State: statusui.StatusFailed, ReduceMotion: true}).Label("Failure")
					})
				}, 160, 54)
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
				if ratio := theme.ContrastRatio(mark, ui.RGB(bg.R, bg.G, bg.B)); ratio < theme.ContrastNonText {
					t.Errorf("danger mark contrast = %.2f", ratio)
				}
			})
		}
	}
}
