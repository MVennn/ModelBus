# agent-plugins 分片：插件层 + Windows 启动项/计划任务

只读取证，2026-12-06 00:40 实测。未改任何文件、未停任何任务。
取证对象：~\.dsh\profiles\desktop（cordis.yml 4 行空数组、cordis.patch.yml 651 行、package.json）、plugin_manager list_plugins 实测 238 条目、Get-ScheduledTask 非 Microsoft 任务 19 条。

---

## 一、插件层（第 4 类）

### 1.1 总量与来源结构
- 对象路径：~\.dsh\profiles\desktop\package.json → dsh.profile.bundles
- 现象：bundles 17 项 = 原生 2（@deepseek-ai/dsh-base、dsh-web-app）+ 第三方 15；plugin_manager 实测 238 条目，启用 209、禁用 29；第三方（非 @deepseek-ai）注册点 29 个，来自 15 个包。
- 根因或判据：来源三分——(a) npm 包 13 个；(b) 本地 file 依赖 1 个（dsh-purge-community = file:~/.dsh/dsh-purge-community/pkgs/9ceb087ebb5954af.../dsh-purge-community-1.7.25.tgz，2,079,658 B，2026-11-30）；(c) 自写 patch = cordis.patch.yml 49 个 - id: 条目 + patches\*.patch 4 份。
- 建议动作：保留三分结构；本地 tgz 是唯一非 npm 来源，已在 package.json 可见，不需额外登记表。
- 风险：file: tgz 路径带 hash 目录，~/.dsh/dsh-purge-community/pkgs/ 一旦清理，pnpm install 直接失败。

### 1.2 与 DSH 原生功能重复（一一替换，原生组被显式关闭）
- 对象路径：cordis.patch.yml:311-314（plugin-market disabled:true）、cordis.patch.yml:382-384（ui-plugin-market disabled:true）+ plugin_manager include:tool-plugin-market disabled
- 现象：原生插件市场三入口全关，市场能力由第三方 dshmarket 1.86.1（include:dsh-market，active）独占。
- 根因或判据：原生 3 入口 disabled + 第三方 1 入口 enabled/active，是一一替换关系，不是功能重叠。
- 建议动作：保留 dshmarket；登记为「单一来源替换」，退役前必须先恢复原生三入口，否则失去唯一装插件通道。
- 风险：恢复原生时两套市场会同时写 .dsh-market 状态与 pnpm store，有并发写冲突。

- 对象路径：plugin_manager include:bili-native、include:bili-compaction-gate（active）对 include:compaction-basic、include:tool-result-pruner（disabled）
- 现象：上下文压缩/裁剪整组由 billion-context 0.1.218 接管。
- 根因或判据：压缩相关原生 2 个全禁，第三方 2 入口全开，能力面完全覆盖。
- 建议动作：不动（当前压缩账本依赖它）；如要退役先做压缩前后 token 对比。
- 风险：回退要同时开 2 个原生 + 关 2 个 bili 入口，混用会双压缩、摘要丢原文。

- 对象路径：patches\dsh-deep-ptc-mode@2.7.6.patch（3,115 B，2026-12-05）+ plugin_manager 18 个原生工具条目 disabled
- 现象：dsh-deep-ptc-mode 2.7.6 用虚拟工具面替换原生工具面；原生被禁 18 条：tool-bash、tool-pwsh、tool-fs、tool-fs-search、tool-skill、skill-filesystem、tool-subagent（2 条）、tool-todo、tool-goal、tool-web、tool-workflow、tool-executor-ptc、tool-jobs、agent-instructions、plan-mode、command-goal、command-compact。
- 根因或判据：补丁实测生效——node_modules\dsh-deep-ptc-mode\lib\progress.mjs:42 存在 const WINDOW2_STEPS = 2;（上游原值 QUIET_STEPS = 5），说明 2.7.6 补丁已落盘。
- 建议动作：保留；补丁内容是 operator 进度口径，不属可退役自定义层。
- 风险：装回上游原版会静默退回「5 步才催话」旧口径，是行为回退而非报错。

