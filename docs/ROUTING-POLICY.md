# 路由策略正本：逐跳参数、链预算与单跳豁免

> **一句话**：一条请求进来以后「先打哪一跳、等多久、失败算谁的、什么时候不许判死」全在这里 ——
> 参数按**跳**取（不是按链首）、预算按**链**算、单跳链不吃冷却。本文是这三件事的唯一正本。

> **相关正本**：渠道 / 模型 / 价格见 [MODEL-PROVIDERS.md](MODEL-PROVIDERS.md)，为什么会踩这些坑见 [PITFALLS.md](PITFALLS.md)，
> 现场怎么查见 [TROUBLESHOOTING.md](TROUBLESHOOTING.md)，换二进制见 [ZGATE-LIFECYCLE.md](ZGATE-LIFECYCLE.md)。

---

## 0. 一条请求走完的六步

| 步 | 代码位置 | 做什么 |
|---|---|---|
| 1 | `serveHTTP`（router.go） | 认路径（/health、/models、/admin/reload，其余走别名），把**链预算**塞进 ctx |
| 2 | `routeChain` | 别名命中后拿到 `Chain`（要试的跳列表），按需改写请求体 |
| 3 | `racePlanFor`（race.go） | 从**每一跳**的 `channelPolicy` 聚合出「要不要对冲、并发几路、发车间隔多少」 |
| 4 | `raceChain` / `attemptChain` | 有对冲 → 并排发车抢首块；没有 → 串行回落 |
| 5 | `doForwardWith` → `doForward` | 取 base（`hopBase`）、注头、等响应头（min(本跳窗口, 链剩余)） |
| 6 | `coolHop`（policy.go） | 失败后决定这颗雷要不要落冷却表 |

---

## 1. 参数按跳取，不按链首取（2026-11-10 深夜改）

| 参数 | 取值来源 | 说明 |
|---|---|---|
| `hedgeAfterMs` | 链上各跳**最小正值** | 首跳发出多久没等到响应头就再并一路；某跳配 0 = 该跳不主动催 |
| `maxParallel` | 链上各跳**最大值** | 同时在路上的上限，兜底 2（上游每 key 并发很低，6 路必 429） |
| `firstBlockMs` | 逐跳（只配它时当发车间隔） | 0 = 不判首块；用它兜底间隔 1200ms |
| `headerTimeoutSec` | **被尝试的那一跳** | 0 = 用全局 `upstreamHeaderTimeoutSec`（当前 45）；负数 = 不设看门狗 |
| `silenceCooldownSeconds` | 被尝试的那一跳 | 0 = 沉默不埋冷却 |
| `softCooldownSeconds` | 被尝试的那一跳 | 5xx 冷却秒数 |
| `rateLimitBackoffMs` | 被尝试的那一跳 | -1 = 429 直接换跳；0 / 正数 = 就地等一会儿再重试 |
| `authFailCooldownHours` | 被尝试的那一跳 | key 失效类 403 → 整渠道停多久 |

**为什么改**：原来 `racePolicyFor` 读 `Chain[0]`，一条链上只有链首渠道说了算，于是「给 OC / QD / WB 补策略」在当时等于白补（配了也读不到）。改成逐跳聚合之后，任意混合链
（例：OC 慢 + QD 快）不必再为每个组合手工建模型，链自己就能得到「慢的那跳并排问快的那跳」。

旧五条件（每跳都必须在 `channelPolicy` 里、每跳 proto 都必须是 chat、链首必须有 hedge/firstBlock）也一并取消：
缺配的渠道只是拿不到对冲节奏，不再让整条链退回串行。串行仍然会发生，但只在**真的没人要求对冲**时发生，
并且 `noteSerialChain` 会打一条 Info 说明是哪条链、为什么（按链做 10 分钟去重）。

---

## 2. 链预算 `chainBudgetSec`（缺省 90，负数 = 不限）

