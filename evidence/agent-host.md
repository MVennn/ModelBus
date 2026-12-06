# 分片 audit-host：宿主改动面 + AI 守卫/门禁脚本

> 取证时间 2026-12-06 00:39–00:55 (+08:00)｜只读，未改任何文件｜宿主 v0.2.2-rc.5｜工作区 <REPO>
> 口径：每条按「对象路径 / 现象 / 根因或判据 / 建议动作 / 风险」，数字与命令输出均为实测。

## 结论速览

- 宿主是 **purge 换包后的松散 app 树态**（`app/` 在、`app.asar` 不在、`app.asar.purge-bak` 209,083,008 B 留作回滚），不是官方密封 asar 态；`dsh-host-integrity.mjs` exit 0，59 文件/56 备份与 2026-12-03 基线逐文件一致。
- 45 个 `.mjs` 脚本零孤儿：全部至少被索引或文档点名；14 个 `check-*.mjs` 中 10 个已接进聚合器 `check-all-gates.mjs`。
- **3 个门禁当下常红**：`check-kouling-index`（3 条断链，根因在脚本名字索引未覆盖 `~/.dsh/templates`）、`check-tools-index`（5 个未登记，含活跃门禁 `check-memory-conflicts.mjs`）、`check-memory-conflicts`（C5 教训库 kind 缺 1 条）。
- 1 个**环境依赖误报**：`check-delegation-consistency.mjs:11` 用 `USERPROFILE||HOME` 拼路径，env 为空时 7/7 假 FAIL。
- 未接线候选 2 个（`check-progress-uniq` / `check-workspace`，规则仍在、只差挂进聚合器），非作废。

---

## 第 1 类：宿主改动面

### H1 宿主安装形态

- **对象路径**：`~\AppData\Local\Programs\DeepSeekRuntime\resources`（`DeepSeekRuntime` 是指向 `~\AppData\Local\Programs\deepseek harness` 的 junction，官方目录名实为 16 字符的 `DeepSeek Harness`）
- **现象**：目录 9 项 —— `app/`（DIR，mtime 2026-11-30T01:35）、`app.asar.purge-bak`（209,083,008 B，2026-11-18T11:34）、`app-update.yml`（306 B）、`app.asar.unpacked/`、`runtime/`、`default_app.asar`、`elevate.exe`、`icon.png`、`tray.ico`；**`app.asar` 不存在**。
- **根因或判据**：purge 换包助手接管后保留展开 app 树、把原 asar 改名 `*.purge-bak`；官方密封态应只有 `app.asar` 而无 `app/`。两种形态都属预期（patch-audit 技能 §二.1）。
- **建议动作**：按松散态逐文件体检；`app.asar.purge-bak` 保留作回滚件，不清理。
- **风险**：官方更新时展开树与 asar 会同时存在，容易被误判成「密封态」而跳过补丁面；每次升级都要重打补丁链。

### H2 宿主完整性体检结果

- **对象路径**：`~\.dsh\tools\dsh-host-integrity.mjs` + 基线 `~\.dsh\state\host-integrity.json`
- **现象**：`exit=0`，输出 `baseline 2026-12-03T02:52:21.037Z v0.2.2-rc.5 files=59 baks=56 / current v0.2.2-rc.5 files=59 baks=56 asarPresent=false / OK 宿主改动面与基线一致`。
- **根因或判据**：基线 `root=~\AppData\Local\Programs\DeepSeekRuntime\resources`、`hostVersion=0.2.2-rc.5`；脚本头注释声明覆盖 58 处（55 个改动文件 + 2 个新增模块 + `runtime/cli/bin/dsh.cmd`），BASE 里 `files` 逐文件 sha。当前无未登记改动。
- **建议动作**：无；后续任何宿主补丁落地后按脚本注释跑 `--snapshot` 重建基线再体检。
- **风险**：断言只覆盖 `app/` 树，`asarPresent=false` 只记录不判失败 —— asar 若异常丢失同样报 OK；`findRoot()` 用「名字长度 16 + 第 8 字符是空格」硬认目录，别名 `DeepSeekRuntime`（15 字符）被跳过，靠官方名 `DeepSeek Harness` 命中，改名/换装路径即失效。

