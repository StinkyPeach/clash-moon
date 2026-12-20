<p align="center">
  <img src="../../internal/assets/runtime-icon.png" width="104" height="104" alt="Clash Moon 月亮貓" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  月亮貓 · 以 <strong>Mihomo</strong> 為核心的原生桌面代理用戶端
</p>

<p align="center">
  <a href="../../README.md">English</a> · <a href="./README.zh-Hans.md">简体中文</a> · <strong>繁體中文</strong> · <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Windows-x64-10785F?labelColor=253D38" alt="Windows x64" /></a>
  <a href="https://github.com/egoist/mygo"><img src="https://img.shields.io/badge/Go-MyGo-10785F?labelColor=253D38" alt="Go · MyGo" /></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-10785F?labelColor=253D38" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><strong>下載最新版</strong></a>
  &nbsp; · &nbsp; <a href="#功能亮點">功能亮點</a>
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

- [x] Windows x64
- [ ] Linux
- [ ] macOS

## 下載與安裝

[Windows x64 最新版](https://github.com/StinkyPeach/clash-moon/releases/latest) 提供安裝版與免安裝版，兩者皆內建 Mihomo。

| 版本 | 檔案名稱 | 安裝方式 |
| --- | --- | --- |
| **安裝版** | `clash-moon-setup-*-amd64.exe` | 執行安裝精靈 |
| **免安裝版** | `clash-moon-*-windows-amd64-portable.zip` | 完整解壓縮後執行 `clash-moon.exe` |

兩種版本皆支援在應用程式內檢查更新、背景下載與簽章驗證。安裝更新前會提示確認是否重新啟動。

## 致謝

- [Mihomo](https://github.com/MetaCubeX/mihomo) — 代理核心，負責通訊協定處理、規則分流與 DNS 解析。
- [MyGo](https://github.com/egoist/mygo) — Go 原生桌面應用程式框架，提供介面繪製、視窗管理與系統匣支援。

## 授權條款

Clash Moon 採用 [GNU GPL v3.0](../../LICENSE) 授權條款。

[第三方元件與授權聲明](../../resources/THIRD-PARTY-NOTICES.txt)
