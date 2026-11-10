package mila

import (
	"github.com/egoist/mygo/ui"
	"math"
	"strconv"
)

// CommandOutputRef identifies one original command result occurrence.
type CommandOutputRef struct{ Server, Session, Command, Request, Source, Version, Window string }

type CommandCoverage uint8

const (
	CommandUnknown CommandCoverage = iota
	CommandEmpty
	CommandPartial
	CommandTruncated
	CommandComplete
)

// CommandOutputData is caller evidence, independent of process state.
type CommandOutputData struct {
	Text, Command, Cwd, Range, Error string
	Coverage                         CommandCoverage
	Running, ExitKnown               bool
	ExitCode                         int
}

type CommandOutputRead struct {
	Ref      CommandOutputRef
	Sequence uint64
}

// CommandOutputState retains exact source and local native reading state.
// Use only on the original window's UI thread, including Apply via Window.Update.
type CommandOutputState struct {
	Ref      CommandOutputRef
	Data     CommandOutputData
	Scroll   ui.ScrollState
	Paused   bool
	sequence uint64
	pending  bool
	closed   bool
}

func (s *CommandOutputState) BeginRead() CommandOutputRead {
	if s.closed {
		return CommandOutputRead{}
	}
	s.sequence++
	s.pending = true
	return CommandOutputRead{s.Ref, s.sequence}
}

// Apply rejects obsolete reads; a failure keeps already loaded output.
func (s *CommandOutputState) Apply(q CommandOutputRead, d CommandOutputData, failure string) bool {
	if s.closed || !s.pending || q.Ref != s.Ref || q.Sequence != s.sequence {
		return false
	}
	s.pending = false
	if failure != "" {
		s.Data.Error = failure
	} else {
		s.Data = d
	}
	return true
}

// Close invalidates reads. Temporary hiding must retain this state instead.
func (s *CommandOutputState) Close() { s.closed = true; s.pending = false; s.sequence++ }

type CommandOutputOptions struct {
	Ref    CommandOutputRef
	Height float32
	// ReadFull is a read intent, never an execution or automatic file access.
	ReadFull func(CommandOutputRead)
}

// CommandOutput composes the shared lossless RawBlock, not an interactive VT.
// Set a stable key; use a separate state for each original occurrence.
func CommandOutput(c *ui.Context, s *CommandOutputState, o CommandOutputOptions) ui.Element {
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
		if s.Ref != o.Ref || s.closed {
			ui.Text(c, "原命令结果已关闭或来源不匹配").Role(ui.RoleStatus)
			return
		}
		d := s.Data
		ui.Text(c, d.Command).FontWeight(600).Selectable()
		ui.Text(c, "cwd · "+d.Cwd).FontSize(FontCaption).Selectable()
		ui.Text(c, "来源 · "+s.Ref.Source+" · "+s.Ref.Version).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
		StableValue(c, ValueOptions{Label: "退出码", Known: d.ExitKnown, Value: commandExitLabel(d.ExitCode), Missing: "未知／尚无退出回执"})
		if d.Running {
			ui.Text(c, "运行中").Role(ui.RoleStatus)
		}
		labels := []string{"输出未知", "已确认无输出", "部分输出", "输出已截断", "完整输出"}
		label := "输出范围未知"
		if int(d.Coverage) < len(labels) {
			label = labels[d.Coverage]
		}
		ui.Text(c, label+" · "+d.Range).FontSize(FontCaption).Role(ui.RoleStatus)
		if d.Error != "" {
			ui.Text(c, d.Error).TextColor(c.Theme().Danger).Selectable()
		}
		QueryBar(c, func() {
			StyleButton(c, ui.Button(c, "暂停跟随"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { s.Paused = true })
			StyleButton(c, ui.Button(c, "回到最新输出"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { s.Paused = false; s.Scroll.Y = math.MaxFloat32 })
			if o.ReadFull != nil {
				StyleButton(c, ui.Button(c, "读取完整原输出"), ButtonStyle{Variant: Quiet, Size: Small}).Disabled(s.pending).OnClick(func() { o.ReadFull(s.BeginRead()) })
			}
		})
		if !s.Paused && s.Scroll.Y >= s.Scroll.MaxY {
			s.Scroll.Y = math.MaxFloat32
		}
		h := o.Height
		if h <= 0 {
			h = 220
		}
		c.Key("command-raw")
		RawBlock(c, d.Text, &s.Scroll, h)
	})
}

func commandExitLabel(code int) string { return strconv.Itoa(code) }
