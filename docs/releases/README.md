# Release History

Historical release notes for **OKF Agent Memory**.

| Version | Release Date | Highlights |
| :--- | :--- | :--- |
| [**v0.9.1-cn.1**](./v0.9.1-cn.1.md) | 2026-12-04 | 升级上游 v0.9.1（OKF v0.3、并发写锁、`okf_changes`、写保护），优化中文检索缓存与技术词，修复关联覆盖、相对 bundle 与 progress/current 过长治理 |
| [**上游 v0.9.1**](./v0.9.1.md) | 2026-11-29 | CommonMark 尖括号链接与 OKF v0.3 外部路径分类 |
| [**上游 v0.9.0**](./v0.9.0.md) | 2026-11-21 | OKF v0.3 规范、写保护、`okf_changes`、`stale_after` 写入、Git 新鲜度与代码漂移 |
| [**上游 v0.8.0**](./v0.8.0.md) | 2026-11-05 | 声明式 `scopes` 隔离、跨进程并发写锁与多端冲突分叉修复（移除 `--scope bundle`） |
| [**上游 v0.7.2**](./v0.7.2.md) | 2026-10-28 | Hub / Registry 远程路径边界加固、staging 原子回滚与软链 CWD 修复 |
| [**上游 v0.7.1**](./v0.7.1.md) | 2026-10-27 | `show` 跨层回退、`sources` 扩展键保留与相对嵌套 MCP 路径修复 |
| [**上游 v0.7.0**](./v0.7.0.md) | 2026-10-20 | 质量评分卡 Scorecard、`--min-score` 门禁与同日日志去重 |
| [**上游 v0.6.2**](./v0.6.2.md) | 2026-10-19 | Hub 同步 `index.md` 三方语义合并、跨 vendor 复合 IDF 与编号 Related 标题 |
| [**v0.6.1-cn.1**](./v0.6.1-cn.1.md) | 2026-10-15 | 中文版正式适配，保留双库结构，修复 Windows junction 边界 |
| [**上游 v0.6.1**](./v0.6.1.md) | 2026-10-12 | 同步状态持久化与 BM25 评分修复 |
| [**上游 v0.6.0**](./v0.6.0.md) | 2026-10-04 | 列表元数据、过滤规则、符号链接与验证来源保护 |
| [**上游 v0.5.0**](./v0.5.0.md) | 2026-10-01 | 知识包 Registry、依赖锁定与多层记忆 |
| [**上游 v0.4.4**](./v0.4.4.md) | 2026-09-27 | 元数据编辑、过滤、到期检查及代码重构 |
| [**v0.4.3-cn.1**](./v0.4.3-cn.1.md) | 2026-09-27 | 基于上游 v0.4.3，保留中文检索、显式初始化与双库 wrapper |
| [**v0.4.3**](./v0.4.3.md) | 2026-09-23 | Absolute Path Evasion Defense, Frontmatter Smuggling Defense, Validate Taxonomy Reconciliation |
| [**v0.4.2**](./v0.4.2.md) | 2026-09-19 | MCP Security Hardening, Boundary Integrity, ReDoS/OOM Protection, Unicode BiDi & Trojan Source Defenses |
| [**v0.4.1**](./v0.4.1.md) | 2026-09-18 | Strict MCP Conformance (OpenCode, Pi Agent), Crash Consistency, Atomic Writes, Index Broken Links, Bidirectional Drift |
| [**v0.4.0**](./v0.4.0.md) | 2026-09-17 | Zero-Knowledge Vault Synchronization, Argon2id KDF, AES-256-GCM Envelope Encryption, 3-Way Reconcile Engine, OKF Hub CLI |
| [**v0.3.1-cn.4**](./v0.3.1-cn.4.md) | 2026-09-27 | 新增显式 `okf_init()`，支持缺库项目首次接入 MCP |
| [**v0.3.1-cn.3**](./v0.3.1-cn.3.md) | 2026-09-17 | 移除全部 MCP outputSchema：无 structuredContent，严格客户端调用期校验失败 |
| [**v0.3.1-cn.2**](./v0.3.1-cn.2.md) | 2026-09-17 | 修复 MCP outputSchema 非 object，严格客户端无法加载工具列表 |
| [**v0.3.1-cn.1**](./v0.3.1-cn.1.md) | 2026-09-16 | CN 改造版：对齐上游 v0.3.1，保留 gse 中文检索 |
| [**v0.3.1**](./v0.3.1.md) | 2026-09-16 | DMAA Benchmark Engine, CLI Subcommand Help Handlers, Pre-Flight Warmup, Mermaid Sanitizer, AAG Skill Alignment |
| [**v0.3.0**](./v0.3.0.md) | 2026-09-15 | Agent Action Grammar (AAG) RFC & Linter, Dual-Memory Agent Architecture (DMAA), Multi-Domain Codex, SSoT Tool Symlinks |
| [**v0.2.0**](./v0.2.0.md) | 2026-09-12 | 3-Tier Epistemic Governance, `code_refs`, `--for-path`, CWE-22 Security Hardening, Dogfooding Invariants |
| [**v0.1.5**](./v0.1.5.md) | 2026-09-09 | Adversarial Security & DRY Hardening, Google Jules integration, boundary symlink containment |
| [**v0.1.4**](./v0.1.4.md) | 2026-09-08 | Cross-platform Windows relative link resolution, open actor family prefixes, dot-directory scans |
| [**v0.1.3**](./v0.1.3.md) | 2026-09-08 | Security Hardening Release (CWE-22 path traversal prevention, symlink defenses, YAML sanitization) |
| [**v0.1.2**](./v0.1.2.md) | 2026-09-06 | Validator trust-ordering enforcement, opt-in `--stale` gate |
| [**v0.1.1**](./v0.1.1.md) | 2026-09-06 | MCP JSON-RPC 2.0 compliance, dynamic multi-bundle resolution, Homebrew formula automation |
| [**v0.1.0**](./v0.1.0.md) | 2026-09-05 | Initial release of OKF Agent Memory (pure Go engine, sub-300µs BM25 search, embedded stdio MCP) |