### H3 宿主版本一致性

- **对象路径**：`…\resources\app\package.json`
- **现象**：`@deepseek-ai/dsh-desktop` v0.2.2-rc.5，与基线 `hostVersion` 一致。
- **根因或判据**：版本相同 + 文件集合 59/56 一致 → 当前宿主未跨版本漂移。
- **建议动作**：无。
- **风险**：无（版本核对仅字符串级，不校验 asar 内部）。

---

## 第 2 类：AI 守卫 / 门禁脚本

### S1 脚本全清单

- **对象路径**：`~\.dsh\tools\`
- **现象**：脚本类文件 53 个 = `.mjs` 45 + `.ps1` 4 + `.cmd/.vbs` 4；其中 `check-*.mjs` 14 个；另有 7 个 `.bak` 副本（`check-answer-format.mjs` 6 个 + `check-pipeline-gate.mjs.bak-audit`）。清单见文末附录。
- **根因或判据**：以 `readdir` 现读 + `statSync` 取大小/mtime，未用记忆。
- **建议动作**：7 个 `.bak` 移入 `~/.dsh/.archive/backups/`（check-kouling-index 只查 on-demand 目录，不覆盖 tools/）。
- **风险**：备份与现役同名易被人肉误跑成门禁（`-bak` 后缀不被 `check-*.mjs` 匹配，暂无功能影响）。

### S2 引用接线判定

- **对象路径**：`~\.dsh\tools\check-all-gates.mjs:14-30`；`…\.dsh\profiles\desktop\cordis.patch.yml`；`…\.dsh\AGENTS.md`
- **现象**：聚合器接线 10 项 —— `check-pipeline-gate`、`check-delegation-consistency`、`check-contract-drift`、`check-skill-hygiene`、`check-memory-hygiene`、`procedures-audit`、`build-procedures-index --check`、`check-kouling-index`、`check-tools-index`、`search-gate-audit`（+ 带 `--answer` 时 `check-answer-format`）。计划任务 `\DSH-patch-guard`（Ready）→ `wscript //B patch-guard-hidden.vbs` → `patch-guard.cmd` → `patch-guard.mjs --heal --quiet`（日志 `%USERPROFILE%\.dsh\logs\patch-guard.out`，1 MB 轮转）。`cordis.patch.yml` 内无任何门禁 `.mjs` 路径引用（只有正文提到 `check-answer-format.mjs` 名字，line 431）。AGENTS §5 点名 `check-contract-drift` / `check-pipeline-gate` / `pipeline-selfcheck` / `patch-guard`。
- **根因或判据**：按「是否被 cordis.patch.yml / 计划任务 / AGENTS / 技能/索引文档 / 其他脚本」五处现读引用统计。
- **建议动作**：无。
- **风险**：`patch-guard.state.json` 内容为 `{}` —— 自愈状态未落盘，若 `patch-guard.mjs` 依赖该文件会静默空转（需修分片确认，不属本轮范围）。

### S3 常红门禁与静默失效（实测 exit code）

- **对象路径**：`check-kouling-index.mjs`（exit=1）
  - **现象**：3 条断链 —— `CONTRACT-SSOT.md -> templates/opening.md`、`CONTRACT-SSOT.md -> templates/final-answer.md`、`progress.md -> templates/opening.md`；`索引表 46 行`。
  - **根因或判据**：骨架真实位置是 `~\.dsh\templates\{opening,final-answer}.md`（已实测存在），而 `check-kouling-index.mjs:24-41` 的 `okRef` 只用 `walk(skills)` + `walk(procedures)` 建 basename 集，不扫 `~/.dsh/templates` → 永久 FAIL（检查器指向不存在的命名空间）。
  - **建议动作**：`okRef` 增补 `walk(DSH/templates)`（或对 `templates/` 前缀按 DSH 根解析）。
  - **风险**：常红门禁会让 `check-all-gates` 永远 exit 1，真实红被淹没。
