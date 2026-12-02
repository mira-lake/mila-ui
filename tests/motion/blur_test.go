package motion_test

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextMotionAllocatesChannelsOnPlayback(t *testing.T) {
	for _, component := range []string{"BlurOutUp", "TextSwapStep"} {
		t.Run(component, func(t *testing.T) {
			hidden, cancel, label := true, false, "Ready"
			var rt reflect.Value
			var settled bool
			tt := ui.NewTester(func(c *ui.Context) {
				rt = reflect.ValueOf(c).Elem().FieldByName("rt").Elem()
				ui.Box(c).Fill().Hidden(hidden).Children(func() {
					for i := range 64 {
						value := "Ready"
						if i == 0 {
							value = label
						}
						if component == "BlurOutUp" {
							el := motion.BlurOutUp(c, value, motion.BlurOutUpOptions{Mode: motion.BlurOutUpWhole, ReduceMotion: cancel})
							if i == 0 {
								settled = el.Settled("blur-out-up")
							}
						} else {
							owner := ui.Box(c).Size(24, 18)
							st := ui.Local(owner, "swap", func() motion.TextSwapState { return motion.TextSwapState{} })
							st.Step(c, owner, "label", value, motion.TextSwapStepOptions{Visible: true, Cancel: cancel})
							if i == 0 {
								settled = owner.Settled("label")
							}
						}
					}
				})
			}, 48, 40)
			channels := func() int {
				count := 0
				it := rt.FieldByName("states").MapRange()
				for it.Next() {
					count += it.Value().Elem().FieldByName("motions").Len()
				}
				return count
			}
			hidden, cancel = false, true
			tt.Frame()
			cancel = false
			tt.Frame()
			if got := channels(); got != 0 || tt.FramePending() {
				t.Fatalf("64 cold mounts: channels=%d pending=%v", got, tt.FramePending())
			}
			label = "Busy"
			tt.Frame()
			if got := channels(); got != 1 || settled || !tt.FramePending() {
				t.Fatalf("first play: channels=%d settled=%v pending=%v", got, settled, tt.FramePending())
			}
			cancel = true
			tt.Frame()
			if !settled || tt.FramePending() {
				t.Fatalf("canceled play: settled=%v pending=%v", settled, tt.FramePending())
			}
		})
	}
}

func saveInspectPNG(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_MOTION_INSPECT_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestBlurOutUpKeyedUpdateMountRevealAndScripts(t *testing.T) {
	cases := []struct {
		name string
		text string
		next string
		dir  ui.Direction
		mode motion.BlurOutUpMode
	}{
		{"english-staggered", "Calm motion, anchored in clarity", "Ready to ship v0.10", ui.LeftToRight, motion.BlurOutUpStaggered},
		{"cjk-staggered", "界面动效，克制而有呼吸感", "发布 Mila v0.10 版本", ui.LeftToRight, motion.BlurOutUpStaggered},
		{"cjk-grapheme", "思考与构建", "已完成验证", ui.LeftToRight, motion.BlurOutUpGrapheme},
		{"emoji-zwj", "Hello 👋🏽 世界", "Ship 🚀✨ 完成", ui.LeftToRight, motion.BlurOutUpStaggered},
		{"rtl-arabic", "جارٍ تحضير الإصدار", "اكتمل البناء بنجاح", ui.RightToLeft, motion.BlurOutUpStaggered},
		{"whole-label", "Whole block reveal", "Second headline", ui.LeftToRight, motion.BlurOutUpWhole},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			label := tc.text
			replay := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Direction(tc.dir).Background(c.Theme().Background).Padding(24).Children(func() {
					c.Key("blur")
					motion.BlurOutUp(c, label, motion.BlurOutUpOptions{
						Key:  replay,
						Mode: tc.mode,
					}).FontSize(20).FontWeight(600).TextColor(c.Theme().Text)
				})
			}, 420, 100)

			// Default RevealOnMount=false settles quietly on initial mount.
			if tt.FramePending() {
				t.Fatal("initial mount without RevealOnMount should not schedule frames")
			}
			if !tt.HasText(tc.text) {
				t.Fatalf("missing initial text %q", tc.text)
			}

			// Changing text triggers blur-and-rise reveal and settles cleanly.
			label = tc.next
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("changing text did not start BlurOutUp reveal")
			}
			tt.Advance(140 * time.Millisecond)
			mid := slices.Clone(tt.Image().Pix)
			if !tt.HasText(tc.next) {
				t.Fatalf("missing updated text %q mid-reveal", tc.next)
			}
			if _, ghost := tt.Access(tc.text); ghost {
				t.Fatalf("old text %q leaked into accessibility tree", tc.text)
			}

			tt.Advance(900 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("BlurOutUp did not settle to zero pending frames")
			}
			settled := slices.Clone(tt.Image().Pix)
			if bytes.Equal(mid, settled) {
				t.Fatal("BlurOutUp mid-frame matched settled frame; no visual animation observed")
			}

			// Incrementing Key replays the entrance even when text is unchanged.
			replay++
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("incrementing Key did not replay BlurOutUp")
			}
			// Rapid interruption mid-flight settles cleanly.
			tt.Advance(100 * time.Millisecond)
			replay++
			tt.Frame()
			tt.Advance(950 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("interrupted BlurOutUp replay did not settle")
			}
		})
	}
}

