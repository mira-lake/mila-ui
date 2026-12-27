package dropzone_test

import (
	"bytes"
	"fmt"
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDropzoneMyGo1NilAndConstantClosures(t *testing.T) {
	var typedNilState *dropzone.State
	// Nil receiver and nil context safety outside any window.
	if typedNilState.Sync(nil, dropzone.Options{}) ||
		typedNilState.EnqueuePaths(nil, []string{"a.txt"}, dropzone.BatchOptions{}) ||
		typedNilState.EnqueuePNGBytes(nil, "a.png", []byte{1}, dropzone.BatchOptions{}) ||
		typedNilState.HasClipboardAttachment(nil, true) ||
		typedNilState.PasteClipboard(nil, true, dropzone.BatchOptions{}) != dropzone.PasteNone ||
		typedNilState.Version() != 0 {
		t.Fatal("nil State methods must return zero/false safely")
	}

	st := dropzone.NewState()
	defer st.Close()
	if st.HasClipboardAttachment(nil, true) || st.PasteClipboard(nil, true, dropzone.BatchOptions{}) != dropzone.PasteNone {
		t.Fatal("nil context must leave paste unconsumed")
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8), s.Width(s.Fill)).Children(func() {
			// Zero-value Options with nil state.
			dropzone.View(nil, dropzone.Options{})
			// Constant-returning closures on every prop/func field must never trigger StaticEffects.
			dropzone.View(typedNilState, dropzone.Options{
				Label:                    prop.Str("Static label"),
				Description:              prop.Str("Static description"),
				Note:                     prop.Str("Static note"),
				DropLabel:                prop.Str("Static drop"),
				Accept:                   prop.Str(".pdf"),
				SingleFile:               prop.False,
				MaxFiles:                 func() int { return 3 },
				MaxSize:                  func() int64 { return 1024 },
				ListPlacement:            dropzone.ListBelow,
				CompactAt:                2,
				PickerUnavailableMessage: prop.Str("Static unavailable"),
			})
		})
	}, testkit.WithSize(560, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Static label") || !tt.HasText("Static description") || !tt.HasText("Static note") {
		t.Fatal("constant-closure options did not render")
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("idle dropzones requested frames=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestDropzoneMyGo1ReactivePropsAndStateClose(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()

	disSig := ui.NewSignal(false)
	labelSig := ui.NewSignal("Alpha Drop")
	pickerMsgSig := ui.NewSignal("Picker A")
	picks := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:                    labelSig.Get,
				ListPlacement:            dropzone.ListInside,
				CompactAt:                1,
				PickerUnavailableMessage: pickerMsgSig.Get,
				OnPickFiles:              func(dropzone.PickerRequest) { picks++ },
			}).Disabled(disSig)
		})
	}, testkit.WithSize(560, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Alpha Drop"); err != nil {
		t.Fatal(err)
	}
	if picks != 1 {
		t.Fatalf("enabled dropzone did not fire OnPickFiles: picks=%d", picks)
	}

	// Dynamic Label updates reactively.
	labelSig.Set("Beta Drop")
	tt.Frame()
	if !tt.HasText("Beta Drop") {
		t.Fatal("Label update did not reflect")
	}

	// Adding an item reaches CompactAt=1 with ListInside.
	st.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Size: 10}})
	tt.Frame()
	if !tt.HasText("a.txt") {
		t.Fatal("item missing after add in ListInside/CompactAt=1")
	}

	// Flipping native .Disabled(true) disables interaction.
	disSig.Set(true)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Beta Drop"); !ok || !info.Disabled {
		t.Fatalf(".Disabled(true) did not disable button: ok=%v info=%+v", ok, info)
	}
	box, _ := tt.Find("Beta Drop")
	tt.ClickAt(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	if picks != 1 {
		t.Fatalf("disabled dropzone fired OnPickFiles: picks=%d", picks)
	}

	// Re-enable via .Disabled(false), then Close State: closed State MUST remain mandatory-disabled.
	disSig.Set(false)
	tt.Frame()
	st.Close()
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Beta Drop"); !ok || !info.Disabled {
		t.Fatalf("closed State did not enforce mandatory disable: ok=%v info=%+v", ok, info)
	}
	tt.ClickAt(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	if picks != 1 {
		t.Fatalf("closed State fired OnPickFiles: picks=%d", picks)
	}
}

