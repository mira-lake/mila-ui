package colorpicker_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUnavailableCloseRejectsSyncReopenWithoutReentry(t *testing.T) {
	for _, mode := range []string{"disabled", "window-hidden"} {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			st.SetDraft("unfinished")
			col := ui.NewSignal(s.Hex("#2F6BFF"))
			disabled := ui.NewSignal(false)
			closeCalls := 0
			const capCalls = 16

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
						OnOpenChange: func(open bool) {
							if !open {
								closeCalls++
								if closeCalls < capCalls && st.Invalid() {
									st.SetOpen(true)
								}
							}
						},
					}).Disabled(disabled)
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			if !st.Open() {
				t.Fatal("picker did not start open")
			}

			switch mode {
			case "disabled":
				disabled.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			tt.Frame()

			if closeCalls != 1 {
				t.Fatalf("%s: OnOpenChange(false) fired %d times, want 1", mode, closeCalls)
			}
			if st.Open() {
				t.Fatalf("%s: state.Open() stayed true after forced unavailable close", mode)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); ok {
				t.Fatalf("%s: popup remained mounted after forced unavailable close", mode)
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Fatalf("%s: forced close left pending frames or animation", mode)
			}

			// Restoring availability keeps the picker closed until opened again.
			switch mode {
			case "disabled":
				disabled.Set(false)
			case "window-hidden":
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			tt.Frame()
			if st.Open() || closeCalls != 1 {
				t.Fatalf("%s: after restore open=%v closeCalls=%d, want false and 1", mode, st.Open(), closeCalls)
			}
		})
	}
}

func TestOverlongInputRejectedBeforeTruncation(t *testing.T) {
	initial := s.Hex("#2F6BFF")
	cases := []struct {
		name    string
		payload string
		viaType bool
	}{
		{name: "paste-padded-8digit-hex", payload: strings.Repeat(" ", 57) + "#11223344"},
		{name: "paste-padded-invalid-hex", payload: strings.Repeat(" ", 57) + "#123abcBAD"},
		{name: "paste-trailing-invalid-rgb", payload: "rgb(1 2 3)" + strings.Repeat(" ", 54) + "invalid"},
		{name: "type-padded-8digit-hex", payload: strings.Repeat(" ", 57) + "#11223344", viaType: true},
		{name: "type-trailing-invalid-rgb", payload: "rgb(1 2 3)" + strings.Repeat(" ", 54) + "invalid", viaType: true},
		{name: "paste-surrogate-over-limit", payload: "#112233" + strings.Repeat(" ", 57) + "\U0001F600"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(initial)
			changes := 0

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label:    prop.Str("Accent"),
						OnChange: func(s.Color) { changes++ },
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			if tc.viaType {
				tt.Type(tc.payload)
			} else {
				tt.SetClipboard(tc.payload)
				tt.Key(ui.Cmd, ui.KeyV)
			}
			tt.Frame()

			if col.Peek() != initial || changes != 0 {
				t.Fatalf("overlong input committed color=%+v changes=%d, want unchanged %+v and 0", col.Peek(), changes, initial)
			}
			if !st.Invalid() {
				t.Fatalf("overlong input was not marked invalid: draft=%q", st.Draft())
			}

			// Positive control: replacing all with a normal padded valid color commits accurately.
			tt.Key(ui.Cmd, ui.KeyA)
			tt.SetClipboard("  #11223344  ")
			tt.Key(ui.Cmd, ui.KeyV)
			tt.Frame()
			if st.Invalid() || col.Peek() != s.Hex("#11223344") || changes != 1 {
				t.Fatalf("valid paste after overlong rejection failed: invalid=%v color=%+v changes=%d", st.Invalid(), col.Peek(), changes)
			}
		})
	}
}

func TestInitiallyOffscreenTriggerBlocksOpenAndEdit(t *testing.T) {
	for _, tc := range []struct {
		name     string
		inScroll bool
		winH     float32
	}{
		{name: "scrollview-below-fold", inScroll: true, winH: 480},
		{name: "beyond-window-height", inScroll: false, winH: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := s.Hex("#2244AA")
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(initial)
			spacerH := ui.NewSignal[float32](260)
			changes := 0

			tt := testkit.New(t, func() {
				content := func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
						ui.Box().Style(s.Width(10), s.Height(spacerH.Get))
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label:    prop.Str("Offscreen"),
							OnChange: func(s.Color) { changes++ },
						})
					})
				}
				if tc.inScroll {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(210)).Children(content)
				} else {
					content()
				}
			}, testkit.WithSize(420, tc.winH), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			if st.Open() {
				t.Fatalf("%s: initially offscreen picker stayed open", tc.name)
			}
			if popup, ok := tt.AccessByRole(ui.RolePopup, "Offscreen"); ok {
				t.Fatalf("%s: popup mounted while trigger never entered viewport: %+v", tc.name, popup.Bounds)
			}

			// Re-requesting open while still offscreen must stay closed.
			st.SetOpen(true)
			tt.Frame()
			if st.Open() {
				t.Fatalf("%s: SetOpen(true) opened while trigger remained offscreen", tc.name)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Offscreen"); ok {
				t.Fatalf("%s: popup mounted on SetOpen while trigger offscreen", tc.name)
			}
			if col.Peek() != initial || changes != 0 {
				t.Fatalf("%s: color mutated while offscreen: %+v changes=%d", tc.name, col.Peek(), changes)
			}

			// Bring trigger into view and verify normal open + edit works.
			spacerH.Set(8)
			tt.Frame()
			tt.Frame()
			st.SetOpen(true)
			tt.Frame()
			if !st.Open() {
				t.Fatalf("%s: failed to open after trigger moved into view", tc.name)
			}
			sv, ok := tt.AccessByRole(ui.RoleSlider, "Saturation and brightness")
			if !ok {
				t.Fatalf("%s: SV spectrum missing after opening in view", tc.name)
			}
			tt.ClickAt(ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.25, Y: sv.Bounds.Y + 20})
			if col.Peek() == initial || changes == 0 {
				t.Fatalf("%s: SV edit did not apply after trigger entered view", tc.name)
			}
		})
	}
}