- **对象路径**：`check-tools-index.mjs`（exit=1）
  - **现象**：`磁盘有脚本但索引未登记 5 项: check-memory-conflicts.mjs, dsh-pnpm.mjs, patch-retarget.mjs, profile-store-check.mjs, lib/pnpm-host.mjs`。
  - **根因或判据**：新增脚本落地未同步 `skills/on-demand/TOOLS-INDEX.md`（该表标注生成日期 2026-11-26，磁盘脚本 mtime 已到 2026-12-04）。
  - **建议动作**：按脚本头注释重生成该表；`check-memory-conflicts.mjs` 是 AGENTS §8 点名的活跃门禁，优先登记。
  - **风险**：未登记脚本在下一轮「大扫除」按孤儿判定会被误删。
- **对象路径**：`check-memory-conflicts.mjs`（exit=1）
  - **现象**：`FAIL C5 教训库与卡索引 无 kind 1 条 / verdict: FAIL 1（6 项）`。
  - **根因或判据**：`lessons/lessons.json` 中有 1 条教训缺 `kind` 字段，门禁按 schema 判红。
  - **建议动作**：补齐该条 `kind`（属记忆写侧，交 mnemon 分片）。
  - **风险**：教训库写入通道若持续不写 kind，每轮收尾都会红。
- **对象路径**：`check-delegation-consistency.mjs:11`（环境依赖假 FAIL）
  - **现象**：正常 env 下 `PASS 7 / 7`（cwd=`~`）；env 被清空时 `FAIL 7 / PASS 0`，报 `文件缺失 .dsh\AGENTS.md`、`.dsh\skills\on-demand\delegation.md` 等 7 条。
  - **根因或判据**：`const HOME = process.env.USERPROFILE || process.env.HOME || "";` → 空 env 时 HOME=""，`path.join("", ".dsh", …)` 变相对路径，按 cwd 解析。
  - **建议动作**：改 `os.homedir()` 兜底（同目录其他脚本均用 `os.homedir()`）。
  - **风险**：任何清 env 的调度器（run_code/服务/任务计划）跑聚合器都得 7 条假红。
- **对象路径**：`check-pipeline-gate.mjs`（瞬时 exit=1，已自愈）
  - **现象**：00:40 首跑 `FAIL §13_开工复述 (现读措辞未命中)`、`FAIL coverage=36/37 missing=没有第二次机会`、`WARN injection=stale`，exit=1；00:44 复跑 exit=0，仅余 `WARN injection=stale`。
  - **根因或判据**：`AGENTS.md` 与 `cordis.patch.yml` mtime 均为 `2026-12-05T16:41`，会话中正被重写；磁盘现存 §13 已含「开工复述」「阶段可见」等锚点，但**全文已无「没有第二次机会」**（GATE 覆盖 36/37）。
  - **建议动作**：重写后重跑 `--snapshot`/重载快照消 `injection=stale`；`没有第二次机会` 锚点已随 AGENTS 删句，需在门禁覆盖表里同步删/替换该点。
  - **风险**：文件写入与门禁读并行 → 间歇性红；覆盖表与正本漂移后门禁会长期 36/37。
- **对象路径**：`check-answer-format.mjs` / `check-redact.mjs`（exit=2）
  - **现象**：仅缺参数时打印 usage 退出 2，属设计行为，非缺陷。
  - **根因或判据**：两脚本要求 draft 文件入参。
  - **建议动作**：无。
  - **风险**：聚合器只带 `--answer` 才跑格式门禁，日常不会误报。
