package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MessageFlowRef identifies one host source in a particular window incarnation.
// Version changes when the host replaces the history lineage, not on append.
type MessageFlowRef struct{ Program, Session, Window, Source, Version string }

// MessageMode is a presentation default, never a model or collection setting.
type MessageMode uint8

const (
	MessageNormal MessageMode = iota
	MessageThinking
	MessageVerbose
)

// ProcessFold is independent of MessageMode.
type ProcessFold uint8

const (
	ProcessKeep ProcessFold = iota
	ProcessOnFinish
	ProcessOnBody
)

// MessageKind describes original records. Only real body/input/media/slot records
// split process segments; empty body and management records never do.
type MessageKind uint8

const (
	MessageManagement MessageKind = iota
	MessageUser
	MessageAssistant
	MessageProcess
	MessageMedia
	MessageSlot
)

// ProcessPhase keeps unknown/waiting/unrecognized outside the ended region.
type ProcessPhase uint8

const (
	ProcessUnknown ProcessPhase = iota
	ProcessRunning
	ProcessWaiting
	ProcessSucceeded
	ProcessFailed
	ProcessInterrupted
	ProcessCancelled
)

// MessageRecord retains original order and presentation identity. Key is assigned
// by the host, including explicit temporary-to-formal handoff. Never derive it
// from text, names, indices or server IDs that change on confirmation.
// Slot composes existing question/approval/elicitation/plan/recap parts in place.
// Activity and Slot state remain owned by the original record's host.
type MessageRecord struct {
	Key, NativeID, Text string
	Kind                MessageKind
	Phase               ProcessPhase
	Activity            *ActivityState
	ActivityOptions     ActivityOptions
	Media               *MediaItem
	Slot                func(*ui.Context)
	Reveal              MessageReveal
	Copy, Fork, Revert  func()
}

// MessageRound contains only the loaded original range. EndLoaded must reflect
// the true ending boundary; a page ending is insufficient. Continue follows the
// host's original content cursor, including inside a folded process segment.
type MessageRound struct {
	ID, Program, Agent, Chapter string
	Records                     []MessageRecord
	EndLoaded, Terminal, Live   bool
	Error                       *RoundErrorState
	ErrorOptions                RoundErrorOptions
	Metrics                     *MetricsOptions
	EndActions                  func()
	Range                       string
	Continue                    func()
}

// MessageReveal is supplied by the host's accepted append event. Historical,
// nonappend revision and stop/flush render immediately. Reduced motion is also
// available from Context.Preferences to a shared BodyRenderer implementation.
type MessageReveal struct {
	AppendTail, Historical, Flush bool
	Revision                      string
}

type messageRecordUI struct {
	markdown markdown.Options
	handle   ui.Handle
	height   float32
}

type messageGroupUI struct {
	Open, Manual, Animate bool
	Peak                  int
	ExpandedHeight        float32
	Handle                ui.Handle
}

// MessageFlowState retains local presentation. Call Sync on accepted host events,
// never to dispatch work from rendering. Retain the same state while hidden.
// On permanent removal Close and release the state and host record callbacks.
type MessageFlowState struct {
	Ref     MessageFlowRef
	Mode    MessageMode
	Fold    ProcessFold
	Rounds  []MessageRound
	records map[string]*messageRecordUI
	groups  map[string]*messageGroupUI
}
