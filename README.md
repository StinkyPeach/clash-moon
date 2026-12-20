<p align="center">
  <img src="./internal/assets/runtime-icon.png" width="104" height="104" alt="Clash Moon" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  A native desktop proxy client powered by <strong>Mihomo</strong>
</p>

<p align="center">
  <strong>English</strong> · <a href="./docs/readme/README.zh-Hans.md">简体中文</a> · <a href="./docs/readme/README.zh-Hant.md">繁體中文</a> · <a href="./docs/readme/README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Windows-x64-10785F?labelColor=253D38" alt="Windows x64" /></a>
  <a href="https://github.com/egoist/mygo"><img src="https://img.shields.io/badge/Go-MyGo-10785F?labelColor=253D38" alt="Go · MyGo" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-10785F?labelColor=253D38" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><strong>Download latest release</strong></a>
  &nbsp; · &nbsp; <a href="#features">Features</a>
  &nbsp; · &nbsp; <a href="#platform-support">Platform support</a>
  &nbsp; · &nbsp; <a href="./CHANGELOG.md">Changelog</a>
  &nbsp; · &nbsp; <a href="https://github.com/StinkyPeach/clash-moon/issues">Report an issue</a>
</p>

## Screenshots

| Overview | Proxy groups |
| :---: | :---: |
| [![Live transfer rates, traffic history, and exit IP address](./docs/screenshots/overview.png)](./docs/screenshots/overview.png) | [![Proxies sorted by latency with the active proxy highlighted](./docs/screenshots/proxies.png)](./docs/screenshots/proxies.png) |

## Features

- **Routing** — Use the system proxy or a TUN interface in Rule, Global, or Direct mode.
- **Profiles** — Import subscriptions by URL, drag and drop local YAML files, and refresh subscriptions in bulk.
- **Configuration** — Edit YAML in the app and override DNS and domain sniffing settings independently.
- **Proxy groups** — Test latency in parallel, filter proxies by region, and sort by response time.
- **Connection diagnostics** — Filter by process or domain, inspect matched rules and proxy chains, and follow live logs.
- **Traffic monitoring** — Track current speeds, traffic history, transfer totals, and your exit IP address.
- **Floating speed meter** — Monitor upload and download speeds in a movable desktop widget.
- **System tray** — Switch profiles, proxies, and routing modes while Clash Moon runs in the background.
- **Interface languages** — Choose English, Simplified Chinese, or Traditional Chinese, or follow the system language.

## Platform support

- [x] Windows x64
- [ ] Linux
- [ ] macOS

## Download and installation

Both packages in the [latest Windows x64 release](https://github.com/StinkyPeach/clash-moon/releases/latest) include Mihomo.

| Package | Filename | Installation |
| --- | --- | --- |
| **Installer** | `clash-moon-setup-*-amd64.exe` | Run the setup wizard. |
| **Portable** | `clash-moon-*-windows-amd64-portable.zip` | Extract the entire archive and run `clash-moon.exe`. |

Both packages support in-app update checks, background downloads, and signature verification. Clash Moon asks for confirmation before installing an update and restarting.

## Acknowledgments

- [Mihomo](https://github.com/MetaCubeX/mihomo) — The proxy core that handles network protocols, rule-based routing, and DNS resolution.
- [MyGo](https://github.com/egoist/mygo) — The native Go desktop framework that powers the interface, windows, and system tray.

## License

Clash Moon is licensed under the [GNU GPL v3.0](./LICENSE).

[Third-party notices and licenses](./resources/THIRD-PARTY-NOTICES.txt)
