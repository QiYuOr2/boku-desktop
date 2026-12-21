# Boku 变更记录

发版时只有**当前版本**这一节保留在这里：`go tool mygo build` 把这一节作为 Release
正文与更新的说明，所以它必须和 `docs/releases/<version>.md` 同步（那是私有仓库里的
完整记录，公开仓库镜像不到）。写新版本时把上一节换成新的一节，不要往下堆历史。

## 0.7.4

- **新增 GitHub Actions 月度额度面板**：接入 GitHub 官方 Enhanced Billing 个人汇总接口，在悬浮窗与主窗口看板展示当月已用/包含分钟数、进度条、自然月重置倒计时与超额计费提示，并在「设置 -> 通用」提供可选开关。
- **凭据管理支持纯面板密钥**：在「设置 -> 数据源 -> API Key」中新增 GitHub Actions Personal Access Token（需 `Plan (read)` 权限）配置行，支持连接测试、保存与删除；未配置时卡片直接提供「去配置」入口。
