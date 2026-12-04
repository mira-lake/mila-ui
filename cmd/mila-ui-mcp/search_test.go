package main

import (
	"slices"
	"testing"
)

func TestSearchLaterColumns(t *testing.T) {
	late := make([]string, 14)
	late[13] = "prefix violetstone"
	last := make([]string, 20)
	last[19] = "saffron accent"
	catalog := componentCatalog{
		modules: []catalogModule{{forms: []form{
			{Code: "Late-1", searchCols: late},
			{Code: "Alias", searchCols: late},
			{Code: "Late-2", searchCols: late},
			{Code: "Partial", searchCols: []string{"prefix"}},
			{Code: "Last", searchCols: last},
		}}},
		aliases: map[string][]string{"Alias": {"violet prefix"}},
	}
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"violet", []string{"Late-1", "Alias", "Late-2"}},
		{"violet prefix", []string{"Alias", "Late-1", "Late-2"}},
		// Both terms are substrings in column 14, but the full phrase is absent.
		{"stone pre", []string{"Late-1", "Alias", "Late-2"}},
		{"saffron", []string{"Last"}},
		{"violet missing", nil},
	} {
		var codes []string
		for _, hit := range catalog.search(searchArguments{Query: tc.query, Limit: 10}) {
			codes = append(codes, hit.Code)
		}
		if !slices.Equal(codes, tc.want) {
			t.Errorf("search %q = %v, want %v", tc.query, codes, tc.want)
		}
	}
}

func TestCatalogUsesPartitionGroupOrder(t *testing.T) {
	source := sampleCatalog()
	source["internal/gallery/catalog.go"].Data = []byte(`package gallery
import "strings"

var catalogEntries = organizeCatalog([]CatalogEntry{
	{Code: "Sample-01", EnglishName: "Sample", Name: "Sample", Topic: "sample", Guide: "sample",
		ID: "sample", Index: 4, sourceFile: "catalog.go"},
	{Code: "Sample-02", EnglishName: "Sample", Name: "Sample", Topic: "sample", Guide: "sample",
		ID: "sample-two", Index: 5, sourceFile: "catalog.go"},
})
var browserGroups = []string{"Controls", "More"}
var navigationEnglishNames = map[string]string{"Controls": "Controls", "More": "More", "Examples": "Examples"}
var catalogModules = []catalogModule{
	{"Controls", "Samples", "samples", strings.Fields("Sample-01")},
	{"More", "More Samples", "more-samples", strings.Fields("Sample-02")},
}
var catalogPartitions = []catalogPartition{
	{id: "partition-first", name: "Examples", groups: []string{"More", "Controls"}},
}
`)
	catalog, err := readCatalog(source)
	if err != nil {
		t.Fatal(err)
	}
	hits := catalog.search(searchArguments{Query: "Examples", Limit: 2})
	if len(hits) != 2 || hits[0].Code != "Sample-02" || hits[1].Code != "Sample-01" {
		t.Fatalf("partition search order = %v, want Sample-02 then Sample-01", hits)
	}
}

func TestSearchPartitions(t *testing.T) {
	catalog, err := readCatalog(checkout(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ label, code string }{
		{"Core UI", "Button-01"}, {"基础界面", "Button-01"},
		{"Data & Engineering", "ActivityHeatmap-01"}, {"专业与工程", "ActivityHeatmap-01"},
		{"AI Workbench", "Composer-04"}, {"AI 工作台", "Composer-04"},
		{"AI 组件", "Composer-04"}, {"AI组件", "Composer-04"},
	} {
		if hits := catalog.search(searchArguments{Query: tc.code, Group: tc.label, Limit: 1}); len(hits) != 1 || hits[0].Code != tc.code {
			t.Errorf("group %q: expected %s, got %v", tc.label, tc.code, hits)
		}
		hits := catalog.search(searchArguments{Query: tc.label, Limit: 50})
		if len(hits) == 0 || !slices.Contains(hits[0].partitionNames, tc.label) {
			t.Errorf("search %q failed to rank its partition first", tc.label)
		}
	}
}
