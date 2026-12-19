package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

// SessionReplyOptions describes an inline response in a conversation.
// The host owns the source, delivery state and caption.
type SessionReplyOptions struct {
	// Streaming stays true while the host expects more text.
	Streaming prop.Bool
	// Metadata is the optional caption below the response.
	Metadata prop.Text
}

// SessionReply renders a full-width Markdown response without a nested
// viewport. Supply one reader state per reply, append to the source while
// streaming and retain the last available source on interruption. Call
// state.Reset when permanently retiring the reply.
func SessionReply[S ui.StringValue](state *markdown.State, source S, o SessionReplyOptions) ui.Element {
	return speechbubble.Bubble(speechbubble.Options{
		Alignment: speechbubble.Start, Unframed: true, FullWidth: true,
		PreviewLines: -1, Metadata: o.Metadata,
		Content: func() {
			markdown.Reader(state, source, markdown.MarkdownReaderOptions{
				HideHeader: true, CopyCode: true, Streaming: o.Streaming,
			})
		},
	})
}
