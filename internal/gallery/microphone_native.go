//go:build !js || !wasm

package gallery

// Desktop capture belongs to the native application's audio adapter. MyGo
// 0.8.3 provides playback but no microphone PCM input API.
func availableMicrophone() microphoneOpener { return nil }
