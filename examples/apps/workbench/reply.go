package main

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

var reply = []string{
	"The sample suite passes. ",
	"It only covers a clean input row.\n\n",
	"**Add a regression test** ",
	"for a name made entirely of whitespace. ",
	"Keep the valid case in the same table.\n\n",
	"```go\n",
	"func TestValidName(t *testing.T) {\n",
	"    cases := []struct {\n",
	"        name string\n",
	"        want bool\n",
	"    }{\n",
	"        {\"\", false},\n",
	"        {\" \\t\", false},\n",
	"        {\"  maple  \", true},\n",
	"    }\n",
	"    for _, tc := range cases {\n",
	"        if validName(tc.name) != tc.want {\n",
	"            t.Errorf(\"unexpected result for %q\", tc.name)\n",
	"        }\n",
	"    }\n",
	"}\n```\n\n",
	"Run the test against the original parser first. ",
	"The whitespace row should fail. ",
	"After trimming the field, all three rows should pass.",
}

func (s *session) send(event composer.SubmitEvent) {
	s.stop()
	s.draft.ClearDraft()
	t := s.addTurn(event.Text, "", "go test ./importer")
	s.active.Set(t)
	s.canvas.FollowLatest()

	// A window timer keeps updates on the UI thread even across session switches.
	clock := ui.Current()
	i := 0
	var next func()
	next = func() {
		t.answer.Set(t.answer.Peek() + reply[i])
		i++
		if i == len(reply) {
			s.cancel = nil
			s.active.Set(nil)
			return
		}
		s.cancel = clock.After(180*time.Millisecond, next)
	}
	s.cancel = clock.After(time.Second, next)
}

func (s *session) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
		s.active.Peek().stopped.Set(true)
		s.active.Set(nil)
	}
}
