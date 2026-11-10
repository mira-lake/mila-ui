package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"math"
	"strings"
	"time"
)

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
