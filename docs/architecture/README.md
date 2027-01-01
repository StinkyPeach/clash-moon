# Clash Moon 工程结构

根入口 [main.go](../../main.go) 调用 [app.Run](../../internal/app/app.go)。应用使用一个 Go 模块，MyGo 库和工具版本都由根目录的 `go.mod` 固定。构建工具位于 `cmd`，应用代码集中在 `internal` 下。

## 按功能查找代码

| 功能 | 位置 |
| --- | --- |
| 启动、单实例、主窗口、提权交接、退出 | [app/app.go](../../internal/app/app.go) |
| 托盘、悬浮窗与网速动画 | [app/tray.go](../../internal/app/tray.go)、[app/floating.go](../../internal/app/floating.go) |
| 页面分派、标题栏、底栏、侧栏 | [pages/layout.go](../../internal/pages/layout.go)、[pages/sidebar.go](../../internal/pages/sidebar.go) |
| 概览、出口 IP、流量图 | [pages/overview.go](../../internal/pages/overview.go)、[pages/chart.go](../../internal/pages/chart.go) |
| 订阅导入、拖放、更新、YAML 编辑器 | [pages/subscriptions.go](../../internal/pages/subscriptions.go) |
| 代理组、排序、测速 | [pages/proxies.go](../../internal/pages/proxies.go) |
| 分流、连接、日志 | [rules.go](../../internal/pages/rules.go)、[connections.go](../../internal/pages/connections.go)、[logs.go](../../internal/pages/logs.go) |
| 应用和内核设置、网络接入、系统代理、TUN、DNS 与嗅探 | [settings.go](../../internal/pages/settings.go)、[network.go](../../internal/pages/network.go)、[overrides.go](../../internal/pages/overrides.go) |
| 原生控件、弹窗、菜单与主题 | [ui](../../internal/ui)，调用处使用别名 `widgets` 区分 MyGo 的 `ui` |
| 内核启动、控制接口、路由、流量和更新 | [core](../../internal/core) |
| 随包内核版本、发行包及校验值 | [kernel](../../internal/kernel)、[bundle-core](../../cmd/bundle-core) |
| 配置模型、表单校验、订阅处理、SQLite 与 YAML | [config](../../internal/config) |
| 系统代理、管理员重启、开机启动、进程管理与文件保护 | [platform](../../internal/platform) |
| 界面语言、字体、SVG 与图标表 | [locales](../../locales)、[assets](../../internal/assets) |
| 应用图标和托盘图标 | [resources](../../resources) |

## 窗口与页面

每个主窗口的 `app.Host` 持有一份 [pages.State](../../internal/pages/state.go)。页面切换只更新导航和相关交互状态。各页的 `render…` 方法在同一包内共享设置草稿、弹窗和异步操作。增加页面时，在 `pages` 下按功能命名文件，并在 `layout.go` 中注册分派。

MyGo 在 UI 线程构建界面。后台任务通过 `Window.Update` 发布结果。[actions.go](../../internal/pages/actions.go) 中的轮询版本号和概览查询序号用于忽略过期结果。界面使用 MyGo 1.0 的保留模式。窗口创建时挂载视图，页面结构、实时采样、输入草稿和筛选结果通过信号触发更新。虚拟列表通过 `TrackScroll` 保存滚动位置，组件卸载时通过 `ui.OnCleanup` 释放引用。页面通过回调通知宿主同步桌面窗口和语言。

## 订阅和持久化

界面调用 [core.Engine.Refresh](../../internal/core/subscriptions.go)。[subscription.go](../../internal/config/subscription.go) 负责下载和响应头解析，[nodes.go](../../internal/config/nodes.go) 处理节点名称和引用。[mihomo.go](../../internal/config/mihomo.go) 生成内核配置，[process.go](../../internal/core/process.go) 调用 Mihomo 校验临时文件。提交前引擎会再次核对原订阅，避免覆盖下载期间的修改。

[engine.go](../../internal/core/engine.go) 协调运行中的进程、配置生效、保存与失败回滚。[storage.go](../../internal/config/storage.go) 与 [profiles.go](../../internal/config/profiles.go) 管理工作区、订阅文件、SQLite 及旧版本迁移。系统代理只接收 `platform.ProxyOptions`，平台包无需读取整个工作区。内核、配置和平台包都不依赖 GUI。

## 语言资源