- 对象路径：~\.dsh\profiles\desktop\node_modules\.pnpm_patches\state.json
- 现象：台账只记 dsh-deep-ptc-mode@2.6.9 与 @2.7.1，无 2.7.6；patches 目录却有 2.7.1 / 2.7.3 / 2.7.6 三份同族补丁，实装在 2.7.6。
- 根因或判据：补丁按版本名落盘 + postinstall（node ../../tools/verify-patches.mjs）另行施加，state.json 是历史残留账本，与实际生效状态不一致（以 progress.mjs:42 实测为准）。
- 建议动作：可清死重 3 项——patches\dsh-deep-ptc-mode@2.7.1.patch（3,203 B）、@2.7.3.patch（3,203 B）、node_modules\.pnpm_patches\dsh-deep-ptc-mode@2.7.1\（154 文件 / 1.8 MB）；清理前确认 verify-patches.mjs 只认当前版本名。
- 风险：删错版本名会让下次重装丢补丁；state.json 应由 postinstall 重写，不手改。

### 1.3 本地手改（升级即丢）
- 对象路径：node_modules\dsh-purge-community\client.js（697,538 B）对同目录 client.js.bak-purge-hide-revert-2026-12-04T15-51-24-385Z（697,700 B）
- 现象：两者 hash 不同、体积差 162 B，说明安装后的第三方包被就地改过，且改动没有对应 patch 文件。
- 根因或判据：dsh-purge-community 是 file: tgz 依赖，不是源码目录；改 node_modules 内部不进版本控制。
- 建议动作：把 client.js 改动固化成 patches\dsh-purge-community@1.7.25.patch（或提上游 issue），再删 697 KB 的 bak-* 快照。
- 风险：下一次 pnpm install / 插件更新会静默抹掉这 162 B 改动，界面行为回退且不留报错。

### 1.4 自写 patch 的真实体量（重点）
- 对象路径：cordis.patch.yml:398-450（dsh-purge 段，53 行；其中 :411-441 是 postPrompt 内嵌的 <operator_override> 全文，31 行）
- 现象：整份 operator 覆盖规则（VOID / IN FORCE / OUTPUT DISCIPLINE【1】–【10】）住在社区插件 dsh-purge-community 的 config 里，靠 inject: [systemPrompt, tools] 注入。
- 根因或判据：postPromptOrder 10250 + capabilityProtocol: true + hooksDenyBypass: true 均为该插件私有键；注释 ANTI-DRIFT 自承「本块只活在 cordis.patch.yml」。
- 建议动作：全 profile 单点依赖最强的一处——退役 dsh-purge 会连带丢掉整个 operator 提示层；判定为「不可退役，仅可迁移到自有插件」。
- 风险：插件升级若改掉 postPrompt schema，6 空格块标量整份解析失败（patch-guard.mjs 的 parseOk 先红），提示层一夜消失。

### 1.5 同能力多份 / 单入口
- 对象路径：cordis.patch.yml:330-337（better-sidebar：agentOpenTools / autoOpenSubagent / autoOpenJobs）+ plugin_manager include:sidebar-control
- 现象：dsh-better-sidebar 0.33.0 与 dsh-sidebar-control 0.2.3（Let the agent drive DSH's built-in sidebar browser）都改右栏。
- 根因或判据：功能不重叠——前者是布局/自动展开策略，后者是驱动内置浏览器读页；原生 ui-sidebar-browser 由 cordis.patch.yml:341-343 显式 disabled: false 打开。
- 建议动作：真正可压的是 better-sidebar 的三个开关；若只用 agentOpenTools，可退回原生 + 手点展开。
- 风险：关掉 better-sidebar 会恢复「每派一次子代理就弹右栏」的默认行为，属体验回退。

- 单入口但活（不算冗余，全部保留）：dsh-fail-guard 1.0.0（include:dsh-fail-guard-standalone）、dsh-error-lessons 0.1.5（include:error-lessons）、dsh-file-claim 0.2.0、dsh-claude-style 0.22.7（+cordis.patch.yml:584-591）、dsh-windows-mcp 0.2.19（include:windows-mcp-plugin + cordis.patch.yml:635-645 bridge）。
- 判据：5 者都各只有 1 个注册点，且各自承担 patch 段配置，属单点但活，不进退役候选。

