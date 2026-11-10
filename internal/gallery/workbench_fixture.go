package gallery

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type workbenchSession struct {
	ID, Title           string
	FormDraft, FormSent string
	InputEpoch          uint64
	FocusInput          bool
	Tool                string
	ToolClosed          bool
	History             *messageHistoryDemo
	Pending             pendingQueueDemo
	Native              nativeQueueDemo
	Request             requestReaderDemo
	Goals               goalsDemo
	Recap               recapsDemo
	Side                sidechatDemo
	Context             contextReaderDemo
	Proposal            *proposalDemo
	Files               *filesDemo
	Git                 *gitPanelDemo
	Diff                *gitDiffDemo
	Commits             *gitHistoryDemo
	Tasks               taskPanelDemo
	Command             *CommandOutputDemo
	Preferences         statisticsPreferencesDemo
	Export              exportDemo
	Core                *terminalDemoPane
	Scroll              map[string]*ui.ScrollState
	StatsOpen           [3]bool
	TreeOpen            bool
	CLI                 bool
	Chapters            *chaptersDemo
	Requests            *workbenchRequests
	Names               nameDemo
}

func newWorkbenchSession(i int, terminal *TerminalSessionDemo, update func(func())) *workbenchSession {
	id := fmt.Sprintf("workbench-session-%d", i)
	s := &workbenchSession{ID: id, Title: []string{"👩🏽‍💻 松 · 阅读与界面", "🌊 竹 · 原请求核对"}[i], History: newMessageHistory(), Pending: newPendingQueueDemo(), Native: newNativeQueueDemo(), Request: newRequestReaderDemo(), Goals: newGoalsDemo(), Recap: newRecapsDemo(), Side: newSidechatDemo(), Context: newContextReaderDemo(), Proposal: newProposalDemo(), Files: newFilesDemo(), Git: newGitPanelDemo(), Diff: newGitDiffDemo(), Commits: newGitHistoryDemo(), Tasks: newTaskPanelDemo(), Command: NewCommandOutputDemo(update), Preferences: newStatisticsPreferences(), Export: newExport(), Scroll: map[string]*ui.ScrollState{}}
	// Fixtures remain original objects, but each host incarnation is distinct.
	s.Pending.Options.Ref.Session = id
	s.Native.Options.Ref.Session = id
	s.Command.Output.Ref.Session = id
	for _, tool := range workbenchTools {
		s.Scroll[tool.ID] = &ui.ScrollState{}
	}
	s.Pending.State.Open = false
	s.Tool, s.ToolClosed = "context", true
	s.Names = newNameDemo()
	s.Names.Objects[0].Name.Draft = s.Title
	s.Names.Objects[0].Name.Saved = s.Title
	s.Names.Objects[0].Prefix.Draft = s.Names.Objects[0].Prefix.Saved
	s.Names.Objects[0].Emoji.Draft = s.Names.Objects[0].Emoji.Saved
	s.Chapters = newChapters()
	s.bindOriginals()
	s.Core = terminal.newPaneRef(mila.TerminalRef{Server: "synthetic-node", Session: id, Window: "workbench-window", CoreOrShell: "session-core", Source: id + "-stream", Version: "1"})
	return s
}

// WorkbenchScenesDemo is a single retained synthetic ABC consumer. Construct
// once with the original window's Update and explicit TerminalFactory.
// No API, process, model or real file operation is performed by this host.
type WorkbenchScenesDemo struct {
	HistoryLoad   func(mila.HistoryRequest)
	Width, Height float32
	// Visible is supplied by a retaining full-page host on ordinary page changes.
	Visible                                                bool
	ToolContainer                                          ui.Handle
	Reading                                                mila.MessageFlowOptions
	Appearance                                             *mila.Appearance
	Sessions                                               [2]*workbenchSession
	Current                                                int
	Navigation                                             mila.ProjectNavigationState
	Search                                                 mila.NavigationSearchState
	Menus                                                  [2]mila.ObjectMenuState
	NavigationWidth, ToolWidth                             float32
	Pane                                                   mila.WorkbenchPane
	NavigationClosed, ToolClosed, Expanded, Home, TestOpen bool
	Tool, Scenario, Last                                   string
	ToolsQuery                                             string
	ToolScroll                                             ui.ScrollState
	NavigationScroll                                       ui.ScrollState
	Terminal                                               *TerminalSessionDemo
	Shell                                                  *terminalDemoPane
	Runtime                                                runtimeDemo
	Inbox                                                  notificationInboxDemo
	Feedback                                               operationFeedbackDemo
	Usage                                                  *UsageReportDemo
	Preparation                                            preparationDemo
	Archive                                                archiveDemo
	Update                                                 func(func())
	Directory                                              directoryDemo
	TestControls                                           bool
	closed                                                 bool
	once                                                   sync.Once
}