func TestDropzoneMyGo1ThemesLiveSwitchAndScopedThemed(t *testing.T) {
	// 1. Live mode switching: Light -> Dark -> Pure-Black OLED + HighContrast.
	st := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "1", Name: "deck.pdf", Size: 4096, Status: dropzone.StatusUploaded},
		{ID: "2", Name: "bad.pdf", Size: 1024, Status: dropzone.StatusFailed, Error: "Timeout", Retryable: true},
	})
	defer st.Close()
	st.SetError("Sample error")

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:    prop.Str("Upload deck"),
				OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { return nil },
			})
		})
	}, testkit.WithSize(560, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, "Upload deck")
	if !ok {
		t.Fatal("missing dropzone trigger")
	}
	sampleX, sampleY := int(btn.Bounds.X+12), int(btn.Bounds.Y+12)

	lightPx := tt.Image().RGBAAt(sampleX, sampleY)
	tt.SetMode(theme.AppearanceDark)
	darkPx := tt.Image().RGBAAt(sampleX, sampleY)
	tt.SetMode(theme.AppearanceBlack)
	oledPx := tt.Image().RGBAAt(sampleX, sampleY)

	if lightPx == darkPx {
		t.Fatalf("Light and Dark surfaces were identical: %v", lightPx)
	}
	if darkPx == oledPx {
		t.Fatalf("Dark and OLED surfaces were identical: %v", darkPx)
	}

	// HighContrast appearance renders cleanly with zero idle frames.
	hc := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{Label: prop.Str("HC drop")})
		})
	}, testkit.WithSize(560, 420), testkit.WithMode(theme.AppearanceDark), testkit.WithHighContrast(true), testkit.WithReduceMotion(true))
	hc.SetLocale("en")
	hc.Frame()
	if hc.FrameRequested() {
		t.Fatal("high-contrast dropzone left pending frames")
	}
	_ = hc.Image()

	// 2. Dynamic ui.Themed(themeSig) subtree paint fallback.
	stScoped := dropzone.NewState()
	defer stScoped.Close()
	scopedTheme := ui.NewSignal(theme.Theme(false))
	ttScoped := testkit.New(t, func() {
		ui.Themed(scopedTheme).Children(func() {
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				dropzone.View(stScoped, dropzone.Options{Label: prop.Str("Scoped zone")})
			})
		})
	}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	ttScoped.SetLocale("en")
	ttScoped.Frame()

	sBtn, ok := ttScoped.AccessByRole(ui.RoleButton, "Scoped zone")
	if !ok {
		t.Fatal("missing scoped trigger")
	}
	beforeImg := ttScoped.Image().Pix
	beforeCopy := bytes.Clone(beforeImg)
	scopedTheme.Set(theme.Theme(true))
	ttScoped.Frame()
	ttScoped.Frame()
	afterImg := ttScoped.Image().Pix
	if bytes.Equal(beforeCopy, afterImg) {
		t.Fatal("dynamic ui.Themed(signal) switch did not update dropzone pixels")
	}
	_ = sBtn
}

