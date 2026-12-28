// Package speechbubbleexamples contains canonical, compilable Mila UI speech bubble usage examples.
package speechbubbleexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

// ImageAttachment describes one image card bound to an imageviewer trigger.
type ImageAttachment struct {
	ID      string
	Name    string
	Size    string
	Image   ui.ImageSource
	Trigger imageviewer.Trigger
}

// FileAttachment describes one non-image file card inside a user message.
type FileAttachment struct {
	ID   string
	Card speechbubble.AttachmentOptions
}

// AttachmentMessageModel holds host-owned state for SpeechBubble04.
type AttachmentMessageModel struct {
	ID          string
	Window      string
	Expanded    *ui.Signal[bool]
	Images      []*ImageAttachment
	Files       []FileAttachment
	ReplyReader markdown.State
	Viewer      imageviewer.State
}

// SpeechBubble01 demonstrates a standard user speech bubble with metadata and copy action.
//
//mila:example SpeechBubble-01
func SpeechBubble01() {
	body := "Hover over this message or focus its copy button to copy the full text.\n\nShort messages should fit their content; long ones should keep a readable line length."
	speechbubble.Bubble(speechbubble.Options{
		Text:         prop.Str(body),
		Metadata:     prop.Str("Turn 73"),
		MaxWidth:     640,
		PreviewLines: 6,
		SideAction: func() {
			button.CopyButton("Copy message", body, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
			})
		},
	})
}

// SpeechBubble02 demonstrates leading, centered, and trailing speech bubble alignments.
//
//mila:example SpeechBubble-02
func SpeechBubble02() {
	ui.Column().Style(style.Width(style.Fill), style.Gap(20)).Children(func() {
		speechbubble.Bubble(speechbubble.Options{
			Text:      prop.Str("Leading, for an incoming message."),
			Alignment: speechbubble.Start,
			MaxWidth:  400,
		})
		speechbubble.Bubble(speechbubble.Options{
			Text:      prop.Str("Centered, for a standalone quotation."),
			Alignment: speechbubble.Center,
			MaxWidth:  400,
		})
		speechbubble.Bubble(speechbubble.Options{
			Text:      prop.Str("Yes, let’s continue with this direction."),
			Alignment: speechbubble.End,
			MaxWidth:  400,
		})
	})
}

// SpeechBubble03 demonstrates a long multi-paragraph speech bubble with wrapping and copy action.
//
//mila:example SpeechBubble-03
func SpeechBubble03() {
	body := "Put each piece of information where it belongs.\n\nThis longer paragraph demonstrates wrapping in a narrow window. English, 中文, numbers 123 and punctuation should remain readable without stretching the message across an entire wide screen.\n\nPaths are part of the message too: /workspace/examples/conversations/message-layout/preview/long-unbroken-resource-name.json\n\nKeep blank lines between ideas. Copy returns the original body, without the turn number or button labels."
	speechbubble.Bubble(speechbubble.Options{
		Text:         prop.Str(body),
		Metadata:     prop.Str("Turn 73"),
		MaxWidth:     640,
		PreviewLines: 6,
		SideAction: func() {
			button.CopyButton("Copy message", body, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
			})
		},
	})
}

// SpeechBubble04 demonstrates a user message with image/file attachments paired with a Markdown assistant reply and image viewer.
//
//mila:example SpeechBubble-04
func SpeechBubble04(message *AttachmentMessageModel, body string) {
	// Retain message.Expanded, message.ReplyReader, message.Viewer, and each imageviewer.Trigger per occurrence.
	// Call message.ReplyReader.Reset() and message.Viewer.Dismiss() when retiring or switching views.
	attachmentCount := len(message.Images) + len(message.Files)
	speechbubble.Bubble(speechbubble.Options{
		Text:            prop.Str(body),
		Expanded:        message.Expanded,
		PreviewLines:    6,
		Alignment:       speechbubble.End,
		MaxWidth:        334,
		AttachmentCount: attachmentCount,
		Attachments: func() {
			ui.Column().Style(style.Width(300), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(12)).Children(func() {
				for _, original := range message.Images {
					original.Trigger.Bind(speechbubble.Attachment(speechbubble.AttachmentOptions{
						Name:     prop.Str(original.Name),
						Metadata: prop.Str(original.Size),
						Image:    func() ui.ImageSource { return original.Image },
						OnOpen: func() {
							message.Viewer.Open(imageviewer.Item{
								Origin:  imageviewer.Origin{Window: message.Window, Source: message.ID, Item: original.ID},
								Image:   original.Image,
								Trigger: &original.Trigger,
							})
						},
					}).Key(original.ID))
				}
				for _, file := range message.Files {
					speechbubble.Attachment(file.Card).Key(file.ID)
				}
			})
		},
	}).Children(func() {
		// Keep the viewer anchor visible when the top of the message scrolls away.
		imageviewer.Viewer(&message.Viewer, imageviewer.Options{}).
			Style(style.Height(style.Percent(100))).IgnoreInput(true)
	})
	// The assistant reply is ordinary Markdown, outside the user message.
	ui.Column().Key("assistant-reply").Style(style.Width(style.Fill), style.MinWidth(0),
		style.MaxWidth(640), style.AlignSelf(style.Start), style.Gap(8)).Children(func() {
		reply := "**Adjust the reading width and attachment spacing separately.**\n\nKeep the text comfortable to read, then check the image proportions, specification and trace in order."
		markdown.Reader(&message.ReplyReader, reply, markdown.MarkdownReaderOptions{
			HideHeader: true,
			BodySize:   14,
		})
		ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
			ui.Text("AI · 10:43").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			button.CopyButton("Copy response", reply, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
			})
		})
	})
}

