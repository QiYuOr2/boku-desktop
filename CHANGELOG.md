# Boku 变更记录

发版时只有**当前版本**这一节保留在这里：`go tool mygo build` 把这一节作为 Release
正文与更新的说明，所以它必须和 `docs/releases/<version>.md` 同步（那是私有仓库里的
完整记录，公开仓库镜像不到）。写新版本时把上一节换成新的一节，不要往下堆历史。

## 0.7.6

- **修复 GitHub Actions 存储条目字段读取错误**：明细账单接口 `/users/{username}/settings/billing/usage` 返回的用量字段名为 `quantity`（而非汇总接口的 `grossQuantity`），修正适配器读取逻辑后恢复 Actions Compute 与存储双进度条正常展示。
