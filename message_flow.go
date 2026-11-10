package mila

import (
	"fmt"
	"math"
	"strings"
	"time"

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

func (p ProcessPhase) ended() bool { return p >= ProcessSucceeded && p <= ProcessCancelled }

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

func NewMessageFlow(ref MessageFlowRef) *MessageFlowState {
	return &MessageFlowState{Ref: ref, Mode: MessageThinking, records: map[string]*messageRecordUI{}, groups: map[string]*messageGroupUI{}}
}
func messageFlowKey(round, key string) string { return fmt.Sprintf("%d:%s%s", len(round), round, key) }

// Sync rejects other source/window lineages and preserves manual disclosure.
// The host merges partial ranges before passing an ordered replacement snapshot.
func (s *MessageFlowState) Sync(ref MessageFlowRef, rounds []MessageRound) bool {
	if ref != s.Ref {
		return false
	}
	roundIDs := map[string]bool{}
	for _, r := range rounds {
		if r.ID == "" || roundIDs[r.ID] {
			return false
		}
		roundIDs[r.ID] = true
		keys := map[string]bool{}
		for _, p := range r.Records {
			if p.Key == "" || keys[p.Key] {
				return false
			}
			keys[p.Key] = true
			if p.Activity != nil && (p.Activity.Ref.Session != ref.Session || p.Activity.Ref.Turn != r.ID || p.Activity.Ref.Window != ref.Window) {
				return false
			}
		}
	}
	for _, r := range rounds {
		for _, p := range r.Records {
			key := messageFlowKey(r.ID, p.Key)
			if s.records[key] == nil {
				reader := &messageRecordUI{markdown: ReadingMarkdown()}
				reader.markdown.ShareSelection = true
				s.records[key] = reader
				s.defaultOpen(p)
			}
		}
	}
	s.Rounds = rounds
	s.updateGroups()
	s.cancelHiddenReads()
	return true
}
func (s *MessageFlowState) defaultOpen(p MessageRecord) {
	if p.Activity == nil {
		return
	}
	open := s.Mode == MessageVerbose || (s.Mode == MessageThinking && p.ActivityOptions.PublicSummary)
	p.Activity.Open = open
	if !open && p.Activity.Loading {
		p.Activity.Close()
	}
}

// SetMode explicitly reapplies defaults. Later Sync/terminal events do not.
func (s *MessageFlowState) SetMode(mode MessageMode) {
	if s.Mode == mode {
		return
	}
	s.Mode = mode
	for _, r := range s.Rounds {
		for _, p := range r.Records {
			s.defaultOpen(p)
		}
	}
}
func (s *MessageFlowState) SetFold(fold ProcessFold) {
	s.Fold = fold
	s.updateGroups()
	s.cancelHiddenReads()
}

// Segments are derived from original boundaries; the first process key remains
// stable when a later page extends the same segment.
type messageSegment struct {
	start, end int
	key        string
	bodyAfter  bool
}

func messageSegments(r MessageRound) []messageSegment {
	var out []messageSegment
	start := -1
	flush := func(end int, body bool) {
		if start >= 0 {
			out = append(out, messageSegment{start, end, messageFlowKey(r.ID, r.Records[start].Key), body})
			start = -1
		}
	}
	for i, p := range r.Records {
		if p.Kind == MessageProcess {
			if start < 0 {
				start = i
			}
			continue
		}
		if p.Kind == MessageManagement || ((p.Kind == MessageAssistant || p.Kind == MessageUser) && strings.TrimSpace(p.Text) == "") {
			continue
		}
		flush(i, p.Kind == MessageAssistant && strings.TrimSpace(p.Text) != "")
	}
	flush(len(r.Records), false)
	lastBody := -1
	for i, p := range r.Records {
		if p.Kind == MessageAssistant && strings.TrimSpace(p.Text) != "" {
			lastBody = i
		}
	}
	for i := range out {
		out[i].bodyAfter = out[i].bodyAfter || out[i].end <= lastBody || (r.Terminal && !r.Live)
	}
	return out
}
func (s *MessageFlowState) updateGroups() {
	for _, g := range s.groups {
		g.Animate = false
	}
	for _, r := range s.Rounds {
		for _, seg := range messageSegments(r) {
			g := s.groups[seg.key]
			if g == nil {
				g = &messageGroupUI{}
				s.groups[seg.key] = g
			}
			active := 0
			for _, p := range r.Records[seg.start:seg.end] {
				if p.Kind == MessageProcess && !p.Phase.ended() {
					active++
				}
			}
			if r.Live && !r.Terminal && seg.end == len(r.Records) {
				g.Peak = max(g.Peak, active, 1)
			} else {
				g.Peak = 0
			}
		}
	}
}
func (s *MessageFlowState) grouped(p MessageRecord, seg messageSegment) bool {
	return p.Kind == MessageProcess && p.Phase.ended() && (s.Fold == ProcessOnFinish || (s.Fold == ProcessOnBody && seg.bodyAfter))
}

// Close invalidates outstanding detail reads, without stopping host execution.
func (s *MessageFlowState) Close() {
	for _, r := range s.Rounds {
		for _, p := range r.Records {
			if p.Activity != nil {
				p.Activity.Close()
			}
		}
		if r.Error != nil {
			r.Error.Close()
		}
	}
}

// Forget releases readers only for host-confirmed permanent record removal.
func (s *MessageFlowState) Forget(round, key string) { delete(s.records, messageFlowKey(round, key)) }

// MessageFlow builds the same keyed subtree in all modes and fold strategies.
// It owns no scroll; wrap it in the single history reader. BodyRenderer is an
// optional same-key renderer seam for the shared precise-tail renderer. nil uses
// immediate native Markdown, without claiming streaming motion conformance.
type MessageFlowOptions struct {
	BodyRenderer func(*ui.Context, MessageRecord, *markdown.Options)
	ReduceMotion bool
	// ViewportHeight is the committed height of the containing clipped reader,
	// in DIPs. Unknown or nonfinite measurements disable group motion.
	ViewportHeight float32
	Availability   CollectionStatus
	Retry          func()
}

func MessageFlow(c *ui.Context, s *MessageFlowState, o MessageFlowOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceSection).Children(func() {
		if len(s.Rounds) == 0 {
			ui.Column(c).FillWidth().MinHeight(180).Center().Gap(SpaceControl).Children(func() {
				CollectionNotice(c, o.Availability)
				if o.Retry != nil && o.Availability.Error != "" {
					StyleButton(c, ui.Button(c, "重试读取正文"), ButtonStyle{Variant: Quiet}).OnClick(o.Retry)
				}
			})
		}
		for _, r := range s.Rounds {
			c.Key(r.ID)
			ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
				if r.Chapter != "" {
					ui.Text(c, r.Chapter).FontWeight(600).TextColor(c.Theme().Accent)
				}
				signed := false
				segments := messageSegments(r)
				segmentAt := map[int]messageSegment{}
				for _, seg := range segments {
					segmentAt[seg.start] = seg
				}
				for i := 0; i < len(r.Records); {
					p := r.Records[i]
					if !signed && ((p.Kind == MessageAssistant && strings.TrimSpace(p.Text) != "") || p.Kind == MessageProcess) {
						c.Key("signature")
						ui.Text(c, strings.TrimSpace(r.Program+" · "+r.Agent)).FontSize(FontCaption).FontWeight(600)
						signed = true
					}
					if seg, ok := segmentAt[i]; ok {
						s.segmentView(c, r, seg, o)
						i = seg.end
						continue
					}
					s.recordView(c, r.ID, p, false, o)
					i++
				}
				if r.Range != "" {
					ui.Text(c, r.Range).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
				}
				if r.Continue != nil {
					StyleButton(c, ui.Button(c, "继续读取本轮"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(r.Continue)
				}
				if r.EndLoaded {
					if r.Terminal && r.Error != nil && r.Error.Ref.Session == s.Ref.Session && r.Error.Ref.Window == s.Ref.Window && r.Error.Ref.Round == r.ID {
						c.Key("terminal-error")
						RoundErrorCard(c, r.Error, r.ErrorOptions)
					}
					if r.Terminal && r.Metrics != nil && r.Metrics.Snapshot.Ref.Session == s.Ref.Session && r.Metrics.Snapshot.Ref.Window == s.Ref.Window && r.Metrics.Snapshot.Ref.Round == r.ID {
						c.Key("footer")
						m := *r.Metrics
						m.Actions = r.EndActions
						RoundMetrics(c, m)
					} else if r.Terminal && r.EndActions != nil {
						ActionGroup(c).Children(r.EndActions)
					}
				}
			})
		}
	})
}
func (s *MessageFlowState) segmentView(c *ui.Context, r MessageRound, seg messageSegment, o MessageFlowOptions) {
	g := s.groups[seg.key]
	if g == nil {
		return
	}
	ended, anomalies, active := 0, 0, 0
	for _, p := range r.Records[seg.start:seg.end] {
		if s.grouped(p, seg) {
			ended++
			if p.Phase != ProcessSucceeded {
				anomalies++
			}
		} else if p.Kind == MessageProcess {
			active++
		}
	}
	bounds := g.Handle.Bounds(c)
	viewport := o.ViewportHeight
	if g.Open && bounds.H > 0 {
		g.ExpandedHeight = max(g.ExpandedHeight, bounds.H)
	}
	short := viewport > 0 && !math.IsInf(float64(viewport), 0) && g.ExpandedHeight > 0 && g.ExpandedHeight < viewport && !c.Preferences().ReduceMotion && !o.ReduceMotion
	c.Key(seg.key)
	root := ui.Column(c).Bind(&g.Handle).FillWidth().MinWidth(0).Gap(SpaceInline)
	target := float32(0)
	if g.Open {
		target = 1
	}
	duration := time.Nanosecond
	if g.Animate && short {
		duration = 180 * time.Millisecond
	}
	alpha := root.AnimateTo("manual-fold", target, ui.Animation{Duration: duration, Ease: ui.EaseOut})
	if !g.Animate || !short {
		alpha = target
	}
	root.Children(func() {
		// Header and every record always retain this same parent, even before folding.
		c.Key("group-header")
		ui.Column(c).FillWidth().Hidden(s.Fold == ProcessKeep || (ended == 0 && g.Peak == 0)).Children(func() {
			label := fmt.Sprintf("过程 · 已加载 %d 项", ended+active)
			if anomalies > 0 {
				label += fmt.Sprintf(" · %d 项异常", anomalies)
			}
			arrow := "›"
			if g.Open {
				arrow = "⌄"
			}
			StyleButton(c, ui.Button(c, arrow+" "+label), ButtonStyle{Variant: Quiet, Size: Small}).FillWidth().OnClick(func() { g.Open = !g.Open; g.Manual = true; g.Animate = short; s.cancelHiddenReads() })
		})
		for _, p := range r.Records[seg.start:seg.end] {
			grouped := s.grouped(p, seg)
			if grouped && g.Animate && short {
				s.recordViewMotion(c, r.ID, p, !g.Open, alpha, o)
			} else {
				s.recordView(c, r.ID, p, grouped && !g.Open, o)
			}
		}
		// A compact slot, never the height of hidden expanded details. Released once
		// at the real boundary/round ending; historical ranges have no live reserve.
		if s.Fold != ProcessKeep && !g.Open && g.Peak > active {
			c.Key("compact-reserve")
			ui.Column(c).Height(float32(g.Peak-active) * (Medium.Height() + 2*SpaceControl)).FillWidth()
		}
	})
}
func (s *MessageFlowState) recordView(c *ui.Context, round string, p MessageRecord, hidden bool, o MessageFlowOptions) {
	s.recordViewMotion(c, round, p, hidden, -1, o)
}
func (s *MessageFlowState) recordViewMotion(c *ui.Context, round string, p MessageRecord, hidden bool, alpha float32, o MessageFlowOptions) {
	state := s.records[messageFlowKey(round, p.Key)]
	c.Key(p.Key)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline)
	if state != nil {
		b := state.handle.Bounds(c)
		if alpha < 0 || alpha >= 0.999 {
			if b.H > 0 {
				state.height = b.H
			}
		}
		root.Bind(&state.handle)
	}
	if alpha >= 0 && alpha < 0.999 && state != nil {
		root.Height(state.height * alpha).Clip().Opacity(alpha).Disabled(hidden)
		// Leave native children mounted; explicit close already cancels their reads.
		root.Hidden(alpha <= 0.001 && hidden)
	} else {
		root.Hidden(hidden)
	}
	root.Children(func() {
		switch p.Kind {
		case MessageUser, MessageAssistant:
			if p.Text == "" {
				return
			}
			state := s.records[messageFlowKey(round, p.Key)]
			if state == nil {
				return
			}
			if o.BodyRenderer != nil {
				if o.ReduceMotion {
					// Override presentation evidence on this copy only. The original
					// accepted record still belongs to the host.
					p.Reveal.AppendTail = false
					p.Reveal.Flush = true
				}
				o.BodyRenderer(c, p, &state.markdown)
			} else {
				clearMessageTail(&state.markdown)
				markdown.View(c, p.Text, &state.markdown)
			}
			if p.Copy != nil || p.Fork != nil || p.Revert != nil {
				ActionGroup(c).Children(func() {
					if p.Copy != nil {
						StyleButton(c, ui.Button(c, "复制正文"), ButtonStyle{Variant: Quiet, Size: Small}).KeepFocus().OnClick(p.Copy)
					}
					if p.Fork != nil {
						StyleButton(c, ui.Button(c, "从此分叉"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(p.Fork)
					}
					if p.Revert != nil {
						StyleButton(c, ui.Button(c, "回退至此"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(p.Revert)
					}
				})
			}
		case MessageProcess:
			if p.Activity != nil {
				ActivityCard(c, p.Activity, p.ActivityOptions)
			}
		case MessageMedia:
			if p.Media != nil {
				MediaCard(c, *p.Media)
			}
		case MessageSlot:
			if p.Slot != nil {
				p.Slot(c)
			}
		}
	})
}

// Cancel pending reads on automatic collapse without erasing disclosure or
// loaded content. Reopening can explicitly continue on the original cursor.
func (s *MessageFlowState) cancelHiddenReads() {
	for _, r := range s.Rounds {
		for _, seg := range messageSegments(r) {
			g := s.groups[seg.key]
			if g == nil || g.Open {
				continue
			}
			for _, p := range r.Records[seg.start:seg.end] {
				if s.grouped(p, seg) && p.Activity != nil && p.Activity.Loading {
					open := p.Activity.Open
					p.Activity.Close()
					p.Activity.Open = open
				}
			}
		}
	}
}

// RecordHandle returns the retained original record identity for host geometry.
// It is empty until Sync accepts that exact round/key; it never searches text.
func (s *MessageFlowState) RecordHandle(round, key string) ui.Handle {
	if state := s.records[messageFlowKey(round, key)]; state != nil {
		return state.handle
	}
	return ui.Handle{}
}
