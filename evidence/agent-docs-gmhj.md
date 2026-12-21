# agent-docs-gmhj — 文档 GM/HJ 渠道收敛记录

- 时间：2026-12-21
- 范围：现役文档（docs/ 下非 archive/reports/release-notes/REVIEW 的文件）+ 根 README.md
- 目标：把 GM/HJ 描述为现役渠道的列表/表格/说明改为 OC/WB/QD/QW 四渠道；历史叙述保留史实但明确标注已移除/历史值。
- 不改：代码/配置、PROGRESS.md、gateways/、docs/archive/**、docs/reports/**、docs/release-notes/**、docs/REVIEW-2026-11-10.md、evidence/ 其他文件；未 git commit。

## 改动文件清单（共 14 份，逐处行号与改法）

### README.md（根）
- 32：zgate 分流 upstreams 由「6 个（OC/WB/QD/QW/GM/HJ）」改为「4 个（OC/WB/QD/QW；GM/HJ 已于 2026-12-21 移除）」。
- 54：环境变量清单删除已失效的 GEMINI_API_KEY/HJM_API_KEY（GM/HJ 渠道），upstream 计数 6→4，去掉 providers/gemini、providers/hajimi 的 .env.local 提及，标注 GM/HJ 已移除。

### docs/ARCHITECTURE.md（7 处）
- 4：一句话架构 upstream 数 6→4。
- 9：运行层 upstream 列表改 4 渠道并注明 GM/HJ 已移除。
- 78：约束表「三组里混着 6 个 upstream」→ 4 个。
- 104：架构树 zgate.json 配 6 个 upstream（含 GM/HJ）→ 4 个（GM/HJ 已移除）。
- 116：/health 六段 upstream → 四段。
- 161：/health 统一视图六段（含 GM/HJ）→ 四段并标注已移除。
- 175：端点表 /health 健康快照六段（含 GM/HJ）→ 四段并标注已移除。

### docs/CAPABILITY-AUDIT.md（4 处）
- 5：复算说明 HJ_PRICES 清空那条补注「HJ 渠道已于 2026-12-21 移除」。
- 313：取证覆盖层渠道列表 GM/QW/QD → QW/QD，GM 标注已移除。
- 369：§9.5 标题标注历史取证方法、GM 已移除。
- 371：史实段保留原文（该段 GM 行为为历史叙述），未误导现役；回退了误加的额外说明。

### docs/MAINTENANCE.md（6 处）
- 256：watchdog 说明「WB/GM/QD 线也走它」→「WB/QD 线」（GM 已移除）。
- 282：zgate 托管 upstream 6→4 并注明 GM/HJ 已移除。
- 283：分流上游 6 条（含 GM/HJ）→ 4 条（含标注）。
- 319：健康检查 /health 6 个渠道段 → 4 个。
- 344：reload 说明 keys.Load 六通道 → 四通道。

### docs/MODEL-ALIAS.md（1 处本轮改动）
- 577：rank 1 渠道 OC/QD/GM/HJ → OC/QD，注明 GM/HJ 已移除。
- 347：原文「QW 1 处（GM 线路已移除）」本轮盘点时已由上游并行改动标注，未再触碰；全文历史叙述（含 GM/HJ 当时行为）保留。

### docs/MODEL-VISIBILITY.md（1 处）
- 132：watchdog 说明「WB/GM/QD 线也靠它」→「WB/QD 线」。

### docs/PITFALLS.md（1 处）
- 767：事故复盘里 HJ 当时走 gemai.cc 的史实保留，补注「HJ 渠道已于 2026-12-21 移除」。

### docs/README.md（2 处，索引条目文案同步，无新增/删除文档）
- 14：MODEL-PROVIDERS 索引描述里 upstreams 6（含 GM/HJ）→ 4（标注已移除）。
- 27：ARCHITECTURE 索引描述 upstreams 6→4。

### docs/ROUTING-POLICY.md（10 处）
- 38：举例「GM 慢 + HJ 快」→「OC 慢 + QD 快」。
- 98：busyCooldownSeconds 例值 GM=10s → 历史值 GM=10s（GM 已移除）。
- 182：§8 标题「当前各渠道实际值」→「历史各渠道实际值」并注明 GM/HJ 已移除、现役仅 WB/OC/QD/QW。
- 189：§8 表 GM 行标注「已移除 2026-12-21」；删去 upstreams.GM 仍保留作兜底的现役口径，改为 2026-11-26 时状态 + 已移除。
- 190：§8 表 HJ 行标注「已移除 2026-12-21」。
- 210：§8.2 标题现役 channelPolicy 列表 WB/OC/QD/HJ → WB/OC/QD/QW。
- 221：504 冷却条「GM 已配」→「当时 GM 已配」。
- 222：池空/认证失效条「整个 GM 都不试」→「当时整个 GM 都不试」。
- 228：「500 现在会先同跳重试」→「500 当时会先同跳重试」，GM 已开 → 当时 GM 已开。

### docs/SECRETS.md（2 处）
- 125–126：删除 GEMINI_API_KEY 与 HJM_API_KEY 两行（GM/HJ 上游 keyEnv 条目，已无对应渠道）。

### docs/TOOLS.md（6 处）
- 33：zgate 分流 upstreams 6（含 GM/HJ）→ 4（标注已移除）。
- 43：caps_upstream 无元数据渠道 QD/GM/HJ/QW → QD/QW，GM/HJ 标注已移除。
- 92：chain 覆盖 upstreams 6（含 GM/HJ）→ 4（标注已移除）。
- 94：/health 6 个渠道段 → 4 个。
- 98：zgate.json 配 6 个 upstreams（含 GM/HJ）→ 4 个（标注已移除）。

### docs/TROUBLESHOOTING.md（1 处，补充发现）
- 547：router.go reload 说明 keys.Load 六通道 → 四通道（原始盘点清单未列，但属现役渠道计数残留，一并收敛）。

### docs/ZEN-FREE-INTEGRATION-PLAN.md（1 处）
- 60：upstreams 当前 6 个渠道（含 GM/HJ）→ 4 个（标注已移除）。

### docs/ZGATE-LIFECYCLE.md（1 处）
- 25：zgate.json 配 6 个 upstreams（含 GM/HJ）→ 4 个（标注已移除）。

## 保留为史实（未改）
- 明确带「历史/当时/曾/已断供/历史值，禁止照抄」口径的 GM/HJ 叙述：docs/MODEL-ALIAS.md 581、docs/ROUTING-POLICY.md 103/104/195/204、docs/ZGATE-LIFECYCLE.md 273、docs/CAPABILITY-AUDIT.md 247/371/439、docs/MODEL-PROVIDERS.md 11、docs/DSH-FIRST.md 76、docs/PITFALLS.md 759/761 等。
- 全禁改区（archive/、reports/、release-notes/、REVIEW-2026-11-10.md、evidence/ 其他）未触碰。

## 验证
- 命令：在 F:\Project\ModelBus 下 `python tools/check-docs.py`（首次裸跑中文乱码但 exit 0；随后 `$env:PYTHONIOENCODING='utf-8'; [Console]::OutputEncoding=[System.Text.Encoding]::UTF8; python tools/check-docs.py`）。
- 结果：`[OK] 74 篇文档全部通过（链接 / 锚点 / 引言块 / 孤儿）`，退出码 0。
- 说明：预期中的 2 条既有报错（未跟踪的同步报告）本次未出现，属并行分支已修，非本轮改动引入；本轮无新增断链。
- docs/README.md 索引：无新增/删除文档，仅同步条目文案，check-docs 孤儿检查通过。
- git status 中 PROGRESS.md、gateways/、tools/、tests/ 等改动属并行分支，本轮未触碰。

## 遗留问题
- 无。
