<p align="center">
  <img src="../../resources/icon.png" width="104" height="104" alt="Clash Moon" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  <strong>Mihomo</strong> を搭載したネイティブのデスクトップ向けプロキシクライアント
</p>

<p align="center">
  <a href="../../README.md">English</a> · <a href="./README.zh-Hans.md">简体中文</a> · <a href="./README.zh-Hant.md">繁體中文</a> · <strong>日本語</strong>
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
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./download-windows.svg" width="208" height="56" alt="Windows 版 Clash Moon をダウンロード · x64 · ARM64 · EXE / ZIP" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./download-linux.svg" width="208" height="56" alt="Linux 版 Clash Moon をダウンロード · x64 · ARM64 · DEB / RPM" /></a>
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="./download-macos.svg" width="208" height="56" alt="macOS 版 Clash Moon をダウンロード · Apple Silicon · Intel" /></a>
</p>

<p align="center">
  <a href="#主な機能">主な機能</a>
  &nbsp; · &nbsp; <a href="#対応環境">対応環境</a>
  &nbsp; · &nbsp; <a href="../../CHANGELOG.md">変更履歴</a>
  &nbsp; · &nbsp; <a href="https://github.com/StinkyPeach/clash-moon/issues">問題を報告</a>
</p>

## スクリーンショット

| 概要 | プロキシグループ |
| :---: | :---: |
| [![現在の通信速度、通信量の推移、出口 IP アドレス](../screenshots/overview.png)](../screenshots/overview.png) | [![遅延順に並んだプロキシと選択中のノード](../screenshots/proxies.png)](../screenshots/proxies.png) |

## 主な機能

- **プロキシとルーティング**　システムプロキシと TUN 仮想アダプターに対応。ルール・グローバル・直接接続の 3 モードを切り替え
- **サブスクリプション管理**　URL からの登録、ローカル YAML ファイルのドラッグ＆ドロップ、サブスクリプションの一括更新
- **設定編集**　YAML エディターを内蔵。DNS とドメインスニッフィングの設定を個別に上書き可能
- **ノード管理**　グループ単位での遅延の並列測定、地域別の絞り込み、遅延順の並べ替え
- **接続診断**　プロセスやドメインで接続を絞り込み、適用されたルール、プロキシ経路、リアルタイムログを確認
- **通信モニター**　現在の通信速度、通信履歴、累積通信量、出口 IP アドレスを表示
- **フローティングウィンドウ**　アップロードとダウンロードの速度をデスクトップに常時表示。ドラッグで移動可能
- **システムトレイ**　バックグラウンドで動作し、トレイからサブスクリプション、ノード、プロキシモードを切り替え
- **表示言語**　英語・簡体字中国語・繁体字中国語に対応。システムの言語に合わせて自動選択可能

## 対応環境

| OS | 開発状況 | x64 | ARM64 | パッケージ | 備考 |
| :--- | :---: | :---: | :---: | :--- | :--- |
| **Windows** | 🟢 完了 | ✅ | ✅ | インストーラー（`.exe`） · ポータブル版（`.zip`） | — |
| **Linux** | 🟢 完了 | ✅ | ✅ | `.deb` · `.rpm` · `.tar.gz` | — |
| **macOS** | 🟡 プレビュー | ✅ | ✅ | `.dmg` | macOS 13.0 以降が必要 |

> **アーキテクチャ表記**　x64 → `amd64` / `x86_64`　·　ARM64 → `arm64` / `aarch64`

## ダウンロードとインストール

[リリースページ](https://github.com/StinkyPeach/clash-moon/releases/latest)から CPU に合ったパッケージを選んでください。すべてのパッケージに Mihomo が付属します。

| 環境 | パッケージ | インストール方法 |
| --- | --- | --- |
| Windows | インストーラー版 · `clash-moon-setup-<version>-<arch>.exe` | セットアップウィザードを実行します。 |
| Windows | ポータブル版 · `clash-moon-<version>-windows-<arch>-portable.zip` | 展開して `clash-moon.exe` を実行します。 |
| Linux | `.deb` · `.rpm` | システムのパッケージマネージャーでインストール・更新します。 |
| Linux | `clash-moon-<version>-linux-<arch>.tar.gz` | 書き込み可能なディレクトリに展開して `./clash-moon` を実行します。 |
| macOS | `clash-moon-<version>-<arch>.dmg` | DMG を開き、`clash-moon.app` を「アプリケーション」にドラッグします。 |

Windows 版、Linux 版、macOS 版は、署名検証付きのアプリ内更新に対応しています。DEB 版と RPM 版では、インストール前に Polkit で管理者の認証を求めます。

安定版では新しい安定版のみを通知します。Alpha・Beta・RC 版では、より新しいプレリリースも通知します。安定版に移行した後は、安定版のみが更新対象になります。

## 謝辞

- [Mihomo](https://github.com/MetaCubeX/mihomo) — プロトコル処理、ルールに基づくルーティング、DNS 名前解決を担うプロキシコア。
- [MyGo](https://github.com/egoist/mygo) — 画面描画、ウィンドウ管理、システムトレイ機能を提供する Go のネイティブデスクトップアプリ向けフレームワーク。

## ライセンス

Clash Moon は [GNU GPL v3.0](../../LICENSE) の下で公開されています。

[サードパーティ製コンポーネントのライセンスと表記](../../resources/THIRD-PARTY-NOTICES.txt)
