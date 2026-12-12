package workbench

import (
	"time"

	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func (p *c1PanelsState) findArtifact(locale, id string) (threadpanel.Artifact, bool) {
	for _, item := range p.artifactsData(locale).Items {
		if item.ID == id {
			return item, true
		}
	}
	return threadpanel.Artifact{}, false
}

func (p *c1PanelsState) artifactsData(locale string) threadpanel.ArtifactsData {
	turnExcerpt := wbText(locale, "同步生成新版审阅规格书与键盘导航说明。", "Generated updated review specification and keyboard navigation notes.")
	return threadpanel.ArtifactsData{
		Now: p.now,
		Items: []threadpanel.Artifact{
			{
				ID:           "specification",
				Title:        wbText(locale, "审阅标记设计", "Review specification"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "revision",
				SourceTurnID: "turn-14",
				TurnExcerpt:  turnExcerpt,
				SiblingIDs:   []string{"verification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-spec-v1.md",
						SizeLabel: "4.2 KB",
						UpdatedAt: p.now.Add(-52 * time.Minute),
						Content:   "# Review Markers v1\n\nInitial draft covering per-file checkboxes.\n\n- Stores viewed state by path only.\n- Resets on branch switch.\n",
					},
					{
						ID:        "2",
						Path:      "/workspace/atlas/deliverables/review-spec-v2.md",
						SizeLabel: "6.8 KB",
						UpdatedAt: p.now.Add(-12 * time.Minute),
						Content:   "# Review Markers v2\n\nRevision-bound viewed state for desktop review panels.\n\n## Guarantees\n\n- **Revision binding**: marks reset automatically when file content changes.\n- **Keyboard focus**: toggling `Viewed` retains tree selection.\n- **Adaptive layout**: switches to split diff at `>= 760` DIP.\n",
					},
				},
			},
			{
				ID:           "keyboard-report",
				Title:        wbText(locale, "键盘导航报告", "Keyboard navigation report"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  "keyboard",
				SourceTurnID: "turn-13",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/keyboard-checklist.md",
						SizeLabel: "2.4 KB",
						UpdatedAt: p.now.Add(-18 * time.Minute),
						Content:   "# Keyboard Checklist\n\n- `ArrowUp` / `ArrowDown`: traverse file tree\n- `Escape`: close popover before outer disclosure\n- `Tab`: reach copy action cleanly\n",
					},
				},
			},
			{
				ID:           "screenshots",
				Title:        wbText(locale, "审阅界面截图组", "Review screenshots"),
				Kind:         threadpanel.ArtifactKindImage,
				SourceAgent:  "visual",
				SourceTurnID: "turn-11",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-screenshots.png",
						SizeLabel: "312 KB",
						UpdatedAt: p.now.Add(-24 * time.Minute),
						Summary:   wbText(locale, "浅色、深色与纯黑三主题会话面板界面截图。", "Light, Dark, and OLED captures of the session panel suite."),
					},
				},
			},
			{
				ID:           "preview",
				Title:        wbText(locale, "审阅标记交互预览", "Review marker preview"),
				Kind:         threadpanel.ArtifactKindPage,
				SourceTurnID: "turn-12",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-markers.html",
						SizeLabel: "48 KB",
						UpdatedAt: p.now.Add(-8 * time.Minute),
						Summary:   wbText(locale, "审阅标记状态的静态交互预览页面。", "Interactive static preview bundle for review marker states."),
					},
				},
			},
			{
				ID:           "verification",
				Title:        wbText(locale, "回归验证记录", "Regression results"),
				Kind:         threadpanel.ArtifactKindData,
				SourceAgent:  "regression",
				SourceTurnID: "turn-14",
				TurnExcerpt:  turnExcerpt,
				SiblingIDs:   []string{"specification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-verification.json",
						SizeLabel: "1.9 KB",
						UpdatedAt: p.now.Add(-3 * time.Minute),
						Language:  "json",
						Content:   "{\n  \"suite\": \"threadpanel\",\n  \"themes\": [\"light\", \"dark\", \"black\"],\n  \"widths\": [340, 760],\n  \"passed\": 24,\n  \"failed\": 0\n}\n",
					},
				},
			},
		},
	}
}