// SpeechBubble05 demonstrates interactive inline tags for commands, skills, references, and attachments.
//
//mila:example SpeechBubble-05
func SpeechBubble05(handleInlineTag func(speechbubble.InlineTag)) {
	text := "/review Please run $visual-review on @x/speechbubble/inlinetag.go and @internal/gallery/ to check baseline alignment and themes, compare line height against [Image #1], and verify edge cases in [Paste #1]."
	speechbubble.Bubble(speechbubble.Options{
		Text:          prop.Str(text),
		Metadata:      prop.Str("Turn 73"),
		MaxWidth:      640,
		Queued:        prop.False,
		PreviewLines:  6,
		InlineTagTint: theme.Tint{},
		InlineTags: []speechbubble.InlineTag{
			{ID: "cmd-review", Start: 0, End: 7, Kind: speechbubble.TagCommand, Detail: "Slash command · start code and visual review"},
			{ID: "skill-visual", Start: 19, End: 33, Kind: speechbubble.TagSkill, Detail: "Reusable skill · inspect layout hierarchy, contrast and baseline alignment"},
			{ID: "ref-file", Start: 37, End: 65, Kind: speechbubble.TagReference, Detail: "Repository file · x/speechbubble/inlinetag.go"},
			{ID: "ref-dir", Start: 70, End: 88, Kind: speechbubble.TagReference, Detail: "Repository directory · internal/gallery/"},
			{ID: "att-image", Start: 157, End: 167, Kind: speechbubble.TagAttachment, Detail: "Screenshot · 1440×900 · 184 KB PNG"},
			{ID: "att-paste", Start: 194, End: 204, Kind: speechbubble.TagAttachment, Detail: "Pasted snippet · 42-line edge-case checklist"},
		},
		OnInlineTagClick: func(tag speechbubble.InlineTag) {
			handleInlineTag(tag)
		},
	})
}

// SpeechBubble06 demonstrates a user bubble with a verbatim protection chip and an in-place translation toggle.
//
//mila:example SpeechBubble-06
func SpeechBubble06(showSentEN *ui.Signal[bool]) {
	const literal = "确认删除"
	native := "把确认弹窗的主按钮文案改成 确认删除，并补齐回归单测。"
	sentEN := "Update the confirmation dialog primary button label to 确认删除 and add regression tests."
	body := func() string {
		if showSentEN.Get() {
			return sentEN
		}
		return native
	}
	speechbubble.Bubble(speechbubble.Options{
		Text:      body,
		Alignment: speechbubble.End,
		Metadata:  prop.Str("23:17"),
		InlineTagsReader: func() []speechbubble.InlineTag {
			text := body()
			start := len(text)
			if showSentEN.Get() {
				start = len("Update the confirmation dialog primary button label to ")
			} else {
				start = len("把确认弹窗的主按钮文案改成 ")
			}
			return []speechbubble.InlineTag{{
				ID:     "verbatim-confirm",
				Start:  start,
				End:    start + len(literal),
				Kind:   speechbubble.TagVerbatim,
				Detail: "Sent verbatim without translation",
			}}
		},
		Actions: func() {
			// Keep adjacent targets separate, even when a tooltip or copy receipt is visible.
			button.CopyButton("Copy", body, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
			})
			speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
				IconOnly:        true,
				ShowingOriginal: showSentEN.Get,
				OnToggle:        func() { showSentEN.Set(!showSentEN.Peek()) },
			})
		},
	})
}
