package workbench

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

// Each tab owns its draft, including when two sessions share a saved file.
// A save acknowledges an edit to the existing buffer. Only a revision from
// another writer should make the editor load a new baseline.
type workspaceFile struct {
	fileView                      threadpanel.FileViewState
	record                        *wbFileRecord
	draftOwner                    *c1PanelsState
	savedRevision, bufferRevision int
}

func (f *workspaceFile) close() {
	f.setDraftOwner(nil)
	f.fileView.Reset()
	f.record = nil
}

// A retained tab can be unmounted while another session edits the same
// checkout. Count drafts until save, undo or close, without scanning sessions
// or copying the editor text on each keystroke.
func (f *workspaceFile) setDraftOwner(owner *c1PanelsState) {
	if owner == f.draftOwner {
		return
	}
	prev := f.draftOwner
	f.draftOwner = owner
	if prev != nil {
		f.record.tabDrafts--
		prev.gitChanged()
	}
	if owner != nil {
		f.record.tabDrafts++
		owner.gitChanged()
	}
}

func (f *workspaceFile) draftCheckout(p *c1PanelsState) *c1PanelsState {
	if f.record == nil || p.worktree == nil {
		return nil
	}
	if threadpanel.ResolveFileKind(f.record.path, f.record.kind) == threadpanel.FileKindMarkdown {
		if f.fileView.Markdown.Dirty() {
			return p
		}
	} else if buf := f.fileView.Code.Buffer; buf != nil && buf.Modified() {
		return p
	}
	return nil
}

type workspaceFileSnapshot struct {
	record                   *wbFileRecord
	revision                 int
	readOnly, binary         bool
	kind                     threadpanel.FileKind
	editor                   threadpanel.FilesEditorPrefs
	autoSave, disablePreview bool
}

func (f *workspaceFile) view(source func() *wbFileRecord, o threadpanel.FileViewOptions) {
	alive := true
	ui.OnCleanup(func() { alive = false })
	var snapshot *workspaceFileSnapshot
	var docSig *ui.Signal[*threadpanel.FileDocument]
	var cur, prev workspaceFileSnapshot
	var hasPrev bool
	wbWatchWhen(func() bool {
		rec := source()
		next := workspaceFileSnapshot{record: rec, editor: o.Prefs.Editor, autoSave: o.Prefs.AutoSave, disablePreview: o.Prefs.DisablePreview}
		if rec != nil {
			next.revision, next.readOnly, next.binary, next.kind = rec.revision, rec.readOnly, rec.binary, rec.kind
		}
		if !hasPrev || next != prev {
			hasPrev = true
			prev = next
			cur = next
			return true
		}
		return false
	}, func() {
		next := cur
		if f.record != next.record {
			if f.record != nil {
				f.close()
			}
			f.record = next.record
			f.bufferRevision = next.revision
		} else if next.revision != f.savedRevision {
			f.bufferRevision = next.revision
		}
		f.savedRevision = next.revision
		doc := next.record.document("rev-" + strconv.Itoa(f.bufferRevision))
		if snapshot == nil {
			snapshot = &next
			docSig = ui.NewSignal(doc)
		} else {
			snapshot = &next
			docSig.Set(doc)
			f.fileView.Refresh()
		}
	})
	opts := o
	opts.RetainOnUnmount = true
	current := func() (*workspaceFileSnapshot, *wbFileRecord, bool) {
		if !alive || snapshot == nil {
			return nil, nil, false
		}
		snap := snapshot
		rec := snap.record
		if rec == nil || source() != rec || f.record != rec ||
			rec.revision != snap.revision || rec.kind != snap.kind || rec.binary != snap.binary {
			return nil, nil, false
		}
		return snap, rec, true
	}
	opts.OnSave = func(path, content string) {
		snap, rec, ok := current()
		if !ok || path != rec.path || rec.readOnly || snap.readOnly {
			return
		}
		o.OnSave(path, content)
		if alive && f.record == rec && snapshot == snap {
			f.savedRevision = rec.revision
		}
	}
	opts.OnPrefsChange = func(next threadpanel.FilesPrefs) {
		if _, _, ok := current(); o.OnPrefsChange != nil && ok {
			o.OnPrefsChange(next)
		}
	}
	threadpanel.FileView(&f.fileView, docSig, opts).Key("b1-file-tab")
}
