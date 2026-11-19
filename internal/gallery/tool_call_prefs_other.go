//go:build !js || !wasm

package gallery

func loadToolCallPrefsRaw() (string, bool) { return "", false }

func saveToolCallPrefsRaw(string) {}

func clearToolCallPrefsRaw() {}
