package architecture_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
	"github.com/mira-lake/mila-ui/x/filepanel"
	"github.com/mira-lake/mila-ui/x/messagenav"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/shell"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

// TestPrefsPersistenceContract enforces the library-wide persistence contract
// for every exported *Prefs struct in ui/* and x/*:
//   - Zero unexported fields (no hidden initialization flags or caches).
//   - Zero pointer fields, functions, channels, interfaces, or MyGo runtime types.
//   - Explicit snake_case json tags using omitempty or omitzero on every field.
//   - Zero value marshals cleanly to "{}" (incremental default-override storage).
func TestPrefsPersistenceContract(t *testing.T) {
	lookup := compiledUITypeLookup(t)

	zeroValues := map[string]any{
		"theme.AppearancePrefs":          theme.AppearancePrefs{},
		"shell.Prefs":                    shell.Prefs{},
		"messagenav.NavigatorPrefs":      messagenav.NavigatorPrefs{},
		"sidebar.WorkspacePrefs":         sidebar.WorkspacePrefs{},
		"changespanel.Prefs":             changespanel.Prefs{},
		"filepanel.EditorPrefs":          filepanel.EditorPrefs{},
		"filepanel.Prefs":                filepanel.Prefs{},
		"sessioncanvas.CompanionPrefs":   sessioncanvas.CompanionPrefs{},
		"threadpanel.CollaborationPrefs": threadpanel.CollaborationPrefs{},
	}

	discovered := make(map[string]bool, len(zeroValues))
	forEachPublicUIType(t, func(pkg string, decl *ast.TypeSpec, pos token.Position) {
		name := decl.Name.Name
		if !strings.HasSuffix(name, "Prefs") {
			return
		}
		typObj := lookup(pos.Filename, name)
		if typObj == nil {
			t.Errorf("%s: failed to resolve compiled type for %s.%s", pos, pkg, name)
			return
		}
		st, ok := typObj.Type().Underlying().(*types.Struct)
		if !ok {
			return
		}

		fq := pkg + "." + name
		discovered[fq] = true
		if _, ok := zeroValues[fq]; !ok {
			t.Errorf("%s: register %s in TestPrefsPersistenceContract zeroValues map to verify zero-value JSON marshaling", pos, fq)
		}

		for i := range st.NumFields() {
			f := st.Field(i)
			if !f.Exported() {
				t.Errorf("%s: %s must not contain unexported field %q (breaks lossless JSON persistence)", pos, fq, f.Name())
				continue
			}
			if reason := nonPersistentFieldProblem(f.Type()); reason != "" {
				t.Errorf("%s: %s.%s (%s) violates pure-value persistence contract: %s", pos, fq, f.Name(), f.Type(), reason)
			}
			rawTag := st.Tag(i)
			jsonTag := reflect.StructTag(rawTag).Get("json")
			if jsonTag == "" || jsonTag == "-" {
				t.Errorf("%s: %s.%s must declare an explicit json tag", pos, fq, f.Name())
				continue
			}
			parts := strings.Split(jsonTag, ",")
			key := parts[0]
			if key == "" || !isSnakeCaseJSONKey(key) {
				t.Errorf("%s: %s.%s json key %q must be snake_case", pos, fq, f.Name(), key)
			}
			hasOmit := false
			for _, opt := range parts[1:] {
				if opt == "omitempty" || opt == "omitzero" {
					hasOmit = true
					break
				}
			}
			if !hasOmit {
				t.Errorf("%s: %s.%s json tag %q must include omitempty or omitzero so zero-value defaults omit cleanly", pos, fq, f.Name(), jsonTag)
			}
		}
	})

	for fq, zero := range zeroValues {
		if !discovered[fq] {
			t.Errorf("TestPrefsPersistenceContract: registered %s no longer exists in ui/* or x/*", fq)
			continue
		}
		data, err := json.Marshal(zero)
		if err != nil {
			t.Errorf("%s: json.Marshal(zero) failed: %v", fq, err)
			continue
		}
		if string(data) != "{}" {
			t.Errorf("%s: json.Marshal(zero) = %s, want {}", fq, string(data))
		}
	}
}

