package status_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatusDynamicThemedAndSymbolicColors(t *testing.T) {
	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	darkTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	blackTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	scopedTheme := ui.NewSignal(lightTheme)

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				status.StatusIndicator(func() status.State { return status.StatusRunning }, status.StatusIndicatorOptions{
					Label: prop.Str("Building"),
				})
				status.TaskMarker(func() status.State { return status.StatusDone }, status.TaskMarkerOptions{
					Text: prop.Str("1"),
				})
				symHost := ui.Box().Style(s.Size(20, 20))
				status.Symbol(symHost, func() status.State { return status.StatusDone }, status.SymbolOptions{
					Color: func() s.Color { return s.Palette.Accent },
				})
				status.SessionStatusDot(func() status.SessionTone { return status.SessionRunning }, status.SessionStatusOptions{
					Unread: prop.True,
				})
				status.Bar([]status.BarSegment{
					{ID: "s1", Status: "ok", Label: "API"},
					{ID: "s2", Status: "err", Label: "DB"},
				}, status.BarOptions{
					Label: prop.Str("Services"),
					Statuses: func() []status.BarStatus {
						return []status.BarStatus{
							{ID: "ok", Label: "Healthy", Color: s.Palette.Accent},
							{ID: "err", Label: "Down", Color: s.Palette.Danger},
						}
					},
					ShowLegend: true,
				})
				status.CompositionBar(100.0, []status.CompositionPart{
					{Amount: 40, Color: s.Palette.Accent, Text: "Used 40%"},
					{Amount: 20, Color: s.Palette.Danger, Text: "Error 20%"},
				}, status.CompositionOptions{Fallback: prop.Str("Invalid")})
			})
		})
	}, testkit.WithSize(460, 360))
	tt := h.Tester

	imgLight := tt.Image()
	scopedTheme.Set(darkTheme)
	tt.Frame()
	imgDark := tt.Image()
	if imgLight.Pix == nil || imgDark.Pix == nil {
		t.Fatal("missing rendered frames")
	}
	diffLightDark := 0
	for i := 0; i < len(imgLight.Pix) && i < len(imgDark.Pix); i += 4 {
		if imgLight.Pix[i] != imgDark.Pix[i] || imgLight.Pix[i+1] != imgDark.Pix[i+1] || imgLight.Pix[i+2] != imgDark.Pix[i+2] {
			diffLightDark++
		}
	}
	if diffLightDark == 0 {
		t.Fatal("dynamic ui.Themed switch from light to dark produced zero pixel changes")
	}

	scopedTheme.Set(blackTheme)
	tt.Frame()
	if !tt.HasText("Used 40%") {
		t.Fatal("composition legend missing after pure-black theme switch")
	}
}

