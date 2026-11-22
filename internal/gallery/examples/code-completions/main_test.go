package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCompleteCallInOriginalBuffer(t *testing.T) {
	m := newModel()
	buffer := m.editor.Buffer
	tt := ui.NewTester(m.view, 600, 420)
	if err := tt.Click("Request completions"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Println") || !tt.HasText("Printf") {
		t.Fatal("the host did not provide visible completion candidates")
	}
	if err := tt.Click("Println"); err != nil {
		t.Fatal(err)
	}
	if m.editor.Buffer != buffer || !strings.Contains(buffer.String(), `fmt.Println("你好，世界")`) {
		t.Fatalf("the original buffer did not retain the completed call: %q", buffer.String())
	}
}