| 项 | 语义 |
|---|---|
| 起点 | `serveHTTP` 里进 ctx（`withChainContext`） |
| 用法 | `doForward` 取 min(headerTimeout(渠道), 链剩余) 当这一跳的等头窗口 |
| 预算尽 | 立刻回 **504** `gateway_timeout`，文案 `gateway gave up waiting for the first byte buffer (...)` |
| 冷却 | **不埋**。这是本地的选择，不是上游的错，埋了下次请求会直接跳过热的那一跳 |
| 只管哪一段 | 只管「等响应头」。正文开始流式写出去以后不再计时 —— 长回答本来就不该被杀 |

它解决的是「一条链上每跳各 45s、四跳串起来 = 三分钟」那种无边界的总等待；单跳链的预算就等于它自己那一跳的窗口。

> 桥接路径（QW messages 等走 `bridge.Forward` 的跳）另有 `bridge.DefaultTimeout` 120s 默认总超时。router 三处桥接调用现传 `Timeout: -1`（不限），与 `chainBudgetSec: -1` 同口径，只由请求 ctx（链预算/客户端断开）与流式 `Idle` 30s 看门狗兜底。2026-12-27：QW 尾跳在 600–800KB 上下文上等响应头超过 120s，被这道硬闸误杀成 `context deadline exceeded`（DeepSeek-4.1-Flash 回落到 QW 时不可用），故取消。

---

## 3. 单跳链三条豁免（2026-11-10 连片 502 的直接产物）

判据只有一个：`singleHopChain(ctx)` = 这条链只有一跳。命中后：

| 场景 | 多跳链 | 单跳链 |
|---|---|---|
| 上游沉默（等头超时） | 进 silence 表 20s | **不落表**，只打 Info「是单跳链，沉默不埋冷却」 |
| 5xx 软冷却 / 超时 5min / 地区受限 / 不可用 | 落 cool 表 | **不落表**，只打 Info |
| 429 限流 / 额度耗尽 | 落表（限流 45s / 额度 24h） | **仍然落表** |

理由：单跳链冷却一跳 = 把这个模型整体关掉。2026-11-10 的现场就是一条单跳模型从「偶尔慢」变成「连片 502」——
那唯一一跳被本地判死埋了冷却，下一个请求连上游都没碰（那个模型 2026-11-11 已下线，机制照旧对所有单跳链生效）。反过来 429 与额度是上游**明确拒绝**，
继续打只会更糟，所以照旧冷却。

### 3.1 `hopBase`：base 只有一个事实来源

请求地址按 `hop.Base` → `cfg.Upstreams[渠道].Base` 顺序取。别名表里的跳一般不写 base，
渠道配置才是单一事实来源，跳级 base 只当覆盖用。（2026-11-10 之前只取 `hop.Base`，
别名里没写 base 的链会拿空地址请求，两跳瞬败报 `all upstreams failed: WB:a -> OC:b`，看着像策略 bug。）

---

## 4. 两张冷却表，别混

| 表 | 装什么 | TTL | 谁能清 |
|---|---|---|---|
| cool | 429 45s、5xx 软冷却（按渠道）、需求高峰 `busyCooldownSeconds`、死跳 30min、超时 5min、额度 24h | 见左 | 到期自然过期；`clearCooling` |
| silence | 只有「沉默」一种 | 20s（按渠道） | 到期；**全链沉默兜底会整体清掉** |

必须分开：混成一张会变成「清冷却 → 再撞 429 → 再清」的死循环。键是 `Channel|Upstream|Proxy`，
日志里的键把 proxy 脱敏（`hopKeyForLog`）。

### 4.1 上游语义分类：忙 / 参数不认 / 中途截断（2026-11-11 加）

上游回错不能一律当「这一跳死了」处理 —— 死在渠道上会连坐同渠道其他模型。三种要分开：

