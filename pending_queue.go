package mila

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
)

// PendingRef addresses the original host queue snapshot in one window incarnation.
// Version changes when membership, choices, targets or action capabilities change.
type PendingRef struct{ Program, Session, Window, Source, Version string }

// PendingPart preserves mixed original order. Attachment is an opaque original
// reference, never a file name identity; Text is the exact supplied display text.
type PendingPart struct{ Text, Attachment string }

// PendingEntry retains its submission and presentation identities across handoff.
// Choice is exact caller copy of captured model/thinking/mode/permission values.
type PendingEntry struct {
	ID, Submission, Presentation, Choice string
	Parts                                []PendingPart
}

// PendingPhase is evidence of delivery, separate from receipt and completion copy.
type PendingPhase uint8

const (
	PendingUnsent PendingPhase = iota
	PendingDelivering
	PendingUnknown
	PendingNotSent
	PendingReceived
	PendingTakenOver
	PendingCompleted
)

// PendingAction names UI intent only; the host revalidates before executing.
type PendingAction uint8

const (
	PendingSendNow PendingAction = iota
	PendingWithdraw
	PendingSplit
	PendingMergeNext
	PendingRetry
	PendingResend
	PendingCheck
	PendingPause
	PendingResume
)

// PendingGroup is an immutable caller projection. Action != "" marks an
// independent queued action, with no message send-now or member editing controls.
// Direct failures remain visible but do not count as future queued rounds.
// Capabilities must describe confirmed current conditions, not optimistic guesses.
type PendingGroup struct {
	ID, Title, Action, Target, Status, Receipt, Completion, Failure                string
	Phase                                                                          PendingPhase
	Direct                                                                         bool
	Entries                                                                        []PendingEntry
	CanSendNow, CanWithdraw, CanSplit, CanMergeNext, CanRetry, CanResend, CanCheck bool
}

// PendingIntent contains a detached original snapshot. Withdraw replaces the
// original session's entire current body AND attachments without checking draft
// emptiness, upload or save success. Send/retry never edits the current draft.
// Split uses Entry as the first member of the new following group. MergeNext
// includes the adjacent Next snapshot; the host alone determines compatibility.
type PendingIntent struct {
	Ref         PendingRef
	Action      PendingAction
	Group, Next PendingGroup
	Entry       string
}

// PendingQueueState owns disclosure and bounded scrolling, not queue execution.
// Keep it per original queue/window while hidden; release on permanent disposal.
type PendingQueueState struct {
	Open    bool
	Scroll  ui.ScrollState
	readers map[pendingReaderKey]*ui.ScrollState
}

// PendingQueueOptions supplies ordered groups and independent truthful facts.
// Reserve a fixed input-above slot in the host, independent of Working geometry.
type PendingQueueOptions struct {
	Ref                 PendingRef
	Groups              []PendingGroup
	Status              string
	CanPause, CanResume bool
	Intent              func(PendingIntent)
}

func pendingClone(g PendingGroup) PendingGroup {
	g.Entries = slices.Clone(g.Entries)
	for i := range g.Entries {
		g.Entries[i].Parts = slices.Clone(g.Entries[i].Parts)
	}
	return g
}

// PendingCounts returns future ordinary groups, independent actions and original
// message entries separately. Retained direct failures are excluded from rounds.
func PendingCounts(groups []PendingGroup) (rounds, actions, entries int) {
	for _, g := range groups {
		entries += len(g.Entries)
		if g.Action != "" {
			actions++
		} else if !g.Direct {
			rounds++
		}
	}
	return
}

// PendingQueueSlotHeight reserves two compact control rows without moving Working.
const PendingQueueSlotHeight float32 = 112