func TestDropzoneMyGo1PurePaintBudgetAndMidFlightReduceMotion(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	reduceSig := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduceSig, func() {
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				dropzone.View(st, dropzone.Options{
					Label: prop.Str("Animated target"),
				})
			})
		})
	}, testkit.WithSize(560, 420))
	tt.SetLocale("en")
	tt.Frame()

	box := tt.MustFind("Animated target")
	pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}

	// 1. Drag hover triggers dragGlow + dashed-to-solid border + 3-sheet fan + arrow lift.
	// Steady animation frames MUST be 100% pure paint (Made == 0, Measured == 0, Arranged == 0).
	if !tt.DragFiles(pt) {
		t.Fatal("DragFiles was not accepted")
	}
	if !tt.FrameRequested() {
		t.Fatal("drag hover animation did not start")
	}
	tt.AssertBudget("drag-glow-and-sheet-fan-steady", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
		Arranged: testkit.AtMost(0),
	}, func() {
		tt.Frame()
		tt.Frame()
	})

	// Mid-flight ReduceMotionFunc toggle must immediately settle active drag animations.
	reduceSig.Set(true)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("mid-flight ReduceMotionFunc left pending work: frame=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	tt.DragFilesOut()
	tt.Frame()
	reduceSig.Set(false)
	tt.Frame()

	// 2. Refusal nudge steady frames must be pure paint and settle immediately on system SetReduceMotion(true).
	st.SetError("Unsupported type")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("refusal nudge did not start")
	}
	tt.AssertBudget("refusal-nudge-steady", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
		Arranged: testkit.AtMost(0),
	}, func() {
		tt.Frame()
		tt.Frame()
	})
	tt.SetReduceMotion(true)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("mid-flight system SetReduceMotion left pending work: frame=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// 3. Row entrance steady frames must be pure paint.
	tt.SetReduceMotion(false)
	tt.Frame()
	st.AddCandidates([]dropzone.Candidate{{Name: "fresh.pdf", Size: 512}})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("fresh row entrance did not start")
	}
	tt.AssertBudget("row-entrance-steady", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
		Arranged: testkit.AtMost(0),
	}, func() {
		tt.Frame()
		tt.Frame()
	})
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("row entrance did not settle: frame=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestDropzoneMyGo1OffscreenAndHiddenZeroIdleFrames(t *testing.T) {
	for _, tc := range []string{"initially-offscreen", "hidden-ancestor"} {
		t.Run(tc, func(t *testing.T) {
			st := dropzone.NewState()
			defer st.Close()
			var attempt dropzone.UploadAttempt

			tt := testkit.New(t, func() {
				if tc == "initially-offscreen" {
					ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).Children(func() {
						ui.Box().Style(s.Height(1000))
						dropzone.View(st, dropzone.Options{
							Label: prop.Str("Offscreen target"),
							OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
								attempt = a
								return nil
							},
						})
					})
				} else {
					ui.Column().Hidden(true).Style(s.Width(s.Fill)).Children(func() {
						dropzone.View(st, dropzone.Options{
							Label: prop.Str("Hidden target"),
							OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
								attempt = a
								return nil
							},
						})
					})
				}
			}, testkit.WithSize(480, 300))
			tt.SetLocale("en")
			tt.Frame()

			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s idle mount left frame=%v timers=%d", tc, tt.FrameRequested(), tt.Timers())
			}

			// Mutate state while offscreen/hidden: refusal error, fresh upload row, progress ticks, completion.
			st.SetError("Offscreen refusal")
			tt.Frame()
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s refusal error started motion: frame=%v timers=%d", tc, tt.FrameRequested(), tt.Timers())
			}
			st.AddCandidates([]dropzone.Candidate{{Name: "remote.bin", Size: 2048}})
			tt.Frame()
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s row entrance started motion: frame=%v timers=%d", tc, tt.FrameRequested(), tt.Timers())
			}
			if attempt.Active() {
				attempt.SetProgress(42)
				tt.Frame()
				attempt.Complete()
				tt.Frame()
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("%s progress/complete started motion: frame=%v timers=%d", tc, tt.FrameRequested(), tt.Timers())
			}
		})
	}
}

func TestDropzoneMyGo1CallerSlotsAndDisabledOwnership(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()

	callerDis := ui.NewSignal(false)
	var drawCalls, drawOverCalls, hoverEvents, observeEvents, picks int

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			el := dropzone.View(st, dropzone.Options{
				Label:       prop.Str("Caller owned root"),
				OnPickFiles: func(dropzone.PickerRequest) { picks++ },
			})
			el.Disabled(callerDis).
				Draw(func(_ *ui.Painter, _ ui.Rect) { drawCalls++ }).
				DrawOver(func(_ *ui.Painter, _ ui.Rect) { drawOverCalls++ }).
				OnHover(func(bool) { hoverEvents++ }).
				ObserveInput(func(ui.InputEvent) { observeEvents++ })
		})
	}, testkit.WithSize(520, 340), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if drawCalls == 0 || drawOverCalls == 0 {
		t.Fatalf("caller Draw/DrawOver on returned root were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
	}

	box := tt.MustFind("Caller owned root")
	center := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
	tt.MoveTo(center)
	tt.ClickAt(center)
	if hoverEvents == 0 || observeEvents == 0 || picks != 1 {
		t.Fatalf("caller root slots or click failed: hover=%d observe=%d picks=%d", hoverEvents, observeEvents, picks)
	}

	// Caller-owned Disabled(true) disables trigger and blocks drops/clicks.
	callerDis.Set(true)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Caller owned root"); !ok || !info.Disabled {
		t.Fatalf("caller-chained Disabled(true) was overwritten: ok=%v info=%+v", ok, info)
	}
	tt.ClickAt(center)
	if picks != 1 || tt.DropFiles(center, "a.txt") {
		t.Fatalf("caller-disabled dropzone stayed interactive: picks=%d", picks)
	}

	// Caller-owned Disabled(false) restores interactivity cleanly.
	callerDis.Set(false)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Caller owned root"); !ok || info.Disabled {
		t.Fatalf("caller-chained Disabled(false) did not re-enable: ok=%v info=%+v", ok, info)
	}
	tt.ClickAt(center)
	if picks != 2 {
		t.Fatalf("re-enabled dropzone did not fire click: picks=%d", picks)
	}
}