func TestStatusStaticNilTypedNilAndConstantClosures(t *testing.T) {
	var (
		nilSaveFn   func() status.SaveState
		nilStrSig   *ui.Signal[string]
		nilBoolSig  *ui.Signal[bool]
		nilFloatSig *ui.Signal[float64]
		nilPartsSig *ui.Signal[[]status.CompositionPart]
		nilStateFn  func() status.State
		nilPartsFn  func() []status.CompositionPart
		nilIntFn    func() int
	)
	insp := &status.BarInspection{}
	staticParts := []status.CompositionPart{{Amount: 50, Color: s.Palette.Accent, Text: "Half"}}
	staticSegs := []status.BarSegment{{ID: "a", Status: status.BarOperational, Label: "Core"}}
	staticCounts := map[status.BarStatusID]int{status.BarOperational: 1}
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(4)).Children(func() {
				// Typed-nil and nil generic sources must never panic or report StaticEffects.
				status.SaveFeedback(nilSaveFn, nilStrSig)
				status.SessionProgramTag(nilStrSig, nilBoolSig)
				status.CompositionBar(nilFloatSig, nilPartsSig, status.CompositionOptions{})
				status.CompositionTrack(100.0, nilPartsFn, status.CompositionOptions{Fallback: prop.Str("Fallback")})
				status.Kbd(nilStrSig)
				status.SessionWorkerBadge(nilIntFn, status.SessionWorkerBadgeOptions{})
				status.SessionRunningBadge(nilIntFn, status.SessionRunningBadgeOptions{})
				status.SessionShellBadge(nilIntFn, status.SessionShellBadgeOptions{})
				status.SessionRuntimeTag(nil, status.SessionRuntimeOptions{})

				markerHost := ui.Box().Style(s.Size(20, 20))
				status.Symbol(markerHost, nilStateFn, status.SymbolOptions{Size: 16})
				markerHost2 := ui.Box().Style(s.Size(20, 20))
				status.Symbol(markerHost2, nilStateFn, status.SymbolOptions{
					Text:  prop.Str("ok"),
					Color: func() s.Color { return s.Palette.Accent },
					Size:  16,
				})

				// Constant-closure options must never report StaticEffects.
				status.StatusIndicator(func() status.State { return status.StatusRunning }, status.StatusIndicatorOptions{
					Label: prop.Str("Constant indicator"),
				})
				status.TaskMarker(func() status.State { return status.StatusDone }, status.TaskMarkerOptions{
					Text: prop.Str("2"),
				})
				status.SessionStatusDot(func() status.SessionTone { return status.SessionRunning }, status.SessionStatusOptions{
					Unread: prop.True,
				})
				status.SessionRuntimeTag(func() status.SessionRuntimeKind { return status.RuntimeAgent }, status.SessionRuntimeOptions{
					Profile: prop.Str("local"),
				})
				status.SessionWorktreeBadge(func() string { return "feat" }, status.SessionWorktreeOptions{
					Label: prop.Str("Worktree"),
				})
				status.SessionRunningBadge(func() int { return 1 }, status.SessionRunningBadgeOptions{})
				status.SessionShellBadge(func() int { return 3 }, status.SessionShellBadgeOptions{})
				status.SessionWorkerBadge(func() int { return 4 }, status.SessionWorkerBadgeOptions{
					Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
				})
				status.CompositionBar(
					func() float64 { return 100 },
					func() []status.CompositionPart { return staticParts },
					status.CompositionOptions{Fallback: prop.Str("None")},
				)
				status.StableValue(func() string { return "42" }, status.ValueOptions{
					Label:   prop.Str("Metric"),
					Known:   prop.True,
					Detail:  prop.Str("Exact"),
					Quality: prop.Str("Observed"),
				})
				status.LocalFeedback(func() string { return "Failed" }, status.LocalFeedbackOptions{
					Detail:      prop.Str("Timeout"),
					ActionLabel: prop.Str("Retry"),
					OnAction:    func() {},
				})
				status.Bar(func() []status.BarSegment { return staticSegs }, status.BarOptions{
					Label:      prop.Str("Const bar"),
					Inspection: insp,
				})
				status.BarLegend([]status.BarStatus(nil), status.BarLegendOptions{
					Counts:     func() map[status.BarStatusID]int { return staticCounts },
					ShowCounts: true,
					Inspection: insp,
				})
			})
		})
	}, testkit.WithSize(460, 640))
	tt := h.Tester

	tt.Frame()
	if !tt.HasText("Half") || !tt.HasText("42") {
		t.Fatalf("expected constant-closure content rendered, got texts %v", tt.Texts())
	}
}

