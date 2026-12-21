# Boku 变更记录

发版时只有**当前版本**这一节保留在这里：`go tool mygo build` 把这一节作为 Release
正文与更新的说明，所以它必须和 `docs/releases/<version>.md` 同步（那是私有仓库里的
完整记录，公开仓库镜像不到）。写新版本时把上一节换成新的一节，不要往下堆历史。

## 0.7.5

- **GitHub Actions 额度面板升级为 Compute + 存储双进度条**：改调明细账单接口并排除公开仓库免费 runner 用量，主进度条按美元展示私有算力消耗（Free `$12.00` / Pro `$18.00`），副进度条按当月小时数换算展示 Actions 存储用量（Free `0.5 GB` / Pro `1.0 GB`），与 GitHub 账单页口径保持一致。
