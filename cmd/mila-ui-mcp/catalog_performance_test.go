package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"
)

func BenchmarkCatalogUnstamped(b *testing.B) {
	source := openBenchCheckout(b)
	var cache catalogCache
	now := time.Unix(0, 0)
	first, err := cache.readAt(source, now)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		got, err := cache.readAt(source, now)
		if err != nil {
			b.Fatal(err)
		}
		if got != first {
			b.Fatal("catalog cache missed on an unchanged checkout")
		}
	}
}

func BenchmarkCatalogSearch(b *testing.B) {
	c, err := readCatalog(openBenchCheckout(b))
	if err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct{ name, query string }{{"common", "a"}, {"repeated", strings.Repeat("a ", 10000)}, {"reference", "#components/Button-01"}} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if len(c.search(searchArguments{Query: tc.query, Limit: 1})) != 1 {
					b.Fatal("missing search result")
				}
			}
		})
	}
}

func BenchmarkDeclarationGroup(b *testing.B) {
	names := make([]string, 64)
	for i := range names {
		names[i] = fmt.Sprintf("Value%d", i)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "vars.go", "package example\nvar "+strings.Join(names, ",")+" int", 0)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		var api packageAPI
		api.addDeclarations(fset, file.Decls[0].(*ast.GenDecl), nil)
		if len(api.Variables) != len(names) {
			b.Fatal("missing variables")
		}
	}
}
