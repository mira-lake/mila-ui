package workbench

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
	"github.com/mira-lake/mila-ui/ui/working"
)

const (
	sessionReadingMaxWidth float32 = 780
	sessionExpandedHeight  float32 = 360
)

// sessionViewState owns retained per-session scroll, composer, attachment,
// execution selector, context capacity, and voice dictation state for one
// mounted session view. Call close when retiring the owning session tab.
type sessionViewState struct {
	canvas      threadpanel.SessionCanvasState
	msgNav      messagenav.NavigatorState
	msgNavPrefs messagenav.NavigatorPrefs
	activeID    string
	composer    composer.State
	files       *dropzone.State
	context     *meter.ContextCapacityState
	exec        sessionExecutionState

	contextLocale   string
	compaction      meter.ContextCompaction
	compactSeq      int
	compactDue      time.Time
	compactNext     meter.ContextSnapshot
	compactReleased float64

	voicePhase   recorder.Phase
	voiceStarted time.Time
	voiceDoneAt  time.Time
	voiceElapsed time.Duration

	completionLocale string
	completionFiles  []string
	completionItems  []composer.CompletionItem

	b2               b2SessionState
	fallbackB2Prefs  threadpanel.CompanionPrefs
	cachePolicyState threadpanel.CachePolicyState
	cachePolicyMode  threadpanel.CachePolicyMode
	working          sessionWorkingState
	transcript       sessionTranscriptState
}

func (s *sessionViewState) ensureReady(locale string) {
	s.exec.ensureSeeded()
	s.b2.ensureInitialized()
	s.working.ensureSeeded(locale)
	s.transcript.ensureInitialized()
	if s.files == nil {
		s.files = dropzone.NewState()
	}
	if s.context == nil {
		s.context = newSessionContextState(locale)
		s.contextLocale = locale
		return
	}
	if s.contextLocale != locale {
		s.contextLocale = locale
		snap := s.context.Snapshot()
		for i := range snap.Categories {
			snap.Categories[i].Name = sessionContextCategoryName(locale, snap.Categories[i].ID)
		}
		s.context.Update(snap.Ref, snap)
		for i := range s.compactNext.Categories {
			s.compactNext.Categories[i].Name = sessionContextCategoryName(locale, s.compactNext.Categories[i].ID)
		}
	}
}

func (s *sessionViewState) startCompaction(c *ui.Context, locale string) {
	if s.context == nil || s.compaction.Phase == meter.ContextCompactionRunning {
		return
	}
	next, released := compactSessionContext(s.context, locale)
	if released <= 0 {
		return
	}
	s.compactSeq++
	s.compaction = meter.ContextCompaction{
		ID:                fmt.Sprintf("session-compact-%d", s.compactSeq),
		Phase:             meter.ContextCompactionRunning,
		Targets:           []meter.ContextCompactionTarget{{CategoryID: "history", Amount: released}},
		SummaryCategoryID: "summary",
	}
	s.compactNext = next
	s.compactReleased = released
	delay := 3 * theme.DurationSlow
	s.compactDue = c.Now().Add(delay)
	if !c.WindowHidden() {
		c.After(delay)
	}
}

func (s *sessionViewState) advance(c *ui.Context, locale string) {
	s.working.advance(c)
	now := c.Now()
	if s.compaction.Phase == meter.ContextCompactionRunning {
		if !s.compactDue.IsZero() && now.Before(s.compactDue) {
			if !c.WindowHidden() {
				c.After(s.compactDue.Sub(now))
			}
		} else {
			s.compactDue = time.Time{}
			if s.context != nil {
				snap := s.context.Snapshot()
				s.context.Update(snap.Ref, s.compactNext)
			}
			s.compaction.Phase = meter.ContextCompactionDone
			s.compaction.Released = meter.ContextAmount{
				Known:  true,
				Amount: s.compactReleased,
				Text:   formatSessionTokens(s.compactReleased),
			}
			s.compaction.Detail = wbText(locale, "已保留近期关键上下文", "Recent context preserved")
		}
	}

	if s.voicePhase == recorder.Recording {
		if s.voiceStarted.IsZero() {
			s.voiceStarted = now
		}
		s.voiceElapsed = max(0, now.Sub(s.voiceStarted))
		if !c.WindowHidden() {
			c.After(time.Second - s.voiceElapsed%time.Second)
		}
	} else if s.voicePhase == recorder.Processing {
		if !now.Before(s.voiceDoneAt) {
			s.voicePhase = recorder.Idle
			s.voiceElapsed = 0
			transcript := wbText(locale, "请检查侧边栏和右侧面板的对齐细节。", "Check alignment across the sidebar and inspector panels.")
			if strings.TrimSpace(s.composer.Text) == "" {
				s.composer.ReplaceDraft(transcript)
			} else {
				s.composer.ReplaceDraftWithReferences(s.composer.Text+" "+transcript, s.composer.References())
			}
		} else if !c.WindowHidden() {
			c.After(max(time.Millisecond, s.voiceDoneAt.Sub(now)))
		}
	}
}

