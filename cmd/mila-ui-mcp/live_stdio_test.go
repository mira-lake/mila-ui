package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func startCatalogClient(t *testing.T, source fs.FS) func(string, string) toolResult {
	t.Helper()
	in, send := io.Pipe()
	recv, out := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := serve(in, out, source, "dev")
		in.CloseWithError(err)
		out.CloseWithError(err)
		done <- err
	}()
	t.Cleanup(func() {
		send.Close()
		recv.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	decoder := json.NewDecoder(recv)
	id := 0
	return func(tool, args string) toolResult {
		t.Helper()
		id++
		_, err := fmt.Fprintf(send, `{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`+"\n", id, tool, args)
		if err != nil {
			t.Fatal(err)
		}
		var reply struct {
			ID     int
			Result toolResult
			Error  *rpcError
		}
		if err := decoder.Decode(&reply); err != nil {
			t.Fatal(err)
		}
		if reply.ID != id || reply.Error != nil || len(reply.Result.Content) != 1 {
			t.Fatalf("%s: unexpected response %+v", tool, reply)
		}
		return reply.Result
	}
}

func TestStdioCatalogUpdatesBetweenCalls(t *testing.T) {
	source := &catalogTestFS{MapFS: sampleCatalog(), reads: map[string]int{}}
	call := startCatalogClient(t, source)
	search := func(query string) []form {
		t.Helper()
		result := call("search_components", fmt.Sprintf(`{"query":%q,"limit":1}`, query))
		var hits []form
		if result.IsError || json.Unmarshal([]byte(result.Content[0].Text), &hits) != nil {
			t.Fatalf("search %q: %+v", query, result)
		}
		return hits
	}
	const exampleArgs = `{"target":"Sample-01"}`
	expectExample := func(overview, status string, examples ...string) {
		t.Helper()
		result := call("get_component_example", exampleArgs)
		var got componentExample
		if result.IsError || json.Unmarshal([]byte(result.Content[0].Text), &got) != nil ||
			got.Code != "Sample-01" || got.Overview != overview || got.AssetStatus != status || !slices.Equal(got.Examples, examples) {
			t.Fatalf("example: %+v", result)
		}
	}
	for _, query := range []string{"样本", "#components/Sample-01"} {
		if hits := search(query); len(hits) != 1 || hits[0].Code != "Sample-01" {
			t.Fatalf("search %q: %+v", query, hits)
		}
	}
	for _, retired := range []string{"#components/4", "#components/sample"} {
		if hits := search(retired); len(hits) != 0 {
			t.Fatalf("retired query %q unexpectedly matched %+v", retired, hits)
		}
	}
	other := sampleCatalog()
	delete(other, galleryExamplesPath)
	otherCall := startCatalogClient(t, other)
	otherResult := otherCall("get_component_example", exampleArgs)
	var otherExample componentExample
	if otherResult.IsError || json.Unmarshal([]byte(otherResult.Content[0].Text), &otherExample) != nil || otherExample.AssetStatus != "missing" {
		t.Fatalf("independent checkout: %+v", otherResult)
	}
	expectExample("First", "", "one()")

	// MapFile timestamps stay fixed, including for these equal-length edits.
	copy(source.MapFS["internal/gallery/locales/en.json"].Data, `{"catalog_sample_purpose":"Other"}`)
	expectExample("Other", "", "one()")
	copy(source.MapFS["internal/gallery/locales/zh-Hans.json"].Data, `{"catalog_sample_name":"示例","catalog_sample_purpose":"示意用途"}`)
	if len(search("示例")) != 1 || len(search("样本")) != 0 {
		t.Fatal("search did not pick up the new translation")
	}

	copy(source.MapFS[galleryExamplesPath].Data, `{"Sample-01":["two()"]}`)
	expectExample("Other", "", "two()")
	source.blocked = galleryExamplesPath
	expectExample("Other", "unreadable")
	source.blocked = ""
	delete(source.MapFS, galleryExamplesPath)
	expectExample("Other", "missing")
	source.MapFS[galleryExamplesPath] = &fstest.MapFile{Data: []byte("[")}
	expectExample("Other", "unreadable")
	source.MapFS[galleryExamplesPath].Data = []byte(`{"Sample-01":["two()"]}`)
	expectExample("Other", "", "two()")

	for _, path := range []string{"ui/sample/doc.go", "ui/sample", "internal/gallery", "internal/gallery/locales/en.json"} {
		source.blocked = path
		result := call("get_component_example", exampleArgs)
		if !result.IsError || !strings.Contains(result.Content[0].Text, fs.ErrPermission.Error()) {
			t.Fatalf("read error for %s: %+v", path, result)
		}
		source.blocked = ""
		expectExample("Other", "", "two()")
	}
	source.MapFS["internal/gallery/new.go"] = &fstest.MapFile{Data: []byte("package")}
	if result := call("search_components", `{"query":"sample"}`); !result.IsError {
		t.Fatalf("new malformed file: %+v", result)
	}
	if result := call("get_component_api", `{"pkg":"sample"}`); result.IsError {
		t.Fatalf("independent package API: %+v", result)
	}
	delete(source.MapFS, "internal/gallery/new.go")
	file := source.MapFS["internal/gallery/catalog.go"]
	original := file.Data
	file.Data = bytes.Replace(original, []byte(`"Controls": "Controls"`), []byte(`"Controls"`), 1)
	if result := call("search_components", `{"query":"sample"}`); !result.IsError || !strings.Contains(result.Content[0].Text, "navigationEnglishNames") {
		t.Fatalf("incomplete navigation entry: %+v", result)
	}
	file.Data = original
	expectExample("Other", "", "two()")

	// Markdown-only guide edits update both get_component_guide and get_component_example guide_paths.
	expectGuide := func(wantBody string) {
		t.Helper()
		result := call("get_component_guide", `{"target":"Sample-01"}`)
		var got componentGuideResult
		if result.IsError || json.Unmarshal([]byte(result.Content[0].Text), &got) != nil ||
			len(got.Guides) != 1 || !strings.Contains(got.Guides[0].Markdown, wantBody) {
			t.Fatalf("guide %q: %+v", wantBody, result)
		}
	}
	expectGuide("Initial guide body.")
	source.MapFS[componentGuidesDir+"/sample.md"].Data = []byte(
		"---\npackages: [\"ui/sample\"]\n---\n\n# Sample (`ui/sample`)\n\nRevised guide body.\n",
	)
	expectGuide("Revised guide body.")
	delete(source.MapFS, componentGuidesDir+"/sample.md")
	if result := call("get_component_guide", `{"target":"Sample-01"}`); !result.IsError {
		t.Fatalf("removed guide should fail: %+v", result)
	}
	exampleAfterRemove := call("get_component_example", exampleArgs)
	var gotAfterRemove componentExample
	if exampleAfterRemove.IsError || json.Unmarshal([]byte(exampleAfterRemove.Content[0].Text), &gotAfterRemove) != nil || len(gotAfterRemove.GuidePaths) != 0 {
		t.Fatalf("expected empty guide_paths after guide removal: %+v", exampleAfterRemove)
	}
}