[mygo.json](../../mygo.json) 指定 [locales](../../locales) 为消息目录，源语言为 `zh-Hans`。MyGo 生成的 [catalog_gen.go](../../locales/catalog_gen.go) 嵌入消息、注册语言和框架控件译文，并提供带类型的消息函数。

[preferences.go](../../internal/pages/preferences.go) 将保存的语言选项交给 `App.SetLocale`。跟随系统时传入空字符串。界面按当前窗口的 `c.Locale()` 获取文案，语言变化后单独刷新悬浮窗标题。[options.go](../../internal/ui/options.go) 把已有选项值映射到消息方法，保留控件标识和工作区原值。[status.go](../../internal/pages/status.go) 识别应用产生的状态和错误，并把参数交给生成的函数。外部诊断、节点名和订阅名保留原文。

## 构建与资源

根配置中的 `name` 和 `slug` 均为 `clash-moon`。Linux 桌面条目和可执行文件沿用这个名称，Windows 和 macOS 的显示名为 `Clash Moon`。

本地和发布工作流均使用 MyGo 直接打包。以 Linux 为例，已准备好对应架构的 Mihomo 时可跳过第一步。

```sh
go run ./cmd/bundle-core -platform linux
go tool mygo build -platform linux/amd64,linux/arm64 -o build/release
```

单架构可指定 `-platform linux/amd64` 或 `-platform linux/arm64`。正式发行使用对应系统的构建机，确保文件执行权限及平台签名正确。

### 随包内核

在仓库根目录运行 `go run ./cmd/bundle-core`，默认下载当前系统的 amd64 和 arm64 两个架构。每个目标在[清单](../../internal/kernel/manifests/mihomo.json)中独立锁定版本、发行包名称和 SHA-256。省略 `-kernel-version` 时，按各自的锁定版本准备资源，不改写清单。

| `-platform` | 下载范围 |
| --- | --- |
| 省略 | 当前系统的 amd64、arm64 |
| `windows`、`darwin` 或 `linux` | 指定系统的 amd64、arm64 |
| `linux/amd64`、`windows/386` 等 | 仅指定架构 |
| `all` | 清单中的全部目标，包含 Windows 386 |

```sh
# 将当前系统的两个架构更新到最新正式版
go run ./cmd/bundle-core -kernel-version latest

# 仅更新 Linux amd64
go run ./cmd/bundle-core -platform linux/amd64 -kernel-version v1.19.34

# 将所有目标统一到同一发行版本
go run ./cmd/bundle-core -platform all -kernel-version latest
git diff -- internal/kernel/manifests/mihomo.json
```

指定 `-kernel-version` 时，工具只更新所选目标的清单条目和 `resources/<系统>-<架构>/mihomo/` 下的内核、许可证及来源说明。所有选中目标通过校验后才替换资源，最后写入清单。更新成功即可打包，无需再下载一次。只提交清单，生成的资源由发布工作流按清单下载。Linux TUN 使用编译时嵌入的对应架构的可执行文件 SHA-256。

如果下载期间清单发生变化，工具会在替换资源前停止，保留已有文件和清单中的修改。

每次只打包一个内核，`-kernel` 默认为 `mihomo`，目前仅支持 Mihomo。`-platform all` 会为所选内核下载清单中的全部平台。`-kernel`、`-platform` 和 `-kernel-version` 都可以省略，显式传入空字符串会报错。

### 应用资源

- 应用和托盘图标统一放在 [resources](../../resources)。更换 1024 × 1024 的 `icon.png` 时，同步更新带留白的 macOS 图标 `darwin/icon.icns` 和 128 × 128 的运行图标 `runtime-icon.png`。
- [resources 包](../../resources/icons.go) 通过 `go:embed` 嵌入运行图标和当前平台的三枚托盘图标。Windows 和 Linux 使用 `tray.png`、`tray-proxy.png` 和 `tray-tun.png`，macOS 使用 `darwin/tray-macos*.png` 单色模板，由系统着色。[图标选择逻辑](../../internal/assets/tray.go) 由托盘、悬浮窗和设置页预览共用。悬浮窗按已保存的模式更新，即使网速为零或托盘隐藏也会切换。系统代理与 TUN 同时开启时沿用 TUN 图标，包括自定义图标，单独设置的双开图标优先。自定义图标保留原色。
- MyGo 通过 `icon` 和 `macos.icon` 读取打包图标。`resources/darwin/` 下的资源仅随 macOS 应用分发。许可文件和对应平台的 Mihomo 随应用分发。开发缓存位于 `.mygo`，构建输出位于 `build`。
