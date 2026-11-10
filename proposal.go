package mila

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// ProposalRef binds a proposal to its original source and window incarnation.
// A new document body requires a new Version and a separately retained state.
type ProposalRef struct{ Program, Session, Window, Source, Version, Request string }

// ProposalDocument is an immutable, already loaded source. Empty Markdown is a
// real empty document; the host supplies availability and errors separately.
type ProposalDocument struct {
	Ref                   ProposalRef
	Title, Markdown, File string
}

// ProposalRange uses UTF-8 byte offsets [Start,End) in the exact source version.
// Quote contains those exact source bytes, including Markdown syntax.
type ProposalRange struct {
	Ref        ProposalRef
	Start, End int
	Quote      string
}

// ProposalAnnotation preserves the user's literal words. IDs are local monotonic
// numbers allocated only when the user explicitly collects a nonblank opinion.
type ProposalAnnotation struct {
	ID      uint64
	Range   ProposalRange
	Opinion string
}

// ProposalIntent keeps execution destination separate from host permissions.
type ProposalIntent uint8

const (
	ProposalModify ProposalIntent = iota + 1
	ProposalReject
	ProposalExecuteCurrent
	ProposalExecuteNew
)

// ProposalSnapshot is detached from editable opinions. The full original body
// accompanies execution in either destination; no permission change is implied.
type ProposalSnapshot struct {
	Document    ProposalDocument
	Action      uint64
	Intent      ProposalIntent
	Annotations []ProposalAnnotation
	Overall     string
}

// ProposalOutcome describes the host's actual delivery evidence.
type ProposalOutcome uint8

const (
	ProposalIdle ProposalOutcome = iota
	ProposalSending
	ProposalFailed
	ProposalUnknown
	ProposalDone
)

// ProposalState belongs to one Ref on the original window UI thread. Retain it
// while hidden; Dispose before releasing a permanently removed object/window.
// Editors and scroll are local; Eligible is authoritative host projection, never
// inferred from drafts or annotation text. Initialize using NewProposalState.
type ProposalState struct {
	document                     ProposalDocument
	Eligible                     bool
	Open, Expanded, Editing, Raw bool
	Overall                      string
	Annotations                  []ProposalAnnotation
	Scroll, RawScroll            ui.ScrollState
	Outcome                      ProposalOutcome
	Detail                       string
	md                           markdown.Options
	serial, nextAnnotation       uint64
	sent                         ProposalSnapshot
	selection                    proposalSelection
	disposed                     bool
}

// NewProposalState initializes one immutable source version outside rendering.
func NewProposalState(d ProposalDocument, eligible bool) *ProposalState {
	return &ProposalState{document: d, Eligible: eligible, md: ReadingMarkdown()}
}

// Document returns the shared immutable source used by the card and reader.
func (s *ProposalState) Document() ProposalDocument { return s.document }

// ValidRange checks exact version, bounds, UTF-8 boundaries and literal bytes.
// It never searches for a quote, so identical repeated text remains distinct.
func (s *ProposalState) ValidRange(r ProposalRange) bool {
	src := s.document.Markdown
	return !s.disposed && r.Ref == s.document.Ref && r.Start >= 0 && r.Start < r.End && r.End <= len(src) && utf8.ValidString(src[:r.Start]) && utf8.ValidString(src[:r.End]) && src[r.Start:r.End] == r.Quote
}

// Collect is the real-selection adapter entry point. Call only on an explicit
// add action after obtaining source offsets from a reader mapping API. It does
// not execute, clear chat input, move panels or infer positions from text.
func (s *ProposalState) Collect(r ProposalRange, opinion string) bool {
	if !s.canDecide() || !s.ValidRange(r) || strings.TrimSpace(opinion) == "" {
		return false
	}
	s.nextAnnotation++
	s.Annotations = append(s.Annotations, ProposalAnnotation{s.nextAnnotation, r, opinion})
	return true
}

// Remove drops only the named local opinion. A reader derives marks from this
// same collection, so removal must remove its corresponding mark as well.
func (s *ProposalState) Remove(id uint64) bool {
	if !s.canDecide() {
		return false
	}
	for i, a := range s.Annotations {
		if a.ID == id {
			s.Annotations = slices.Delete(s.Annotations, i, i+1)
			return true
		}
	}
	return false
}
func (s *ProposalState) canDecide() bool {
	return !s.disposed && s.Eligible && (s.Outcome == ProposalIdle || s.Outcome == ProposalFailed)
}
func proposalClone(p ProposalSnapshot) ProposalSnapshot {
	p.Annotations = slices.Clone(p.Annotations)
	return p
}

