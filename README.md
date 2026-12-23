# Boku Desktop

[![Release](https://img.shields.io/github/v/release/QiYuOr2/boku-desktop)](https://github.com/QiYuOr2/boku-desktop/releases/latest)
[![CI](https://github.com/QiYuOr2/boku-desktop/actions/workflows/ci.yml/badge.svg)](https://github.com/QiYuOr2/boku-desktop/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/QiYuOr2/boku-desktop)](https://github.com/QiYuOr2/boku-desktop/blob/main/go.mod)
[![License](https://img.shields.io/github/license/QiYuOr2/boku-desktop)](./LICENSE)

<p align="center">
  <img src="./docs/images/boku-promo-desktop.png" width="960" alt="Boku Desktop 个人看板界面预览">
</p>

<p align="center">
  <strong>常驻系统托盘的个人看板与桌面效率工具。</strong><br>
  把每天都要看的余额、额度、日程和常用小工具收进一个地方，不打断当前工作。
</p>

<p align="center">
  <a href="https://github.com/QiYuOr2/boku-desktop/releases/latest">下载最新版本</a>
  ·
  <a href="https://github.com/QiYuOr2/boku-desktop/issues">反馈问题或建议</a>
</p>

## 功能亮点

- **自由排版看板**：把 DeepSeek 余额、Codex / Antigravity / Grok 额度、GitHub Actions 用量、智慧用电、游戏时长、动画更新、B 站 UP 和最近剪贴板放在同一个看板里，卡片可以自由拖拽调整位置和大小；启动时会先显示上次保存的数据。
- **翻译与二维码**：
  - 划词翻译：选中文字后按 <kbd>Ctrl</kbd>/<kbd>⌘</kbd> + <kbd>Shift</kbd> + <kbd>T</kbd>，支持免费翻译或自己配置的 AI 服务，日文可按需显示读音。
  - 截图翻译：按 <kbd>Ctrl</kbd>/<kbd>⌘</kbd> + <kbd>Alt</kbd> + <kbd>T</kbd> 框选屏幕区域，识别并翻译文字或图片。
  - 二维码识别：框选屏幕上的二维码，离线解析并复制到剪贴板。
- **剪贴板历史**：自动记录复制过的文本、链接、代码、文件和图片；看板显示最近 5 条，工具页可以查看完整历史、预览图片并打开文件所在位置。
- **日记与便签**：写 Markdown 日记（支持插入本地图片）或随手记纯文字便签。
- **娱乐与日常**：用日历热力图按日、周、月查看游戏时长；每日自动刷新动画更新表；关注 B 站 UP 主并接收动态与开播提醒。
- **托盘速览与自动更新**：平时安静驻留在托盘，点开就能速览状态或打开主窗口；有新版本时自动在后台下载校验，重启即可更新。

## 快速开始

1. 前往 [Releases](https://github.com/QiYuOr2/boku-desktop/releases/latest) 下载对应系统的安装包（Windows 提供安装包和免安装版，macOS 提供通用 DMG）。
2. 打开 Boku，它会安静地出现在系统托盘里。
3. 左键点击托盘图标查看悬浮卡片或打开主窗口看板；按需要再配置各项 API Key 或同步服务即可。

首次使用无需注册账号。免费翻译可以直接用；余额、额度、AI 翻译与云同步只在你主动填写配置后才会启用。

> macOS 首次打开未公证的应用时，系统可能会提示无法验证开发者。请确认是从本仓库 Releases 下载的，然后通过 Finder 右键 → 打开完成首次确认。

## 隐私与数据

- **默认本地保存**：不需要账号，日记、便签、剪贴板历史和设置默认都保存在本机。
- **按需联网**：面板数据只请求你启用并配置的服务，更新检查只读取 GitHub Release。
- **可选云同步**：只有在设置里主动配置「云同步」后，日记、面板记录和游戏时长才会同步到你指定的同步服务。
- **本机凭据**：API Key 等凭据仅保存在本机的 `secrets.json` 文件中，不会显示在界面、日志或错误信息里。请妥善保管，不要把它同步到不信任的位置。

## 从源码构建

需要 **Go 1.27 或更新**。

```bash
git clone https://github.com/QiYuOr2/boku-desktop.git
cd boku-desktop

go tool mygo dev        # 开发运行（改动 .go 后自动重建重启）
go tool mygo build      # 生产构建与打包，产物位于 build/<os>-<arch>/
go tool mygo doctor     # 检查本机环境
```

程序可在 `CGO_ENABLED=0` 下编译。若下载依赖较慢，可配置国内镜像：

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

提交前请运行：

```bash
gofmt -l .
go vet ./...
go tool mygo vet .
go test ./...
```

## License

[MIT](./LICENSE)
