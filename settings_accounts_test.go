package mila

import "testing"

func TestG13AccountViewingAndBusyPreferences(t *testing.T) {
	s := AccountsState{CurrentIdentity: "A", Selected: "B"}
	if s.CurrentIdentity != "A" {
		t.Fatal("view changed execution")
	}

	f := PreferenceField[string]{Ref: PreferenceRef{Target: "A", Window: "w", Source: "public"}, ID: "alias", Known: true, Value: "old"}
	f.Begin("save")
	f.Edit("newer")
	o := programPreferenceOptions(PreferencePageOptions{Change: func(PreferenceChange) { t.Fatal("resent") }}, &f)
	if o.Change != nil {
		t.Fatal("newer draft replaced busy original request")
	}
}
