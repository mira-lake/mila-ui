package prop_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func assertStringValue[V ui.StringValue](V) {}
func assertBoolValue[V ui.BoolValue](V)     {}
func assertIntValue[V prop.IntValue](V)     {}

func TestPropSatisfiesMyGoValueConstraints(t *testing.T) {
	var txt prop.Text = prop.Str("hello")
	var flag prop.Bool = prop.True
	assertStringValue(txt)
	assertBoolValue(flag)
	assertIntValue(42)
	assertIntValue(func() int { return 7 })

	// Compile-time and runtime verification against native MyGo APIs directly
	// without casts or wrapper closures.
	shown := prop.Flag(true)
	disabled := prop.True
	label := prop.Str("Action")
	body := prop.Str("Visible body")

	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			el := ui.Text(body).Label(label).Disabled(disabled)
			_ = el
		})
	})

	if !h.HasText("Visible body") {
		t.Fatal("expected ui.Text(prop.Text) inside ui.Show(prop.Bool) to render")
	}
	h.AssertClean()
}

func TestPropNilSafetyAndHelpers(t *testing.T) {
	if got := prop.Str(""); got != nil {
		t.Fatal("Str(\"\") must return nil")
	}
	if got := prop.ReadText(nil); got != "" {
		t.Fatalf("ReadText(nil) = %q, want empty", got)
	}
	if got := prop.ReadText(prop.Str("save")); got != "save" {
		t.Fatalf("ReadText(Str(\"save\")) = %q, want \"save\"", got)
	}
	if got := prop.TextOr(nil, "default"); got != "default" {
		t.Fatalf("TextOr(nil, \"default\") = %q, want \"default\"", got)
	}
	if got := prop.TextOr(func() string { return "" }, "default"); got != "default" {
		t.Fatalf("TextOr(empty, \"default\") = %q, want \"default\"", got)
	}
	if got := prop.TextOr(prop.Str("custom"), "default"); got != "custom" {
		t.Fatalf("TextOr(Str(\"custom\"), \"default\") = %q, want \"custom\"", got)
	}

	if prop.ReadBool(nil) {
		t.Fatal("ReadBool(nil) = true, want false")
	}
	if !prop.ReadBool(prop.True) {
		t.Fatal("ReadBool(True) = false, want true")
	}
	if prop.ReadBool(prop.False) {
		t.Fatal("ReadBool(False) = true, want false")
	}
	if !prop.BoolOr(nil, true) {
		t.Fatal("BoolOr(nil, true) = false, want true")
	}
	if prop.BoolOr(nil, false) {
		t.Fatal("BoolOr(nil, false) = true, want false")
	}
	if prop.BoolOr(prop.False, true) {
		t.Fatal("BoolOr(False, true) = true, want false")
	}
	if !prop.BoolOr(prop.True, false) {
		t.Fatal("BoolOr(True, false) = false, want true")
	}

	if got := prop.Flag(false); got != nil {
		t.Fatal("Flag(false) must return nil")
	}
	gotTrue := prop.Flag(true)
	if gotTrue == nil || !gotTrue() {
		t.Fatal("Flag(true) must report true")
	}
	if reflect.ValueOf(gotTrue).Pointer() != reflect.ValueOf(prop.True).Pointer() {
		t.Fatal("Flag(true) must return prop.True directly")
	}

	notNil := prop.Not(nil)
	if reflect.ValueOf(notNil).Pointer() != reflect.ValueOf(prop.True).Pointer() || !notNil() {
		t.Fatal("Not(nil) must return prop.True")
	}
	state := false
	inv := prop.Not(func() bool { return state })
	if !inv() {
		t.Fatal("Not(false) = false, want true")
	}
	state = true
	if inv() {
		t.Fatal("Not(true) = true, want false")
	}
}

