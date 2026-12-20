package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (s *State) renderB1FileTab(locale string, tab *b1Tab, reduced bool) {
	panels := s.panels()
	key, path := s.b1.activeViewKey, tab.filePath
	current := func() bool { return s.isActivePanels(panels) && s.isActiveB1Tab(key, tab) }
	wbWithReduced(reduced, func() {
		// FileView cancels composition when it detaches. Recheck the retained
		// buffer after its cleanup, including text that predates the mark.
		ui.OnCleanup(func() { tab.setDraftOwner(tab.draftCheckout(panels)) })
		tab.workspaceFile.view(func() *wbFileRecord {
			s.observeWorkspace()
			return panels.files[path]
		}, threadpanel.FileViewOptions{
			Prefs: &panels.filesPrefs,
			OnPrefsChange: func(next threadpanel.FilesPrefs) {
				if current() {
					p := &panels.filesPrefs
					p.Editor, p.DisablePreview, p.AutoSave = next.Editor, next.DisablePreview, next.AutoSave
					s.workspaceChanged()
				}
			},
			RootPath: func() string {
				panels.observeFiles()
				return panels.location.directory
			},
			MissingPath:  prop.Str(path),
			OriginSource: "wb-b1-tab", OriginItem: tab.id,
			OnSave: func(filePath, content string) {
				if filePath == path && tab.filePath == path && current() {
					panels.saveFile(path, content)
					s.workspaceChanged()
				}
			},
			RenderHTML: func(doc threadpanel.FileDocument) {
				if rec := panels.files[path]; rec != nil && rec.path == doc.Path {
					panels.renderSampleHTMLPreview(locale, rec)
				}
			},
		})
		if panels.worktree != nil {
			ui.Watch(func() *c1PanelsState {
				s.observeWorkspace()
				if code := &tab.fileView.Code; code.Buffer != nil {
					code.Version()
				}
				return tab.draftCheckout(panels)
			}, func(owner, _ *c1PanelsState) {
				tab.setDraftOwner(owner)
			})
		}
	}, style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
}

func (s *State) renderB1DiffTab(locale string, tab *b1Tab, reduced bool) {
	panels := s.panels()
	change := ui.NewMemoFunc(func() *threadpanel.ChangeFile {
		s.observeWorkspace()
		file, _ := panels.findChangeFileForScope(locale, tab.diffScope, tab.diffSHA, tab.filePath)
		return &file
	}, func(a, b *threadpanel.ChangeFile) bool { return *a == *b })
	var fileSig *ui.Signal[*threadpanel.ChangeFile]
	ui.Watch(change.Get, func(file, _ *threadpanel.ChangeFile) {
		var next *threadpanel.ChangeFile
		if file != nil && file.Path != "" {
			next = file
		}
		if fileSig == nil {
			fileSig = ui.NewSignal(next)
		} else {
			fileSig.Set(next)
		}
	})
	wbWithReduced(reduced, func() {
		threadpanel.DiffView(&tab.diffView, fileSig, threadpanel.DiffViewOptions{
			ScopeKey: tab.id, MissingPath: prop.Str(tab.filePath),
		}).Key("b1-diff-tab")
	}, style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
}

func (s *State) renderB1ArtifactTab(locale string, tab *b1Tab, reduced bool) {
	panels := s.panels()
	type preview struct {
		title    string
		kind     threadpanel.ArtifactKind
		revision threadpanel.ArtifactRevision
	}
	current := ui.NewMemoFunc(func() *preview {
		s.observeWorkspace()
		art, ok := panels.findArtifact(locale, tab.artifactID)
		if !ok {
			return &preview{}
		}
		rev, _ := panels.artifacts.ActiveRevision(art)
		return &preview{art.Title, art.Kind, rev}
	}, func(a, b *preview) bool { return *a == *b })
	var artSig *ui.Signal[*threadpanel.Artifact]
	ui.Watch(current.Get, func(p, _ *preview) {
		var next *threadpanel.Artifact
		if p != nil && *p != (preview{}) {
			next = &threadpanel.Artifact{ID: tab.artifactID, Title: p.title, Kind: p.kind}
		}
		if artSig == nil {
			artSig = ui.NewSignal(next)
		} else {
			artSig.Set(next)
		}
	})
	wbWithReduced(reduced, func() {
		threadpanel.ArtifactView(&tab.artifactView, artSig, threadpanel.ArtifactViewOptions{
			Revision: func() threadpanel.ArtifactRevision { return current.Get().revision },
		}).Key("b1-artifact-tab")
	}, style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0))
}
