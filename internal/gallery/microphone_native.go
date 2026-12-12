//go:build !js || !wasm

package gallery

// Desktop capture belongs to the native application's audio adapter.
func availableMicrophone() microphoneOpener { return nil }