func TestBlurOutUpRevealOnMountAndHiddenRoute(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run("mount-"+modeName(mode), func(t *testing.T) {
			shown := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Background(c.Theme().Background).Hidden(!shown).Padding(24).Children(func() {
					c.Key("hero")
					motion.BlurOutUp(c, "发布 Mila 文本动效", motion.BlurOutUpOptions{
						Mode:          mode,
						RevealOnMount: true,
					}).FontSize(22).FontWeight(600).TextColor(c.Theme().Text)
				})
			}, 420, 100)

			// Inside Hidden(true), RevealOnMount must not schedule frames.
			if tt.FramePending() {
				t.Fatal("hidden route with RevealOnMount scheduled animation frames")
			}
			tt.Advance(200 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("hidden route continued scheduling frames")
			}

			// Revealing the route plays the entrance once and settles cleanly.
			shown = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("unhiding RevealOnMount BlurOutUp did not start reveal")
			}
			tt.Advance(120 * time.Millisecond)
			mid := slices.Clone(tt.Image().Pix)
			tt.Advance(950 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("RevealOnMount BlurOutUp did not settle")
			}
			if bytes.Equal(mid, tt.Image().Pix) {
				t.Fatal("RevealOnMount did not animate between mid-frame and settled")
			}
		})
	}
}

func TestBlurOutUpPendingMountSettlesWhenRevealedInInactiveWindow(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			shown := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Background(ui.RGB(0, 0, 0)).Children(func() {
					ui.Box(c).Hidden(!shown).Children(func() {
						motion.BlurOutUp(c, "Ready", motion.BlurOutUpOptions{
							Mode: mode, RevealOnMount: true,
						}).TextColor(ui.RGB(255, 255, 255))
					})
				})
			}, 120, 40)
			empty := bytes.Clone(tt.Image().Pix)
			tt.SetWindowActive(false)
			shown = true
			tt.Frame()
			rest := bytes.Clone(tt.Image().Pix)
			if bytes.Equal(empty, rest) || tt.FramePending() {
				t.Fatal("pending reveal did not show the resting label in the inactive window")
			}
			tt.SetWindowActive(true)
			tt.Frame()
			if !bytes.Equal(rest, tt.Image().Pix) || tt.FramePending() {
				t.Fatal("restoring window activation replayed the settled reveal")
			}
		})
	}
}

