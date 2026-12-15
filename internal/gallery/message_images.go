package gallery

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Image   *ui.Signal[*ui.Bitmap]
	Failed  bool
	Trigger imageviewer.Trigger
}

func (im *messageImage) image() ui.ImageSource {
	if bitmap := im.Image.Get(); bitmap != nil {
		return bitmap
	}
	return nil
}

type messageFile struct {
	ID   string
	Card speechbubble.AttachmentOptions
}

type imageMessage struct {
	ID       string
	Expanded *ui.Signal[bool]
	Images   *ui.Signal[*[]*messageImage]
	Files    []messageFile
}

type messageImagesDemo struct {
	ImageCount   *ui.Signal[float64]
	IncludeFiles *ui.Signal[bool]
	Window       string
	Messages     *ui.Signal[*[]*imageMessage]
	ReplyReader  markdown.State
	Viewer       imageviewer.State
	opening      imageviewer.Request
	focus        *ui.Signal[string]
	Fallback     ui.Element
}

type messageImagesFamily struct{ Form, Module messageImagesDemo }

func (f *messageImagesFamily) close() {
	for _, d := range []*messageImagesDemo{&f.Form, &f.Module} {
		d.opening = imageviewer.Request{}
		d.Viewer.Close()
	}
}

func messageCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "messageImages"+key, args...)
}

func (d *messageImagesDemo) seed() {
	if d.Window != "" {
		return
	}
	d.ImageCount, d.IncludeFiles = ui.NewSignal(1.0), ui.NewSignal(true)
	d.Window = fmt.Sprintf("message-window-%d", messageWindowSequence.Add(1))
	a := sharedImageViewerAssets()
	assets := []*ui.Bitmap{a.standard, a.tall, a.wide, a.compact, a.wide, a.standard, a.tall, a.compact}
	m := &imageMessage{ID: "message-0", Expanded: ui.NewSignal(false)}
	var images []*messageImage
	for i := range 8 {
		asset := assets[i]
		if i == 2 || i == 3 {
			asset = nil
		}
		images = append(images, &messageImage{
			ID: fmt.Sprintf("figure-%d", i), Name: fmt.Sprintf("layout-%02d.png", i+1), Size: "2.4 MB",
			Image: ui.NewSignal(asset), Failed: i == 3,
		})
	}
	m.Images = ui.NewSignal(new(images))
	m.Files = []messageFile{
		{ID: "spec", Card: speechbubble.AttachmentOptions{Name: prop.Str("design-spec.pdf"), Metadata: prop.Str("1.8 MB")}},
		{ID: "notes", Card: speechbubble.AttachmentOptions{Name: prop.Str("project-notes.docx"), Metadata: prop.Str("340 KB")}},
		{ID: "trace", Card: speechbubble.AttachmentOptions{Name: prop.Str("trace.json"), Metadata: prop.Str("24 KB")}},
	}
	d.Messages = ui.NewSignal(&[]*imageMessage{m})
}

func (d *messageImagesDemo) images(m *imageMessage) []*messageImage {
	images := *m.Images.Get()
	n := min(max(int(d.ImageCount.Get()), 1), len(images))
	return images[:n]
}

func (d *messageImagesDemo) origin(m *imageMessage, im *messageImage) imageviewer.Origin {
	return imageviewer.Origin{Window: d.Window, Source: m.ID, Item: im.ID}
}

