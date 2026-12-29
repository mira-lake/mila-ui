package markdownexamples_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	markdownexamples "github.com/mira-lake/mila-ui/examples/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMarkdownReaderStandardExamplesSmoke(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
		mount  func(*markdownexamples.ReaderModel, string, *ui.Signal[bool])
	}{
		{"MarkdownReader-01", "# Reading Cadence\n\nClear hierarchy and generous whitespace.\n", "Reading Cadence", markdownexamples.MarkdownReader01},
		{"MarkdownReader-02", "# Inline\n\n**Strong**, *italic*, and `code()`.\n", "Inline", markdownexamples.MarkdownReader02},
		{"MarkdownReader-03", "## Plan\n\n- [x] Verify tokens\n- [ ] Ship examples\n", "Plan", markdownexamples.MarkdownReader03},
		{"MarkdownReader-04", "> [!NOTE]\n> State belongs to the active window.\n", "State belongs to the active window.", markdownexamples.MarkdownReader04},
		{"MarkdownReader-05", "| Name | Role |\n| --- | --- |\n| Reader | Static |\n", "Reader", markdownexamples.MarkdownReader05},
		{"MarkdownReader-06", "# Links\n\n[Jump](#install)\n\n## Install\n\nLocal anchor.\n", "Install", markdownexamples.MarkdownReader06},
		{"MarkdownReader-07", "```go\npackage main\nfunc main() {}\n```\n", "package main", markdownexamples.MarkdownReader07},
		{"MarkdownReader-08", "```ts\nexport const endpoint = \"https://example.test/very/long/path\";\n```\n", "endpoint", markdownexamples.MarkdownReader08},
		{"MarkdownReader-09", "```go\nconst themeName = \"mila\"\n```\n", "themeName", markdownexamples.MarkdownReader09},
		{"MarkdownReader-11", "![Fallback alt](https://example.test/img.png)\n\n```mermaid\nflowchart LR\n  A --> B\n```\n", "Fallback alt", markdownexamples.MarkdownReader11},
		{"MarkdownReader-13", "# Compaction Guide\n\nFind literal compaction matches across sections.\n", "Compaction Guide", markdownexamples.MarkdownReader13},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := markdownexamples.NewAnchorReaderModel(func(string) {})
			defer model.Close()

			active := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model, tc.source, active)
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			if !strings.Contains(strings.Join(tt.Texts(), "\n"), tc.want) {
				t.Fatalf("%s: missing expected text %q; texts=%v", tc.name, tc.want, tt.Texts())
			}
		})
	}
}

func TestMarkdownReaderAdvancedExamplesSmoke(t *testing.T) {
	t.Run("MarkdownReader-10", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := markdownexamples.NewSourceModel()
		defer model.Close()
		const raw = "# Verbatim Source\r\n\r\n\tPreserved indentation.\r\n"

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup), style.Gap(8)).Children(func() {
				markdownexamples.MarkdownReader10(model, raw)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("View source"); err != nil {
			t.Fatalf("click View source: %v", err)
		}
		if !model.ShowSource.Peek() || !tt.HasText("View rendered") {
			t.Fatalf("source toggle failed: showSource=%v", model.ShowSource.Peek())
		}
	})

	t.Run("MarkdownReader-12", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := markdownexamples.NewSectionJumpModel(func(string) {})
		defer model.Close()
		var b strings.Builder
		b.WriteString("# Long Document\n\n[Jump](#section-24)\n\n")
		for i := 1; i <= 26; i++ {
			fmt.Fprintf(&b, "## Section %d\n\nParagraph content for section %d.\n\n", i, i)
		}
		doc := b.String()

		active := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Height(560), style.Padding(theme.SpaceGroup)).Children(func() {
				markdownexamples.MarkdownReader12(model, doc, active)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Go to section 24"); err != nil {
			t.Fatalf("click Go to section 24: %v", err)
		}
		tt.Advance(time.Second)
		if model.Reader.Scroll().Y() <= 0 {
			t.Fatal("MarkdownReader-12 did not scroll toward Section 24")
		}

		// Verify #section-24 links route to native anchor scrolling even with punctuation/case differences.
		punctModel := markdownexamples.NewSectionJumpModel(func(string) {})
		defer punctModel.Close()
		punctDoc := "[Jump](#section-24)\n\n" + strings.Repeat("Some text here.\n\n", 22) + "## Section 24!\n\n" + strings.Repeat("body\n\n", 12)
		tt2 := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Height(560), style.Padding(theme.SpaceGroup)).Children(func() {
				markdownexamples.MarkdownReader12(punctModel, punctDoc, ui.NewSignal(true))
			})
		}, 960, 640)
		defer tt2.Close()
		tt2.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt2.SetLocale("en")
		tt2.Frame()
		link, ok := tt2.Find("Jump")
		if !ok {
			t.Fatal("missing Jump link")
		}
		tt2.ClickAt(ui.Point{X: link.X + 4, Y: link.Center().Y})
		tt2.Advance(time.Second)
		if punctModel.Reader.Scroll().Y() <= 0 || punctModel.Section24Requested.Peek() {
			t.Fatalf("anchor #section-24 did not scroll natively: y=%v requested=%v", punctModel.Reader.Scroll().Y(), punctModel.Section24Requested.Peek())
		}
	})

	t.Run("MarkdownReader-13_UnhideEnablesFind", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := markdownexamples.NewAnchorReaderModel(func(string) {})
		defer model.Close()
		active := ui.NewSignal(false)

		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Hidden(func() bool {
				return !active.Get()
			}).Children(func() {
				markdownexamples.MarkdownReader13(model, "# Hello World\n\nFind target text.", active)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		active.Set(true)
		tt.Frame()
		if err := tt.Click("Find in document"); err != nil {
			t.Fatalf("open find after unhide: %v", err)
		}
		tt.Type("Hello")
		tt.Frame()
		if !model.Reader.FindOpen() || model.Reader.FindCount() == 0 {
			t.Fatalf("find remained unavailable after unhide: open=%v count=%d", model.Reader.FindOpen(), model.Reader.FindCount())
		}
	})

	t.Run("MarkdownReader-14", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var model markdownexamples.FocusRailModel
		defer model.Close()
		replies := [2]string{
			"## First Reply\n\nAnalyzed latency distribution across handlers.\n",
			"## Second Reply\n\nApplied bounded cache and verified p99 recovery.\n",
		}

		active := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
				markdownexamples.MarkdownReader14(&model, replies, active, func(summary string) {
					ui.Text(summary)
				})
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Read 6 files · 12s") || !tt.HasText("First Reply") {
			t.Fatalf("MarkdownReader-14 missing conversation content; texts=%v", tt.Texts())
		}
	})
}

