# Boku Desktop

Desktop 按业务功能组织代码：每个功能目录包含自己的业务服务与 `ui/` 子包。
`internal/app` 负责托盘、轻量悬浮窗、懒创建的统一主窗口（56px Rail 收拢看板 / 日记 / 便签 / 工具 / 设置）和功能 UI 装配；
`internal/presentation` 提供共享设计系统、Rail / PageShell / SurfaceCard / ModuleHeader / EmptyState 原语与 Shell 宿主契约。

[![CI](https://github.com/QiYuOr2/boku-desktop/actions/workflows/ci.yml/badge.svg)](https://github.com/QiYuOr2/boku-desktop/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/QiYuOr2/boku-desktop)](https://github.com/QiYuOr2/boku-desktop/blob/main/go.mod)
[![MyGo](https://img.shields.io/badge/MyGo-v0.7.3-00ADD8)](https://github.com/egoist/mygo)
[![License](https://img.shields.io/github/license/QiYuOr2/boku-desktop)](./LICENSE)

<p align="center">
  <img src="./docs/images/boku-promo-desktop.png" width="960" alt="Boku Desktop 0.8.0 自由网格看板，展示 DeepSeek、Antigravity、GitHub Actions、Codex、智慧用电、游戏时长、剪贴板、动画更新与 B站 UP">
</p>

<p align="center">
  <strong>你的个人面板与效率工具。</strong><br>
  常驻托盘，点一下看状态，按一下用工具，然后继续专注。
</p>

<p align="center">
  <a href="https://github.com/QiYuOr2/boku-desktop/releases/latest">下载最新版本</a>
  ·
  <a href="https://github.com/QiYuOr2/boku-desktop/issues">反馈问题或建议</a>
</p>

## 为什么是 Boku

每天都会反复打开的网页、命令行和小工具，不应该散在各处。Boku 把它们收进一个轻量的托盘入口：

- **看状态**：左键点托盘在悬浮小卡片中速览 API 余额、模型额度与今日游戏时长；按需打开统一主窗口使用 12 列自由拖拽缩放的 Bento 看板，冷启动通过本地快照缓存即刻展示上次读数。
- **随手处理**：划词与截图翻译、本地二维码识别、快速便签与实时字幕；最近 5 条剪贴板在看板直达，完整历史、图片预览与个人日记收拢在主窗口内。
- **不打断工作**：开机静默常驻托盘，主窗口按需懒创建、关闭即销毁退回托盘。

## 已有能力

| 你想做什么 | Boku 如何完成 |
| --- | --- |
| 查看 DeepSeek 余额 | 填入自己的 API Key，查看总余额、充值余额与赠金。 |
| 查看 Codex / Antigravity / Grok 额度 | 读取本机 Codex CLI、`agy` CLI（支持自定义路径与重新扫描）或 Grok 登录状态；所有余额与额度面板持久化本地快照缓存与历史读数账本（`panel_history.json`）。 |
| 查看 GitHub Actions 月度额度 | 可选配置 Fine-grained PAT（需 `Plan: read`），展示 Compute 美元额度与存储用量双进度条。 |
| 查看智慧用电与云同步状态 | 接入 Boku 云同步服务后，以只读卡片展示同步过来的电费/用电读数与通电状态，并在看板顶栏显示实时同步状态。 |
| 追踪游戏时长 | 在看板卡片中按日 / 周 / 月查看游戏时长统计与日历热力图，并支持将已完成会话同步到云端。 |
| 关注动画更新与 B 站 UP | 动画更新每日自动刷新一次；支持 B 站 UP 关注列表、动态与开播提醒，设置页直接展示 UP 信息卡片。 |
| 快速翻译选中的文字 | 按 <kbd>Ctrl</kbd>/<kbd>⌘</kbd> + <kbd>Shift</kbd> + <kbd>T</kbd>，使用免费翻译或已配置的 AI 服务；日文可按需显示注音。 |
| 翻译屏幕上的文字或图片 | 点快捷窗口的截图按钮，或按 <kbd>Ctrl</kbd>/<kbd>⌘</kbd> + <kbd>Alt</kbd> + <kbd>T</kbd>，框选区域；DeepSeek 或支持视觉输入的自定义服务直接返回原文与译文。 |
| 识别屏幕上的二维码 | 点截图按钮左侧的二维码按钮，框选二维码，在本地解析为文本并复制；不联网，也不依赖翻译服务。 |
| 找回刚才复制的内容 | 自动保留文本、链接、JSON、代码、文件和图片；看板直达最近 5 条，工具页分栏查看完整历史，支持图片预览与右键打开所在文件夹。 |
| 记日记与便签 | 在主窗口「日记 / 便签」页记录个人日记（支持 Markdown、内嵌本地图片与 EXIF/GPS 预览）或纯文字便签。 |
| 管理设置与跨端同步 | 设置页侧栏分组管理 API Key、翻译、剪贴板、动画、B 站 UP、外观与应用信息；独立「云同步」入口配置日记、面板快照与游戏时长同步。 |
| 自动更新 | 启动后检查 GitHub Release，后台下载并校验新版本；设置 > 关于出现「重启并更新」。 |

## 三步开始

1. 在 [Releases](https://github.com/QiYuOr2/boku-desktop/releases/latest) 下载适合平台的安装包。Windows 可选择安装包或免安装版；macOS 使用通用 DMG。
2. 启动 Boku。它会安静地驻留在系统托盘，不会抢占桌面。
3. 左键点击托盘图标打开悬浮小卡片或主窗口看板；选中文字后按默认快捷键即可翻译。

首次使用不需要账号。免费翻译引擎可以直接使用；DeepSeek 余额、GitHub Actions 额度、AI 翻译与云同步只在你主动配置自己的凭据或服务后才会启用。

> macOS 首次打开未公证的 App 时，系统可能显示安全提示。请从本仓库的 Release 下载，并通过 Finder 中的“右键 → 打开”完成首次确认。

## 数据、网络与隐私

- 默认所有数据保存在本地，不依赖账号系统。面板请求只发往你选择的数据服务，更新检查只读取 GitHub Release。
- 仅在你主动配置「云同步」后，日记、面板快照和已完成的游戏时长会话才会同步到你指定的同步服务。
- 凭据保存在本机的明文 `secrets.json` 文件中。请不要把该文件同步到不可信的位置。
- 凭据不会显示在界面、日志或错误信息里。

## 从源码构建

需要 **Go 1.27 或更新**。

```bash
git clone https://github.com/QiYuOr2/boku-desktop.git
cd boku-desktop

go tool mygo dev        # 开发：构建并启动；改动 .go 后自动重建重启
go tool mygo build      # 生产构建与打包，产物在 build/<os>-<arch>/
go tool mygo doctor     # 检查本机环境
```

程序可在 `CGO_ENABLED=0` 下编译，不依赖 cgo。若 Go 模块下载较慢，可以设置代理：

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

提交前请运行与 CI 相同的检查：

```bash
gofmt -l .              # 应无输出
go vet ./...
go tool mygo vet .      # 检查 MyGo 视图与 goroutine 的常见错误
go test ./...
```

## License

[MIT](./LICENSE)
