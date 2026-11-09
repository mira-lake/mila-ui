package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func requestTestReader() *RequestReaderState {
	return NewRequestReader(RequestRef{Program: "p", Session: "A", Thread: "thread", Request: "r", Version: "v1", Window: "w1", Source: "source"}, []RequestField{{ID: "raw", Title: "original", Text: ActivityText{Label: "body", Text: `{"n":9007199254740993,"n":0}`, Language: "json", Coverage: ActivityPartial}}, {ID: "answer", Title: "answer", Text: ActivityText{Coverage: ActivityMissing}}})
}
func requestTestRead(s *RequestReaderState, idx int) RequestRead {
	f := s.Fields[idx]
	f.Reading.Open = true
	r, _ := f.Reading.BeginRead()
	return RequestRead{s.Ref, f.ID, r}
}
func TestRequestReaderSegmentFailuresAndObsolete(t *testing.T) {
	s := requestTestReader()
	r := requestTestRead(s, 0)
	original := s.Fields[0].Reading.Detail.Summary.Text
	for _, mutate := range []func(*RequestRead){func(r *RequestRead) { r.Ref.Request = "other" }, func(r *RequestRead) { r.Ref.Window = "other" }, func(r *RequestRead) { r.Ref.Source = "other" }, func(r *RequestRead) { r.Ref.Version = "other" }, func(r *RequestRead) { r.Field = "answer" }, func(r *RequestRead) { r.Read.Generation++ }} {
		wrong := r
		mutate(&wrong)
		if s.Apply(wrong, ActivityText{Coverage: ActivityComplete}, "") {
			t.Fatal("wrong identity accepted")
		}
	}
	if !s.Apply(r, ActivityText{}, "read failed") || s.Fields[0].Reading.Detail.Summary.Text != original {
		t.Fatal("failed read erased partial")
	}
	old := requestTestRead(s, 0)
	s.Close()
	s.Reopen()
	current := requestTestRead(s, 0)
	if s.Apply(old, ActivityText{Coverage: ActivityComplete}, "") {
		t.Fatal("close/reopen accepted old")
	}
	if !s.Apply(current, ActivityText{Text: original, Language: "json", Coverage: ActivityComplete}, "") {
		t.Fatal("current rejected")
	}
	s.ReviseField("raw")
	revision := requestTestRead(s, 0)
	s.ReviseField("raw")
	if s.Apply(revision, ActivityText{Coverage: ActivityComplete}, "") {
		t.Fatal("old field revision accepted")
	}
	if s.Ref.Round != "" {
		t.Fatal("fabricated round")
	}
}
func TestRequestReaderSharedJSONInvalidation(t *testing.T) {
	s := requestTestReader()
	f := s.Fields[0]
	f.Reading.Open = true
	tt := ui.NewTester(func(c *ui.Context) { RequestReader(c, s, RequestReaderOptions{Ref: s.Ref}) }, 800, 1200)
	if tt.HasText("格式化 · body") {
		t.Fatal("partial JSON format")
	}
	r := requestTestRead(s, 0)
	s.Apply(r, ActivityText{Label: "body", Text: `{"n":9007199254740993,"n":0}`, Language: "json", Coverage: ActivityComplete}, "")
	tt.Frame()
	if !tt.HasText("格式化 · body") {
		t.Fatal("complete JSON not shared")
	}
	f.Reading.readers[0].Formatted = true
	tt.Frame()
	if !f.Reading.readers[0].json.ready {
		t.Fatal("shared cache not populated")
	}
	s.ReviseField("raw")
	r = requestTestRead(s, 0)
	s.Apply(r, ActivityText{Label: "body", Text: `{"broken":`, Language: "json", Coverage: ActivityPartial}, "")
	tt.Frame()
	if f.Reading.readers[0].json.ready || tt.HasText("格式化 · body") {
		t.Fatal("partial retained stale JSON cache")
	}
}
