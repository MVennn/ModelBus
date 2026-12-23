# ModelBus 文档修复报告（agent-fix-modelbus）

- 目标仓：`F:\Project\ModelBus`
- 依据：`evidence/agent-audit-modelbus.md`（9 条：陈旧 4 / 错误 3 / 误导 2 / 重复 0）
- 分工：本代理修复仓内 8 条；第 9 条记忆索引 `~/.mnemon/documents/active/document-39daf569-modelbus.md:25/:39` 由 lead 负责，未触碰。
- 门禁：`python tools/check-docs.py` → `[OK] 75 篇文档全部通过（链接 / 锚点 / 引言块 / 孤儿）`，exit code 0；`python tools/check-docs.py docs/` → `[OK] 69 篇文档全部通过`，exit code 0。
- 链接复核：全仓 Markdown 相对链接 456 条逐条解析到实际文件，BROKEN=0；`docs/archive/PITFALLS-40-61.md:222` 对应 §60 标题「60. 退役名单只堵了配置主链，探测缓存旁路 + 命名空间变体还会漏 【通用】」，slug 与 `docs/release-notes/0.9.1.md:17` 一致。

## 逐条修复（改前 / 改后 / 实测值 / 门禁）

### 1. 陈旧 · 「近24次」→ 33 份（覆盖 2 文件 3 处正文 + 索引同步 1 处）
- 实测：`docs/reports/MODEL-SYNC-*.md` 33 份（2026-11-06 ~ 2026-12-23），`docs/reports/README.md` 数据表登记 33 行。
- 改前 `docs/README.md:62`：`| [reports/](reports/README.md) | **同步报告索引**：保留近 24 次（2026-11-06 起）自动化结束后的模型清单快照与变化（新增 / 移除 / 分组 / 链路）；更早的历次一次性快照已清理 |`
- 改后 `docs/README.md:62`：`| [reports/](reports/README.md) | **同步报告索引**：当前保留 33 份（2026-11-06 起）自动化结束后的模型清单快照与变化（新增 / 移除 / 分组 / 链路）；更早的历次一次性快照已清理 |`
- 改前 `docs/reports/README.md:3`：`> **一句话**：保留近 24 次自动化结束后的模型清单快照（2026-11-06 起）；更早的一次性快照已清理，索引与现役报告一一对应。`
- 改后 `docs/reports/README.md:3`：`> **一句话**：当前保留 33 份自动化结束后的模型清单快照（2026-11-06 起）；更早的一次性快照已清理，索引与现役报告一一对应。`
- 同口径顺带清零（避免同一错误表述遗漏）：`docs/reports/README.md:45`「只留近 24 次」→「当前本目录保留 33 份（2026-11-06 起）」。
- 门禁 exit code 0。

### 2. 陈旧 · 「只留最近一版」→ 25 份留存（覆盖 2 文件 3 处正文 + 索引同步 1 处）
- 实测：`evidence/go-model-sync-*.md` 25 份（2026-11-29 ~ 2026-12-23）；`evidence/README.md:100` 列名的 7 份 11 月旧快照均 `Test-Path=False`。
- 改前 `evidence/README.md:13`：`| `go-model-sync-20261113-120007.md` | 快照 | 最新一份自动收录决策报告（历史各版按 `docs/MAINTENANCE.md` §3 只留最近一版） |`
- 改后 `evidence/README.md:13`：`| `go-model-sync-20261113-120007.md` | 快照 | 当前 `evidence/go-model-sync-*.md` 留存 25 份（2026-11-29 ~ 2026-12-23）；历史各版按 `docs/MAINTENANCE.md` §3 保留策略留存 |`
- 改前 `docs/MAINTENANCE.md:169`：`| `evidence/go-model-sync-<YYYYMMDD>-<HHMMSS>.md` | 每次自动收录的报告（**平铺**在 `evidence/` 根，不是子目录） | **随仓库分发**（只留最近一版，见下条原则） | 收录决策的证据 |`
- 改后 `docs/MAINTENANCE.md:169`：`| `evidence/go-model-sync-<YYYYMMDD>-<HHMMSS>.md` | 每次自动收录的报告（**平铺**在 `evidence/` 根，不是子目录） | **随仓库分发**（当前留存 25 份，见 :177 原则） | 收录决策的证据 |`
- 改前 `docs/MAINTENANCE.md:177`：`- **一次性报告只留最近一版** —— 2026-11-06 起按「精简、只留最新一份」清理，索引 `docs/reports/README.md` 只登记现役报告；历史变化以 `CHANGELOG.md` / `PROGRESS.md` 为准。`
- 改后 `docs/MAINTENANCE.md:177`：`- **一次性报告按实际留存份数保留** —— 2026-11-06 起按「精简」口径不再逐次翻印，当前 `evidence/go-model-sync-*.md` 实测留存 25 份（2026-11-29 ~ 2026-12-23，同日重跑覆盖当天），索引 `docs/reports/README.md` 登记 33 份现役报告；历史变化以 `CHANGELOG.md` / `PROGRESS.md` 为准。`
- 同口径顺带清零：`evidence/README.md:100`「只留最新 `go-model-sync-20261113-120007.md`」→「上述 7 份旧快照已清理；当前 `evidence/go-model-sync-*.md` 留存 25 份（2026-11-29 ~ 2026-12-23，见本文件 `:13` 与 docs/MAINTENANCE.md §3）」。
- 门禁 exit code 0。

