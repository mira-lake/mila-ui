package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"reflect"
	"testing"
)

func TestGallerySnapshot(t *testing.T) {
	source := checkout(t)
	if _, err := fs.Stat(source, "internal/gallery"); err != nil {
		t.Fatal(err)
	}
	catalog := sharedCheckoutCatalog(t)
	snapshot := gallerySnapshot{Aliases: catalog.aliases}
	for _, module := range catalog.modules {
		first := module.forms[0]
		m := snapshotModule{
			Group: module.group, GroupLocal: first.groupLocal, Module: module.name, ModuleLocal: first.moduleLocal,
			Slug: first.slug, Partitions: first.partitionNames,
		}
		for _, f := range module.forms {
			if f.assetStatus != "" {
				t.Fatalf("%s examples: %s", f.Code, f.assetStatus)
			}
			row := snapshotForm{
				Code: f.Code, EnglishName: f.EnglishName, Name: f.name, Topic: f.Topic, Guide: f.Guide,
				SourcePath: f.SourcePath, Purpose: f.purpose, PurposeLocal: f.purposeLocal, Sources: f.sources,
			}
			if len(f.examples) == 0 {
				row.Controls, row.UsedPackages = f.Controls, f.usedPackages
			}
			m.Forms = append(m.Forms, row)
		}
		snapshot.Modules = append(snapshot.Modules, m)
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	examples, err := fs.ReadFile(source, galleryExamplesPath)
	if err != nil {
		t.Fatal(err)
	}
	modules, aliases, err := decodeGallerySnapshot(data, catalog.packages, exampleAsset{data: examples}.decode())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(aliases, catalog.aliases) {
		t.Fatal("snapshot changed discovery aliases")
	}
	for i, m := range catalog.modules {
		if !reflect.DeepEqual(modules[i], m) {
			t.Errorf("snapshot changed module %s", m.name)
		}
	}
	if out := os.Getenv("MILA_GALLERY_SNAPSHOT_OUT"); out != "" {
		if err := os.WriteFile(out, data, 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	current, err := fs.ReadFile(source, gallerySnapshotPath)
	if err != nil || !bytes.Equal(current, data) {
		t.Fatal("Gallery snapshot is stale. Run python3 scripts/generate-gallery-examples.py.")
	}
}
