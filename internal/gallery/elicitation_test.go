package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestElicitationGallery(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			for kind := 0; kind < 3; kind++ {
				s := New()
				s.Page = 41
				s.Dark = dark
				s.Elicitation.Kind = kind
				h := 900
				if w == 390 {
					h = 844
				}
				tt := ui.NewTester(s.View, w, h)
				save := func(suffix string) {
					if dir := os.Getenv("ELICITATION_EVIDENCE"); dir != "" {
						f, e := os.Create(filepath.Join(dir, fmt.Sprintf("elicitation-%d-%v-%d-%s.png", kind, dark, w, suffix)))
						if e != nil {
							t.Fatal(e)
						}
						if e = png.Encode(f, tt.Image()); e != nil {
							t.Fatal(e)
						}
						if e = f.Close(); e != nil {
							t.Fatal(e)
						}
					}
				}
				save("top")
				if kind == 2 {
					if _, ok := tt.Find("提交回答"); ok {
						t.Fatal("unsupported decisions")
					}
				}
				for i := 0; i < 8; i++ {
					b, ok := tt.Find("请求详情")
					if ok && b.Y+b.H < float32(h)-20 {
						break
					}
					tt.Scroll(float32(w-20), float32(h-80), 0, 150)
					tt.Frame()
				}
				save("bottom")
				if e := tt.Click("请求详情"); e != nil {
					t.Fatal(e)
				}
				tt.Advance(250 * time.Millisecond)
				save("detail")
				if s.Elicitation.Sends+s.Elicitation.Opens != 0 {
					t.Fatal("render/read acted")
				}
			}
		}
	}
}
