package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func (d *WorkbenchScenesDemo) names(c *ui.Context, s *workbenchSession) {
	n := &s.Names.Objects[0]
	for _, field := range []struct {
		key, label string
		value      *editDemoValue
	}{{"name", "会话名称", &n.Name}, {"prefix", "项目前缀", &n.Prefix}, {"emoji", "完整表情", &n.Emoji}} {
		c.Key(field.key)
		v := field.value
		opts := mila.ValueEditOptions{Label: field.label, ConfirmedText: "已确认：" + v.Saved, State: v.State, Edited: func() {
			if v.State != mila.Saving && v.State != mila.SaveUnknown {
				v.State = mila.Unsaved
			}
		}, Save: mila.EditAction{Label: "保存", Run: func() {
			v.Pending = v.Draft
			v.State = mila.Saving
			snapshot := v.Pending
			d.publish(func() {
				v.Saved = snapshot
				v.State = mila.Confirmed
				if v.Draft != snapshot {
					v.State = mila.Unsaved
				}
				if field.key == "name" {
					s.Title = snapshot
				}
			})
		}}}
		switch field.key {
		case "name":
			mila.NameEditor(c, &v.Draft, mila.NameEditOptions{ValueEditOptions: opts, Prefix: n.Prefix.Saved, InsertLabel: "填入前缀"})
		case "emoji":
			mila.EmojiEditor(c, &v.Draft, mila.EmojiEditOptions{ValueEditOptions: opts, Candidates: []string{"👩🏽‍💻", "🌊", "🇨🇳"}, RemoveLabel: "移除"})
		default:
			mila.ValueEditor(c, &v.Draft, opts, nil)
		}
	}
}
func (d *WorkbenchScenesDemo) directory(c *ui.Context) {
	r := &d.Directory
	mila.DirectoryPicker(c, &r.Open, &r.Draft, &r.View, mila.DirectoryOptions{Labels: mila.DirectoryLabels{Title: "服务器目录", Server: "服务器", Purpose: "用途", Path: "绝对路径", Go: "前往", Parent: "上一级", Close: "关闭", Cancel: "取消", Use: "使用此目录", Adopted: "已采用", Listing: "当前列表", Position: "本次候选"}, Server: "synthetic-node", Purpose: "仅本次准备选择", AdoptedPath: r.Targets[0].Adopted, ListingPath: r.Listing, Parent: r.Parent, Entries: r.Entries, Confirmed: r.Confirmed, CanUse: r.CanUse, Loading: r.Loading, Error: r.Error, Navigate: func(path string) { r.request(path); q := r.Pending; d.publish(func() { r.reply(q, "ok") }) }, Cancel: r.cancel, Use: func(path string) {
		r.Targets[0].Adopted = path
		r.Open = false
		r.Epoch++
		d.Last = "本次目录候选：" + path + "；实际 cwd 未改变"
	}})
}
