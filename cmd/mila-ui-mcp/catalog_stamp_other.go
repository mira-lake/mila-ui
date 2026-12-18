//go:build !linux && !darwin

package main

import "io/fs"

// Without a change time, equal modification times cannot rule out edits.
func (f *fileStamp) identify(fs.FileInfo) bool { return false }
