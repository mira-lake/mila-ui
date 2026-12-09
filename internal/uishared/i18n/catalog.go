package i18n

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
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

// NormalizeLocale trims locale and substitutes the catalog source locale when empty.
func NormalizeLocale(locale string) string {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		return Catalog.Source()
	}
	return locale
}

// ResolveLocale returns the normalized context locale, or the catalog source
// locale when c is nil.
func ResolveLocale(c *ui.Context) string {
	if c == nil {
		return Catalog.Source()
	}
	return NormalizeLocale(c.Locale())
}

// IsChineseLocale reports whether locale identifies Chinese by a zh base tag,
// hyphenated subtag, or underscore-separated subtag, ignoring case and space.
func IsChineseLocale(locale string) bool {
	l := strings.ToLower(strings.TrimSpace(locale))
	return l == "zh" || strings.HasPrefix(l, "zh-") || strings.HasPrefix(l, "zh_")
}

func Text(c *ui.Context, key string, args map[string]any) string {
	return Catalog.Format(ResolveLocale(c), key, args)
}
