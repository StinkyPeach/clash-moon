# AGENTS.md

Clash Moon 是基于 MyGo 原生 UI 和 Mihomo 的桌面代理客户端，支持 Windows、Linux 和 macOS。

## 代码入口

先看[工程结构](docs/architecture/README.md)。从 `main.go` 进入 `internal/app`，这里管理窗口、托盘、悬浮窗和应用更新。

- `internal/pages` 管理页面和交互，共用组件放在 `internal/ui`，资源放在 `internal/assets`。
- `internal/core` 管理 Mihomo 和订阅。配置生效、保存与回滚从 `Engine.commit` 看起，配置生成和持久化在 `internal/config`。
- `internal/platform` 处理系统代理、TUN 和权限。平台差异放在对应的 `_windows.go`、`_linux.go` 或 `_darwin.go` 中。

## 本地开发

- 在仓库根目录运行 `go tool mygo dev`。缺少 Mihomo 时先运行 `go run ./cmd/bundle-core`。
- 测试优先用模拟节点和空闲端口。修改系统代理、路由或 DNS 前记录原值，测试后恢复。
- 样例、日志和截图须脱敏。不要提交真实订阅、凭据、私钥、用户数据或构建产物。
