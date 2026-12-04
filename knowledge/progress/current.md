---
type: Status
title: 当前项目进度
description: v0.9.1-cn.1 已合入上游 v0.9.1 并完成中文检索缓存、关联保留、并发写锁及 progress/current 过长治理与本机部署。
generated: { by: agent/antigravity, at: "2026-12-04T10:08:24Z" }
---

# 当前项目进度

## 2026-12-04（v0.9.1-cn.1）

已完成上游 `v0.6.1 → v0.9.1` 合入、自研缺陷修复与本机部署验收：

- **上游合入**：引入 OKF v0.3（向下兼容 v0.2）、`.okf-write.lock` 跨进程并发写锁与乐观并发校验、`okf_changes` 变更查询、`change_note` / `stale_after` 写入、关键概念写保护（`x-okf-memory-protected` / `governance: hold`）、`superseded_by` 废弃转发、Git 新鲜度与漂移检测、Hub / Registry 路径边界加固与 `index.md` 三方语义合并。
- **自研缺陷修复**：`okf_update` / `okf update --body` 自动保留 `# Related Concepts`；消除 `okf_search` 绑定模式双倍读盘并引入 `gse` 内存分词缓存（150+ 中文文档热查询 85–111 ms → 7–9 ms）；保护 `C++`/`C#`/`.NET` 技术标识并过滤多词中文停用词；修复绑定模式下相对 `bundle: "knowledge"` 报错；新增 `okf_show(max_lines)` 截断与超长 `progress/current` 归档提醒；扩展 Windows Junction 解析至 `freshness.go` 与 `InitBundle`。
- **验证与部署**：8 个 Go 包测试、wrapper 6 项、真实 MCP 升级隔离 13 项（对比 `v0.6.1-cn.1`）及 4 个示例/项目库 `--strict --drift` 校验全部通过。本机 `~/.config/agent-memory/bin/okf-v0.9.1-cn.1.exe` 与 `bin/okf.exe` 已同步更新，`mem-mcp.js` 与 Antigravity `okf-project-router.mjs` v0.2.0 已切换验收。

# Related Concepts
- [显式初始化缺失的项目知识库](../architecture/explicit-bundle-initialization.md): 显式初始化架构决定。
- [上游 v0.4.3 与中文检索版兼容性审查](../research/upstream-v0-4-3-compatibility.md): 升级前证据。
- [上游 v0.4.3 与中文记忆功能的集成决定](../architecture/upstream-v0-4-3-integration.md): 本次集成决定。
- [上游 v0.6.1 隔离升级与双库兼容方案](../architecture/upstream-v0-6-1-isolation.md): 本次隔离升级方案与测试边界
