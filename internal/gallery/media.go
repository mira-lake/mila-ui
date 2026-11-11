package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image"
	"image/color"
	"sync"
)

type mediaDemo struct {
	Items               []mila.MediaItem
	Preview             mila.ImagePreview
	Pending             mila.MediaRequest
	Previews, Downloads int
	Last                string
	Window              int
	closed              bool
}

var syntheticMediaImages = sync.OnceValue(func() [2]*image.RGBA {
	var imgs [2]*image.RGBA
	for n := range imgs {
		img := image.NewRGBA(image.Rect(0, 0, 1440, 960))
		for y := 0; y < 960; y++ {
			for x := 0; x < 1440; x++ {
				col := color.RGBA{224, 190, 153, 255}
				if n == 1 {
					col = color.RGBA{155, 193, 201, 255}
				}
				if (x/120+y/120)%2 == 0 {
					col.R /= 2
					col.G /= 2
					col.B /= 2
				}
				if x > 240 && x < 720 && y > 240 && y < 720 {
					col = color.RGBA{232, 223, 195, 255}
				}
				img.SetRGBA(x, y, col)
			}
		}
		imgs[n] = img
	}
	return imgs
})

// Synthetic geometric fixtures are generated once with the standard library.
// Per-window bitmaps materialize on first media access; no file, network,
// personal image or encoded-media cache is involved.
func newMedia() mediaDemo { return mediaDemo{Window: 1} }

func (d *mediaDemo) ensureItems() {
	if d.closed || d.Items != nil {
		return
	}
	imgs := syntheticMediaImages()
	pics := [2]*ui.Bitmap{ui.NewBitmap(imgs[0]), ui.NewBitmap(imgs[1])}
	d.Items = make([]mila.MediaItem, 0, 8)
	for i := range 8 {
		name := "山色.png"
		if i == 3 {
			name = "长中文附件名称用于确认原位来源及完整名称入口不会丢失原始引用与文字.pdf"
		}
		if i == 4 {
			name = "long-english-attachment-name-with-original-position-and-unknown-size.txt"
		}
		item := mila.MediaItem{Ref: mila.MediaRef{Window: "window-1", Target: "synthetic", Message: "message-1", Position: fmt.Sprint(i)}, Name: name, Metadata: "大小未知", Source: fmt.Sprintf("合成消息 · 原引用位置 %d", i+1), Detail: "调用方提供的可用内容"}
		switch i {
		case 0, 1, 2:
			item.Picture = pics[i%2]
			item.Metadata = "PNG · 1440 × 960 · 大小未知"
		case 3:
			item.Availability = mila.MediaUnsupported
			item.Metadata = "PDF · 32 KiB"
			item.Detail = "本例只提供下载能力"
		case 4:
			item.Availability = mila.MediaLoading
			item.Detail = "等待手动合成回包"
		case 5:
			item.Availability = mila.MediaMissing
			item.Detail = "原引用仍保留，内容缺失"
		case 6:
			item.Availability = mila.MediaDenied
			item.Detail = "调用方未提供读取或下载权限"
		case 7:
			item.Availability = mila.MediaPartial
			item.Detail = "仅提供封面，缺少其余内容"
			item.Picture = pics[1]
		}
		d.Items = append(d.Items, item)
	}
}

func (s *State) ensureMedia() *mediaDemo {
	s.Media.ensureItems()
	return &s.Media
}

func (s *State) media(c *ui.Context) {
	d := s.ensureMedia()
	ui.Text(c, "附件与图片预览").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "文字、图片和文件保留原位置；同名两图与第一张的重复引用各有独立入口。")
	manual := func() {
		mila.ActionGroup(c).Children(func() {
			action(c, "media-success", "手动回包：图片", mila.ButtonStyle{}, func() {
				item := d.item(4)
				item.Availability = mila.MediaReady
				item.Picture = d.Items[0].Picture
				item.Detail = "合成图片已到达"
				if d.Preview.Apply(d.Pending, item) {
					d.Items[4] = item
				}
			})
			action(c, "media-failure", "手动回包：失败", mila.ButtonStyle{}, func() {
				item := d.item(4)
				item.Availability = mila.MediaFailed
				item.Detail = "合成读取失败，未当空文件"
				if d.Preview.Apply(d.Pending, item) {
					d.Items[4] = item
				}
			})
			action(c, "media-invalidate", "失效原目标／窗口", mila.ButtonStyle{}, func() { d.Preview.Invalidate(d.Preview.Request().Ref); d.Window++ })
		})
	}
	if !d.Preview.IsOpen() {
		manual()
	}
	ui.Text(c, fmt.Sprintf("预览 %d · 下载 %d · 最近原位置 %s", d.Previews, d.Downloads, d.Last)).FontFeatures("tnum")
	for i, item := range d.Items {
		if i == 0 {
			ui.Text(c, "先看第一幅合成图。")
		}
		if i == 1 {
			ui.Text(c, "中间正文保持原文；接着是同名的另一个对象。")
		}
		if i == 2 {
			ui.Text(c, "再次引用第一张图片，保留这个位置。")
		}
		if i == 3 {
			ui.Text(c, "图后正文，然后是文件与不可用差异。")
		}
		item = d.item(i)
		c.Key(item.Ref)
		mila.MediaCard(c, item)
	}
	ui.Text(c, "docs/media.md · MediaCard / ImagePreviewSurface；本例仅合成静态图片与手动回包。")
	c.Key("media-preview")
	mila.ImagePreviewSurface(c, &d.Preview, manual)
}

func (d *mediaDemo) item(i int) mila.MediaItem {
	d.ensureItems()
	item := d.Items[i]
	item.Ref.Window = fmt.Sprint("window-", d.Window)
	if i < 3 || i == 4 || i == 7 {
		item.Preview = func(ref mila.MediaRef) { d.Previews++; d.Last = ref.Position; d.Pending = d.Preview.Open(item) }
	}
	if i != 5 && i != 6 {
		item.Download = func(ref mila.MediaRef) { d.Downloads++; d.Last = ref.Position }
	}
	return item
}
