package dropzone

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestObserveZonePaintDoesNotDropSubsequentSeqAfterEarlyFlush(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState()
	defer st.Close()

	var v *dropzoneView
	var triggerEarlyFlush bool
	var firstErrSeq uint64
	var secondErrSeq uint64

	tt := ui.NewTester(func() {
		c := ui.Current()
		root := ui.Column()
		availSig := ui.NewSignal(true)
		v = &dropzoneView{
			c:            c,
			state:        st,
			root:         root,
			gate:         overlay.TrackAvailability(root, nil, nil),
			disProbe:     paintutil.DisabledProbe(root),
			available:    ui.NewMemo(availSig.Get),
			liveErrorSeq: ui.NewSignal(uint64(0)).OwnedWrite(),
			alive:        true,
		}
		root.Children(func() {
			zone := ui.Column()
			v.zone = zone
			zone.Children(func() {
				ui.Text("Drop area")
			})
			zone.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				if !triggerEarlyFlush {
					return
				}
				triggerEarlyFlush = false

				// Queue and verify seq 1 during paint (schedules c.Post for seq 1).
				st.SetError("first refusal")
				st.setAnnouncement("first announcement")
				firstErrSeq = st.core.ErrorSeq()
				v.queuePendingFeedback(st.core.Epoch(), st.core.AnnounceSeq(), "first announcement", firstErrSeq, false, "")
				v.observeZonePaint(pt, r)

				// Simulate availability watcher flushing seq 1 early before its c.Post drains.
				v.flushVerifiedFeedback()
				if got := v.liveErrorSeq.Peek(); got != firstErrSeq {
					t.Errorf("early flush did not apply seq 1: liveErrorSeq=%d want=%d", got, firstErrSeq)
				}

				// Queue and verify seq 2 in the same batch before seq 1's c.Post runs.
				st.SetError("second refusal")
				st.setAnnouncement("second announcement")
				secondErrSeq = st.core.ErrorSeq()
				v.queuePendingFeedback(st.core.Epoch(), st.core.AnnounceSeq(), "second announcement", secondErrSeq, false, "")
				v.observeZonePaint(pt, r)
			})
		})
	}, 400, 240)
	defer tt.Close()
	tt.Frame()

	triggerEarlyFlush = true
	v.zone.Repaint()
	tt.Frame()
	// Drain posted flush callbacks scheduled during observeZonePaint.
	tt.Frame()

	if got := v.liveErrorSeq.Peek(); got != secondErrSeq {
		t.Fatalf("second pending feedback was dropped after early flush: liveErrorSeq=%d want=%d", got, secondErrSeq)
	}
	if anns := tt.Announcements(); !slices.Contains(anns, "second announcement") {
		t.Fatalf("second pending announcement was dropped after early flush: announcements=%v", anns)
	}
}
