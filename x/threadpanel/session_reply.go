package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

// SessionReplyOptions describes an inline response in a conversation.
// The host owns the source, delivery state and caption.
type SessionReplyOptions struct {
	// Streaming stays true while the host expects more text.
	Streaming prop.Bool
	// CodeStyle chooses the initial syntax palette for fenced code.
	CodeStyle codeblock.CodeStyle
	// Metadata is the optional caption below the response.
	Metadata prop.Text
	// FileLinks handles file destinations in the body, including inline code.
	FileLinks *markdown.FileLinks
	// Flow retains measured section heights when a long row leaves the
	// transcript and returns. Use one per reply. Ignored with a reader State.
	Flow *markdown.FlowLayout
}

// SessionReply renders a full-width Markdown response without a nested
// viewport. Pass nil for a row-local reader or retain a separate state per
// reply for reader controls and telemetry. Reset a retained state on retirement.
// Append to the source while streaming and keep the text on interruption.
func SessionReply[S ui.StringValue](state *markdown.State, source S, o SessionReplyOptions) ui.Element {
	return speechbubble.Bubble(speechbubble.Options{
		Alignment: speechbubble.Start, Unframed: true, FullWidth: true,
		PreviewLines: -1, Metadata: o.Metadata,
		Content: func() {
			flow := o.Flow
			if state == nil && flow == nil {
				flow = &markdown.FlowLayout{}
			}
			markdown.Reader(state, source, markdown.MarkdownReaderOptions{
				HideHeader: true, CopyCode: true, Style: o.CodeStyle, Streaming: o.Streaming, Flow: flow,
				FileLinks: o.FileLinks,
			})
		},
	})
}
