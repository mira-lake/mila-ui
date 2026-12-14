package calendar

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
			openSeq:     field.openSeq,
			isPresented: func() bool { return field.presented },
			onBegin:     func() { field.presented = true },
			onClose:     func() { field.dismiss() },
			onDiscard:   func() { field.dismiss() },
		})
		a2 := ui.Button("Reel")
		reelPop = bindDatePopup(a2, ui.NewSignal(false), popupLifecycle{
			openSig:     reel.openSig,
			openSeq:     reel.openSeq,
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
