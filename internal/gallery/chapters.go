package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strconv"
	"strings"
)

type chaptersDemo struct {
	State   mila.ChapterNavigationState
	Entries []mila.ChapterEntry
	All     []mila.ChapterEntry
	Last    string
}

func newChapters() *chaptersDemo {
	d := &chaptersDemo{State: mila.ChapterNavigationState{Open: true}}
	for n := 1; n <= 9; n++ {
		e := mila.ChapterEntry{Ref: mila.ChapterRef{Session: "session", Round: fmt.Sprint(n), Window: "w-1", Source: "index", Version: "1"}, Number: n, Original: fmt.Sprint("第", n, "轮原话"), AssistantExcerpt: "真实助手摘录第一行\n第二行\n不展示第三行"}
		if n == 2 || n == 6 {
			e.Ref.Chapter = fmt.Sprint("chapter-", n)
			e.Title = "同名章节"
			e.Summary = "原说明"
			e.CanEdit = true
			e.CanRemove = true
		}
		d.Entries = append(d.Entries, e)
	}
	d.All = d.Entries
	return d
}
func (d *chaptersDemo) View(c *ui.Context) {
	width, _ := c.Size()
	mila.ChapterNavigation(c, &d.State, mila.ChapterNavigationOptions{Entries: d.Entries, Coverage: "已索引第 1—9 轮 · 全部合成目录", TitleLimit: 40, DescriptionLimit: 200, Narrow: width < 720,
		Select: func(r mila.ChapterRef) { d.Last = "定位原轮 " + r.Round }, Search: func(q string) { d.filter(q); d.Last = "全索引原话查询：" + q }, JumpNumber: func(n string) {
			number, err := strconv.Atoi(n)
			if err != nil || number < 1 || number > len(d.All) {
				d.Last = "轮号不存在"
				return
			}
			d.Last = "定位原轮：" + d.All[number-1].Ref.Round
		}, Refresh: func() { d.Last = "刷新原索引，保原列表" },
		Edit: func(e mila.ChapterEdit) {
			for i := range d.All {
				p := &d.All[i]
				if p.Ref == e.Ref {
					if e.Remove {
						p.Ref.Chapter = ""
						p.Title = ""
						p.Summary = ""
						p.CanEdit = false
						p.CanRemove = false
					} else {
						p.Title = e.Title
						if e.Description.Replace {
							p.Summary = e.Description.Text
						}
					}
				}
			}
			d.filter(d.State.Query)
			d.Last = "合成宿主确认章节意图；轮次仍存在"
		},
	}).Grow(1).MinHeight(0)
	ui.Text(c, d.Last).FontSize(mila.FontCaption)
}

func (d *chaptersDemo) filter(query string) {
	d.Entries = nil
	for _, e := range d.All {
		if query == "" || strings.Contains(e.Original, query) {
			d.Entries = append(d.Entries, e)
		}
	}
}