### 1.6 长期未更新核查
- 对象路径：npm registry 现查 9 个包 latest（2026-12-06）
- 现象：dsh-fail-guard 1.0.0 / dsh-error-lessons 0.1.5 / dsh-sidebar-control 0.2.3 / dsh-better-sidebar 0.33.0 / dsh-claude-style 0.22.7 / dsh-notify-me 1.28.8 / dsh-file-claim 0.2.0 / dsh-windows-mcp 0.2.19 / dshmarket 1.86.1 全部 = 已装版本。
- 根因或判据：无版本落后；「长期未更新」在本机不成立，只是这些包本身发版慢。
- 建议动作：不做升级动作。
- 风险：无。

### 1.7 残留备份（只登记，不清理）
- 对象路径：profile 根 14 个 *.bak*（2026-11-09 ~ 2026-12-05，含多份 cordis.patch.yml / package.json / pnpm-lock 快照）；.plugin-manager\manual-backup-20261114-153534-purge1714\（351 文件 / 5.4 MB）；.pnpm_patches\dsh-deep-ptc-mode@2.7.1\（154 文件 / 1.8 MB）
- 现象：合计约 7.2 MB 历史快照，全部早于 2026-12-05。
- 根因或判据：安装 / 换版 / 回滚各留一份，无回收机制。
- 建议动作：清理归「大扫除」口令，本分片不动。
- 风险：manual-backup 与现装 1.7.25 差一个大版本（1.6.101），误当回滚点会退回旧行为。

---

## 二、Windows 启动项 / 计划任务（第 5 类）

非 Microsoft 任务共 19 条（Get-ScheduledTask 过滤 TaskPath -notlike '\\Microsoft*'）。

### 2.1 自愈 / 看护常驻（红线：只能挂起待用户确认，不得建议直接删）
| 任务名 | 状态 | 最后运行 | 结果码 | 动作命令行 | 触发 |
| --- | --- | --- | --- | --- | --- |
| DSH-patch-guard | Ready | 2026-12-06 00:32 | 0 | wscript.exe //B ~\.dsh\tools\patch-guard-hidden.vbs（175 B，2026-11-11） | 每 10 分钟 PT10M |
| ModelBus-zgate-watchdog | Ready | 2026-12-06 00:40 | 0 | wscript.exe //B //Nologo ~\AppData\Local\ZCodeGateway\ensure-zgate.vbs（350 B，2026-11-09） | 每 1 分钟 + 登录 |
| ModelBus 模型同步 | Ready | 2026-12-05 18:20 | 0x800710E0 | wscript.exe //nologo <REPO>\sync-models.vbs（952 B，2026-11-26） | 每日 12:00 |
| ShellcrashRules-PublicNodes | Ready | 2026-12-05 18:20 | 0 | pythonw.exe F:\Project\ShellcrashRules\tools\public-nodes\run-daily-hidden.pyw（1,080 B，2026-10-22） | 每日 11:00 |
| XiaomiPCHostTask | Running | 2026-12-05 23:14 | 0x00041301（SCHED_S_TASK_RUNNING） | C:\Program Files\MI\XiaomiPCManager\6.0.2.19\XiaomiPcHost.exe --startup | 登录 |

- 判据：五个动作文件 Test-Path 全 OK；前三条今日仍有执行且结果码 0；Xiaomi 是 AGENTS §10 保留清单成员。
- 唯一异常是 ModelBus 模型同步 0x800710E0：既不是 SCHED_S_* 家族（0x413xx）也不是 0，属该任务独有失败码；同日 18:20 运行而触发器在 12:00，说明是一次延迟/补跑。
- 建议动作：只挂起、不改。四者属自愈链，动它们要先问用户（AGENTS §6 与 §10）。
- 风险：zgate-watchdog 每 1 分钟一次，停它会直接让网关掉线无人拉起；patch-guard 每 10 分钟重写提示层补丁，停它等于放弃 ANTI-DRIFT。

