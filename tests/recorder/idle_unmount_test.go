package recorder_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

func TestRecorderZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("IdleRecordReturnToIdleSettle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		phase := ui.NewSignal(recorder.Idle)
		elapsed := ui.NewSignal(time.Duration(0))
		samples := ui.NewSignalFunc([]float32{0.1, 0.4, 0.7, 0.3}, nil)

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
				ui.Show(mounted, func() {
					recorder.Recorder(recorder.Options{
						Phase:     phase.Get,
						Elapsed:   elapsed.Get,
						Samples:   samples.Get,
						OnStart:   func() { phase.Set(recorder.Recording) },
						OnConfirm: func() { phase.Set(recorder.Processing) },
						OnCancel:  func() { phase.Set(recorder.Idle) },
					}).Key("recorder-idle")
				})
			})
		}, testkit.WithSize(420, 120))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Start recording, update elapsed/samples, cancel back to Idle, and verify return to zero idle repaints.
		h.MustClick("Start recording")
		elapsed.Set(12 * time.Second)
		samples.Set([]float32{0.2, 0.8, 0.5, 0.9, 0.4})
		h.SettleFrames(6)
		h.MustClick("Cancel recording")
		testkit.Settle(t, h, 120)
		if phase.Peek() != recorder.Idle {
			t.Fatalf("Recorder phase = %v, want Idle", phase.Peek())
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("UnmountWhileRecordingAndProcessing", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			phase recorder.Phase
		}{
			{"Recording", recorder.Recording},
			{"Processing", recorder.Processing},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mounted := ui.NewSignal(true)
				phase := ui.NewSignal(tc.phase)
				samples := []float32{0.2, 0.6, 0.9, 0.5, 0.3}

				h := testkit.New(t, func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(20)).Children(func() {
						ui.Show(mounted, func() {
							recorder.Recorder(recorder.Options{
								Phase:     phase.Get,
								Elapsed:   func() time.Duration { return 9 * time.Second },
								Samples:   func() []float32 { return samples },
								OnStart:   func() {},
								OnConfirm: func() {},
								OnCancel:  func() {},
							}).Key("recorder-active-" + tc.name)
						})
					})
				}, testkit.WithSize(420, 120))

				h.SettleFrames(10)
				testkit.AssertCleanUnmount(t, h, mounted)
			})
		}
	})
}
