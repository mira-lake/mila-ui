package mila

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// HistoryRequestKind distinguishes adjacent reading from explicit replacement.
type HistoryRequestKind uint8

const (
	HistoryBefore HistoryRequestKind = iota
	HistoryAfter
	HistoryLatest
	HistoryLocate
	HistoryProcesses
)

// HistoryAnchor is an original visible record plus its DIP offset from the
// viewport top. Preserve both on paused updates; pixel offsets alone are not IDs.
type HistoryAnchor struct {
	ID     string
	Offset float32
}
type HistoryWindow struct {
	Before, After                  string
	Latest, StartLoaded, EndLoaded bool
	Anchor                         HistoryAnchor
}

// HistoryRequest carries the host's cursor unchanged. LimitRounds is set only
// on explicit replacement; adjacent reads never silently trim the loaded range.
type HistoryRequest struct {
	Ref           MessageFlowRef
	Generation    uint64
	Kind          HistoryRequestKind
	Cursor, Round string
	Anchor        HistoryAnchor
	LimitRounds   int
}

// HistoryResult describes the accepted loaded window. The host retains and
// merges actual records, and restores ResultAnchor with committed geometry.
type HistoryResult struct {
	Window       HistoryWindow
	ResultAnchor HistoryAnchor
}
type historyProcessCursor struct{ Round, Cursor string }

// MessageHistoryState owns one window's reading intent, not persisted history.
// Methods run on the UI thread. Publish reads through the original Window.Update.
type MessageHistoryState struct {
	Ref            MessageFlowRef
	Window         HistoryWindow
	Scroll         ui.ScrollState
	Following      bool
	Loading        bool
	Failure        string
	Anchor         HistoryAnchor
	generation     uint64
	pending        HistoryRequest
	chasing        bool
	processes      []historyProcessCursor
	processPending HistoryRequest
	failedRequest  HistoryRequest
}

func NewMessageHistory(ref MessageFlowRef, follow bool) *MessageHistoryState {
	return &MessageHistoryState{Ref: ref, Following: follow}
}
func (s *MessageHistoryState) begin(kind HistoryRequestKind, cursor, round string) (HistoryRequest, bool) {
	if s.Loading {
		return HistoryRequest{}, false
	}
	s.generation++
	s.pending = HistoryRequest{Ref: s.Ref, Generation: s.generation, Kind: kind, Cursor: cursor, Round: round, Anchor: s.Anchor}
	if kind == HistoryLatest || kind == HistoryLocate {
		s.pending.LimitRounds = 3
	}
	s.Loading = true
	s.Failure = ""
	return s.pending, true
}

// Enter must be invoked on deliberate entry, not panel toggles or ordinary builds.
// A following entry requests the real latest first; don't reveal old cache while
// Loading and no accepted body. Otherwise retain the supplied old window.
func (s *MessageHistoryState) Enter() (HistoryRequest, bool) {
	if !s.Following {
		return HistoryRequest{}, false
	}
	return s.begin(HistoryLatest, "", "")
}

// Read is only for actual main-reader motion, never tool scroll, resize, image
// layout, expand, programmatic location or read completion. direction is -1/+1;
// boundary says that actual reading reached the corresponding loaded boundary.
// In-flight requests deduplicate; a response never calls Read again itself.
func (s *MessageHistoryState) Read(direction int, boundary, realLatestEnd bool, anchor HistoryAnchor) (HistoryRequest, bool) {
	s.Anchor = anchor
	if direction < 0 {
		s.Pause()
	} else if direction > 0 && realLatestEnd && s.Window.Latest && s.Window.EndLoaded {
		s.Following = true
	}
	if !boundary || s.Loading {
		return HistoryRequest{}, false
	}
	if direction < 0 && s.Window.Before != "" {
		return s.begin(HistoryBefore, s.Window.Before, "")
	}
	if direction > 0 && s.Window.After != "" {
		return s.begin(HistoryAfter, s.Window.After, "")
	}
	return HistoryRequest{}, false
}

// Pause cancels only latest/process chasing; adjacent reads may still complete
// under the captured anchor. It does not change the authoritative read fact.
func (s *MessageHistoryState) Pause() {
	s.Following = false
	s.chasing = false
	s.processes = nil
	s.processPending = HistoryRequest{}
	if s.Loading && (s.pending.Kind == HistoryLatest || s.pending.Kind == HistoryLocate) {
		s.Loading = false
		s.pending = HistoryRequest{}
	}
}

// Latest is an action, never a toggle. A prepared true-latest window scrolls
// directly without another navigation request. Host restoration limits only
// explicit navigations to at most three target rounds, never deletes history.
func (s *MessageHistoryState) Latest() (HistoryRequest, bool) {
	clearReadAnchor(&s.Scroll)
	s.CloseRequests()
	if s.Window.Latest && s.Window.EndLoaded {
		s.Following = true
		s.Scroll.Y = math.MaxFloat32
		return HistoryRequest{}, false
	}
	s.Following = true
	return s.begin(HistoryLatest, "", "")
}
func (s *MessageHistoryState) Locate(round string) (HistoryRequest, bool) {
	s.CloseRequests()
	s.Following = false
	return s.begin(HistoryLocate, "", round)
}

// Accept rejects late identity/selection generations; failure leaves old body,
// window and anchor untouched. Host replaces only a contiguous loaded window.
func (s *MessageHistoryState) Accept(r HistoryRequest, v HistoryResult, failure string) bool {
	if !s.Loading || r != s.pending || r.Ref != s.Ref {
		return false
	}
	s.Loading = false
	s.pending = HistoryRequest{}
	s.Failure = failure
	if failure != "" {
		s.failedRequest = r
		return true
	}
	s.Window = v.Window
	if r.Kind == HistoryLatest {
		s.Following = true
		s.Scroll.Y = math.MaxFloat32
	} else {
		s.Anchor = v.ResultAnchor
	}
	return true
}
func (s *MessageHistoryState) CloseRequests() {
	s.generation++
	s.Loading = false
	s.pending = HistoryRequest{}
	s.failedRequest = HistoryRequest{}
	s.chasing = false
	s.processPending = HistoryRequest{}
	s.processes = nil
}