func NewWorkbenchScenesDemo(factory TerminalFactory, update func(func())) *WorkbenchScenesDemo {
	d := &WorkbenchScenesDemo{Visible: true, NavigationWidth: 250, ToolWidth: 400, Home: true, ToolClosed: true, Tool: "context", Scenario: "W1", Preparation: newPreparation(), Archive: newArchive(), Runtime: newRuntimeDemo(), Inbox: newNotificationInboxDemo(), Feedback: newOperationFeedbackDemo(), Usage: NewUsageReportDemo(), Update: update}
	d.Usage.Composed = true
	d.Usage.Publish = d.publish
	d.Directory = newDirectoryDemo()
	d.Terminal = &TerminalSessionDemo{factory: factory, update: d.publish, version: 1}
	for i := range d.Sessions {
		d.Sessions[i] = newWorkbenchSession(i, d.Terminal, d.publish)
	}
	d.Shell = d.Terminal.newPaneRef(mila.TerminalRef{Server: "synthetic-node", Window: "workbench-window", CoreOrShell: "unique-shell", Source: "environment-shell-stream", Version: "1"})
	return d
}

func (d *WorkbenchScenesDemo) publish(fn func()) {
	if d.Update != nil {
		d.Update(func() {
			if !d.closed {
				fn()
			}
		})
	}
}

// SetAppearance is an explicit host appearance event, never a render job.
func (d *WorkbenchScenesDemo) SetAppearance(a *mila.Appearance) {
	if a == nil {
		return
	}
	d.Appearance = a
	d.Usage.Appearance = a
	for _, s := range d.Sessions {
		s.Core.surface.SetTheme(a.Theme)
		s.Diff.Appearance = a
		s.Commits.Appearance = a
	}
	theme := a.Theme
	if !theme.Dark {
		theme = mila.Theme(true)
	}
	d.Shell.surface.SetTheme(theme)
}

// Close invalidates original requests and releases only this host's engines.
// Hiding or selecting tools must never call Close. May wait for VT jobs.
func (d *WorkbenchScenesDemo) Close() {
	d.once.Do(func() {
		d.closed = true
		for _, s := range d.Sessions {
			s.Goals.State.Dispose()
			for _, v := range s.Side.States {
				v.Dispose()
			}
			s.Tasks.Panel.Close()
			s.Requests.close()
			s.Command.Close()
			s.History.State.CloseRequests()
			s.History.closeReader()
			for _, f := range s.History.Flow.Flows {
				f.Close()
			}
			s.Request.Reader.Close()
			for _, r := range s.Context.Objects {
				r.Close()
			}
			for _, p := range s.Proposal.Objects {
				p.Dispose()
			}
			for _, g := range s.Git.States {
				g.Close()
			}
			s.Diff.State.Close()
			s.Commits.State.Close()
			for _, w := range s.Files.Workspaces {
				w.SuspendReads()
				for _, doc := range w.Items {
					doc.Close()
				}
			}
			s.Files.Tree.CancelReads()
			d.Terminal.closePane(s.Core)
		}
		d.Usage.Close()
		d.Runtime.State.Close()
		d.Inbox.State.Close()
		d.Feedback.State.Close()
		d.Terminal.closePane(d.Shell)
		d.Update = nil
		d.HistoryLoad = nil
		d.Reading = mila.MessageFlowOptions{}
		d.Sessions = [2]*workbenchSession{}
		d.Shell = nil
		d.Terminal = nil
	})
}