| 现象 | 判定 | 处理 | /health.upstream |
|---|---|---|---|
| 503 / 529 且正文含 high demand / 需求量较大 / spikes in demand / 请稍后再试 | `busyExhausted` | 只跳这一跳、短冷却 `busyCooldownSeconds`（历史值 GM=10s；GM 已移除），**不整渠道禁用**，换下一跳而不是直接 502 | `busy` / `busy_skipped` |
| 400 且正文含 thinking_level / thinking_config | `invalidThinkingParam` | 剥掉 `reasoning_effort` / `thinking` / `thinking_budget` / `thinking_level` 与 `extra_body.google.thinking_config`，**同跳重发一次** | `thinking_strip` |
| SSE 流结束，却没见到非 null 的 `finish_reason` 或 `[DONE]` | `streamTracker.finished` | 补一帧 `finish_reason:"error"` + `error.type=upstream_truncated` + `data: [DONE]`，让客户端知道是断了而不是说完了 | `truncated_streams` |
| SSE 正文里出现全角竖线 U+FF5C 的 DSML 标记（`<｜DSML｜invoke>` / `<｜DSML｜calls>`） | `dsmlFilter` | 命中后的正文扣留不转发（别让它进上下文），流尾补 `finish_reason:"error"` + `error.type=upstream_tool_call_as_text` + `data: [DONE]`；**不还原 tool_calls** —— 实测上游只漏出 parameter 段和闭合标签，开标签被吞，按猜的格式造调用会拿错参数执行工具 | `dsml_text_calls` |

为什么 503 不能沿用整渠道冷却：catiecli 上 3.8 常态化过载，几十秒内能连撞三次，按渠道停 90 秒会把同渠道能用的 3.6 一起躺下（2026-11-10 23:40 就是这么封的）。
为什么 400 要重发而不是直接换跳：`thinking_level` 是 Gemini 原生枚举，中转的 chat 协议不校验它（实测 `reasoning_effort=bogus` 照样 200），
这类 400 与「模型不可用」无关，换个模型是白丢一次机会。

---

## 5. 启动自检 `ValidatePolicies`

在 `serve()` 建完别名表后跑一遍，把「配了但永远读不到」的配置拦在启动期，而不是等排障时猜。

| 判定 | 条件 | 后果 |
|---|---|---|
| **Fatal** | 某渠道**只**服务单跳模型，却配了多跳字段（`hedgeAfterMs` / `maxParallel` / `firstBlockMs` / `rateLimitBackoffMs` / `silenceCooldownSeconds` / `softCooldownSeconds`） | 拒绝启动，打印渠道 + 受影响的模型（多的压成「等 N 个」） |
| 提示 | 该渠道**同时**服务多跳模型 | 只打 Warn：同一份策略在多跳链上确实有效，不能因此拦下合法配置 |

自检有四个入口，判据只有一份（`internal/router/policy.go`）：

| 入口 | 行为 |
|---|---|
| `zgate serve` | Fatal → 拒绝启动，错误**只走 stderr**；提示 → 写一行 `[policy]` WARN 到 `zgate.log` |
| `zgate reload` / `POST /admin/reload` | Fatal → **400 拒绝热加载**并回字段清单；通过则生效并重放 WARN。2026-11-17 之前这里不跑自检：配置写进去 reload 成功、服务照跑，下一次重启才炸 |
| `zgate status` | 逐条打印自检结论（`Fatal` / `提示`）。`/health` 不通时第一条该跑的命令 |
| `python tools/check-project.py --policy` | 离线复刻同一判据，提交前拦；顺带查 `channelPolicy` 键是否在 `upstreams` 里、策略键是否拼错（`encoding/json` 不报未知键）、别名链每一跳是否有落点 |

`zgate serve` 的 Fatal 走 stderr 这一点很要命：由计划任务/隐藏窗口拉起时 stderr 继承自
父进程、等于丢进 NUL。`tools/zgate-lifecycle/start-zgate-nw.ps1` 因此改成「启动即退出就
重跑一次抓 stderr 并写进 `zgate-launch.log`」（见 [PITFALLS-40-61.md](archive/PITFALLS-40-61.md) §61）。

---

## 6. 对外模型列表：`/v1/models?scope=`

| scope | 返回 | 用途 |
|---|---|---|
| canonical（缺省） | 统一名（当前 6 条，2026-12-31 实测；以 /v1/models?scope=canonical 现读为准） | 客户端该用的那张表 |
| legacy | 旧 id（当前 36 条，2026-12-31 实测；以 /v1/models?scope= 现读为准） | 历史兼容，`canonical_id` 指回统一名 |
| all | 两边都要 | 排障 / 对账 |