func TestInitialMountAndRebindNotifyStateObservers(t *testing.T) {
	for _, open := range []bool{true, false} {
		name := "closed"
		if open {
			name = "open"
		}
		t.Run(name, func(t *testing.T) {
			st := colorpicker.NewState(open, colorpicker.FormatHex)
			blue := ui.NewSignal(s.Hex("#0000FF"))
			green := ui.NewSignal(s.Hex("#00FF00"))
			active := ui.NewSignal(blue)
			mounted := ui.NewSignal(false)

			var (
				watchedDraft   string
				watchedInvalid bool
				watchedHue     float64
			)
			tt := testkit.New(t, func() {
				ui.Watch(func() [3]any {
					return [3]any{st.Draft(), st.Invalid(), st.Hue()}
				}, func(next, _ [3]any) {
					watchedDraft = next[0].(string)
					watchedInvalid = next[1].(bool)
					watchedHue = next[2].(float64)
				})
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					ui.Text(func() string { return "obs:" + st.Draft() })
					ui.Show(mounted, func() {
						ui.DynamicOn(active.Get, func(sig *ui.Signal[s.Color]) {
							colorpicker.ColorPicker(st, sig, colorpicker.Options{
								Label: prop.Str("Accent"),
							})
						})
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			// First mount after observers already subscribed must notify them.
			mounted.Set(true)
			tt.Frame()
			if watchedDraft != "#0000FF" || watchedInvalid || math.Abs(watchedHue-240) > 0.5 || !tt.HasText("obs:#0000FF") {
				t.Fatalf("after initial mount: watched=(%q, inv=%v, hue=%.1f) texts=%v", watchedDraft, watchedInvalid, watchedHue, tt.Texts())
			}

			// Enter invalid draft, then rebind the same State to green signal.
			st.SetDraft("invalid")
			tt.Frame()
			if watchedDraft != "invalid" || !watchedInvalid {
				t.Fatalf("invalid draft not observed: draft=%q inv=%v", watchedDraft, watchedInvalid)
			}

			active.Set(green)
			tt.Frame()
			tt.Frame()
			if st.Draft() != "#00FF00" || st.Invalid() || math.Abs(st.Hue()-120) > 0.5 {
				t.Fatalf("direct state after rebind: draft=%q inv=%v hue=%.1f", st.Draft(), st.Invalid(), st.Hue())
			}
			if watchedDraft != "#00FF00" || watchedInvalid || math.Abs(watchedHue-120) > 0.5 || !tt.HasText("obs:#00FF00") {
				t.Fatalf("external observers stale after rebind: watched=(%q, inv=%v, hue=%.1f) texts=%v", watchedDraft, watchedInvalid, watchedHue, tt.Texts())
			}
		})
	}
}

func TestThemeSwitchAfterEqualRGBTokenSwapPreservesDraft(t *testing.T) {
	lightNative := *theme.Resolve(theme.AppearanceLight, false).Native
	lightNative.Accent = s.Hex("#123456")

	darkNative := *theme.Resolve(theme.AppearanceDark, false).Native
	darkNative.Accent = s.Hex("#FEDCBA")

	for _, tc := range []struct {
		name  string
		token s.Color
	}{
		{name: "palette-accent", token: s.Palette.Accent},
		{name: "light-dark", token: s.LightDark(s.Hex("#123456"), s.Hex("#FEDCBA"))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			subTheme := ui.NewSignal(&lightNative)
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#123456"))

			tt := testkit.New(t, func() {
				ui.Themed(subTheme).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("unfinished")
			tt.Frame()

			// Swap literal #123456 to a token that resolves to the same #123456 in light mode.
			col.Set(tc.token)
			tt.Frame()
			if st.Draft() != "unfinished" || !st.Invalid() {
				t.Fatalf("equal-RGB token swap cleared draft: draft=%q invalid=%v", st.Draft(), st.Invalid())
			}

			// Subsequent theme switch changes the resolved color without host ownership change:
			// active manual draft must stay intact.
			subTheme.Set(&darkNative)
			tt.Frame()
			tt.Frame()
			if st.Draft() != "unfinished" || !st.Invalid() || !tt.Focused("Color value") {
				t.Fatalf("theme switch after equal-RGB token swap lost draft: draft=%q invalid=%v focused=%v", st.Draft(), st.Invalid(), tt.Focused("Color value"))
			}
		})
	}
}

func TestRailGradientMatchesClickValue(t *testing.T) {
	const thumbRadius float32 = 9.5
	for _, tc := range []struct {
		name string
		winW float32
		rtl  bool
	}{
		{name: "wide-ltr", winW: 420, rtl: false},
		{name: "narrow-ltr", winW: 220, rtl: false},
		{name: "wide-rtl", winW: 420, rtl: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.RGB(255, 0, 0))

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
					})
				})
			}, testkit.WithSize(tc.winW, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			if tc.rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()

			hueNode := pickerPart(t, tt, ui.RoleSlider, "Hue")
			activeW := hueNode.Bounds.W - 2*thumbRadius
			if activeW <= 0 {
				t.Fatalf("invalid Hue slider bounds: %+v", hueNode.Bounds)
			}

			// Target 60° (pure yellow #FFFF00) along the effective thumb-center travel range.
			frac := float32(1.0 / 6.0)
			if tc.rtl {
				frac = 1 - frac
			}
			clickX := hueNode.Bounds.X + thumbRadius + activeW*frac
			clickY := hueNode.Bounds.Y + hueNode.Bounds.H/2

			// Sample painted pixel at clickX BEFORE clicking: must already be pure yellow (~60°).
			px := tt.Image().RGBAAt(int(math.Round(float64(clickX))), int(math.Round(float64(clickY))))
			if px.R < 245 || px.G < 245 || px.B > 15 {
				t.Fatalf("%s: Hue track pixel at 60° travel point (x=%.1f, W=%.1f) = %v, want ~yellow (255,255,0)",
					tc.name, clickX-hueNode.Bounds.X, hueNode.Bounds.W, px)
			}

			tt.ClickAt(ui.Point{X: clickX, Y: clickY})
			if math.Abs(st.Hue()-60) > 1 {
				t.Fatalf("%s: clicking yellow point selected Hue=%.1f (color=%v), want 60°", tc.name, st.Hue(), col.Peek())
			}

			// Verify Opacity gradient inside the active ramp near the 0% cap where
			// a full-width gradient diverges sharply from the thumb-inset mapping.
			col.Set(s.RGB(0, 0, 255))
			tt.Frame()
			opNode := pickerPart(t, tt, ui.RoleSlider, "Opacity")
			opActiveW := opNode.Bounds.W - 2*thumbRadius
			opMidY := opNode.Bounds.Y + opNode.Bounds.H/2

			// Cap right at the 0% thumb-center boundary (inset 9 DIP from outer edge):
			// alpha at this exact point must be 0% (pure neutral checker, zero blue ramp),
			// whereas an unaligned full-width gradient already blends ~5% blue (~12-15 delta).
			capEdgeX := opNode.Bounds.X + thumbRadius
			if tc.rtl {
				capEdgeX = opNode.Bounds.X + opNode.Bounds.W - thumbRadius
			}
			capPx := tt.Image().RGBAAt(int(math.Round(float64(capEdgeX))), int(math.Round(float64(opMidY))))
			if int(capPx.B)-int(capPx.R) > 3 {
				t.Fatalf("%s: Opacity 0%% thumb-center pixel (x=%.1f, W=%.1f) = %v, expected pure neutral checker (B-R<=3)",
					tc.name, capEdgeX-opNode.Bounds.X, opNode.Bounds.W, capPx)
			}

			// Sample near 15% of active travel and compare click value with visual position.
			opFrac := float32(0.15)
			if tc.rtl {
				opFrac = 1 - opFrac
			}
			opClickX := opNode.Bounds.X + thumbRadius + opActiveW*opFrac
			tt.ClickAt(ui.Point{X: opClickX, Y: opMidY})
			if got := pickerPart(t, tt, ui.RoleSlider, "Opacity").Value; got != "15%" {
				t.Fatalf("%s: clicking Opacity 15%% travel point selected %s, want 15%%", tc.name, got)
			}
		})
	}
}

