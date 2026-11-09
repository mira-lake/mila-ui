package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"strings"
)

// SidechatRef identifies an independent native sidechat/window incarnation.
type SidechatRef struct{ Program, Session, Sidechat, Window, Source, Version string }

// SidechatAttachment is an ordered reference only; the host owns upload bytes.
type SidechatAttachment struct{ ID, Name, Status string }
type SidechatDraft struct {
	Body        string
	Attachments []SidechatAttachment
}

// SidechatSend is detached from the editable draft at explicit send.
type SidechatSend struct {
	Ref         SidechatRef
	Request     uint64
	Body        string
	Attachments []SidechatAttachment
}
type SidechatMessage struct{ ID, Role, Body, Status string }

// SidechatOptions keeps native variant, source snapshot and independent lifecycle
// facts as host copy. Pending questions/approvals use the accepted parts in Pending.
type SidechatOptions struct {
	Ref                                       SidechatRef
	Title, Variant, SourceSnapshot, Lifecycle string
	Messages                                  []SidechatMessage
	CanSend, CanAttach                        bool
	Send                                      func(SidechatSend)
	Check                                     func(SidechatSend)
	Attach                                    func(SidechatRef)
	RemoveAttachment                          func(SidechatRef, string)
	Close, New, Disconnect, End               func(SidechatRef)
	Pending                                   func(*ui.Context)
}

// SidechatState keeps one draft, immutable pending send and local readers.
// Hiding/closing presentation does not destroy it or stop any session.
type SidechatState struct {
	Ref                         SidechatRef
	Draft                       SidechatDraft
	Expanded                    bool
	Feedback                    string
	Scroll                      ui.ScrollState
	pending                     SidechatSend
	serial                      uint64
	disposed                    bool
	readers                     map[string]*markdown.Options
	input                       ui.Handle
	draftEpoch, builtDraftEpoch uint64
}

func NewSidechatState(ref SidechatRef) *SidechatState {
	return &SidechatState{Ref: ref, readers: make(map[string]*markdown.Options)}
}
func (s *SidechatState) BeginSend() (SidechatSend, bool) {
	if s.disposed || s.pending.Request != 0 || s.Ref.Window == "" || strings.TrimSpace(s.Draft.Body) == "" && len(s.Draft.Attachments) == 0 {
		return SidechatSend{}, false
	}
	s.serial++
	s.pending = SidechatSend{s.Ref, s.serial, s.Draft.Body, append([]SidechatAttachment(nil), s.Draft.Attachments...)}
	s.Draft = SidechatDraft{}
	s.draftEpoch++
	s.Feedback = "等待发送确认"
	out := s.pending
	out.Attachments = append([]SidechatAttachment(nil), out.Attachments...)
	return out, true
}

// Resolve accepts only the original request/window. Unknown blocks resending.
// Explicit failure directly restores the original frozen input, replacing the
// current draft as required by the shared input contract. Success never clears newer typing.
func (s *SidechatState) Resolve(i SidechatSend, unknown bool, failure string) bool {
	if s.disposed || i.Ref != s.Ref || i.Ref != s.pending.Ref || i.Request == 0 || i.Request != s.pending.Request {
		return false
	}
	if unknown {
		s.Feedback = "发送结果未知，请核对原提交"
		return true
	}
	if failure != "" {
		s.Draft = SidechatDraft{s.pending.Body, append([]SidechatAttachment(nil), s.pending.Attachments...)}
		s.draftEpoch++
	}
	s.pending = SidechatSend{}
	s.Feedback = failure
	return true
}
func (s *SidechatState) Dispose() { s.disposed = true; s.pending = SidechatSend{}; s.readers = nil }

// ForgetMessages releases only authoritatively removed message readers; filtering
// or temporarily hidden history is not permanent removal.
func (s *SidechatState) ForgetMessages(ids []string) {
	for _, id := range ids {
		delete(s.readers, id)
	}
}

