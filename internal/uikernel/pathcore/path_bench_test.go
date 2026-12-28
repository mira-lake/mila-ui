package pathcore

import (
	"strings"
	"testing"
)

func BenchmarkWindowsPaths(b *testing.B) {
	for _, tc := range []struct{ kind, path string }{
		{"drive", "C:/work/src/child"},
		{"share", `\\srv\share\work\src\child`},
		{"deep", "C:/" + strings.Repeat("x/", 2048) + "leaf"},
	} {
		b.Run(tc.kind, func(b *testing.B) {
			b.Run("split", func(b *testing.B) {
				for b.Loop() {
					SplitInput(tc.path, "", StyleWindows)
				}
			})
			b.Run("up", func(b *testing.B) {
				s := tc.path + "/"
				for b.Loop() {
					StepUpSegment(s, StyleWindows, true)
				}
			})
			b.Run("prefix", func(b *testing.B) {
				for b.Loop() {
					NormalizeDrillPrefix(tc.path, StyleWindows)
				}
			})
		})
	}
}

func BenchmarkDeepBreadcrumbs(b *testing.B) {
	for _, root := range []string{"C:/", "/home/me/"} {
		b.Run(root, func(b *testing.B) {
			s := root + strings.Repeat("a/", 512)
			for b.Loop() {
				Breadcrumbs(s, "/home/me", StyleAuto)
			}
		})
	}
}

func BenchmarkRepeatedMatch(b *testing.B) {
	for _, tc := range []struct{ kind, name, query string }{
		{"unicode", strings.Repeat("文", 16384), strings.Repeat("文", 8191) + "字"},
		{"ascii", strings.Repeat("a-", 8192) + "_b", strings.Repeat("a-", 4096) + "b"},
	} {
		b.Run(tc.kind, func(b *testing.B) {
			q := prepareQuery(tc.query)
			for b.Loop() {
				fuzzyMatchPreparedInto(tc.name, tc.name, q, nil)
			}
		})
	}
}

func BenchmarkWindowsUnicodePath(b *testing.B) {
	path := `C:\` + strings.Repeat(`目录\`, 128) + "报告"
	for b.Loop() {
		Normalize(path, StyleWindows)
	}
}

func BenchmarkUnicodeQueryASCIIListing(b *testing.B) {
	entry := EntryDescriptor{Name: strings.Repeat("a", 80)}
	read := func(int) EntryDescriptor { return entry }
	var cache FilterCache
	cache.SetEntries(10000, StylePOSIX, read)
	queries := [2]string{"文", "档"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		cache.Filter("/work", FilterOptions{Query: queries[i], FileMode: true}, StylePOSIX, 0, nil, read)
		i ^= 1
	}
}