func TestStatusInPlaceSliceMutation(t *testing.T) {
	partsBacking := []status.CompositionPart{
		{Amount: 30, Color: s.Palette.Accent, Text: "Initial 30%"},
	}
	partsSig := ui.NewSignalFunc(partsBacking, nil)

	segsBacking := []status.BarSegment{
		{ID: "seg-1", Status: status.BarOperational, Label: "Alpha v1"},
	}
	segsSig := ui.NewSignalFunc(segsBacking, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			status.StableValue("DynamicVal", status.ValueOptions{
				Label: prop.Str("DynamicLabel"),
				Known: prop.True,
			})
			status.CompositionBar(100.0, partsSig, status.CompositionOptions{Fallback: prop.Str("Invalid")})
			status.Bar(segsSig, status.BarOptions{
				Label:      prop.Str("DynamicBar"),
				ShowLegend: true,
				ShowCounts: true,
			})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	if !tt.HasText("DynamicLabel") || !tt.HasText("DynamicVal") {
		t.Fatalf("ValueOptions content missing: texts=%v", tt.Texts())
	}
	if !tt.HasText("Initial 30%") {
		t.Fatalf("initial composition part missing: %v", tt.Texts())
	}

	// Mutate backing slices in-place and notify without changing slice header.
	partsBacking[0].Amount = 75
	partsBacking[0].Text = "Mutated 75%"
	partsSig.Set(partsBacking)

	segsBacking[0].Status = status.BarOutage
	segsBacking[0].Label = "Alpha v2"
	segsSig.Set(segsBacking)
	tt.Frame()

	if !tt.HasText("Mutated 75%") || tt.HasText("Initial 30%") {
		t.Fatalf("in-place composition slice mutation did not propagate: %v", tt.Texts())
	}
}

func TestStatusSubtreeRTLPurePaintAndZeroIdleFrames(t *testing.T) {
	reduceSig := ui.NewSignal(false)
	disSig := ui.NewSignal(false)
	stateSig := ui.NewSignal(status.StatusRunning)

	h := testkit.New(t, func() {
		ui.Column().
			Direction(ui.RightToLeft).
			Disabled(disSig).
			Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).
			Children(func() {
				theme.WithReducedMotion(reduceSig, func() {
					status.StatusIndicator(stateSig.Get, status.StatusIndicatorOptions{
						Label: prop.Str("Syncing"),
					})
					status.TaskMarker(stateSig.Get, status.TaskMarkerOptions{})
					status.SessionStatusDot(func() status.SessionTone { return status.SessionRunning }, status.SessionStatusOptions{
						Unread: prop.True,
					})
					status.Bar([]status.BarSegment{{ID: "1", Status: status.BarOperational}, {ID: "2", Status: status.BarDegraded}}, status.BarOptions{
						Label: prop.Str("History"),
					})
				})
			})
	}, testkit.WithSize(420, 260))
	tt := h.Tester

	// Running indicator & session dot advance via pure-paint frames (no element allocations or relayouts).
	tt.Frame()
	before := tt.Stats()
	tt.Advance(48 * time.Millisecond)
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("pure-paint running animation mutated elements/layout: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}

	// ReduceMotion skips completion reveal and stops SessionStatusDot & Bar transitions.
	reduceSig.Set(true)
	stateSig.Set(status.StatusDone)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("ReduceMotion left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// Disabled ancestor freezes even active running spinners to zero frames and zero timers.
	reduceSig.Set(false)
	stateSig.Set(status.StatusRunning)
	disSig.Set(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("Disabled ancestor left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// WindowHidden freezes active running spinners and dots to zero frames and zero timers.
	disSig.Set(false)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("WindowHidden left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// Window inactive freezes active running spinners and settles to zero frames and zero timers.
	tt.SetWindowHidden(false)
	tt.SetWindowActive(false)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("inactive window left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestLocalFeedbackZeroFrameAncestorDisableAndRemountSwap(t *testing.T) {
	ancDis := ui.NewSignal(false)
	calls := []string{}
	stage := ui.NewSignal(1)

	h := testkit.New(t, func() {
		ui.Column().Disabled(ancDis).Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.DynamicOn(stage.Get, func(n int) {
				tag := "first"
				switch n {
				case 2:
					tag = "second"
				case 3:
					tag = "third"
				}
				status.LocalFeedback("Disconnected", status.LocalFeedbackOptions{
					ActionLabel: prop.Str("Reconnect"),
					OnAction:    func() { calls = append(calls, tag) },
				})
			})
		})
	}, testkit.WithSize(360, 180))
	tt := h.Tester

	r, ok := tt.Find("Reconnect")
	if !ok {
		t.Fatal("recovery button missing")
	}
	center := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	// Press down -> disable ancestor with ZERO Frame() in between -> release.
	tt.MoveTo(center)
	tt.Press(center, 0)
	ancDis.Set(true)
	tt.Release(center)
	if len(calls) != 0 {
		t.Fatalf("zero-frame ancestor disable still fired recovery action: %v", calls)
	}

	// Re-enable, abort release off-element, then verify keyboard Space still works.
	ancDis.Set(false)
	tt.Frame()
	tt.MoveTo(center)
	tt.Press(center, 0)
	tt.Release(ui.Point{X: 350, Y: 170})
	if len(calls) != 0 {
		t.Fatalf("off-element release fired recovery action: %v", calls)
	}

	// Remount with new callback and verify keyboard activation calls new closure once.
	stage.Set(2)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if len(calls) != 1 || calls[0] != "second" {
		t.Fatalf("keyboard activation after swap/abort = %v, want [second]", calls)
	}

	// Remount again and click: invokes newest closure exactly once.
	stage.Set(3)
	tt.Frame()
	if err := tt.Click("Reconnect"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[1] != "third" {
		t.Fatalf("click after closure swap = %v, want [second third]", calls)
	}
}

func TestBarLegendDynamicOnInspectionSwapCancelsInFlightPress(t *testing.T) {
	inspA := &status.BarInspection{}
	inspB := &status.BarInspection{}
	inspSig := ui.NewSignal(inspA)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.DynamicOn(inspSig.Get, func(insp *status.BarInspection) {
				status.BarLegend([]status.BarStatus(nil), status.BarLegendOptions{
					Inspection: insp,
				})
			})
		})
	}, testkit.WithSize(460, 140))
	tt := h.Tester

	lbl := status.DefaultBarStatuses()[0].Label
	r, ok := tt.Find(lbl)
	if !ok {
		t.Fatalf("legend pill %q not found", lbl)
	}
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	// Pointer press under A -> remount to B via DynamicOn -> release: must not pin B or A.
	tt.MoveTo(pt)
	tt.Press(pt, 0)
	inspSig.Set(inspB)
	tt.Frame()
	tt.Release(pt)
	if inspA.Pinned() != "" || inspB.Pinned() != "" {
		t.Fatalf("A->B remount leaked press: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}

	// Fresh independent click under B pins B cleanly.
	if err := tt.Click(lbl); err != nil {
		t.Fatal(err)
	}
	if inspA.Pinned() != "" || inspB.Pinned() != status.BarOperational {
		t.Fatalf("fresh click after remount failed: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}
}

func TestStatusDisabledContracts(t *testing.T) {
	t.Run("LocalFeedback", func(t *testing.T) {
		calls := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return status.LocalFeedback("Sync paused", status.LocalFeedbackOptions{
					ActionLabel: prop.Str("Retry"),
					OnAction:    func() { calls++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if r, ok := h.Find("Retry"); ok {
					h.ClickRect(r)
				}
			},
			Fires: func() int { return calls },
		})
	})

	t.Run("BarLegend", func(t *testing.T) {
		insp := &status.BarInspection{}
		lbl := status.DefaultBarStatuses()[0].Label
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return status.BarLegend([]status.BarStatus(nil), status.BarLegendOptions{
					Inspection: insp,
				})
			},
			Trigger: func(h *testkit.Harness) {
				prev := insp.Pinned()
				if r, ok := h.Find(lbl); ok {
					h.ClickRect(r)
				}
				if insp.Pinned() != prev {
					fires++
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("Bar", func(t *testing.T) {
		segs := []status.BarSegment{
			{ID: "p1", Status: status.BarOperational, Label: "Period One"},
			{ID: "p2", Status: status.BarDegraded, Label: "Period Two"},
		}
		opened := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return status.Bar(segs, status.BarOptions{Label: prop.Str("ContractBar")})
			},
			Trigger: func(h *testkit.Harness) {
				for _, n := range h.AccessAll() {
					if n.Role == ui.RoleGroup && len(n.Name) >= len("ContractBar") && n.Name[:len("ContractBar")] == "ContractBar" {
						h.MoveTo(ui.Point{X: n.Bounds.X + n.Bounds.W*0.75, Y: n.Bounds.Y + n.Bounds.H/2})
						h.Frame()
						if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
							opened++
						}
						h.MoveTo(ui.Point{X: 2, Y: 2})
						h.Advance(250 * time.Millisecond)
						h.Frame()
						return
					}
				}
			},
			Fires: func() int { return opened },
		})
	})
}

func TestSymbolLeafNodesAndInvalidElementSafe(t *testing.T) {
	clicks := 0
	var deadEl ui.Element
	showDead := ui.NewSignal(true)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				row := ui.Row().Style(s.Padding(4), s.Gap(6)).OnClick(func() { clicks++ }).Label("HostRow")
				row.Children(func() {
					box := ui.Box().Style(s.Size(18, 18))
					status.Symbol(box, func() status.State { return status.StatusDone }, status.SymbolOptions{
						Color: func() s.Color { return s.Palette.Accent },
						Size:  16,
					})

					txt := ui.Text("PlainText")
					status.Symbol(txt, func() status.State { return status.StatusRunning }, status.SymbolOptions{})
				})
				lnk := ui.Link("StandaloneLink", "https://example.invalid")
				status.Symbol(lnk, func() status.State { return status.StatusFailed }, status.SymbolOptions{
					Color: func() s.Color { return s.Palette.Danger },
					Size:  16,
				})
				ui.Show(showDead, func() {
					deadEl = ui.Box().Style(s.Size(16, 16))
				})
				// Zero element must no-op without panic.
				status.Symbol(ui.Element{}, func() status.State { return status.StatusDone }, status.SymbolOptions{})
			})
		})
	}, testkit.WithSize(400, 180))
	tt := h.Tester

	if err := tt.Click("HostRow"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("parent clicks = %d, want 1", clicks)
	}

	// Dispose deadEl then invoke Symbol on stale element: must no-op cleanly.
	showDead.Set(false)
	tt.Frame()
	status.Symbol(deadEl, func() status.State { return status.StatusDone }, status.SymbolOptions{})
}

