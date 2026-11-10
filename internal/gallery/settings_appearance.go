package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strconv"
	"strings"
)

type settingsAppearanceDemo struct {
	Style, PreviewAppearance *mila.Appearance
	Adopted, PopOpen         bool
	SystemKnown, SystemDark  bool
	Preview                  *mila.GitDiffState
	Host                     settingsGeneralHost
	Model                    mila.AppearanceSettingsState
}

func newSettingsAppearanceDemo() *settingsAppearanceDemo {
	d := &settingsAppearanceDemo{}
	settingsGeneralInit(&d.Host, &d.Model.Theme, "d.Model.Theme", "深色", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Contrast, "d.Model.Contrast", "标准", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Transparency, "d.Model.Transparency", "100", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.DiffColors, "d.Model.DiffColors", "标准", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Labels, "d.Model.Labels", "仅图标", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Width, "d.Model.Width", "标准", "后台共享阅读宽度")
	settingsGeneralInit(&d.Host, &d.Model.Duration, "d.Model.Duration", "180", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.FollowSystem, "d.Model.FollowSystem", false, "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.ChildUnread, "d.Model.ChildUnread", false, "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Interface.Mode, "d.Model.Interface.Mode", "Mila默认", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Interface.Custom, "d.Model.Interface.Custom", "", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Interface.Size, "d.Model.Interface.Size", "14", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Mono.Mode, "d.Model.Mono.Mode", "系统字体", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Mono.Custom, "d.Model.Mono.Custom", "", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Mono.Size, "d.Model.Mono.Size", "13", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Input.Mode, "d.Model.Input.Mode", "继承基础字体", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Input.Custom, "d.Model.Input.Custom", "", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Input.Size, "d.Model.Input.Size", "14", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Code.Mode, "d.Model.Code.Mode", "继承基础字体", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Code.Custom, "d.Model.Code.Custom", "", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Code.Size, "d.Model.Code.Size", "13", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Terminal.Mode, "d.Model.Terminal.Mode", "继承基础字体", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Terminal.Custom, "d.Model.Terminal.Custom", "", "本设备外观偏好")
	settingsGeneralInit(&d.Host, &d.Model.Terminal.Size, "d.Model.Terminal.Size", "13", "本设备外观偏好")

	ref := mila.RepositoryRef{Server: "synthetic", Session: "appearance-preview", Root: "/sample", Window: "appearance", Source: "fixture", Version: "1"}
	d.Preview = mila.NewGitDiff(ref, mila.GitUncommitted, "")
	d.Preview.SetFiles([]mila.GitFile{{ID: "sample", Path: "sample.go", Status: "合成差异"}})
	r, _ := d.Preview.Begin("sample", false)
	d.Preview.Apply(r, mila.GitDiffBody{Observation: mila.GitObservation{State: "ready", Detail: "合成外观预览", Complete: true}, Kind: "text", Language: "go", Old: "package sample\n// old\n", New: "package sample\n// 新内容\n"}, "")
	d.Host.Adopt = d.adopt
	return d
}
func (d *settingsAppearanceDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsAppearanceDemo) content(c *ui.Context) {

	mila.AppearanceSettings(c, &d.Model, d.Host.options(c), []string{"Mila默认", "系统字体", "浏览器字体"})
	d.Host.test(c, func() {
		mila.SettingsGroup(c, "本窗口实际采用", "只有原号保存确认后采用；系统事实未知时保留原外观。浮层只改变背景透明度，文字保持不透明。", func() {
			if d.Adopted {
				ui.Text(c, "本展厅已采用已确认外观")
			} else {
				ui.Text(c, "当前沿展厅主题；偏好尚未确认采用")
			}
			a := d.PreviewAppearance
			anchor := mila.StyleButton(c, ui.Button(c, "查看真实浮层"), mila.ButtonStyle{}).OnClick(func() { d.PopOpen = !d.PopOpen })
			mila.Popover(c, anchor, &d.PopOpen, func() {
				ui.Text(c, "原生浮层 · 文字保持可读").Selectable()
				mila.StyleButton(c, ui.Button(c, "普通操作"), mila.ButtonStyle{})
			}, a)
			mila.GitDiff(c, d.Preview, mila.GitDiffOptions{Height: 200, Appearance: a})
		})
		d.Host.receipts(c)
	})
}

func (d *settingsAppearanceDemo) adopt(change mila.PreferenceChange) {
	switch change.Field {
	case "d.Model.Theme", "d.Model.Contrast", "d.Model.Transparency", "d.Model.DiffColors", "d.Model.FollowSystem":
	default:
		if !strings.HasPrefix(change.Field, "d.Model.Interface.") {
			return
		}
	}
	mode := mila.AppearanceDark
	switch d.Model.Theme.Stored {
	case "浅色":
		mode = mila.AppearanceLight
	case "纯黑":
		mode = mila.AppearanceBlack
	}
	if d.Model.FollowSystem.Stored {
		if !d.SystemKnown {
			d.Host.LastAction = "系统外观未知；保存成功但保留已采用外观"
			return
		}
		if d.SystemDark {
			mode = mila.AppearanceDark
		} else {
			mode = mila.AppearanceLight
		}
	}
	opacity, e := strconv.Atoi(d.Model.Transparency.Stored)
	if e != nil {
		opacity = 100
	}
	d.Style = mila.NewAppearance(mila.AppearanceOptions{Mode: mode, HighContrast: d.Model.Contrast.Stored == "高", OverlayOpacity: float32(opacity) / 100, HighContrastDiff: d.Model.DiffColors.Stored == "高"})
	if d.Model.Interface.Mode.Stored == "自定义" {
		d.Style.Theme.Font = d.Model.Interface.Custom.Stored
	}
	if n, err := strconv.Atoi(d.Model.Interface.Size.Stored); err == nil && n >= 12 && n <= 22 {
		d.Style.Theme.FontSize = float32(n)
	}
	d.Adopted = true
	d.Host.LastAction = "已在本窗口采用Mila统一Theme/浮层/原生diff；持久化回执为合成"
}