- **其余实测**：`check-contract-drift` exit 0（15 契约 / 51 文件 / 命中 0）；`check-skill-hygiene` exit 0（29 技能，INFO 4）；`pipeline-selfcheck` exit 0（8 项全过）；`check-patch-audit` exit 0（六类入口 + 四脚本在位）；`check-progress-uniq` / `check-workspace` exit 0；`gate-coverage-audit` exit 1（短任务开工率 9% < 阈值 50，属仪表盘读数）。

### S4 孤儿 / 已作废候选

- **对象路径**：`check-progress-uniq.mjs`（2.8 KB，2026-11-26）
  - **现象**：活跃引用仅 1 处 —— `skills/on-demand/TOOLS-INDEX.md`；不接聚合器、无口令点名。
  - **根因或判据**：判据是 L8「每仓至多一份 PROGRESS.md」，该规则仍写在 `AGENTS.md §13 ⑤`，脚本本身 exit 0（扫描 `F:\Project`，跳过 junction/reparse）。
  - **建议动作**：并入 `check-all-gates` 或明写「手动跑」；规则未废，**不作废**。
  - **风险**：留着不接线等于规则无人执行；删掉会丢 L8 的机器判据。
- **对象路径**：`check-workspace.mjs`（3.3 KB，2026-11-26）
  - **现象**：活跃引用仅 TOOLS-INDEX 一行；不接聚合器。
  - **根因或判据**：L7 工作区注册表自洽校验仍有效，实测 exit 0（`workspace.json` 可解析、unit 头正常）。
  - **建议动作**：同上，挂聚合器。
  - **风险**：手改 `workspace.json` 后无自动哨兵。
- **对象路径**：`gate-coverage-audit.mjs`（5.9 KB，2026-12-03）
  - **现象**：仅 TOOLS-INDEX 引用；exit 1 是覆盖率读数（短任务档 70 会话开工 9%），不是门禁失败。
  - **根因或判据**：仪表盘脚本，exit code 语义与门禁不同。
  - **建议动作**：在索引里注明「读数脚本，exit≠门禁」。
  - **风险**：被当门禁挂进聚合器会让聚合恒红。
- **对象路径**：`.mjs` 零引用面
  - **现象**：45 个 `.mjs` 全部 ≥1 活跃引用，**无零引用孤儿**；低引用（1 处）者：`check-progress-uniq`、`check-workspace`、`delegation-usage`、`gate-coverage-audit`、`plugin-update`。
  - **根因或判据**：逐脚本在 `~/.dsh` 活跃树（排除 `.archive/.work/backups/evidence/lessons`）现读 grep 统计。
  - **建议动作**：`delegation-usage` / `plugin-update` 维持现状（按需工具）。
  - **风险**：无。

### S5 未解决项（交主代理 / 其他分片）

- `check-kouling-index` 3 断链：只读分片不改脚本，需在写侧补 `walk(templates)`。
- `check-tools-index` 5 未登记：需重生成 `TOOLS-INDEX.md`（写侧）。
- `check-memory-conflicts` C5：缺 `kind` 的 1 条教训，属 `lessons.json` 写侧。
- `check-delegation-consistency.mjs:11` env 兜底：一行改动，未做（只读）。
- `patch-guard.state.json` 为 `{}`：自愈状态是否空转未验证，需读 `patch-guard.mjs` 确认（本分片未展开）。

---

## 附录：tools/ 脚本清单（53 个，现读）

