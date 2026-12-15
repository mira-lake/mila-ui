package gallery

import (
	"strings"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

type pathDemoTree struct {
	dirs      map[string][]pathpicker.Entry
	statuses  map[string]pathpicker.LoadStatus
	favorites []pathpicker.Place
	recent    []pathpicker.Place
	shortcuts []pathpicker.Place
	homePath  string
	style     pathpicker.PathStyle
}

func newPathDemoTree(windows bool) *pathDemoTree {
	if windows {
		return &pathDemoTree{
			style:    pathpicker.PathStyleWindows,
			homePath: `C:\Workspaces`,
			shortcuts: []pathpicker.Place{
				{Label: "Workspaces", Path: `C:\Workspaces`, Icon: icons.Home()},
				{Label: `C:\`, Path: `C:\`, Icon: icons.HardDrive()},
				{Label: `D:\Builds`, Path: `D:\Builds`, Icon: icons.Folder()},
			},
			favorites: []pathpicker.Place{
				{Label: "mila-ui", Path: `C:\Workspaces\mila-ui`, GitBranch: "main"},
				{Label: "atlas-api", Path: `C:\Workspaces\atlas-api`, GitBranch: "feat/sync"},
			},
			recent: []pathpicker.Place{
				{Label: "orbit-web", Path: `C:\Workspaces\orbit-web`},
				{Label: "ui", Path: `C:\Workspaces\mila-ui\ui`},
			},
			dirs: map[string][]pathpicker.Entry{
				`C:\`: {
					{Name: "Workspaces", IsDir: true},
					{Name: "Tools", IsDir: true},
					{Name: "SystemLocked", IsDir: true},
				},
				`C:\Workspaces`: {
					{Name: "mila-ui", IsDir: true, GitRepo: true, GitBranch: "main", Favorite: true},
					{Name: "atlas-api", IsDir: true, GitRepo: true, GitBranch: "feat/sync", Favorite: true},
					{Name: "orbit-web", IsDir: true, GitRepo: true, GitBranch: "release/2.4"},
					{Name: "empty-sandbox", IsDir: true},
					{Name: ".cache", IsDir: true, Hidden: true},
					{Name: "workspace.json", IsDir: false, Size: 1420},
					{Name: "README.md", IsDir: false, Size: 4820},
				},
				`C:\Workspaces\mila-ui`: {
					{Name: "ui", IsDir: true},
					{Name: "docs", IsDir: true},
					{Name: "scripts", IsDir: true},
					{Name: ".git", IsDir: true, Hidden: true},
					{Name: "go.mod", IsDir: false, Size: 980},
					{Name: "README.md", IsDir: false, Size: 11264},
				},
				`C:\Workspaces\mila-ui\ui`: {
					{Name: "pathpicker", IsDir: true},
					{Name: "composer", IsDir: true},
					{Name: "theme", IsDir: true},
				},
				`C:\Workspaces\atlas-api`: {
					{Name: "cmd", IsDir: true},
					{Name: "internal", IsDir: true},
					{Name: ".env", IsDir: false, Hidden: true, Size: 410},
					{Name: "config.yaml", IsDir: false, Size: 2340},
					{Name: "Dockerfile", IsDir: false, Size: 680},
				},
				`C:\Workspaces\orbit-web`: {
					{Name: "src", IsDir: true},
					{Name: "package.json", IsDir: false, Size: 1890},
					{Name: "tsconfig.json", IsDir: false, Size: 740},
				},
				`C:\Workspaces\empty-sandbox`: {},
				`C:\Tools`: {
					{Name: "cli", IsDir: true},
				},
				`D:\Builds`: {
					{Name: "release", IsDir: true},
					{Name: "artifacts.json", IsDir: false, Size: 3120},
				},
			},
			statuses: map[string]pathpicker.LoadStatus{
				`C:\SystemLocked`: pathpicker.LoadPermissionDenied,
			},
		}
	}

	return &pathDemoTree{
		style:    pathpicker.PathStylePOSIX,
		homePath: "~",
		shortcuts: []pathpicker.Place{
			{Label: "Home", Path: "~", Icon: icons.Home()},
			{Label: "workspaces", Path: "~/workspaces", Icon: icons.Folder()},
			{Label: "/opt/services", Path: "/opt/services", Icon: icons.HardDrive()},
		},
		favorites: []pathpicker.Place{
			{Label: "mila-ui", Path: "~/workspaces/mila-ui", GitBranch: "main"},
			{Label: "atlas-api", Path: "~/workspaces/atlas-api", GitBranch: "feat/sync"},
		},
		recent: []pathpicker.Place{
			{Label: "orbit-web", Path: "~/workspaces/orbit-web"},
			{Label: "pathpicker", Path: "~/workspaces/mila-ui/ui/pathpicker"},
		},
		dirs: map[string][]pathpicker.Entry{
			"~": {
				{Name: "workspaces", IsDir: true},
				{Name: "configs", IsDir: true},
				{Name: "restricted", IsDir: true},
				{Name: ".config", IsDir: true, Hidden: true},
				{Name: ".zshrc", IsDir: false, Hidden: true, Size: 1240},
			},
			"~/workspaces": {
				{Name: "mila-ui", IsDir: true, GitRepo: true, GitBranch: "main", Favorite: true},
				{Name: "atlas-api", IsDir: true, GitRepo: true, GitBranch: "feat/sync", Favorite: true},
				{Name: "orbit-web", IsDir: true, GitRepo: true, GitBranch: "release/2.4"},
				{Name: "data-pipeline", IsDir: true, GitRepo: true, GitBranch: "main"},
				{Name: "empty-sandbox", IsDir: true},
				{Name: ".cache", IsDir: true, Hidden: true},
				{Name: "workspace.json", IsDir: false, Size: 1420},
				{Name: "README.md", IsDir: false, Size: 4820},
			},
			"~/workspaces/mila-ui": {
				{Name: "ui", IsDir: true},
				{Name: "docs", IsDir: true},
				{Name: "internal", IsDir: true},
				{Name: "scripts", IsDir: true},
				{Name: ".git", IsDir: true, Hidden: true},
				{Name: ".github", IsDir: true, Hidden: true},
				{Name: "go.mod", IsDir: false, Size: 980},
				{Name: "README.md", IsDir: false, Size: 11264},
				{Name: "mygo.json", IsDir: false, Size: 612},
			},
			"~/workspaces/mila-ui/ui": {
				{Name: "pathpicker", IsDir: true},
				{Name: "composer", IsDir: true},
				{Name: "filetree", IsDir: true},
				{Name: "theme", IsDir: true},
			},
			"~/workspaces/mila-ui/ui/pathpicker": {
				{Name: "doc.go", IsDir: false, Size: 1180},
				{Name: "browser.go", IsDir: false, Size: 18420},
				{Name: "dialog.go", IsDir: false, Size: 4210},
				{Name: "input.go", IsDir: false, Size: 12960},
			},
			"~/workspaces/mila-ui/docs": {
				{Name: "components", IsDir: true},
				{Name: "README.md", IsDir: false, Size: 1420},
			},
			"~/workspaces/mila-ui/docs/components": {
				{Name: "path-picker.md", IsDir: false, Size: 4320},
				{Name: "composer.md", IsDir: false, Size: 22100},
			},
			"~/workspaces/atlas-api": {
				{Name: "cmd", IsDir: true},
				{Name: "internal", IsDir: true},
				{Name: ".env", IsDir: false, Hidden: true, Size: 410},
				{Name: "config.yaml", IsDir: false, Size: 2340},
				{Name: "schema.sql", IsDir: false, Size: 5890},
				{Name: "Dockerfile", IsDir: false, Size: 680},
			},
			"~/workspaces/orbit-web": {
				{Name: "src", IsDir: true},
				{Name: "package.json", IsDir: false, Size: 1890},
				{Name: "tsconfig.json", IsDir: false, Size: 740},
			},
			"~/workspaces/data-pipeline": {
				{Name: "jobs", IsDir: true},
				{Name: "Makefile", IsDir: false, Size: 1520},
				{Name: "pipeline.toml", IsDir: false, Size: 2140},
			},
			"~/workspaces/empty-sandbox": {},
			"~/configs": {
				{Name: "settings.json", IsDir: false, Size: 1640},
				{Name: "profiles.yaml", IsDir: false, Size: 2980},
				{Name: "theme.toml", IsDir: false, Size: 820},
			},
			"/": {
				{Name: "opt", IsDir: true},
				{Name: "var", IsDir: true},
			},
			"/opt": {
				{Name: "services", IsDir: true},
			},
			"/opt/services": {
				{Name: "api-server", IsDir: true, GitRepo: true, GitBranch: "prod"},
				{Name: "worker", IsDir: true, GitRepo: true, GitBranch: "main"},
				{Name: "deploy.yaml", IsDir: false, Size: 1920},
			},
		},
		statuses: map[string]pathpicker.LoadStatus{
			"~/restricted": pathpicker.LoadPermissionDenied,
		},
	}
}

func (t *pathDemoTree) resultFor(req pathpicker.LoadRequest) pathpicker.DirectoryResult {
	if st, ok := t.statuses[req.Path]; ok {
		return pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    st,
		}
	}
	entries, ok := t.dirs[req.Path]
	if !ok {
		return pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    pathpicker.LoadNotFound,
		}
	}
	cloned := make([]pathpicker.Entry, len(entries))
	copy(cloned, entries)
	return pathpicker.DirectoryResult{
		RequestID: req.RequestID,
		Path:      req.Path,
		Status:    pathpicker.LoadReady,
		Entries:   cloned,
	}
}

func (t *pathDemoTree) createDir(req pathpicker.CreateRequest, locale string) pathpicker.CreateResult {
	if _, ok := t.dirs[req.ParentPath]; !ok {
		return pathpicker.CreateResult{
			RequestID:    req.RequestID,
			ParentPath:   req.ParentPath,
			ErrorMessage: galleryText(locale, "pathPickerParentMissing", map[string]any{"path": req.ParentPath}),
		}
	}
	entry := pathpicker.Entry{
		Name:  req.Name,
		Path:  req.FullPath,
		IsDir: true,
	}
	t.dirs[req.ParentPath] = append(t.dirs[req.ParentPath], entry)
	if _, exists := t.dirs[req.FullPath]; !exists {
		t.dirs[req.FullPath] = []pathpicker.Entry{}
	}
	return pathpicker.CreateResult{
		RequestID:   req.RequestID,
		ParentPath:  req.ParentPath,
		CreatedPath: req.FullPath,
		Entry:       &entry,
	}
}

func (t *pathDemoTree) toggleFavorite(path string, fav bool) {
	if fav {
		for _, p := range t.favorites {
			if p.Path == path {
				return
			}
		}
		label := path
		if idx := strings.LastIndexAny(path, `/\`); idx >= 0 && idx+1 < len(path) {
			label = path[idx+1:]
		}
		t.favorites = append(t.favorites, pathpicker.Place{Label: label, Path: path})
	} else {
		t.favorites = deletePlaceByPath(t.favorites, path)
	}
	for dir, entries := range t.dirs {
		for i := range entries {
			full := entries[i].Path
			if full == "" {
				sep := "/"
				if t.style == pathpicker.PathStyleWindows {
					sep = `\`
				}
				if strings.HasSuffix(dir, sep) {
					full = dir + entries[i].Name
				} else {
					full = dir + sep + entries[i].Name
				}
			}
			if full == path {
				entries[i].Favorite = fav
			}
		}
	}
}

func (t *pathDemoTree) pushRecent(path string) {
	label := path
	if idx := strings.LastIndexAny(path, `/\`); idx >= 0 && idx+1 < len(path) {
		label = path[idx+1:]
	}
	t.recent = deletePlaceByPath(t.recent, path)
	t.recent = append([]pathpicker.Place{{Label: label, Path: path}}, t.recent...)
	if len(t.recent) > 4 {
		t.recent = t.recent[:4]
	}
}

func deletePlaceByPath(places []pathpicker.Place, path string) []pathpicker.Place {
	kept := places[:0]
	for _, p := range places {
		if p.Path != path {
			kept = append(kept, p)
		}
	}
	clear(places[len(kept):])
	return kept
}