func TestBlurOutUpMotionGuardsAndLateDisable(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		for _, tc := range []struct {
			name                                       string
			optReduce, sysReduce, disable, hide, inact bool
		}{
			{"instance-reduce", true, false, false, false, false},
			{"system-reduce", false, true, false, false, false},
			{"disabled-ancestor", false, false, true, false, false},
			{"window-hidden", false, false, false, true, false},
			{"window-inactive", false, false, false, false, true},
		} {
			t.Run(modeName(mode)+"/"+tc.name, func(t *testing.T) {
				label := "Initial copy"
				optReduce := tc.optReduce
				disabled := tc.disable
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Fill().Background(c.Theme().Background).Padding(20).Disabled(disabled).Children(func() {
						c.Key("guarded")
						motion.BlurOutUp(c, label, motion.BlurOutUpOptions{
							Mode:         mode,
							ReduceMotion: optReduce,
						}).FontSize(18).TextColor(c.Theme().Text)
					})
				}, 360, 90, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.sysReduce}})

				if tc.hide {
					tt.SetWindowHidden(true)
				}
				if tc.inact {
					tt.SetWindowActive(false)
				}
				label = "Updated copy"
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s: updating text under guard scheduled frames", tc.name)
				}

				// Restoring motion without a new text/Key change must not replay.
				optReduce = false
				disabled = false
				if tc.sysReduce {
					tt.SetPreferences(ui.Preferences{})
				}
				if tc.hide {
					tt.SetWindowHidden(false)
				}
				if tc.inact {
					tt.SetWindowActive(true)
				}
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s: restoring motion replayed a stale BlurOutUp", tc.name)
				}
			})
		}

		t.Run(modeName(mode)+"/midflight-reduce-and-late-disable", func(t *testing.T) {
			label := "First"
			optReduce := false
			lateDisabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				col := ui.Column(c).Fill().Background(c.Theme().Background).Padding(20)
				col.Children(func() {
					c.Key("mid")
					motion.BlurOutUp(c, label, motion.BlurOutUpOptions{
						Mode:         mode,
						ReduceMotion: optReduce,
					}).FontSize(18).TextColor(c.Theme().Text)
				})
				col.Disabled(lateDisabled)
			}, 360, 90)

			// Trigger mid-flight instance ReduceMotion convergence.
			label = "Second"
			tt.Frame()
			tt.Advance(80 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("expected active BlurOutUp before mid-flight ReduceMotion")
			}
			optReduce = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("mid-flight ReduceMotion did not settle BlurOutUp immediately")
			}

			// Re-enable and verify late parent Disabled after Children settles.
			optReduce = false
			label = "Third"
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			lateDisabled = true
			tt.Frame()
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("late parent Disabled after Children did not settle BlurOutUp")
			}
		})
	}
}

func TestBlurOutUpNonFiniteAndEmptyOptions(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	label := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Children(func() {
			c.Key("nf")
			motion.BlurOutUp(c, label, motion.BlurOutUpOptions{
				Duration: -time.Second,
				Stagger:  -time.Millisecond,
				Distance: nan,
				Blur:     inf,
			}).FontSize(16)
		})
	}, 260, 80)

	if tt.FramePending() {
		t.Fatal("empty BlurOutUp should not schedule frames")
	}
	label = "Safe fallback"
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("BlurOutUp with sanitized non-finite options did not animate")
	}
	tt.Advance(900 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("sanitized BlurOutUp did not settle")
	}
}

func TestBlurOutUpOffscreenScrollAndMidFlightScrollOut(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			label := "Top headline"
			var sv ui.ScrollState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Scroll(c.Key("sc")).Fill().TrackScroll(&sv).Children(func() {
					ui.Column(c).FillWidth().Padding(16).Children(func() {
						c.Key("blur")
						motion.BlurOutUp(c, label, motion.BlurOutUpOptions{
							Mode: mode,
						}).FontSize(18).TextColor(c.Theme().Text)
						ui.Box(c).FillWidth().Height(420)
					})
				})
			}, 320, 90)

			// Scroll offscreen and let layout settle.
			sv.Y = 260
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("settled scrolled-out BlurOutUp unexpectedly pending")
			}

			// Updating text while scrolled out must not schedule frames.
			label = "Updated while offscreen"
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("scrolled-out BlurOutUp update scheduled animation frames")
			}

			// Scrolling back into view must stay settled (no stale replay).
			sv.Y = 0
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("scrolling BlurOutUp back into view replayed suppressed offscreen update")
			}

			// Mid-flight scroll-out must cancel animation immediately.
			label = "Mid-flight headline"
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("visible BlurOutUp did not stay active mid-flight")
			}
			sv.Y = 260
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("mid-flight scroll-out did not cancel BlurOutUp")
			}
			sv.Y = 0
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("returning after mid-flight scroll-out resumed stale BlurOutUp")
			}
		})
	}
}

