package markdownexamples

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StreamMessage holds host-owned streaming text and completion state for one reply.
type StreamMessage struct {
	ID     string
	Source *ui.Signal[string]
	Done   *ui.Signal[bool]
}

// StreamModel holds a retained streaming Markdown reader state.
type StreamModel struct {
	Reader markdown.State
}

// NewStreamModel initializes a streaming reader with word-by-word reveal enabled.
func NewStreamModel(onLink func(string)) *StreamModel {
	m := &StreamModel{}
	if onLink != nil {
		m.Reader.Native.OnLink = func(dest string) bool {
			onLink(dest)
			return true
		}
	}
	m.Reader.Native.Reveal = &nativemd.Reveal{
		Unit:    nativemd.ByWord,
		CatchUp: 140 * time.Millisecond,
		Fade:    700 * time.Millisecond,
	}
	return m
}

// Close releases retained reader state on permanent retirement.
func (m *StreamModel) Close() { m.Reader.Reset() }

// ConversationModel holds per-message readers configured with shared cross-message selection.
type ConversationModel struct {
	Readers [3]markdown.State
}

// NewConversationModel initializes three readers with ShareSelection enabled.
func NewConversationModel() *ConversationModel {
	m := &ConversationModel{}
	for i := range m.Readers {
		m.Readers[i].Native.ShareSelection = true
	}
	return m
}

// Close releases every per-message reader on permanent retirement.
func (m *ConversationModel) Close() {
	for i := range m.Readers {
		m.Readers[i].Reset()
	}
}

// MarkdownStream01 demonstrates word-by-word streaming delivery gated on host completion and visual reveal.
//
//mila:example MarkdownReader-15
func MarkdownStream01(model *StreamModel, message *StreamMessage, active *ui.Signal[bool], showDeliveredMetadata func()) {
	// Outside View: retain model.Reader (call Reset on retirement) and configure
	// model.Reader.Native.Reveal = &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: 140*time.Millisecond, Fade: 700*time.Millisecond}.
	// Append to message.Source on the owning window; message.Done tracks host completion.
	markdown.Reader(&model.Reader, message.Source, markdown.ReaderOptions{
		Title:      prop.Str("reply.md"),
		Height:     300,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  func() bool { return !message.Done.Get() },
		Paused:     func() bool { return active != nil && !active.Get() },
	})
	ui.Show(func() bool { return message.Done.Get() && model.Reader.Revealed() }, showDeliveredMetadata)
}

// MarkdownStream02 demonstrates rendering an incomplete Markdown prefix until the closing syntax arrives.
//
//mila:example MarkdownReader-16
func MarkdownStream02(model *StreamModel, message *StreamMessage, active *ui.Signal[bool], showDeliveredMetadata func()) {
	// Outside View: retain model.Reader (call model.Reader.Reset() to clear transient mount state, not on hide),
	// initialize message.Source with the partial prefix (for example
	// "## In Progress\n\nThis is an **unfinished emphasis") and update message.Source
	// together with message.Done.Set(true) once the complete response arrives.
	markdown.Reader(&model.Reader, message.Source, markdown.ReaderOptions{
		Title:      prop.Str("reply.md"),
		Height:     200,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  func() bool { return !message.Done.Get() },
		Paused:     func() bool { return active != nil && !active.Get() },
	})
	ui.Show(func() bool { return message.Done.Get() && model.Reader.Revealed() }, showDeliveredMetadata)
}

// MarkdownStream03 demonstrates preserving active text selection while new chunks append.
//
//mila:example MarkdownReader-17
func MarkdownStream03(model *StreamModel, message *StreamMessage, active *ui.Signal[bool], showDeliveredMetadata func()) {
	// Outside View: retain model.Reader through completion (call model.Reader.Reset() when clearing the view,
	// retirement, not temporary hide) so active text selection stays stable as host chunks append.
	markdown.Reader(&model.Reader, message.Source, markdown.ReaderOptions{
		Title:      prop.Str("reply.md"),
		Height:     300,
		Controls:   true,
		CopySource: true,
		CopyCode:   false,
		BodySize:   16,
		Style:      codeblock.CodeStyleMila,
		ColorMode:  codeblock.CodeColorAuto,
		Streaming:  func() bool { return !message.Done.Get() },
		Paused:     func() bool { return active != nil && !active.Get() },
	})
	ui.Show(func() bool { return message.Done.Get() && model.Reader.Revealed() }, showDeliveredMetadata)
}

// MarkdownStream04 demonstrates a follow-end streaming conversation list with cross-message selection.
//
//mila:example MarkdownReader-18
func MarkdownStream04(model *ConversationModel, messages *[3]StreamMessage, active *ui.Signal[bool]) {
	// Outside View: retain model.Readers[i] with ShareSelection = true per message,
	// and call Reset() on each reader when clearing the view.
	ui.Column().Style(style.Height(380)).Selectable().Children(func() {
		ids := []string{messages[0].ID, messages[1].ID, messages[2].ID}
		ui.List(ids, func(id string) string { return id }, func(id string, row ui.ListRow) {
			tokens := theme.TokensOf()
			ui.Effect(func() { row.Element().FocusRingOffset(-tokens.Get().Focus.Width) })
			i := slices.Index(ids, id)
			m := &messages[i]
			ui.Column().Style(style.Width(style.Fill), style.Padding(16, 0)).Children(func() {
				markdown.Reader(&model.Readers[i], m.Source, markdown.ReaderOptions{
					BodySize:   16,
					Streaming:  func() bool { return !m.Done.Get() },
					Paused:     func() bool { return active != nil && !active.Get() },
					HideHeader: true,
				})
			})
		}).FollowEnd().FollowAnimation(ui.Smooth).Style(style.Grow(1))
	})
	// Native following pauses while the reader scrolls above the end.
}
