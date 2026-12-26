package calendar

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
)

func TestPickerSessionGenerationsAreMonotonicAndValueIndependent(t *testing.T) {
	ui.TakeTurn(t)
	var field DateFieldState
	var reel DateReelFieldState
	day := ui.NewSignal(time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC))

	var fieldPop, reelPop popupBinding
	tt := ui.NewTester(func() {
		field.ensureSignals()
		reel.ensureSignals()
		a1 := ui.Button("Field")
		fieldPop = bindDatePopup(a1, ui.NewSignal(false), popupLifecycle{
			openSig:     field.openSig,
			closeEpoch:  func() uint64 { return field.closeEpoch },
			isPresented: func() bool { return field.presented },
			onBegin:     func() { field.presented = true },
			onClose:     func() { field.dismiss() },
			onDiscard:   func() { field.dismiss() },
		})
		a2 := ui.Button("Reel")
		reelPop = bindDatePopup(a2, ui.NewSignal(false), popupLifecycle{
			openSig:     reel.openSig,
			closeEpoch:  func() uint64 { return reel.closeEpoch },
			isPresented: func() bool { return reel.wasOpen },
			onBegin:     func() { reel.wasOpen = true },
			onClose:     func() { reel.closePopup() },
			onDiscard:   func() { reel.discardPopup() },
		})
	}, 320, 200)
	defer tt.Close()

	field.SetOpen(true)
	reel.SetOpen(true)
	tt.Frame()
	g1Field := fieldPop.sessionSig.Peek()
	g1Reel := reelPop.sessionSig.Peek()
	if g1Field != 1 || g1Reel != 1 {
		t.Fatalf("expected initial scalar session generations 1/1, got %d/%d", g1Field, g1Reel)
	}

	// Mutating the bound value signal must not churn session generation keys.
	day.Set(day.Peek().AddDate(0, 0, 1))
	tt.Frame()
	if fieldPop.sessionSig.Peek() != g1Field || reelPop.sessionSig.Peek() != g1Reel {
		t.Fatalf("value mutation changed session generations: %d/%d -> %d/%d",
			g1Field, g1Reel, fieldPop.sessionSig.Peek(), reelPop.sessionSig.Peek())
	}

	// Closing and reopening advances the scalar session generation monotonically.
	field.SetOpen(false)
	reel.SetOpen(false)
	tt.Frame()
	field.SetOpen(true)
	reel.SetOpen(true)
	tt.Frame()
	if fieldPop.sessionSig.Peek() != 2 || reelPop.sessionSig.Peek() != 2 {
		t.Fatalf("expected second scalar session generations 2/2, got %d/%d",
			fieldPop.sessionSig.Peek(), reelPop.sessionSig.Peek())
	}
}

func TestReelScaleXQuantizationBoundedAndUnscaled(t *testing.T) {
	if got := quantizeReelScaleX(1); got != 1 {
		t.Fatalf("quantizeReelScaleX(1) = %v, want 1", got)
	}
	spec := calendarcore.ReelColSpec{Count: 20, Cyclic: true}
	buckets := make(map[float32]struct{})
	const unscaledLimit = 0.05 / 8.0
	var projected [calendarcore.MaxProjectedReelSlots]calendarcore.ReelProjectedSlot
	for i := range 181 {
		shown := float32(i) / 181.0
		n := calendarcore.ProjectReelSlots(shown, 110, spec, &projected)
		for j := range n {
			ps := projected[j]
			q := quantizeReelScaleX(ps.ScaleX)
			buckets[q] = struct{}{}
			relX := ps.ScaleX / q
			relY := ps.ScaleY / q
			k := max(relX, relY)
			if d := math.Abs(math.Log2(float64(k))); d >= unscaledLimit {
				t.Fatalf("shown=%.4f scaleX=%.5f q=%.5f residual k=%.6f |log2(k)|=%.6f >= %.6f",
					shown, ps.ScaleX, q, k, d, unscaledLimit)
			}
		}
	}
	if len(buckets) > 45 {
		t.Fatalf("expected bounded quantized font-size buckets <= 45, got %d", len(buckets))
	}
}
