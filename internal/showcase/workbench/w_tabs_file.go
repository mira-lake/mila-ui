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
		if snapshot == nil {
			snapshot = ui.NewSignal(next)
		} else {
			snapshot.Set(next)
		}
	}, func(a, b *workspaceFileSnapshot) bool { return *a == *b })
	threadpanel.FileView(&f.fileView, nil, threadpanel.FileViewOptions{
		RetainOnUnmount: true,
		Snapshot: func() (*threadpanel.FileDocument, threadpanel.FileViewOptions) {
			snap := snapshot.Get()
			rec := snap.record
			if rec == nil {
				return nil, o
			}
			doc := &threadpanel.FileDocument{
				Path: rec.path, Revision: "rev-" + strconv.Itoa(f.bufferRevision),
				Content: rec.content, Language: rec.language, SizeLabel: rec.sizeLabel,
				Image: rec.image, ImageCaption: rec.imageCaption, ImageMetadata: rec.imageMetadata,
				Kind: rec.kind, Binary: rec.binary, ReadOnly: rec.readOnly,
			}
			opts := o
			prefs := *o.Prefs
			opts.Prefs = &prefs
			current := func() bool {
				return alive && snapshot.Peek() == snap && source() == rec && f.record == rec && rec.path == doc.Path &&
					rec.revision == snap.revision && rec.kind == snap.kind && rec.binary == snap.binary
			}
			opts.OnSave = func(path, content string) {
				if path != doc.Path || !current() || rec.readOnly || snap.readOnly {
					return
				}
				o.OnSave(path, content)
				if alive && f.record == rec && snapshot.Peek() == snap {
					f.savedRevision = rec.revision
				}
			}
			opts.OnPrefsChange = func(next threadpanel.FilesPrefs) {
				if o.OnPrefsChange != nil && current() {
					o.OnPrefsChange(next)
				}
			}
			return doc, opts
		},
	}).Key("b1-file-tab")
}
