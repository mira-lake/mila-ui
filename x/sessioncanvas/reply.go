package sessioncanvas

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

// ReplyOptions describes an inline response in a conversation.
// The host owns the source, optional translated text, delivery state and caption.
type ReplyOptions struct {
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
	// When nil, Reply retains a local signal initialized to TranslationViewTranslated.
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

// Reply renders a full-width Markdown response without a nested
// viewport. Pass nil for a row-local reader or retain a separate state per
// reply for reader controls and telemetry. Reset a retained state on retirement.
// Append to the source while streaming and keep the text on interruption.
func Reply[S ui.StringValue](state *markdown.State, source S, o ReplyOptions) ui.Element {
	return renderReply(state, readers.StringGetter(source), o)
}

func renderReply(state *markdown.State, readOriginal func() string, o ReplyOptions) ui.Element {
	if o.TranslatedSource == nil || o.TranslationReady == nil {
		return replyBubble(state, readOriginal, &o, o.Actions)
	}

	readView := o.TranslationView
	var localView *ui.Signal[TranslationView]
	if readView == nil {
		localView = ui.NewSignal(TranslationViewTranslated)
		readView = localView.Get
	}
	toggleView := func() {
		next := TranslationViewOriginal
		if ui.Untrack(readView) == TranslationViewOriginal {
			next = TranslationViewTranslated
		}
		if localView != nil {
			localView.Set(next)
		}
		if o.OnTranslationViewChange != nil {
			o.OnTranslationViewChange(next)
		}
	}

	translated := ui.NewMemo(func() string {
		if prop.ReadBool(o.Streaming) || !prop.ReadBool(o.TranslationReady) {
			return ""
		}
		return prop.ReadText(o.TranslatedSource)
	})
	activeSource := func() string {
		if text := translated.Get(); text != "" && readView() == TranslationViewTranslated {
			return text
		}
		return readOriginal()
	}
	if o.HideTranslationAction {
		return replyBubble(state, activeSource, &o, o.Actions)
	}

	toggle := func() {
		ui.Show(func() bool { return translated.Get() != "" }, func() {
			speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
				ShowingOriginal:     func() bool { return readView() == TranslationViewOriginal },
				ShowOriginalLabel:   o.TranslationLabels.ShowOriginal,
				ShowTranslatedLabel: o.TranslationLabels.ShowTranslated,
				OnToggle:            toggleView,
			}).Key("reply-translation-toggle")
		})
	}
	if o.Actions != nil {
		return replyBubble(state, activeSource, &o, func() {
			o.Actions()
			toggle()
		})
	}

	// Keep the reader mounted while the caption and translation arrive independently.
	metadata := o.Metadata
	o.Metadata = nil
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Gap(theme.SpaceTight)).Children(func() {
		replyBubble(state, activeSource, &o, nil)
		if metadata == nil {
			toggle()
			return
		}
		caption := ui.NewMemo(metadata)
		ui.Show(func() bool { return caption.Get() != "" || translated.Get() != "" }, func() {
			ui.Row().Style(
				style.MinWidth(0), style.Wrap(true), style.Align(style.Center),
				style.Gap(theme.SpaceTight), style.GapY(theme.SpaceMicro),
			).Children(func() {
				ui.Text(caption.Get).Style(style.MinWidth(0), paintutil.MutedCaption(theme.TokensOf())).
					Hidden(func() bool { return caption.Get() == "" })
				toggle()
			})
		})
	})
}

func replyBubble(state *markdown.State, source func() string, o *ReplyOptions, actions func()) ui.Element {
	return speechbubble.Bubble(speechbubble.Options{
		Alignment: speechbubble.Start, Unframed: true, FullWidth: true,
		PreviewLines: -1, Metadata: o.Metadata, Actions: actions,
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
