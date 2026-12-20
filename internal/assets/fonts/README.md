# Clash Moon 字体

字体来自 Google Fonts 的 [Noto Sans SC](https://github.com/google/fonts/tree/main/ofl/notosanssc) 和 [Noto Sans TC](https://github.com/google/fonts/tree/main/ofl/notosanstc)，按 SIL Open Font License 1.1 分发。完整许可收录在随应用分发的 [THIRD-PARTY-NOTICES.txt](../../../resources/THIRD-PARTY-NOTICES.txt) 中。

| 文件 | 用途 |
| --- | --- |
| `sc.ttf` | Moon UI SC，简体中文及英文界面 |
| `tc.ttf` | Moon UI TC，繁体中文界面 |
| `fallback.ttf` | Moon Fallback，系统缺少常用中文字体时补齐用户内容的字形 |

UI 字体使用 FontTools 4.69.1 从原始可变字体提取了 [语言资源](../../../locales) 中的字符、可打印 ASCII 和界面标点，保留可变字重。备用字体由 SC 原始字体提取 U+2E80 及以上字符并固定为 400 字重。三个文件都已移除 hinting 并重命名。若新增界面字符，需要检查字体覆盖范围。

原始文件的 SHA-256 如下。

- `NotoSansSC[wght].ttf` 为 `a3041811a78c361b1de50f953c805e0244951c21c5bd412f7232ef0d899af0da`
- `NotoSansTC[wght].ttf` 为 `864727d210d54f2537bbe23b3a839436c3992af72de9322af5270897246bd44f`
