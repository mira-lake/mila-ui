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
