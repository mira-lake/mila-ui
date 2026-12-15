package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/surface"
)

type launchNotice struct {
	key, message string
	ahead        []string
	baselines    []picker.SelectOption
}

func (s *State) launchNotice(locale string) launchNotice {
	ns := &s.newSession
	if ns.launchError != "" {
		return launchNotice{key: "wb-launch-error-banner", message: ns.launchError}
	}
	proj, ok := findProjectRecord(s.projectRecords, ns.projectID)
	if !ok {
		return launchNotice{}
	}
	if projectNodeUnborn(*proj, ns.nodeID) {
		return launchNotice{key: "wb-launch-unborn-note", message: wbText(locale,
			"仓库尚无提交，首次提交后可建 Worktree",
			"No commits yet; make an initial commit to use Worktrees")}
	}
	if proj.Scope != projectScopeGlobal {
		return launchNotice{}
	}
	materialized := projectNodeMaterialized(*proj, ns.nodeID)
	hasDrift, sources := proj.versionDriftSummary(ns.nodeID, locale)
	if hasDrift {
		notice := launchNotice{key: "wb-launch-drift-banner", message: formatProjectDriftBannerText(*proj, locale)}
		if !materialized {
			if host, ok := findNodeHost(s.nodes, ns.nodeID); ok {
				dest := joinNodeWorkspacePath(host.DefaultRoot, proj.effectiveSlug())
				notice.message += wbText(locale,
					fmt.Sprintf(" · 首次自动拉取至 %s", dest),
					fmt.Sprintf(" · auto-clones to %s", dest))
			}
		}
		for _, ahead := range proj.otherOnlineAheadNodes(ns.nodeID, s.nodes) {
			notice.ahead = append(notice.ahead, ahead.NodeID)
		}
		if len(sources) > 1 {
			for _, src := range sources {
				icon := icons.Globe()
				if !src.IsRemote {
					icon = nodeHostIcon(src.NodeID)
				}
				notice.baselines = append(notice.baselines, picker.SelectOption{
					ID: src.ID, Label: src.Label, Meta: src.Detail, Icon: icon,
				})
			}
		}
		return notice
	}
	if !materialized && ns.nodeID != "" {
		dest := "~/workspaces/" + proj.effectiveSlug()
		if host, ok := findNodeHost(s.nodes, ns.nodeID); ok {
			dest = joinNodeWorkspacePath(host.DefaultRoot, proj.effectiveSlug())
		}
		return launchNotice{key: "wb-launch-autoclone-note", message: wbText(locale,
			fmt.Sprintf("首次在 %s 启动时将自动拉取至 %s", ns.nodeID, dest),
			fmt.Sprintf("First launch on %s will auto-clone to %s", ns.nodeID, dest))}
	}
	return launchNotice{}
}

func (s *State) renderLaunchNotice(f *launchForm, locale string, reduced bool) {
	notice := ui.NewMemoFunc(func() *launchNotice {
		f.observe(s)
		return new(s.launchNotice(locale))
	}, func(a, b *launchNotice) bool {
		if a.key != b.key || a.message != b.message || !stringSlicesEqual(a.ahead, b.ahead) || len(a.baselines) != len(b.baselines) {
			return false
		}
		for i := range a.baselines {
			if a.baselines[i] != b.baselines[i] {
				return false
			}
		}
		return true
	})
	ui.DynamicOn(func() string { return notice.Get().key }, func(key string) {
		opts := surface.BannerOptions{Message: func() string { return notice.Get().message }}
		switch key {
		case "wb-launch-error-banner":
			opts.Tone, opts.Icon = wbBannerTone(surface.BannerDanger), icons.TriangleAlert
		case "wb-launch-unborn-note":
			opts.Borderless, opts.Icon = true, icons.Info
		case "wb-launch-autoclone-note":
			opts.Borderless, opts.Icon = true, icons.Globe
		case "wb-launch-drift-banner":
			opts.Tone = wbBannerTone(surface.BannerWarning)
			opts.Actions = func() { s.renderLaunchDriftActions(f, notice, locale, reduced) }
		default:
			return
		}
		surface.Banner(opts).Key(key)
	})
}

func (s *State) renderLaunchDriftActions(f *launchForm, notice ui.Reader[*launchNotice], locale string, reduced bool) {
	ns := &s.newSession
	ui.For(func() []string { return notice.Get().ahead }, stringKey, func(id string) {
		action := button.Button(wbText(locale, "切换到 "+id, "Switch to "+id), button.Options{
			Icon:  func() *ui.SVG { return nodeHostIcon(id) },
			Style: button.Style{Variant: button.Quiet, Size: button.Compact},
		}).Key("wb-launch-drift-switch-" + id)
		onLaunchClick(action, func() {
			if f.editable(s) && stringSliceContains(notice.Peek().ahead, id) {
				ns.nodeID = id
				s.onLaunchNodeChanged(locale)
				f.changed()
			}
		})
	})
	ui.Show(func() bool { return len(notice.Get().baselines) > 1 }, func() {
		base := f.selection(s, &ns.driftBaselineID)
		wbWithReduced(reduced, func() {
			picker.Select(base, func() []picker.SelectOption { return notice.Get().baselines }, picker.SelectOptions{
				Variant: picker.SelectMinimal, Placement: picker.SelectBelowEnd, PopupWidth: 260,
				Label: wbProp(locale, "拉取基准", "Launch baseline"),
				OnChange: func() {
					if f.editable(s) {
						ns.driftBaselineID = base.Peek()
						ns.newWorktreeBase = ns.driftBaselineID
						f.changed()
					}
				},
			}).Key("wb-launch-drift-baseline")
		})
	})
}
