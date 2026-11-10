package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
)

// ElicitationRef identifies the original definition and window. Round is optional:
// thread-level native requests must retain their absence of a turn identity.
type ElicitationRef struct{ Session, Thread, Round, Request, Version, Window string }

func (r ElicitationRef) valid() bool {
	return r.Session != "" && r.Thread != "" && r.Request != "" && r.Version != "" && r.Window != ""
}

// ElicitationKind selects presentation, independently of native protocol values.
type ElicitationKind uint8

const (
	ElicitationForm ElicitationKind = iota
	ElicitationURL
	ElicitationUnsupported
)

// FormKind enumerates the deliberately flat supported field subset.
type FormKind uint8

const (
	FormText FormKind = iota
	FormMulti
	FormBool
	FormNumber
	FormInteger
)

// FormOption uses stable IDs for selection; Value is the original string value.
type FormOption struct{ ID, Label, Value string }

// FormField declares constraints. Empty bounds/pattern mean absent; length and
// item counts use zero for no bound. Unsupported schemas need Limitation on the
// request, never a guessed conversion to these types. Secret fields are excluded.
type FormField struct {
	ID, Label, Help                          string
	Kind                                     FormKind
	Required                                 bool
	MinLength, MaxLength, MinItems, MaxItems int
	Pattern, Minimum, Maximum                string
	Options                                  []FormOption
}

// ElicitationAction maps an explicit action to the exact native decision.
// Answer includes form values; reject/cancel must leave Answer false.
type ElicitationAction struct {
	ID, Label, Decision string
	Answer              bool
}

// ElicitationRequest is caller evidence, including lossless stored original data.
// Limitation blocks answering an unsupported schema, while retaining raw details.
type ElicitationRequest struct {
	Ref                                                      ElicitationRef
	Kind                                                     ElicitationKind
	NativeType, Title, Server, Message, URL, Limitation, Raw string
	Fields                                                   []FormField
	Actions                                                  []ElicitationAction
}

func cloneElicitation(r ElicitationRequest) ElicitationRequest {
	r.Fields = slices.Clone(r.Fields)
	for i := range r.Fields {
		r.Fields[i].Options = slices.Clone(r.Fields[i].Options)
	}
	r.Actions = slices.Clone(r.Actions)
	return r
}

// FormValue keeps absence distinct from false, zero and an empty text value.
// Number stores the original JSON number lexeme without a float64 round trip.
type FormValue struct {
	Present      bool
	Text, Number string
	Bool         bool
	Selected     []string
}

func cloneFormValues(v map[string]FormValue) map[string]FormValue {
	out := make(map[string]FormValue, len(v))
	for k, x := range v {
		x.Selected = slices.Clone(x.Selected)
		out[k] = x
	}
	return out
}

// ElicitationStatus describes request evidence, never external authorization.
type ElicitationStatus uint8

const (
	ElicitationWaiting ElicitationStatus = iota
	ElicitationSending
	ElicitationDone
	ElicitationExpired
	ElicitationUnknown
	ElicitationNotSent
)

// ElicitationResult holds only authoritative history. Missing answers stay absent.
type ElicitationResult struct {
	Status                 ElicitationStatus
	Detail, Decision       string
	HasDecision, Retryable bool
	Values                 map[string]FormValue
}

// ElicitationSnapshot is detached from draft and definition; return it unchanged.
type ElicitationSnapshot struct {
	Request            ElicitationRequest
	Intent             uint64
	ActionID, Decision string
	Values             map[string]FormValue
}

func cloneElicitationSnapshot(s ElicitationSnapshot) ElicitationSnapshot {
	s.Request = cloneElicitation(s.Request)
	s.Values = cloneFormValues(s.Values)
	return s
}

// ElicitationState belongs to one original request/window. Methods run on the UI
// thread; publish asynchronous receipts using the original Window.Update.
// Retain while hidden, Close on disposal, and create a new state for a new version.
type ElicitationState struct {
	request              ElicitationRequest
	result               ElicitationResult
	sent                 ElicitationSnapshot
	serial               uint64
	closed               bool
	Draft                map[string]FormValue
	Errors               map[string]string
	DetailsOpen, RawOpen bool
	rawScroll            ui.ScrollState
}
