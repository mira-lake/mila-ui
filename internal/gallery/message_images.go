package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var messageImageIDs = []string{"message-images-single", "message-images-compact", "message-images-collected", "message-attachments-mixed"}
var messageWindowSequence atomic.Uint64

type messageImage struct {
	ID      string
	Name    string
	Size    string
	Image   ui.ImageSource
	Loading bool
	Failed  bool
	Trigger ui.Handle
}
type messageFile struct {
	ID   string
	Card speechbubble.AttachmentOptions
}
type imageMessage struct {
	Side     int
	ID       string
	Expanded bool
	Images   []*messageImage
	Files    []messageFile
	Toggle   ui.Handle
	Scroll   ui.ScrollState
}
type messageImagesDemo struct {
	Window   string
	Messages []*imageMessage
	Viewer   imageviewer.State
	WasOpen  bool
	Return   imageviewer.Origin
	Fallback ui.Handle
}
type messageImagesFamily struct{ Forms, Modules [4]messageImagesDemo }

func (f *messageImagesFamily) close() {
	for i := range f.Forms {
		f.Forms[i].Viewer.Close()
		f.Modules[i].Viewer.Close()
	}
}
func messageCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "messageImages"+key, args...)
}
func (d *messageImagesDemo) seed(index int) {
	if d.Window != "" {
		return
	}
	d.Window = fmt.Sprintf("message-window-%d", messageWindowSequence.Add(1))
	a := sharedImageViewerAssets()
	assets := []ui.ImageSource{a.standard, a.tall, a.wide, a.compact, a.wide, a.standard, a.tall, a.compact}
	for side := range 2 {
		m := &imageMessage{ID: fmt.Sprintf("message-%d", side), Side: side}
		n := []int{1, 3, 8, 1}[index]
		if index == 1 && side == 0 {
			n = 2
		}
		for i := range n {
			asset := assets[(i+side)%len(assets)]
			im := &messageImage{ID: fmt.Sprintf("figure-%d", i), Name: fmt.Sprintf("layout-%02d.png", i+1), Size: "2.4 MB", Image: asset}
			if index == 2 && i == 2 {
				im.Image = nil
				im.Loading = true
			}
			if index == 2 && i == 3 {
				im.Image = nil
				im.Failed = true
			}
			m.Images = append(m.Images, im)
		}
		if index == 3 {
			m.Files = []messageFile{
				{ID: "spec", Card: speechbubble.AttachmentOptions{Name: "design-spec.pdf", Metadata: "1.8 MB"}},
				{ID: "notes", Card: speechbubble.AttachmentOptions{Name: "project-notes.docx", Metadata: "340 KB"}},
				{ID: "trace", Card: speechbubble.AttachmentOptions{Name: "trace.json", Metadata: "24 KB"}},
			}
		}
		d.Messages = append(d.Messages, m)
	}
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
			for _, im := range m.Images {
				if im.ID == o.Item {
					return m, im
				}
			}
		}
	}
	return nil, nil
}
func (d *messageImagesDemo) item(m *imageMessage, im *messageImage, locale string) imageviewer.Item {
	meta := fmt.Sprintf("Meta%d", m.Side)
	return imageviewer.Item{Origin: d.origin(m, im), Image: im.Image, Trigger: &im.Trigger,
		Title: messageCopy(locale, "Position", map[string]any{"number": slices.Index(m.Images, im) + 1, "count": len(m.Images)}), Metadata: messageCopy(locale, meta)}
}

// adjacent resolves available originals in this message only, including gaps.
func (d *messageImagesDemo) adjacent(delta int) (*imageMessage, *messageImage) {
	m, im := d.find(d.Viewer.Current().Origin)
	if im == nil || (delta != -1 && delta != 1) {
		return nil, nil
	}
	for j := slices.Index(m.Images, im) + delta; j >= 0 && j < len(m.Images); j += delta {
		if m.Images[j].Image != nil {
			return m, m.Images[j]
		}
	}
	return m, nil
}

