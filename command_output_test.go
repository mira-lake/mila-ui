package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestCommandOutputOriginalRead(t *testing.T) {
	s := CommandOutputState{Ref: CommandOutputRef{Command: "same", Source: "old", Version: "1", Window: "w"}, Data: CommandOutputData{Text: "original\r\n"}}
	old := s.BeginRead()
	q := s.BeginRead()
	if s.Apply(old, CommandOutputData{}, "") {
		t.Fatal("old read accepted")
	}
	wrong := q
	wrong.Ref.Source = "other"
	if s.Apply(wrong, CommandOutputData{}, "") {
		t.Fatal("wrong source accepted")
	}
	wrong = q
	wrong.Ref.Window = "other"
	if s.Apply(wrong, CommandOutputData{}, "") {
		t.Fatal("wrong window accepted")
	}
	if !s.Apply(q, CommandOutputData{}, "read failed") || s.Data.Text != "original\r\n" {
		t.Fatal("failure erased source")
	}
	q = s.BeginRead()
	s.Close()
	if s.Apply(q, CommandOutputData{}, "") {
		t.Fatal("closed read accepted")
	}
}
func TestCommandOutputNativeReading(t *testing.T) {
	s := CommandOutputState{Ref: CommandOutputRef{Command: "a"}, Data: CommandOutputData{Text: strings.Repeat("原始 **not Markdown**\r\n", 50), Coverage: CommandPartial}}
	tt := ui.NewTester(func(c *ui.Context) { CommandOutput(c, &s, CommandOutputOptions{Ref: s.Ref, Height: 200}) }, 390, 844)
	tt.Frame()
	if !tt.HasText("退出码") {
		t.Fatal("missing independent exit fact")
	}
}
