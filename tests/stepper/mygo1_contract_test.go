package stepper_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStepperStateWindowFreeAndFirstReadSubscription(t *testing.T) {
	// Zero-value State and nil State are safe outside an active window.
	var nilSt *stepper.State
	if len(nilSt.StepItems()) != 0 || nilSt.Current() != "" {
		t.Fatal("nil State returned non-zero values")
	}
	if nilSt.Update("x", status.StatusDone, "") || nilSt.SetCurrent("x") || nilSt.Replace(nil, "") == nil {
		t.Fatal("nil State accepted mutation")
	}

	// Zero-value State initialized outside a window notifies first-read subscribers.
	var st stepper.State
	if st.Current() != "" || len(st.StepItems()) != 0 {
		t.Fatal("zero State unexpected initial values")
	}
	h := testkit.New(t, func() {
		stepper.Stepper(st.StepItems, stepper.Options{
			Current: st.Current,
		})
	}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
	if !h.HasText("尚无步骤") {
		t.Fatal("expected empty state before first Replace")
	}
	if err := st.Replace([]stepper.StepItem{
		{ID: "a", Title: "Prepare", State: status.StatusRunning},
		{ID: "b", Title: "Ship", State: status.StatusPending},
	}, "a"); err != nil {
		t.Fatal(err)
	}
	h.SettleFrames(2)
	if !h.HasText("Prepare") || !h.HasText("Ship") {
		t.Fatalf("first-read subscriber missed Replace: texts=%v", h.Texts())
	}
	if !st.SetCurrent("b") {
		t.Fatal("SetCurrent failed")
	}
	h.Frame()
	if info, ok := h.AccessByRole(ui.RoleListItem, "Ship，等待中"); !ok || info.Current != ui.CurrentStep {
		t.Fatalf("Current missed SetCurrent: ok=%v info=%+v", ok, info)
	}
}

func TestStepperCallerDisabledIsolationAndZeroFrameAncestorDisable(t *testing.T) {
	ancDis := ui.NewSignal(false)
	var hits []string

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			stepper.Stepper([]stepper.StepItem{{ID: "locked", Title: "Locked Step"}}, stepper.Options{
				Label:    prop.Str("Caller locked"),
				OnSelect: func(id string) { hits = append(hits, "locked:"+id) },
			}).Disabled(true)

			ui.Column().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
				stepper.Stepper([]stepper.StepItem{{ID: "live", Title: "Live Step"}}, stepper.Options{
					Label:    prop.Str("Ancestor guarded"),
					OnSelect: func(id string) { hits = append(hits, "live:"+id) },
				})
			})
		})
	}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	lockedBtn := h.MustAccessByRole(ui.RoleButton, "Locked Step")
	if !lockedBtn.Disabled {
		t.Fatal("caller-chained .Disabled(true) did not disable Locked Step")
	}
	_ = h.Click("Locked Step")
	if len(hits) != 0 {
		t.Fatalf("caller-disabled stepper fired OnSelect: %v", hits)
	}

	// Press Live Step, disable ancestor with zero intermediate frames, then release.
	liveBtn := h.MustAccessByRole(ui.RoleButton, "Live Step")
	cx, cy := liveBtn.Bounds.X+liveBtn.Bounds.W/2, liveBtn.Bounds.Y+liveBtn.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	ancDis.Set(true)
	h.Release(ui.Point{X: cx, Y: cy})
	if len(hits) != 0 {
		t.Fatalf("zero-frame ancestor disable allowed stale release click: %v", hits)
	}

	// Re-enable ancestor and verify normal activation still works.
	ancDis.Set(false)
	h.Frame()
	h.MustClick("Live Step")
	if !slices.Equal(hits, []string{"live:live"}) {
		t.Fatalf("after re-enable, hits = %v, want [live:live]", hits)
	}
}

