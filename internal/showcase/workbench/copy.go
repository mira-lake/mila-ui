package workbench

import "strings"

func isEnglish(locale string) bool {
	return strings.HasPrefix(strings.ToLower(locale), "en")
}

func wbText(locale, zh, en string) string {
	if isEnglish(locale) {
		return en
	}
	return zh
}
