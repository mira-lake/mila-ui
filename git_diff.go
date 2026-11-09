package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// GitDiffBody retains exact source separately from editor-normalized display.
// Patch is a single file's ordinary unified patch; otherwise Old/New are full
// texts. Language is explicitly declared by the host, never inferred here.
type GitDiffBody struct {
	Observation                             GitObservation
	Old, New, Patch, Language, Kind, Detail string
}
type GitDiffFileState struct {
	File    GitFile
	Body    GitDiffBody
	Native  editor.DiffState
	Open    bool
	Failure string
	pending GitRead
	patch   *editor.FilePatch
	ready   bool
}
type GitDiffState struct {
	listPending GitRead
	ListFailure string

	Ref              RepositoryRef
	Scope            GitScope
	Commit, Selected string
	Files            []*GitDiffFileState
	Layout           editor.DiffLayout
	Wrap             bool
	Scroll           ui.ScrollState
	serial           uint64
	closed           bool
}

func NewGitDiff(ref RepositoryRef, scope GitScope, commit string) *GitDiffState {
	return &GitDiffState{Ref: ref, Scope: scope, Commit: commit, Layout: editor.DiffUnified, Wrap: true}
}

// SetFiles updates an authoritative loaded file window, retaining matched readers.
// A hidden/filtered file should not be removed here; dispose only on host authority.
func (s *GitDiffState) SetFiles(files []GitFile) {
	out := make([]*GitDiffFileState, 0, len(files))
	previous := make(map[string]*GitDiffFileState, len(s.Files))
	for _, old := range s.Files {
		if _, exists := previous[old.File.ID]; !exists {
			previous[old.File.ID] = old
		}
	}
	for _, f := range files {
		found := previous[f.ID]
		if found == nil {
			found = &GitDiffFileState{Open: true}
		}
		found.File = f
		out = append(out, found)
	}
	s.Files = out
}

// BeginFiles freezes a commit/scope file-list read independently of body reads.
func (s *GitDiffState) BeginFiles() GitRead {
	s.serial++
	s.listPending = GitRead{Ref: s.Ref, Scope: s.Scope, Commit: s.Commit, Serial: s.serial, Kind: "diff-files"}
	return s.listPending
}

// ApplyFiles accepts only its original reader's latest file-list response.
// Failed refresh leaves all readers and selection intact.
func (s *GitDiffState) ApplyFiles(r GitRead, files []GitFile, failure string) bool {
	if s.closed || r.Serial == 0 || r != s.listPending || r.Ref != s.Ref || r.Scope != s.Scope || r.Commit != s.Commit {
		return false
	}
	s.listPending = GitRead{}
	s.ListFailure = failure
	if failure == "" {
		s.SetFiles(files)
	}
	return true
}
func (s *GitDiffState) File(id string) *GitDiffFileState {
	for _, f := range s.Files {
		if f.File.ID == id {
			return f
		}
	}
	return nil
}
func (s *GitDiffState) Begin(id string, context bool) (GitRead, bool) {
	f := s.File(id)
	if s.closed || f == nil || f.pending.Serial != 0 {
		return GitRead{}, false
	}
	s.serial++
	kind := "diff"
	if context {
		kind = "context"
	}
	r := GitRead{Ref: s.Ref, Scope: s.Scope, Commit: s.Commit, File: id, Kind: kind, Serial: s.serial}
	f.pending = r
	return r, true
}
func (s *GitDiffState) Apply(r GitRead, b GitDiffBody, failure string) bool {
	f := s.File(r.File)
	if s.closed || f == nil || f.pending != r || r.Serial == 0 || r.Ref != s.Ref || r.Scope != s.Scope || r.Commit != s.Commit {
		return false
	}
	f.pending = GitRead{}
	f.Failure = failure
	if failure != "" {
		return true
	}
	var patch *editor.FilePatch
	if b.Kind == "text" && b.Patch != "" {
		parsed, err := editor.ParsePatch(b.Patch)
		if err != nil || len(parsed) != 1 {
			f.Failure = "补丁不可解析或不是单文件补丁"
			return true
		}
		patch = &parsed[0]
	}
	y := f.Native.ScrollY()
	if b.Kind == "text" && (!f.ready || b.Kind != f.Body.Kind || b.Old != f.Body.Old || b.New != f.Body.New || b.Patch != f.Body.Patch || b.Language != f.Body.Language) {
		if patch != nil {
			f.Native.SetPatch(*patch)
		} else if f.patch == nil && f.ready {
			f.Native.Old.Set(b.Old)
			f.Native.New.Set(b.New)
		} else {
			f.Native.Old = editor.NewBuffer(b.Old)
			f.Native.New = editor.NewBuffer(b.New)
		}
		f.Native.Old.SetLanguage(editor.LanguageNamed(b.Language))
		f.Native.New.SetLanguage(editor.LanguageNamed(b.Language))
		f.Native.SetScrollY(y)
	}
	f.Body = b
	f.patch = patch
	f.ready = true
	return true
}
func (s *GitDiffState) Close() {
	s.closed = true
	s.listPending = GitRead{}
	for _, f := range s.Files {
		f.pending = GitRead{}
	}
}
func (s *GitDiffState) Reopen() { s.closed = false }