func TestStepperSecondaryAndMiddleButtonCaptureTransferBlocked(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			var hits []string
			h := testkit.New(t, func() {
				stepper.Stepper([]stepper.StepItem{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
				}, stepper.Options{
					OnSelect: func(id string) { hits = append(hits, id) },
				})
			}, testkit.WithSize(600, 160), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			a := h.MustAccessByRole(ui.RoleButton, "Alpha").Bounds
			b := h.MustAccessByRole(ui.RoleButton, "Beta").Bounds
			ax, ay := a.X+a.W/2, a.Y+a.H/2
			bx, by := b.X+b.W/2, b.Y+b.H/2

			h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
			h.PressButton(ui.Point{X: bx, Y: by}, btn, 1)
			h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
			h.ReleaseButton(ui.Point{X: bx, Y: by}, btn)
			if len(hits) != 0 {
				t.Fatalf("button=%d capture transfer fired OnSelect: %v", btn, hits)
			}

			h.MustClick("Beta")
			if !slices.Equal(hits, []string{"b"}) {
				t.Fatalf("subsequent click failed: hits=%v", hits)
			}
		})
	}
}

func TestStepperConstantPropsAndDynamicThemed(t *testing.T) {
	dark := ui.NewSignal(false)
	subTheme := ui.NewMemo(func() *ui.Theme {
		return theme.Resolve(map[bool]theme.AppearanceMode{false: theme.AppearanceLight, true: theme.AppearanceDark}[dark.Get()], false).Native
	})
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			stepper.Stepper([]stepper.StepItem{
				{ID: "s1", Title: "Constant", State: status.StatusDone},
			}, stepper.Options{
				Label:    prop.Str("Static Label"),
				Current:  prop.Str("s1"),
				Style:    stepper.StepperDots,
				Vertical: true,
			})
		})
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	if _, ok := h.AccessByRole(ui.RoleList, "Static Label"); !ok {
		t.Fatal("Label constant prop not applied")
	}
	dark.Set(true)
	h.SettleFrames(2)
}

func TestStepperListValueFormsAndLayoutSwitching(t *testing.T) {
	sigItems := ui.NewSignalFunc([]stepper.StepItem{{ID: "a", Title: "Signal Step", State: status.StatusDone}}, nil)
	mode := ui.NewSignal(0)
	fetchKey := ui.NewSignal(1)

	h := testkit.New(t, func() {
		memoItems := ui.NewMemoFunc(func() []stepper.StepItem {
			return []stepper.StepItem{{ID: "m", Title: "Memo Step", State: status.StatusRunning}}
		}, nil)
		asyncItems := ui.NewAsync(fetchKey.Get, func(_ context.Context, k int) ([]stepper.StepItem, error) {
			return []stepper.StepItem{{ID: "as", Title: fmt.Sprintf("Async Step %d", k), State: status.StatusDone}}, nil
		})
		var nilSig *ui.Signal[[]stepper.StepItem]

		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.DynamicOn(mode.Get, func(m int) {
				o := stepper.Options{Label: prop.Str("Signal")}
				switch m {
				case 1:
					o.LabelsBelow = true
				case 2:
					o.Style = stepper.StepperDots
				case 3:
					o.Vertical = true
				}
				stepper.Stepper(sigItems, o)
			})
			stepper.Stepper(memoItems, stepper.Options{Label: prop.Str("Memo")})
			stepper.Stepper(func() []stepper.StepItem {
				return []stepper.StepItem{{ID: "fn", Title: "Func Step", State: status.StatusDone}}
			}, stepper.Options{Label: prop.Str("Func")})
			stepper.Stepper(asyncItems, stepper.Options{Label: prop.Str("Async")})
			stepper.Stepper(nilSig, stepper.Options{Label: prop.Str("NilSig")})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	for _, want := range []string{"Signal Step", "Memo Step", "Func Step"} {
		if !h.HasText(want) {
			t.Fatalf("missing text %q", want)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for !h.HasText("Async Step 1") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		h.Frame()
	}
	if !h.HasText("Async Step 1") {
		t.Fatal("async ListValue did not render resolved items")
	}

	for _, nextMode := range []int{1, 2, 3} {
		mode.Set(nextMode)
		h.SettleFrames(2)
	}
	if !h.HasText("Signal Step") {
		t.Fatal("Signal Step disappeared after layout switches")
	}
	if h.FrameRequested() {
		t.Fatal("dynamic layout switches left pending frame")
	}
}

func TestStepperTruncatedTitleTooltip(t *testing.T) {
	longTitle := "Extremely Long Step Title That Definitely Overflows Narrow Inline Button"
	h := testkit.New(t, func() {
		stepper.Stepper([]stepper.StepItem{
			{ID: "a", Title: longTitle, State: status.StatusRunning},
			{ID: "b", Title: "Next", State: status.StatusPending},
		}, stepper.Options{
			OnSelect: func(string) {},
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	btn := h.MustAccessByRole(ui.RoleButton, longTitle)
	if !strings.Contains(btn.Description, longTitle) {
		t.Fatalf("truncated inline step button Description/tooltip = %q, want substring %q", btn.Description, longTitle)
	}
}

func TestStepperRunningMotionStopsPromptlyOnGuardChanges(t *testing.T) {
	items := ui.NewSignalFunc([]stepper.StepItem{
		{ID: "run", Title: "Running", State: status.StatusRunning},
	}, slices.Equal)
	reduced := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	ancDis := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				stepper.Stepper(items, stepper.Options{}).Disabled(disabled)
			})
		})
	}, testkit.WithSize(320, 100))
	h.SettleFrames(2)

	before := bytes.Clone(h.Image().Pix)
	h.Advance(120 * time.Millisecond)
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("running stepper did not animate before guard engaged")
	}

	assertStopped := func(name string) {
		t.Helper()
		h.SettleFrames(2)
		if h.FrameRequested() {
			t.Fatalf("%s: expected immediate stop without pending animation frame", name)
		}
		snap := bytes.Clone(h.Image().Pix)
		h.Advance(200 * time.Millisecond)
		if !bytes.Equal(snap, h.Image().Pix) || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("%s: running mark continued animating after guard engaged: frame=%v timers=%d", name, h.FrameRequested(), h.Timers())
		}
	}

	// 1. Scoped ReduceMotion guard.
	reduced.Set(true)
	assertStopped("ReduceMotion")
	reduced.Set(false)
	h.Frame()

	// 2. Chained Disabled guard.
	disabled.Set(true)
	assertStopped("ChainedDisabled")
	disabled.Set(false)
	h.Frame()

	// 3. Ancestor Disabled guard.
	ancDis.Set(true)
	assertStopped("AncestorDisabled")
	ancDis.Set(false)
	h.Frame()

	// 4. Hidden window guard.
	h.SetWindowHidden(true)
	assertStopped("WindowHidden")
	h.SetWindowHidden(false)
	h.Frame()
}