func (d *messageImagesDemo) find(o imageviewer.Origin) (*imageMessage, *messageImage) {
	messages := *d.Messages.Get()
	if o.Window != d.Window {
		return nil, nil
	}
	for _, m := range messages {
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

func messageImageIndex(images []*messageImage, target *messageImage) int {
	for i, im := range images {
		if im == target {
			return i
		}
	}
	return -1
}

func (d *messageImagesDemo) item(m *imageMessage, im *messageImage, locale string) imageviewer.Item {
	images := d.images(m)
	return imageviewer.Item{
		Origin:   d.origin(m, im),
		Image:    im.image(),
		Trigger:  &im.Trigger,
		Title:    messageCopy(locale, "Position", map[string]any{"number": messageImageIndex(images, im) + 1, "count": len(images)}),
		Metadata: messageCopy(locale, "Meta0"),
	}
}

// adjacent resolves available originals in this message only, including gaps.
func (d *messageImagesDemo) adjacent(delta int) (*imageMessage, *messageImage) {
	m, im := d.find(d.Viewer.Current().Origin)
	if im == nil || (delta != -1 && delta != 1) {
		return nil, nil
	}
	images := d.images(m)
	for j := messageImageIndex(images, im) + delta; j >= 0 && j < len(images); j += delta {
		if images[j].image() != nil {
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

// A viewer request names an occurrence, including the window that owns it.
// Only that opening may restore focus. A new toolbar or a route change
// supersedes a pending return to the old attachment.
func (d *messageImagesDemo) navigation() {
	c := ui.Current()
	req := d.Viewer.Request()
	d.opening = req
	focus := d.focus
	ui.OnCleanup(func() {
		c.Post(func() {
			if d.focus != focus || d.opening != req || d.Viewer.IsOpen() || !d.Fallback.Valid() || c.WindowHidden().Peek() {
				return
			}
			d.opening = imageviewer.Request{}
			m, im := d.find(req.Origin)
			if im == nil || im.Image.Peek() == nil || !im.Trigger.Valid() {
				d.Fallback.Focus()
				return
			}
			m.Expanded.Set(true)
			focus.Set(m.ID + "\x00" + im.ID)
		})
	})
	readers.WatchAny(func() any {
		_, im := d.find(req.Origin)
		if im == nil {
			return nil
		}
		return im.image()
	}, func(next, _ any) {
		src, _ := next.(ui.ImageSource)
		if d.Viewer.Request() == req && (src == nil || src != d.Viewer.Current().Image) {
			// The host may replace the bitmap and apply its receipt in either order.
			c.Post(func() {
				if d.focus != focus || d.Viewer.Request() != req {
					return
				}
				_, im := d.find(req.Origin)
				if im == nil || im.Image.Peek() == nil || im.Image.Peek() != d.Viewer.Current().Image {
					d.Viewer.Invalidate(req.Origin)
				}
			})
		}
	})
	for _, step := range []struct {
		key, icon string
		delta     int
	}{{"Previous", "arrow-left", -1}, {"Next", "arrow-right", 1}} {
		button.IconButton(messageCopy(c.Locale(), step.key), icons.Must(step.icon), button.Style{
			Variant: button.Quiet, Size: button.Small}).Disabled(func() bool {
			_, next := d.adjacent(step.delta)
			return next == nil
		}).OnClick(func() {
			if d.Viewer.Request() == req {
				d.step(step.delta, c.Locale())
			}
		})
	}
}

func renderMessageImages(d *messageImagesDemo) {
	renderMessageImagesWithStyle(d, codeblock.CodeStyleAuto, d.navigation)
}

func renderMessageImagesWithStyle(d *messageImagesDemo, codeStyle codeblock.CodeStyle, actions func()) {
	d.seed()
	locale := ui.Current().Locale()
	focus := ui.NewSignal("")
	d.focus = focus
	ui.OnCleanup(func() {
		if d.focus == focus {
			d.focus = nil
			d.Fallback = ui.Element{}
			d.opening = imageviewer.Request{}
		}
	})
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(24)).Focusable().TabStop(false).Ref(&d.Fallback).Children(func() {
		renderMessage := func(m *imageMessage) {
			if m == nil {
				return
			}
			body := messageCopy(locale, "Body0")
			attachCount := func() int {
				n := len(d.images(m))
				if d.IncludeFiles.Get() {
					n += len(m.Files)
				}
				return n
			}
			ui.DynamicOn(attachCount, func(count int) {
				speechbubble.Bubble(speechbubble.Options{
					Text: prop.Str(body), Expanded: m.Expanded, MaxWidth: 334,
					AttachmentCount: count,
					Metadata:        prop.Str(messageCopy(locale, "Meta0")),
					Actions: func() {
						button.CopyButton(messageCopy(locale, "Copy"), body, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
					},
					Attachments: func() {
						ui.Column().Style(style.Width(300), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(12)).Children(func() {
							type imageRows struct {
								ids  []string
								byID map[string]*messageImage
							}
							images := ui.NewMemo(func() *imageRows {
								list := d.images(m)
								rows := &imageRows{ids: make([]string, len(list)), byID: make(map[string]*messageImage, len(list))}
								for i, im := range list {
									rows.ids[i], rows.byID[im.ID] = im.ID, im
								}
								return rows
							})
							ui.For(func() []string { return images.Get().ids }, stringKey, func(id string) {
								mount.KeyedAny(func() any { return images.Get().byID[id] }, func(raw any) {
									if im, _ := raw.(*messageImage); im != nil {
										renderMessageThumbnail(d, m, im)
									}
								})
							})
							ui.Show(d.IncludeFiles, func() {
								for _, file := range m.Files {
									speechbubble.Attachment(file.Card).Key(file.ID)
								}
							})
						})
					},
				})
			})
		}
		type messageRows struct {
			ids  []string
			byID map[string]*imageMessage
		}
		messages := ui.NewMemo(func() *messageRows {
			list := *d.Messages.Get()
			rows := &messageRows{ids: make([]string, len(list)), byID: make(map[string]*imageMessage, len(list))}
			for i, m := range list {
				rows.ids[i], rows.byID[m.ID] = m.ID, m
			}
			return rows
		})
		ui.For(func() []string { return messages.Get().ids }, stringKey, func(id string) {
			mount.KeyedAny(func() any { return messages.Get().byID[id] }, func(raw any) {
				m, _ := raw.(*imageMessage)
				renderMessage(m)
			})
		})
		ui.Column().Key("assistant-reply").Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(640), style.AlignSelf(style.Start), style.Gap(8)).Children(func() {
			body := messageCopy(locale, "Body1")
			tok := theme.TokensOf()
			ui.DynamicOn(func() float32 { return tok.Get().Typography.Body }, func(bodySize float32) {
				markdown.MarkdownReader(&d.ReplyReader, body, markdown.MarkdownReaderOptions{
					HideHeader: true, BodySize: bodySize, Style: codeStyle,
				})
			})
			ui.Row().Style(style.MinWidth(0), style.Gap(theme.SpaceMicro), style.Align(style.Center)).Children(func() {
				ui.Text(messageCopy(locale, "Meta1")).Style(mediaCaption())
				button.CopyButton(messageCopy(locale, "CopyReply"), body, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
			})
		})
	})
	imageviewer.Viewer(&d.Viewer, imageviewer.Options{Actions: actions}).Key("message-viewer")
}

func messageImageLabel(locale string, m *imageMessage, im *messageImage) string {
	return messageCopy(locale, "Open", map[string]any{
		"name": im.Name, "sender": messageCopy(locale, "Meta0"),
	})
}

func renderMessageThumbnail(d *messageImagesDemo, m *imageMessage, im *messageImage) {
	locale := ui.Current().Locale()
	failed := func() bool { return im.image() == nil && im.Failed }
	mode := func() uint8 {
		if im.image() != nil {
			return 1
		}
		if im.Failed {
			return 2
		}
		return 0
	}
	ui.DynamicOn(mode, func(state uint8) {
		o := speechbubble.AttachmentOptions{
			Name:        prop.Str(im.Name),
			Image:       im.image,
			Unavailable: failed,
			Metadata: func() string {
				if im.image() != nil {
					return im.Size
				}
				if im.Failed {
					return messageCopy(locale, "FailedRetry")
				}
				return messageCopy(locale, "Loading")
			},
		}
		switch state {
		case 1:
			o.OnOpen = func() {
				if _, live := d.find(d.origin(m, im)); live == im && im.Image.Peek() != nil {
					d.Viewer.Open(d.item(m, im, locale))
				}
			}
		case 2:
			o.OnOpen = func() {
				if _, live := d.find(d.origin(m, im)); live == im && im.Failed && im.Image.Peek() == nil {
					im.Failed = false
					im.Image.Set(sharedImageViewerAssets().compact)
				}
			}
		}
		card := im.Trigger.Bind(speechbubble.Attachment(o))
		card.Label(func() string {
			if im.image() != nil {
				return messageImageLabel(locale, m, im)
			}
			if im.Failed {
				return messageCopy(locale, "RetryNamed", map[string]any{"name": im.Name})
			}
			return im.Name
		}).FocusBind(d.focus, m.ID+"\x00"+im.ID)
	})
}

func (s *State) messageImagesSections() documentDetail {
	d := &s.MessageImages.Form
	if s.Browser.ModuleStageOnly {
		d = &s.MessageImages.Module
	}
	d.seed()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: messageCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderMessageImagesWithStyle(d, s.codeStyle, d.navigation)
			},
			Settings: func() {
				c := ui.Current()
				ui.Text(messageCopy(c.Locale(), "ImageCount"))
				slider.Slider(d.ImageCount, 1, 8, slider.Options{Label: func() string { return messageCopy(c.Locale(), "ImageCount") }, Step: 1})
				checkbox.Checkbox(d.IncludeFiles, checkbox.Options{Label: func() string { return messageCopy(c.Locale(), "IncludeFiles") }})
			},
		}},
		BuildCode: func() string { return messageImagesSource(d, s.locale) },
	}
}

func messageImagesSource(d *messageImagesDemo, locale string) string {
	file, countFiles := "", ""
	if d.IncludeFiles.Get() {
		countFiles = "\nattachmentCount += len(message.Files)"
		file = `
            for _, file := range message.Files {
                speechbubble.Attachment(file.Card).Key(file.ID)
            }`
	}
	return fmt.Sprintf(`// Retain the expansion signal, reader, viewer and imageviewer.Trigger per occurrence.
images := message.Images[:%d]
attachmentCount := len(images)%s
speechbubble.Bubble(speechbubble.Options{
    Text: prop.Str(body), Expanded: message.Expanded, PreviewLines: 6,
    Alignment: speechbubble.End, MaxWidth: 334,
    AttachmentCount: attachmentCount,
    Attachments: func() {
        ui.Column().Style(style.Width(300), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(12)).Children(func() {
            for _, original := range images {
                original.Trigger.Bind(speechbubble.Attachment(speechbubble.AttachmentOptions{
                    Name: prop.Str(original.Name), Metadata: prop.Str(original.Size),
                    Image: func() ui.ImageSource { return original.Image },
                    OnOpen: func() {
                        viewer.Open(imageviewer.Item{
                            Origin: imageviewer.Origin{Window: windowIncarnation, Source: message.ID, Item: original.ID},
                            Image: original.Image, Trigger: &original.Trigger,
                        })
                    },
                }).Key(original.ID))
            }%s
        })
    },
})
// The assistant reply is ordinary Markdown, outside the user message.
ui.Column().Key("assistant-reply").Style(style.Width(style.Fill), style.MinWidth(0),
    style.MaxWidth(640), style.AlignSelf(style.Start), style.Gap(8)).Children(func() {
    reply := %q
    markdown.MarkdownReader(&replyReader, reply, markdown.MarkdownReaderOptions{
        HideHeader: true, BodySize: 14,
    })
    ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
        ui.Text(%q).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
        button.CopyButton(%q, reply, button.CopyButtonOptions{
            Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
        })
    })
})
imageviewer.Viewer(&viewer, imageviewer.Options{})`, int(d.ImageCount.Get()), countFiles, file,
		messageCopy(locale, "Body1"), messageCopy(locale, "Meta1"), messageCopy(locale, "CopyReply"))
}

func messageImagesCatalogEntry() CatalogEntry {
	id := messageAttachmentsID
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 632, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "消息气泡", Category: "阅读与媒体", Topic: "speech-bubble", Guide: "speech-bubble", sourceFile: "message_images.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.messageImagesSections() }}
}