// Begin captures one explicit decision; unknown/sending/done cannot resend.
// Failed delivery may be submitted again explicitly with the current opinions.
func (s *ProposalState) Begin(intent ProposalIntent) (ProposalSnapshot, bool) {
	if !s.canDecide() || intent < ProposalModify || intent > ProposalExecuteNew {
		return ProposalSnapshot{}, false
	}
	if intent == ProposalModify && !proposalHasOpinion(s) {
		return ProposalSnapshot{}, false
	}
	s.serial++
	s.sent = proposalClone(ProposalSnapshot{s.document, s.serial, intent, s.Annotations, s.Overall})
	s.Outcome = ProposalSending
	s.Detail = ""
	return proposalClone(s.sent), true
}

// Pending returns the original operation for explicit reconciliation, not retry.
func (s *ProposalState) Pending() ProposalSnapshot { return proposalClone(s.sent) }

// Apply rejects late operations from other sources, versions, windows or actions.
// Invoke through the original Window.Update, never by looking up current selection.
// Unknown may later reconcile to failed or done. Opinions are never cleared.
func (s *ProposalState) Apply(p ProposalSnapshot, outcome ProposalOutcome, detail string) bool {
	if s.disposed || p.Document != s.document || p.Action == 0 || p.Action != s.sent.Action || p.Intent != s.sent.Intent || (s.Outcome != ProposalSending && s.Outcome != ProposalUnknown) || (outcome != ProposalFailed && outcome != ProposalUnknown && outcome != ProposalDone) {
		return false
	}
	s.Outcome = outcome
	s.Detail = detail
	return true
}

// Dispose invalidates pending replies. Closing a panel only changes Open.
func (s *ProposalState) Dispose() { s.disposed = true; s.Eligible = false; s.Open = false }

// ProposalOptions supplies actual host capabilities and original-target intents.
// Nil callbacks omit actions. Permission builds the host's existing permission
// control independently of execution destination. Locate must either position
// the exact version/range or report unavailable; it must never search first text.
type ProposalOptions struct {
	// Capabilities come from the original host request, independently per intent.
	CanModify, CanReject, CanExecuteCurrent, CanExecuteNew bool
	OpenLink                                               func(ProposalDocument, string)
	Source, Availability                                   string
	Submit                                                 func(ProposalSnapshot)
	Check                                                  func(ProposalSnapshot)
	OpenFile                                               func(ProposalDocument)
	Locate                                                 func(ProposalRange)
	Permission                                             func()
}

func proposalAction(c *ui.Context, key, label string, disabled bool, variant Variant, fn func()) ui.Element {
	c.Key(key)
	return StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: variant, Size: Small, Disabled: disabled}).OnClick(fn)
}

