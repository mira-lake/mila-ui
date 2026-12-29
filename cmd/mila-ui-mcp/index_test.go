package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestIndexSummaryOmitsEmptyText(t *testing.T) {
	for _, summary := range []string{"", "Package sample "} {
		if got := indexSummary("ui/sample", summary); got != "" {
			t.Errorf("indexSummary(%q) = %q, want empty text", summary, got)
		}
	}
}

func TestSkillPackageGuideMatchesMCP(t *testing.T) {
	source := checkout(t)
	var index strings.Builder
	if err := writeSkillIndex(&index, source); err != nil {
		t.Fatal(err)
	}
	const pkg = "ui/segmented"
	var got componentGuideResult
	readToolResult(t, source, "get_component_guide", `{"target":"ui/segmented"}`, &got)
	if len(got.Guides) != 1 || got.Guides[0].Slug != "segmented" {
		t.Fatalf("unexpected guides for %s: %+v", pkg, got.Guides)
	}
	const prefix = "| `" + pkg + "` | "
	for line := range strings.SplitSeq(index.String(), "\n") {
		if strings.HasPrefix(line, prefix) {
			columns := strings.Split(line, " | ")
			slug := got.Guides[0].Slug
			if want := "[" + slug + "](components/" + slug + ".md)"; columns[3] != want {
				t.Errorf("%s guide column = %q, want %q", pkg, columns[3], want)
			}
			return
		}
	}
	t.Fatalf("missing public package row for %s", pkg)
}

func TestSkillIndexIncludesPropTypes(t *testing.T) {
	source := checkout(t)
	var index strings.Builder
	if err := writeSkillIndex(&index, source); err != nil {
		t.Fatal(err)
	}
	const prefix = "| `ui/prop` | "
	for line := range strings.SplitSeq(index.String(), "\n") {
		if strings.HasPrefix(line, prefix) {
			columns := strings.Split(line, " | ")
			if len(columns) < 3 || !strings.Contains(columns[2], "`Bool`") || !strings.Contains(columns[2], "`Text`") {
				t.Fatalf("ui/prop selected API = %q, want Bool and Text", columns[2])
			}
			return
		}
	}
	t.Fatal("missing public package row for ui/prop")
}

func TestIndexSummaryWithoutWordBreaks(t *testing.T) {
	for _, s := range []string{strings.Repeat("a", 300), "x" + strings.Repeat("示", 100)} {
		if got := indexSummary("ui/sample", s); len(got) > 180 || !utf8.ValidString(got) || !strings.HasSuffix(got, "…") {
			t.Errorf("summary: %q", got)
		}
	}
}

func TestIndexDistinctPlatformTypes(t *testing.T) {
	api := packageAPI{Types: []declaration{{Name: "Options"}, {Name: "Options"}}}
	for _, name := range strings.Fields("A B C D E F G") {
		api.Functions = append(api.Functions, declaration{Name: name})
	}
	if got := indexAPI(api, publicPackage{}); strings.Count(got, "Options") != 1 || !strings.Contains(got, "`G`") {
		t.Errorf("selected API %s", got)
	}
}