func TestStatusQueriesOutsideWindowAndLocalizedInsideWindow(t *testing.T) {
	// Truly outside any window: all four entry points + State.Color must never panic.
	var zeroField status.PreferenceField[string]
	if got := zeroField.ReceiptDetail(); got != "" {
		t.Fatalf("zero field outside window ReceiptDetail = %q, want empty", got)
	}
	var earlierField status.PreferenceField[string]
	earlierField.Ref = status.PreferenceRef{Target: "t", Window: "w", Scope: "s", Source: "src"}
	earlierField.ID = "theme"
	earlierField.Edit("dark")
	ch := earlierField.Begin("save")
	earlierField.Edit("light")
	earlierField.Receive(ch.PreferenceRequest, status.Confirmed, "saved dark", "dark")
	if got := earlierField.ReceiptDetail(); got == "" {
		t.Fatal("earlierReceipt outside window returned empty detail")
	}
	outStateText := status.StatusRunning.Text()
	if outStateText == "" {
		t.Fatal("State.Text() outside window returned empty")
	}
	if col := status.StatusRunning.Color(); col.A == 0 {
		t.Fatalf("State.Color() outside window returned transparent color: %+v", col)
	}
	outSessionText := status.SessionStatusText(status.SessionRunning)
	if outSessionText == "" {
		t.Fatal("SessionStatusText outside window returned empty")
	}
	outBarDefs := status.DefaultBarStatuses()
	if len(outBarDefs) != 5 || outBarDefs[0].Label == "" {
		t.Fatalf("DefaultBarStatuses outside window = %+v", outBarDefs)
	}

	// Inside a non-default English locale window: all four localize to English.
	var winStateText, winSessionText, winBarLabel, winReceipt string
	h := testkit.New(t, func() {
		ui.Button("ReadLocale").OnClick(func() {
			winStateText = status.StatusRunning.Text()
			winSessionText = status.SessionStatusText(status.SessionRunning)
			winBarLabel = status.DefaultBarStatuses()[0].Label
			winReceipt = earlierField.ReceiptDetail()
		})
	}, testkit.WithSize(200, 120))
	h.Tester.SetLocale("en")
	if err := h.Tester.Click("ReadLocale"); err != nil {
		t.Fatal(err)
	}

	if winStateText != "In progress" || winStateText == outStateText {
		t.Fatalf("en State.Text() = %q (outside=%q), want %q", winStateText, outStateText, "In progress")
	}
	if winSessionText == "" || winSessionText == outSessionText || winBarLabel != "Operational" || winBarLabel == outBarDefs[0].Label || winReceipt == "" {
		t.Fatalf("en localized queries unexpected: session=%q bar=%q receipt=%q", winSessionText, winBarLabel, winReceipt)
	}
}