// ProposalCard stays at the host's original proposal slot. It and ProposalReader
// consume the same state; opening/editing alone never sends an intent.
func ProposalCard(c *ui.Context, s *ProposalState, o ProposalOptions) ui.Element {
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		ui.Text(c, s.document.Title).FontSize(FontSection).FontWeight(600)
		if o.Source != "" {
			ui.Text(c, o.Source).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		ActionGroup(c).Children(func() {
			proposalAction(c, "proposal-open", "打开方案", false, Quiet, func() { s.Open = true })
			if s.canDecide() && o.Submit != nil {
				if o.CanModify {
					proposalAction(c, "proposal-edit", "修改计划", false, Neutral, func() { s.Editing = !s.Editing })
				}
				if o.CanReject {
					proposalAction(c, "proposal-reject", "暂不采用", false, Neutral, func() { proposalSend(s, o, ProposalReject) })
				}
				if o.CanExecuteCurrent {
					proposalAction(c, "proposal-execute", "开始执行", false, Primary, func() { proposalSend(s, o, ProposalExecuteCurrent) })
				}
				if o.CanExecuteNew {
					c.Key("proposal-execution-menu")
					b := StyleButton(c, ui.Button(c, "执行选项"), ButtonStyle{Variant: Quiet, Size: Small})
					open := ui.Local(b, "open", func() bool { return false })
					b.OnClick(func() { *open = !*open })
					Popover(c, b, open, func() {
						ui.Text(c, "保留当前对话，将完整计划交给新会话。").FontSize(FontCaption)
						proposalAction(c, "proposal-execute-new", "在新会话中执行计划", false, Neutral, func() { *open = false; proposalSend(s, o, ProposalExecuteNew) })
					})
				}
			}
		})
		if !s.Eligible {
			ui.Text(c, "此提案仅供阅读").FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if o.Permission != nil && s.canDecide() {
			o.Permission()
		}
		c.Key("proposal-opinions")
		ui.Column(c).Hidden(!s.Editing).Gap(SpaceControl).FillWidth().MinWidth(0).Children(func() {
			ui.Text(c, "逐段意见与整体补充").FontWeight(600)
			for i := range s.Annotations {
				a := &s.Annotations[i]
				c.Key(a.ID)
				row := ui.Column(c).Gap(SpaceInline).FillWidth().MinWidth(0)
				if s.selection.active == a.ID {
					row.ScrollIntoView()
					s.selection.active = 0
				}
				row.Children(func() {
					if nativeSelectionAvailable {
						ui.ButtonBase(c).FillWidth().MinWidth(0).Justify(ui.Start).Label("定位原文 " + proposalNumber(a.ID)).Children(func() {
							ui.Text(c, proposalNumber(a.ID)+" · "+a.Range.Quote).TextColor(c.Theme().TextMuted)
						}).OnClick(func() { s.locateAnnotation(a.Range) })
					} else {
						ui.Text(c, a.Range.Quote).Selectable().TextColor(c.Theme().TextMuted)
					}
					errorText := ""
					if s.canDecide() && strings.TrimSpace(a.Opinion) == "" {
						errorText = "请填写意见，或移除此批注。"
					}
					c.Key("annotation-field")
					SettingRow(c, FieldOptions{Label: "批注意见 " + proposalNumber(a.ID), FullWidth: true, Error: errorText}, func() ui.Element {
						c.Key("opinion")
						return StyleInput(c, ui.TextArea(c, &a.Opinion)).Height(88).ReadOnly(!s.canDecide())
					})
					ActionGroup(c).Children(func() {
						if nativeSelectionAvailable || o.Locate != nil {
							r := a.Range
							proposalAction(c, "locate", "定位原文", !s.ValidRange(r), Quiet, func() {
								s.locateAnnotation(r)
								if o.Locate != nil {
									o.Locate(r)
								}
							})
						}
						id := a.ID
						proposalAction(c, "remove", "移除批注", !s.canDecide(), Quiet, func() { s.Remove(id) })
					})
				})
			}
			c.Key("overall-field")
			SettingRow(c, FieldOptions{Label: "整体补充", FullWidth: true}, func() ui.Element {
				c.Key("overall")
				return StyleInput(c, ui.TextArea(c, &s.Overall)).Height(100).ReadOnly(!s.canDecide())
			})
			if s.canDecide() && o.CanModify && o.Submit != nil {
				proposalAction(c, "proposal-submit", "提交修改", !proposalHasOpinion(s), Primary, func() { proposalSend(s, o, ProposalModify) })
			}
		})
		switch s.Outcome {
		case ProposalSending:
			ui.Text(c, "正在提交").FontSize(FontCaption)
		case ProposalUnknown:
			ui.Text(c, "提交结果未知").TextColor(c.Theme().Warning)
			if o.Check != nil {
				proposalAction(c, "proposal-check", "核对原操作", false, Neutral, func() { o.Check(s.Pending()) })
			}
		case ProposalFailed:
			ui.Text(c, "提交失败 · 意见已保留").TextColor(c.Theme().Danger)
		case ProposalDone:
			ui.Text(c, "已确认处理").FontSize(FontCaption)
		}
		if s.Detail != "" {
			ui.Text(c, s.Detail).Selectable().FontSize(FontCaption)
		}
	})
}
func proposalHasOpinion(s *ProposalState) bool {
	nonblank := strings.TrimSpace(s.Overall) != ""
	for _, a := range s.Annotations {
		if !s.ValidRange(a.Range) || strings.TrimSpace(a.Opinion) == "" {
			return false
		}
		nonblank = true
	}
	return nonblank
}
func proposalSend(s *ProposalState, o ProposalOptions, i ProposalIntent) {
	if p, ok := s.Begin(i); ok && o.Submit != nil {
		o.Submit(p)
	}
}

// ProposalReader builds an inline C-area panel, not another dialog. The host
// owns single-panel routing/available space and keeps this subtree keyed while
// temporarily hidden. Expanded is a presentation intent for that host layout.
// Retain keyed subtrees while hidden. The explicit mila_enhanced build adds
// native source mapping and selection restoration; ordinary builds keep reading.
func ProposalReader(c *ui.Context, s *ProposalState, o ProposalOptions) ui.Element {
	w, _ := c.Size()
	return ui.Column(c).Fill().MinWidth(0).Children(func() {
		PanelHeader(c, PanelHeaderOptions{Title: s.document.Title, Narrow: w < 720, Expanded: s.Expanded, Expand: func() { s.Expanded = !s.Expanded }, Close: func() { s.Open = false }})
		if o.Availability != "" {
			ui.Text(c, o.Availability).Padding(SpaceControl).TextColor(c.Theme().Warning)
		}
		ActionGroup(c).Padding(SpaceControl).Children(func() {
			proposalAction(c, "proposal-raw", "渲染 / 源码", false, Quiet, func() { s.Raw = !s.Raw })
			if s.document.File != "" && o.OpenFile != nil {
				proposalAction(c, "proposal-file", "打开方案文件", false, Quiet, func() { o.OpenFile(s.document) })
			}
			proposalAction(c, "proposal-reader-edit", "查看意见", false, Quiet, func() { s.Editing = true; s.Open = false })
		})
		proposalRendered(c, s, o)
		c.Key("proposal-source")
		ui.Column(c).Hidden(!s.Raw).FillWidth().MinWidth(0).Children(func() { RawBlock(c, s.document.Markdown, &s.RawScroll, 360) })
	})
}

func proposalNumber(id uint64) string { return "#" + strconv.FormatUint(id, 10) }
