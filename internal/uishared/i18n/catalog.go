package i18n

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Library messages never register or change an application's supported languages.
// Applications may override them with mila.<key> in their own MyGo catalogs.
//
//go:embed locales/*.json
var LocaleFiles embed.FS

// Catalog holds the embedded component localization catalog.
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

// ResolveLocale returns the normalized locale of the current MyGo window.
func ResolveLocale() string {
	return ResolveLocaleIn(ui.Current())
}

// ResolveLocaleIn returns the normalized locale of c, or the catalog source
// locale when c is nil.
func ResolveLocaleIn(c *ui.Context) string {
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

// Text formats key for the current MyGo window's locale. Call it inside a
// reactive text binding (e.g. func() string { return i18n.Text(...) }) so
// localized strings update automatically on locale switches.
func Text(key string, args map[string]any) string {
	return TextFor(ResolveLocale(), key, args)
}

// TextFor formats key for an explicit locale tag without requiring an active
// MyGo window.
func TextFor(locale, key string, args map[string]any) string {
	return Catalog.Format(NormalizeLocale(locale), key, args)
}

// Live returns a localized reactive text getter bound to c and key so
// components keep live locale switching without per-callsite closures.
func Live(c *ui.Context, key string) prop.Text {
	return func() string {
		return TextFor(ResolveLocaleIn(c), key, nil)
	}
}