// SetProcessCursors starts latest-three-round directory continuation from a host
// event, including already completed rounds. The host gives original continuation
// cursors in order; no 50-item ceiling or dependence on the next text output.
func (s *MessageHistoryState) SetProcessCursors(rounds, cursors []string) {
	s.processes = nil
	s.processPending = HistoryRequest{}
	if !s.Following {
		return
	}
	start := max(0, len(rounds)-3)
	for i := start; i < len(rounds) && i < len(cursors); i++ {
		if cursors[i] != "" {
			s.processes = append(s.processes, historyProcessCursor{rounds[i], cursors[i]})
		}
	}
	s.chasing = len(s.processes) > 0
}
func (s *MessageHistoryState) NextProcessRead() (HistoryRequest, bool) {
	if !s.chasing || !s.Following || len(s.processes) == 0 || s.processPending.Generation != 0 {
		return HistoryRequest{}, false
	}
	s.generation++
	p := s.processes[0]
	s.processPending = HistoryRequest{Ref: s.Ref, Generation: s.generation, Kind: HistoryProcesses, Cursor: p.Cursor, Round: p.Round}
	return s.processPending, true
}

// AcceptProcess returns acceptance only; the caller immediately asks NextProcessRead
// on this receipt event, outside rendering, until the original cursor is complete.
// Failure leaves the cursor available for an explicit retry and stops auto chasing.
func (s *MessageHistoryState) AcceptProcess(r HistoryRequest, next, failure string) bool {
	if r.Generation == 0 || r != s.processPending || r.Ref != s.Ref || !s.Following {
		return false
	}
	s.processPending = HistoryRequest{}
	if failure != "" {
		s.Failure = failure
		s.chasing = false
		return true
	}
	if next == "" {
		s.processes = s.processes[1:]
	} else {
		s.processes[0].Cursor = next
	}
	s.chasing = len(s.processes) > 0
	return true
}
func (s *MessageHistoryState) RetryProcesses() {
	if s.Following && len(s.processes) > 0 {
		s.chasing = true
		s.Failure = ""
	}
}

// VisibleLatest emits an intent only with actual visible original latest reply.
// Host confirms shared read state; entering/fetching/statistics never call this.
func (s *MessageHistoryState) VisibleLatest(originalReply string, visible bool, emit func(MessageFlowRef, string)) {
	if visible && originalReply != "" && s.Window.Latest && s.Window.EndLoaded && emit != nil {
		emit(s.Ref, originalReply)
	}
}

// LatestButton belongs at the far right of the fixed above-input tool group,
// even when the input is collapsed/read-only. Bindings come from the host; nil
// binding defaults to Alt+End. Theme tint and border preserve identical geometry.
type LatestBinding struct {
	Mods  ui.Modifiers
	Key   ui.Key
	Label string
}

func LatestButton(c *ui.Context, s *MessageHistoryState, binding *LatestBinding, request func(HistoryRequest)) ui.Element {
	b := LatestBinding{Mods: ui.Alt, Key: ui.KeyEnd, Label: "Alt+End"}
	if binding != nil {
		b = *binding
	}
	activate := func() {
		if r, ok := s.Latest(); ok && request != nil {
			request(r)
		}
	}
	c.OnWindowShortcut(b.Mods, b.Key, activate)
	e := StyleButton(c, ui.Button(c, "↓"), ButtonStyle{Variant: Quiet, Size: Small}).Label("回到最新 · " + b.Label).Tooltip("回到最新 · " + b.Label).OnClick(activate)
	if s.Following {
		e.Background(c.Theme().Accent.Alpha(.08)).Border(1, c.Theme().Accent.Alpha(.3))
	}
	return e
}

// MessageHistoryPane retains the single native scroll and shared multi-message
// selection. It does not infer user intent from arbitrary layout changes. Feed
// real main-reader motion into Read from the host's routed input adapter.
func MessageHistoryPane(c *ui.Context, s *MessageHistoryState, body func()) ui.Element {
	if s.Following {
		clearReadAnchor(&s.Scroll)
		s.Scroll.Y = math.MaxFloat32
	}
	return ui.Scroll(c).TrackScroll(&s.Scroll).FillWidth().Grow(1).MinHeight(0).Children(func() { ui.Column(c).FillWidth().MinWidth(0).Selectable().Children(body) })
}

// RestoreAnchor applies the difference measured by the host after layout to the
// original first-visible ID. No match means the target is not loaded yet, not
// permission to jump to a nearby row. Call once per accepted layout revision.
// It never dispatches page reads or resumes following.
func (s *MessageHistoryState) RestoreAnchor(id string, measuredOffset float32) bool {
	if s.Following || id == "" || id != s.Anchor.ID {
		return false
	}
	s.Scroll.Y += measuredOffset - s.Anchor.Offset
	return true
}

// Retry repeats only the failed read, with a fresh local generation. It never
// retries native execution, and keeps the original cursor/round/anchor.
func (s *MessageHistoryState) Retry() (HistoryRequest, bool) {
	r := s.failedRequest
	if r.Generation == 0 || r.Ref != s.Ref || s.Loading {
		return HistoryRequest{}, false
	}
	s.failedRequest = HistoryRequest{}
	return s.begin(r.Kind, r.Cursor, r.Round)
}
