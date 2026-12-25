package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

// SessionReplyOptions describes an inline response in a conversation.
// The host owns the source, optional translated text, delivery state and caption.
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

	// TranslatedSource supplies optional translated Markdown content for this reply.
	// When empty or while Streaming is true or TranslationReady is false, source is displayed.
	TranslatedSource prop.Text
	// TranslationReady reports whether TranslatedSource has finished translating
	// and is ready to display and toggle in place.
	TranslationReady prop.Bool
	// TranslationView reads the host-owned TranslationView for this reply.
	// When nil, SessionReply retains a local signal initialized to TranslationViewTranslated.
	TranslationView func() TranslationView
	// OnTranslationViewChange runs when the user activates the built-in footer translation toggle.
	OnTranslationViewChange func(TranslationView)
	// TranslationLabels overrides localized labels on the built-in footer translation toggle.
	TranslationLabels TranslationToggleLabels
	// HideTranslationAction suppresses the built-in footer toggle when the host
	// places its own toggle inside an external turn footer such as RoundMetrics.
	HideTranslationAction bool
	// Actions optionally renders additional footer controls beside the translation toggle.
	Actions func()
}

// SessionReply renders a full-width Markdown response without a nested
// viewport. Pass nil for a row-local reader or retain a separate state per
// reply for reader controls and telemetry. Reset a retained state on retirement.
// Append to the source while streaming and keep the text on interruption.
func SessionReply[S ui.StringValue](state *markdown.State, source S, o SessionReplyOptions) ui.Element {
	return renderSessionReply(state, readers.StringGetter(source), o)
}

func renderSessionReply(state *markdown.State, readOriginal func() string, o SessionReplyOptions) ui.Element {
	hasTranslation := o.TranslatedSource != nil || o.TranslationReady != nil
	if !hasTranslation {
		return speechbubble.Bubble(speechbubble.Options{
			Alignment: speechbubble.Start, Unframed: true, FullWidth: true,
			PreviewLines: -1, Metadata: o.Metadata, Actions: o.Actions,
			Content: func() {
				flow := o.Flow
				if state == nil && flow == nil {
					flow = &markdown.FlowLayout{}
				}
				markdown.Reader(state, readOriginal, markdown.MarkdownReaderOptions{
					HideHeader: true, CopyCode: true, Style: o.CodeStyle, Streaming: o.Streaming, Flow: flow,
					FileLinks: o.FileLinks,
				})
			},
		})
	}

	localView := ui.NewSignal(TranslationViewTranslated)
	readView := func() TranslationView {
		if o.TranslationView != nil {
			return o.TranslationView()
		}
		return localView.Get()
	}
	peekView := func() TranslationView {
		if o.TranslationView != nil {
			return ui.Untrack(o.TranslationView)
		}
		return localView.Peek()
	}
	toggleView := func() {
		next := TranslationViewOriginal
		if peekView() == TranslationViewOriginal {
			next = TranslationViewTranslated
		}
		if o.TranslationView == nil {
			localView.Set(next)
		}
		if o.OnTranslationViewChange != nil {
			o.OnTranslationViewChange(next)
		}
	}

	translationReady := func() bool {
		if prop.ReadBool(o.Streaming) || !prop.ReadBool(o.TranslationReady) {
			return false
		}
		return prop.ReadText(o.TranslatedSource) != ""
	}
	activeSource := func() string {
		if translationReady() && readView() == TranslationViewTranslated {
			if translated := prop.ReadText(o.TranslatedSource); translated != "" {
				return translated
			}
		}
		return readOriginal()
	}

	var actions func()
	if o.Actions != nil || !o.HideTranslationAction {
		actions = func() {
			if o.Actions != nil {
				o.Actions()
			}
			if !o.HideTranslationAction {
				ui.Show(translationReady, func() {
					speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
						ShowingOriginal:     func() bool { return readView() == TranslationViewOriginal },
						ShowOriginalLabel:   o.TranslationLabels.ShowOriginal,
						ShowTranslatedLabel: o.TranslationLabels.ShowTranslated,
						OnToggle:            toggleView,
					}).Key("reply-translation-toggle")
				})
			}
		}
	}

	return speechbubble.Bubble(speechbubble.Options{
		Alignment: speechbubble.Start, Unframed: true, FullWidth: true,
		PreviewLines: -1, Metadata: o.Metadata, Actions: actions,
		Content: func() {
			flow := o.Flow
			if state == nil && flow == nil {
				flow = &markdown.FlowLayout{}
			}
			markdown.Reader(state, activeSource, markdown.MarkdownReaderOptions{
				HideHeader: true, CopyCode: true, Style: o.CodeStyle, Streaming: o.Streaming, Flow: flow,
				FileLinks: o.FileLinks,
			})
		},
	})
}
