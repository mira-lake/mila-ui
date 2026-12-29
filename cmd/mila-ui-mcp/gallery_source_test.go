package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestGalleryMetadataExpressions(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       any
	}{
		{"increment", `index:=4; index++; return strconv.Itoa(index)`, "5"},
		{"decrement", `index:=4; index--; index-=2; return strconv.Itoa(index)`, "1"},
		{"append key", `id:="a"; id+="-new"; return id`, "a-new"},
		{"update field", `e:=CatalogEntry{key:"a"}; e.key+="b"; return e.key`, "ab"},
		{"unknown update", `index:=4; index*=2; return strconv.Itoa(index)`, nil},
		{"assignment", `a:=CatalogEntry{key:"old"}; b:=a; b.key="new"; return a.key`, "old"},
		{"argument", `a:=CatalogEntry{key:"old"}; b:=change(a); return a.key+b.key`, "oldnew"},
		{"mutation", `a:=CatalogEntry{key:"old"}; {a.key="new"}; return a.key`, "new"},
		{"local", `const id="old"; {var id="new"; _=id}; return id`, "old"},
		{"group", `const (first = iota + 1; second); return strconv.Itoa(second)`, "2"},
		{"if", `if unknown() {return "yes"}; return "no"`, nil},
		{"false", `if false {return "yes"}; return "no"`, "no"},
		{"case", `switch 1 {case unknown():return "yes";default:return "no"}`, nil},
		{"tag", `switch unknown() {case 1:return "yes";default:return "no"}`, nil},
		{"match", `switch 1 {case 1:return "yes";case unknown():return "no"}`, "yes"},
		{"fields", `x:=strings.Fields("abc def"); return x[0]+strconv.Itoa(len(x))`, "abc2"},
		{"append", `x:=[]string{"a"}; y:=[]string{"b"}; return append(x,y...)[1]`, "b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "catalog.go", `package gallery
func change(a CatalogEntry) CatalogEntry {a.key="new"; return a}
func metadata() string {`+tc.body+"}", 0)
			if err != nil {
				t.Fatal(err)
			}
			g := gallerySource{funcs: map[string]*ast.FuncDecl{"change": file.Decls[0].(*ast.FuncDecl)}}
			got, _ := g.evalBlock(file.Decls[1].(*ast.FuncDecl).Body.List, evalScope{}, 0)
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCatalogInvalidIdentity(t *testing.T) {
	source := sampleCatalog()
	file := source["internal/gallery/catalog.go"]
	data := strings.Replace(string(file.Data), `strings.Fields("Sample-01")`, `strings.Fields("Sample-02 Sample-01")`, 1)
	file.Data = []byte(strings.Replace(data, "\n})", `
 {Code:"Sample-02", EnglishName:"Other", Name:"Other", Topic:"sample", Guide:"sample", sourceFile:"catalog.go", key:unknown()},
})`, 1))
	_, err := readCatalog(source)
	if err == nil || !strings.Contains(err.Error(), "key") || !strings.Contains(err.Error(), "Sample-02") {
		t.Errorf("invalid key: got %v", err)
	}
}
