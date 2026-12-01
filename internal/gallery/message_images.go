package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const messageAttachmentsID = "message-images-single"

var messageWindowSequence atomic.Uint64

type messageImage struct {
	ID      string
	Name    string
	Size    string
	Image   ui.ImageSource
	Failed  bool
	Trigger ui.Handle
}
type messageFile struct {
	ID   string
	Card speechbubble.AttachmentOptions
}
type imageMessage struct {
	ID       string
	Expanded bool
	Images   []*messageImage
	Files    []messageFile
}
type messageImagesDemo struct {
	ImageCount   float64
	IncludeFiles bool
	Window       string
	Messages     []*imageMessage
	ReplyReader  markdown.State
	Viewer       imageviewer.State
	WasOpen      bool
	Fallback     ui.Handle
}
type messageImagesFamily struct{ Form, Module messageImagesDemo }

func (f *messageImagesFamily) close() {
	for _, d := range []*messageImagesDemo{&f.Form, &f.Module} {
		d.Viewer.Close()
		d.WasOpen = false
	}
}
func messageCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "messageImages"+key, args...)
}
func (d *messageImagesDemo) seed() {
	if d.Window != "" {
		return
	}
	d.ImageCount, d.IncludeFiles = 1, true
	d.Window = fmt.Sprintf("message-window-%d", messageWindowSequence.Add(1))
	a := sharedImageViewerAssets()
	assets := []ui.ImageSource{a.standard, a.tall, a.wide, a.compact, a.wide, a.standard, a.tall, a.compact}
	m := &imageMessage{ID: "message-0"}
	for i := range 8 {
		asset := assets[i]
		im := &messageImage{ID: fmt.Sprintf("figure-%d", i), Name: fmt.Sprintf("layout-%02d.png", i+1), Size: "2.4 MB", Image: asset}
		if i == 2 {
			im.Image = nil
		}
		if i == 3 {
			im.Image = nil
			im.Failed = true
		}
		m.Images = append(m.Images, im)
	}
	m.Files = []messageFile{
		{ID: "spec", Card: speechbubble.AttachmentOptions{Name: "design-spec.pdf", Metadata: "1.8 MB"}},
		{ID: "notes", Card: speechbubble.AttachmentOptions{Name: "project-notes.docx", Metadata: "340 KB"}},
		{ID: "trace", Card: speechbubble.AttachmentOptions{Name: "trace.json", Metadata: "24 KB"}},
	}
	d.Messages = append(d.Messages, m)
}
func (d *messageImagesDemo) images(m *imageMessage) []*messageImage {
	n := min(max(int(d.ImageCount), 1), len(m.Images))
	return m.Images[:n]
}
func (d *messageImagesDemo) origin(m *imageMessage, im *messageImage) imageviewer.Origin {
	return imageviewer.Origin{Window: d.Window, Source: m.ID, Item: im.ID}
}
func (d *messageImagesDemo) find(o imageviewer.Origin) (*imageMessage, *messageImage) {
	if o.Window != d.Window {
		return nil, nil
	}
	for _, m := range d.Messages {
		if m.ID == o.Source {
			for _, im := range d.images(m) {
				if im.ID == o.Item {
					return m, im
				}
			}
		}
	}
	return nil, nil
}
func (d *messageImagesDemo) item(m *imageMessage, im *messageImage, locale string) imageviewer.Item {
	return imageviewer.Item{Origin: d.origin(m, im), Image: im.Image, Trigger: &im.Trigger,
		Title: messageCopy(locale, "Position", map[string]any{"number": slices.Index(d.images(m), im) + 1, "count": len(d.images(m))}), Metadata: messageCopy(locale, "Meta0")}
}

// adjacent resolves available originals in this message only, including gaps.
func (d *messageImagesDemo) adjacent(delta int) (*imageMessage, *messageImage) {
	m, im := d.find(d.Viewer.Current().Origin)
	if im == nil || (delta != -1 && delta != 1) {
		return nil, nil
	}
	images := d.images(m)
	for j := slices.Index(images, im) + delta; j >= 0 && j < len(images); j += delta {
		if images[j].Image != nil {
			return m, images[j]
		}
	}
	return m, nil
}