// bindOriginals runs only at host construction, before any request or edit.
func (s *workbenchSession) bindOriginals() {
	id := s.ID
	s.Requests = newWorkbenchRequests(id)
	old := s.History.Flow.Flows[0]
	ref := old.Ref
	ref.Session = id
	rounds := old.Rounds
	for i := range rounds {
		r := &rounds[i]
		for j := range r.Records {
			v := &r.Records[j]
			if v.Key == "question" {
				v.Slot = s.Requests.cards
			}
			if v.Activity != nil {
				v.Activity.Ref.Session = id
				v.ActivityOptions.Ref = v.Activity.Ref
			}
		}
		if r.Error != nil {
			r.Error.Ref.Session = id
			r.ErrorOptions.Ref = r.Error.Ref
			r.ErrorOptions.Slot = r.Error.Ref
		}
		if r.Metrics != nil {
			r.Metrics.Slot.Session = id
			r.Metrics.Snapshot.Ref = r.Metrics.Slot
		}
	}
	flow := mila.NewMessageFlow(ref)
	flow.Sync(ref, rounds)
	s.History.Flow.Flows[0] = flow
	s.History.State = mila.NewMessageHistory(ref, false)
	s.History.State.Window = mila.HistoryWindow{Before: "before", After: "after", StartLoaded: true, EndLoaded: true}
	s.Request.Reader.Ref.Session = id
	s.Request.Question.Ref.Session = id
	s.Request.Draft = mila.NewQuestionDraft(s.Request.Question.Ref, s.Request.Questions)
	for i, r := range s.Context.Objects {
		doc := r.Document()
		doc.Snapshot.Ref.Session = id
		s.Context.Objects[i] = mila.NewContextReaderState(doc)
	}
	for i, p := range s.Proposal.Objects {
		doc := p.Document()
		doc.Ref.Session = id
		s.Proposal.Objects[i] = mila.NewProposalState(doc, true)
		s.Proposal.Objects[i].Open = true
	}
	s.Goals.Snapshot.Ref.Session = id
	s.Goals.State = mila.NewGoalState(s.Goals.Snapshot.Ref, s.Goals.State.Draft)
	s.Recap.Snapshot.Ref.Session = id
	s.Recap.State = mila.NewRecapState(s.Recap.Snapshot.Ref)
	for i, r := range s.Side.States {
		ref := r.Ref
		ref.Session = id
		s.Side.States[i] = mila.NewSidechatState(ref)
	}
	for i, g := range s.Git.States {
		ref := g.Ref
		ref.Session = id
		s.Git.States[i] = mila.NewGitPanel(ref)
		s.Git.States[i].Apply(s.Git.States[i].BeginRead(), gitDemoSnapshot(), "")
	}
	refRepo := s.Git.States[0].Ref
	s.Diff.State = mila.NewGitDiff(refRepo, mila.GitUncommitted, "")
	s.Diff.State.SetFiles(gitDemoSnapshot().Files)
	for _, f := range s.Diff.State.Files {
		q, _ := s.Diff.State.Begin(f.File.ID, false)
		s.Diff.State.Apply(q, gitDemoBody(f.File.ID), "")
	}
	s.Commits.State = mila.NewGitHistory(refRepo)
	q, _ := s.Commits.State.Begin(false)
	s.Commits.State.Apply(q, gitDemoHistory(0), "")
	oldFiles := append([]*mila.FileDocument(nil), s.Files.Workspace.Items...)
	s.Files.Workspaces = [2]mila.FileWorkspace{}
	s.Files.Workspace = &s.Files.Workspaces[0]
	for _, file := range oldFiles {
		snap := file.Disk
		snap.Ref.Session = id
		doc := s.Files.Workspace.Open(snap.Ref)
		doc.ApplyRead(doc.BeginRead(), snap)
	}
	s.Files.Tree.Ref.Session = id
	s.Preferences.Working.Ref.Session = id
	s.Preferences.Round.Ref.Session = id
	s.Preferences.Session.Ref.Session = id
	s.Preferences.SessionState = mila.NewSessionStatisticsState(s.Preferences.Session.Ref)
	s.bindTasks()
}

func (s *workbenchSession) bindTasks() {
	d := &s.Tasks.Tasks
	details := map[mila.TaskRef]mila.TaskDetailOptions{}
	readers := map[mila.TaskRef]*mila.TaskDetailState{}
	questions := map[mila.TaskRef]*taskQuestion{}
	for group := range d.Rows {
		for i := range d.Rows[group] {
			row := &d.Rows[group][i]
			for j := range row.Inputs {
				in := &row.Inputs[j]
				old := in.Ref
				ref := old
				ref.Window = s.ID + "-window"
				in.Ref = ref
				detail := d.Details[old]
				detail.Ref = ref
				details[ref] = detail
				readers[ref] = &mila.TaskDetailState{Ref: ref}
				if q := d.Questions[old]; q != nil {
					qr := q.Ref
					qr.Session = s.ID
					qr.Window = ref.Window
					questions[ref] = &taskQuestion{Ref: qr, Draft: mila.NewQuestionDraft(qr, taskQuestions()), State: mila.QuestionState{Ref: qr}}
				}
			}
		}
	}
	d.Details = details
	d.Reading = readers
	d.Questions = questions
	s.Tasks.Panel.Ref.Session = s.ID
	s.Tasks.filter()
}

func (s *workbenchSession) pendingIntent(q mila.PendingIntent) {
	if q.Ref != s.Pending.Options.Ref {
		return
	}
	s.Pending.Last = q.Ref.Session + " / " + q.Group.ID
	if q.Action != mila.PendingWithdraw {
		return
	}
	for gi := range s.Pending.Options.Groups {
		g := &s.Pending.Options.Groups[gi]
		if g.ID != q.Group.ID {
			continue
		}
		for ei, e := range g.Entries {
			if e.ID != q.Entry {
				continue
			}
			s.Recap.Input = ""
			s.InputEpoch++
			s.Recap.Attachments = nil
			for _, part := range e.Parts {
				if part.Attachment != "" {
					s.Recap.Attachments = append(s.Recap.Attachments, part.Attachment)
				} else {
					s.Recap.Input += part.Text
				}
			}
			g.Entries = append(g.Entries[:ei], g.Entries[ei+1:]...)
			return
		}
	}
}