// Locate accepts a one-based file line only when its original content is loaded.
// Patch offsets are mapped using the native parser's hunks, never guessed by text.
func (s *GitDiffState) Locate(id string, side editor.DiffSide, line int) bool {
	f := s.File(id)
	if f == nil || !f.ready || f.Body.Kind != "text" || line < 1 {
		return false
	}
	target := line - 1
	if f.patch != nil {
		offset := 0
		found := false
		for _, h := range f.patch.Hunks {
			start, n := h.NewStart, h.NewLines
			if side == editor.DiffOld {
				start, n = h.OldStart, h.OldLines
			}
			if line >= start && line < start+n {
				target = offset + line - start
				found = true
				break
			}
			offset += n
		}
		if !found {
			return false
		}
	} else {
		b := f.Native.New
		if side == editor.DiffOld {
			b = f.Native.Old
		}
		if target >= b.LineCount() {
			return false
		}
		f.Native.ExpandAll()
	}
	f.Open = true
	s.Selected = id
	f.Native.SetSelectedLines(editor.DiffLineRange{Side: side, Start: target, End: target}, true)
	f.Native.SetScrollY(f.Native.LineTop(side, target))
	return true
}

type GitDiffOptions struct {
	Appearance *Appearance
	Read       func(GitRead)
	// OpenFile uses the original reader intent seam; it does not create a reader.
	OpenFile func(RepositoryRef, GitFile)
	Height   float32
}

// GitDiff is a continuous native diff reader with per-file persistent state.
func GitDiff(c *ui.Context, s *GitDiffState, o GitDiffOptions) {
	if s.ListFailure != "" {
		ui.Text(c, s.ListFailure+" · 保留已载文件").TextColor(c.Theme().Danger)
	}
	height := o.Height
	if height <= 0 {
		height = 360
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ActionGroup(c).Children(func() {
			gitButton(c, "git-layout", "统一／并排", false, func() {
				if s.Layout == editor.DiffUnified {
					s.Layout = editor.DiffSplit
				} else {
					s.Layout = editor.DiffUnified
				}
			})
			c.Key("git-wrap")
			ui.Checkbox(c, &s.Wrap, "视觉折行")
			gitButton(c, "git-collapse", "全部折叠", false, func() {
				for _, f := range s.Files {
					f.Open = false
				}
			})
			gitButton(c, "git-expand", "全部展开", false, func() {
				for _, f := range s.Files {
					f.Open = true
				}
			})
		})
		c.Key("git-continuous")
		ui.Scroll(c).TrackScroll(&s.Scroll).FillWidth().MinWidth(0).Height(height).Children(func() {
			for _, f := range s.Files {
				c.Key(f.File.ID)
				ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
					title := f.File.Path
					if f.File.OldPath != "" {
						title = f.File.OldPath + " → " + title
					}
					gitButton(c, "git-diff-title-"+f.File.ID, title, false, func() { f.Open = !f.Open; s.Selected = f.File.ID })
					ui.Text(c, f.File.Status+" · "+f.File.Statistics).FontSize(FontCaption)
					if !f.Open {
						return
					}
					gitObservation(c, f.Body.Observation, f.Failure)
					ActionGroup(c).Children(func() {
						for _, context := range []bool{false, true} {
							label := "读取同范围全文"
							if context {
								label = "补读同范围上下文"
							}
							gitButton(c, fmt.Sprint("git-read-", context, f.File.ID), label, o.Read == nil || f.pending.Serial != 0, func() {
								if r, ok := s.Begin(f.File.ID, context); ok {
									o.Read(r)
								}
							})
						}
						gitButton(c, "git-open-"+f.File.ID, "查看原文件", o.OpenFile == nil, func() { o.OpenFile(s.Ref, f.File) })
					})
					if !f.ready {
						ui.Text(c, "正文尚未读取")
						return
					}
					if f.Body.Kind != "text" {
						ui.Text(c, f.Body.Kind+" · "+f.Body.Detail).Selectable()
						return
					}
					ui.Text(c, f.Body.Detail).FontSize(FontCaption)
					if o.Appearance != nil {
						f.Native.Theme = o.Appearance.Editor
					}
					f.Native.Layout = s.Layout
					f.Native.Wrap = s.Wrap
					f.Native.Editable = false
					f.Native.HunkActions = false
					f.Native.LineSelection = true
					f.Native.KeepScrollbars = true
					c.Key("git-native-" + f.File.ID)
					editor.DiffView(c, &f.Native).FillWidth().MinWidth(0).Height(320)
				})
			}
		})
	})
}