func nonPersistentFieldProblem(t types.Type) string {
	switch u := t.(type) {
	case *types.Named:
		if pkg := u.Obj().Pkg(); pkg != nil && strings.HasPrefix(pkg.Path(), mygoUIImportPath) {
			return "MyGo runtime UI type cannot live inside Prefs"
		}
		// Allow named value types that implement custom JSON marshaling (e.g. theme.Tint).
		if implementsJSONValueCodec(u) {
			return ""
		}
		return nonPersistentFieldProblem(u.Underlying())
	case *types.Alias:
		return nonPersistentFieldProblem(types.Unalias(u))
	case *types.Basic:
		return ""
	case *types.Pointer:
		return "pointer fields are forbidden in Prefs"
	case *types.Signature:
		return "function fields are forbidden in Prefs"
	case *types.Chan:
		return "channel fields are forbidden in Prefs"
	case *types.Interface:
		return "interface fields are forbidden in Prefs"
	case *types.Slice:
		return nonPersistentFieldProblem(u.Elem())
	case *types.Array:
		return nonPersistentFieldProblem(u.Elem())
	case *types.Map:
		if err := nonPersistentFieldProblem(u.Key()); err != "" {
			return "map key: " + err
		}
		return nonPersistentFieldProblem(u.Elem())
	case *types.Struct:
		for i := range u.NumFields() {
			f := u.Field(i)
			if !f.Exported() {
				return "nested struct contains unexported field " + f.Name()
			}
			if err := nonPersistentFieldProblem(f.Type()); err != "" {
				return f.Name() + ": " + err
			}
		}
		return ""
	default:
		return "unsupported field type"
	}
}

func implementsJSONValueCodec(named *types.Named) bool {
	valMSet := types.NewMethodSet(named)
	ptrMSet := types.NewMethodSet(types.NewPointer(named))
	return hasMarshalJSONSignature(valMSet.Lookup(nil, "MarshalJSON")) &&
		hasUnmarshalJSONSignature(ptrMSet.Lookup(nil, "UnmarshalJSON"))
}

func hasMarshalJSONSignature(sel *types.Selection) bool {
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 2 {
		return false
	}
	return types.Identical(sig.Results().At(0).Type(), types.NewSlice(types.Typ[types.Byte])) &&
		types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}

func hasUnmarshalJSONSignature(sel *types.Selection) bool {
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return false
	}
	return types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Typ[types.Byte])) &&
		types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("error").Type())
}

func TestImplementsJSONValueCodecChecksExactSignatures(t *testing.T) {
	const src = `package fixture

type GoodCodec struct {
	raw float32
}

func (GoodCodec) MarshalJSON() ([]byte, error)   { return nil, nil }
func (*GoodCodec) UnmarshalJSON([]byte) error    { return nil }

type BadSignatures struct {
	raw float32
}

func (BadSignatures) MarshalJSON() string        { return "" }
func (*BadSignatures) UnmarshalJSON()            {}

type PtrOnlyMarshal struct {
	raw float32
}

func (*PtrOnlyMarshal) MarshalJSON() ([]byte, error) { return nil, nil }
func (*PtrOnlyMarshal) UnmarshalJSON([]byte) error   { return nil }

type CustomBytes []byte

type WrongSliceType struct {
	raw float32
}

func (WrongSliceType) MarshalJSON() (CustomBytes, error) { return nil, nil }
func (*WrongSliceType) UnmarshalJSON(CustomBytes) error  { return nil }

type MissingUnmarshal struct {
	raw float32
}

func (MissingUnmarshal) MarshalJSON() ([]byte, error) { return nil, nil }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	conf := types.Config{}
	pkg, err := conf.Check("fixture", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatalf("type-check fixture: %v", err)
	}

	namedType := func(name string) *types.Named {
		t.Helper()
		obj := pkg.Scope().Lookup(name)
		if obj == nil {
			t.Fatalf("missing fixture type %q", name)
		}
		named, ok := obj.Type().(*types.Named)
		if !ok {
			t.Fatalf("fixture %q is %T, want *types.Named", name, obj.Type())
		}
		return named
	}

	for _, tc := range []struct {
		name string
		want bool
	}{
		{"GoodCodec", true},
		{"BadSignatures", false},
		{"PtrOnlyMarshal", false},
		{"WrongSliceType", false},
		{"MissingUnmarshal", false},
	} {
		named := namedType(tc.name)
		if got := implementsJSONValueCodec(named); got != tc.want {
			t.Errorf("implementsJSONValueCodec(%s) = %v, want %v", tc.name, got, tc.want)
		}
		problem := nonPersistentFieldProblem(named)
		if tc.want && problem != "" {
			t.Errorf("nonPersistentFieldProblem(%s) = %q, want empty", tc.name, problem)
		}
		if !tc.want && problem == "" {
			t.Errorf("nonPersistentFieldProblem(%s) accepted invalid JSON codec", tc.name)
		}
	}
}

func isSnakeCaseJSONKey(s string) bool {
	if s == "" || s[0] == '_' || s[len(s)-1] == '_' {
		return false
	}
	prevUnderscore := false
	for i := range len(s) {
		ch := s[i]
		if ch == '_' {
			if prevUnderscore {
				return false
			}
			prevUnderscore = true
			continue
		}
		prevUnderscore = false
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')) {
			return false
		}
	}
	return true
}