func TestDropzoneMyGo1SubtreeRTLAndMultiDropzonePasteIsolation(t *testing.T) {
	// 1. Subtree RTL inside an LTR window.
	stRTL := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "1", Name: "rtl-doc.pdf", Size: 14_800_000, Status: dropzone.StatusUploaded},
	})
	defer stRTL.Close()
	sizeCaption := dropzone.FormatFileSize(14_800_000)

	ttRTL := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Direction(ui.RightToLeft).Children(func() {
			dropzone.View(stRTL, dropzone.Options{Label: prop.Str("Subtree RTL")})
		})
	}, testkit.WithSize(280, 320), testkit.WithReduceMotion(true))
	ttRTL.SetLocale("en")
	ttRTL.SetDirection(ui.LeftToRight)
	ttRTL.Frame()

	sb, ok := ttRTL.Find(sizeCaption)
	if !ok {
		t.Fatalf("missing size caption %q in subtree RTL", sizeCaption)
	}
	// Outer padding(8) + border(1) + PaddingStart(14) = 23 DIP inset from right edge (280 - 23 = 257).
	rightEdge := sb.X + sb.W
	if rightEdge < 255 || rightEdge > 259 {
		t.Fatalf("subtree RTL did not mirror row padding: rightEdge=%.1f want ~257 (box=%+v)", rightEdge, sb)
	}

	// 2. Two sibling dropzones in the same window: Cmd+V routes only to the hovered/focused target.
	dir := t.TempDir()
	pathA := writeTempFile(t, dir, "alpha.txt", []byte("alpha"))
	pathB := writeTempFile(t, dir, "beta.txt", []byte("beta"))
	clipA, err := transfer.FileData(pathA)
	if err != nil {
		t.Fatal(err)
	}
	clipB, err := transfer.FileData(pathB)
	if err != nil {
		t.Fatal(err)
	}

	stA, stB := dropzone.NewState(), dropzone.NewState()
	defer stA.Close()
	defer stB.Close()

	ttMulti := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(12), s.Width(s.Fill)).Children(func() {
			dropzone.View(stA, dropzone.Options{
				Label:       prop.Str("Zone A"),
				OnPickFiles: func(dropzone.PickerRequest) {},
			})
			dropzone.View(stB, dropzone.Options{
				Label:       prop.Str("Zone B"),
				OnPickFiles: func(dropzone.PickerRequest) {},
			})
		})
	}, testkit.WithSize(520, 560), testkit.WithReduceMotion(true))
	ttMulti.SetLocale("en")
	ttMulti.Frame()

	boxA := ttMulti.MustFind("Zone A")
	boxB := ttMulti.MustFind("Zone B")
	ptA := ui.Point{X: boxA.X + boxA.W/2, Y: boxA.Y + boxA.H/2}
	ptB := ui.Point{X: boxB.X + boxB.W/2, Y: boxB.Y + boxB.H/2}

	// Hover A only -> Cmd+V pastes ONLY into A (never stolen by later sibling B).
	ttMulti.MoveTo(ptA)
	ttMulti.SetClipboardData(clipA)
	ttMulti.Key(ui.Cmd, ui.KeyV)
	stA.FlushAsync()
	stB.FlushAsync()
	ttMulti.Frame()
	if stA.Len() != 1 || stB.Len() != 0 {
		t.Fatalf("hovered A paste leaked to B: A=%d B=%d", stA.Len(), stB.Len())
	}

	// Focus A, hover B -> focused A takes Cmd+V first via inner.OnKey before hovered B's window shortcut.
	if err := ttMulti.Click("Zone A"); err != nil {
		t.Fatal(err)
	}
	ttMulti.MoveTo(ptB)
	ttMulti.SetClipboardData(clipB)
	ttMulti.Key(ui.Cmd, ui.KeyV)
	stA.FlushAsync()
	stB.FlushAsync()
	ttMulti.Frame()
	if stA.Len() != 2 || stB.Len() != 0 {
		t.Fatalf("focused A paste leaked to hovered B: A=%d B=%d", stA.Len(), stB.Len())
	}

	// Focus B -> Cmd+V pastes into B only.
	if err := ttMulti.Click("Zone B"); err != nil {
		t.Fatal(err)
	}
	ttMulti.SetClipboardData(clipB)
	ttMulti.Key(ui.Cmd, ui.KeyV)
	stA.FlushAsync()
	stB.FlushAsync()
	ttMulti.Frame()
	if stA.Len() != 2 || stB.Len() != 1 {
		t.Fatalf("focused B paste did not route exclusively to B: A=%d B=%d", stA.Len(), stB.Len())
	}
}

