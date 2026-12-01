//go:build js && wasm

package main

import "syscall/js"

func previewMetadata() (version, commit string) {
	version, commit = previewVersion, previewCommit
	config := js.Global().Get("milaPreview")
	if config.Type() != js.TypeObject {
		return
	}
	if value := config.Get("version"); version == "" && value.Type() == js.TypeString {
		version = value.String()
	}
	if value := config.Get("commit"); commit == "" && value.Type() == js.TypeString {
		commit = value.String()
	}
	return
}

func signalPreviewReady() {
	if ready := js.Global().Get("milaBootReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
}