func TestMalformedPointerCoordinatesIgnoredBySliders(t *testing.T) {
	nan := float32(math.NaN())
	for _, tc := range []struct {
		name   string
		slider string
		badX   float32
	}{
		{name: "hue-nan", slider: "Hue", badX: nan},
		{name: "opacity-nan", slider: "Opacity", badX: nan},
		{name: "opacity-extreme", slider: "Opacity", badX: 1000001},
		{name: "sv-nan", slider: "Saturation and brightness", badX: nan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#3377FF"))
			changes := 0

			tt := testkit.New(t, func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Label:    prop.Str("Accent"),
					OnChange: func(s.Color) { changes++ },
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			node := pickerPart(t, tt, ui.RoleSlider, tc.slider)
			validPt := ui.Point{X: node.Bounds.X + node.Bounds.W*0.35, Y: node.Bounds.Y + node.Bounds.H*0.35}
			tt.Press(validPt, 0)
			afterValid := col.Peek()
			changesAfterValid := changes
			if changesAfterValid == 0 {
				t.Fatalf("%s: valid press did not commit initial edit", tc.name)
			}

			badPt := ui.Point{X: tc.badX, Y: validPt.Y}
			tt.MoveTo(badPt)
			tt.Release(badPt)
			if col.Peek() != afterValid || changes != changesAfterValid {
				t.Fatalf("%s: malformed coordinate mutated color: got %+v (changes=%d), want %+v (%d)",
					tc.name, col.Peek(), changes, afterValid, changesAfterValid)
			}
		})
	}
}

func TestPopupClosePreservesContentDuringExitAndCancelsOnUnmount(t *testing.T) {
	isReddish := func(r, g, b uint8) bool {
		return int(r)-int(g) > 25 && int(r)-int(b) > 25
	}

	for _, mode := range []string{"set-open-false", "escape", "dismiss-then-unmount", "disable-during-exit", "reopen-during-exit"} {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(false, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#C53B3B"))
			mounted := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			canvasColor := s.Hex("#CCDDEE")
			changes := 0
			underClicks := 0

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(canvasColor), s.Gap(24)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(44)).Children(func() {
						ui.Show(mounted, func() {
							colorpicker.ColorPicker(st, col, colorpicker.Options{
								Label:    prop.Str("Accent"),
								OnChange: func(s.Color) { changes++ },
							}).Disabled(disabled)
						})
					})
					ui.Button("Beneath").Style(s.Width(240), s.Height(120)).OnClick(func() {
						underClicks++
					})
				})
			}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()
			closedImg := tt.Image()

			st.SetOpen(true)
			tt.Frame()
			tt.Advance(time.Second)

			sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
			sampleX := int(sv.Bounds.X + sv.Bounds.W*0.75)
			sampleY := int(sv.Bounds.Y + sv.Bounds.H*0.25)
			beneathPx := closedImg.RGBAAt(sampleX, sampleY)
			openPx := tt.Image().RGBAAt(sampleX, sampleY)
			if !isReddish(openPx.R, openPx.G, openPx.B) {
				t.Fatalf("%s: open spectrum sample %v is not reddish", mode, openPx)
			}

			switch mode {
			case "set-open-false":
				st.SetOpen(false)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "dismiss-then-unmount", "disable-during-exit", "reopen-during-exit":
				st.Dismiss()
			}
			tt.Frame()

			if st.Open() {
				t.Fatalf("%s: state remained open on close", mode)
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, "Accent"); ok {
				t.Fatalf("%s: popup stayed in accessibility tree during exit", mode)
			}
			// First exit frame must still show the spectrum content, not an empty white shell.
			midPx := tt.Image().RGBAAt(sampleX, sampleY)
			if !isReddish(midPx.R, midPx.G, midPx.B) {
				t.Fatalf("%s: popup content vanished on first exit frame: got %v (open=%v beneath=%v)", mode, midPx, openPx, beneathPx)
			}

			// Clicking the area under the exiting spectrum must pass through to
			// the underlying button without editing the exiting picker.
			tt.ClickAt(ui.Point{X: float32(sampleX), Y: float32(sampleY)})
			if col.Peek() != s.Hex("#C53B3B") || changes != 0 || underClicks != 1 {
				t.Fatalf("%s: exiting popup input/pass-through: color=%v changes=%d underClicks=%d", mode, col.Peek(), changes, underClicks)
			}
			// Move pointer off "Beneath" so resting pixel checks compare against
			// the unhovered button surface rather than its hover state.
			tt.MoveTo(ui.Point{X: 430, Y: 550})

			switch mode {
			case "dismiss-then-unmount":
				mounted.Set(false)
				tt.Frame()
				if got := tt.Image().RGBAAt(sampleX, sampleY); got != beneathPx {
					t.Fatalf("unmount during exit left popup painted: got %v, want %v", got, beneathPx)
				}
				if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("unmount during exit left animation active: anim=%v req=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
				}
			case "disable-during-exit":
				disabled.Set(true)
				tt.Frame()
				_ = tt.Image()
				tt.Frame()
				if got := tt.Image().RGBAAt(sampleX, sampleY); got != beneathPx {
					t.Fatalf("disable during exit left popup painted: got %v, want %v", got, beneathPx)
				}
				if tt.Animating() || tt.FrameRequested() {
					t.Fatalf("disable during exit left animation active: anim=%v req=%v", tt.Animating(), tt.FrameRequested())
				}
			case "reopen-during-exit":
				st.SetOpen(true)
				tt.Frame()
				tt.Advance(time.Second)
				if !st.Open() {
					t.Fatal("reopen during exit did not reopen state")
				}
				sv2 := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
				tt.ClickAt(ui.Point{X: sv2.Bounds.X + sv2.Bounds.W*0.2, Y: sv2.Bounds.Y + sv2.Bounds.H*0.8})
				if col.Peek() == s.Hex("#C53B3B") || changes != 1 {
					t.Fatalf("reopened picker after mid-exit could not edit color: col=%v changes=%d", col.Peek(), changes)
				}
			default:
				tt.Advance(time.Second)
				if got := tt.Image().RGBAAt(sampleX, sampleY); got != beneathPx {
					t.Fatalf("%s: exit did not finish to beneath surface: got %v, want %v", mode, got, beneathPx)
				}
				if tt.Animating() || tt.FrameRequested() {
					t.Fatalf("%s: settled exit still animating", mode)
				}
			}
		})
	}
}

