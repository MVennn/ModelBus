# ModelBus Web Admin

> 一句话：基于 art-design-pro 改造的 ModelBus 模型网关管理后台，13 页全接本机真实数据。

由 [art-design-pro](https://github.com/Daymychen/art-design-pro) 改造的 ModelBus 模型网关管理后台：13 个页面覆盖网关配置、模型、路由、链路诊断、能力矩阵、费率、渠道健康、Prometheus 指标与日志，全部接本机真实数据。


## UI 深度重构（v2）

所有 13 页已从"表格堆数据"重构为「总览图表 + 明细表」两层结构，使用上游 art-design-pro 自带的 ECharts 组件库（全局自动导入）：

- **图表组件**：ArtLineChart（趋势）、ArtBarChart / ArtHBarChart（分布/排行）、ArtRingChart（占比）、ArtRadarChart（多维健康）、ArtScatterChart（链跳分布）
- **卡片组件**：ArtStatsCard（统计卡）、ArtProgressCard（进度环）、ArtTimelineListCard（时间线）、ArtDataListCard（数据列表）
- **概览页**：一屏总览——6 张 KPI 卡 + 请求/错误趋势折线 + 延迟分位柱 + 流量占比环 + 运行态势/Early 策略/渠道健康进度卡 + 跳板成功率排行 + 慢请求时间线 + 明细表与运维操作
- **深挖维度**：每页从原始 API 数据派生分布、占比、覆盖率、排行、时间线等可视化，明细表保留在下供逐条查看


## 布局与响应式

- 全局 `src/assets/styles/modelbus-layout.scss`：所有页面用 `.modelbus-page` 根类——桌面端等高对齐（ElRow align-items:stretch + ElCard 撑满列高）、内容区可滚动不截断；`≤768px` 自动单列 + 页面自然滚动
- 所有 `<ElCol>` 带 `:xs/:sm/:md/:lg` 响应式断点，桌面多列、平板两列、手机单列
- 网格间距统一为 16px：`.modelbus-page .el-row` 设 `row-gap:16px`，补齐 gutter 只管列间距、换行后行间距为 0 的缺口，桌面/移动一致
- 侧栏 13 个功能项平铺为顶层路由（无折叠分类）；每页整页一条滚动条，卡片内容自然展开、不再各带独立滚动条；雷达图 series 用真实值、indicator.max 按真实最大值上取整
- 顶层大卡（`.art-table-card`）在布局样式里覆盖 app.scss 的 `flex:1 + height:100% + overflow:hidden` 裁剪，改 `height:auto/overflow:visible`，内容完整平铺、整页滚动可看全
- 图标离线化：`@iconify-json/ri` + `iconify-loader.ts` 的 `addCollection()`，无网/内网也能显示所有 `ri:` 图标（不依赖在线 CDN）

## 技术栈

Vue 3 + Vite + TypeScript + Element Plus + Pinia（沿用上游 art-design-pro）。

## 启动

```bash
pnpm install --ignore-scripts
pnpm dev
```

## 构建

```bash
pnpm build
pnpm serve --host 127.0.0.1 --port 4188
```

## 后端与数据对接

- zgate 网关默认 `http://127.0.0.1:7871`，浏览器经同源 `/zgate` 代理访问（vite.config.ts 配置 server.proxy 与 preview.proxy，rewrite 去前缀），可用 `.env.development` / `.env.production` 的 `VITE_API_URL` 修改。
- 本地 JSON / 日志无 HTTP 端点，由 vite.config.ts 的 `modelbusDataPlugin()` 在 dev / preview 下挂载 `/data/*` 只读通道：
  - `/data/caps` — catalog/model_caps.json（能力矩阵）
  - `/data/upstream-caps` — catalog/upstream_caps.json（上游能力）
  - `/data/pricing-wb` — providers/workbuddy/cache/wb_pricing.json（WB 费率）
  - `/data/pricing-qd` — providers/qoder/cache/qd_prices.json（QD 错峰价）
  - `/data/protocols` — providers/opencode-go/cache/go_protocols.json
  - `/data/pools` — providers/qwen/pools.json
  - `/data/config` — gateways/zgate/zgate.json 脱敏视图（token / apiKey / session / keyEnv 等替换为 `<SET>`）
  - `/data/logs` / `/data/log:<文件>` — 日志列表与尾部内容

若网关开启管理面鉴权，在概览页输入令牌；令牌只存浏览器 localStorage（键 `modelbus-admin-token`），不写入源码。

**数据真实性说明**：请求/失败/RPS/流量/延迟分位均来自网关 `/admin/stats` 真实累计值（5s 轮询，数字缓增是网关在处理真实请求，非假数据）；趋势折线是每次轮询的真实累计增量（首点为采样起点 0，启动后逐渐积累），zgate 无历史时序端点，因此不展示伪造的历史曲线。

## 菜单（13 页）

| 页面 | 内容 |
| --- | --- |
| 网关概览 | 请求 / 失败 / 流量 / RPS / 延迟分位统计卡，运行信息、慢请求表，热加载与排空操作，5s 自动刷新 |
| 模型目录 | canonical / legacy / all 范围切换 + 搜索，展示统一 ID、分组、链路跳数 |
| 路由表 | 别名模型、分组、协议、fallback 链与上游 hop 详情，可搜索展开 |
| 链路诊断 | 输入模型名调用 `/admin/explain`，展示解析目标、guard、fallback、渠道状态 |
| 模型能力 | 17 条模型能力矩阵（上下文、最大输出、工具 / 图像 / 思考档位、来源与置信度） |
| 上游能力 | 17 条上游能力对比与字段冲突标记 |
| WorkBuddy 费率 | 29 条 WB 模型费率、积分、促销、上下文、思考档位 |
| Qoder 错峰价 | Qoder 标准 / 峰值 / 谷价与错峰窗口配置 |
| 协议映射 | go_protocols.json 协议串映射与 qwen 池配置 |
| 渠道健康 | gemini / hajimi / opencode / qoder / qwen / workbuddy 上游健康、子进程 PID / 端口 / 状态、跳板，5s 自动刷新 |
| Prometheus 指标 | `/metrics` 文本解析为指标族表格（类型与样本数） |
| 配置只读视图 | zgate.json 脱敏树，敏感字段不落前端 |
| 日志中心 | 日志文件列表（大小 / 修改时间）与内容查看 |
| 关于后台 | 功能导航与数据来源说明 |

## 免登录

本地运维后台免登录：内置管理员身份，跳过上游 mock 登录与滑块验证，路由默认首页为 `/modelbus/overview`。

## 验证

- `pnpm build`：exit 0（vue-tsc 类型检查 + vite 构建）
- 13 个页面浏览器逐页实测均渲染真实数据（懒加载页面需等待约 2.5s）
- `/data/*` 通道与 `/zgate/health` 均 200

### 布局与空间（2026-11-30）

- 顶部提示条 / 图表行 / 大卡均为页面 flex 直接子元素，`flex-shrink:0` 禁止压缩，提示条完整显示不被挤扁。
- 同一行卡片统一 `height:100%` stretch 等高、body `overflow:visible` 不裁内容；统计卡 `h-32` 改为 `min-height:128px`，长描述自然撑高不换行。
- 概览 KPI 从一行 6 张改为两行各 3 张（`:span="8" :lg="8"`），空间宽松、描述单行显示。