func TestPropFlagZeroAllocs(t *testing.T) {
	allocsTrue := testing.AllocsPerRun(100, func() {
		f := prop.Flag(true)
		if !f() {
			t.Fatal("expected true")
		}
	})
	if allocsTrue != 0 {
		t.Fatalf("Flag(true) allocs = %v, want 0", allocsTrue)
	}
	allocsFalse := testing.AllocsPerRun(100, func() {
		if prop.Flag(false) != nil {
			t.Fatal("expected nil")
		}
	})
	if allocsFalse != 0 {
		t.Fatalf("Flag(false) allocs = %v, want 0", allocsFalse)
	}
	allocsNotNil := testing.AllocsPerRun(100, func() {
		f := prop.Not(nil)
		if !f() {
			t.Fatal("expected true")
		}
	})
	if allocsNotNil != 0 {
		t.Fatalf("Not(nil) allocs = %v, want 0", allocsNotNil)
	}
}

func TestPropStaticBindingPassesAssertClean(t *testing.T) {
	sigText := ui.NewSignal("Live")
	sigDis := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Text(prop.Str("Static")).Disabled(prop.True)
			ui.Text(sigText.Get).Disabled(sigDis.Get)
		})
	})

	if !h.HasText("Static") || !h.HasText("Live") {
		t.Fatal("expected both static and reactive prop bindings to render")
	}
	sigText.Set("Updated")
	sigDis.Set(true)
	h.Frame()
	if !h.HasText("Updated") {
		t.Fatal("expected reactive prop.Text update")
	}
	h.AssertClean()
}

func TestPropNumericHelpersAndZeroAllocs(t *testing.T) {
	var i prop.Int = prop.IntVal(7)
	var f32 prop.Float32 = prop.Float32Val(1.5)
	var f64 prop.Float64 = prop.Float64Val(0.85)
	assertIntValue(i)

	if prop.ReadInt(nil) != 0 || prop.ReadInt(i) != 7 || prop.IntOr(nil, 4) != 4 || prop.IntOr(prop.IntVal(0), 4) != 0 {
		t.Fatal("unexpected Int reader helper behavior")
	}
	if prop.ReadFloat32(nil) != 0 || prop.ReadFloat32(f32) != 1.5 || prop.Float32Or(nil, 2.5) != 2.5 || prop.Float32Or(prop.Float32Val(0), 2.5) != 0 {
		t.Fatal("unexpected Float32 reader helper behavior")
	}
	if prop.ReadFloat64(nil) != 0 || prop.ReadFloat64(f64) != 0.85 || prop.Float64Or(nil, 0.5) != 0.5 || prop.Float64Or(prop.Float64Val(0), 0.5) != 0 {
		t.Fatal("unexpected Float64 reader helper behavior")
	}

	// Explicit negative zero preserves sign bit instead of collapsing to +0.
	neg32 := prop.Float32Val(float32(math.Copysign(0, -1)))
	if !math.Signbit(float64(neg32())) {
		t.Fatal("Float32Val(-0) lost sign bit")
	}
	neg64 := prop.Float64Val(math.Copysign(0, -1))
	if !math.Signbit(neg64()) {
		t.Fatal("Float64Val(-0) lost sign bit")
	}

	// Explicit zero helpers must be non-nil and zero-alloc.
	if allocs := testing.AllocsPerRun(100, func() {
		fn := prop.IntVal(0)
		if fn == nil || fn() != 0 {
			t.Fatal("IntVal(0) failed")
		}
	}); allocs != 0 {
		t.Fatalf("IntVal(0) allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		fn := prop.Float32Val(0)
		if fn == nil || fn() != 0 {
			t.Fatal("Float32Val(0) failed")
		}
	}); allocs != 0 {
		t.Fatalf("Float32Val(0) allocs = %v, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		fn := prop.Float64Val(0)
		if fn == nil || fn() != 0 {
			t.Fatal("Float64Val(0) failed")
		}
	}); allocs != 0 {
		t.Fatalf("Float64Val(0) allocs = %v, want 0", allocs)
	}
}
