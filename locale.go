package mila

import (
	"embed"
	"io/fs"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Library messages never register or change an application's supported languages.
// Applications may override them with mila.<key> in their own MyGo catalogs.
//
//go:embed locales/*.json
var componentLocaleFiles embed.FS

var componentCatalog = func() *i18n.Catalog {
	files, err := fs.Sub(componentLocaleFiles, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewLibraryCatalog(files, "zh-Hans", "mila")
	if err != nil {
		panic(err)
	}
	return catalog
}()

func componentText(c *ui.Context, key string, args map[string]any) string {
	language := c.Locale()
	if language == "" {
		language = "zh-Hans"
	}
	return componentCatalog.Format(language, key, args)
}