返回体带 `scope`、`total`、`catalog_total` 三个字段，语义分清楚：

| 字段 | 含义 | 例（canonical） |
|---|---|---|
| `total` | **本次返回**的条数，客户端直接拿来数「我有几个模型」 | canonical 6（2026-12-31 实测） |
| `catalog_total` | 全部两拨加起来的条数，对账用 | 42（2026-12-31 实测） |
| `data` | 本条 scope 的条目 | canonical 6 / legacy 36 条（2026-12-31 实测） |

两个数混成一个会让 10 条的响应写着 56，看起来像分页没给完 —— 2026-11-10 首版就是这样（当时 20 / 93），当晚拆开。
未知 scope 回 400 `invalid_request_error`，不静默退回默认（拼错才不会被藏住）。
改默认值是一个**对外行为变更**：老客户端如果依赖「一口气拿到全部 42 条」（2026-12-31 实测），需要显式写 `?scope=all`。

---

## 7. 观测面：`/health` 的六段

| 段 | 字段 | 读它干什么 |
|---|---|---|
| early | enabled / window_ms / keepalive_s / wrapped / passed_in_window / committed / keepalives / failed_after_wait | 提前交卷到底救了多少请求；window_ms 是**当前生效值**（0 = 关） |
| chain | budget_s | 链预算实际生效秒数（0 = 不限；文件 `chainBudgetSec<=0` 时为 0） |
| guard | enabled / mode / channels / skipping | 思考守卫当前档位、哪些渠道算「会思考」、哪些模型正在被跳过 |
| race | hops / disabled | 每跳的首块观测（`rankedChain` 发车顺序的依据） |
| hops | 每个 `渠道 · 上游 · 代理` 一条：try / ok / busy / e5xx / silent / no_first_block | 「3.8 最近到底行不行」的唯一直接答案：`ok/try` 是成功率，`silent` 高=上游不回头（本地超时），`e5xx` 高=上游在报错。自进程启动累计，不因冷却清零 |
| upstream | busy / busy_skipped / thinking_strip / truncated_streams / dsml_text_calls | 上面 §4.1 三种上游语义实际各命中多少次；**全 0 = 这条链没遇到麻烦，不是没生效**（计数自进程启动累计） |

没有这些字段之前，「提前交卷有没有用」「守卫对谁生效」只能靠推理；现在一条 `curl` 就能回答。

### 7.1 思考守卫的三档（`reasoningGuard.mode`）

| mode | 判据 | 新增模型要不要改配置 |
|---|---|---|
| `models` | 只看 `models` 白名单 | 要（漏加就不守） |
| `channels` | 先看渠道能力位 `upstreams.<渠道>.guardReasoning`；`models` 非空时再叠一层白名单（**交集**） | 渠道级的不用；白名单非空仍要 |
| `auto`（缺省） | 不看任何表，凡是客户端声明要思考的流式请求都探 | 不用 |

现网是 `channels` + 白名单 `["Iceman","iceman-contributor-free"]` + 仅 `OC` 带能力位：
对 Iceman（链 `OC->OC`）与旧口径等价，往后 OC 上的模型只需把名字加白名单（或清空白名单全量接管）。
`/health.guard` 的 `channels` 就是能力位为真的渠道名，改完 `POST /admin/reload` 立刻能看见。

---

## 8. 历史各渠道实际值（2026-11-10 深夜，`zgate.json`；GM / HJ 已于 2026-12-21 移除，现役只有 WB / OC / QD / QW）

