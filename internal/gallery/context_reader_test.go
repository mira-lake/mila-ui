package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestContextReaderDemo(t *testing.T) {
	d := newContextReaderDemo()
	d.Controls = true
	tt := ui.NewTester(d.View, 1280, 900)
	mustClick(t, tt, "刷新快照")
	original := d.Pending
	mustClick(t, tt, "会话 B")
	mustClick(t, tt, "交回读取")
	if d.Objects[0].Document().Snapshot.Ref == original.Read.Ref {
		t.Fatal("refresh did not adopt new snapshot")
	}
	if d.Objects[1].Document().Snapshot.Ref.Session != "会话 B" {
		t.Fatal("reply hit selected object")
	}
	mustClick(t, tt, "旧窗口迟到")
	if d.Last != "迟到接受：false" {
		t.Fatal("late accepted")
	}
	mustClick(t, tt, "读取正文")
	mustClick(t, tt, "交回读取")
	if len(d.Objects[1].Document().Entries) != 80 {
		t.Fatal("continuation remains fixed sample")
	}
}
func TestContextReaderVisualEvidence(t *testing.T) {
	dir := os.Getenv("CMP24_EVIDENCE")
	if dir == "" {
		t.Skip("set CMP24_EVIDENCE for images")
	}
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			d := newContextReaderDemo()
			h := 900
			if width == 390 {
				h = 844
			}
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(mila.Theme(dark)); d.View(c) }, width, h)
			tt.Frame()
			tt.Advance(time.Second)
			if err := contextReaderPNG(tt, fmt.Sprintf("%s/reader-%v-%d.png", dir, dark, width)); err != nil {
				t.Fatal(err)
			}
			d.Objects[0].Locate(d.Objects[0].Document().Snapshot.Ref, "tools")
			tt.Frame()
			tt.Advance(time.Second)
			if err := contextReaderPNG(tt, fmt.Sprintf("%s/tools-%v-%d.png", dir, dark, width)); err != nil {
				t.Fatal(err)
			}
			d.Objects[0].Locate(d.Objects[0].Document().Snapshot.Ref, "opaque")
			tt.Frame()
			tt.Advance(time.Second)
			if err := contextReaderPNG(tt, fmt.Sprintf("%s/opaque-%v-%d.png", dir, dark, width)); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func contextReaderPNG(tt *ui.Tester, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, tt.Image())
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func TestContextReaderGalleryKeepsReadingSpace(t *testing.T) {
	for _, width := range []int{1280, 390} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			s.Page = 45
			var viewport ui.Rect
			tt := ui.NewTester(func(c *ui.Context) { s.View(c); viewport = s.ContextReader.Objects[0].Scroll.Bounds(c) }, width, 844)
			tt.Frame()
			mustClick(t, tt, "分类与统计口径")
			tt.Advance(time.Second)
			tt.Frame()
			if viewport.H < 100 || viewport.Y+viewport.H > 824 {
				t.Fatalf("reader outside bounded gallery: %+v", viewport)
			}
		})
	}
}
