package status_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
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
				status.StatusIndicator(status.StatusIndicatorOptions{
					State: status.StatusRunning,
					Label: "Building",
				})
				status.TaskMarker(status.TaskMarkerOptions{
					State: status.StatusDone,
					Text:  "1",
				})
				symHost := ui.Box().Style(s.Size(20, 20))
				status.SymbolWith(symHost, status.SymbolOptions{
					State: status.StatusDone,
					Color: s.Palette.Accent,
				})
				status.SessionStatusDot(status.SessionStatusOptions{
					Tone:   status.SessionRunning,
					Unread: true,
				})
				status.Bar(status.BarOptions{
					Label: "Services",
					Statuses: []status.BarStatus{
						{ID: "ok", Label: "Healthy", Color: s.Palette.Accent},
						{ID: "err", Label: "Down", Color: s.Palette.Danger},
					},
					Segments: []status.BarSegment{
						{ID: "s1", Status: "ok", Label: "API"},
						{ID: "s2", Status: "err", Label: "DB"},
					},
					ShowLegend: true,
				})
				status.CompositionBar(100.0, []status.CompositionPart{
					{Amount: 40, Color: s.Palette.Accent, Text: "Used 40%"},
					{Amount: 20, Color: s.Palette.Danger, Text: "Error 20%"},
				}, "Invalid")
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
		nilStateSig *ui.Signal[status.State]
		nilSaveSig  *ui.Signal[status.SaveState]
		nilStrSig   *ui.Signal[string]
		nilBoolSig  *ui.Signal[bool]
		nilFloatSig *ui.Signal[float64]
		nilColorSig *ui.Signal[s.Color]
		nilPartsSig *ui.Signal[[]status.CompositionPart]
		nilStateFn  func() status.State
		nilPartsFn  func() []status.CompositionPart
	)
	insp := &status.BarInspection{}
	staticParts := []status.CompositionPart{{Amount: 50, Color: s.Palette.Accent, Text: "Half"}}
	staticSegs := []status.BarSegment{{ID: "a", Status: status.BarOperational, Label: "Core"}}
	staticCounts := map[status.BarStatusID]int{status.BarOperational: 1}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(4)).Children(func() {
			// Typed-nil generic sources must never panic or report StaticEffects.
			status.SaveFeedback(nilSaveSig, nilStrSig)
			status.SessionProgramTag(nilStrSig, nilBoolSig)
			status.CompositionBar(nilFloatSig, nilPartsSig, nilStrSig)
			status.CompositionTrack(100.0, nilPartsFn, "Fallback")
			status.Kbd(nilStrSig)

			markerHost := ui.Box().Style(s.Size(20, 20))
			status.Symbol(markerHost, nilStateSig, nil, nilStrSig, nilColorSig, 16, nilBoolSig)
			markerHost2 := ui.Box().Style(s.Size(20, 20))
			status.Symbol(markerHost2, nilStateFn, nil, "ok", s.Palette.Accent, 16, false)

			// Constant-closure *Func overrides must never report StaticEffects.
			status.StatusIndicator(status.StatusIndicatorOptions{
				StateFunc:        func() status.State { return status.StatusRunning },
				LabelFunc:        func() string { return "Constant indicator" },
				ReduceMotionFunc: func() bool { return true },
			})
			status.TaskMarker(status.TaskMarkerOptions{
				StateFunc:        func() status.State { return status.StatusDone },
				TextFunc:         func() string { return "2" },
				ReduceMotionFunc: func() bool { return true },
			})
			status.SessionStatusDot(status.SessionStatusOptions{
				ToneFunc:         func() status.SessionTone { return status.SessionRunning },
				UnreadFunc:       func() bool { return true },
				ReduceMotionFunc: func() bool { return true },
			})
			status.SessionRuntimeTag(status.SessionRuntimeOptions{
				KindFunc:    func() status.SessionRuntimeKind { return status.RuntimeAgent },
				ProfileFunc: func() string { return "local" },
			})
			status.SessionWorktreeBadge(status.SessionWorktreeOptions{
				BranchFunc: func() string { return "feat" },
				LabelFunc:  func() string { return "Worktree" },
			})
			status.SessionRunningBadge(status.SessionRunningBadgeOptions{
				CountFunc: func() int { return 1 },
			})
			status.SessionShellBadge(status.SessionShellBadgeOptions{
				CountFunc: func() int { return 3 },
			})
			status.SessionWorkerBadge(status.SessionWorkerBadgeOptions{
				CountFunc: func() int { return 4 },
				ToneFunc:  func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
			})
			status.CompositionBar(
				func() float64 { return 100 },
				func() []status.CompositionPart { return staticParts },
				func() string { return "None" },
			)
			status.StableValue(status.ValueOptions{
				LabelFunc:   func() string { return "Metric" },
				ValueFunc:   func() string { return "42" },
				KnownFunc:   func() bool { return true },
				DetailFunc:  func() string { return "Exact" },
				QualityFunc: func() string { return "Observed" },
			})
			status.LocalFeedback(status.LocalFeedbackOptions{
				MessageFunc:     func() string { return "Failed" },
				DetailFunc:      func() string { return "Timeout" },
				ActionLabelFunc: func() string { return "Retry" },
				OnActionFunc:    func() func() { return func() {} },
			})
			status.Bar(status.BarOptions{
				LabelFunc:        func() string { return "Const bar" },
				SegmentsFunc:     func() []status.BarSegment { return staticSegs },
				InspectionFunc:   func() *status.BarInspection { return insp },
				DisabledFunc:     func() bool { return false },
				ReduceMotionFunc: func() bool { return true },
			})
			status.BarLegend(status.BarLegendOptions{
				CountsFunc:       func() map[status.BarStatusID]int { return staticCounts },
				ShowCountsFunc:   func() bool { return true },
				InspectionFunc:   func() *status.BarInspection { return insp },
				DisabledFunc:     func() bool { return false },
				ReduceMotionFunc: func() bool { return true },
			})
		})
	}, testkit.WithSize(460, 640))
	tt := h.Tester

	tt.Frame()
	if !tt.HasText("Half") || !tt.HasText("42") {
		t.Fatalf("expected constant-closure content rendered, got texts %v", tt.Texts())
	}
}