func TestRunningTaskMarkerReduceMotionZeroTimers(t *testing.T) {
	localReduce := ui.NewSignal(false)
	policySig := ui.NewSignal(motion.Policy{})

	h := testkit.New(t, func() {
		motion.Adopt(policySig)
		ui.Row().Style(s.Padding(12)).Children(func() {
			theme.WithReducedMotion(localReduce, func() {
				status.TaskMarker(func() status.State { return status.StatusRunning }, status.TaskMarkerOptions{})
			})
		})
	}, testkit.WithSize(160, 80))
	tt := h.Tester

	// Scoped ReduceMotion toggled on while keeping State == StatusRunning.
	localReduce.Set(true)
	tt.Frame()
	for range 3 {
		tt.Advance(200 * time.Millisecond)
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("Running TaskMarker with scoped ReduceMotion left idle work: timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
		}
	}

	// Resume motion, then enable system/window policy ReduceMotion while staying Running.
	localReduce.Set(false)
	tt.Frame()
	policySig.Set(motion.Policy{ReduceMotion: true})
	tt.Frame()
	for range 3 {
		tt.Advance(200 * time.Millisecond)
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("Running TaskMarker with policy ReduceMotion left idle work: timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
		}
	}
}

func TestBarCustomAccentTextThemeUpdateRefreshesBarAndLegendPixels(t *testing.T) {
	base := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	t1 := base
	t1.AccentText = s.RGB(20, 180, 90)
	t2 := base
	t2.AccentText = s.RGB(210, 40, 180)
	scoped := ui.NewSignal(&t1)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
					status.Bar([]status.BarSegment{
						{ID: "s1", Status: "custom", Label: "Slot 1"},
					}, status.BarOptions{
						Label: prop.Str("CustomPaletteBar"),
						Statuses: func() []status.BarStatus {
							return []status.BarStatus{
								{ID: "custom", Label: "CustomTone", Color: s.Palette.AccentText},
							}
						},
						ShowLegend: true,
					})
				})
			})
		})
	}, testkit.WithSize(360, 140))
	tt := h.Tester

	plot, ok := tt.AccessByRole(ui.RoleGroup, "CustomPaletteBar")
	if !ok {
		t.Fatal("bar plot missing")
	}
	pillRect, ok := tt.Find("CustomTone")
	if !ok {
		t.Fatal("legend pill missing")
	}
	barPt := ui.Point{X: plot.Bounds.X + plot.Bounds.W/2, Y: plot.Bounds.Y + plot.Bounds.H/2}

	sampleSwatch := func() [3]uint8 {
		img := tt.Image()
		// Find the most chromatic pixel inside the swatch area on the left of the legend pill.
		bestSat := -1
		var best [3]uint8
		for y := int(pillRect.Y) + 2; y < int(pillRect.Y+pillRect.H)-2; y++ {
			for x := int(pillRect.X) + 2; x < int(pillRect.X)+24; x++ {
				p := img.RGBAAt(x, y)
				mx := max(int(p.R), max(int(p.G), int(p.B)))
				mn := min(int(p.R), min(int(p.G), int(p.B)))
				if mx-mn > bestSat {
					bestSat = mx - mn
					best = [3]uint8{p.R, p.G, p.B}
				}
			}
		}
		return best
	}

	barBefore := tt.Image().RGBAAt(int(barPt.X), int(barPt.Y))
	swatchBefore := sampleSwatch()

	// Change ONLY AccentText while keeping mode, high-contrast, and all five status marks identical.
	scoped.Set(&t2)
	tt.Frame()
	tt.Frame()

	barAfter := tt.Image().RGBAAt(int(barPt.X), int(barPt.Y))
	swatchAfter := sampleSwatch()
	if barBefore == barAfter {
		t.Fatalf("bar segment pixel stayed stale after AccentText-only update: %v", barAfter)
	}
	if swatchBefore == swatchAfter {
		t.Fatalf("legend swatch pixel stayed stale after AccentText-only update: %v", swatchAfter)
	}
}