func TestStepperReorderPreservesOriginalStepID(t *testing.T) {
	var hits []string
	items := ui.NewSignalFunc([]stepper.StepItem{
		{ID: "a", Title: "Alpha", State: status.StatusPending},
		{ID: "b", Title: "Beta", State: status.StatusPending},
	}, slices.Equal)

	h := testkit.New(t, func() {
		stepper.Stepper(items, stepper.Options{
			OnSelect: func(id string) { hits = append(hits, id) },
		})
	}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	h.MustClick("Alpha")
	items.Set([]stepper.StepItem{
		{ID: "b", Title: "Beta", State: status.StatusPending},
		{ID: "a", Title: "Alpha", State: status.StatusPending},
	})
	h.SettleFrames(2)
	h.MustClick("Alpha")
	if !slices.Equal(hits, []string{"a", "a"}) {
		t.Fatalf("click after reorder delivered wrong ID: hits=%v", hits)
	}
}

func TestStepperDirectListKeyCollisionIsolation(t *testing.T) {
	var hits []string
	items := []stepper.StepItem{
		{ID: "x", Title: "First X", State: status.StatusDone},
		{ID: "x", Title: "Second X", State: status.StatusRunning},
		{ID: "x\x001", Title: "Literal Null One", State: status.StatusPending},
		{ID: "", Title: "Empty Zero", State: status.StatusPending},
		{ID: "", Title: "Empty One", State: status.StatusFailed},
		{ID: "\x000", Title: "Literal Null Zero", State: status.StatusPending},
	}

	h := testkit.New(t, func() {
		stepper.Stepper(items, stepper.Options{
			Vertical: true,
			OnSelect: func(id string) { hits = append(hits, id) },
		})
	}, testkit.WithSize(460, 520), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	for _, it := range items {
		if _, ok := h.AccessByRole(ui.RoleButton, it.Title); !ok {
			t.Fatalf("missing colliding step button %q (ID=%q); texts=%v", it.Title, it.ID, h.Texts())
		}
	}

	wantIDs := make([]string, 0, len(items))
	for _, it := range items {
		h.MustClick(it.Title)
		wantIDs = append(wantIDs, it.ID)
	}
	if !slices.Equal(hits, wantIDs) {
		t.Fatalf("colliding direct-list clicks = %q, want %q", hits, wantIDs)
	}
}
