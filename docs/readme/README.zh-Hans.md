<p align="center">
  <img src="../../internal/assets/runtime-icon.png" width="104" height="104" alt="Clash Moon 月亮猫" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  月亮猫 · 基于 <strong>Mihomo</strong> 的原生桌面代理客户端
</p>

<p align="center">
  <a href="../../README.md">English</a> · <strong>简体中文</strong> · <a href="./README.zh-Hant.md">繁體中文</a> · <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-10785F?labelColor=253D38" alt="Windows x64 / ARM64" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Linux-x64%20%7C%20ARM64-10785F?labelColor=253D38" alt="Linux x64 / ARM64" /></a>
  <a href="https://github.com/egoist/mygo"><img src="https://img.shields.io/badge/Go-MyGo-10785F?labelColor=253D38" alt="Go · MyGo" /></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-10785F?labelColor=253D38" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><strong>下载最新版</strong></a>
  &nbsp; · &nbsp; <a href="#功能亮点">功能亮点</a>
  &nbsp; · &nbsp; <a href="#平台支持">平台支持</a>
  &nbsp; · &nbsp; <a href="../../CHANGELOG.md">更新日志</a>
  &nbsp; · &nbsp; <a href="https://github.com/StinkyPeach/clash-moon/issues">问题反馈</a>
</p>

## 界面预览

| 概览 | 代理组 |
| :---: | :---: |
| [![概览页的实时速率、流量曲线和出口 IP 信息](../screenshots/overview.png)](../screenshots/overview.png) | [![代理组中按延迟排序的节点及当前选择](../screenshots/proxies.png)](../screenshots/proxies.png) |

## 功能亮点

- **代理与分流**　系统代理与 TUN 虚拟网卡，规则、全局、直连三种模式
- **订阅管理**　远程订阅、本地 YAML 拖放导入、批量更新
- **配置编辑**　内置 YAML 编辑器，支持 DNS 与域名嗅探独立覆写
- **节点管理**　分组并发测速、地区筛选、延迟排序
- **连接诊断**　按进程或域名筛选连接，查看命中规则、代理链路与实时日志
- **流量监控**　实时速率、历史流量曲线、累计流量与出口 IP
- **流量悬浮窗**　在桌面实时显示上传与下载速率，支持拖动定位
- **系统托盘**　后台常驻，快速切换订阅、节点与代理模式
- **多语言**　简体中文、繁體中文、English，可跟随系统语言

## 平台支持

- [x] Windows x64 (`amd64`) · ARM64 (`arm64`)
- [x] Linux x64 (`amd64` / `x86_64`) · ARM64 (`arm64` / `aarch64`)
- [ ] macOS

Linux 需要 GTK 4.14 或更高版本，请以普通桌面用户启动。GNOME 通过 GSettings 支持手动代理和 PAC。TUN 需要 `/dev/net/tun`、Polkit（`pkexec`）和 `setpriv`，仅为随包内核申请网络管理权限，保留系统 DNS 设置。开机启动目前仅支持 Windows。

Linux 使用系统原生托盘菜单。在启用 Ubuntu AppIndicators 的 GNOME 桌面上，单击或右击托盘图标打开菜单，双击显示主窗口。其他桌面环境的点击行为由面板决定。

## 下载与安装

在[发布页](https://github.com/StinkyPeach/clash-moon/releases/latest)选择与处理器架构匹配的版本。所有发行包均内置 Mihomo。

| 平台 | 发行包 | 安装方式 |
| --- | --- | --- |
| Windows | 安装版 · `clash-moon-setup-<version>-<arch>.exe` | 运行安装向导。 |
| Windows | 便携版 · `clash-moon-<version>-windows-<arch>-portable.zip` | 完整解压后运行 `clash-moon.exe`。 |
| Linux | `.deb` · `.rpm` | 使用系统包管理器安装和更新。 |
| Linux | `clash-moon-<version>-linux-<arch>.tar.gz` | 解压到可写目录，运行 `./clash-moon`。 |

Windows 和 Linux 均支持应用内更新与签名验证。DEB、RPM 版在安装前通过 Polkit 请求系统授权。

正式版只提示更新到更高的正式版。Alpha、Beta 和 RC 版也会接收更高版本的预发布更新。升级到正式版后，后续只接收正式版更新。

## 致谢

- [Mihomo](https://github.com/MetaCubeX/mihomo) — 代理内核，负责协议处理、规则分流与 DNS 解析。
- [MyGo](https://github.com/egoist/mygo) — Go 原生桌面应用框架，提供界面渲染、窗口管理与系统托盘支持。

## 许可

Clash Moon 采用 [GNU GPL v3.0](../../LICENSE) 开源许可证。

[第三方组件及许可声明](../../resources/THIRD-PARTY-NOTICES.txt)
