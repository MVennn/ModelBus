# agent-memory · 第 6 类「口令 / 记忆 / 卡库」只读取证

> 取证时点 2026-12-06 00:40–00:42（+08），全程只读：未改任何文件、未删任何东西、未重启进程、未动 profiles 与 mnemon。根目录 `~\.dsh`。
> 一句话：卡库 69 张全部合规（最大 3071 B）、索引 24 条链接零死链；真正红的只有三处——文档索引与正文失同步（D1/D3）、口令索引门禁 3 条假红、README 索引表被一行列表劈成两段。

| 对象路径 | 现象 | 根因或判据 | 建议动作 | 风险 |
| --- | --- | --- | --- | --- |
| `~\.dsh\procedures\*.md`（73 个 md） | 69 张真卡最大 3071 B，无一超 3072 B；3 个库级文件超限：INDEX.md 23395 B、_inbox.md 10164 B、_layers.md 4404 B | `procedures-audit.mjs` exit=0「69 张 / 162.6 KB / P0 0 / P1 0」；INDEX 是 `build-procedures-index.mjs` 生成物、_layers 是分层表、_inbox 是收件箱，均不属卡判据 | 不按卡压；INDEX 禁手改，再造用生成器；_inbox 按 30 天规则观察（最新行 2026-12-04，未到期） | 低 |
| `~\.dsh\procedures\_inbox.md:17` | 证据指针写成 `<WS>\evidence\...`，实测不存在；`_merged` 下无 evidence 目录 | 双向实测 exists=false；AGENTS §2 视图目录禁止落产物，审计分片应指真实项目根 | 改指 `<REPO>\evidence\` 下真实分片，或删掉该断言里的路径 | 中 |
| `~\.dsh\skills\on-demand\README.md:14` | 24 条链接 0 死链，但第 14 行一行 `- 流水线反查…` 插在表内，把索引表劈成两段：15–22 行 8 行成了无表头表格 | 实测 100 行 / 24 links / 0 dead；第 14 行是列表项而非表行，门禁只读文本所以不报 | 把该行移到表格之前或之后，或并成一条表行 | 中 |
| `~\.dsh\tools\check-kouling-index.mjs` exit=1 | 3 条 FAIL 全是假红：`CONTRACT-SSOT.md -> templates/opening.md`、`CONTRACT-SSOT.md -> templates/final-answer.md`、`progress.md -> templates/opening.md` | 脚本 33–34 行 names 集合只 walk `skills/` 与 `procedures/`，缺 `templates/`；实测 `~/.dsh/templates/opening.md`、`final-answer.md` exists=true；70 行按 basename 认引用不按源目录解析；73 行只豁免首列 slug 表，CONTRACT-SSOT.md:24–32 废弃表里的旧措辞被当活指针 | walk 补 `DSH\templates` 与 `DSH\docs`；废弃表行豁免；按引用源目录 resolve | 高 |
| `~\.dsh\tools\check-memory-hygiene.mjs` exit=1 | PASS 30 / FAIL 2；D1 `sizeMismatch=1`、D3 `mismatched=["dsh-宿主补丁-全景审计与三通道.md"] total=436` | 索引与正文失同步，非代码 bug；`sync-doc-index.mjs --dry-run` 报 `FIX` 该篇 hash=y fm=y size=y，`fixed=1 clean=435` | 写回前先 `--dry-run` 复核，再跑正式 sync 后重跑门禁 | 中 |
| `~\.dsh\tools\check-contract-drift.mjs` exit=0 | 契约 15 条 / 扫描 51 文件 / 命中 0 处 | 无废弃写法残留 | 无需动作 | 低 |
| `~\.dsh\tools\pipeline-selfcheck.mjs` | 首跑 exit=1（`twin:两步合一 agents=true patch=false`），30 秒后复核 exit=0（8 项全过） | AGENTS.md 与 `profiles\desktop\cordis.patch.yml` 的 mtime 同为 `2026-12-05T16:41:04Z`，正落在取证窗口内被并发改写；`check-pipeline-gate` 报 `injection=stale`（本会话跑启动快照） | 定性为瞬时竞写非缺陷；并发写窗口内的读数须附时点；行为验证换新会话 | 中 |
| `~/.mnemon` 热层 | R14 USER 12/15 条 2601/4096 B、MEMORY 22/25 条 4755/10240 B；R5 最大条目 300 B；R9 带正本指针对 0.91；R0–R13 全绿 | 门禁自带统计行，34 条热条目条条对应 | 未超限，MEMORY 与 USER 各余 3 条，下次写前先断舍离 | 低 |
| `~\.dsh\procedures\` 重复面 | 73 卡两两 jaccard ≥0.5 命中 0 对；8 条「与正本同词」候选实测 jaccard 0.055–0.086 | 短词偶然重合（`codegraph` / `status` / `release-`），非内容覆盖 | 无需并卡 | 低 |
| `~\.dsh\skills\on-demand\README.md:31` | 标称「口令与机制 7 条 + 常驻闸门 7 道」，实测口令表 7 行（44–50）、闸门表 7 行（86–92），三分法标注在位 | 逐行数表核对 | 计数无需改；仅修第 14 行结构 | 低 |

## 卡库清单（73 个 md，按字节降序）

| 文件 | 字节 | 修改日 | 超限标记 |
| --- | --- | --- | --- |
| INDEX.md | 23395 | 2026-12-03 | 库级超限（非卡） |
| _inbox.md | 10164 | 2026-12-04 | 库级超限（非卡） |
| _layers.md | 4404 | 2026-12-03 | 库级超限（非卡） |
| 工具-DSH-插件市场更新失败runtime被清空.md | 3071 | 2026-11-26 |  |
| dsh-宿主-升级前后补丁体检清单.md | 3068 | 2026-11-25 |  |
| 工具-Windows-定时任务cmd动作整点闪黑窗.md | 3063 | 2026-11-26 |  |
| 工具-zgate-启动自检拒绝启动与错误不可见.md | 3054 | 2026-11-25 |  |
| zgate-竞速-raceStat过期与串行链观测.md | 3052 | 2026-11-26 |  |
| 工具-Windows-非提权计划任务建改删权限边界.md | 3048 | 2026-11-26 |  |
| 工具-DSH前端补丁-编辑区跳跃与折叠反向.md | 3046 | 2026-11-25 |  |
| 工具-DSH安装-删错同名安装目录.md | 3039 | 2026-11-26 |  |
| 工具-上游定责-提issue前先排除本机补丁.md | 3034 | 2026-11-23 |  |
| DeepseekHarness-工具-插件升级后补丁失效.md | 3033 | 2026-11-26 |  |
| 工具-PowerShell-5.1换7与入口转发.md | 3032 | 2026-11-26 |  |
| 工具-DSH-宿主重启与进程定位.md | 3027 | 2026-11-26 |  |
| DeepseekHarness-工具-上游429切模型与重试.md | 3012 | 2026-11-26 |  |
| 记忆-考古层判决-归档前先拆入链.md | 2994 | 2026-11-26 |  |
| 记忆-记忆系统-组合被拒绝invalid entry.md | 2986 | 2026-11-26 |  |
| dsh-宿主-补丁故障症状对照.md | 2985 | 2026-11-25 |  |
| 工具-Windows-Low标签导致子进程降级.md | 2981 | 2026-11-13 |  |
| 工具-门禁-语料根写错导致假绿.md | 2978 | 2026-11-26 |  |
| 脚本-pnpm-IGNORED_BUILDS.md | 2977 | 2026-11-26 |  |
| 工具-plugin_manager-purge本地tgz缺失卡死pnpm.md | 2975 | 2026-11-26 |  |
| dsh-插件-本地手改补丁识别与处置.md | 2951 | 2026-11-26 |  |
| bili-压缩-requireRecommendation孤儿消息死锁.md | 2907 | 2026-11-15 |  |
| 工具-dsh-exec-执行树回收与执行器不可用.md | 2899 | 2026-11-13 |  |
| ShellCrash-节点-自动选路池探活失真与白名单收敛.md | 2847 | 2026-11-18 |  |
| zgate-上游-DSML工具调用降级.md | 2841 | 2026-11-25 |  |
| dsh-配置-cordis.patch.yml-多写者与写坏降级.md | 2809 | 2026-11-19 |  |
| 工具-门禁-伪绿断言打错对象与读错层级.md | 2780 | 2026-11-25 |  |
| 清理-视图根-违规落点四类.md | 2758 | 2026-11-25 |  |
| DeepseekHarness-工具-codegraph-索引只读.md | 2751 | 2026-11-26 |  |
| dsh-插件-Cordis受控服务属性读取抛错.md | 2616 | 2026-12-02 |  |
| 工具-记忆-mnemon建篇命名与归档落盘.md | 2606 | 2026-11-25 |  |
| 工具-KernelSU管理器签名-内核拒绝时改模块期望证书.md | 2596 | 2026-11-16 |  |
| 工具-run_code-模板反引号截断与全角冒号.md | 2586 | 2026-11-26 |  |
| dsh-插件-本地bundle用link协议.md | 2572 | 2026-12-02 |  |
| 工具-文档瘦身-三招定点替换.md | 2544 | 2026-11-27 |  |
| 工具-edit-CRLF精确改行失败.md | 2485 | 2026-11-26 |  |
| 工具-claim_files-dshclaim占位污染git status.md | 2419 | 2026-11-26 |  |
| dsh-插件-卸载残留-四处裁决.md | 2388 | 2026-11-27 |  |
| 工具-Gradle-编译结束java进程残留.md | 2340 | 2026-11-26 |  |
| 脚本-PS1无BOM在PS5.1解析失败.md | 2320 | 2026-12-02 |  |
| 工具-会话日志-zstd拼接帧首帧只解出seed头.md | 2275 | 2026-11-26 |  |
| 工具-git-push-schannel握手失败借路由器SOCKS隧道.md | 2271 | 2026-11-26 |  |
| 工具-pnpm-主版本不符ERR_PNPM_ABORTED_REMOVE_MODULES_DIR_NO_TTY.md | 2222 | 2026-12-04 |  |
| 工具-脚本参数-make_social_preview首参是输出路径.md | 2131 | 2026-11-25 |  |
| 工具-子代理审计-self-report与产物核对.md | 2124 | 2026-11-26 |  |
| 工具-复制-Copy-Item递归复制嵌一层.md | 2113 | 2026-11-25 |  |
| 工具-绘图-PIL生成图标质心偏斜.md | 1973 | 2026-11-23 |  |
| 工具-ModelBus-下线一个上游渠道.md | 1963 | 2026-11-25 |  |
| 工具-CI-本地绿远端红先证快照差异.md | 1962 | 2026-11-25 |  |
| MuMu-内核-KernelSU重启后未安装.md | 1928 | 2026-11-26 |  |
| 工具-门禁-check_answer_format围栏内引用标题误判.md | 1885 | 2026-11-25 |  |
| dsh-宿主-配置契约优先cordis_inspect_query.md | 1873 | 2026-11-12 |  |
| 工具-adb-模拟器触摸卡死.md | 1842 | 2026-11-26 |  |
| 工具-Windows-Low进程自我提权失败.md | 1836 | 2026-11-13 |  |
| 工具-run_code-tmpdir-undefined.md | 1835 | 2026-11-26 |  |
| 脚本-postinstall-引用已删脚本整链中断.md | 1832 | 2026-11-12 |  |
| GSAuxiliary-门禁-check_contract未登记挂CI.md | 1814 | 2026-11-25 |  |
| MuMu-安装-解析软件包出现问题.md | 1806 | 2026-11-26 |  |
| MuMu-框架-ZygiskNext与Magisk冲突.md | 1803 | 2026-11-26 |  |
| MuMu-框架-LSPosed注入失败.md | 1755 | 2026-11-26 |  |
| android-xring-MIUI软重启lmkd成批杀后台.md | 1704 | 2026-11-25 |  |
| ModelBus-门禁-release-notes新文件pre-commit目标不在仓库.md | 1672 | 2026-11-18 |  |
| GSAuxiliary-UI-详情页header被宿主收起.md | 1663 | 2026-11-12 |  |
| 工具-子代理开销-读文件类合并派发.md | 1653 | 2026-11-18 |  |
| 脚本-git-COMMIT_EDITMSG权限拒绝.md | 1624 | 2026-11-12 |  |
| _模板.md | 1615 | 2026-11-05 |  |
| 工具-文档索引-relativePath与标题不回写.md | 1606 | 2026-12-03 |  |
| 抓取-bili-batch-deal-702分片与差集.md | 1488 | 2026-11-25 |  |
| 工具-Node-replace美元符展开改坏文件.md | 1243 | 2026-12-03 |  |
| 工具-zgate-地区受限403不冷却.md | 1168 | 2026-11-26 |  |

## 未解决项

- 文档索引同步（D1/D3）按只读约束未执行，需写回 `sync-doc-index.mjs` 才能清零。
- `check-kouling-index.mjs` 的 names 集合缺 `templates/` 属脚本缺陷，本次未改脚本。
- `_inbox.md:17` 的 `_merged` 证据指针指向不存在文件，未改卡。
