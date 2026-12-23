# ModelBus 整理文档审计证据（四类：陈旧 / 错误 / 误导 / 重复）

> **范围**：目标仓 `F:\Project\ModelBus`。以代码、常量、磁盘文件、实跑输出、git log 为准；无证据的「感觉旧」不改。只读不改任何现行文件，唯一产出为本文件。
> **取证时间**：2026-12-23 00:41–00:47（Asia/Shanghai）；审计前 `git -C F:\Project\ModelBus status --short` 为空。
> **报告格式**：类别 | 文件:行号 | 文档原句 | 实测值/证据 | 结论(保留/建议改/建议删) | 置信度。

## 0. 特殊指定项核对结论（先给结果）

1. **记忆索引 `~/.mnemon/documents/active/document-39daf569-modelbus.md`**：磁盘实测**存在**，`status: active`（`:5`），标题为「记忆索引（入口页：正本 / 专题 / 考古层）·ModelBus」（`:3`），`:23` 确为 `## 2. ModelBus / 模型接入` 且表内列五篇归口正本（`:25`「五篇归口正本」、`:29`/`:30`/`:31` 可见其中 3 行）。工作区 `F:\Project\_merged\DeepseekHarness\AGENTS.md:16` 对此的路径与定位描述**属实，保留**。
2. **「zgate 运维正文在仓内 ModelBus/docs/」**：磁盘实测属实——`docs/ZGATE-LIFECYCLE.md`（319 行，`:203` 起 `## 9. 版本判定、升级决策与回滚`）、`docs/ROUTING-POLICY.md`、`docs/TROUBLESHOOTING.md`、`docs/PITFALLS.md`（799 行）、`docs/archive/PITFALLS-40-61.md` 均在仓内。工作区 `AGENTS.md:16` 这句**属实，保留**。
3. **但该记忆索引正文内部有两处 PITFALLS 章节引用失准**：`document-39daf569-modelbus.md:25` 写「`docs/PITFALLS.md` §44–47」与 `:39` 写「判据见仓内 `docs/PITFALLS.md` §44」；实测 `docs/PITFALLS.md` 只含 §1–§39 与 §62（`:755` §39、`:781` §62），§44–§47 实际在 `docs/archive/PITFALLS-40-61.md`（`:96` §44、`:109` §45、`:116` §46、`:123` §47）。见下方【错误 S2/S3】。记忆文件位于 `~/.mnemon`，不是本仓文档，仅作为工作区 `AGENTS.md:16` 指向对象登记；本轮不改。
4. **文档门禁现状**：`python tools/check-docs.py` 全仓 exit **0**（`[OK] 75 篇文档全部通过`）；入口三件套相对链接逐条展开实测 `RELATIVE_BROKEN=0`。`docs/` 顶层 **23 篇正文**（不含 `docs/README.md`）在 `docs/README.md` 索引表全覆盖，零孤儿、零死链；同目标多次 Markdown 链接属正文交叉引用 + 索引表 + 目录导航的不同职能，非重复登记。

## 1. 陈旧（Stale）

| 类别 | 文件:行号 | 文档原句 | 实测值/证据 | 结论 | 置信度 |
|---|---|---|---|---|---|
| 陈旧 | `docs/README.md:62` | 「**同步报告索引**：保留近 24 次（2026-11-06 起）自动化结束后的模型清单快照与变化（新增 / 移除 / 分组 / 链路）；更早的历次一次性快照已清理」 | `docs/reports/README.md:7-39` 实测 **33 行**报告记录（首条 `:7` 2026-12-21 16:37，末条 `:39` 2026-11-06 12:00），`docs/reports/` 实有 33 个 `MODEL-SYNC-*.md` 且全部被索引链接；`docs/reports/README.md:3` 同步写「保留近 24 次」，两处计数均落后于实际保留数 | 建议改（24→33，或改「自 2026-11-06 起保留」免再漂） | 高 |
| 陈旧 | `docs/reports/README.md:3` | 「保留近 24 次自动化结束后的模型清单快照（2026-11-06 起）；更早的一次性快照已清理，索引与现役报告一一对应」 | 同上：表格实有 33 条、磁盘 33 份且一一对应属实，仅「近 24 次」计数过期 | 建议改（24→33 或改日期口径） | 高 |
| 陈旧 | `evidence/README.md:13` | 「`go-model-sync-20261113-120007.md` | 快照 | 最新一份自动收录决策报告（历史各版按 `docs/MAINTENANCE.md` §3 只留最近一版）」 | `evidence/` 下 `go-model-sync-*.md` 实测 **25 份**，最新为 `go-model-sync-20261221-162943.md`；`docs/MAINTENANCE.md:177` 规定「一次性报告只留最近一版」但磁盘未执行清理。`evidence/` 按 `docs/DOC-RULES.md:145` 属只读归档，本条只登记不改该目录 | 建议改（现行 `docs/MAINTENANCE.md` 与索引说明现况；`evidence/` 只读不动） | 高 |
| 陈旧 | `docs/MAINTENANCE.md:169` | 「`evidence/go-model-sync-<YYYYMMDD>-<HHMMSS>.md` | 每次自动收录的报告（**平铺**在 `evidence/` 根，不是子目录） | **随仓库分发**（只留最近一版，见下条原则） | 收录决策的证据」 | 同上实测 25 份；`:177` 与 `evidence/README.md:13` 同口径过期 | 建议改（同步实际保留策略或清理至仅最新） | 高 |