func TestContrastPublicHelperRejectsUnresolvedThemedColors(t *testing.T) {
	white := s.Hex("#FFFFFF")
	cases := []struct {
		name   string
		fg, bg s.Color
	}{
		{name: "palette-accent-fg", fg: s.Palette.Accent, bg: white},
		{name: "palette-bg", fg: white, bg: s.Palette.Background},
		{name: "lightdark-transparent-bg", fg: white, bg: s.LightDark(s.Transparent, s.Hex("#666666"))},
		{name: "lightdark-fg", fg: s.LightDark(s.Hex("#111111"), s.Hex("#EEEEEE")), bg: white},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := colorpicker.Contrast(tc.fg, tc.bg)
			if r.Grade != colorpicker.ContrastUnknown || r.Ratio != 0 || r.Composited != s.Transparent {
				t.Fatalf("Contrast(%s) = %+v, want ContrastUnknown with zero ratio", tc.name, r)
			}
		})
	}
}

func TestSetOpenFalseWhileUnmountedClearsClampedFeedback(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2563EB"))
	mounted := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{Label: prop.Str("Accent")})
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Click("Color value"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("oklch(0.7 0.4 30)")
	tt.Frame()
	if !st.Clamped() {
		t.Fatal("expected Clamped() == true for out-of-gamut OKLCH")
	}

	mounted.Set(false)
	tt.Frame()
	st.SetOpen(false)
	if st.Open() || st.Clamped() {
		t.Fatalf("SetOpen(false) while unmounted left open=%v clamped=%v, want false/false", st.Open(), st.Clamped())
	}

	st.SetOpen(true)
	mounted.Set(true)
	tt.Frame()
	if st.Clamped() || tt.HasText("Mapped into sRGB gamut.") {
		t.Fatalf("stale clamped feedback reappeared after remount: clamped=%v texts=%v", st.Clamped(), tt.Texts())
	}
}

func TestWorkingHue360PreservedAcrossAchromaticUpdates(t *testing.T) {
	for _, mode := range []string{"swatch-click", "host-update", "text-input"} {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#FF0000"))
			gray := s.Hex("#808080")

			tt := testkit.New(t, func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Label:    prop.Str("Accent"),
					Swatches: staticSwatches(gray),
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if err := tt.Focus("Hue"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnd)
			if st.Hue() != 360 {
				t.Fatalf("Hue End gave %.2f, want 360", st.Hue())
			}

			switch mode {
			case "swatch-click":
				if err := tt.Click("Select swatch #808080"); err != nil {
					t.Fatal(err)
				}
			case "host-update":
				col.Set(gray)
				tt.Frame()
			case "text-input":
				if err := tt.Click("Color value"); err != nil {
					t.Fatal(err)
				}
				tt.Key(ui.Cmd, ui.KeyA)
				tt.Type("#808080")
				tt.Frame()
			}

			if st.Hue() != 360 {
				t.Fatalf("%s: Hue jumped to %.2f after gray update, want 360", mode, st.Hue())
			}
		})
	}
}

func TestShowContrastContractWithBackground(t *testing.T) {
	for _, tc := range []struct {
		name         string
		showContrast bool
		bg           s.Color
		wantSection  bool
		wantUnknown  bool
	}{
		{name: "bg-only-shows-ratio", showContrast: false, bg: s.Hex("#FFFFFF"), wantSection: true, wantUnknown: false},
		{name: "flag-only-shows-unknown", showContrast: true, bg: s.Color{}, wantSection: true, wantUnknown: true},
		{name: "neither-hides-section", showContrast: false, bg: s.Color{}, wantSection: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#1E40AF"))
			tt := testkit.New(t, func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Label:        prop.Str("Accent"),
					ShowContrast: tc.showContrast,
					Background:   staticBg(tc.bg),
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			_, hasGroup := tt.AccessByRole(ui.RoleGroup, "Contrast")
			if hasGroup != tc.wantSection {
				t.Fatalf("%s: contrast section visible=%v, want %v", tc.name, hasGroup, tc.wantSection)
			}
			if tc.wantSection && tt.HasText("Unknown background") != tc.wantUnknown {
				t.Fatalf("%s: Unknown background=%v, want %v (texts=%v)", tc.name, tt.HasText("Unknown background"), tc.wantUnknown, tt.Texts())
			}
		})
	}
}

