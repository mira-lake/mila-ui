package mila

import "testing"

func TestChapterDraftExactValidationAndDescriptionMeaning(t *testing.T) {
	d := ChapterDraft{Ref: ChapterRef{Session: "s", Round: "r", Chapter: "c", Window: "w"}, Title: "  "}
	if _, ok := d.Intent(2, 3); ok {
		t.Fatal("blank")
	}
	d.Title = "同名"
	d.Description = "old"
	i, ok := d.Intent(2, 3)
	if !ok || i.Description.Replace || i.Title != "同名" {
		t.Fatal(i)
	}
	d.Title = "同名标题"
	if _, ok := d.Intent(2, 3); ok || d.Title != "同名标题" {
		t.Fatal("silent truncation")
	}
	d.Title = "同名"
	d.ReplaceDescription = true
	d.Description = ""
	i, ok = d.Intent(2, 3)
	if !ok || !i.Description.Replace || i.Description.Text != "" {
		t.Fatal("explicit clear")
	}
}