func TestStatusThemeObserverCoalescesInFlightABBAAndCancelsOnUnmount(t *testing.T) {
	themeA := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	themeB := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	scoped := ui.NewSignal(themeA)
	mounted := ui.NewSignal(true)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Show(mounted, func() {
					status.StatusIndicator(func() status.State { return status.StatusDone }, status.StatusIndicatorOptions{
						Label: prop.Str("CoalesceCheck"),
					})
				})
			})
		})
	}, testkit.WithSize(260, 100))
	tt := h.Tester

	imgA := tt.Image()
	// Rapid A -> B -> B -> A transition before posting settles: final frame must match A, never stale B.
	scoped.Set(themeB)
	scoped.Set(themeB)
	scoped.Set(themeA)
	tt.Frame()
	tt.Frame()
	imgFinal := tt.Image()
	diff := 0
	for i := 0; i < len(imgA.Pix) && i < len(imgFinal.Pix); i += 4 {
		if imgA.Pix[i] != imgFinal.Pix[i] || imgA.Pix[i+1] != imgFinal.Pix[i+1] || imgA.Pix[i+2] != imgFinal.Pix[i+2] {
			diff++
		}
	}
	if diff != 0 {
		t.Fatalf("A->B->B->A coalescing committed stale theme B (%d differing pixels)", diff)
	}

	// Queue a pending theme update then unmount before the posted flush runs: must cancel cleanly.
	scoped.Set(themeB)
	tt.Frame()
	mounted.Set(false)
	tt.Frame()
}