func TestEscapeAutoRepeatAndSliderNoOpConsistency(t *testing.T) {
	t.Run("escape-repeat-does-not-close", func(t *testing.T) {
		for _, focusInInput := range []bool{true, false} {
			name := "panel-shortcut"
			if focusInInput {
				name = "text-input"
			}
			t.Run(name, func(t *testing.T) {
				st := colorpicker.NewState(true, colorpicker.FormatHex)
				col := ui.NewSignal(s.Hex("#2F6BFF"))
				escapes := 0
				tt := testkit.New(t, func() {
					ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
						colorpicker.ColorPicker(st, col, colorpicker.Options{Label: prop.Str("Accent")})
					})
				}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				tt.SetLocale("en")

				if focusInInput {
					if err := tt.Click("Color value"); err != nil {
						t.Fatal(err)
					}
					tt.Key(ui.Cmd, ui.KeyA)
					tt.Type("unfinished")
				} else {
					st.SetDraft("unfinished")
					tt.Frame()
					if err := tt.Focus("Hue"); err != nil {
						t.Fatal(err)
					}
				}

				// First press resets draft; auto-repeat from holding Escape must NOT close.
				tt.KeyPress(0, ui.KeyEscape)
				if !st.Open() || st.Invalid() || st.Draft() != "#2F6BFF" {
					t.Fatalf("initial Escape press: open=%v invalid=%v draft=%q", st.Open(), st.Invalid(), st.Draft())
				}
				tt.KeyRepeat(0, ui.KeyEscape)
				if !st.Open() {
					t.Fatal("Escape auto-repeat closed popup in a single key hold")
				}
				tt.KeyRelease(0, ui.KeyEscape)

				// Fresh Escape press now closes and returns focus to trigger.
				tt.KeyPress(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRelease(0, ui.KeyEscape)
				if escapes != 0 {
					t.Fatal("held Escape reached host")
				}
				tt.Key(0, ui.KeyEscape)
				if escapes != 1 {
					t.Fatal("fresh Escape did not reach host")
				}
				if st.Open() || !tt.Focused("Accent") {
					t.Fatalf("second Escape press did not close: open=%v focused=%v", st.Open(), tt.Focused("Accent"))
				}
			})
		}
	})

	t.Run("boundary-key-noop-preserves-draft", func(t *testing.T) {
		st := colorpicker.NewState(true, colorpicker.FormatHex)
		col := ui.NewSignal(s.Hex("#FF0000")) // Hue=0, S=1, V=1, Opacity=100%
		tt := testkit.New(t, func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{Label: prop.Str("Accent")})
		}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		st.SetDraft("unfinished")
		tt.Frame()
		if err := tt.Focus("Hue"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyHome)
		if st.Draft() != "unfinished" || !st.Invalid() {
			t.Fatalf("no-op Hue Home overwrote unfinished draft: draft=%q invalid=%v", st.Draft(), st.Invalid())
		}
		if err := tt.Focus("Opacity"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnd)
		if st.Draft() != "unfinished" || !st.Invalid() {
			t.Fatalf("no-op Opacity End overwrote unfinished draft: draft=%q invalid=%v", st.Draft(), st.Invalid())
		}
	})

	t.Run("escape-cancels-active-slider-drag", func(t *testing.T) {
		st := colorpicker.NewState(true, colorpicker.FormatHex)
		col := ui.NewSignal(s.Hex("#FF0000"))
		changes := 0
		tt := testkit.New(t, func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				OnChange: func(s.Color) { changes++ },
			})
		}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		st.SetDraft("unfinished")
		tt.Frame()
		hue := pickerPart(t, tt, ui.RoleSlider, "Hue")
		startPt := ui.Point{X: hue.Bounds.X + 4, Y: hue.Bounds.Y + hue.Bounds.H/2}
		endPt := ui.Point{X: hue.Bounds.X + hue.Bounds.W*0.6, Y: hue.Bounds.Y + hue.Bounds.H/2}

		// Press at already-0° endpoint (keeps unfinished draft), then Escape step 1 resets draft
		// and must also cancel the held drag so subsequent move/release does not edit color.
		tt.Press(startPt, 0)
		tt.Key(0, ui.KeyEscape)
		if !st.Open() || st.Invalid() {
			t.Fatalf("expected step-1 Escape reset while open: open=%v invalid=%v", st.Open(), st.Invalid())
		}
		tt.MoveTo(endPt)
		tt.Release(endPt)
		if col.Peek() != s.Hex("#FF0000") || changes != 0 {
			t.Fatalf("drag continued after Escape cancel: color=%v changes=%d", col.Peek(), changes)
		}
	})
}

func BenchmarkColorPickerOpacityDrag(b *testing.B) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2F6BFF"))
	tt := testkit.New(b, func() {
		colorpicker.ColorPicker(st, col, colorpicker.Options{
			Label:        prop.Str("Accent"),
			Background:   staticBg(s.Hex("#FFFFFF")),
			ShowContrast: true,
		})
	}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	op, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		b.Fatal("Opacity slider missing")
	}
	left := ui.Point{X: op.Bounds.X + op.Bounds.W*0.25, Y: op.Bounds.Y + op.Bounds.H/2}
	right := ui.Point{X: op.Bounds.X + op.Bounds.W*0.75, Y: op.Bounds.Y + op.Bounds.H/2}
	tt.Press(left, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			tt.MoveTo(right)
		} else {
			tt.MoveTo(left)
		}
	}
	b.StopTimer()
	tt.Release(left)
}

func TestWatchReopenOnOutsideDismissKeepsPanelEditable(t *testing.T) {
	initial := s.Hex("#2F6BFF")
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(initial)
	changes := 0

	tt := testkit.New(t, func() {
		ui.Watch(st.Open, func(open, prev bool) {
			if prev && !open {
				st.SetOpen(true)
			}
		})
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				OnChange: func(s.Color) { changes++ },
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	popup := tt.MustAccessByRole(ui.RolePopup, "Accent")
	tt.ClickOutside(popup.Bounds)
	tt.Frame()
	if !st.Open() {
		t.Fatal("host Watch reopen did not keep picker open")
	}

	sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
	tt.ClickAt(ui.Point{X: sv.Bounds.X + sv.Bounds.W*0.25, Y: sv.Bounds.Y + sv.Bounds.H*0.75})
	if col.Peek() == initial || changes == 0 {
		t.Fatalf("reopened panel via Watch(st.Open) refused edit: color=%v changes=%d", col.Peek(), changes)
	}
}

func TestSyncReopenPreservesEscapeDragCancelAndSwatchesToggle(t *testing.T) {
	t.Run("reopen-preserves-escape-drag-cancel", func(t *testing.T) {
		st := colorpicker.NewState(true, colorpicker.FormatHex)
		col := ui.NewSignal(s.Hex("#FF0000"))
		changes := 0
		reopenOnce := true

		tt := testkit.New(t, func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				OnChange: func(s.Color) { changes++ },
				OnOpenChange: func(open bool) {
					if !open && reopenOnce {
						reopenOnce = false
						st.SetOpen(true)
					}
				},
			})
		}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		st.SetOpen(false)
		tt.Frame()
		if !st.Open() {
			t.Fatal("OnOpenChange synchronous reopen did not keep picker open")
		}

		st.SetDraft("unfinished")
		tt.Frame()
		hue := pickerPart(t, tt, ui.RoleSlider, "Hue")
		startPt := ui.Point{X: hue.Bounds.X + 4, Y: hue.Bounds.Y + hue.Bounds.H/2}
		endPt := ui.Point{X: hue.Bounds.X + hue.Bounds.W*0.6, Y: hue.Bounds.Y + hue.Bounds.H/2}

		tt.Press(startPt, 0)
		tt.Key(0, ui.KeyEscape)
		if !st.Open() || st.Invalid() {
			t.Fatalf("expected step-1 Escape draft reset after reopen: open=%v invalid=%v", st.Open(), st.Invalid())
		}
		tt.MoveTo(endPt)
		tt.Release(endPt)
		if col.Peek() != s.Hex("#FF0000") || changes != 0 {
			t.Fatalf("Hue drag survived Escape after synchronous reopen: color=%v changes=%d", col.Peek(), changes)
		}
	})

	t.Run("swatches-empty-toggle-keeps-drag-cancel-clean", func(t *testing.T) {
		st := colorpicker.NewState(true, colorpicker.FormatHex)
		col := ui.NewSignal(s.Hex("#FF0000"))
		sw := ui.NewSignalFunc([]s.Color{s.Hex("#FF0000"), s.Hex("#00FF00")}, slices.Equal)
		changes := 0

		tt := testkit.New(t, func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:            prop.Str("Accent"),
				Swatches:         sw.Get,
				OnChange:         func(s.Color) { changes++ },
				OnSwatchesChange: sw.Set,
			})
		}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		for range 8 {
			sw.Set(nil)
			tt.Frame()
			sw.Set([]s.Color{s.Hex("#FF0000"), s.Hex("#00FF00")})
			tt.Frame()
		}
		// Start dragging swatch 0, press Escape with invalid draft so step-1 Escape
		// cancels the active swatch drag while keeping the popup open, then finish moving.
		st.SetDraft("bad-draft")
		tt.Frame()
		sw0 := pickerPart(t, tt, ui.RoleButton, "Select swatch #FF0000")
		sw1 := pickerPart(t, tt, ui.RoleButton, "Select swatch #00FF00")
		tt.Press(ui.Point{X: sw0.Bounds.X + sw0.Bounds.W/2, Y: sw0.Bounds.Y + sw0.Bounds.H/2}, 0)
		tt.Key(0, ui.KeyEscape)
		tt.MoveTo(ui.Point{X: sw1.Bounds.X + sw1.Bounds.W/2, Y: sw1.Bounds.Y + sw1.Bounds.H/2})
		tt.Release(ui.Point{X: sw1.Bounds.X + sw1.Bounds.W/2, Y: sw1.Bounds.Y + sw1.Bounds.H/2})
		if got := sw.Peek(); !slices.Equal(got, []s.Color{s.Hex("#FF0000"), s.Hex("#00FF00")}) {
			t.Fatalf("swatch drag survived Escape after empty toggles: order=%v", got)
		}
		if err := tt.Click("Select swatch #00FF00"); err != nil {
			t.Fatal(err)
		}
		if col.Peek() != s.Hex("#00FF00") || changes != 1 {
			t.Fatalf("swatch selection after empty toggles failed: color=%v changes=%d", col.Peek(), changes)
		}
	})
}

