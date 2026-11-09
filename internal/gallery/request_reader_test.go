package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestRequestReaderDemo(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, w := range []int{390, 1280} {
			d := newRequestReaderDemo()
			var scroll ui.ScrollState
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(dark))
				ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() { d.View(c) })
			}, w, 900)
			if !tt.HasText("宽屏阅读") || !tt.HasText("窄屏队列") {
				t.Fatal("completed original options lost")
			}
			r, _ := d.Reader.Fields[0].Reading.BeginRead()
			d.Reads = append(d.Reads, mila.RequestRead{Ref: d.Reader.Ref, Field: "raw", Read: r})
			d.reply(true)
			if d.Reader.Fields[0].Reading.Failure == "" {
				t.Fatal("read failure not retained")
			}
			shot(t, tt, fmt.Sprintf("g04-request-%d-%v", w, dark))
		}
	}
}