func TestStatusFuncPrecedenceAndInPlaceSliceMutation(t *testing.T) {
	partsBacking := []status.CompositionPart{
		{Amount: 30, Color: s.Palette.Accent, Text: "Initial 30%"},
	}
	partsSig := ui.NewSignalFunc(partsBacking, nil)

	segsBacking := []status.BarSegment{
		{ID: "seg-1", Status: status.BarOperational, Label: "Alpha v1"},
	}
	segsSig := ui.NewSignalFunc(segsBacking, nil)

	retryLog := ""
	retryFn := ui.NewSignalFunc(func() { retryLog = "first" }, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(func() {
			status.StableValue(status.ValueOptions{
				Label:     "StaticLabel",
				LabelFunc: func() string { return "DynamicLabel" },
				Value:     "StaticVal",
				ValueFunc: func() string { return "DynamicVal" },
				Known:     false,
				KnownFunc: func() bool { return true },
			})
			status.CompositionBar(100.0, partsSig, "Invalid")
			status.Bar(status.BarOptions{
				Label:        "StaticBar",
				LabelFunc:    func() string { return "DynamicBar" },
				SegmentsFunc: segsSig.Get,
				ShowLegend:   true,
				ShowCounts:   true,
			})
			status.LocalFeedback(status.LocalFeedbackOptions{
				Message:     "Err",
				ActionLabel: "Retry Now",
				OnActionFunc: func() func() {
					return retryFn.Get()
				},
			})
		})
	}, testkit.WithSize(420, 340))
	tt := h.Tester

	if !tt.HasText("DynamicLabel") || tt.HasText("StaticLabel") {
		t.Fatalf("*Func must override static ValueOptions: texts=%v", tt.Texts())
	}
	if !tt.HasText("DynamicVal") || tt.HasText("StaticVal") {
		t.Fatalf("ValueFunc must override Value: texts=%v", tt.Texts())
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

	retryFn.Set(func() { retryLog = "second" })
	if err := tt.Click("Retry Now"); err != nil {
		t.Fatal(err)
	}
	if retryLog != "second" {
		t.Fatalf("retry callback invoked %q, want %q", retryLog, "second")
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
				status.StatusIndicator(status.StatusIndicatorOptions{
					StateFunc:        stateSig.Get,
					Label:            "Syncing",
					ReduceMotionFunc: reduceSig.Get,
				})
				status.TaskMarker(status.TaskMarkerOptions{
					StateFunc:        stateSig.Get,
					ReduceMotionFunc: reduceSig.Get,
				})
				status.SessionStatusDot(status.SessionStatusOptions{
					Tone:             status.SessionRunning,
					Unread:           true,
					ReduceMotionFunc: reduceSig.Get,
				})
				status.Bar(status.BarOptions{
					Label:            "History",
					Segments:         []status.BarSegment{{ID: "1", Status: status.BarOperational}, {ID: "2", Status: status.BarDegraded}},
					ReduceMotionFunc: reduceSig.Get,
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

func TestLocalFeedbackZeroFrameAncestorDisableAndClosureSwap(t *testing.T) {
	ancDis := ui.NewSignal(false)
	calls := []string{}
	actionSig := ui.NewSignalFunc(func() { calls = append(calls, "first") }, nil)

	h := testkit.New(t, func() {
		ui.Column().Disabled(ancDis).Style(s.Padding(12), s.Gap(8)).Children(func() {
			status.LocalFeedback(status.LocalFeedbackOptions{
				Message:      "Disconnected",
				ActionLabel:  "Reconnect",
				OnActionFunc: actionSig.Get,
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

	// Swap OnActionFunc while enabled and verify keyboard activation calls new closure once.
	actionSig.Set(func() { calls = append(calls, "second") })
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if len(calls) != 1 || calls[0] != "second" {
		t.Fatalf("keyboard activation after swap/abort = %v, want [second]", calls)
	}

	// Swap OnActionFunc again and click: invokes newest closure exactly once.
	actionSig.Set(func() { calls = append(calls, "third") })
	tt.Frame()
	if err := tt.Click("Reconnect"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[1] != "third" {
		t.Fatalf("click after closure swap = %v, want [second third]", calls)
	}
}

func TestBarLegendInspectionSwapCancelsInFlightPress(t *testing.T) {
	inspA := &status.BarInspection{}
	inspB := &status.BarInspection{}
	inspSig := ui.NewSignal(inspA)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			status.BarLegend(status.BarLegendOptions{
				InspectionFunc: inspSig.Get,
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

	// 1. Pointer press under A -> swap to B -> release: must not pin B or A.
	tt.MoveTo(pt)
	tt.Press(pt, 0)
	inspSig.Set(inspB)
	tt.Release(pt)
	if inspA.Pinned() != "" || inspB.Pinned() != "" {
		t.Fatalf("A->B swap leaked press: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}

	// 2. Pointer press under B -> swap B -> nil (observable) -> B -> release: must not pin B.
	tt.Press(pt, 0)
	inspSig.Set(nil)
	tt.Frame()
	inspSig.Set(inspB)
	tt.Release(pt)
	if inspB.Pinned() != "" {
		t.Fatalf("B->nil->B swap leaked press: B=%q", inspB.Pinned())
	}

	// 3. Space press under B -> swap to A -> Space release: must not pin A.
	tt.KeyPress(0, ui.KeySpace)
	inspSig.Set(inspA)
	tt.KeyRelease(0, ui.KeySpace)
	if inspA.Pinned() != "" || inspB.Pinned() != "" {
		t.Fatalf("Space press swap leaked: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}

	// 4. Fresh independent click under A pins A cleanly.
	if err := tt.Click(lbl); err != nil {
		t.Fatal(err)
	}
	if inspA.Pinned() != status.BarOperational || inspB.Pinned() != "" {
		t.Fatalf("fresh click after swap failed: A=%q B=%q", inspA.Pinned(), inspB.Pinned())
	}
}

func TestSymbolLeafNodesAndInvalidElementSafe(t *testing.T) {
	clicks := 0
	var deadEl ui.Element
	showDead := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			row := ui.Row().Style(s.Padding(4), s.Gap(6)).OnClick(func() { clicks++ }).Label("HostRow")
			row.Children(func() {
				box := ui.Box().Style(s.Size(18, 18))
				status.Symbol(box, status.StatusDone, nil, "", s.Palette.Accent, 16, true)

				txt := ui.Text("PlainText")
				status.SymbolWith(txt, status.SymbolOptions{State: status.StatusRunning, ReduceMotion: true})
			})
			lnk := ui.Link("StandaloneLink", "https://example.invalid")
			status.Symbol(lnk, status.StatusFailed, nil, "", s.Palette.Danger, 16, true)
			ui.Show(showDead, func() {
				deadEl = ui.Box().Style(s.Size(16, 16))
			})
			// Zero element must no-op without panic.
			status.SymbolWith(ui.Element{}, status.SymbolOptions{State: status.StatusDone})
		})
	}, testkit.WithSize(400, 180))
	tt := h.Tester

	if err := tt.Click("HostRow"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("parent clicks = %d, want 1", clicks)
	}

	// Dispose deadEl then invoke SymbolWith on stale element: must no-op cleanly.
	showDead.Set(false)
	tt.Frame()
	status.SymbolWith(deadEl, status.SymbolOptions{State: status.StatusDone})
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
			status.TaskMarker(status.TaskMarkerOptions{
				State:            status.StatusRunning,
				ReduceMotionFunc: localReduce.Get,
			})
		})
	}, testkit.WithSize(160, 80))
	tt := h.Tester

	// Local ReduceMotion toggled on while keeping State == StatusRunning.
	localReduce.Set(true)
	tt.Frame()
	for range 3 {
		tt.Advance(200 * time.Millisecond)
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("Running TaskMarker with local ReduceMotion left idle work: timers=%d frameReq=%v", tt.Timers(), tt.FrameRequested())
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

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				status.Bar(status.BarOptions{
					Label: "CustomPaletteBar",
					Statuses: []status.BarStatus{
						{ID: "custom", Label: "CustomTone", Color: s.Palette.AccentText},
					},
					Segments: []status.BarSegment{
						{ID: "s1", Status: "custom", Label: "Slot 1"},
					},
					ShowLegend:   true,
					ReduceMotion: true,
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

func TestStatusHostProbeCoalescesInFlightABBAAndCancelsOnUnmount(t *testing.T) {
	themeA := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	themeB := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	scoped := ui.NewSignal(themeA)
	mounted := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(scoped).Children(func() {
			ui.Show(mounted, func() {
				status.StatusIndicator(status.StatusIndicatorOptions{
					State:        status.StatusDone,
					Label:        "CoalesceCheck",
					ReduceMotion: true,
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

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
				return s.Height(spacerH.Get())
			}))
			status.Bar(status.BarOptions{
				Label: "VerticalTrackBar",
				Segments: []status.BarSegment{
					{ID: "p1", Status: status.BarOperational, Label: "Period Alpha"},
					{ID: "p2", Status: status.BarDegraded, Label: "Period Beta"},
				},
				ReduceMotion: true,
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