func (d *messageImagesDemo) step(delta int, locale string) {
	m, next := d.adjacent(delta)
	if next == nil {
		return
	}
	d.Viewer.Open(d.item(m, next, locale)) // Preserve State and its increasing generation.
}
func (d *messageImagesDemo) reconcile(c *ui.Context) {
	if d.Viewer.IsOpen() {
		o := d.Viewer.Current().Origin
		_, im := d.find(o)
		if im == nil || im.Image == nil || im.Image != d.Viewer.Current().Image {
			d.Viewer.Invalidate(o)
		}
	}
	if d.WasOpen && !d.Viewer.IsOpen() {
		// Close advances the generation and retains the last opened origin.
		m, im := d.find(d.Viewer.Request().Origin)
		if im != nil && im.Trigger.Bounds(c).W > 0 {
			m.Expanded = true
			im.Trigger.Focus(c)
		} else {
			d.Fallback.Focus(c)
		}
	}
	d.WasOpen = d.Viewer.IsOpen()
}
func renderMessageImages(c *ui.Context, d *messageImagesDemo) {
	renderMessageImagesWithStyle(c, d, codeblock.CodeStyleAuto)
}

func renderMessageImagesWithStyle(c *ui.Context, d *messageImagesDemo, codeStyle codeblock.CodeStyle) {
	d.seed()
	d.reconcile(c)
	ui.Column(c).FillWidth().MinWidth(0).Gap(24).Focusable().TabStop(false).Bind(&d.Fallback).Children(func() {
		for _, m := range d.Messages {
			c.Key(m.ID)
			body := messageCopy(c.Locale(), "Body0")
			images := d.images(m)
			attachmentCount := len(images)
			if d.IncludeFiles {
				attachmentCount += len(m.Files)
			}
			speechbubble.Bubble(c, speechbubble.Options{Text: body, Expanded: &m.Expanded, MaxWidth: 334,
				AttachmentCount: attachmentCount,
				Metadata:        messageCopy(c.Locale(), "Meta0"),
				Actions: func() {
					button.CopyButton(c, messageCopy(c.Locale(), "Copy"), body, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
				},
				Attachments: func() {
					ui.Column(c).Width(300).MaxWidthPercent(100).MinWidth(0).Gap(12).Children(func() {
						for _, im := range images {
							renderMessageThumbnail(c, d, m, im)
						}
						if d.IncludeFiles {
							for _, file := range m.Files {
								c.Key(file.ID)
								speechbubble.Attachment(c, file.Card)
							}
						}
					})
				},
			})
		}
		c.Key("assistant-reply")
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(640).AlignSelf(ui.Start).Gap(8).Children(func() {
			body := messageCopy(c.Locale(), "Body1")
			markdown.MarkdownReader(c, &d.ReplyReader, body, markdown.MarkdownReaderOptions{HideHeader: true, BodySize: theme.TokensOf(c).Typography.Body, Style: codeStyle})
			ui.Row(c).MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
				ui.Text(c, messageCopy(c.Locale(), "Meta1")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				button.CopyButton(c, messageCopy(c.Locale(), "CopyReply"), body, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
			})
		})
	})
	c.Key("message-viewer")
	imageviewer.Viewer(c, &d.Viewer, imageviewer.Options{Actions: func() {
		req := d.Viewer.Request()
		for _, step := range []struct {
			key   string
			delta int
		}{{"Previous", -1}, {"Next", 1}} {
			icon := "arrow-left"
			if step.delta > 0 {
				icon = "arrow-right"
			}
			_, next := d.adjacent(step.delta)
			button.StyleButton(c, ui.Button(c, ""), button.Style{
				Variant: button.Quiet, Size: button.Small, IconOnly: true, Disabled: next == nil,
			}).Label(messageCopy(c.Locale(), step.key)).
				Children(func() { ui.Icon(c, icons.Must(icon)).Size(14, 14) }).
				OnClick(func() {
					if d.Viewer.Request() == req {
						d.step(step.delta, c.Locale())
					}
				})
		}
	}})
}
func messageImageLabel(locale string, m *imageMessage, im *messageImage) string {
	return messageCopy(locale, "Open", map[string]any{
		"name": im.Name, "sender": messageCopy(locale, "Meta0"),
	})
}
func renderMessageThumbnail(c *ui.Context, d *messageImagesDemo, m *imageMessage, im *messageImage) {
	c.Key(im.ID)
	o := speechbubble.AttachmentOptions{Name: im.Name, Metadata: im.Size, Image: im.Image}
	if im.Image != nil {
		o.OnOpen = func() {
			d.Viewer.Open(d.item(m, im, c.Locale()))
		}
	} else if im.Failed {
		o.Metadata = messageCopy(c.Locale(), "FailedRetry")
		o.Unavailable = true
		o.OnOpen = func() { im.Image = sharedImageViewerAssets().compact; im.Failed = false }
	} else {
		o.Metadata = messageCopy(c.Locale(), "Loading")
	}
	card := speechbubble.Attachment(c, o).Bind(&im.Trigger)
	if im.Image != nil {
		card.Label(messageImageLabel(c.Locale(), m, im))
	} else if im.Failed {
		card.Label(messageCopy(c.Locale(), "RetryNamed", map[string]any{"name": im.Name}))
	}
}
func (s *State) messageImagesSections() []documentSection {
	d := &s.MessageImages.Form
	if s.Browser.ModuleStageOnly {
		d = &s.MessageImages.Module
	}
	d.seed()
	return []documentSection{{ID: "usage", Title: messageCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: messageAttachmentsID, Label: messageCopy(c.Locale(), "Usage"), Code: messageImagesSource(d, c.Locale()), Preview: func() { renderMessageImagesWithStyle(c, d, s.codeStyle) }, Settings: func() {
			ui.Text(c, messageCopy(c.Locale(), "ImageCount"))
			slider.Slider(c, &d.ImageCount, 1, 8, slider.Options{Label: messageCopy(c.Locale(), "ImageCount"), Step: 1})
			checkbox.Checkbox(c, &d.IncludeFiles, checkbox.Options{Label: messageCopy(c.Locale(), "IncludeFiles")})
		}})
	}}}
}