func (s *sessionViewState) cachedCompletionItems(locale string, filePaths []string) []composer.CompletionItem {
	if s.completionLocale == locale && slices.Equal(s.completionFiles, filePaths) && s.completionItems != nil {
		return s.completionItems
	}
	s.completionLocale = locale
	s.completionFiles = slices.Clone(filePaths)
	s.completionItems = sessionCompletionItems(locale, filePaths)
	return s.completionItems
}

func (s *sessionViewState) dismissTransient() {
	if s == nil {
		return
	}
	s.canvas.DismissTransient()
	s.cachePolicyState.DismissTransient()
	s.msgNav.Open = false
	s.working.dismissTransient()
	s.transcript.t1Group.Close()
}

func (s *sessionViewState) close() {
	if s == nil {
		return
	}
	s.canvas.DismissTransient()
	s.cachePolicyState.DismissTransient()
	s.msgNav.Open = false
	s.working.close()
	s.transcript.close()
	s.composer.Close()
	if s.files != nil {
		s.files.Close()
		s.files = nil
	}
	if s.context != nil {
		s.context.Close()
		s.context = nil
	}
}

// sessionEnvFooterData supplies the host-resolved context rendered in the
// subtle single-line footer strip beneath the session composer.
type sessionEnvFooterData struct {
	Visible           bool
	Node              string
	ProjectLabel      string
	Branch            string
	IsPrimaryWorktree bool
	HasWorktree       bool
	OnHide            func()
}

// sessionViewOptions configures the reusable two-zone session layout built on
// threadpanel.SessionCanvas: a full-width scrollable transcript column with a
// far-right scrollbar, synchronized bottom-docked composer, top-left
// MessageNavigation-02 turn rail, and true-floating dual-mode companion pane.
type sessionViewOptions struct {
	Locale            string
	Placeholder       string
	ReduceMotion      bool
	WorkspaceFiles    []string
	ProviderRemaining func(providerID string) (float64, bool)
	B2Prefs           *threadpanel.CompanionPrefs
	B2Data            b2Data
	EnvFooter         *sessionEnvFooterData
	WorkingMinimal    bool
	WorkingHideAct    bool
	PlanTint          bool
	HideUsageBorder   bool
	OnOpenChanges     func(path string)
	OnOpenFile        func(path string)
}