func TestEnterExitMotionContinuityAndRetireStopsEnterSpring(t *testing.T) {
	t.Run("retire-during-enter-stops-spring", func(t *testing.T) {
		for _, mode := range []string{"disable", "window-hidden"} {
			t.Run(mode, func(t *testing.T) {
				st := colorpicker.NewState(false, colorpicker.FormatHex)
				col := ui.NewSignal(s.Hex("#C53B3B"))
				disabled := ui.NewSignal(false)

				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label: prop.Str("Accent"),
						}).Disabled(disabled)
					})
				}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
				tt.SetLocale("en")
				tt.Frame()

				if err := tt.Click("Accent"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(20 * time.Millisecond)
				if !tt.Animating() {
					t.Fatal("expected enter spring to be animating at 20ms")
				}

				if mode == "disable" {
					disabled.Set(true)
					tt.Frame()
					_ = tt.Image()
					tt.Frame()
				} else {
					tt.SetWindowHidden(true)
					tt.Frame()
				}
				if st.Open() {
					t.Fatalf("%s during enter kept picker open", mode)
				}
				if tt.Animating() || tt.FrameRequested() {
					t.Fatalf("%s during enter left enter spring running: anim=%v req=%v", mode, tt.Animating(), tt.FrameRequested())
				}
			})
		}
	})

	t.Run("fast-close-during-enter-continues-without-opacity-jump", func(t *testing.T) {
		st := colorpicker.NewState(false, colorpicker.FormatHex)
		col := ui.NewSignal(s.Hex("#C53B3B"))
		canvas := s.Hex("#CCDDEE")

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(canvas)).Children(func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Label: prop.Str("Accent"),
				})
			})
		}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Accent"); err != nil {
			t.Fatal(err)
		}
		// Sample mid-enter (first animation step ~16ms, opacity well below 1).
		tt.Advance(16 * time.Millisecond)
		sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
		sx := int(sv.Bounds.X + sv.Bounds.W*0.75)
		sy := int(sv.Bounds.Y + sv.Bounds.H*0.25)
		enterPx := tt.Image().RGBAAt(sx, sy)
		enterRedness := int(enterPx.R) - int(enterPx.B)

		// Close immediately while entering: opacity must continue downward from
		// current value and never jump upward toward full opacity.
		st.SetOpen(false)
		tt.Advance(16 * time.Millisecond)
		exitPx := tt.Image().RGBAAt(sx, sy)
		exitRedness := int(exitPx.R) - int(exitPx.B)
		if exitRedness > enterRedness+4 {
			t.Fatalf("fast close during enter jumped opacity upward: enterPx=%v (R-B=%d) -> exitPx=%v (R-B=%d)",
				enterPx, enterRedness, exitPx, exitRedness)
		}
		tt.Advance(time.Second)
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("fast close did not settle cleanly: anim=%v req=%v", tt.Animating(), tt.FrameRequested())
		}
	})

	t.Run("reverse-reopen-during-exit-does-not-flash-to-zero", func(t *testing.T) {
		st := colorpicker.NewState(false, colorpicker.FormatHex)
		col := ui.NewSignal(s.Hex("#C53B3B"))
		canvas := s.Hex("#CCDDEE")

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(canvas)).Children(func() {
				colorpicker.ColorPicker(st, col, colorpicker.Options{
					Label: prop.Str("Accent"),
				})
			})
		}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Accent"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
		sx := int(sv.Bounds.X + sv.Bounds.W*0.75)
		sy := int(sv.Bounds.Y + sv.Bounds.H*0.25)

		st.SetOpen(false)
		tt.Advance(32 * time.Millisecond)
		midExitPx := tt.Image().RGBAAt(sx, sy)
		midExitRedness := int(midExitPx.R) - int(midExitPx.B)
		if midExitRedness <= 25 {
			t.Fatalf("expected visible spectrum mid-exit, got %v", midExitPx)
		}

		// Reverse reopen mid-exit: must animate upward from current opacity, not reset to 0.
		st.SetOpen(true)
		tt.Frame()
		reopenPx := tt.Image().RGBAAt(sx, sy)
		reopenRedness := int(reopenPx.R) - int(reopenPx.B)
		if reopenRedness < midExitRedness-10 {
			t.Fatalf("reopen during exit flashed toward zero opacity: midExit=%v (R-B=%d) -> reopen=%v (R-B=%d)",
				midExitPx, midExitRedness, reopenPx, reopenRedness)
		}
	})
}

