//go:build !js || !wasm

package main

func previewMetadata() (version, commit string) { return previewVersion, previewCommit }

func signalPreviewReady() {}
