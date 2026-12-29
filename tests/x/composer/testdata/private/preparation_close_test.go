package composer

import "testing"

func TestClosedDraftPreparation(t *testing.T) {
	st := NewState()
	done := make(chan struct{})
	st.att.draftDone = done
	st.Close()
	select {
	case <-done:
	default:
		t.Fatal("draft not canceled")
	}
	if st.att.draftDone != nil {
		t.Fatal("closed state created another draft")
	}
}
