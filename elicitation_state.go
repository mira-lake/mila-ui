package mila

import (
	"reflect"
)

// NewElicitationState detaches caller definitions without selecting defaults.
func NewElicitationState(r ElicitationRequest) *ElicitationState {
	return &ElicitationState{request: cloneElicitation(r), Draft: map[string]FormValue{}, Errors: map[string]string{}}
}

// Request returns a detached definition.
func (s *ElicitationState) Request() ElicitationRequest { return cloneElicitation(s.request) }

// Result returns detached evidence, including actual historical values.
func (s *ElicitationState) Result() ElicitationResult {
	r := s.result
	r.Values = cloneFormValues(r.Values)
	return r
}

// Pending returns the original immutable-intent snapshot for reconciliation.
func (s *ElicitationState) Pending() ElicitationSnapshot { return cloneElicitationSnapshot(s.sent) }

// Begin validates and captures an explicit native response. Editing never calls it.
func (s *ElicitationState) Begin(ref ElicitationRef, id string) (ElicitationSnapshot, bool) {
	if s.closed || ref != s.request.Ref || !s.definitionValid() || s.request.Kind == ElicitationUnsupported || s.result.Status != ElicitationWaiting {
		return ElicitationSnapshot{}, false
	}
	for _, a := range s.request.Actions {
		if a.ID != id {
			continue
		}
		values := map[string]FormValue{}
		if a.Answer && s.request.Kind == ElicitationForm {
			if len(s.request.Fields) == 0 || s.request.Limitation != "" {
				return ElicitationSnapshot{}, false
			}
			s.Errors = map[string]string{}
			for _, f := range s.request.Fields {
				v := s.Draft[f.ID]
				if e := validateFormValue(f, v); e != "" {
					s.Errors[f.ID] = e
				}
				if v.Present {
					values[f.ID] = v
				}
			}
			if len(s.Errors) > 0 {
				return ElicitationSnapshot{}, false
			}
		}
		s.serial++
		s.sent = cloneElicitationSnapshot(ElicitationSnapshot{s.request, s.serial, a.ID, a.Decision, values})
		s.result = ElicitationResult{Status: ElicitationSending}
		return s.Pending(), true
	}
	return ElicitationSnapshot{}, false
}

// Retry keeps the original intent/values, only after confirmed non-submission.
func (s *ElicitationState) Retry() (ElicitationSnapshot, bool) {
	if s.closed || s.result.Status != ElicitationNotSent || !s.result.Retryable || s.sent.Intent == 0 {
		return ElicitationSnapshot{}, false
	}
	s.result = ElicitationResult{Status: ElicitationSending}
	return s.Pending(), true
}

// Observe applies original-request lifecycle evidence, including another endpoint.
func (s *ElicitationState) Observe(ref ElicitationRef, r ElicitationResult) bool {
	if s.closed || ref != s.request.Ref || r.Status > ElicitationNotSent || s.result.Status == ElicitationDone || s.result.Status == ElicitationExpired {
		return false
	}
	if r.Status == ElicitationWaiting && s.sent.Intent != 0 || r.Status == ElicitationNotSent && s.sent.Intent == 0 {
		return false
	}
	r.Values = cloneFormValues(r.Values)
	s.result = r
	return true
}

// Accept rejects stale, altered, duplicate and wrong-window receipts.
func (s *ElicitationState) Accept(sent ElicitationSnapshot, r ElicitationResult) bool {
	if sent.Intent == 0 || !reflect.DeepEqual(sent, s.sent) || s.result.Status != ElicitationSending && s.result.Status != ElicitationUnknown {
		return false
	}
	return s.Observe(sent.Request.Ref, r)
}

// Close disposes local acceptance only; it never cancels the native request.
func (s *ElicitationState) Close() { s.closed = true }
