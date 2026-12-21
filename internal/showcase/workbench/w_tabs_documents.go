package workbench

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (s *State) renderB1FileTab(locale string, tab *b1Tab) {
	panels := s.panels()
	key, path := s.b1.activeViewKey, tab.filePath
	current := func() bool { return s.isActivePanels(panels) && s.isActiveB1Tab(key, tab) }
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
		ScopeKey: panels.location.parent.worktreeViewKey(),
		RootPath: func() string {
			panels.filesRev.Get()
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
	ui.Watch(func() *c1PanelsState {
		return tab.draftCheckout(panels)
	}, func(owner, _ *c1PanelsState) {
		tab.setDraftOwner(owner)
	})
}

func (s *State) renderB1DiffTab(locale string, tab *b1Tab) {
	panels := s.panels()
	fileSig := ui.NewSignal[*threadpanel.ChangeFile](nil)
	ui.Watch(panels.changesRev.Get, func(_, _ uint64) {
		file, ok := panels.findChangeFileForScope(locale, tab.diffScope, tab.diffSHA, tab.filePath)
		if !ok {
			fileSig.Set(nil)
		} else if prev := fileSig.Peek(); prev == nil || *prev != file {
			fileSig.Set(&file)
		}
	})
	threadpanel.DiffView(&tab.diffView, fileSig, threadpanel.DiffViewOptions{
		ScopeKey: tab.id, MissingPath: prop.Str(tab.filePath),
	}).Key("b1-diff-tab")
}