// PendingQueue renders a fixed-slot summary and optional internally scrolling
// list. An empty closed queue has no focusable controls; an already open empty
// list retains its close control. The component never merges or replays inputs.
func PendingQueue(c *ui.Context, s *PendingQueueState, o PendingQueueOptions) ui.Element {
	if len(o.Groups) == 0 && !s.Open {
		return ui.Column(c).FillWidth().Height(PendingQueueSlotHeight)
	}
	rounds, actions, entries := PendingCounts(o.Groups)
	emit := func(a PendingAction, g, next PendingGroup, entry string) {
		if o.Intent != nil {
			o.Intent(PendingIntent{o.Ref, a, pendingClone(g), pendingClone(next), entry})
		}
	}
	return InfoCard(c).FillWidth().MinWidth(0).Height(PendingQueueSlotHeight).Children(func() {
		var anchor ui.Element
		ActionGroup(c).FillWidth().Gap(SpaceInline).Children(func() {
			anchor = StyleButton(c, ui.Button(c, fmt.Sprintf("输入编排 · %d组 · %d动作 · %d条", rounds, actions, entries)), ButtonStyle{Variant: Quiet}).OnClick(func() { s.Open = !s.Open })
			ui.Text(c, o.Status).FontSize(FontCaption)
			if s.Open {
				StyleButton(c, ui.Button(c, "收起编排"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { s.Open = false })
			}
			if o.CanPause {
				StyleButton(c, ui.Button(c, "暂停待发"), ButtonStyle{Variant: Quiet, Size: Small, Disabled: o.Intent == nil}).OnClick(func() { emit(PendingPause, PendingGroup{}, PendingGroup{}, "") })
			}
			if o.CanResume {
				StyleButton(c, ui.Button(c, "恢复待发"), ButtonStyle{Variant: Quiet, Size: Small, Disabled: o.Intent == nil}).OnClick(func() { emit(PendingResume, PendingGroup{}, PendingGroup{}, "") })
			}
		})
		c.Key("pending-list")
		Popover(c, anchor, &s.Open, func() {
			StyleButton(c, ui.Button(c, "关闭编排列表"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { s.Open = false })
			ui.Scroll(c).TrackScroll(&s.Scroll).FillWidth().MaxHeight(320).Children(func() {
				ui.Column(c).FillWidth().Gap(SpaceControl).Children(func() {
					if len(o.Groups) == 0 {
						ui.Text(c, "暂无待发内容")
					}
					for i, g := range o.Groups {
						c.Key(g.ID)
						ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
							ui.Text(c, g.Title).FontWeight(600)
							if g.Action != "" {
								ui.Text(c, g.Action).Selectable()
							}
							for _, fact := range []string{g.Status, g.Target, g.Receipt, g.Completion, g.Failure} {
								if fact != "" {
									ui.Text(c, fact).Selectable().FontSize(FontCaption)
								}
							}
							var next PendingGroup
							if i+1 < len(o.Groups) {
								next = o.Groups[i+1]
							}
							button := func(label string, a PendingAction, entry string, available bool) {
								if available && o.Intent != nil {
									c.Key(fmt.Sprintf("%d/%s", a, entry))
									StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { emit(a, g, next, entry) })
								}
							}
							ordinary := g.Action == ""
							unsent := g.Phase == PendingUnsent
							notSent := unsent || g.Phase == PendingNotSent
							ActionGroup(c).Gap(SpaceInline).Children(func() {
								button("立即发送整组", PendingSendNow, "", ordinary && unsent && g.CanSendNow)
								button("重试原组", PendingRetry, "", g.Phase == PendingNotSent && g.CanRetry)
								button("重新发送这一组", PendingResend, "", ordinary && g.Phase == PendingNotSent && g.CanResend)
								button("核对原提交", PendingCheck, "", g.Phase == PendingUnknown && g.CanCheck)
								button("与下一组合为一轮", PendingMergeNext, "", ordinary && unsent && g.CanMergeNext && next.ID != "" && next.Action == "" && next.Phase == PendingUnsent)
							})
							for j, e := range g.Entries {
								c.Key(e.ID)
								ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(func() {
									ui.Text(c, e.Choice).FontSize(FontCaption).Selectable()
									if s.readers == nil {
										s.readers = map[pendingReaderKey]*ui.ScrollState{}
									}
									for k, p := range e.Parts {
										c.Key(k)
										key := pendingReaderKey{g.ID, e.ID, k}
										if s.readers[key] == nil {
											s.readers[key] = &ui.ScrollState{}
										}
										if p.Attachment != "" {
											ui.Text(c, p.Text).Selectable().FontSize(FontCaption)
										} else {
											RawBlock(c, p.Text, s.readers[key], activityRawHeight(p.Text))
										}
									}
									ActionGroup(c).Gap(SpaceInline).Children(func() {
										button("撤回编辑此条", PendingWithdraw, e.ID, ordinary && notSent && g.CanWithdraw)
										button("从此条分开执行", PendingSplit, e.ID, ordinary && unsent && g.CanSplit && j > 0)
									})
								})
							}
						})
					}
				})
			})
		})
	})
}

type pendingReaderKey struct {
	Group, Entry string
	Part         int
}

// PendingEntryID identifies a permanently removed original entry.
type PendingEntryID struct{ Group, Entry string }

// ForgetEntries releases readers after authoritative permanent entry removal.
// Do not call for hiding, filtering or temporary absent reading windows.
func (s *PendingQueueState) ForgetEntries(ids ...PendingEntryID) {
	for key := range s.readers {
		for _, id := range ids {
			if key.Group == id.Group && key.Entry == id.Entry {
				delete(s.readers, key)
			}
		}
	}
}
