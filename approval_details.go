package mila

import "github.com/egoist/mygo/ui"

// ApprovalCoverage describes request-body availability independently of approval.
type ApprovalCoverage uint8

const (
	ApprovalMissing ApprovalCoverage = iota
	ApprovalEmpty
	ApprovalPartial
	ApprovalComplete
)

// ApprovalRead identifies one explicit original-body read. Return unchanged.
type ApprovalRead struct {
	Ref              ApprovalRef
	Source, Revision string
	Generation       uint64
}

// ApprovalDetails retains one original reader across same-source body revisions.
// Initialize Ref/Source outside rendering, optionally Raw/Coverage from local
// storage. All methods belong to the owning UI thread. Do not copy after use.
type ApprovalDetails struct {
	Ref                            ApprovalRef
	Source, Revision, Raw, Failure string
	Coverage                       ApprovalCoverage
	Open, Loading, Formatted       bool
	RawScroll, FormattedScroll     ui.ScrollState
	generation                     uint64
	pending                        ApprovalRead
	stale                          bool
	json                           jsonPresentation
}

// BeginRead captures intent only; callers decide how to fetch existing bytes.
func (s *ApprovalDetails) BeginRead() (ApprovalRead, bool) {
	if !s.Ref.valid() || s.Source == "" || !s.Open || s.Loading || !s.stale && (s.Coverage == ApprovalComplete || s.Coverage == ApprovalEmpty) {
		return ApprovalRead{}, false
	}
	s.generation++
	s.pending = ApprovalRead{s.Ref, s.Source, s.Revision, s.generation}
	s.Loading = true
	return s.pending, true
}

// Apply rejects obsolete reads. A failed refresh keeps all prior bytes/coverage.
func (s *ApprovalDetails) Apply(r ApprovalRead, raw string, coverage ApprovalCoverage, failure string) bool {
	if !s.Open || !s.Loading || r != s.pending || r.Ref != s.Ref || r.Source != s.Source || r.Revision != s.Revision || coverage > ApprovalComplete {
		return false
	}
	s.Loading = false
	s.pending = ApprovalRead{}
	s.Failure = failure
	if failure == "" {
		s.Raw = raw
		s.Coverage = coverage
		s.stale = false
	}
	return true
}

// Revise invalidates reads for a newer body while preserving this reader instance.
func (s *ApprovalDetails) Revise(revision string) {
	if s.Revision != revision {
		s.Revision = revision
		s.invalidate()
		s.stale = true
		s.Failure = ""
	}
}
func (s *ApprovalDetails) invalidate() { s.Loading = false; s.pending = ApprovalRead{}; s.generation++ }

// Close stops local reading; it never rejects or cancels the approval itself.
func (s *ApprovalDetails) Close() { s.Open = false; s.invalidate() }

// ApprovalRequestDetails composes the shared disclosure and raw/JSON reader for
// these three request kinds. Reading and approving have independent capabilities.
// Set Raw/Coverage on Details to consume a saved snapshot without a reader.
func ApprovalRequestDetails(c *ui.Context, s *ApprovalDetails, r ApprovalRequest, ref ApprovalRef, read func(ApprovalRead)) ui.Element {
	if s.Ref != ref || ref != r.Ref {
		s.Close()
		return ui.Text(c, "请求详情身份不匹配")
	}
	e := ui.Collapsible(c, "请求详情", &s.Open, func() {
		ui.Column(c).MinWidth(0).Gap(SpaceInline).Children(func() {
			for _, f := range []struct{ label, value string }{{"请求类型", r.NativeType}, {"会话", ref.Session}, {"线程", ref.Thread}, {"问题编号", ref.Request}, {"所属轮次", ref.Round}, {"定义版本", ref.Version}, {"窗口", ref.Window}} {
				StableValue(c, ValueOptions{Label: f.label, Value: f.value, Known: f.value != ""})
			}
			labels := []string{"未读取原请求", "原请求明确为空", "原请求部分内容", "原请求完整快照"}
			label := "详情状态未知"
			if s.Coverage <= ApprovalComplete {
				label = labels[s.Coverage]
			}
			ui.Text(c, label).FontSize(FontCaption)
			if s.stale {
				ui.Text(c, "来源已有新版 · 当前保留上次内容").FontSize(FontCaption)
			}
			if s.Failure != "" {
				ui.Text(c, s.Failure).TextColor(c.Theme().Danger)
			}
			if read != nil && (s.stale || s.Coverage == ApprovalMissing || s.Coverage == ApprovalPartial || s.Failure != "") {
				c.Key("approval-read")
				StyleButton(c, ui.Button(c, "读取原请求"), ButtonStyle{Disabled: s.Loading}).OnClick(func() {
					if token, ok := s.BeginRead(); ok {
						read(token)
					}
				})
			}
			if s.Loading {
				ui.Text(c, "正在读取原请求").Role(ui.RoleStatus)
			}
			body := s.Raw
			showFormatted := false
			if s.Coverage == ApprovalComplete {
				if formatted, valid := s.json.format(s.Raw); valid {
					c.Key("approval-format")
					ui.Checkbox(c, &s.Formatted, "格式化 JSON")
					if s.Formatted {
						body = formatted
						showFormatted = true
					}
				}
			} else {
				s.json = jsonPresentation{}
			}
			if s.Coverage == ApprovalPartial || s.Coverage == ApprovalComplete {
				scroll := &s.RawScroll
				if showFormatted {
					scroll = &s.FormattedScroll
				}
				c.Key("approval-body")
				RawBlock(c, body, scroll, 220)
			}
		})
	})
	if !s.Open && s.Loading {
		s.invalidate()
	}
	return e
}
