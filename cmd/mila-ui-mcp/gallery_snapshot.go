package main

import (
	"encoding/json"
	"fmt"
)

const gallerySnapshotPath = "cmd/mila-ui-mcp/gallery-snapshot.json"

type gallerySnapshot struct {
	Modules []snapshotModule
	Aliases map[string][]string
}

type snapshotModule struct {
	Group, GroupLocal, Module, ModuleLocal, Slug string
	Partitions                                   []string
	Forms                                        []snapshotForm
}

type snapshotForm struct {
	Code, EnglishName, Name, Topic, Guide, SourcePath string
	Purpose, PurposeLocal                             string
	Sources                                           []sourceLocation
	// Only forms without example code need control information from the renderer.
	Controls     []string `json:",omitempty"`
	UsedPackages []string `json:",omitempty"`
}

func decodeGallerySnapshot(data []byte, packages publicPackages, asset galleryExamples) ([]catalogModule, map[string][]string, error) {
	var snapshot gallerySnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, nil, fmt.Errorf("decode %s: %w", gallerySnapshotPath, err)
	}
	var modules []catalogModule
	for _, m := range snapshot.Modules {
		module := catalogModule{group: m.Group, name: m.Module}
		for _, row := range m.Forms {
			f := form{
				Code: row.Code, EnglishName: row.EnglishName, name: row.Name, Group: m.Group, Module: m.Module,
				groupLocal: m.GroupLocal, moduleLocal: m.ModuleLocal, slug: m.Slug, partitionNames: m.Partitions,
				Topic: row.Topic, Guide: row.Guide, SourcePath: row.SourcePath, sources: row.Sources,
				purpose: row.Purpose, purposeLocal: row.PurposeLocal,
			}
			f.readUsage(nil, nil, packages, asset)
			if len(row.UsedPackages) > 0 {
				f.Controls, f.usedPackages = row.Controls, row.UsedPackages
			}
			f.searchCols = f.searchColumns(packages.byPath[f.Package].summary)
			module.forms = append(module.forms, f)
		}
		modules = append(modules, module)
	}
	return modules, snapshot.Aliases, nil
}
