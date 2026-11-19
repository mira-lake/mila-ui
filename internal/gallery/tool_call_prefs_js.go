//go:build js && wasm

package gallery

import "syscall/js"

const toolCallPrefsStorageKey = "mila.ui.toolCallPrefs.v1"

func toolCallLocalStorage() (js.Value, bool) {
	window := js.Global()
	if !window.Truthy() {
		return js.Undefined(), false
	}
	storage := window.Get("localStorage")
	if !storage.Truthy() {
		return js.Undefined(), false
	}
	return storage, true
}

func loadToolCallPrefsRaw() (raw string, ok bool) {
	defer func() {
		if recover() != nil {
			raw, ok = "", false
		}
	}()
	storage, ready := toolCallLocalStorage()
	if !ready {
		return "", false
	}
	val := storage.Call("getItem", toolCallPrefsStorageKey)
	if val.IsNull() || val.IsUndefined() || val.Type() != js.TypeString {
		return "", false
	}
	return val.String(), true
}

func saveToolCallPrefsRaw(data string) {
	defer func() { _ = recover() }()
	storage, ready := toolCallLocalStorage()
	if !ready {
		return
	}
	storage.Call("setItem", toolCallPrefsStorageKey, data)
}

func clearToolCallPrefsRaw() {
	defer func() { _ = recover() }()
	storage, ready := toolCallLocalStorage()
	if !ready {
		return
	}
	storage.Call("removeItem", toolCallPrefsStorageKey)
}
