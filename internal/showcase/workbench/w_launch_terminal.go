package workbench

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type cliTerminalLineKind uint8

const (
	cliLineBanner cliTerminalLineKind = iota
	cliLineMeta
	cliLineCommand
	cliLineOutput
	cliLineReady
)

type cliTerminalLine struct {
	kind cliTerminalLineKind
	text string
}

// cliSessionState holds retained terminal lines, interactive command input,
// and scroll position for the simulated CLI viewport.
type cliSessionState struct {
	toolID     string
	toolName   string
	toolCmd    string
	toolIcon   *ui.SVG
	modelLabel string
	node       string
	dir        string
	branch     string
	lines      []cliTerminalLine
	lineEnd    *ui.Signal[int] // Monotone even when clear replaces the whole history.
	cmdInput   *ui.Signal[string]
	scroll     *ui.ScrollState
}

func newCLISessionState(locale, toolID, toolName, toolCmd string, toolIcon *ui.SVG, modelLabel, node, dir, branch, initialPrompt string) cliSessionState {
	if toolIcon == nil {
		toolIcon = icons.Terminal()
	}
	if dir == "" {
		dir = "~"
	}
	metaParts := []string{}
	if modelLabel != "" {
		metaParts = append(metaParts, "model: "+modelLabel)
	}
	if node != "" {
		metaParts = append(metaParts, "node: "+node)
	}
	metaParts = append(metaParts, "dir: "+dir)
	if branch != "" {
		metaParts = append(metaParts, "branch: "+branch)
	}
	lines := []cliTerminalLine{
		{kind: cliLineBanner, text: fmt.Sprintf("MilaCode CLI · %s (%s)", toolName, toolCmd)},
		{kind: cliLineMeta, text: strings.Join(metaParts, "  ·  ")},
	}
	if initialPrompt != "" {
		lines = append(lines,
			cliTerminalLine{kind: cliLineCommand, text: "$ " + initialPrompt},
			cliTerminalLine{kind: cliLineOutput, text: wbText(locale,
				fmt.Sprintf("[%s] 已接管首条指令并在 %s 启动会话", toolCmd, dir),
				fmt.Sprintf("[%s] Dispatched initial command in %s", toolCmd, dir))},
		)
	} else {
		lines = append(lines, cliTerminalLine{
			kind: cliLineOutput,
			text: wbText(locale,
				fmt.Sprintf("[%s] 交互式终端已就绪（直接按 Enter 进入）", toolCmd),
				fmt.Sprintf("[%s] Interactive session ready", toolCmd)),
		})
	}
	promptPrefix := node
	if promptPrefix == "" {
		promptPrefix = "local"
	}
	lines = append(lines, cliTerminalLine{
		kind: cliLineReady,
		text: fmt.Sprintf("%s:%s $", promptPrefix, dir),
	})
	return cliSessionState{
		toolID:     toolID,
		toolName:   toolName,
		toolCmd:    toolCmd,
		toolIcon:   toolIcon,
		modelLabel: modelLabel,
		node:       node,
		dir:        dir,
		branch:     branch,
		lines:      lines,
		lineEnd:    ui.NewSignal(len(lines)),
		cmdInput:   ui.NewSignal(""),
		scroll:     ui.NewScrollState(),
	}
}

func (st *cliSessionState) appendCommand(locale, rawCmd string) {
	cmd := strings.TrimSpace(rawCmd)
	if cmd == "" {
		return
	}
	lines := st.lines
	first := len(lines)
	lines = append(lines, cliTerminalLine{kind: cliLineCommand, text: "$ " + cmd})
	switch {
	case cmd == "clear":
		first = 0
		lines = nil
	case cmd == "pwd":
		lines = append(lines, cliTerminalLine{kind: cliLineOutput, text: st.dir})
	case cmd == "git status" && st.branch != "":
		lines = append(lines, cliTerminalLine{
			kind: cliLineOutput,
			text: fmt.Sprintf("On branch %s\nnothing to commit, working tree clean", st.branch),
		})
	default:
		lines = append(lines, cliTerminalLine{
			kind: cliLineOutput,
			text: wbText(locale,
				fmt.Sprintf("已执行：%s (exit 0)", cmd),
				fmt.Sprintf("Executed: %s (exit 0)", cmd)),
		})
	}
	promptPrefix := st.node
	if promptPrefix == "" {
		promptPrefix = "local"
	}
	lines = append(lines, cliTerminalLine{
		kind: cliLineReady,
		text: fmt.Sprintf("%s:%s $", promptPrefix, st.dir),
	})
	st.lines = lines
	st.lineEnd.Set(st.lineEnd.Peek() + len(lines) - first)
}

