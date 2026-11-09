package mila

import "github.com/egoist/mygo/ui"

// RequestRef preserves original native scope. Round is optional for thread-level
// requests. Version describes definitions, Source describes saved body identity.
type RequestRef struct{ Program, Session, Thread, Round, Request, Version, Window, Source string }

// RequestRead captures an explicit field read, never an answer or approval.
type RequestRead struct {
	Ref   RequestRef
	Field string
	Read  ActivityRead
}

// RequestFieldState reuses the single Activity reader and read-acceptance model.
// Treat IDs as original field identities. Keep masked bytes exactly as supplied
// by the host; this reader makes no secrecy or non-retention promises.
type RequestFieldState struct {
	ID, Title string
	Reading   ActivityState
}

// RequestReaderState owns only local readers. Initialize outside rendering and
// retain per original request/window. All methods run on the owning UI thread.
type RequestReaderState struct {
	Ref    RequestRef
	Fields []*RequestFieldState
	Closed bool
}

// RequestField supplies a stable original field ID independently of its label.
type RequestField struct {
	ID, Title string
	Text      ActivityText
}

// NewRequestReader builds independent field readers using the shared reading
// implementation. No round is synthesized when the native request has none.
func NewRequestReader(ref RequestRef, fields []RequestField) *RequestReaderState {
	s := &RequestReaderState{Ref: ref}
	for _, f := range fields {
		if f.Text.Label == "" {
			f.Text.Label = f.Title
		}
		s.Fields = append(s.Fields, &RequestFieldState{ID: f.ID, Title: f.Title, Reading: ActivityState{Ref: ActivityRef{Session: ref.Session, Turn: ref.Round, Call: ref.Request + "/" + f.ID, Window: ref.Window}, Source: ref.Source, Detail: ActivityDetail{Summary: f.Text, Complete: f.Text.Coverage == ActivityComplete || f.Text.Coverage == ActivityEmpty}}})
	}
	return s
}

// Apply replaces the full loaded field snapshot; partial reads include already
// loaded bytes. Failure preserves prior content. Publish via originalWindow.Update.
func (s *RequestReaderState) Apply(r RequestRead, text ActivityText, failure string) bool {
	if s.Closed || r.Ref != s.Ref {
		return false
	}
	for _, f := range s.Fields {
		if f.ID == r.Field {
			if text.Label == "" {
				text.Label = f.Title
			}
			if text.Coverage > ActivityComplete {
				return false
			}
			return f.Reading.Apply(r.Read, ActivityDetail{Summary: text, Complete: text.Coverage == ActivityComplete || text.Coverage == ActivityEmpty}, failure)
		}
	}
	return false
}

// Close invalidates pending reads but keeps content/modes/scroll. On permanent
// disposal close and release the state, callbacks and original card models.
func (s *RequestReaderState) Close() {
	s.Closed = true
	for _, f := range s.Fields {
		f.Reading.Close()
	}
}

// Reopen retains loaded data; old read tokens remain invalid after reopening.
func (s *RequestReaderState) Reopen() { s.Closed = false }

// ReviseField invalidates a field read for newer content from the SAME source.
// Definitions/source/window changes require a new original RequestReaderState.
func (s *RequestReaderState) ReviseField(id string) {
	for _, f := range s.Fields {
		if f.ID == id {
			f.Reading.InvalidateRead()
		}
	}
}

// RequestReaderOptions separates read and reconciliation from original cards.
// Card composes the existing QuestionCard/ApprovalCard/ElicitationCard with its
// SAME retained state at one loaded original position; omit at temporary links.
// Status/Delivery are independent authoritative copy, never inferred from reads.
type RequestReaderOptions struct {
	Ref                            RequestRef
	Title, Scope, Status, Delivery string
	Read                           func(RequestRead)
	Check                          func(RequestRef)
	Unknown                        bool
	Card                           func()
}

// RequestReader uses ActivityCard for every field, sharing exact JSON/code/raw
// presentation, caches, native selection and bounded scroll. It never answers.
func RequestReader(c *ui.Context, s *RequestReaderState, o RequestReaderOptions) ui.Element {
	if s.Closed || o.Ref != s.Ref {
		return ui.Text(c, "原请求阅读已关闭或身份不匹配")
	}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Text(c, o.Title).FontSize(FontSection).FontWeight(600)
		for _, fact := range []string{o.Scope, o.Status, o.Delivery} {
			if fact != "" {
				ui.Text(c, fact).Selectable()
			}
		}
		if o.Unknown && o.Check != nil {
			StyleButton(c, ui.Button(c, "核对原请求"), ButtonStyle{Variant: Quiet}).OnClick(func() { o.Check(o.Ref) })
		}
		if o.Card != nil {
			c.Key("original-request-card")
			o.Card()
		}
		for _, f := range s.Fields {
			c.Key(f.ID)
			var read func(ActivityRead)
			if o.Read != nil {
				read = func(token ActivityRead) { o.Read(RequestRead{s.Ref, f.ID, token}) }
			}
			ActivityCard(c, &f.Reading, ActivityOptions{Ref: f.Reading.Ref, Source: s.Ref.Source, Title: f.Title, Name: f.Title, PublicSummary: true, Read: read})
		}
	})
}