func renderSessionView(c *ui.Context, state *sessionViewState, o sessionViewOptions) ui.Element {
	if state == nil {
		return ui.Box(c).Fill()
	}
	locale := o.Locale
	if locale == "" {
		locale = c.Locale()
	}
	state.ensureReady(locale)
	state.advance(c, locale)

	prefs := o.B2Prefs
	if prefs == nil {
		prefs = &state.fallbackB2Prefs
	}
	cards := sessionB2CompanionCards(c, state, o.B2Data, locale, o.ReduceMotion)

	entries := state.transcript.navEntries(locale)
	if state.activeID == "" && len(entries) > 0 {
		state.activeID = entries[len(entries)-1].ID
	}
	turnCount := 2 + len(state.transcript.extraMsgs)

	c.Key("session-view")
	return threadpanel.SessionCanvas(c, &state.canvas, threadpanel.SessionCanvasOptions{
		Label:        wbText(locale, "会话画布", "Session canvas"),
		MaxWidth:     sessionReadingMaxWidth,
		ReduceMotion: o.ReduceMotion,
		Body: func() {
			renderSessionTranscript(c, &state.transcript, locale, o.ReduceMotion, sessionTranscriptActions{
				OnOpenChanges: o.OnOpenChanges,
				OnOpenFile:    o.OnOpenFile,
				OnApplyB2Mode: func(showPlan bool) {
					prefs.SetVisible(b2CardPlanID, showPlan)
				},
			})
		},
		BottomDock: func() {
			renderSessionComposer(c, state, o, locale)
			renderSessionEnvFooter(c, o.EnvFooter, locale, o.ReduceMotion)
		},
		LeftRail: func() {
			c.Key("session-msg-nav")
			messagenav.Navigator(c, &state.msgNav, entries, messagenav.NavigatorOptions{
				Options: messagenav.Options{
					Label:        wbText(locale, "对话目录", "Conversation outline"),
					ActiveID:     state.activeID,
					Height:       260,
					ReduceMotion: o.ReduceMotion,
					OnNavigate: func(id string) {
						state.activeID = id
						state.transcript.scrollToAnchor(c, id)
					},
				},
				Prefs: &state.msgNavPrefs,
				OnPrefsChange: func(p messagenav.NavigatorPrefs) {
					state.msgNavPrefs = p
				},
				TotalTurns: turnCount,
				SavedTurns: turnCount,
				OnLatest: func() {
					if len(entries) > 0 {
						lastID := entries[len(entries)-1].ID
						state.activeID = lastID
						state.transcript.scrollToAnchor(c, lastID)
					}
				},
			})
		},
		Companion: threadpanel.CompanionOptions{
			Prefs: prefs,
			Cards: cards,
			LeadingActions: func() {
				c.Key("session-cache-policy")
				threadpanel.CachePolicyControl(c, &state.cachePolicyState, threadpanel.CachePolicyOptions{
					Mode:         state.cachePolicyMode,
					Labels:       sessionCachePolicyLabels(locale),
					ReduceMotion: o.ReduceMotion,
					OnChange: func(next threadpanel.CachePolicyMode) {
						state.cachePolicyMode = next
					},
				})
			},
			Labels:       sessionB2CompanionLabels(locale),
			ReduceMotion: o.ReduceMotion,
		},
	})
}

