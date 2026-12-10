package filetreecore

import (
	"cmp"
	"strings"
)

// NaturalCompare compares names by digit-run magnitude without integer
// overflow. Non-digit bytes retain lexical order; equal runs keep stable order.
func NaturalCompare(a, b string) int {
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] >= '0' && a[i] <= '9' && b[j] >= '0' && b[j] <= '9' {
			x, y := i, j
			for i < len(a) && a[i] >= '0' && a[i] <= '9' {
				i++
			}
			for j < len(b) && b[j] >= '0' && b[j] <= '9' {
				j++
			}
			left, right := strings.TrimLeft(a[x:i], "0"), strings.TrimLeft(b[y:j], "0")
			if n := cmp.Compare(len(left), len(right)); n != 0 {
				return n
			}
			if n := strings.Compare(left, right); n != 0 {
				return n
			}
			continue
		}
		if n := cmp.Compare(a[i], b[j]); n != 0 {
			return n
		}
		i++
		j++
		if i == len(a) || j == len(b) {
			return cmp.Compare(len(a)-i, len(b)-j)
		}
	}
	return cmp.Compare(len(a)-i, len(b)-j)
}
