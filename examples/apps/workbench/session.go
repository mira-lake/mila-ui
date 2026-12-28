package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

type workbench struct {
	nextID   int
	sessions *ui.Signal[[]*session]
	current  *ui.Signal[*session]
	dark     *ui.Signal[bool]
}

// The draft and scroll track must survive unmounting the selected conversation.
type session struct {
	id, title     string
	canvas        sessioncanvas.State
	draft         *composer.State
	model, effort *ui.Signal[string]
	turns         *ui.Signal[[]*turn]
	active        *ui.Signal[*turn]
	cancel        func()
}

type turn struct {
	id      int
	prompt  string
	tool    string
	answer  *ui.Signal[string]
	stopped *ui.Signal[bool]
}

func (w *workbench) newSession(title string) *session {
	w.nextID++
	return &session{
		id:     fmt.Sprintf("session-%d", w.nextID),
		title:  title,
		draft:  composer.NewState(),
		model:  ui.NewSignal("lumen"),
		effort: ui.NewSignal("medium"),
		turns:  ui.NewSignalFunc([]*turn{}, nil),
		active: ui.NewSignal[*turn](nil),
	}
}

func newWorkbench() *workbench {
	w := &workbench{dark: ui.NewSignal(false)}
	sessions := []*session{
		w.newSession("Import validation"),
		w.newSession("Test fixtures"),
		w.newSession("Release checklist"),
	}
	sessions[0].addTurn("Why does the CSV importer accept blank names?",
		"The importer checks the raw field. A row containing only spaces passes the length check.\n\n"+
			"**Normalize before validating** so the value you check is the one you store.\n\n"+
			"```go\nname := strings.TrimSpace(row.Name)\nif name == \"\" {\n    return ErrMissingName\n}\n```\n\n"+
			"Try a table test with empty strings, tabs and a name with extra spaces.", "")
	sessions[1].addTurn("Which fixtures should we use for the importer?",
		"Start with one valid row, then change only the name column. Include empty fields, tabs and padded names so each failure points to one rule.", "")
	sessions[2].addTurn("What should we verify before shipping the importer?",
		"1. Run the parser tests.\n2. Import the sample file twice and check for duplicate rows.\n3. Check that rejected rows include line numbers.", "")
	w.sessions = ui.NewSignalFunc(sessions, nil)
	w.current = ui.NewSignal(sessions[0])
	return w
}

func (w *workbench) create() {
	next := w.newSession(fmt.Sprintf("Session %d", w.nextID+1))
	w.sessions.Set(slices.Concat([]*session{next}, w.sessions.Peek()))
	w.current.Set(next)
}

func (s *session) addTurn(prompt, answer, tool string) *turn {
	turns := s.turns.Peek()
	t := &turn{
		id:      len(turns) + 1,
		prompt:  prompt,
		tool:    tool,
		answer:  ui.NewSignal(answer),
		stopped: ui.NewSignal(false),
	}
	s.turns.Set(append(slices.Clone(turns), t))
	return t
}

func (w *workbench) close() {
	for _, s := range w.sessions.Peek() {
		s.stop()
		s.draft.Close()
	}
}