func renderSessionComposer(c *ui.Context, state *sessionViewState, o sessionViewOptions, locale string) {
	execOpts := state.exec.options(c, locale)
	// Quota border always follows the currently selected model's provider rather than
	// whichever provider tab or Favorites view the user is browsing inside the picker.
	quotaProvider := state.exec.activeModel().ProviderID
	if quotaProvider == "" {
		quotaProvider = state.exec.provider
	}
	usageRem, usageKnown := float64(0), false
	if o.ProviderRemaining != nil && quotaProvider != "" {
		usageRem, usageKnown = o.ProviderRemaining(quotaProvider)
	}

	status := composer.StatusIdle
	if state.compaction.Phase == meter.ContextCompactionRunning {
		status = composer.StatusSubmitting
	} else if state.working.execution == working.ExecutionWorking || state.working.execution == working.ExecutionThinking {
		status = composer.StatusStreaming
	}

	c.Key("session-composer")
	composer.Composer(c, &state.composer, composer.Options{
		Placeholder:        o.Placeholder,
		Status:             status,
		SubmitShortcut:     composer.SubmitEnter,
		SendModeVisibility: composer.SendModeHidden,
		MinLines:           2,
		MaxLines:           6,
		ExpandedHeight:     sessionExpandedHeight,
		CollapseOnSubmit:   true,
		EscapeStop:         composer.EscapeStopDouble,
		ReduceMotion:       o.ReduceMotion,
		TopTray: func() {
			renderSessionWorkingTray(c, state, o.B2Data.PlanItems, locale, o.ReduceMotion, o.WorkingMinimal, o.WorkingHideAct)
		},
		OnStop: func() {
			state.working.stopTurn(c.Now())
		},
		DraftBox: composer.DraftBoxOptions{
			Slots: 2,
		},
		Dock: composer.DockOptions{
			ShowReferences: true,
		},
		Attachments: composer.AttachmentOptions{
			Enabled:       true,
			Files:         state.files,
			InlineAnchors: true,
		},
		Completion: composer.CompletionOptions{
			Items:      state.cachedCompletionItems(locale, o.WorkspaceFiles),
			Categories: sessionCompletionCategories(locale),
			OnCommand: func(item composer.CompletionItem, _ string) {
				switch item.ID {
				case "cmd-plan":
					state.composer.PlanMode = !state.composer.PlanMode
				case "cmd-compact":
					state.startCompaction(c, locale)
				}
			},
		},
		Voice: composer.VoiceOptions{
			Enabled: true,
			Phase:   state.voicePhase,
			Elapsed: state.voiceElapsed,
			OnStart: func() {
				state.voicePhase = recorder.Recording
				state.voiceStarted = c.Now()
				state.voiceElapsed = 0
			},
			OnConfirm: func() {
				state.voiceElapsed = max(0, c.Now().Sub(state.voiceStarted))
				state.voicePhase = recorder.Processing
				state.voiceDoneAt = c.Now().Add(2 * theme.DurationSlow)
			},
			OnCancel: func() {
				state.voicePhase = recorder.Idle
				state.voiceElapsed = 0
			},
		},
		Toolbar: composer.ToolbarOptions{
			Actions:   sessionToolbarActions(locale),
			Execution: execOpts,
			Context: composer.ContextOptions{
				State:        state.context,
				Compaction:   state.compaction,
				Buffer:       &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
				ReserveLabel: wbText(locale, "预留输出", "Reserve"),
				ReduceMotion: o.ReduceMotion,
				OnCompact: func() {
					state.startCompaction(c, locale)
				},
			},
		},
		Orchestration: composer.OrchestrationOptions{
			Enabled:   true,
			Placement: composer.OrchestrationAboveTopTray,
		},
		PlanTint: func() theme.Tint {
			if o.PlanTint {
				return theme.TintPercent(60)
			}
			return theme.Tint{}
		}(),
		UsageBorder: composer.UsageBorderOptions{
			Enabled:   usageKnown && !o.HideUsageBorder,
			Remaining: usageRem,
			Unknown:   !usageKnown,
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			handleSessionSubmit(c, state, locale, ev)
		},
	})
}

func handleSessionSubmit(c *ui.Context, state *sessionViewState, locale string, ev composer.SubmitEvent) {
	hasAttachments := len(ev.Attachments) > 0 || len(ev.DraftAttachments) > 0 || len(ev.PastedSnippets) > 0
	if !hasAttachments {
		if cmd, args := splitSessionCommand(ev.Text); cmd == "/compact" && args == "" {
			state.composer.ClearDraft()
			state.startCompaction(c, locale)
			return
		} else if cmd == "/plan" && args == "" {
			state.composer.ClearDraft()
			state.composer.PlanMode = !state.composer.PlanMode
			return
		}
	}
	if !state.transcript.appendSubmitEvent(ev) {
		return
	}
	state.working.startTurn(c)
	state.composer.ClearDraft()
	if state.files != nil {
		state.files.Clear()
	}
}

func renderSessionEnvFooter(c *ui.Context, data *sessionEnvFooterData, locale string, reduced bool) {
	if data == nil || !data.Visible {
		return
	}
	projIcon := icons.Folder()
	projText := data.ProjectLabel
	branch := ""
	if data.HasWorktree {
		projIcon = icons.FolderGit2()
		if data.IsPrimaryWorktree && projText != "" {
			projText = projText + " · " + wbText(locale, "主 Worktree", "main Worktree")
		}
		branch = data.Branch
	}
	c.Key("session-env-footer")
	threadpanel.SessionEnvFooter(c, threadpanel.SessionEnvFooterOptions{
		Label:        wbText(locale, "底部环境条", "Bottom environment bar"),
		Node:         data.Node,
		NodeIcon:     nodeHostIcon(data.Node),
		Project:      projText,
		ProjectIcon:  projIcon,
		Branch:       branch,
		HideLabel:    wbText(locale, "隐藏底部环境条", "Hide environment bar"),
		ReduceMotion: reduced,
		OnHide:       data.OnHide,
	})
}