| 渠道 | soft | silence | rate | firstBlock | hedge | maxParallel | headerTimeout | 依据 |
|---|---|---|---|---|---|---|---|---|
| WB | 0 | 0 | 0 | 0 | 18000 | 2 | 0 | 有 4 个单跳模型 → 软冷却必须 0；18s 只造福多跳链 |
| OC | 60 | 20 | -1 | 0 | 0 | 2 | 0 | 唯一从不单跳的渠道（11 条多跳），可以放心冷却 |
| QD | 0 | 20 | -1 | 0 | 0 | 2 | 0 | 有 Qwen-3.8-Max 单跳 → 软冷却必须 0（2026-12-31 实测 QD 仍 soft 0，当前无 QD 跳） |
| GM（已移除 2026-12-21） | — | 0 | — | 0 | 0 | — | -1 | 11-11 10:35 起改**单发串行**：三个对冲字段全部归零，一次只发一跳、失败才换下一跳（用户口径：不并发、不浪费资格、等上游下判决）。3.8 实测首字 127.5s 仍能成功返回，本地按时间判死会把它误杀成 504。10:47 冷却再收紧 soft 60→15、busy 20→10，见 §8.2。11:03 再补 `timeoutCooldownSeconds: 20`（504 不再冷藏 5 分钟）与 `retry500Once: true`（500 同跳重试一次）。**11-25**：`Gemini-4-Hydrogen` / odyfree 线路已移除，GM 渠道现无在役模型；`channelPolicy.GM` 已从 zgate.json 删除，2026-11-26 时 `upstreams.GM` 尚留作兜底，该渠道已于 2026-12-21 整体移除 |
| HJ（已移除 2026-12-21） | — | — | — | — | — | — | -1 | 单跳直连，只关看门狗 |
| QW | 未配 | 未配 | 未配 | 未配 | 未配 | 未配 | 未配 | QW 只当链尾且协议不同 → 永不走竞速 |

全局：`upstreamHeaderTimeoutSec` 45、`chainBudgetSec` **-1（不限）**、`earlyCommitMs` 未写（生效 8000ms / 10s）。

### 8.1 单发串行模式（GM 历史形态；已退役，勿按现值读）

`hedgeAfterMs`、`firstBlockMs` 都写 0 → `racePlanFor` 返回 false → 走 `attemptChain` 串行链：
按声明顺序一跳一跳试，**只有这一跳明确失败（4xx/5xx/网络错/缺 key/冷却中）才换下一跳**，任何时刻只有一路在路上。

配套三处必须同时成立，否则「等」会被本地掐断：

| 处 | 值 | 作用 |
|---|---|---|
| `channelPolicy.GM.headerTimeoutSec`（历史，现网 channelPolicy 已无 GM 项） | -1 | 等响应头不设上限 |
| `chainBudgetSec` | -1 | 整条链不设总预算（原来 90s 会在上游还在思考时回 504） |
| `earlyCommitMs` | 8000（缺省） | 客户端 8s 先拿到 200 + SSE 头，之后 10s 一条 `: zgate keepalive` |

代价（已知且接受）：上游若真的挂死，请求会一直挂着直到客户端自己断开；`/health.race.hops` 不记录串行跳的首字耗时（该计数只在竞速路径里埋），想量 3.8 的分布要看日志的 `(1/7)` 到首帧时间。

### 8.2 3.8 优先的冷却账（2026-11-11 10:47；GM 渠道 2026-11-25 起退役，本节为历史值——现役 channelPolicy 只有 WB/OC/QD（QW 有 upstream 但无 channelPolicy），以 `zgate.json` 现读为准）

用户口径：AIS 按**次**计费（不是 token）、优先 3.8、兜底只是兜底。在这个口径下「冷却」就是
**强制降级期** —— 冷却表命中时 `attemptChain` 直接 `fail("冷却中")` 换下一跳，这几秒到几分钟里
每个请求都不会再碰 3.8，用户拿到的是 3.7/3.6 的结果，额度还照付一次。

| 触发 | 时长 | 期间 3.8 的状态 |
|---|---|---|
| 503 / 529 忙 | **10s**（`busyCooldownSeconds`） | 不试，直接用 3.7 |
| 其他 5xx | **15s**（`softCooldownSeconds`） | 不试，直接用 3.7 |
| 429 | 45s（常量 `rateLimitCooldown`） | 先就地退避 700ms 重试同跳一次，仍 429 才冷藏并换跳 |
| 504 | **20s**（`timeoutCooldownSeconds`，当时 GM 已配；不配时仍是常量 5min 兜底） | 20 秒后自动重试 3.8，不再是「一次 504 → 五分钟降级」 |
| 池空 / 认证失效 | 90s / 24h（渠道级） | 当时整个 GM 都不试，此时 3.7 一起挂 |