// SidechatPanel uses native input and common header/readers. Parent controls its
// geometry and visibility; Expanded requests full available space from that parent.
func SidechatPanel(c *ui.Context, s *SidechatState, o SidechatOptions) ui.Element {
	if s == nil || s.disposed || s.Ref != o.Ref {
		return ui.Element{}
	}
	return ui.Column(c).Fill().MinWidth(0).Children(func() {
		w, _ := c.Size()
		PanelHeader(c, PanelHeaderOptions{Title: o.Title, Status: o.Variant, Narrow: w < 720, Expanded: s.Expanded, Expand: func() { s.Expanded = !s.Expanded }, Close: func() {
			if o.Close != nil {
				o.Close(o.Ref)
			}
		}})
		c.Key("sidechat-reading")
		ui.Scroll(c).Grow(1).MinHeight(0).TrackScroll(&s.Scroll).Padding(SpaceControl).Gap(SpaceSection).Children(func() {
			ui.Text(c, o.SourceSnapshot).FontSize(FontCaption).Selectable()
			ui.Text(c, o.Lifecycle).FontSize(FontCaption).Role(ui.RoleStatus)
			if len(o.Messages) == 0 {
				ui.Text(c, "开始一个支线讨论").TextColor(c.Theme().TextMuted)
			}
			for _, m := range o.Messages {
				c.Key(m.ID)
				ui.Column(c).Gap(SpaceInline).Children(func() {
					ui.Text(c, m.Role).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
					reader := s.readers[m.ID]
					if reader == nil {
						v := ReadingMarkdown()
						reader = &v
						s.readers[m.ID] = reader
					}
					markdown.View(c, m.Body, reader)
					if m.Status != "" {
						ui.Text(c, m.Status).FontSize(FontCaption)
					}
				})
			}
			if o.Pending != nil {
				o.Pending(c)
			}
		})
		ui.Column(c).Shrink(0).Padding(SpaceControl).Gap(SpaceInline).Children(func() {
			for _, a := range s.Draft.Attachments {
				c.Key(a.ID)
				ui.Row(c).Gap(SpaceInline).Children(func() {
					ui.Text(c, a.Name+" · "+a.Status).Grow(1).MinWidth(0)
					if o.RemoveAttachment != nil {
						StyleButton(c, ui.Button(c, "移除附件"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { o.RemoveAttachment(o.Ref, a.ID) })
					}
				})
			}
			preserveFocus := s.builtDraftEpoch != s.draftEpoch && s.input.Focused(c)
			s.builtDraftEpoch = s.draftEpoch
			// An explicit clear/replacement resets native undo even if text is
			// unchanged, such as sending only attachments after deleting text.
			c.Key(struct {
				Kind  string
				Epoch uint64
			}{"sidechat-editor", s.draftEpoch})
			ui.Column(c).FillWidth().MinWidth(0).Children(func() {
				c.Key("sidechat-input")
				StyleInput(c, ui.TextArea(c, &s.Draft.Body)).Bind(&s.input).Height(100).Label("侧聊输入").Description("Enter 换行，Ctrl / ⌘ + Enter 发送侧聊").ReadOnly(!o.CanSend).OnShortcut(ui.Cmd, ui.KeyEnter, func() {
					if o.CanSend && o.Send != nil {
						if i, ok := s.BeginSend(); ok {
							s.input.Focus(c)
							o.Send(i)
						}
					}
				})
			})
			if preserveFocus {
				s.input.Focus(c)
			}
			if s.Feedback != "" {
				ui.Text(c, s.Feedback).FontSize(FontCaption).Role(ui.RoleStatus)
			}
			ActionGroup(c).Children(func() {
				if o.CanAttach && o.Attach != nil {
					c.Key("sidechat-attach")
					StyleButton(c, ui.Button(c, "附加文件"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { o.Attach(o.Ref) })
				}
				c.Key("sidechat-send")
				StyleButton(c, ui.Button(c, "发送侧聊"), ButtonStyle{Variant: Primary, Size: Small, Disabled: !o.CanSend || o.Send == nil || s.pending.Request != 0}).OnClick(func() {
					if i, ok := s.BeginSend(); ok {
						s.input.Focus(c)
						o.Send(i)
					}
				})
				if s.pending.Request != 0 && o.Check != nil {
					c.Key("sidechat-check")
					StyleButton(c, ui.Button(c, "核对原提交"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() {
						i := s.pending
						i.Attachments = append([]SidechatAttachment(nil), i.Attachments...)
						o.Check(i)
					})
				}
				for _, a := range []struct {
					label string
					fn    func(SidechatRef)
				}{{"新开侧聊", o.New}, {"断开观察", o.Disconnect}, {"结束侧聊执行", o.End}} {
					if a.fn != nil {
						c.Key(a.label)
						StyleButton(c, ui.Button(c, a.label), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { a.fn(o.Ref) })
					}
				}
			})
		})
	})
}