| 文件 | 大小 | 最后修改 |
| --- | --- | --- |
| `asar-read.mjs` | 1.6 KB | 2026-11-26 |
| `build-procedures-index.mjs` | 2.6 KB | 2026-11-26 |
| `check-all-gates.mjs` | 3.9 KB | 2026-12-03 |
| `check-answer-format.mjs` | 31.6 KB | 2026-12-05 |
| `check-contract-drift.mjs` | 5.5 KB | 2026-11-26 |
| `check-delegation-consistency.mjs` | 3.2 KB | 2026-11-27 |
| `check-kouling-index.mjs` | 3.9 KB | 2026-12-05 |
| `check-memory-conflicts.mjs` | 5.6 KB | 2026-12-03 |
| `check-memory-hygiene.mjs` | 49.0 KB | 2026-11-27 |
| `check-patch-audit.mjs` | 1.7 KB | 2026-11-27 |
| `check-pipeline-gate.mjs` | 12.3 KB | 2026-12-03 |
| `check-progress-uniq.mjs` | 2.8 KB | 2026-11-26 |
| `check-redact.mjs` | 2.9 KB | 2026-11-30 |
| `check-skill-hygiene.mjs` | 30.4 KB | 2026-12-02 |
| `check-tools-index.mjs` | 2.4 KB | 2026-11-26 |
| `check-workspace.mjs` | 3.3 KB | 2026-11-26 |
| `cleanup-log.mjs` | 1.4 KB | 2026-11-27 |
| `delegation-usage.mjs` | 2.2 KB | 2026-11-15 |
| `demote-throttled-hop.mjs` | 0.7 KB | 2026-11-05 |
| `dsh-asar-handoff.cmd` | 0.6 KB | 2026-11-14 |
| `dsh-asar-handoff.mjs` | 16.2 KB | 2026-11-11 |
| `dsh-asar-recover.cmd` | 0.2 KB | 2026-11-11 |
| `dsh-asar-recover.mjs` | 3.2 KB | 2026-12-03 |
| `dsh-asar-restore.ps1` | 1.5 KB | 2026-11-26 |
| `dsh-client-reload.ps1` | 5.2 KB | 2026-11-26 |
| `dsh-host-integrity.mjs` | 8.0 KB | 2026-11-30 |
| `dsh-pnpm.mjs` | 0.9 KB | 2026-12-04 |
| `dsh-ui-refresh.mjs` | 12.9 KB | 2026-11-26 |
| `dsh-unlock.ps1` | 2.3 KB | 2026-11-05 |
| `entry-triage.mjs` | 4.5 KB | 2026-11-21 |
| `gate-coverage-audit.mjs` | 5.9 KB | 2026-12-03 |
| `install-local-plugin.mjs` | 6.7 KB | 2026-11-26 |
| `lean-output.mjs` | 1.4 KB | 2026-12-03 |
| `mnemon-gate-all.mjs` | 1.8 KB | 2026-11-27 |
| `patch-guard-hidden.vbs` | 0.2 KB | 2026-11-11 |
| `patch-guard.cmd` | 0.6 KB | 2026-11-26 |
| `patch-guard.mjs` | 12.3 KB | 2026-11-12 |
| `patch-retarget.mjs` | 3.0 KB | 2026-12-04 |
| `pipeline-selfcheck.mjs` | 3.6 KB | 2026-12-03 |
| `plugin-update.mjs` | 4.6 KB | 2026-11-26 |
| `procedures-audit.mjs` | 10.8 KB | 2026-11-26 |
| `procedures-probe.mjs` | 14.1 KB | 2026-11-26 |
| `procedures-review.mjs` | 12.1 KB | 2026-11-26 |
| `profile-store-check.mjs` | 2.1 KB | 2026-12-04 |
| `purge-hide-revert.mjs` | 4.7 KB | 2026-11-12 |
| `read-sanitized.mjs` | 2.6 KB | 2026-11-25 |
| `scan-sessions.mjs` | 15.5 KB | 2026-11-26 |
| `search-gate-audit.mjs` | 16.7 KB | 2026-11-26 |
| `shot-host-window.ps1` | 2.6 KB | 2026-11-26 |
| `skill-usage-audit.mjs` | 5.7 KB | 2026-11-27 |
| `sync-doc-index.mjs` | 8.2 KB | 2026-12-03 |
| `verify-patches.mjs` | 5.0 KB | 2026-11-26 |
| `win-spawn-hidden.mjs` | 5.4 KB | 2026-11-26 |