func TestBarTooltipFollowsPureVerticalMovement(t *testing.T) {
	spacerH := ui.NewSignal[float32](20)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
					return s.Height(spacerH.Get())
				}))
				status.Bar([]status.BarSegment{
					{ID: "p1", Status: status.BarOperational, Label: "Period Alpha"},
					{ID: "p2", Status: status.BarDegraded, Label: "Period Beta"},
				}, status.BarOptions{
					Label: prop.Str("VerticalTrackBar"),
				})
			})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	findBarPlot := func() ui.Rect {
		t.Helper()
		for _, n := range tt.Access().Nodes {
			if n.Role == ui.RoleGroup && len(n.Label) >= len("VerticalTrackBar") && n.Label[:len("VerticalTrackBar")] == "VerticalTrackBar" {
				return ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
			}
		}
		t.Fatal("bar plot missing")
		return ui.Rect{}
	}

	// Open period tooltip via keyboard focus (opens on latest segment "Period Beta").
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	plotBefore := findBarPlot()
	tipBefore, ok := tt.Find("Period Beta")
	if !ok {
		t.Fatal("period tooltip did not open on keyboard focus")
	}

	// Move bar strictly vertically (+90 DIP) without changing X, W, or H.
	spacerH.Set(110)
	tt.Frame()
	tt.Frame()

	plotAfter := findBarPlot()
	tipAfter, ok := tt.Find("Period Beta")
	if !ok {
		t.Fatal("period tooltip disappeared after vertical move")
	}
	dyPlot := plotAfter.Y - plotBefore.Y
	dyTip := tipAfter.Y - tipBefore.Y
	if math.Abs(float64(dyPlot-90)) > 1 {
		t.Fatalf("plot vertical delta = %.1f, want 90", dyPlot)
	}
	if math.Abs(float64(dyTip-dyPlot)) > 2 {
		t.Fatalf("tooltip did not follow pure vertical movement: plot dY=%.1f tooltip dY=%.1f (before=%+v after=%+v)", dyPlot, dyTip, tipBefore, tipAfter)
	}
}