func TestBlurOutUpHiddenRouteUpdatesAndMidFlightHide(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			shown := true
			label := "Initial headline"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Background(c.Theme().Background).Hidden(!shown).Padding(20).Children(func() {
					c.Key("blur")
					motion.BlurOutUp(c, label, motion.BlurOutUpOptions{
						Mode: mode,
					}).FontSize(18).TextColor(c.Theme().Text)
				})
			}, 360, 90)

			if tt.FramePending() {
				t.Fatal("initial visible BlurOutUp without RevealOnMount should be settled")
			}

			// Hide route, update text, wait 30ms, then unhide: must NOT replay.
			shown = false
			tt.Frame()
			label = "Hidden update"
			tt.Frame()
			tt.Advance(30 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("hidden route BlurOutUp update scheduled frames")
			}
			shown = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("showing route replayed BlurOutUp update made while hidden")
			}

			// Mid-flight hide/show must converge immediately and not resume stale pose.
			label = "Active reveal"
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("expected active BlurOutUp before mid-flight hide")
			}
			shown = false
			tt.Frame()
			tt.Advance(30 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("mid-flight Hidden(true) kept BlurOutUp pending")
			}
			shown = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("unhiding after mid-flight hide resumed stale BlurOutUp")
			}
		})
	}
}

func TestBlurOutUpSameTextReplayPreservesSelection(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			replay := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Background(c.Theme().Background).Padding(20).Children(func() {
					c.Key("sel")
					motion.BlurOutUp(c, "Selectable headline", motion.BlurOutUpOptions{
						Key:  replay,
						Mode: mode,
					}).FontSize(18).TextColor(c.Theme().Text).Selectable()
				})
			}, 360, 90)

			if err := tt.Click("Selectable headline"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != "Selectable headline" {
				t.Fatalf("initial copy = %q, want %q", got, "Selectable headline")
			}

			// Clear clipboard, trigger same-text replay, wait for settlement, and copy again without reselecting.
			tt.SetClipboard("")
			replay++
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("same-text replay did not start BlurOutUp animation")
			}
			tt.Advance(900 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("same-text replay did not settle")
			}
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got != "Selectable headline" {
				t.Fatalf("copy after same-text replay = %q, want %q (selection lost)", got, "Selectable headline")
			}
		})
	}
}

func TestBlurOutUpNonReflexiveNaNKeySettles(t *testing.T) {
	type nanBox struct{ v float64 }
	keys := []struct {
		name string
		key  any
	}{
		{"float64-nan", math.NaN()},
		{"float32-nan", float32(math.NaN())},
		{"struct-nan", nanBox{math.NaN()}},
	}
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		for _, kc := range keys {
			t.Run(modeName(mode)+"/"+kc.name, func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Fill().Background(c.Theme().Background).Padding(16).Children(func() {
						c.Key("nan")
						motion.BlurOutUp(c, "Stable headline", motion.BlurOutUpOptions{
							Key:  kc.key,
							Mode: mode,
						}).FontSize(18).TextColor(c.Theme().Text)
					})
				}, 320, 80)

				if tt.FramePending() {
					t.Fatal("initial NaN key scheduled frames without RevealOnMount")
				}
				for range 5 {
					tt.Frame()
					if tt.FramePending() {
						t.Fatal("repeated rebuild with NaN key restarted BlurOutUp")
					}
				}
				tt.Advance(time.Second)
				if tt.FramePending() {
					t.Fatal("NaN key remained pending after 1s")
				}
			})
		}
	}
}

func modeName(m motion.BlurOutUpMode) string {
	switch m {
	case motion.BlurOutUpWhole:
		return "whole"
	case motion.BlurOutUpGrapheme:
		return "grapheme"
	default:
		return "staggered"
	}
}
