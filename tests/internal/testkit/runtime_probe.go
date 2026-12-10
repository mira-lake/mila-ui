package testkit

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

const scenePkgPath = "github.com/egoist/mygo/internal/scene"

var (
	uiPkgPath     = reflect.TypeFor[ui.Context]().PkgPath()
	uint64Type    = reflect.TypeFor[uint64]()
	intType       = reflect.TypeFor[int]()
	anyType       = reflect.TypeFor[any]()
	canvasPtrType = reflect.TypeFor[*ui.Canvas]()
)

// RuntimeOwner constrains MyGo types that hold a window runtime engine.
type RuntimeOwner interface {
	*ui.Context | *ui.Tester | *ui.Painter
}

func isNamedStruct(t reflect.Type, pkgPath, name string) bool {
	return t != nil && t.Kind() == reflect.Struct && t.PkgPath() == pkgPath && t.Name() == name
}

func isNamedStructPtr(t reflect.Type, pkgPath, name string) bool {
	return t != nil && t.Kind() == reflect.Pointer && isNamedStruct(t.Elem(), pkgPath, name)
}

func runtimeStruct(t testing.TB, owner any, ownerName string) reflect.Value {
	t.Helper()
	v := reflect.ValueOf(owner)
	if !v.IsValid() || v.Kind() != reflect.Pointer || v.IsNil() {
		t.Fatalf("testkit: %s is nil", ownerName)
	}
	elem := v.Elem()
	if elem.Kind() != reflect.Struct {
		t.Fatalf("testkit: %s has unexpected kind %v", ownerName, elem.Kind())
	}
	rt := elem.FieldByName("rt")
	if !rt.IsValid() || !isNamedStructPtr(rt.Type(), uiPkgPath, "engine") || rt.IsNil() {
		t.Fatalf("testkit: %s missing non-nil *%s.engine field rt (got %v)", ownerName, uiPkgPath, fieldTypeOrInvalid(rt))
	}
	return rt.Elem()
}

func fieldTypeOrInvalid(v reflect.Value) any {
	if !v.IsValid() {
		return "missing"
	}
	return v.Type()
}

func validateStatesMap(t testing.TB, states reflect.Value, ownerName string) (reflect.Value, reflect.Type) {
	t.Helper()
	if !states.IsValid() || states.Kind() != reflect.Map ||
		states.Type().Key() != uint64Type ||
		!isNamedStructPtr(states.Type().Elem(), uiPkgPath, "state") {
		t.Fatalf("testkit: %s runtime missing map[uint64]*%s.state field states (got %v)", ownerName, uiPkgPath, fieldTypeOrInvalid(states))
	}
	if states.IsNil() {
		t.Fatalf("testkit: %s runtime states map is nil", ownerName)
	}
	return states, states.Type().Elem().Elem()
}

func runtimeStatesMap(t testing.TB, owner any, ownerName string) (reflect.Value, reflect.Type) {
	t.Helper()
	rt := runtimeStruct(t, owner, ownerName)
	return validateStatesMap(t, rt.FieldByName("states"), ownerName)
}

func ownerLabel[T RuntimeOwner](owner T) string {
	switch any(owner).(type) {
	case *ui.Context:
		return "*ui.Context"
	case *ui.Tester:
		return "*ui.Tester"
	case *ui.Painter:
		return "*ui.Painter"
	default:
		return "runtime owner"
	}
}

func registeredRefsFromRuntime(t testing.TB, rt reflect.Value) int {
	t.Helper()
	refs := rt.FieldByName("refs")
	if !refs.IsValid() || refs.Kind() != reflect.Slice || !isNamedStructPtr(refs.Type().Elem(), uiPkgPath, "refState") {
		t.Fatalf("testkit: runtime missing []*%s.refState field refs (got %v)", uiPkgPath, fieldTypeOrInvalid(refs))
	}
	return refs.Len()
}

// RegisteredRefs returns the number of window handle registrations retained in
// the pinned MyGo runtime for c.
func RegisteredRefs(t testing.TB, c *ui.Context) int {
	t.Helper()
	return registeredRefsFromRuntime(t, runtimeStruct(t, c, "*ui.Context"))
}

