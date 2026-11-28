// Package locales loads and registers the Gallery's messages.
package locales

import (
	"embed"

	"github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/zh-Hans" // Register MyGo's Chinese messages.
)

//go:embed *.json
var files embed.FS

// Catalog holds the Gallery's messages in Chinese and English.
var Catalog *i18n.Catalog

func init() {
	var err error
	Catalog, err = i18n.NewCatalog(files, "zh-Hans")
	if err != nil {
		panic(err)
	}
	i18n.Register(Catalog)
}
