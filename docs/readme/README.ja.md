<p align="center">
  <img src="../../internal/assets/runtime-icon.png" width="104" height="104" alt="Clash Moon" />
</p>

<h1 align="center">Clash Moon</h1>

<p align="center">
  <strong>Mihomo</strong> を搭載したネイティブのデスクトップ向けプロキシクライアント
</p>

<p align="center">
  <a href="../../README.md">English</a> · <a href="./README.zh-Hans.md">简体中文</a> · <a href="./README.zh-Hant.md">繁體中文</a> · <strong>日本語</strong>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><img src="https://img.shields.io/badge/Windows-x64-10785F?labelColor=253D38" alt="Windows x64" /></a>
  <a href="https://github.com/egoist/mygo"><img src="https://img.shields.io/badge/Go-MyGo-10785F?labelColor=253D38" alt="Go · MyGo" /></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-10785F?labelColor=253D38" alt="GPL-3.0" /></a>
</p>

<p align="center">
  <a href="https://github.com/StinkyPeach/clash-moon/releases/latest"><strong>最新版をダウンロード</strong></a>
  &nbsp; · &nbsp; <a href="#主な機能">主な機能</a>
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

- [x] Windows x64
- [ ] Linux
- [ ] macOS

## ダウンロードとインストール

[Windows x64 最新版](https://github.com/StinkyPeach/clash-moon/releases/latest) には、インストーラー版とポータブル版があります。どちらも Mihomo を同梱しています。

| 種類 | ファイル名 | インストール方法 |
| --- | --- | --- |
| **インストーラー版** | `clash-moon-setup-*-amd64.exe` | セットアップウィザードを実行 |
| **ポータブル版** | `clash-moon-*-windows-amd64-portable.zip` | すべてのファイルを展開してから `clash-moon.exe` を実行 |

どちらの版もアプリ内での更新確認、バックグラウンドでのダウンロード、署名検証に対応しています。更新の適用と再起動の前に確認画面が表示されます。

## 謝辞

- [Mihomo](https://github.com/MetaCubeX/mihomo) — プロトコル処理、ルールに基づくルーティング、DNS 名前解決を担うプロキシコア。
- [MyGo](https://github.com/egoist/mygo) — 画面描画、ウィンドウ管理、システムトレイ機能を提供する Go のネイティブデスクトップアプリ向けフレームワーク。

## ライセンス

Clash Moon は [GNU GPL v3.0](../../LICENSE) の下で公開されています。

[サードパーティ製コンポーネントのライセンスと表記](../../resources/THIRD-PARTY-NOTICES.txt)
