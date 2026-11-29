//go:build js && wasm

package main

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func TestFileChangeReturnsBeforeReadingBytes(t *testing.T) {
	global := js.Global()
	doc, reader := global.Get("document"), global.Get("FileReader")
	t.Cleanup(func() {
		global.Set("document", doc)
		global.Set("FileReader", reader)
	})
	// Run the change and FileReader completion on separate browser turns.
	fixture := global.Get("Function").New(`
		const input = {
			files: [{ name: "note.txt", size: 2, type: "text/plain" }],
			click() { setTimeout(() => this.onchange(), 0); },
			remove() { this.removed = true; },
		};
		globalThis.document = { createElement: () => input, body: { appendChild() {} } };
		globalThis.FileReader = class {
			readAsArrayBuffer() {
				this.result = new Uint8Array([79, 75]).buffer;
				setTimeout(() => this.onloadend(), 0);
			}
		};
		return input;
	`).Invoke()
	selected := make(chan gallery.HostFileSelection, 1)
	openBrowserFilePicker(dropzone.PickerRequest{Accept: ".txt"}, func(files gallery.HostFileSelection) { selected <- files })
	select {
	case selection := <-selected:
		if len(selection.Candidates) != 1 {
			t.Fatalf("selection = %+v", selection)
		}
		file := selection.Candidates[0]
		if file.Name != "note.txt" || string(file.Data) != "OK" || !fixture.Get("removed").Bool() {
			t.Fatalf("file = %+v, input removed = %v", file, fixture.Get("removed"))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("file selection did not yield to the FileReader completion")
	}
}

func TestMissingFileListReturnsNoCandidates(t *testing.T) {
	for _, files := range []js.Value{js.Null(), js.Undefined()} {
		if got := readBrowserFiles(files); len(got) != 0 {
			t.Errorf("readBrowserFiles(%v) = %+v, want no candidates", files, got)
		}
	}
}

func TestEmptyFileReadDistinguishesSuccessFromFailure(t *testing.T) {
	global := js.Global()
	reader := global.Get("FileReader")
	t.Cleanup(func() { global.Set("FileReader", reader) })
	files := global.Get("Function").New(`
		globalThis.FileReader = class {
			readAsArrayBuffer(file) {
				this.result = file.result;
				setTimeout(() => this.onloadend(), 0);
			}
		};
		return [
			{ name: "empty.txt", size: 0, type: "text/plain", result: new ArrayBuffer(0) },
			{ name: "null.txt", size: 0, type: "text/plain", result: null },
			{ name: "undefined.txt", size: 0, type: "text/plain" },
		];
	`).Invoke()
	selected := readBrowserFiles(files)
	if len(selected) != 3 {
		t.Fatalf("got %d candidates, want 3", len(selected))
	}
	if item := selected[0]; len(item.Data) != 0 || item.ReadError != "" {
		t.Errorf("empty file should succeed: %+v", item)
	}
	for _, item := range selected[1:] {
		if item.ReadError == "" {
			t.Errorf("missing FileReader result has no error: %+v", item)
		}
	}
}
