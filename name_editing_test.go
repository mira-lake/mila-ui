package mila_test

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestNameEditingNativeEvents(t *testing.T) {
	draft := "原名"
	saves := 0
	state := mila.Unsaved
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		mila.NameEditor(c, &draft, mila.NameEditOptions{ValueEditOptions: mila.ValueEditOptions{Label: "Name", State: state, Save: mila.EditAction{Label: "Save", Run: func() { saves++ }}, Check: mila.EditAction{Label: "Check", Run: func() {}}}, Prefix: "松", InsertLabel: "Prefix", Proposal: "生成提案", AdoptLabel: "Adopt"})
	}, 390, 844)
	tt.Click("Name")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("人工稿")
	tt.Key(0, ui.KeyEnter)
	if saves != 0 {
		t.Fatal("Enter saved")
	}
	tt.Compose("候选", 2)
	tt.Key(0, ui.KeyEnter)
	if saves != 0 {
		t.Fatal("composition saved")
	}
	tt.Compose("", 0)
	tt.Type("中文")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.SetClipboard("")
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != draft {
		t.Fatalf("copy got %q want %q", tt.Clipboard(), draft)
	}
	before := draft
	tt.SetClipboard("👨‍👩‍👧‍👦")
	tt.Key(ui.Ctrl, ui.KeyV)
	if draft != "👨‍👩‍👧‍👦" {
		t.Fatalf("paste %q", draft)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if draft != before {
		t.Fatalf("native undo %q want %q", draft, before)
	}
	tt.Click("Prefix")
	tt.Click("Prefix")
	if draft != "松"+before {
		t.Fatalf("prefix stacked: %q", draft)
	}
	tt.Click("Adopt")
	if draft != "生成提案" || saves != 0 {
		t.Fatal("adoption not draft-only")
	}
	state = mila.SaveUnknown
	tt.Frame()
	tt.Click("Save")
	if saves != 0 {
		t.Fatal("unknown resubmitted")
	}
}
func TestEmojiWholeSequencesAndReceipts(t *testing.T) {
	for _, seq := range []string{"👨‍👩‍👧‍👦", "👩🏽‍💻", "❤️", "🇨🇳", "🏳️‍🌈"} {
		t.Run(seq, func(t *testing.T) {
			draft := ""
			saved := "🙂"
			sent := ""
			state := mila.Unsaved
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(true))
				mila.EmojiEditor(c, &draft, mila.EmojiEditOptions{ValueEditOptions: mila.ValueEditOptions{Label: "Emoji", State: state, ConfirmedText: saved, Save: mila.EditAction{Label: "Save", Run: func() { sent = draft; state = mila.Saving }}}, Candidates: []string{seq}, RemoveLabel: "Remove"})
			}, 390, 844)
			tt.Click(seq)
			tt.Click("Emoji")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyBackspace)
			if draft != "" {
				t.Fatalf("grapheme deletion split sequence: %q", draft)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if draft != seq {
				t.Fatalf("native grapheme undo: %q", draft)
			}
			tt.Click("Save")
			if sent != seq || saved != "🙂" {
				t.Fatalf("intent %q, saved %q", sent, saved)
			}
			state = mila.SaveFailed
			tt.Frame()
			if draft != seq || saved != "🙂" {
				t.Fatal("failure lost values")
			}
			tt.Click("Remove")
			tt.Click("Save")
			if sent != "" {
				t.Fatal("removal not explicit empty intent")
			}
		})
	}
}
