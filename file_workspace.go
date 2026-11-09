package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

// FileWorkspace is session/window-local. Hide does not close items or cancel work.
// Permanent destruction must Close all documents and drop host references.
type FileWorkspace struct {
	Items                   []*FileDocument
	Current                 *FileDocument
	ListOpen, LeaveOpen     bool
	ListScroll, LeaveScroll ui.ScrollState
	PendingClose            *FileDocument
	leaving                 bool
}

func (w *FileWorkspace) Open(ref FileRef) *FileDocument {
	for _, d := range w.Items {
		if d.Ref == ref {
			w.Current = d
			return d
		}
	}
	d := NewFileDocument(ref)
	w.Items = append(w.Items, d)
	w.Current = d
	return d
}
func (w *FileWorkspace) RequestClose(d *FileDocument) bool {
	if d == nil || d.Feedback == Saving || d.Feedback == SaveUnknown {
		return false
	}
	if d.Dirty() {
		w.leaving = false
		w.PendingClose = d
		w.LeaveOpen = true
		return false
	}
	return w.close(d)
}
func (w *FileWorkspace) close(d *FileDocument) bool {
	for i, item := range w.Items {
		if item == d {
			if w.Current == d {
				w.Current = nil
				if i+1 < len(w.Items) {
					w.Current = w.Items[i+1]
				} else if i > 0 {
					w.Current = w.Items[i-1]
				}
			}
			d.Close()
			w.Items = append(w.Items[:i], w.Items[i+1:]...)
			return true
		}
	}
	return false
}
func (w *FileWorkspace) CanLeave() bool {
	for _, d := range w.Items {
		if d.Protected() {
			return false
		}
	}
	return true
}
func (w *FileWorkspace) RequestLeave() bool {
	if w.CanLeave() {
		return true
	}
	w.leaving = true
	w.PendingClose = nil
	w.LeaveOpen = true
	return false
}
func (w *FileWorkspace) CancelLeave() { w.LeaveOpen = false; w.PendingClose = nil; w.leaving = false }

// FinishLeave is called explicitly after save receipts; newer drafts keep it open.
func (w *FileWorkspace) FinishLeave() bool {
	if w.leaving {
		if !w.CanLeave() {
			return false
		}
		w.CancelLeave()
		return true
	}
	d := w.PendingClose
	if d == nil || d.Protected() {
		return false
	}
	w.close(d)
	w.CancelLeave()
	return true
}
func (w *FileWorkspace) DiscardLeave() bool {
	if w.leaving {
		for _, d := range w.Items {
			if d.Feedback == Saving || d.Feedback == SaveUnknown {
				return false
			}
		}
		for _, d := range w.Items {
			d.Discard()
		}
		w.CancelLeave()
		return true
	}
	d := w.PendingClose
	if d == nil || !d.Discard() {
		return false
	}
	w.close(d)
	w.CancelLeave()
	return true
}

type FileWorkspaceOptions struct {
	Narrow, Expanded    bool
	Reader              FileReaderOptions
	Expand, Back, Leave func()
}

// FileWorkspaceView keeps every editor mounted under its original key. Host Back
// carries explicit layout/focus navigation, never inferred from a late reply.
func FileWorkspaceView(c *ui.Context, w *FileWorkspace, o FileWorkspaceOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
		title := "文件"
		if w.Current != nil {
			title = w.Current.Ref.Path
		}
		PanelHeader(c, PanelHeaderOptions{Title: title, Narrow: o.Narrow, Expanded: o.Expanded, Expand: o.Expand, Close: func() {
			if w.Current != nil {
				w.RequestClose(w.Current)
				if w.Current == nil && o.Back != nil {
					o.Back()
				}
			}
		}, Actions: func() {
			size := Small.Height()
			if o.Narrow {
				size = 32
			}
			StyleButton(c, ui.Button(c, fmt.Sprint(len(w.Items))), ButtonStyle{Size: Small, Variant: Quiet}).Size(size, size).Label(fmt.Sprintf("全部已打开文件，共 %d 项", len(w.Items))).OnClick(func() { w.ListOpen = true })
		}})
		for _, d := range w.Items {
			c.Key(d.Ref)
			ui.Column(c).Hidden(w.Current != d).FillWidth().MinWidth(0).Children(func() { FileReader(c, d, o.Reader) })
		}
		if w.Current == nil {
			ui.Text(c, "返回对话 · 没有已打开文件")
		}
		c.Key("open-items")
		Surface(c, &w.ListOpen, SurfaceOptions{Label: "全部已打开文件"}, nil, func() {
			for _, d := range w.Items {
				c.Key(d.Ref)
				ui.Column(c).FillWidth().Gap(SpaceMicro).Children(func() {
					label := d.Ref.Path
					if d == w.Current {
						label = "当前 · " + label
					}
					if d.Dirty() {
						label += " · 未保存"
					}
					StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Quiet}).OnClick(func() { w.Current = d; w.ListOpen = false })
					ui.Text(c, d.Ref.Server+" / "+d.Ref.Session).FontSize(FontCaption)
					StyleButton(c, ui.Button(c, "关闭此文件"), ButtonStyle{Size: Small}).Disabled(d.Feedback == Saving || d.Feedback == SaveUnknown).OnClick(func() { w.RequestClose(d) })
				})
			}
		}, nil, &w.ListScroll)
		c.Key("file-leave")
		Surface(c, &w.LeaveOpen, SurfaceOptions{Label: "有未保存文件"}, nil, func() {
			ui.Text(c, "未保存修改仍保留；保存成功后继续，未知结果请核对原请求。")
			for _, d := range w.Items {
				if d.Protected() {
					ui.Text(c, d.Ref.Path).Selectable()
				}
			}
		}, func() {
			ActionGroup(c).Children(func() {
				StyleButton(c, ui.Button(c, "取消"), ButtonStyle{}).OnClick(w.CancelLeave)
				StyleButton(c, ui.Button(c, "舍弃并离开"), ButtonStyle{Variant: Danger}).OnClick(func() {
					leaving := w.leaving
					if w.DiscardLeave() {
						if leaving && o.Leave != nil {
							o.Leave()
						} else if w.Current == nil && o.Back != nil {
							o.Back()
						}
					}
				})
				StyleButton(c, ui.Button(c, "保存修改"), ButtonStyle{Variant: Primary}).Disabled(o.Reader.Save == nil).OnClick(func() {
					for _, d := range w.Items {
						if w.leaving || w.PendingClose == d {
							if t, ok := d.BeginSave(); ok {
								o.Reader.Save(t)
							}
						}
					}
				})
				StyleButton(c, ui.Button(c, "已核对，继续"), ButtonStyle{}).OnClick(func() {
					leaving := w.leaving
					if w.FinishLeave() {
						if leaving && o.Leave != nil {
							o.Leave()
						} else if w.Current == nil && o.Back != nil {
							o.Back()
						}
					}
				})
			})
		}, &w.LeaveScroll)
	})
}

// SuspendReads accompanies host hiding, pause, disconnect or session switching.
// It never cancels execution or changes editor buffers and unresolved saves.
func (w *FileWorkspace) SuspendReads() {
	for _, d := range w.Items {
		d.CancelRead()
	}
}
