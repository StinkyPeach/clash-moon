<h1 align="center">
  <img src="./internal/assets/runtime-icon.png" width="112" height="112" alt="薄荷绿背景下的月亮猫" />
  <br />
  Clash Moon
</h1>

<p align="center">
  基于 <a href="https://github.com/MetaCubeX/mihomo">Mihomo</a> 的桌面代理客户端
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases">下载发布版</a>
  · <a href="./CHANGELOG.md">更新日志</a>
  · <a href="https://github.com/StinkyPeach/clash-moon/issues">反馈问题</a>
</p>

Clash Moon（月亮猫）使用 Go 和 [MyGo](https://github.com/egoist/mygo) 构建原生桌面界面。你可以在主窗口管理订阅、测试节点延迟、查看每条连接命中的规则，也可以直接从系统托盘切换节点和代理模式。

## 界面预览

| 概览 | 代理组 |
| :---: | :---: |
| [![概览页的实时速率、流量曲线和出口 IP 信息](./docs/screenshots/overview.png)](./docs/screenshots/overview.png) | [![代理组中按延迟排序的节点及当前选择](./docs/screenshots/proxies.png)](./docs/screenshots/proxies.png) |

## 功能亮点

- **订阅管理**　通过链接导入订阅，或直接拖入本地 YAML 文件。
- **节点选择**　按代理组批量测速，按地区筛选节点，按延迟或名称排序。
- **代理与分流**　支持系统代理和 TUN 虚拟网卡，可在规则、全局、直连三种模式间切换，单独启用或停用分流规则。
- **流量与连接**　在概览中查看实时网速、历史流量和出口 IP。
- **配置编辑**　内置 YAML 编辑器，支持语法高亮、折叠和查找。可单独配置 DNS 与流量嗅探覆写。
- **托盘与悬浮窗**　右键点击托盘中的月亮猫即可切换订阅、测速或开关代理。

界面支持简体中文、繁體中文和 English，也可跟随系统语言。

## 下载

Clash Moon 通过 [GitHub Releases](https://github.com/StinkyPeach/clash-moon/releases) 发布，分为**安装版（EXE）**和**便携版（ZIP）**。两者均内置 Mihomo 内核，支持检查新版本、后台下载和签名验证，安装前会提示你确认重启。

## 致谢

感谢 [Mihomo](https://github.com/MetaCubeX/mihomo) 和 [MyGo](https://github.com/egoist/mygo) 提供代理内核与原生界面框架。

[第三方组件及许可声明](./resources/THIRD-PARTY-NOTICES.txt)
