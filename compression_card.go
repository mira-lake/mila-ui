package mila

import "github.com/egoist/mygo/ui"

// CompressionRef identifies each original compression, including repeated ones
// in the same round. Source/version are retained across the formal handoff.
type CompressionRef struct{ Program, Session, Round, Operation, Window, Source, Version string }
type CompressionPhase uint8

const (
	CompressionUnknown CompressionPhase = iota
	CompressionSubmitting
	CompressionWaiting
	CompressionRunning
	CompressionComplete
	CompressionFailed
	CompressionInterrupted
)

// CompressionSnapshot contains only supplied evidence. Empty measurements are
// unknown, while a supplied "0" remains visible. ACK never changes Phase.
type CompressionSnapshot struct {
	Phase                                 CompressionPhase
	Acknowledged                          bool
	Before, After, Elapsed, Range, Detail string
}
type CompressionRead struct {
	Ref        CompressionRef
	Generation uint64
}

// CompressionState owns UI disclosure and acceptance, not execution or queues.
type CompressionState struct {
	Ref        CompressionRef
	Snapshot   CompressionSnapshot
	Open       bool
	FormalID   string
	generation uint64
	pending    CompressionRead
}

func (s *CompressionState) BeginUpdate() CompressionRead {
	s.generation++
	s.pending = CompressionRead{s.Ref, s.generation}
	return s.pending
}

// Apply accepts the captured original operation only. Call via original Window.Update.
func (s *CompressionState) Apply(r CompressionRead, v CompressionSnapshot) bool {
	if r.Generation == 0 || r != s.pending || r.Ref != s.Ref {
		return false
	}
	if s.Snapshot.Phase >= CompressionComplete && s.Snapshot.Phase <= CompressionInterrupted && v.Phase != s.Snapshot.Phase {
		return false
	}
	s.Snapshot = v
	s.pending = CompressionRead{}
	return true
}

// Handoff binds a confirmed native record to the same presentation instance.
// It never removes the temporary card before the formal original slot is loaded.
func (s *CompressionState) Handoff(ref CompressionRef, id string, slotLoaded bool) bool {
	if ref != s.Ref || id == "" || !slotLoaded {
		return false
	}
	s.FormalID = id
	return true
}
func (s *CompressionState) Close() { s.generation++; s.pending = CompressionRead{} }

// CompressionCard is shared by manual and automatic original records. Busy
// queued commands must remain outside the message flow until the host places
// an actual compression record. ReducedMotion leaves an explicit static phase.
func CompressionCard(c *ui.Context, s *CompressionState, reducedMotion bool) ui.Element {
	labels := []string{"状态未知", "正在提交", "等待压缩", "正在压缩", "压缩完成", "压缩失败", "压缩中断"}
	label := "状态未知"
	if int(s.Snapshot.Phase) < len(labels) {
		label = labels[s.Snapshot.Phase]
	}
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		ui.Row(c).FillWidth().Gap(SpaceInline).Children(func() {
			if !reducedMotion && (s.Snapshot.Phase == CompressionSubmitting || s.Snapshot.Phase == CompressionRunning) {
				ui.Spinner(c).Size(IconDefault, IconDefault)
			}
			ui.Text(c, label).FontWeight(600)
			if s.Snapshot.Elapsed != "" {
				ui.Text(c, s.Snapshot.Elapsed).FontSize(FontCaption)
			}
		})
		if s.Snapshot.Acknowledged {
			ui.Text(c, "请求已受理").FontSize(FontCaption)
		}
		if s.Snapshot.Before != "" || s.Snapshot.After != "" {
			before, after := s.Snapshot.Before, s.Snapshot.After
			if before == "" {
				before = "未知"
			}
			if after == "" {
				after = "未知"
			}
			ui.Text(c, before+" → "+after).Selectable()
		}
		if s.Snapshot.Range != "" {
			ui.Text(c, s.Snapshot.Range).FontSize(FontCaption)
		}
		if s.Snapshot.Detail != "" {
			ui.Text(c, s.Snapshot.Detail).Selectable()
		}
	})
}
