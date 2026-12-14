package codeeditor_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func modifiedOverrideBuffer(edited bool) *editor.Buffer {
	source := strings.Repeat("const value = 42; // source\n", 10000)
	buffer := editor.NewBuffer(source)
	if edited {
		buffer.Set(strings.TrimSuffix(source, "\n") + " // edited\n")
	}
	return buffer
}

func TestCodeEditorModifiedOverrideControlsStatus(t *testing.T) {
	state := editor.State{Buffer: modifiedOverrideBuffer(true)}
	overrideActive := ui.NewSignal(false)
	authoritative := false
	rev := ui.NewSignal(uint64(0))
	tt := testkit.New(t, func() {
		ui.DynamicOn(overrideActive.Get, func(on bool) {
			var mod prop.Bool
			if on {
				mod = func() bool { return authoritative }
			}
			codeeditor.CodeEditor(&state, codeeditor.Options{Modified: mod, Revision: rev.Get})
		})
	}, testkit.WithSize(480, 420))
	if !tt.HasText("已修改") || tt.HasText("未修改") {
		t.Fatal("native modified state was not preserved without an override")
	}
	overrideActive.Set(true)
	tt.Frame()
	if !tt.HasText("未修改") || tt.HasText("已修改") {
		t.Fatal("false authoritative override did not clear the modified status")
	}
	authoritative = true
	rev.Set(1)
	tt.Frame()
	if !tt.HasText("已修改") || tt.HasText("未修改") {
		t.Fatal("true authoritative override did not set the modified status")
	}
	overrideActive.Set(false)
	tt.Frame()
	if !tt.HasText("已修改") || tt.HasText("未修改") {
		t.Fatal("removing the override did not restore native modified state")
	}
}

func TestCodeEditorModifiedOverrideSkipsEditedBufferComparison(t *testing.T) {
	for _, tc := range []struct {
		name       string
		modified   prop.Bool
		hideStatus bool
	}{
		{name: "override", modified: prop.False},
		{name: "hidden status", hideStatus: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := editor.State{Buffer: modifiedOverrideBuffer(true)}
			if !state.Buffer.Modified() {
				t.Fatal("fixture is not natively modified")
			}
			tt := testkit.New(t, func() {
				codeeditor.CodeEditor(&state, codeeditor.Options{Controls: true, Copy: true, Height: 260, Modified: tc.modified, HideStatus: tc.hideStatus})
			}, testkit.WithSize(620, 400))
			tt.Frame()
			const frames = 16
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			for range frames {
				tt.Frame()
			}
			runtime.ReadMemStats(&after)
			bytesPerFrame := (after.TotalAlloc - before.TotalAlloc) / frames
			if bytesPerFrame > 64*1024 {
				t.Fatalf("allocated %d bytes per warm frame on an edited 10000-line buffer; want at most 65536", bytesPerFrame)
			}
		})
	}
}

func BenchmarkCodeEditorModifiedOverride(b *testing.B) {
	for _, edited := range []bool{false, true} {
		name := "saved"
		if edited {
			name = "edited"
		}
		b.Run(name, func(b *testing.B) {
			state := editor.State{Buffer: modifiedOverrideBuffer(edited)}
			tt := testkit.New(b, func() {
				codeeditor.CodeEditor(&state, codeeditor.Options{Controls: true, Copy: true, Height: 260, Modified: prop.False})
			}, testkit.WithSize(620, 400))
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func BenchmarkCodeEditorNativeModified(b *testing.B) {
	for _, tc := range []struct {
		name       string
		hideStatus bool
	}{
		{name: "visible"},
		{name: "hidden", hideStatus: true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			state := editor.State{Buffer: modifiedOverrideBuffer(true)}
			tt := testkit.New(b, func() {
				codeeditor.CodeEditor(&state, codeeditor.Options{Controls: true, Copy: true, Height: 260, HideStatus: tc.hideStatus})
			}, testkit.WithSize(620, 400))
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
