declare namespace ModelBus {
  /** 模型能力矩阵 /data/caps */
  interface CapsModel {
    display?: string; base_model?: string; channel?: string; api_type?: string
    context_window?: number; max_output_tokens?: number
    supports_tool_call?: boolean; supports_image?: boolean
    reasoning_values?: string[]; reasoning_map?: string
    source?: string; confidence?: string; notes?: string
    provenance?: { field_sources?: Record<string, unknown>; conflicts?: unknown[]; hops?: unknown[] }
  }
  interface Caps { schema?: string; generated_by?: string; note?: string; models?: CapsModel[] }
  interface UpstreamCapsModel {
    display?: string; channel?: string; base?: string
    context_window?: number; max_output_tokens?: number
    supports_tool_call?: boolean; supports_image?: boolean
    field_sources?: Record<string, unknown>; conflicts?: unknown[]; cross?: unknown; notes?: string
  }
  interface UpstreamCaps { schema?: string; generated_at?: string; sources?: Record<string, unknown>; models?: UpstreamCapsModel[] }
  interface PricingWb {
    id?: string; credits?: string; promo?: string; list_rate?: number; eff_rate?: number
    promo_label?: string; ctx?: number; out?: number; tool?: boolean; img?: boolean
    efforts?: string[]; default_effort?: string; can_disable?: boolean; only_reasoning?: boolean
  }
  interface PricingQd {
    price?: number; peak?: number; valley?: number
    off_peak?: { active?: boolean; window_start?: string; window_end?: string; timezone?: string; discount_factor?: number; badge?: string; description?: string; link?: string }
  }
  interface Pools { version?: string; source?: string; note?: string; pools?: unknown[] }
  interface LogFile { path?: string; size?: number; mtime?: string }

  /** /health 与 /admin/stats 的健康数据 */
  interface HealthStats {
    bytes_in?: number
    bytes_out?: number
    errors?: number
    inflight?: number
    latency_ms?: { p50?: number; p90?: number; p99?: number }
    requests?: number
    rps?: number
    slow?: SlowRequest[]
    [key: string]: unknown
  }
  interface SlowRequest {
    at?: string
    id?: string
    path?: string
    model?: string
    status?: number
    ms?: number
  }

  /** 上游通道状态（/health 中的 gemini/hajimi/opencode/qoder/qwen/workbuddy 等） */
  interface ChannelState {
    base?: string
    child?: string
    key?: boolean
    last_error?: string
    state?: string
    port?: number
    pid?: number
  }

  /** 子进程（/health children） */
  interface ChildProcess {
    idle_s?: number
    in_window?: boolean
    last_error?: string
    pid?: number
    policy?: string
    port?: number
    state?: string
    windows?: string[]
  }

  /** 跳板健康统计（/health hops，key 形如 "WB|cn:xxx|"） */
  interface HopStat {
    busy?: number
    e5xx?: number
    no_first_block?: number
    ok?: number
    silent?: number
    try?: number
  }

  /** /health 完整响应 */
  interface Health {
    ok?: boolean
    version?: string
    uptime_s?: number
    alias?: { models?: number; path?: string; revision?: number }
    chain?: { budget_s?: number }
    children?: Record<string, ChildProcess>
    cooling?: number
    draining?: boolean
    early?: {
      committed?: number; enabled?: boolean; failed_after_wait?: number; skipping?: number
      keepalive_s?: number; keepalives?: number; passed_in_window?: number
      window_ms?: number; wrapped?: number
    }
    gemini?: ChannelState
    hajimi?: ChannelState
    opencode?: ChannelState
    qoder?: ChannelState
    qwen?: ChannelState
    workbuddy?: ChannelState
    guard?: { channels?: string[]; enabled?: boolean; mode?: string; skipping?: string[] }
    hops?: Record<string, HopStat>
    race?: { disabled?: Record<string, unknown>; hops?: Record<string, unknown> }
    stats?: HealthStats
    upstream?: Record<string, unknown>
    [key: string]: unknown
  }

  /** /admin/stats 响应（health 的子集） */
  interface Stats {
    ok?: boolean
    version?: string
    alias?: { models?: number; path?: string; revision?: number }
    children?: Record<string, ChildProcess>
    cooling?: number
    draining?: boolean
    stats?: HealthStats
    [key: string]: unknown
  }

  /** 路由跳板（/admin/routes hops） */
  interface Hop {
    base?: string
    channel?: string
    price?: number
    protocol?: string
    proxy?: string
    state?: string
    upstream?: string
  }
  /** 路由条目（/admin/routes models） */
  interface RouteEntry {
    model?: string
    group?: string
    fallbacks?: string[]
    hops?: Hop[]
    legacy_ids?: string[]
    price?: number
    protocol?: string
  }
  interface Routes {
    ok?: boolean
    revision?: number
    total?: number
    models?: RouteEntry[]
  }

  /** 模型目录条目（/models 各 scope） */
  interface ModelEntry {
    id?: string
    object?: string
    owned_by?: string
    canonical_id?: string
    group?: string
    chain_hops?: number
  }
  interface Models {
    catalog_total?: number
    scope?: string
    data?: ModelEntry[]
  }

  /** /admin/explain 响应 */
  interface ExplainChainHop {
    channel?: string; upstream?: string; base?: string; protocol?: string; price?: number; original?: string
  }
  interface ExplainTarget {
    channel?: string; region?: string; upstream?: string; base_model?: string; base?: string
    protocol?: string; original?: string; price?: number; group?: string
    fallbacks?: string[]; chain?: ExplainChainHop[]
  }
  interface ExplainState {
    channel?: string; upstream?: string; state?: string; proxy?: string
  }
  interface Explain {
    ok?: boolean
    model?: string
    resolved?: boolean
    fallback_channel?: string
    target?: ExplainTarget
    states?: ExplainState[]
    guard?: {
      enabled?: boolean
      force_effort?: string
      force_effort_models?: string[]
      models?: string[]
    }
    [key: string]: unknown
  }

  /** /admin/logs 响应 */
  interface Logs {
    ok?: boolean
    count?: number
    lines?: string[]
    path?: string
    truncated?: boolean
  }

  /** 操作结果 */
  interface ActionResult {
    ok?: boolean
    message?: string
    error?: { message?: string; type?: string }
    [key: string]: unknown
  }
}
