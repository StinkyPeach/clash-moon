<p align="center">
  <img src="./resources/icon.png" width="104" height="104" alt="Clash Moon" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  A native desktop proxy client powered by <strong>Mihomo</strong>
</p>

<p align="center">
  <strong>English</strong> · <a href="./docs/readme/README.zh-Hans.md">简体中文</a> · <a href="./docs/readme/README.zh-Hant.md">繁體中文</a> · <a href="./docs/readme/README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-10785F?labelColor=253D38" alt="Windows x64 / ARM64" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Linux-x64%20%7C%20ARM64-10785F?labelColor=253D38" alt="Linux x64 / ARM64" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/macOS%2013.0%2B-Intel%20%7C%20Apple%20Silicon-10785F?labelColor=253D38" alt="macOS 13.0+ Intel / Apple Silicon" /></a>
  <a href="https://github.com/egoist/mygo"><img src="https://img.shields.io/badge/build%20with-Go%20%2B%20MyGo-00ADD8" alt="build with Go+MyGo" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-00ADD8" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/clash-moon"><img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo" /></a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./docs/readme/download-windows.svg" width="208" height="56" alt="Download Clash Moon for Windows · x64 · ARM64 · EXE / ZIP" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./docs/readme/download-linux.svg" width="208" height="56" alt="Download Clash Moon for Linux · x64 · ARM64 · DEB / RPM" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./docs/readme/download-macos.svg" width="208" height="56" alt="Download Clash Moon for macOS · Apple Silicon · Intel" /></a>
</p>

<p align="center">
  <a href="#features">Features</a>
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

| Platform | Development status | x64 | ARM64 | Packages | Notes |
| :--- | :---: | :---: | :---: | :--- | :--- |
| **Windows** | 🟢 Complete | ✅ | ✅ | Installer (`.exe`) · Portable (`.zip`) | — |
| **Linux** | 🟢 Complete | ✅ | ✅ | `.deb` · `.rpm` · `.tar.gz` | — |
| **macOS** | 🟡 Preview | ✅ | ✅ | `.dmg` | macOS 13.0 or later |

> **Package labels**　x64 → `amd64` / `x86_64`　·　ARM64 → `arm64` / `aarch64`

## Download and installation

Download the [release](https://github.com/StinkyPeach/clash-moon/releases/latest) for your CPU. All packages include Mihomo.

| Platform | Package | Installation |
| --- | --- | --- |
| Windows | Installer · `clash-moon-setup-<version>-<arch>.exe` | Run the setup wizard. |
| Windows | Portable · `clash-moon-<version>-windows-<arch>-portable.zip` | Extract the ZIP and run `clash-moon.exe`. |
| Linux | `.deb` · `.rpm` | Install and update with your package manager. |
| Linux | `clash-moon-<version>-linux-<arch>.tar.gz` | Extract into a writable directory and run `./clash-moon`. |
| macOS| `clash-moon-<version>-<arch>.dmg` | Open the DMG and drag `clash-moon.app` to Applications. |

Windows, Linux and macOS builds support signed in-app updates. DEB and RPM installations request system authorization through Polkit before installing the verified package.

Stable builds receive newer stable releases only. Alpha, beta and RC builds also receive newer prereleases. Once you install a stable release, updates follow the stable channel.

## Acknowledgments

- [Mihomo](https://github.com/MetaCubeX/mihomo) — The proxy core that handles network protocols, rule-based routing, and DNS resolution.
- [MyGo](https://github.com/egoist/mygo) — The native Go desktop framework that powers the interface, windows, and system tray.

## License

Clash Moon is licensed under the [GNU GPL v3.0](./LICENSE).

[Third-party notices and licenses](./resources/THIRD-PARTY-NOTICES.txt)
