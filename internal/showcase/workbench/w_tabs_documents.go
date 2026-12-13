package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (s *State) renderB1FileTab(locale string, tab *b1Tab, reduced bool) {
	key, path := s.b1.activeViewKey, tab.filePath
	tab.workspaceFile.view(func() *wbFileRecord {
		s.observeWorkspace()
		return s.c1.files[path]
	}, threadpanel.FileViewOptions{
		Prefs: &s.c1.filesPrefs,
		OnPrefsChange: func(next threadpanel.FilesPrefs) {
			if s.isActiveB1Tab(key, tab) {
				p := &s.c1.filesPrefs
				p.Editor, p.DisablePreview, p.AutoSave = next.Editor, next.DisablePreview, next.AutoSave
				s.workspaceChanged()
			}
		},
		RootPath: wbWorkspaceRootPath, MissingPath: path,
		OriginSource: "wb-b1-tab", OriginItem: tab.id, ReduceMotion: reduced,
		OnSave: func(filePath, content string) {
			if filePath == path && tab.filePath == path && s.isActiveB1Tab(key, tab) {
				s.c1.saveFile(path, content)
				s.workspaceChanged()
			}
		},
		RenderHTML: func(doc threadpanel.FileDocument) {
			if rec := s.c1.files[path]; rec != nil && rec.path == doc.Path {
				s.c1.renderSampleHTMLPreview(locale, rec)
			}
		},
	})
}

func (s *State) renderB1DiffTab(locale string, tab *b1Tab, reduced bool) {
	change := ui.NewMemoFunc(func() *threadpanel.ChangeFile {
		s.observeWorkspace()
		file, _ := s.c1.findChangeFileForScope(locale, tab.diffScope, tab.diffSHA, tab.filePath)
		return &file
	}, func(a, b *threadpanel.ChangeFile) bool { return *a == *b })
	threadpanel.DiffView(&tab.diffView, nil, threadpanel.DiffViewOptions{
		Snapshot: func() (*threadpanel.ChangeFile, threadpanel.DiffViewOptions) {
			opts := threadpanel.DiffViewOptions{ScopeKey: tab.id, MissingPath: tab.filePath, ReduceMotion: reduced}
			file := change.Get()
			if file.Path == "" {
				return nil, opts
			}
			return file, opts
		},
	}).Key("b1-diff-tab")
}

func (s *State) renderB1ArtifactTab(locale string, tab *b1Tab, reduced bool) {
	type preview struct {
		title    string
		kind     threadpanel.ArtifactKind
		revision threadpanel.ArtifactRevision
	}
	current := ui.NewMemoFunc(func() *preview {
		s.observeWorkspace()
		art, ok := s.c1.findArtifact(locale, tab.artifactID)
		if !ok {
			return &preview{}
		}
		rev, _ := s.c1.artifacts.ActiveRevision(art)
		return &preview{art.Title, art.Kind, rev}
	}, func(a, b *preview) bool { return *a == *b })
	threadpanel.ArtifactView(&tab.artifactView, nil, threadpanel.ArtifactViewOptions{
		Snapshot: func() (*threadpanel.Artifact, threadpanel.ArtifactViewOptions) {
			p := *current.Get()
			opts := threadpanel.ArtifactViewOptions{Revision: p.revision, ReduceMotion: reduced}
			if p == (preview{}) {
				return nil, opts
			}
			return &threadpanel.Artifact{ID: tab.artifactID, Title: p.title, Kind: p.kind}, opts
		},
	}).Key("b1-artifact-tab")
}
