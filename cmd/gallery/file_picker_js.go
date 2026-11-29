//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/egoist/mygo"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func configureFilePicker(s *gallery.State, _ *mygo.Window) {
	s.ConfigureFilePicker(openBrowserFilePicker)
}

func openBrowserFilePicker(req dropzone.PickerRequest, deliver func(gallery.HostFileSelection)) {
	doc := js.Global().Get("document")
	input := doc.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("multiple", req.Multiple)
	input.Set("accept", req.Accept)
	input.Set("hidden", true)
	var finish js.Func
	finish = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		files := input.Get("files")
		input.Set("onchange", js.Null())
		input.Set("oncancel", js.Null())
		input.Call("remove")
		finish.Release()
		// FileReader completes on the browser event loop after this callback returns.
		go func() {
			deliver(gallery.HostFileSelection{Candidates: readBrowserFiles(files)})
		}()
		return nil
	})
	input.Set("onchange", finish)
	input.Set("oncancel", finish)
	doc.Get("body").Call("appendChild", input)
	input.Call("click")
}

func readBrowserFiles(files js.Value) []dropzone.Candidate {
	if files.IsNull() || files.IsUndefined() {
		return nil
	}
	const byteLimit = 64 << 20
	remaining := int64(byteLimit)
	var selected []dropzone.Candidate
	for i := 0; i < files.Get("length").Int(); i++ {
		file := files.Index(i)
		item := dropzone.Candidate{
			Name: file.Get("name").String(), Size: int64(file.Get("size").Float()),
			MIMEType: file.Get("type").String(), Source: dropzone.SourceMemory,
		}
		if item.Size > remaining {
			item.ReadError = "Selected file contents exceed 64 MiB"
		} else {
			data, ok := readBrowserFile(file)
			item.Data = data
			if !ok || int64(len(data)) != item.Size {
				item.ReadError = "Could not read the selected file"
			}
			remaining -= int64(len(item.Data))
		}
		selected = append(selected, item)
	}
	return selected
}

func readBrowserFile(file js.Value) ([]byte, bool) {
	reader := js.Global().Get("FileReader").New()
	done := make(chan struct{})
	finish := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		close(done)
		return nil
	})
	reader.Set("onloadend", finish)
	reader.Call("readAsArrayBuffer", file)
	<-done
	reader.Set("onloadend", js.Null())
	finish.Release()
	result := reader.Get("result")
	if result.IsNull() || result.IsUndefined() {
		return nil, false
	}
	source := js.Global().Get("Uint8Array").New(result)
	data := make([]byte, source.Length())
	js.CopyBytesToGo(data, source)
	return data, true
}