// reveal changes only the attachment viewport, never the outer message scroll.
func (m *imageMessage) reveal(im *messageImage) {
	i := slices.Index(m.Images, im)
	if i < 0 || len(m.Images) <= 4 {
		return
	}
	if i >= 4 {
		m.Expanded = true
	}
	top := float32(i) * 78
	if top < m.Scroll.Y {
		m.Scroll.Y = top
	}
	if top+66 > m.Scroll.Y+300 {
		m.Scroll.Y = top + 66 - 300
	}
}
func (d *messageImagesDemo) step(delta int, locale string) {
	m, next := d.adjacent(delta)
	if next == nil {
		return
	}
	m.reveal(next)
	d.Return = d.origin(m, next)
	d.Viewer.Open(d.item(m, next, locale)) // Preserve State and its increasing generation.
}
func (d *messageImagesDemo) reconcile(c *ui.Context) {
	if d.Viewer.IsOpen() {
		o := d.Viewer.Current().Origin
		m, im := d.find(o)
		if im == nil || im.Image == nil || im.Image != d.Viewer.Current().Image {
			d.Viewer.Invalidate(o)
		} else {
			if slices.Index(m.Images, im) >= 4 {
				m.Expanded = true
			}
		}
	}
	if d.WasOpen && !d.Viewer.IsOpen() {
		m, im := d.find(d.Return)
		if im != nil && im.Trigger.Bounds(c).W > 0 {
			m.reveal(im)
			im.Trigger.Focus(c)
		} else if m != nil && len(m.Images) > 4 {
			m.Toggle.Focus(c)
		} else {
			d.Fallback.Focus(c)
		}
	}
	d.WasOpen = d.Viewer.IsOpen()
}
func renderMessageImages(c *ui.Context, d *messageImagesDemo, index int) {
	d.seed(index)
	d.reconcile(c)
	ui.Column(c).FillWidth().MinWidth(0).Gap(24).Focusable().TabStop(false).Bind(&d.Fallback).Children(func() {
		for _, m := range d.Messages {
			side := m.Side
			c.Key(m.ID)
			alignment := speechbubble.End
			if side == 1 {
				alignment = speechbubble.Start
			}
			bodyKey := fmt.Sprintf("Body%d", side)
			if index == 3 {
				bodyKey = fmt.Sprintf("MixedBody%d", side)
			}
			body := messageCopy(c.Locale(), bodyKey)
			speechbubble.Bubble(c, speechbubble.Options{Alignment: alignment, MaxWidth: 334,
				Metadata: messageCopy(c.Locale(), fmt.Sprintf("Meta%d", side)),
				Actions: func() {
					button.CopyButton(c, messageCopy(c.Locale(), "Copy"), body, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
				},
				Content: func() {
					ui.Column(c).Width(300).MaxWidthPercent(100).MinWidth(0).Shrink(1).Gap(12).Children(func() {
						ui.Text(c, body).Selectable().MinWidth(0)
						if len(m.Images) > 4 {
							label := messageCopy(c.Locale(), "Expand", map[string]any{"count": len(m.Images)})
							if m.Expanded {
								label = messageCopy(c.Locale(), "Collapse", map[string]any{"count": len(m.Images)})
							}
							c.Key("collection-toggle")
							button.StyleButton(c, ui.Button(c, label), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Bind(&m.Toggle).OnClick(func() { m.Expanded = !m.Expanded; m.Scroll.Y = 0 })
							hint := "Collected"
							if m.Expanded {
								hint = "ScrollHint"
							}
							ui.Text(c, messageCopy(c.Locale(), hint, map[string]any{"count": len(m.Images)})).Height(18).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).SingleLine()
						}
						n := len(m.Images)
						if !m.Expanded {
							n = min(n, 4)
						}
						c.Key("attachments")
						var area ui.Element
						if len(m.Images) > 4 {
							area = ui.Scroll(c)
						} else {
							area = ui.Column(c)
						}
						area = area.FillWidth().MinWidth(0).Gap(12)
						if len(m.Images) > 4 {
							area.Height(300).TrackScroll(&m.Scroll)
						}
						area.Children(func() {
							for _, im := range m.Images[:n] {
								renderMessageThumbnail(c, d, m, im)
							}
							for _, file := range m.Files {
								c.Key(file.ID)
								speechbubble.Attachment(c, file.Card)
							}
						})
					})
				},
			})
		}
	})
	c.Key("message-viewer")
	imageviewer.Viewer(c, &d.Viewer, imageviewer.Options{Actions: func() {
		for _, step := range []struct {
			key   string
			delta int
		}{{"Previous", -1}, {"Next", 1}} {
			icon := "arrow-left"
			if step.delta > 0 {
				icon = "arrow-right"
			}
			_, next := d.adjacent(step.delta)
			button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true, Disabled: next == nil}).Label(messageCopy(c.Locale(), step.key)).Children(func() { ui.Icon(c, icons.Must(icon)).Size(14, 14) }).OnClick(func() { d.step(step.delta, c.Locale()) })
		}
	}})
}
func messageImageLabel(locale string, m *imageMessage, im *messageImage) string {
	return messageCopy(locale, "Open", map[string]any{
		"name": im.Name, "sender": messageCopy(locale, fmt.Sprintf("Meta%d", m.Side)),
	})
}
func renderMessageThumbnail(c *ui.Context, d *messageImagesDemo, m *imageMessage, im *messageImage) {
	c.Key(im.ID)
	o := speechbubble.AttachmentOptions{Name: im.Name, Metadata: im.Size, Image: im.Image}
	if im.Image != nil {
		o.OnOpen = func() {
			r := d.Viewer.Open(d.item(m, im, c.Locale()))
			d.Return = r.Origin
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
func (s *State) messageImagesSections(index int) []documentSection {
	d := &s.MessageImages.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.MessageImages.Modules[index]
	}
	return []documentSection{{ID: "usage", Title: messageCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: messageImageIDs[index], Label: messageCopy(c.Locale(), "Usage"), Code: messageImagesSource(index), Preview: func() { renderMessageImages(c, d, index) }})
	}}}
}