func TestMarkdownStreamExamplesSmoke(t *testing.T) {
	for _, tc := range []struct {
		name    string
		initial string
		final   string
		mount   func(*markdownexamples.StreamModel, *markdownexamples.StreamMessage, *ui.Signal[bool], func())
	}{
		{
			name:    "MarkdownReader-15",
			initial: "## Streaming Reply\n\nFirst chunk.",
			final:   "## Streaming Reply\n\nFirst chunk. Final chunk delivered.",
			mount:   markdownexamples.MarkdownStream01,
		},
		{
			name:    "MarkdownReader-16",
			initial: "## In Progress\n\nThis is an **unfinished emphasis",
			final:   "## In Progress\n\nThis is an **unfinished emphasis** now closed.",
			mount:   markdownexamples.MarkdownStream02,
		},
		{
			name:    "MarkdownReader-17",
			initial: "Select this opening sentence before appending.\n\n",
			final:   "Select this opening sentence before appending.\n\nAppended reply line.",
			mount:   markdownexamples.MarkdownStream03,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			model := markdownexamples.NewStreamModel(func(string) {})
			defer model.Close()
			msg := &markdownexamples.StreamMessage{
				ID:     tc.name,
				Source: ui.NewSignal(tc.initial),
				Done:   ui.NewSignal(false),
			}

			active := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(720), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.mount(model, msg, active, func() {
						ui.Text("Delivered")
					})
				})
			}, 960, 640)
			defer tt.Close()
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.SetLocale("en")
			tt.Frame()

			msg.Source.Set(tc.final)
			msg.Done.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			if !model.Reader.Revealed() || !tt.HasText("Delivered") {
				t.Fatalf("%s did not complete visual reveal: revealed=%v texts=%v", tc.name, model.Reader.Revealed(), tt.Texts())
			}
		})
	}

	t.Run("MarkdownReader-18", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := markdownexamples.NewConversationModel()
		defer model.Close()
		msgs := [3]markdownexamples.StreamMessage{
			{ID: "q", Source: ui.NewSignal("**Question**\n\nHow do we compose panels?"), Done: ui.NewSignal(true)},
			{ID: "ctx", Source: ui.NewSignal("**Context**\n\nFile tree and editor are ready."), Done: ui.NewSignal(true)},
			{ID: "reply", Source: ui.NewSignal("**Reply**\n\nStreaming into the shared list."), Done: ui.NewSignal(false)},
		}

		active := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
				markdownexamples.MarkdownStream04(model, &msgs, active)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if !tt.HasText("Question") || !tt.HasText("Reply") {
			t.Fatalf("MarkdownReader-18 missing message rows; texts=%v", tt.Texts())
		}
		msgs[2].Done.Set(true)
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText("Streaming into the shared list.") {
			t.Fatalf("MarkdownReader-18 did not finish revealing reply; texts=%v", tt.Texts())
		}
	})
}