func paintCountFromRuntime(t testing.TB, rt reflect.Value) uint64 {
	t.Helper()
	paints := rt.FieldByName("paints")
	if !paints.IsValid() || paints.Type() != uint64Type {
		t.Fatalf("testkit: runtime missing uint64 field paints (got %v)", fieldTypeOrInvalid(paints))
	}
	partPaints := rt.FieldByName("partPaints")
	if !partPaints.IsValid() || partPaints.Type() != intType {
		t.Fatalf("testkit: runtime missing int field partPaints (got %v)", fieldTypeOrInvalid(partPaints))
	}
	parts := partPaints.Int()
	if parts < 0 {
		t.Fatalf("testkit: runtime partPaints is negative (%d)", parts)
	}
	return paints.Uint() + uint64(parts)
}

// PaintCount returns the cumulative full-frame and partial-frame paint count
// recorded by the pinned MyGo runtime for tt.
func PaintCount(t testing.TB, tt *ui.Tester) uint64 {
	t.Helper()
	return paintCountFromRuntime(t, runtimeStruct(t, tt, "*ui.Tester"))
}

func activeEffectLayersFromStates(t testing.TB, states reflect.Value, ownerName string) int {
	t.Helper()
	states, stateType := validateStatesMap(t, states, ownerName)
	field, ok := stateType.FieldByName("effectLayer")
	if !ok || field.Type != canvasPtrType {
		t.Fatalf("testkit: runtime state struct missing %v field effectLayer (got %v)", canvasPtrType, field.Type)
	}
	count := 0
	iter := states.MapRange()
	for iter.Next() {
		st := iter.Value()
		if st.IsNil() {
			t.Fatalf("testkit: %s runtime states[%d] is nil", ownerName, iter.Key().Uint())
		}
		if !st.Elem().FieldByIndex(field.Index).IsNil() {
			count++
		}
	}
	return count
}

// ActiveEffectLayers returns the number of element states in owner's MyGo
// runtime that currently hold an allocated offscreen effect layer.
func ActiveEffectLayers[T RuntimeOwner](t testing.TB, owner T) int {
	t.Helper()
	ownerName := ownerLabel(owner)
	rt := runtimeStruct(t, owner, ownerName)
	return activeEffectLayersFromStates(t, rt.FieldByName("states"), ownerName)
}

func activeMotionCountFromStates(t testing.TB, states reflect.Value, ownerName string) int {
	t.Helper()
	states, stateType := validateStatesMap(t, states, ownerName)
	field, ok := stateType.FieldByName("motions")
	if !ok || field.Type.Kind() != reflect.Map ||
		field.Type.Key() != anyType ||
		!isNamedStructPtr(field.Type.Elem(), uiPkgPath, "channel") {
		t.Fatalf("testkit: runtime state struct missing map[any]*%s.channel field motions (got %v)", uiPkgPath, field.Type)
	}
	count := 0
	iter := states.MapRange()
	for iter.Next() {
		st := iter.Value()
		if st.IsNil() {
			t.Fatalf("testkit: %s runtime states[%d] is nil", ownerName, iter.Key().Uint())
		}
		count += st.Elem().FieldByIndex(field.Index).Len()
	}
	return count
}

// ActiveMotionCount returns the total number of motion channels retained across
// all element states in owner's MyGo runtime.
func ActiveMotionCount[T RuntimeOwner](t testing.TB, owner T) int {
	t.Helper()
	ownerName := ownerLabel(owner)
	rt := runtimeStruct(t, owner, ownerName)
	return activeMotionCountFromStates(t, rt.FieldByName("states"), ownerName)
}

func drawOpCountFromPainterValue(t testing.TB, pv reflect.Value) int {
	t.Helper()
	if !pv.IsValid() || pv.Kind() != reflect.Pointer || pv.IsNil() {
		t.Fatal("testkit: *ui.Painter is nil")
	}
	scenePtr := pv.Elem().FieldByName("s")
	if !scenePtr.IsValid() || !isNamedStructPtr(scenePtr.Type(), scenePkgPath, "Scene") || scenePtr.IsNil() {
		t.Fatalf("testkit: *ui.Painter missing non-nil *%s.Scene field s (got %v)", scenePkgPath, fieldTypeOrInvalid(scenePtr))
	}
	ops := scenePtr.Elem().FieldByName("Ops")
	if !ops.IsValid() || ops.Kind() != reflect.Slice || !isNamedStruct(ops.Type().Elem(), scenePkgPath, "Op") {
		t.Fatalf("testkit: painter scene missing []%s.Op field Ops (got %v)", scenePkgPath, fieldTypeOrInvalid(ops))
	}
	return ops.Len()
}

// DrawOpCount returns the number of draw operations currently recorded in p's
// native scene.
func DrawOpCount(t testing.TB, p *ui.Painter) int {
	t.Helper()
	return drawOpCountFromPainterValue(t, reflect.ValueOf(p))
}
