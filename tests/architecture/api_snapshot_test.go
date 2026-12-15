package architecture_test

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var updateAPISnapshot = flag.Bool("update-api-snapshot", false, "regenerate tests/architecture/testdata/api_snapshot.txt")

var apiSnapshotFile = filepath.Join("testdata", "api_snapshot.txt")

// TestPublicAPISurfaceSnapshot checks every exported declaration across all
// public ui/* and x/* packages against the deterministic snapshot in
// tests/architecture/testdata/api_snapshot.txt.
func TestPublicAPISurfaceSnapshot(t *testing.T) {
	idx := loadPublicUITypeIndex(t)
	got := buildPublicAPISnapshot(idx)

	if *updateAPISnapshot {
		if err := os.MkdirAll(filepath.Dir(apiSnapshotFile), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(apiSnapshotFile, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	wantBytes, err := os.ReadFile(apiSnapshotFile)
	if err != nil {
		t.Fatalf("read %s (run with -update-api-snapshot to create): %v", apiSnapshotFile, err)
	}
	want := string(wantBytes)
	if got == want {
		return
	}
	t.Errorf("public API snapshot drift in %s (re-run with -update-api-snapshot if intentional):\n%s",
		apiSnapshotFile, summarizeLineDiff(want, got, 40))
}

func buildPublicAPISnapshot(idx *publicUITypeIndex) string {
	paths := make([]string, 0, len(idx.byPath))
	for rel := range idx.byPath {
		paths = append(paths, rel)
	}
	slices.Sort(paths)

	var out strings.Builder
	for i, rel := range paths {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(formatPackageAPISnapshot(rel, idx.byPath[rel]))
	}
	return out.String()
}

func snapshotQualifier(curPkg *types.Package) types.Qualifier {
	return func(p *types.Package) string {
		if p == nil || p == curPkg {
			return ""
		}
		path := p.Path()
		if rel, ok := strings.CutPrefix(path, modulePath+"/ui/"); ok {
			return rel
		}
		if rel, ok := strings.CutPrefix(path, modulePath+"/"); ok {
			return rel
		}
		if rel, ok := strings.CutPrefix(path, sdkModulePath+"/"); ok {
			return rel
		}
		return path
	}
}

func formatPackageAPISnapshot(rel string, pkg *types.Package) string {
	qf := snapshotQualifier(pkg)
	scope := pkg.Scope()
	names := slices.Clone(scope.Names())
	slices.Sort(names)

	var consts, vars, funcs, typeLines []string
	for _, name := range names {
		obj := scope.Lookup(name)
		if obj == nil || !obj.Exported() {
			continue
		}
		switch o := obj.(type) {
		case *types.Const:
			consts = append(consts, fmt.Sprintf("  const %s %s = %s\n",
				o.Name(), types.TypeString(o.Type(), qf), o.Val().ExactString()))
		case *types.Var:
			vars = append(vars, fmt.Sprintf("  var %s %s\n",
				o.Name(), types.TypeString(o.Type(), qf)))
		case *types.Func:
			sig := o.Signature()
			funcs = append(funcs, fmt.Sprintf("  func %s%s\n",
				o.Name(), formatSignature(sig, qf)))
		case *types.TypeName:
			typeLines = append(typeLines, formatTypeSnapshot(o, qf))
		}
	}

	var out strings.Builder
	fmt.Fprintf(&out, "pkg %s\n", rel)
	for _, line := range consts {
		out.WriteString(line)
	}
	for _, line := range vars {
		out.WriteString(line)
	}
	for _, line := range funcs {
		out.WriteString(line)
	}
	for _, block := range typeLines {
		out.WriteString(block)
	}
	return out.String()
}

func formatTypeSnapshot(tn *types.TypeName, qf types.Qualifier) string {
	var out strings.Builder
	switch t := tn.Type().(type) {
	case *types.Alias:
		fmt.Fprintf(&out, "  type %s%s = %s\n",
			tn.Name(), formatTypeParamList(t.TypeParams(), qf), types.TypeString(t.Rhs(), qf))
		return out.String()
	case *types.Named:
		tp := formatTypeParamList(t.TypeParams(), qf)
		switch u := t.Underlying().(type) {
		case *types.Struct:
			fmt.Fprintf(&out, "  type %s%s struct\n", tn.Name(), tp)
			var fields []string
			for i := range u.NumFields() {
				field := u.Field(i)
				if !field.Exported() {
					continue
				}
				if field.Embedded() {
					fields = append(fields, fmt.Sprintf("    embedded %s %s\n", field.Name(), types.TypeString(field.Type(), qf)))
				} else {
					fields = append(fields, fmt.Sprintf("    field %s %s\n", field.Name(), types.TypeString(field.Type(), qf)))
				}
			}
			// Preserve declaration order so reordering same-typed fields (which
			// breaks positional struct literals) is detected by snapshot diffs.
			for _, line := range fields {
				out.WriteString(line)
			}
		case *types.Interface:
			fmt.Fprintf(&out, "  type %s%s interface\n", tn.Name(), tp)
			var embeds []string
			for i := range u.NumEmbeddeds() {
				embeds = append(embeds, fmt.Sprintf("    embed %s\n", types.TypeString(u.EmbeddedType(i), qf)))
			}
			slices.Sort(embeds)
			for _, line := range embeds {
				out.WriteString(line)
			}
			var methods []string
			for i := range u.NumExplicitMethods() {
				m := u.ExplicitMethod(i)
				if !m.Exported() {
					continue
				}
				methods = append(methods, fmt.Sprintf("    method %s%s\n", m.Name(), formatSignature(m.Signature(), qf)))
			}
			slices.Sort(methods)
			for _, line := range methods {
				out.WriteString(line)
			}
		default:
			fmt.Fprintf(&out, "  type %s%s %s\n", tn.Name(), tp, types.TypeString(u, qf))
		}

		var methods []string
		for i := range t.NumMethods() {
			m := t.Method(i)
			if !m.Exported() {
				continue
			}
			sig := m.Signature()
			recv := tn.Name()
			if sig.Recv() != nil {
				if _, isPtr := types.Unalias(sig.Recv().Type()).(*types.Pointer); isPtr {
					recv = "*" + recv
				}
			}
			methods = append(methods, fmt.Sprintf("    method (%s) %s%s\n", recv, m.Name(), formatSignature(sig, qf)))
		}
		slices.Sort(methods)
		for _, line := range methods {
			out.WriteString(line)
		}
		return out.String()
	default:
		fmt.Fprintf(&out, "  type %s %s\n", tn.Name(), types.TypeString(tn.Type(), qf))
		return out.String()
	}
}

func formatTypeParamList(tpl *types.TypeParamList, qf types.Qualifier) string {
	if tpl == nil || tpl.Len() == 0 {
		return ""
	}
	var parts []string
	for i := range tpl.Len() {
		tp := tpl.At(i)
		parts = append(parts, fmt.Sprintf("%s %s", tp.Obj().Name(), types.TypeString(tp.Constraint(), qf)))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func formatSignature(sig *types.Signature, qf types.Qualifier) string {
	var buf bytes.Buffer
	types.WriteSignature(&buf, sig, qf)
	return buf.String()
}

func summarizeLineDiff(want, got string, maxLines int) string {
	wantLines := strings.Split(strings.TrimSuffix(want, "\n"), "\n")
	gotLines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	wantSet := make(map[string]int, len(wantLines))
	for _, l := range wantLines {
		wantSet[l]++
	}
	gotSet := make(map[string]int, len(gotLines))
	for _, l := range gotLines {
		gotSet[l]++
	}
	var diffs []string
	for _, l := range wantLines {
		if gotSet[l] > 0 {
			gotSet[l]--
			continue
		}
		diffs = append(diffs, "- "+l)
	}
	wantCheck := make(map[string]int, len(wantLines))
	for _, l := range wantLines {
		wantCheck[l]++
	}
	for _, l := range gotLines {
		if wantCheck[l] > 0 {
			wantCheck[l]--
			continue
		}
		diffs = append(diffs, "+ "+l)
	}
	if len(diffs) == 0 {
		return "(line ordering changed)"
	}
	if len(diffs) > maxLines {
		extra := len(diffs) - maxLines
		diffs = append(diffs[:maxLines], fmt.Sprintf("... (%d more diff line(s))", extra))
	}
	return strings.Join(diffs, "\n")
}

type mapPackageImporter map[string]*types.Package

func (m mapPackageImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := m[path]; ok {
		return pkg, nil
	}
	return nil, fmt.Errorf("unexpected import %q", path)
}

func TestPublicAPISnapshotPreservesTypeAliases(t *testing.T) {
	fset := token.NewFileSet()
	propFile, err := parser.ParseFile(fset, "prop.go", `package prop
type Text = func() string
type Bool = func() bool
func True() bool { return true }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	propPkg, err := (&types.Config{}).Check(modulePath+"/ui/prop", fset, []*ast.File{propFile}, nil)
	if err != nil {
		t.Fatal(err)
	}

	widgetFile, err := parser.ParseFile(fset, "widget.go", `package widget
import "github.com/mira-lake/mila-ui/ui/prop"
type Options struct {
	Label prop.Text
	Busy  prop.Bool
}
func New(label prop.Text, opts Options) Options { return opts }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	imp := mapPackageImporter{modulePath + "/ui/prop": propPkg}
	widgetPkg, err := (&types.Config{Importer: imp}).Check(modulePath+"/ui/widget", fset, []*ast.File{widgetFile}, nil)
	if err != nil {
		t.Fatal(err)
	}

	propSnap := formatPackageAPISnapshot("ui/prop", propPkg)
	for _, want := range []string{
		"pkg ui/prop",
		"  type Bool = func() bool",
		"  type Text = func() string",
		"  func True() bool",
	} {
		if !strings.Contains(propSnap, want) {
			t.Errorf("prop snapshot missing %q:\n%s", want, propSnap)
		}
	}

	widgetSnap := formatPackageAPISnapshot("ui/widget", widgetPkg)
	for _, want := range []string{
		"pkg ui/widget",
		"  func New(label prop.Text, opts Options) Options",
		"    field Busy prop.Bool",
		"    field Label prop.Text",
	} {
		if !strings.Contains(widgetSnap, want) {
			t.Errorf("widget snapshot missing %q:\n%s", want, widgetSnap)
		}
	}
	if strings.Contains(widgetSnap, "func() string") || strings.Contains(widgetSnap, "func() bool") {
		t.Errorf("widget snapshot erased prop.Text / prop.Bool aliases:\n%s", widgetSnap)
	}
}

func TestPublicAPISnapshotIncludesXNamespaceSorted(t *testing.T) {
	fset := token.NewFileSet()
	propFile, err := parser.ParseFile(fset, "prop.go", `package prop
type Text = func() string
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	propPkg, err := (&types.Config{}).Check(modulePath+"/ui/prop", fset, []*ast.File{propFile}, nil)
	if err != nil {
		t.Fatal(err)
	}

	sessionFile, err := parser.ParseFile(fset, "session.go", `package session
import "github.com/mira-lake/mila-ui/ui/prop"
type Tone uint8
type Options struct {
	Label prop.Text
	Tone  Tone
}
func Dot(o Options) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	sessionPkg, err := (&types.Config{Importer: mapPackageImporter{modulePath + "/ui/prop": propPkg}}).Check(
		modulePath+"/x/session", fset, []*ast.File{sessionFile}, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	idx := &publicUITypeIndex{
		byPath: map[string]*types.Package{
			"x/session": sessionPkg,
			"ui/prop":   propPkg,
		},
	}
	snap := buildPublicAPISnapshot(idx)
	uiPos := strings.Index(snap, "pkg ui/prop\n")
	xPos := strings.Index(snap, "pkg x/session\n")
	if uiPos < 0 || xPos < 0 || uiPos >= xPos {
		t.Fatalf("expected pkg ui/prop sorted before pkg x/session, got:\n%s", snap)
	}
	for _, want := range []string{
		"pkg x/session\n",
		"  func Dot(o Options)\n",
		"    field Label prop.Text\n",
		"    field Tone Tone\n",
	} {
		if !strings.Contains(snap, want) {
			t.Errorf("snapshot missing %q:\n%s", want, snap)
		}
	}
}