## 2. 错误（Wrong）

| 类别 | 文件:行号 | 文档原句 | 实测值/证据 | 结论 | 置信度 |
|---|---|---|---|---|---|
| 错误 | `docs/release-notes/0.9.1.md:17` | 「详见 [PITFALLS 第 60 节](../PITFALLS.md)。」 | `docs/PITFALLS.md` 实测标题仅 §1–§39 与 §62（`:755` §39、`:781` §62），**无第 60 节**；「退役名单只堵配置主链，探测缓存旁路 + 命名空间变体还会漏」实为 `docs/archive/PITFALLS-40-61.md:222` 的 `## 60. 退役名单只堵了配置主链，探测缓存旁路 + 命名空间变体还会漏 【通用】`。相对链接能打开但指向错误文档，正文不在目标内 | 建议改（链接改 `../archive/PITFALLS-40-61.md` 并锚定 §60） | 高 |
| 错误 | `~/.mnemon/documents/active/document-39daf569-modelbus.md:25` | 「zgate 运维正文已下沉仓内 `ModelBus/docs/ZGATE-LIFECYCLE.md` §9 与 `docs/PITFALLS.md` §44–47」 | `docs/ZGATE-LIFECYCLE.md:203` 确有 `## 9. 版本判定、升级决策与回滚`，前半句属实；但 `docs/PITFALLS.md` 无 §44–47（`:755` §39 后直接 `:781` §62），§44–47 在 `docs/archive/PITFALLS-40-61.md:96,109,116,123` | 建议改（记忆正本改指 `docs/archive/PITFALLS-40-61.md` §44–47；本轮只读不改） | 高 |
| 错误 | `~/.mnemon/documents/active/document-39daf569-modelbus.md:39` | 「判据见仓内 `docs/PITFALLS.md` §44 与正本地图」 | 同上：`docs/PITFALLS.md` 不存在 §44；§44「上游『忙』被当成渠道故障」在 `docs/archive/PITFALLS-40-61.md:96` | 建议改（同上；本轮只读不改） | 高 |

## 3. 误导（Misleading）

| 类别 | 文件:行号 | 文档原句 | 实测值/证据 | 结论 | 置信度 |
|---|---|---|---|---|---|
| 误导 | `docs/README.md:44` | 「[archive/PITFALLS-40-61.md](archive/PITFALLS-40-61.md) | PITFALLS 的 §40–§61 原文续篇（归档只读）：思考守卫、加密分流、控制台脱敏、启动自检等 22 条，编号不变、仍有效」 | 归档件 `docs/archive/PITFALLS-40-61.md:3,5` 明确「不是过时快照…编号与正文一字未改，条目内容仍按原文生效」，但把仍生效的 22 条放在 `archive/` 且索引只称「原文续篇」，未点明「§40–§61 现役引用目标」；`docs/PITFALLS.md:779` 已写「按 §41 这样引用即可」，实际 `docs/release-notes/0.9.1.md:17` 与记忆索引 `:25/:39` 均已误指 `docs/PITFALLS.md` 的 §44/§60，混淆已发生 | 建议改（索引定位补「§40–§61 现役条目在此，虽在 archive/ 但仍有效」） | 中 |
| 误导 | `docs/PITFALLS.md:6-13` | 「**读法**：标 **【通用】** 的坑……标 **【实例 A】/【实例 B】** 的坑…… | **【通用】** | **【实例 A】** | **【实例 B】**」（`docs/README.md:43` 亦称「每条标 **【通用】/【实例 A】/【实例 B】**」） | 全篇 40 节中 **7 节无任何标记**：§13(`:269`)、§14(`:278`)、§15(`:290`)、§16(`:302`)、§17(`:320`)、§18(`:330`)、§19(`:340`)，正文全文亦无 `【…】`；§5(`:123`) 为 `【通用机制 + 实例 B 的间隔值】`、§7(`:162`) 为 `【实例 A 的样本】`，非三类标准标记。索引「每条」与实际不符 | 建议改（补标记，或把「每条」改为「大部分」） | 中 |

