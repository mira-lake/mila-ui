package visual_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/modelpicker"
	"github.com/mira-lake/mila-ui/x/quotapool"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func domainScenes() []visualScene {
	return []visualScene{
		meterQuotaPoolScene(),
		composerShellScene(),
		sidebarConnectedScene(),
	}
}

func meterQuotaPoolScene() visualScene {
	return visualScene{
		name:   "meter-quotapool",
		width:  620,
		height: 240,
		build: func(t *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			reserve := contextmeter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
			ctxSnap := contextmeter.ContextSnapshot{
				Readable:  true,
				Used:      contextmeter.ContextAmount{Known: true, Amount: 134000, Text: "134k"},
				Window:    contextmeter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
				Remaining: contextmeter.ContextAmount{Known: true, Amount: 50000, Text: "50k"},
				Buffer:    &reserve,
				Threshold: 0.8,
			}
			capState := contextmeter.NewContextCapacityState(ctxSnap)
			t.Cleanup(capState.Dismiss)

			elapsed5h := 42.0
			elapsedWeek := 65.0
			pool := quotapool.Pool{
				ID:           "primary-pool",
				Label:        "Workspace pool",
				Icon:         brands.OpenAI(),
				Primary:      72,
				HasSecondary: true,
				Secondary:    46,
				Groups: []quotapool.Group{{
					ID:    "windows",
					Title: "Usage windows",
					Windows: []quotapool.Window{
						{ID: "5h", Label: "5h window", Remaining: 72, Elapsed: &elapsed5h, Meta: "2h 14m"},
						{ID: "week", Label: "Weekly", Remaining: 46, Elapsed: &elapsedWeek, Meta: "2.4d"},
					},
				}},
			}
			displayMode := ui.NewSignal(quotapool.DisplayUsed)
			refMark := 50.0

			return func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup), s.Align(s.Start)).Children(func() {
					// Left column: ui/meter capacity bars, reading, and context ring.
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
						meter.CapacityBar(62, 100, meter.CapacityBarOptions{
							Label:     prop.Str("Storage usage"),
							Text:      prop.Str("62 / 100 GB"),
							Reference: func() *float64 { return &refMark },
						})
						meter.CapacityReading(84, 100, meter.CapacityReadingOptions{
							Label:      prop.Str("Weekly quota"),
							ValueText:  prop.Str("16%"),
							ValueLabel: prop.Str("Left"),
							Detail:     prop.Str("58% of cycle elapsed"),
							Meta:       prop.Str("2.9d"),
							Bar:        meter.CapacityBarOptions{Size: meter.CapacityBarCompact, Reference: func() *float64 { return &refMark }},
						})
						ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
							contextmeter.ContextRing(capState.Snapshot)
							contextmeter.ContextPercent(capState.Snapshot)
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								contextmeter.ContextCapacityTrack(capState.Snapshot)
							})
						})
						ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
							quotapool.Indicator(func() quotapool.Pool { return pool }, quotapool.IndicatorOptions{
								Variant: quotapool.VariantCornerBadge,
								Size:    44,
							})
							quotapool.Indicator(func() quotapool.Pool {
								alt := pool
								alt.ID = "alt-pool"
								alt.Icon = brands.Gemini()
								alt.Primary = 64
								return alt
							}, quotapool.IndicatorOptions{
								Variant: quotapool.VariantSubmergedLogo,
								Size:    44,
							})
						})
					})

					// Right column: x/quotapool DetailCard.
					quotapool.DetailCard(func() quotapool.Pool { return pool }, quotapool.DetailCardOptions{
						Width:               276,
						DisplayMode:         displayMode.Get,
						OnDisplayModeChange: displayMode.Set,
					})
				})
			}, nil
		},
	}
}

func tinyDeterministicPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for y := range 24 {
		for x := range 24 {
			c := color.RGBA{R: 37, G: 99, B: 235, A: 255}
			if (x/6+y/6)%2 == 0 {
				c = color.RGBA{R: 147, G: 197, B: 253, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode synthetic attachment png: %v", err)
	}
	return buf.Bytes()
}

func composerShellScene() visualScene {
	return visualScene{
		name:   "composer-shell",
		width:  640,
		height: 196,
		build: func(t *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			state := composer.NewState()
			t.Cleanup(state.Close)

			files := dropzone.NewStateWithItems([]dropzone.Item{
				{
					ID:       "att-spec",
					Name:     "tokens.go",
					Size:     4280,
					MIMEType: "text/plain",
					Source:   dropzone.SourceInitial,
				},
			})
			if _, ok := files.AddPNGBytes("preview.png", tinyDeterministicPNGBytes(t)); !ok {
				t.Fatal("dropzone files.AddPNGBytes returned false")
			}
			t.Cleanup(files.Close)

			ctxState := contextmeter.NewContextCapacityState(contextmeter.ContextSnapshot{
				Readable: true,
				Used:     contextmeter.ContextAmount{Known: true, Amount: 68000, Text: "68k"},
				Window:   contextmeter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
			})
			t.Cleanup(ctxState.Dismiss)

			// Seed two draft slots so the draft box selector is visible and populated.
			if !state.SelectDraftSlot(1) {
				t.Fatal("composer SelectDraftSlot(1) returned false")
			}
			state.ReplaceDraft("Follow up on dark surface contrast tokens")
			if !state.SelectDraftSlot(0) {
				t.Fatal("composer SelectDraftSlot(0) returned false")
			}
			state.ReplaceDraft("Verify three-theme visual baselines and attach preview artifacts.")
			if !state.PinAction("plan") {
				t.Fatal("composer PinAction(\"plan\") returned false")
			}

			modelID := ui.NewSignal("balanced")
			effortID := ui.NewSignal("high")
			permID := ui.NewSignal("auto")
			providers := []modelpicker.Provider{{ID: "local", Label: "Local", Icon: icons.Cpu()}}
			models := []modelpicker.Model{{
				ID:         "balanced",
				Label:      "Balanced",
				ProviderID: "local",
				SupportedEfforts: []modelpicker.Level{
					{ID: "low", Label: "Low", ShortLabel: "Low"},
					{ID: "high", Label: "High", ShortLabel: "High"},
				},
			}}
			perms := []modelpicker.Permission{{ID: "auto", Label: "Auto"}}

			return func() {
				composer.Composer(state, composer.Options{
					Status:         func() composer.Status { return composer.StatusIdle },
					SubmitShortcut: composer.SubmitModEnter,
					UsageBorder: composer.UsageBorderOptions{
						Enabled:   true,
						Remaining: func() float64 { return 72 },
						Style:     composer.UsageBorderMonochrome,
					},
					DraftBox: composer.DraftBoxOptions{
						Slots:       2,
						HidePreview: false,
					},
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Files:   files,
					},
					Toolbar: composer.ToolbarOptions{
						Actions: func() []composer.ToolbarAction {
							return []composer.ToolbarAction{
								{ID: "add-files", Label: "Add files", Icon: icons.Paperclip()},
								{ID: "mentions", Label: "References", Shortcut: "@", Completion: composer.TriggerMention},
								{ID: "commands", Label: "Commands", Shortcut: "/", Completion: composer.TriggerCommand},
								{ID: "plan", Label: "Plan mode", ShortLabel: "Plan", Toggle: true, Pinnable: true, IsPlanMode: true},
							}
						},
						Execution: modelpicker.Options{
							Providers:          func() []modelpicker.Provider { return providers },
							Models:             func() []modelpicker.Model { return models },
							ModelID:            modelID.Get,
							OnModelChange:      modelID.Set,
							Effort:             effortID.Get,
							OnEffortChange:     effortID.Set,
							Permissions:        func() []modelpicker.Permission { return perms },
							PermissionID:       permID.Get,
							OnPermissionChange: permID.Set,
						},
						Context: composer.ContextOptions{
							State:        ctxState,
							ReserveLabel: prop.Str("Reserve"),
						},
					},
					OnSubmit: func(composer.SubmitEvent) {},
				}).Key("visual-composer")
			}, nil
		},
	}
}

func sidebarConnectedScene() visualScene {
	return visualScene{
		name:   "sidebar-connected",
		width:  480,
		height: 360,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			var wsState sidebar.WorkspaceState
			scroll := ui.NewScrollState()
			selectedID := ui.NewSignal("sess-visual")

			projects := []sidebar.WorkspaceProject{
				{
					ID:       "proj-mila",
					Label:    "mila-ui",
					Icon:     icons.Layers(),
					Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID:           "wt-main",
							Branch:       "main",
							Node:         "west1",
							Primary:      true,
							Expanded:     true,
							ActiveShells: 1,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID:            "sess-visual",
									Title:         "Visual baseline suite",
									ProviderIcon:  brands.OpenAI(),
									Runtime:       session.RuntimeAgent,
									Status:        sidebar.SessionStatus{Tone: session.Running, Unread: true},
									ActiveWorkers: 2,
								},
								{
									ID:           "sess-theme",
									Title:        "Contrast token polish",
									ProviderIcon: brands.Gemini(),
									Runtime:      session.RuntimeAgent,
									Status:       sidebar.SessionStatus{Tone: session.Waiting, QueuePaused: true},
								},
							},
						},
						{
							ID:           "wt-search",
							Branch:       "feat/search",
							Node:         "west1",
							Expanded:     true,
							ActiveShells: 0,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID:           "sess-index",
									Title:        "Fuzzy match ranking",
									ProviderIcon: brands.Must("claude"),
									Runtime:      session.RuntimeCLI,
									Status:       sidebar.SessionStatus{Tone: session.Idle, Unread: true},
								},
							},
						},
					},
				},
				{
					ID:       "proj-docs",
					Label:    "docs-site",
					Icon:     icons.Folder(),
					Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{
						{
							ID:       "wt-docs",
							Branch:   "main",
							Primary:  true,
							Expanded: true,
							Sessions: []sidebar.WorkspaceSession{
								{
									ID:           "sess-guide",
									Title:        "API migration notes",
									ProviderIcon: brands.OpenAI(),
									Runtime:      session.RuntimeAgent,
									Status:       sidebar.SessionStatus{Tone: session.Offline},
								},
							},
						},
					},
				},
			}

			return func() {
				sidebar.WorkspaceTree(&wsState, func() []sidebar.WorkspaceProject { return projects }, sidebar.WorkspaceTreeOptions{
					Label:               prop.Str("Workspace navigation"),
					SelectedID:          selectedID.Get,
					ShowWorktrees:       true,
					HideWorktreeGuides:  false,
					HideWorktreeNodes:   false,
					RuntimeTagMode:      sidebar.RuntimeTagAlways,
					HideWorkerBadges:    false,
					StatusDotSemantics:  session.DotFull,
					StatusDotSaturation: session.DotStandard,
					Scroll:              scroll,
					OnSelectSession:     func(_, _, id string) { selectedID.Set(id) },
				}).Style(s.Width(448), s.Height(328))
			}, nil
		},
	}
}