func TestDropzoneMyGo1ReactiveStateHeadlessView(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	pngBytes := encodeSamplePNG(t, 8, 8, color.RGBA{R: 80, G: 140, B: 220, A: 255})

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(8), s.Gap(4)).Children(func() {
			ui.Text(func() string {
				if st.Len() == 0 {
					return "empty"
				}
				return strings.Join([]string{"count", st.Summaries()[0].Name}, ":")
			})
			ui.Text(st.Error)
		})
	}, testkit.WithSize(320, 160))
	tt.Frame()
	if !tt.HasText("empty") {
		t.Fatal("initial headless state did not render")
	}

	st.AddPNGBytes("shot.png", pngBytes)
	tt.Frame()
	if !tt.HasText("count:shot.png") {
		t.Fatal("headless reactive binding did not update on AddPNGBytes")
	}

	st.SetError("Quota full")
	tt.Frame()
	if !tt.HasText("Quota full") {
		t.Fatal("headless reactive binding did not update on SetError")
	}

	st.Clear()
	tt.Frame()
	if !tt.HasText("empty") || tt.HasText("Quota full") {
		t.Fatal("headless reactive binding did not update on Clear")
	}
}

func TestDropzoneZeroFrameAncestorDisableDuringPressAndDrop(t *testing.T) {
	dir := t.TempDir()
	droppedPath := writeTempFile(t, dir, "dropped.txt", []byte("hello"))

	t.Run("remove-and-retry-zero-frame-ancestor-disable", func(t *testing.T) {
		st := dropzone.NewState()
		defer st.Close()
		parentDis := ui.NewSignal(false)
		uploads, cancels := 0, 0
		var activeAttempt dropzone.UploadAttempt

		tt := testkit.New(t, func() {
			ui.Column().Disabled(parentDis).Style(s.Padding(12), s.Width(s.Fill)).Children(func() {
				dropzone.View(st, dropzone.Options{
					Label: prop.Str("Upload zone"),
					OnUpload: func(it dropzone.Item, a dropzone.UploadAttempt) func() {
						uploads++
						if it.Name == "active.txt" {
							activeAttempt = a
						}
						return func() { cancels++ }
					},
				})
			})
		}, testkit.WithSize(560, 420), testkit.WithReduceMotion(true))
		tt.SetLocale("en")

		st.AddCandidates([]dropzone.Candidate{{Name: "active.txt", Size: 16}})
		tt.Frame()
		if uploads != 1 || !activeAttempt.Active() {
			t.Fatalf("expected active upload, uploads=%d active=%v", uploads, activeAttempt.Active())
		}

		// Press Remove -> disable parent with ZERO Frame() -> Release.
		remBtn, ok := tt.AccessByRole(ui.RoleButton, "Remove active.txt")
		if !ok {
			t.Fatal("missing Remove active.txt")
		}
		remPt := ui.Point{X: remBtn.Bounds.X + remBtn.Bounds.W/2, Y: remBtn.Bounds.Y + remBtn.Bounds.H/2}
		tt.Press(remPt, 0)
		parentDis.Set(true)
		tt.Release(remPt)
		if st.Len() != 1 || cancels != 0 {
			t.Fatalf("zero-frame ancestor disable allowed Remove: len=%d cancels=%d", st.Len(), cancels)
		}

		// Off-element release while disabled -> re-enable -> keyboard Enter must succeed.
		parentDis.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Press(remPt, 0)
		parentDis.Set(true)
		tt.Release(ui.Point{X: 2, Y: 2})
		parentDis.Set(false)
		tt.Frame()
		tt.Frame()
		if err := tt.Focus("Remove active.txt"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if st.Len() != 0 || cancels != 1 {
			t.Fatalf("keyboard Remove after off-element disabled release failed: len=%d cancels=%d", st.Len(), cancels)
		}

		// Now test Retry button with zero-frame ancestor disable.
		st.Replace([]dropzone.Item{{ID: "f1", Name: "retry.txt", Status: dropzone.StatusFailed, Retryable: true}})
		tt.Frame()
		beforeUploads := uploads
		retryBtn, ok := tt.AccessByRole(ui.RoleButton, "Retry retry.txt")
		if !ok {
			t.Fatal("missing Retry retry.txt")
		}
		retryPt := ui.Point{X: retryBtn.Bounds.X + retryBtn.Bounds.W/2, Y: retryBtn.Bounds.Y + retryBtn.Bounds.H/2}
		tt.Press(retryPt, 0)
		parentDis.Set(true)
		tt.Release(retryPt)
		if uploads != beforeUploads {
			t.Fatalf("zero-frame ancestor disable allowed Retry: uploads=%d want %d", uploads, beforeUploads)
		}
	})

	t.Run("root-disabled-zero-frame-drop-rejected", func(t *testing.T) {
		st := dropzone.NewState()
		defer st.Close()
		ownDis := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			dropzone.View(st, dropzone.Options{
				Label: prop.Str("Drop target"),
			}).Disabled(ownDis)
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		box := tt.MustFind("Drop target")
		pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}

		ownDis.Set(true)
		// ZERO intermediate Frame() before DropFiles: handler rejects synchronously via DisabledNow.
		_ = tt.DropFiles(pt, droppedPath)
		st.FlushAsync()
		if st.Len() != 0 {
			t.Fatalf("root-disabled dropzone enqueued dropped file before frame: len=%d", st.Len())
		}
		// After settling, drop target is unregistered and DropFiles returns false.
		tt.Frame()
		tt.Frame()
		if tt.DropFiles(pt, droppedPath) {
			t.Fatal("settled root-disabled dropzone still registered for DropFiles")
		}
		st.FlushAsync()
		if st.Len() != 0 {
			t.Fatalf("settled root-disabled dropzone enqueued dropped file: len=%d", st.Len())
		}
	})
}