## 4. 重复（Duplicate）

核查 `docs/README.md`、`README.md`、`AGENTS.md`、`docs/DOC-RULES.md`、`docs/MAINTENANCE.md` 的索引登记、正文与历史快照引用：

- `docs/README.md` 对同一目标多次出现 Markdown 链接（`DOC-RULES.md` 3 次：`:4/:26/:69`；`VERSIONING.md` 2 次：`:33/:53`；`release-notes/README.md` 2 次：`:35/:63`；`../NOTICE` 2 次：`:55/:61`）均属「正文规则说明交叉引用 + 四区索引表格 + 目录导航」不同职能；顶层 23 篇正文在索引表中各登记一次，无重复行。
- `docs/DOC-RULES.md:78-86` 明确登记 5 组「正本 ↔ 快照/历史台账」映射（MODEL-QUICK-REF / archive/OPENCODE-GO-ANALYSIS / evidence/PROGRESS.workbuddy / TOOLS 工具表 / 版本号），属于已登记的单一正本分工，不判重复。
- `docs/release-notes/README.md:6-9` 指向记忆正本 `~/.mnemon/documents/active/release-notes-e39051f5.md`（实测存在，updated_at 2026-12-17），明确本仓只保留不可替换部分，不复述公共全文；非重复。
- `docs/README.md:63` 与 `docs/release-notes/README.md` 的版本列表：前者列已发布清单、后者是 Release 说明格式正本，职能不同；非重复。

**重复：无。**

## 5. 历史快照引用抽查（reports / evidence / archive）

- `docs/reports/MODEL-SYNC-*.md` 共 33 份，`docs/reports/README.md:7-39` 逐条链接且磁盘全部存在，全仓 `check-docs.py` exit 0；仅「近 24 次」计数过期（已列【陈旧】）。
- `evidence/` 快照 `wb_panel_models.json`、`PROGRESS.workbuddy.md`、`go-model-sync-*.md` 被现行文档（`docs/MAINTENANCE.md:168-169`、`docs/SECRETS.md:42`、`evidence/README.md:13-15`）引用；前两者存在且与描述一致，`go-model-sync`「只留最近一版」描述与 25 份磁盘现状不符（已列【陈旧】）。
- `docs/archive/PITFALLS-40-61.md` 被 `docs/README.md:44`、`docs/PITFALLS.md:779`、`docs/ZGATE-LIFECYCLE.md:109,184,318` 引用；归档件内 §40–§61 完整存在；错误引用只发生在 `docs/release-notes/0.9.1.md:17`（误指 `../PITFALLS.md`）与记忆索引 `:25/:39`（已列【错误】）。
- `docs/CONSOLE.md`、`docs/reports/MODEL-SYNC-20261115-1208.md`、`docs/reports/MODEL-SYNC-20261124-1200.md` 在历史 `evidence/agent-sweep-*` 与 `PROGRESS.md` 中的旧红记录不再被现行门面/索引作为现役结论引用（磁盘 `docs/CONSOLE.md` 不存在；另两份报告存在且入库）→ 不判现行文档错误。

## 6. 统计

- 陈旧：**4** 条
- 错误：**3** 条（其中 2 条位于 `~/.mnemon` 记忆索引，系工作区 `AGENTS.md:16` 指向对象，非仓内文件）
- 误导：**2** 条
- 重复：**0** 条（无）
- 合计：**9** 条；全部带文件:行号与实测值，零无证据项。

## 7. 门禁参考（只读核对）

- 入口三件套所有相对链接实测 `RELATIVE_BROKEN=0`；`python tools/check-docs.py` exit 0（75 篇）；`python tools/check-docs.py docs/README.md` exit 0（1 篇）；`docs/README.md` 顶层 23 篇正文全部登记、零孤儿。
- 本轮仅写入 `F:\Project\ModelBus\evidence\agent-audit-modelbus.md`；未修改任何 README / AGENTS.md / docs / 代码 / 配置，未 commit / push。
