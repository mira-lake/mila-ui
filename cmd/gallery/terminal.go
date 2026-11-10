package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo/plugins/terminal"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/internal/gallery"
)

// terminalFactory is an explicit optional preview resource supplied by its host.
// Never call LibraryPath without an existing explicit resource: an unpackaged
// official lookup can otherwise download a runtime into the user's cache.
func terminalFactory(enabled bool) gallery.TerminalFactory {
	if runtime.GOOS == "js" {
		return func(mila.TerminalRef, terminal.Options) (*terminal.Terminal, error) {
			return nil, fmt.Errorf("官方 VT 不支持 js/wasm；其余界面仍可用")
		}
	}
	if !enabled {
		return nil
	}
	return func(_ mila.TerminalRef, options terminal.Options) (*terminal.Terminal, error) {
		if options.Conn == nil || !options.ResizeByConn {
			return nil, fmt.Errorf("合成终端必须保留原 Conn 与尺寸确认")
		}
		path := os.Getenv("MYGO_GHOSTTY_VT")
		if path == "" {
			return nil, fmt.Errorf("请由宿主显式提供已核定的 MYGO_GHOSTTY_VT 资源")
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("显式 VT 资源不存在或不是普通文件")
		}
		found, err := terminal.LibraryPath()
		if err != nil {
			return nil, err
		}
		expected, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		actual, err := filepath.Abs(found)
		if err != nil || actual != expected {
			return nil, fmt.Errorf("官方 VT 资源与宿主指定路径不一致")
		}
		return terminal.New(options)
	}
}