func messageImagesSource(index int) string {
	file := ""
	if index == 3 {
		file = `
            c.Key(fileID)
            speechbubble.Attachment(c, speechbubble.AttachmentOptions{
                Name: "design-spec.pdf", Metadata: "1.8 MB",
            })`
	}
	return fmt.Sprintf(`// Retain viewer and handles on the window model; key messages and originals.
c.Key(messageID)
speechbubble.Bubble(c, speechbubble.Options{
    Alignment: speechbubble.End, MaxWidth: 334,
    Content: func() {
        ui.Column(c).Width(300).MaxWidthPercent(100).MinWidth(0).Gap(12).Children(func() {
            ui.Text(c, body).Selectable()
            c.Key(originalID)
            speechbubble.Attachment(c, speechbubble.AttachmentOptions{
                Name: "layout.png", Metadata: "2.4 MB", Image: decodedOriginal,
                OnOpen: func() {
                    viewer.Open(imageviewer.Item{
                        Origin: imageviewer.Origin{Window: windowIncarnation, Source: messageID, Item: originalID},
                        Image: decodedOriginal, Trigger: &trigger,
                    })
                },
            }).Bind(&trigger)%s
        })
    },
})
// Mount once in the window; collection and switching belong to the host.
imageviewer.Viewer(c, &viewer, imageviewer.Options{})`, file)
}

func messageImagesCatalogEntry(index int) CatalogEntry {
	id := messageImageIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: []int{632, 633, 634, 711}[index], ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "AI 组件", NavigationModule: "消息气泡", Category: "阅读与媒体", Doc: "docs/components/speech-bubble.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.messageImagesSections(index) }, render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.messageImagesSections(index) {
				section.Body(c, d.ContentWidth)
			}
		}}
}
