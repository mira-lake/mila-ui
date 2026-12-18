//go:build linux || darwin

package main

import (
	"io/fs"
	"syscall"
)

func (f *fileStamp) identify(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	f.dev, f.ino, f.changed = uint64(st.Dev), uint64(st.Ino), changeTime(st)
	return f.changed != 0
}
