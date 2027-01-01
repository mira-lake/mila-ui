<p>
  <a href="https://withmila.dev/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.webp">
      <source media="(prefers-color-scheme: light)" srcset=".github/assets/banner-light.webp">
      <img alt="Mila UI — It’s the little things." src=".github/assets/banner-light.webp">
    </picture>
  </a>
</p>

# Mila UI

面向桌面应用和 AI 工作台的 Go UI 组件库，基于 [MyGo](https://github.com/egoist/mygo) 构建。

MyGo 是一套用 Go 写桌面应用的工具集，负责窗口、布局和原生 GPU 绘制；Mila UI 在它上面提供现成的组件，从按钮、表格到 AI 输入框和工作台面板。

不用装任何东西，直接在浏览器里就能打开交互展厅：[https://ui.withmila.dev/](https://ui.withmila.dev/) · 25 秒核心演示视频见 [v0.2.0 发布页](https://github.com/mira-lake/mila-ui/releases/tag/v0.2.0)。

**[English](README.md)** · **[官网](https://withmila.dev/)** · [英文文档](docs/README.md) · [更新日志](CHANGELOG.md)

## 先跑起来看看

Linux 上运行原生窗口需要 **GTK 4.14 及以上**（Debian/Ubuntu 装 `libgtk-4-1`，Fedora/Arch Linux 装 `gtk4`）。

首次构建需要下载 Go 依赖。工作台启动后，脚本模拟的回复和工具调用可离线运行，无需 API Key。

```sh
git clone https://github.com/mira-lake/mila-ui.git
cd mila-ui
CGO_ENABLED=0 go run ./examples/apps/workbench
```

## 装进自己的项目

需要 Go 1.27.3 及以上版本：

```sh
go get github.com/mira-lake/mila-ui@latest
```

在项目目录运行 `doctor` 检查环境（可选）。

```sh
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.17 doctor
```

Linux 原生界面只需 `go` 和 `gtk`，不用 Web 视图就可忽略 `webkit`。GTK 装在非系统路径时，`doctor` 可能误报缺失，以工作台示例能否打开窗口为准。最小可运行示例代码见英文首页的 [Quick Start](README.md#quick-start)。

## 适合谁，暂不适合谁

**适合**

- 用 Go 和 MyGo 做桌面工具、开发者应用或 AI 工作台的团队。
- 想把状态留在自己代码里，又希望键盘操作和读屏信息现成可用的项目。
- 既需要常见基础控件（`ui/*`），也需要 AI 工作台组件（`x/*`）的应用。

**目前不适合**

- 现在就要求接口完全稳定的项目：Mila UI 仍在 1.0 之前，`ui/*` 接口还会调整，`x/*` 属于实验包（见 [`x/README.md`](x/README.md)）。
- 必须支持浏览器读屏的网页应用：Web 版画在 `<canvas>` 上，浏览器读屏支持有限（见 [Web accessibility support](docs/architecture/publish-web.md#web-accessibility-support)）。
- 不打算使用 Go 和 MyGo 的项目。

Mila UI 随 Mila Code 一起成长，那是我们正在用它做的编码工作台。

| Mila UI | MyGo | Go |
| --- | --- | --- |
| `v0.2.0` | `v1.0.0-beta.17` | `1.27.3+` |

## 更多文档

其余说明统一维护在英文文档中：

- [AI Agent Skill 与本地 MCP](README.md#ai-agents-skill--local-mcp)：把 Skill 装进外部项目，或在项目目录免克隆直接运行只读 MCP。
- [数据边界](README.md#data-boundaries)：组件会触碰哪些本机能力（拖入文件、剪贴板、打开链接），哪些完全归应用。
- [组件包列表](README.md#public-component-packages-ui)：91 个 `ui/*` 包和 25 个实验性 `x/*` 包，含[计划评审](docs/components/plan-review.md)。
- [任务清单](docs/components/task-checklist.md)的状态只读。要让用户勾选任务，用 [Checkbox](docs/components/checkbox.md)。
- [体积与规模](docs/overview.md)：包数量、Wasm 与原生二进制体积、测试与基准。
- [完整文档索引](docs/README.md) 与 [更新日志](CHANGELOG.md)。

## 许可

Mila UI 基于 [MIT License](LICENSE) 开源；依赖、分发资源与改编材料的来源见 [licenses/README.md](licenses/README.md)。

---

基于 [MyGo](https://github.com/egoist/mygo) 构建，感谢 MyGo 项目。