func renderCLISessionViewport(state *cliSessionState, locale string, reduced bool) ui.Element {
	if state == nil {
		return ui.Box().Style(s.Size(s.Fill))
	}
	if state.scroll == nil {
		state.scroll = ui.NewScrollState()
		state.cmdInput = ui.NewSignal("")
		state.lineEnd = ui.NewSignal(len(state.lines))
	}
	tokens := theme.TokensOf()
	root := ui.Column().Key("wb-cli-viewport").Style(s.Size(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Background(func() s.Color { return tokens.Get().Surface.Inset })).
		Label(wbText(locale, "CLI 终端", "CLI terminal"))
	bar := s.Of(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceTight),
		s.Background(func() s.Color { return tokens.Get().Surface.Canvas }),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Hairline }))
	root.Children(func() {
		ui.Row().Key("wb-cli-header").Style(bar, s.Height(shellHeaderHeight),
			s.Padding(0, theme.SpaceControl), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
			state.renderHeader(locale, reduced)
		})
		ui.ScrollView().Key("wb-cli-scroll").TrackScroll(state.scroll).
			Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0),
				s.Padding(theme.SpaceControl, theme.SpacePanel), s.Gap(theme.SpaceInline)).Children(func() {
				// A clear starts a fresh range of IDs, so the old banner cannot
				// be reused for the prompt now at index zero.
				ui.For(func() []int {
					end := state.lineEnd.Get()
					return rowIndices(end-len(state.lines), len(state.lines))
				}, intKey, func(id int) {
					i := id - (state.lineEnd.Peek() - len(state.lines))
					line := state.lines[i]
					ui.Text(line.text).Key(fmt.Sprintf("wb-cli-line-%d", i)).Style(s.Dynamic(func() s.Attr {
						return cliLineStyle(tokens.Get(), line.kind)
					})).Selectable()
				})
			})
		})
		ui.Row().Key("wb-cli-input-bar").Style(bar, s.Padding(theme.SpaceTight, theme.SpaceControl),
			s.BorderWidth(theme.BorderWidthBase, 0, 0, 0)).Children(func() {
			state.renderCommandInput(locale, reduced)
		})
	})
	return root
}

func (st *cliSessionState) renderHeader(locale string, reduced bool) {
	icon, name := st.toolIcon, st.toolName
	if icon == nil {
		icon = icons.Terminal()
	}
	if name == "" {
		name = "CLI"
	}
	primary := theme.Color(func(tok *theme.Tokens) s.Color { return tok.Text.Primary })
	ui.Icon(icon).Style(s.Size(theme.IconSmall), s.TextColor(primary), s.NoShrink(true)).AccessHidden(true)
	ui.Text(name).Style(theme.TextRoleStyle(theme.TextLabel), s.FontWeight(600), s.TextColor(primary), s.SingleLine(true), s.NoShrink(true))
	if st.modelLabel != "" {
		wbWithReduced(reduced, func() {
			tag.Tag(st.modelLabel, tag.Options{
				Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Subtle,
			}).Key("wb-cli-model")
		}, s.NoShrink(true))
	}
	if st.node != "" {
		nodeName := st.node
		wbWithReduced(reduced, func() {
			tag.Tag(nodeName, tag.Options{
				Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Subtle, Icon: func() *ui.SVG { return nodeHostIcon(nodeName) },
			}).Key("wb-cli-node")
		}, s.NoShrink(true))
	}
	if st.branch != "" {
		wbWithReduced(reduced, func() {
			tag.Tag(st.branch, tag.Options{
				Tone: func() tag.Tone { return tag.TagNeutral }, Variant: tag.Outline, Icon: icons.GitBranch,
			}).Key("wb-cli-branch")
		}, s.NoShrink(true))
	}
	if st.dir != "" {
		ui.Text(st.dir).Style(s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0),
			theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}))
	} else {
		ui.Box().Style(s.Grow(1), s.MinWidth(0))
	}
	wbWithReduced(reduced, func() {
		tag.Tag(wbText(locale, "运行中", "Running"), tag.Options{
			Tone: func() tag.Tone { return tag.TagSuccess }, Variant: tag.Subtle,
		}).Key("wb-cli-status")
	}, s.NoShrink(true))
}

func cliLineStyle(tok *theme.Tokens, kind cliTerminalLineKind) s.Attr {
	ink, weight := tok.Text.Primary, s.Weight(400)
	switch kind {
	case cliLineBanner:
		weight = 600
	case cliLineMeta:
		ink = tok.Text.Muted
	case cliLineCommand:
		ink = tok.Accent.Brand.Text
		weight = 500
	case cliLineOutput:
		ink = tok.Text.Secondary
	case cliLineReady:
		ink = tok.Status.Success.Text
	}
	return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Label), s.FontWeight(weight), s.TextColor(ink))
}

func (st *cliSessionState) renderCommandInput(locale string, reduced bool) {
	ui.Text("$").Style(s.NoShrink(true), s.FontWeight(600), theme.Style(func(tok *theme.Tokens) s.Attr {
		return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Label), s.TextColor(tok.Accent.Brand.Text))
	})).AccessHidden(true)

	draft := st.cmdInput
	var editor *ui.TextInputElement
	run := func() {
		if st.cmdInput != draft || !editor.Valid() || editor.Composing() {
			return
		}
		cmd := strings.TrimSpace(draft.Peek())
		if cmd != "" {
			st.appendCommand(locale, cmd)
			draft.Set("")
		}
	}
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		editor = input.Input(draft, input.Options{
			Label:       wbProp(locale, "终端指令", "Terminal command"),
			Placeholder: wbProp(locale, "输入终端命令并按 Enter 执行…", "Type a shell command and press Enter…"),
			Size:        button.Small,
			Appearance:  input.Borderless,
		})
		editor.OnSubmit(run).Key("wb-cli-cmd-input").Style(theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Font(tok.Typography.MonoFont)
		}))
	})
	action := button.Button(wbText(locale, "执行", "Run"), button.Options{
		Style: button.Style{Variant: button.Quiet, Size: button.Compact},
		Icon:  icons.Terminal,
	}).Key("wb-cli-cmd-run")
	onLaunchClick(action, run)
}
