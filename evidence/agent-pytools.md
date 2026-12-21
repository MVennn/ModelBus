# agent-pytools — ModelBus 渠道收敛（Python 工具层）

日期：2026-12-21
范围：Python 工具层与对应测试，共 8 个独占文件；不碰 Go / docs / PROGRESS.md / zgate.json / gateways/。

## 改动文件与行号（改后）

- `tools/model_alias.py`
  - 175-176：GM/HJ 渠道定义块删去，改为历史退役注释（原 175-184 的 GM_BASE/HJ_BASE/GM_PRICES/HJ_PRICES 定义全部移除）。
  - 295-304：CHANNEL_RANK 收敛为 `{WB:0, OC:1, QD:1, QW:2}`，注释改为与 Go 侧 keys.Channels 同集合契约、check-project.py 会校验。
  - 302：原 GM 档位注释删除。
  - 690-694：EFFORT_CHANNELS 由 (WB,QD,OC) 扩为 (WB,QD,OC,QW)，与四渠道现役能力表对齐；注释历史口径保留。
  - 原 310-311：price_of 中 GM/HJ 分支删除。
  - 1531/1544：历史 Gemini 型号注释保留（属历史型号例，非渠道登记）。
  - 1565：NAME_RENAMES 中的型号名 Gemini → GEM 保留（是型号显示名映射，非渠道登记）。
  - 原 1736/1742/1751/1759：resolve_model 中 `gem:`/`hjm:` 显式渠道分支删除。
  - 原 1931：PREFIXES 中 `gem:`/`hjm:` 删除，现为 (qwen:, qoder:, cn:, global:)。
  - 原 2153：CHANNEL_BASE / CHANNEL_PREFIX 中 GM/HJ 条目删除。
- `tools/caps_upstream.py`
  - 114-120：UNKNOWN_CHANNELS 删除 GM/HJ 条目，注释改为四渠道收敛口径。
- `tools/check-project.py`
  - 66-69：upstreams 数量检查从 6/7 改为 `[67]`（拒绝旧口径，目标 4），注释改为 2026-12-21 GM/HJ 断供移除。
  - 135：渠道登记点注释改为「收敛到 OC/WB/QD/QW 四处对齐」。
  - 322：历史事故描述中的 GM 渠道名改为通用「某渠道」（该事故是 maxParallel 配置问题，与具体渠道无关）。
- `tools/model_visibility.py`
  - 351：`--channel` help 中 GM 删除，改为 OC/WB/QD/QW。
- `tests/test_caps_upstream.py`
  - 172/189/195/196/211/223/228：测试夹具中的 GM/HJ 占位改为 QD，断言同步；文件内 GM/HJ 字面量清零。
- `tests/test_model_alias_efforts.py`
  - 91-98/130/138/143-145/199：装饰渠道测试夹具中的 GM 改为中性历史渠道占位 `LEGACY`（保留原测试语义：非能力表渠道无表达式则为空头下拉）；文件内 GM/HJ 字面量清零。
- `tests/test_model_alias_probe_filter.py`
  - 35/38/90/97/104 等：探针过滤测试夹具的 GM 渠道与 `gm:` 键改为 QD/`qoder:`；文件内 GM/HJ 字面量清零。
- `catalog/upstream_caps_evidence.json`
  - 未改动。第 3 行 note 中的 HJ/GM 是历史探测证据描述（schema caps_evidence/v1，models 为空数组），按分工要求如实保留。

## 验证证据

### 1) 残留 grep（8 文件）
命令：grep -i 'GM|HJ|gem:|hjm:|catiecli|gemai|Gemini|Hajimi' 逐文件
结果：4 个 Python 工具文件中剩余命中均为历史注释、型号名或 grep 子串误报（healthSegmentName 中的 gm），非现役渠道登记：
- model_alias.py:175 历史退役注释；686/768/1160/1531/1544/1565/3069-3079 Gemini 型号名与历史注释。
- caps_upstream.py:115 历史退役注释。
- check-project.py:66 历史退役注释；69-72/200 是 Gemini 反代退役口径检查（本就存在）；130-131 是 healthSegmentName 子串误报。
- model_visibility.py / 3 个测试文件：无命中。
- catalog/upstream_caps_evidence.json:3 历史探测证据 note，保留。

### 2) 单测
命令：`python -m unittest discover -s tests -p "test_*.py"`
结果：`Ran 220 tests ... OK`，exit code 0。
过程：首次跑发现 3 个失败（装饰渠道测试夹具从 GM 换为 QD 后 QD 在能力表内使行为翻转），改回中性历史占位 LEGACY 后全绿。

### 3) 网关一致性检查
命令：`python tools/check-project.py`
结果：exit code 0，9 项全通过；其中 `[OK] zgate.json 真值: children=2 ports=7863,8790 upstreams=4`、`[OK] 网关实现: /v1/models 聚合 + /health 段表由 keys.Channels 驱动`。Go 侧 keys.Channels 与 zgate.json 已由另一路收敛为 OC/WB/QD/QW，一致性检查无因跨侧未改完而失败。

## 需要主线整合的注意事项

- CHANNEL_RANK 与 Go 侧 keys.Channels 是同一渠道集合的契约；本轮已确认 keys.go 第 29 行为 `var Channels = []string{"OC", "WB", "QD", "QW"}`，zgate.json upstreams 为 4 个，无需主线额外协调。
- EFFORT_CHANNELS 补入 QW 是本轮为保持四渠道语义完整所做的配套改动（原表仅 WB/QD/OC）；若主线对 QW 档位能力另有口径，请复核。
- 装饰渠道测试用的 LEGACY 是中性占位符，不对应任何真实渠道；若后续需要新增「退役渠道」期货架，可沿用。
- 未改 PROGRESS.md，未 git commit，未碰 Go / docs / zgate.json / gateways/。