func messageImagesSource(d *messageImagesDemo, locale string) string {
	file, countFiles := "", ""
	if d.IncludeFiles {
		countFiles = "\nattachmentCount += len(message.Files)"
		file = `
            for _, file := range message.Files {
                c.Key(file.ID)
                speechbubble.Attachment(c, file.Card)
            }`
	}
	return fmt.Sprintf(`// Retain message expansion, replyReader, viewer and trigger handles per window.
images := message.Images[:%d]
attachmentCount := len(images)%s
c.Key(message.ID)
speechbubble.Bubble(c, speechbubble.Options{
    Text: body, Expanded: &message.Expanded, PreviewLines: 6,
    Alignment: speechbubble.End, MaxWidth: 334,
    AttachmentCount: attachmentCount,
    Attachments: func() {
        ui.Column(c).Width(300).MaxWidthPercent(100).MinWidth(0).Gap(12).Children(func() {
            for _, original := range images {
                c.Key(original.ID)
                speechbubble.Attachment(c, speechbubble.AttachmentOptions{
                    Name: original.Name, Metadata: original.Size, Image: original.Image,
                    OnOpen: func() {
                        viewer.Open(imageviewer.Item{
                            Origin: imageviewer.Origin{Window: windowIncarnation, Source: message.ID, Item: original.ID},
                            Image: original.Image, Trigger: &original.Trigger,
                        })
                    },
                }).Bind(&original.Trigger)
            }%s
        })
    },
})
// The assistant reply is ordinary Markdown, outside the user message.
c.Key("assistant-reply")
ui.Column(c).FillWidth().MinWidth(0).MaxWidth(640).AlignSelf(ui.Start).Gap(8).Children(func() {
    reply := %q
    markdown.MarkdownReader(c, &replyReader, reply, markdown.MarkdownReaderOptions{
        HideHeader: true, BodySize: 14,
    })
    ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
        ui.Text(c, %q).FontSize(12).TextColor(c.Theme().TextMuted)
        button.CopyButton(c, %q, reply, button.CopyButtonOptions{
            Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
        })
    })
})
imageviewer.Viewer(c, &viewer, imageviewer.Options{})`, int(d.ImageCount), countFiles, file,
		messageCopy(locale, "Body1"), messageCopy(locale, "Meta1"), messageCopy(locale, "CopyReply"))
}

func messageImagesCatalogEntry() CatalogEntry {
	id := messageAttachmentsID
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 632, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "消息气泡", Category: "阅读与媒体", Topic: "speech-bubble", sourceFile: "message_images.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.messageImagesSections() }, render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.messageImagesSections() {
				section.Body(c, d.ContentWidth)
			}
		}}
}
