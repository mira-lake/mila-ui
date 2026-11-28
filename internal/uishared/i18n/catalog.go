package i18n

import (
	"embed"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"io/fs"
)

// Library messages never register or change an application's supported languages.
// Applications may override them with mila.<key> in their own MyGo catalogs.
//
//go:embed locales/*.json
var LocaleFiles embed.FS

var Catalog = func() *i18n.Catalog {
	files, err := fs.Sub(LocaleFiles, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewLibraryCatalog(files, "zh-Hans", "mila")
	if err != nil {
		panic(err)
	}
	return catalog
}()

func Text(c *ui.Context, key string, args map[string]any) string {
	var language string
	if c != nil {
		language = c.Locale()
	}
	if language == "" {
		language = "zh-Hans"
	}
	return Catalog.Format(language, key, args)
}