func TestDropzoneProbeNeverMutatesDuringMeasureOrDraw(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	parentDis := ui.NewSignal(false)

	inMeasure := false
	inDraw := false
	midPhaseViolations := 0
	var beforeMeasures, afterMeasures int
	var beforeDraws, afterDraws int

	probeStyle := s.Of(s.Width(1), s.Disabled(s.Width(2)))
	tt := testkit.New(t, func() {
		ui.Column().Disabled(parentDis).Style(s.Padding(12), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(probeStyle).
				Measure(func(_, _ float32) (float32, float32) {
					beforeMeasures++
					inMeasure = true
					return 1, 1
				}).
				Draw(func(p *ui.Painter, _ ui.Rect) {
					_ = p.Disabled()
					beforeDraws++
					inDraw = true
				})
			dz := dropzone.View(st, dropzone.Options{
				Label: prop.Str("Probe target"),
			})
			ui.Box().Style(probeStyle).
				Measure(func(_, _ float32) (float32, float32) {
					afterMeasures++
					inMeasure = false
					return 1, 1
				}).
				Draw(func(p *ui.Painter, _ ui.Rect) {
					_ = p.Disabled()
					afterDraws++
					inDraw = false
				})
			ui.Watch(dz.FocusWithin, func(_, _ bool) {
				if inMeasure || inDraw {
					midPhaseViolations++
				}
			})
			ui.Watch(st.Version, func(_, _ uint64) {
				if inMeasure || inDraw {
					midPhaseViolations++
				}
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	box := tt.MustFind("Probe target")
	pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
	tt.MoveTo(pt)
	if err := tt.Click("Probe target"); err != nil {
		t.Fatal(err)
	}
	st.SetError("Check banner")
	tt.Frame()

	preMeasures, preDraws := beforeMeasures, beforeDraws
	parentDis.Set(true)
	tt.Frame()
	tt.Frame()

	if beforeMeasures == preMeasures || afterMeasures < beforeMeasures || beforeDraws == preDraws || afterDraws < beforeDraws {
		t.Fatalf("sandwich probes did not bracket disable frame: measures=%d/%d draws=%d/%d", beforeMeasures, afterMeasures, beforeDraws, afterDraws)
	}
	if midPhaseViolations != 0 {
		t.Fatalf("reactive focus/state subscriber ran inside Measure/Draw %d times", midPhaseViolations)
	}
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("settled disabled dropzone left pending work: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestDropzoneConcurrentBackgroundPreparationRace(t *testing.T) {
	dir := t.TempDir()
	pngBytes := encodeSamplePNG(t, 12, 12, color.RGBA{R: 40, G: 180, B: 120, A: 255})
	var paths []string
	for i := range 6 {
		paths = append(paths, writeTempFile(t, dir, fmt.Sprintf("f%d.txt", i), []byte("payload")))
	}

	st := dropzone.NewState()
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			dropzone.View(st, dropzone.Options{
				Label:    prop.Str("Async zone"),
				MaxFiles: func() int { return 20 },
			})
		})
	}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	// Interleave background preparation workers (EnqueuePaths / EnqueuePNGBytes)
	// with UI-thread reads, drains, unmount/remount, and final Close under -race.
	for i := range paths {
		st.EnqueuePaths(nil, []string{paths[i]}, dropzone.BatchOptions{})
		if i%2 == 0 {
			st.EnqueuePNGBytes(nil, fmt.Sprintf("shot-%d.png", i), pngBytes, dropzone.BatchOptions{})
		}
		_ = st.Version()
		_ = st.Len()
		_ = st.Items()
		_ = st.Summaries()
		_ = st.PendingAsync()
		st.DrainAsync()
		tt.Frame()
	}

	// Unmount and remount while batches may still be finishing.
	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	st.FlushAsync()
	tt.Frame()

	if st.Len() == 0 {
		t.Fatal("expected prepared batches to commit onto UI thread")
	}

	// Concurrent off-thread PreparePaths / PreparePNGBytes combined with Close.
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_ = dropzone.PreparePaths([]string{paths[idx]}, "en")
			_, _ = dropzone.PreparePNGBytes("bg.png", pngBytes, "en")
		}(i)
	}
	st.EnqueuePaths(nil, paths, dropzone.BatchOptions{})
	st.Close()
	tt.Frame()
	wg.Wait()
	if st.Len() != 0 || st.OwnedThumbnailCount() != 0 {
		t.Fatalf("closed state leaked items or thumbnails: len=%d thumbs=%d", st.Len(), st.OwnedThumbnailCount())
	}
}

func TestDropzoneWindowInactiveAndPerRowOffscreenZeroFrames(t *testing.T) {
	t.Run("window-inactive-stops-refusal-nudge", func(t *testing.T) {
		st := dropzone.NewState()
		defer st.Close()
		tt := testkit.New(t, func() {
			dropzone.View(st, dropzone.Options{Label: prop.Str("Active target")})
		}, testkit.WithSize(480, 320))
		tt.SetLocale("en")
		if err := tt.Click("Active target"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 470, Y: 310})
		tt.Advance(40 * time.Millisecond)
		if !tt.FrameRequested() {
			t.Fatal("refusal nudge did not start")
		}
		tt.SetWindowActive(false)
		tt.Frame()
		if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("inactive window left refusal motion running: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("per-row-offscreen-add-and-progress-zero-frames", func(t *testing.T) {
		initial := make([]dropzone.Item, 8)
		for i := range initial {
			initial[i] = dropzone.Item{ID: fmt.Sprintf("init-%d", i), Name: fmt.Sprintf("doc-%d.pdf", i), Size: 1024}
		}
		st := dropzone.NewStateWithItems(initial)
		defer st.Close()
		var bottomAttempt dropzone.UploadAttempt

		tt := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				dropzone.View(st, dropzone.Options{
					Label:    prop.Str("Long list zone"),
					MaxFiles: func() int { return 20 },
					OnUpload: func(it dropzone.Item, a dropzone.UploadAttempt) func() {
						if it.Name == "bottom.pdf" {
							bottomAttempt = a
						}
						return nil
					},
				})
			})
		}, testkit.WithSize(480, 220))
		tt.SetLocale("en")
		tt.Frame()
		if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("initial long list not idle: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}

		// Add a new uploading row far below the 220 DIP viewport while only header/top rows are visible.
		st.AddCandidates([]dropzone.Candidate{{Name: "bottom.pdf", Size: 2048}})
		tt.Frame()
		if !bottomAttempt.Active() {
			t.Fatal("bottom upload did not start")
		}
		if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("offscreen bottom row entrance requested motion: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}

		// Progress ticks on the offscreen bottom row must jump silently without starting spring frames.
		bottomAttempt.SetProgress(55)
		tt.Frame()
		if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
			t.Fatalf("offscreen bottom row progress requested motion: frame=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})
}

func TestDropzoneVersionBeforeAndAfterFirstRead(t *testing.T) {
	a := dropzone.NewState()
	a.SetError("Rejected")
	a.Close()
	verA := a.Version()

	b := dropzone.NewState()
	if b.Version() != 0 {
		t.Fatalf("initial Version() = %d, want 0", b.Version())
	}
	b.SetError("Rejected")
	b.Close()
	verB := b.Version()

	if verA != verB || verA != 2 {
		t.Fatalf("mutations before vs after first Version() diverged: before=%d after=%d want 2", verA, verB)
	}
}

func TestDropzonePasteShortcutFallbackAndIsolation(t *testing.T) {
	dir := t.TempDir()
	filePath := writeTempFile(t, dir, "clip.txt", []byte("file-body"))
	fileClip, err := transfer.FileData(filePath)
	if err != nil {
		t.Fatal(err)
	}
	pngBytes := encodeSamplePNG(t, 8, 8, color.RGBA{R: 120, G: 80, B: 200, A: 255})
	mixedClip := transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte("mixed text")),
		transfer.Bytes(transfer.PNG, pngBytes),
	))

	st := dropzone.NewState()
	defer st.Close()
	textVal := ui.NewSignal("")
	hostPastes := 0

	tt := testkit.New(t, func() {
		// Register host Cmd+V shortcut BEFORE Dropzone so Dropzone is later in e.shortcuts.
		ui.Shortcut(ui.Cmd, ui.KeyV, func() { hostPastes++ })
		ui.Column().Style(s.Padding(12), s.Gap(12), s.Width(s.Fill)).Children(func() {
			ui.TextInput(textVal).Label("Notes").Style(s.Width(240))
			dropzone.View(st, dropzone.Options{
				Label: prop.Str("Paste target"),
			})
		})
	}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	box := tt.MustFind("Paste target")
	pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
	tt.MoveTo(pt)

	// 1. Plain-text clipboard (no file attachment) while hovering dropzone:
	// host window Cmd+V shortcut must receive paste once!
	tt.SetClipboard("hello host")
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	if hostPastes != 1 || st.Len() != 0 {
		t.Fatalf("plain-text clipboard swallowed host Cmd+V: hostPastes=%d dropzoneLen=%d", hostPastes, st.Len())
	}

	// 2. File attachment while hovering dropzone:
	// dropzone receives it once and host shortcut does NOT fire.
	tt.SetClipboardData(fileClip)
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	if hostPastes != 1 || st.Len() != 1 {
		t.Fatalf("file attachment paste routing failed: hostPastes=%d dropzoneLen=%d", hostPastes, st.Len())
	}

	// 3. Mixed text + PNG payload while TextInput is focused & pointer hovers dropzone:
	// TextInput pastes text cleanly and neither dropzone nor host shortcut fires.
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(pt)
	tt.SetClipboardData(mixedClip)
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	if textVal.Peek() != "mixed text" || st.Len() != 1 || hostPastes != 1 {
		t.Fatalf("mixed payload in focused TextInput failed: text=%q dropzoneLen=%d hostPastes=%d", textVal.Peek(), st.Len(), hostPastes)
	}
}