**串行路径的 429 不要记反**：`inPlace429 := !(at != nil && at.policy.RateLimitBackoffMs < 0)`，
串行链的 `at` 是 nil，短路后恒为 true —— 所以 `rateLimitBackoffMs = -1` **不影响**串行链，
429 永远先原地重试一次。2026-11-11 上午一度按「-1 会直接换跳」理解，以此处为准。

**500 当时会先同跳重试一次**（2026-11-11 加，`channelPolicy.retry500Once`，当时 GM 已开）：
`chainAccept(500)` 本身仍是 default → true（不换跳），但 accept 判定之前先拦一道 —— 状态 500
且本跳还没重试过 → 等 `statusRetryDelay`(800ms) 在同跳再发一次；第二次仍是 500 才原样透给客户端
（soft 冷却同时生效）。理由：按次计费下换跳等于白付一次额度，而 500 多半是上游瞬时抖动。

**零值语义**（配之前先看清，不然会以为「填了 0 就是关掉冷却」，其实是什么都没配）：
softCooldownSeconds / silenceCooldownSeconds = 0 → 冷却函数直接返回 0（等于关）；
rateLimitBackoffMs = 0 → 保留老行为（就地重试）；headerTimeoutSec = 0 → 用全局 45；
authFailCooldownHours = 0 → 不做渠道级禁用。

---

## 9. 验收与回退

1. 代码层：`go build ./...`、`go vet ./...`、`go test ./...` 全 0；
   策略用例在 `internal/router/policy_test.go`（逐跳聚合、单跳不冷却、预算回 504、自检两档、守卫档位）。
2. 配置层：改 `zgate.json` 后 `POST /admin/reload` 即可，不必重启进程。
3. 实机：`curl -s 127.0.0.1:7871/health` 看 early / chain / guard / upstream / hops 五段
   （`hops` 里各跳的 `ok/try` 反映该跳最近到底行不行）
   （`early.wrapped` 随流式请求增长 = 观测接上了；`guard.mode` 应等于 `zgate.json` 里的档位）；
   `curl -s "127.0.0.1:7871/v1/models?scope=canonical"` 应 `total=6 / catalog_total=42`、`?scope=legacy` 应 `total=36`、`?scope=bad` 应 400（2026-12-31 实测；`total` 随隐藏名单变、`catalog_total` 随上游目录走，两个都会自己变，别写死当契约）。
4. 二进制层：换版只走 `tools/zgate-lifecycle/restart-zgate.cmd`（编译候选 → 停旧 → 原子替换 → 健康检查 → 失败回滚）。
5. 回退：配置问题改 `zgate.json` 加 reload；代码问题 `git revert` 后跑同一条换版脚本。

---

## 10. 代码坐标

| 文件 | 职责 |
|---|---|
| `internal/router/policy.go` | 链预算 ctx、单跳判定、`hopBase`、`coolHop` / `coolWhyOf`、`ValidatePolicies` |
| `internal/router/race.go` | `racePlanFor` / `hopProtocol` / `raceChain` / `rankedChain` / `noteSerialChain` |
| `internal/router/router.go` | `routeChain` / `attemptChain` / `doForward` / 冷却表 / `/health` / `/models` |
| `internal/router/early_sse.go` | 提前交卷 writer + `earlyStats` |
| `internal/router/upstream_semantics.go` | `busyExhausted` / `invalidThinkingParam` / `stripThinkingParams` / `streamTracker` / `closeTruncated` + `/health.upstream` 计数 |
| `internal/router/hop_stats.go` | 逐跳计数 `hopTry/hopOK/hopBusy/hopE5xx/hopSilent/hopNoFirstBlock` + `/health.hops` |
| `internal/config/config.go` | `ChannelPolicy` 字段、`ChainBudgetSec`、`GuardReasoning`、`applyDefaults` |
| `internal/alias/alias.go` | `ChainView` / `Chains()`（给启动自检用） |

*本文只写「参数怎么生效、什么时候不该判死」。具体渠道的价格与模型清单不在这里重复，见 [MODEL-PROVIDERS.md](MODEL-PROVIDERS.md)。*
