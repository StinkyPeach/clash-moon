<p align="center">
  <img src="../../resources/icon.png" width="104" height="104" alt="Clash Moon 月亮貓" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  月亮貓 · 以 <strong>Mihomo</strong> 為核心的原生桌面代理用戶端
</p>

<p align="center">
  <a href="../../README.md">English</a> · <a href="./README.zh-Hans.md">简体中文</a> · <strong>繁體中文</strong> · <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-10785F?labelColor=253D38" alt="Windows x64 / ARM64" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Linux-x64%20%7C%20ARM64-10785F?labelColor=253D38" alt="Linux x64 / ARM64" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/macOS%2013.0%2B-Intel%20%7C%20Apple%20Silicon-10785F?labelColor=253D38" alt="macOS 13.0+ Intel / Apple Silicon" /></a>
  <a href="https://github.com/egoist/mygo"><img src="https://img.shields.io/badge/build%20with-Go%20%2B%20MyGo-00ADD8" alt="build with Go+MyGo" /></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-00ADD8" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/clash-moon"><img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo" /></a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./download-windows.svg" width="208" height="56" alt="下載 Windows 版 Clash Moon · x64 · ARM64 · EXE / ZIP" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./download-linux.svg" width="208" height="56" alt="下載 Linux 版 Clash Moon · x64 · ARM64 · DEB / RPM" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./download-macos.svg" width="208" height="56" alt="下載 macOS 版 Clash Moon · Apple Silicon · Intel" /></a>
</p>

<p align="center">
  <a href="#功能亮點">功能亮點</a>
  &nbsp; · &nbsp; <a href="#平台支援">平台支援</a>
  &nbsp; · &nbsp; <a href="../../CHANGELOG.md">更新日誌</a>
  &nbsp; · &nbsp; <a href="https://github.com/StinkyPeach/clash-moon/issues">回報問題</a>
</p>

## 介面預覽

| 概覽 | 代理群組 |
| :---: | :---: |
| [![概覽頁的即時速率、流量曲線與出口 IP 資訊](../screenshots/overview.png)](../screenshots/overview.png) | [![依延遲排序的代理節點與目前選取的節點](../screenshots/proxies.png)](../screenshots/proxies.png) |

## 功能亮點

- **代理與分流**　系統代理與 TUN 虛擬網卡，提供規則、全域、直連三種模式
- **訂閱管理**　遠端訂閱、拖放匯入本機 YAML 檔案、批次更新
- **設定編輯**　內建 YAML 編輯器，DNS 與網域嗅探設定可分別覆寫
- **節點管理**　依群組並行測試延遲、依地區篩選、依延遲排序
- **連線診斷**　依程序或網域篩選連線，檢視命中規則、代理鏈與即時日誌
- **流量監控**　即時速率、歷史流量曲線、累計流量與出口 IP
- **流量浮動視窗**　在桌面即時顯示上傳與下載速率，可拖曳調整位置
- **系統匣**　常駐背景，快速切換訂閱、節點與代理模式
- **介面語言**　簡體中文、繁體中文、英文，可跟隨系統語言

## 平台支援

| 平台 | 開發狀態 | x64 | ARM64 | 發行套件 | 備註 |
| :--- | :---: | :---: | :---: | :--- | :--- |
| **Windows** | 🟢 已完成 | ✅ | ✅ | 安裝版（`.exe`） · 免安裝版（`.zip`） | — |
| **Linux** | 🟢 已完成 | ✅ | ✅ | `.deb` · `.rpm` · `.tar.gz` | — |
| **macOS** | 🟡 預覽版 | ✅ | ✅ | `.dmg` | macOS 13.0 或更新版本 |

> **架構標示**　x64 → `amd64` / `x86_64`　·　ARM64 → `arm64` / `aarch64`

## 下載與安裝

在[發行頁面](https://github.com/StinkyPeach/clash-moon/releases/latest)選擇符合處理器架構的版本。所有發行套件皆內建 Mihomo。

| 平台 | 套件 | 安裝方式 |
| --- | --- | --- |
| Windows | 安裝版 · `clash-moon-setup-<version>-<arch>.exe` | 執行安裝精靈。 |
| Windows | 免安裝版 · `clash-moon-<version>-windows-<arch>-portable.zip` | 完整解壓縮後執行 `clash-moon.exe`。 |
| Linux | `.deb` · `.rpm` | 使用系統套件管理員安裝及更新。 |
| Linux | `clash-moon-<version>-linux-<arch>.tar.gz` | 解壓縮至可寫入的目錄，執行 `./clash-moon`。 |
| macOS | `clash-moon-<version>-<arch>.dmg` | 打開磁碟映像檔，將 `clash-moon.app` 拖入「應用程式」。 |

Windows、Linux 和 macOS 均支援應用程式內更新與簽章驗證。DEB 和 RPM 版會在安裝前透過 Polkit 要求系統授權。

正式版只會提示更新至較新的正式版。Alpha、Beta 和 RC 版也會接收較新的預發行版本。升級至正式版後，後續只接收正式版更新。

## 致謝

- [Mihomo](https://github.com/MetaCubeX/mihomo) — 代理核心，負責通訊協定處理、規則分流與 DNS 解析。
- [MyGo](https://github.com/egoist/mygo) — Go 原生桌面應用程式框架，提供介面繪製、視窗管理與系統匣支援。

## 授權條款

Clash Moon 採用 [GNU GPL v3.0](../../LICENSE) 授權條款。

[第三方元件與授權聲明](../../resources/THIRD-PARTY-NOTICES.txt)