func TestDropzoneHoverPointerMoveZeroBorderRepaints(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label: prop.Str("Hover target"),
			})
		})
	}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	box := tt.MustFind("Hover target")
	p1 := ui.Point{X: box.X + box.W*0.3, Y: box.Y + box.H*0.4}
	p2 := ui.Point{X: box.X + box.W*0.5, Y: box.Y + box.H*0.5}
	p3 := ui.Point{X: box.X + box.W*0.7, Y: box.Y + box.H*0.6}

	// Enter hover and let hover transitions settle.
	tt.MoveTo(p1)
	tt.Advance(400 * time.Millisecond)

	// Ordinary non-drag pointer moves inside the same hit surface must NOT trigger border repaints.
	before := tt.Stats()
	tt.MoveTo(p2)
	tt.MoveTo(p3)
	after := tt.Stats()
	if after.Frames != before.Frames {
		t.Fatalf("idle hover pointer moves triggered %d unnecessary frame repaints", after.Frames-before.Frames)
	}

	// Active file drag moves MUST update the drag glow and paint.
	if !tt.DragFiles(p1) {
		t.Fatal("DragFiles was not accepted")
	}
	tt.Advance(50 * time.Millisecond)
	dragBefore := tt.Stats()
	if !tt.DragFiles(p3) {
		t.Fatal("DragFiles move was not accepted")
	}
	dragAfter := tt.Stats()
	if dragAfter.Frames == dragBefore.Frames {
		t.Fatal("active file drag move did not repaint drag glow")
	}
	tt.DragFilesOut()
	tt.Advance(500 * time.Millisecond)
}

func TestDropzoneDisabledContract(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	label := ui.NewSignal("Upload files")
	var picks int

	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return dropzone.View(st, dropzone.Options{
				Label:       label.Get,
				OnPickFiles: func(dropzone.PickerRequest) { picks++ },
			})
		},
		ChurnInternal: func(*testkit.Harness) {
			st.SetError("temp")
			st.ClearError()
		},
		Trigger: func(h *testkit.Harness) {
			if info, ok := h.AccessByRole(ui.RoleButton, "Upload files"); ok {
				h.ClickAt(info.Bounds.Center())
			}
		},
		Fires: func() int { return picks },
	})
}