func TestInitiallyOffscreenTriggerDoesNotPaintPopupOnFirstFrame(t *testing.T) {
	for _, tc := range []struct {
		name     string
		inScroll bool
		winH     float32
	}{
		{name: "scrollview-below-fold", inScroll: true, winH: 480},
		{name: "beyond-window-height", inScroll: false, winH: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := colorpicker.NewState(true, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#E02020"))
			canvas := s.Hex("#DDEEFF")

			tt := testkit.New(t, func() {
				content := func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
						ui.Box().Style(s.Width(10), s.Height(260))
						colorpicker.ColorPicker(st, col, colorpicker.Options{
							Label: prop.Str("Offscreen"),
						})
					})
				}
				ui.Box().Style(s.Size(s.Fill), s.Background(canvas)).Children(func() {
					if tc.inScroll {
						ui.ScrollView().Style(s.Width(s.Fill), s.Height(210)).Children(content)
					} else {
						content()
					}
				})
			}, testkit.WithSize(420, tc.winH), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			// Inspect the very first presented frame before any extra Frame().
			img := tt.Image()
			for y := 0; y < img.Bounds().Dy(); y += 4 {
				for x := 0; x < img.Bounds().Dx(); x += 4 {
					px := img.RGBAAt(x, y)
					if int(px.R)-int(px.B) > 20 {
						t.Fatalf("%s: offscreen picker painted popup pixel %v at (%d,%d) on first frame", tc.name, px, x, y)
					}
				}
			}
			if st.Open() {
				t.Fatalf("%s: offscreen picker remained open after first layout", tc.name)
			}
		})
	}
}

func TestPopupCloseReusesContentAndFreezesVisualsDuringExit(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#C53B3B"))
	canvas := s.Hex("#CCDDEE")
	underClicks := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(canvas), s.Gap(24)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
			ui.Button("Backfill blue").Style(s.Width(260), s.Height(140)).OnClick(func() {
				underClicks++
				col.Set(s.Hex("#1144EE"))
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()
	tt.Advance(time.Second)

	sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
	sx := int(sv.Bounds.X + sv.Bounds.W*0.75)
	sy := int(sv.Bounds.Y + sv.Bounds.H*0.25)

	// Close with exit animation, then immediately click the underlying button
	// which mutates bound color from red to blue.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.ClickAt(ui.Point{X: float32(sx), Y: float32(sy)})
	tt.Frame()
	if underClicks != 1 || col.Peek() != s.Hex("#1144EE") {
		t.Fatalf("underlying button click during exit failed: clicks=%d color=%v", underClicks, col.Peek())
	}

	// The fading-out spectrum must stay frozen on red rather than flashing blue mid-exit.
	px := tt.Image().RGBAAt(sx, sy)
	if int(px.R) <= int(px.B) {
		t.Fatalf("exiting popup mutated visually to blue after underlying host color change: px=%v", px)
	}
	tt.Advance(time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("exit did not settle cleanly: anim=%v req=%v", tt.Animating(), tt.FrameRequested())
	}
}

func BenchmarkColorPickerClose(b *testing.B) {
	for _, tc := range []struct {
		count  int
		bottom bool
	}{{7, false}, {1024, false}, {1024, true}} {
		count := tc.count
		name := fmt.Sprint(count)
		if tc.bottom {
			name += "-bottom"
		}
		b.Run(name, func(b *testing.B) {
			st := colorpicker.NewState(false, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#2F6BFF"))
			palette := make([]s.Color, count)
			for i := range palette {
				palette[i] = s.RGB(uint8(i), uint8(i>>8), 80)
			}
			tt := testkit.New(b, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label:       prop.Str("Accent"),
						Swatches:    func() []s.Color { return palette },
						MaxSwatches: count + 1,
					})
				})
			}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				st.SetOpen(true)
				tt.Advance(time.Second)
				if tc.bottom {
					popup, ok := tt.AccessByRole(ui.RolePopup, "Accent")
					if !ok {
						b.Fatal("missing popup")
					}
					tt.Scroll(popup.Bounds.Center(), 0, 100000)
					tt.Advance(time.Second)
					last, ok := tt.AccessByRole(ui.RoleButton, "Select swatch #FF0350")
					if !ok || last.Bounds.Y < popup.Bounds.Y || last.Bounds.Y >= popup.Bounds.Y+popup.Bounds.H {
						b.Fatalf("last swatch not visible after scroll: found=%v bounds=%v popup=%v", ok, last.Bounds, popup.Bounds)
					}
				}
				b.StartTimer()
				st.SetOpen(false)
				tt.Frame()
				b.StopTimer()
				tt.Advance(time.Second)
			}
		})
	}
}

