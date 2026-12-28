package diffviewercore

import (
	"strings"
	"unicode"
)

// boxedText reserves a space for each boxed control while preserving
// rune indices for selection. Leave contextual joiners, variation selectors
// and emoji tags in place so shaping can keep their clusters intact.
func boxedText(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r < 0x20, r >= 0x7f && r < 0xa0:
			return ' '
		case r < 0xad, r == 0x200c, r == 0x200d, r == 0xfeff, r == 0x180e, r >= 0xe0020 && r <= 0xe007f:
			return r
		case r == 0x34f, r == 0x115f, r == 0x1160, r == 0x17b4, r == 0x17b5, r == 0x2028, r == 0x2029, r == 0x2800, r == 0x3164, r == 0xffa0, r == 0xfffc:
			return ' '
		case unicode.Is(unicode.Cf, r) && !unicode.Is(unicode.Prepended_Concatenation_Mark, r):
			return ' '
		}
		return r
	}, text)
}