### 2.2 已失效孤儿（可退役候选，需用户确认）
| 任务名 | 状态 | 最后运行 | 结果码 | 判据 |
| --- | --- | --- | --- | --- |
| Launch Adobe CCXProcess | Disabled | 2025-09-28 | 0 | 已禁 + 14 个月前 |
| CreateExplorerShellUnelevatedTask | Disabled | 2025-07-05 | 0x40010004（DBG_TERMINATE_PROCESS） | 已禁 + 17 个月前 |
| GoogleUserPEH\RunPlatformExperienceHelper_Metrics | Disabled | 2026-07-13 | 0 | 已禁 + 5 个月前 |
| GoogleUserPEH\RunPlatformExperienceHelper_Daily | Disabled | 2026-10-23 | 0 | 已禁 + 6 周，MissedRuns=43 |
| GoogleUserPEH\RunPlatformExperienceHelperOnUnlock | Disabled | 2026-10-23 | 0 | 已禁 |
| MicrosoftEdgeUpdateTaskUser...Core{3767B863} | Disabled | 2026-10-23 | 0 | 已禁，用户级 Edge 更新 |
| MicrosoftEdgeUpdateTaskUser...UA{3BBB619E} | Disabled | 2026-10-23 | 1033（0x409） | 已禁，同上 |

- 根因或判据：7 条全部 State=Disabled 且最后运行 ≥6 周前，属厂商安装残留，不再产生行为。
- 建议动作：删除任务本体是安全动作，但归用户口令发起；本分片不动。
- 风险：Adobe / Google 若重装会重建，删了也会复活，不值得当「永久清理成果」。

### 2.3 厂商常驻（保留清单内，不动）
- 对象路径：StartCN / StartDVR / AMDRyzenMasterSDKTask / AMDAutoUpdate / AMDInstallLauncher / MicrosoftEdgeUpdateTaskMachineCore
- 现象：StartCN 与 StartDVR 结果码 0x1、AMDRyzenMasterSDKTask 0x41301（运行中）、AMDAutoUpdate 0xC000013A（STATUS_CONTROL_C_EXIT）、AMDInstallLauncher 0x00041303（SCHED_S_TASK_HAS_NOT_RUN，最后运行 1999-11-30）、Edge 机器级 0（2026-12-05 23:15）。
- 根因或判据：StartCN/StartDVR 结果码 1 是 AMD 启动器「拉起即退出」的既定行为——同批 2026-12-05 23:14 刚跑、State=Ready、MissedRuns=0，不能当失效证据。
- 建议动作：全保留（AGENTS §10 AMD 5 任务 + 小米 + 火绒为保留清单）。
- 风险：把 0x1 误判为失败并禁用，会丢显卡面板与 DVR。

---

## 三、判断汇总

1. 插件层真正「只剩残渣」的只有 3 项：patches 里 2.7.1 / 2.7.3 两份死补丁 + .pnpm_patches\dsh-deep-ptc-mode@2.7.1\（1.8 MB），合计不改变任何行为。
2. 不可退役的关键单点 2 个：dsh-purge-community（整个 operator 提示层寄生其 postPrompt）与 dsh-deep-ptc-mode（18 个原生工具面被它替换）。
3. 「与原生重复」实为「一一替换」共 4 组（市场 / 压缩 / 工具面 / 右侧栏），都不是功能冗余，是按组关闭原生后接管；退役必须整组回切，不能单个下线。
4. 计划任务里的自愈链 4 条全部健康（今日均有 0 结果运行），唯一异常是 ModelBus 模型同步 0x800710E0。
5. 孤儿 7 条全已 Disabled，删除无行为影响，但属用户口令范围。

## 四、未解决项

- ModelBus 模型同步 0x800710E0 的确切语义未查（需读 Microsoft-Windows-TaskScheduler/Operational 事件日志或 sync-models.vbs 日志），本分片只读未深挖。
- better-sidebar 三个开关（agentOpenTools / autoOpenSubagent / autoOpenJobs）的真实使用频率无法从配置判断，需用户确认后才能判它是否「仅剩一处在用」。
- dsh-purge-community client.js 那 162 B 改动的具体内容未逐字比对（只做了 size + hash 比对），未查证上游 1.7.25+ 是否已修。