func TestOpenPanelPaddingBlocksUnderlyingButtonAndExitPassesThrough(t *testing.T) {
	st := colorpicker.NewState(false, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#C53B3B"))
	underClicks := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label: prop.Str("Accent"),
			})
			ui.Button("Beneath").Style(s.Width(300), s.Height(260)).OnClick(func() {
				underClicks++
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	st.SetOpen(true)
	tt.Frame()
	tt.Advance(time.Second)

	popup := pickerPart(t, tt, ui.RolePopup, "Accent")
	sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
	hue := pickerPart(t, tt, ui.RoleSlider, "Hue")

	padPt := ui.Point{X: popup.Bounds.X + 4, Y: popup.Bounds.Y + 4}
	gapPt := ui.Point{X: sv.Bounds.X + sv.Bounds.W/2, Y: (sv.Bounds.Y + sv.Bounds.H + hue.Bounds.Y) / 2}

	tt.ClickAt(padPt)
	tt.ClickAt(gapPt)
	if underClicks != 0 || !st.Open() {
		t.Fatalf("open panel padding/gap leaked click to underlying button: underClicks=%d open=%v", underClicks, st.Open())
	}

	st.SetOpen(false)
	tt.Frame()
	tt.ClickAt(gapPt)
	if underClicks != 1 {
		t.Fatalf("exiting panel did not pass click through to underlying button: underClicks=%d", underClicks)
	}
	tt.Advance(time.Second)
}

func TestAnchoredTabOrderIncludesBeforeAndAfterSiblings(t *testing.T) {
	st := colorpicker.NewState(false, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#2563EB"))
	swatches := []s.Color{s.Hex("#2563EB"), s.Hex("#DC2626")}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Before").OnClick(func() {})
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:    prop.Str("Accent"),
				Swatches: func() []s.Color { return swatches },
			})
			ui.Button("After").OnClick(func() {})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Focus Before while closed, then open the picker so clicking Before does
	// not dismiss the popup before verifying anchored Tab traversal.
	if err := tt.Click("Before"); err != nil {
		t.Fatal(err)
	}
	st.SetOpen(true)
	tt.Frame()
	if !st.Open() || !tt.Focused("Before") {
		t.Fatalf("setup: open=%v beforeFocused=%v", st.Open(), tt.Focused("Before"))
	}

	// Forward Tab: Before -> Accent -> popup controls -> After.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Accent") {
		t.Fatal("Tab from Before did not focus Accent trigger")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Saturation and brightness") {
		t.Fatal("Tab from Accent did not enter open popup spectrum")
	}
	reachedAfter := false
	for range 16 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("After") {
			reachedAfter = true
			break
		}
		if tt.Focused("Before") || tt.Focused("Accent") {
			t.Fatalf("forward Tab out of open popup skipped After sibling (before=%v accent=%v)", tt.Focused("Before"), tt.Focused("Accent"))
		}
	}
	if !reachedAfter {
		t.Fatal("forward Tab did not reach After sibling after open popup")
	}

	// Reverse Shift+Tab: After -> last popup control -> ... -> Accent -> Before.
	tt.Key(ui.Shift, ui.KeyTab)
	if tt.Focused("Accent") || tt.Focused("Before") || tt.Focused("After") {
		t.Fatalf("Shift+Tab from After skipped open popup controls (accent=%v before=%v after=%v)",
			tt.Focused("Accent"), tt.Focused("Before"), tt.Focused("After"))
	}
	reachedAccent := false
	for range 16 {
		tt.Key(ui.Shift, ui.KeyTab)
		if tt.Focused("Accent") {
			reachedAccent = true
			break
		}
	}
	if !reachedAccent {
		t.Fatal("Shift+Tab through open popup did not return to Accent trigger")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Before") {
		t.Fatal("Shift+Tab from Accent did not reach Before sibling")
	}
}

func TestHostCloseDismissesOpenSwatchContextMenuImmediately(t *testing.T) {
	st := colorpicker.NewState(false, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#FF0000"))
	sw := ui.NewSignalFunc([]s.Color{s.Hex("#FF0000"), s.Hex("#00FF00")}, slices.Equal)
	underClicks := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:            prop.Str("Accent"),
				Swatches:         sw.Get,
				OnSwatchesChange: sw.Set,
			})
			ui.Button("Beneath").Style(s.Width(360), s.Height(420)).OnClick(func() {
				underClicks++
			})
		})
	}, testkit.WithSize(440, 560), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	st.SetOpen(true)
	tt.Frame()
	tt.Advance(time.Second)

	if err := tt.RightClick("Select swatch #FF0000"); err != nil {
		t.Fatal(err)
	}
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok {
		t.Fatal("swatch context menu did not open")
	}
	menuCenter := ui.Point{X: menu.Bounds.X + menu.Bounds.W/2, Y: menu.Bounds.Y + menu.Bounds.H/2}

	st.SetOpen(false)
	tt.Frame()

	if _, stillOpen := tt.AccessByRole(ui.RoleMenu, ""); stillOpen {
		t.Fatal("swatch context menu remained open on first exit frame after host SetOpen(false)")
	}
	tt.ClickAt(menuCenter)
	if underClicks != 1 {
		t.Fatalf("area under dismissed swatch menu was blocked during exit: underClicks=%d", underClicks)
	}
	tt.Advance(time.Second)
}

func TestUpwardExitPreservesGamutClampedHintWithoutJumping(t *testing.T) {
	for _, mode := range []string{"set-open-false", "outside-press", "outside-press-unfocused-manual"} {
		t.Run(mode, func(t *testing.T) {
			st := colorpicker.NewState(false, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#2563EB"))
			canvas := s.Hex("#DDEEFF")

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(canvas)).Children(func() {
					ui.Box().Style(s.Width(10), s.Height(460))
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
					})
				})
			}, testkit.WithSize(420, 560), testkit.WithMode(theme.AppearanceLight))
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Click("Accent"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)

			if err := tt.Click("Color value"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("oklch(0.7 0.4 30)")
			tt.Frame()
			if mode == "outside-press-unfocused-manual" {
				// Leave editor blurred while keeping manualDraft+clamped active so
				// closePicker exercises normalizeDraftResolved before closeState.
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				st.SetDraft("oklch(0.7 0.4 30)")
				tt.Frame()
			}
			if !st.Clamped() || !tt.HasText("Mapped into sRGB gamut.") {
				t.Fatalf("%s: expected gamut-clamped hint before close", mode)
			}

			popup := pickerPart(t, tt, ui.RolePopup, "Accent")
			sv := pickerPart(t, tt, ui.RoleSlider, "Saturation and brightness")
			sampleX := int(sv.Bounds.X + sv.Bounds.W*0.75)
			topSpectrumY := int(sv.Bounds.Y) + 4
			openPx := tt.Image().RGBAAt(sampleX, topSpectrumY)
			if int(openPx.R)-int(openPx.B) <= 30 {
				t.Fatalf("%s: open top spectrum sample %v is not warm/orange", mode, openPx)
			}

			if mode == "set-open-false" {
				st.SetOpen(false)
			} else {
				tt.ClickOutside(popup.Bounds)
			}
			tt.Frame()

			// On the first exit frame, the upward panel must keep its gamut-clamped
			// hint row and remain at its pre-close top Y without jumping downward.
			exitPx := tt.Image().RGBAAt(sampleX, topSpectrumY)
			if int(exitPx.R)-int(exitPx.B) <= 20 {
				t.Fatalf("%s: upward exiting panel lost clamped row and jumped downward: openPx=%v exitPx=%v at (%d,%d)",
					mode, openPx, exitPx, sampleX, topSpectrumY)
			}
			tt.Advance(time.Second)
		})
	}
}

func TestThemeRemountPreservesColorDraft(t *testing.T) {
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.LightDark(s.Hex("#123456"), s.Hex("#987654")))
	mode := ui.NewSignal(theme.AppearanceLight)
	h := testkit.New(t, func() {
		ui.DynamicOn(mode.Get, func(m theme.AppearanceMode) {
			ui.Themed(theme.Resolve(m, false).Native).Children(func() { colorpicker.ColorPicker(st, col, colorpicker.Options{}).Key("well") })
		})
	}, testkit.WithSize(440, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Color value")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("unfinished")
	mode.Set(theme.AppearanceDark)
	h.Frame()
	if st.Draft() != "unfinished" || !st.Invalid() {
		t.Fatalf("remounted draft=%q invalid=%t", st.Draft(), st.Invalid())
	}
}