### 3. 错误 · `docs/release-notes/0.9.1.md:17` §60 链接改指归档真实锚点
- 实测：`docs/PITFALLS.md:222` 起为 §40–§61 归档边界；§60 标题实际在 `docs/archive/PITFALLS-40-61.md:222`：「60. 退役名单只堵了配置主链，探测缓存旁路 + 命名空间变体还会漏 【通用】」。
- 改前：`详见 [PITFALLS 第 60 节](../PITFALLS.md)。`
- 改后：`详见 [PITFALLS §60 退役名单只堵了配置主链](../archive/PITFALLS-40-61.md#60-%E9%80%80%E5%BD%B9%E5%90%8D%E5%8D%95%E5%8F%AA%E5%A0%B5%E4%BA%86%E9%85%8D%E7%BD%AE%E4%B8%BB%E9%93%BE%EF%BC%8C%E6%8E%A2%E6%B5%8B%E7%BC%93%E5%AD%98%E6%97%81%E8%B7%AF%20%2B%20%E5%91%BD%E5%90%8D%E7%A9%BA%E9%97%B4%E5%8F%98%E4%BD%93%E8%BF%98%E4%BC%9A%E6%BC%8F%20%E3%80%90%E9%80%9A%E7%94%A8%E3%80%91)（归档于 `docs/archive/PITFALLS-40-61.md:222`）`
- 门禁 exit code 0；初版误用旧审计记录的「加密内存探测」slug，已按归档真实 §60 标题纠正并复跑门禁为 0。

### 4. 错误 · `docs/README.md:44` 归档索引补明 §40–§61 现役引用去向
- 改前：`| [archive/PITFALLS-40-61.md](archive/PITFALLS-40-61.md) | PITFALLS 的 §40–§61 原文续篇（归档只读）：思考守卫、加密分流、控制台脱敏、启动自检等 22 条，编号不变、仍有效 |`
- 改后：`| [archive/PITFALLS-40-61.md](archive/PITFALLS-40-61.md) | PITFALLS 的 §40–§61 原文续篇（归档只读）：思考守卫、加密分流、控制台脱敏、启动自检等 22 条，编号不变、仍有效；现役文档对 §40–§61 的引用按原节号指向本归档（如 §60 见本文件 `:222`，标题「退役名单只堵了配置主链，探测缓存旁路 + 命名空间变体还会漏」） |`
- 门禁 exit code 0。

### 5. 误导 · `docs/PITFALLS.md:6` 读法标记分布补准确说明
- 实测：§1–§39 共 40 节标题（`## N.`）：30 节严格带【通用】/【实例 A】/【实例 B】，3 节变体标记（§5、§7、§29），7 节完全无标记（§13–§19）；§1–§39 中带「【」的共 33 节。
- 改前：`> **读法**：标 **【通用】** 的坑换任何供应商都成立—— 主语是 DSH 主宿主（兼容投影为 ZCode 客户端）；`
- 改后：`> **读法**：标 **【通用】** 的坑换任何供应商都成立—— 主语是 DSH 主宿主（兼容投影为 ZCode 客户端）；§1–§39 中 30 节严格带主标记，3 节用扩展标记（§5「通用机制 + 实例 B 的间隔值」、§7「实例 A 的样本」、§29「通用」+ 历史案例存档说明），§13–§19 共 7 节未加标记（按正文语境判断适用范围）；`
- 门禁 exit code 0。

### 6–8. 审计第 6–8 条（错误 / 误导 / 重复）
- 审计第 6–8 条与本报告第 2–5 条同指上述 3 处正文（`docs/MAINTENANCE.md:169`、`docs/release-notes/0.9.1.md:17`、`docs/PITFALLS.md:6`），已分别按各条改前/改后落实；「重复」类 0 条。

## 上轮遗留边界：历史快照全量扫描
- 范围：`docs/reports/` 与 `evidence/` 下全部 102 份 Markdown 历史快照/证据文件（含 `docs/reports/README.md` 与 `evidence/README.md`）。
- 扫描正则：`近\s*24\s*次|只留最近一版|只留最新一份|PITFALLS 第 60 节|最近 24 次`；命中 7 处，全部位于只读审计留痕 `evidence/agent-audit-modelbus.md`（:18/:19/:20/:21/:27/:51/:52，属于记录改前值的历史证据），未修改任何历史快照。
- 现行文档与历史快照中，不存在仍被现行文档直接引用的错误结论：`docs/reports/README.md` 33 条报告行均对应真实存在文件；`evidence/README.md` 表中 7 份 11 月旧快照虽列名但标注已清理且指向当前 25 份留存，已在本次顺带修正 `:100` 的旧口径。

## 门禁与回读汇总
- `python tools/check-docs.py`：exit code 0（`[OK] 75 篇文档全部通过`）。
- `python tools/check-docs.py docs/`：exit code 0（`[OK] 69 篇文档全部通过`）。
- 相对链接存在性脚本：456 条检查、0 断链。
- 回读确认行：`docs/README.md:44/:62`、`docs/reports/README.md:3/:45`、`evidence/README.md:13/:100`、`docs/MAINTENANCE.md:169/:177`、`docs/release-notes/0.9.1.md:17`、`docs/PITFALLS.md:6`，全部与改后值一致。
- 改动范围：仅上述 6 个仓内文档 + 本新增报告；未碰 `PROGRESS.md`、`provider_config.json`、`~/.mnemon`、审计证据文件、对方仓文件，未做 git 提交。
