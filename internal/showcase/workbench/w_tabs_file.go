package workbench

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

// Each tab owns its draft, including when two sessions share a saved file.
// A save acknowledges an edit to the existing buffer. Only a revision from
// another writer should make the editor load a new baseline.
type workspaceFile struct {
	fileView                      threadpanel.FileViewState
	record                        *wbFileRecord
	savedRevision, bufferRevision int
}

func (f *workspaceFile) close() {
	f.fileView.Close()
	f.record = nil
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
	var snapshot *ui.Signal[*workspaceFileSnapshot]
	var docSig *ui.Signal[*threadpanel.FileDocument]
	buildDoc := func(rec *wbFileRecord) *threadpanel.FileDocument {
		if rec == nil {
			return nil
		}
		return &threadpanel.FileDocument{
			Path: rec.path, Revision: "rev-" + strconv.Itoa(f.bufferRevision),
			Content: rec.content, Language: rec.language, SizeLabel: rec.sizeLabel,
			Image: rec.image, ImageCaption: rec.imageCaption, ImageMetadata: rec.imageMetadata,
			Kind: rec.kind, Binary: rec.binary, ReadOnly: rec.readOnly,
		}
	}
	ui.WatchFunc(func() *workspaceFileSnapshot {
		rec := source()
		next := workspaceFileSnapshot{record: rec, editor: o.Prefs.Editor, autoSave: o.Prefs.AutoSave, disablePreview: o.Prefs.DisablePreview}
		if rec != nil {
			next.revision, next.readOnly, next.binary, next.kind = rec.revision, rec.readOnly, rec.binary, rec.kind
		}
		return &next
	}, func(next, _ *workspaceFileSnapshot) {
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
		doc := buildDoc(next.record)
		if snapshot == nil {
			snapshot = ui.NewSignal(next)
			docSig = ui.NewSignal(doc)
		} else {
			snapshot.Set(next)
			docSig.Set(doc)
			f.fileView.Refresh()
		}
	}, func(a, b *workspaceFileSnapshot) bool { return *a == *b })
	opts := o
	opts.RetainOnUnmount = true
	current := func() (*workspaceFileSnapshot, *wbFileRecord, bool) {
		if !alive || snapshot == nil {
			return nil, nil, false
		}
		snap := snapshot.Peek()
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
		if alive && f.record == rec && snapshot.Peek() == snap {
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
