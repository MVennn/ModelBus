import axios from 'axios'

/**
 * ModelBus 网关客户端。
 * 同源 /zgate 由 vite dev/preview 代理到 zgate（127.0.0.1:7871），去掉前缀。
 * 管理面令牌只存浏览器 localStorage，不进源码。
 */
const baseURL = '/zgate'

const client = axios.create({
  baseURL,
  timeout: 20000,
  headers: { 'X-Zgate-Admin': 'modelbus-web-admin' }
})

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('modelbus-admin-token')
  if (token) config.headers['X-Zgate-Token'] = token
  return config
})

// ---- 健康与统计 ----
export function fetchHealth() {
  return client.get<ModelBus.Health>('/health').then((r) => r.data)
}
export function fetchStats() {
  return client.get<ModelBus.Stats>('/admin/stats').then((r) => r.data)
}
/** Prometheus 文本指标 */
export function fetchMetrics() {
  return client.get<string>('/metrics', { responseType: 'text' }).then((r) => r.data)
}

// ---- 模型与路由 ----
export function fetchModels(scope: 'canonical' | 'legacy' | 'all' = 'canonical') {
  return client.get<ModelBus.Models>('/models', { params: { scope } }).then((r) => r.data)
}
export function fetchRoutes() {
  return client.get<ModelBus.Routes>('/admin/routes').then((r) => r.data)
}

// ---- 诊断 ----
/** 解析某个模型会走哪条链路；model 留空返回当前策略配置 */
export function explainModel(model: string) {
  return client.get<ModelBus.Explain>('/admin/explain', { params: { model } }).then((r) => r.data)
}
export function fetchLogs(lines = 200) {
  return client.get<ModelBus.Logs>('/admin/logs', { params: { n: lines } }).then((r) => r.data)
}
/** pprof 返回 HTML，用文本读取 */
export function fetchPprof() {
  return client.get<string>('/admin/pprof', { responseType: 'text' }).then((r) => r.data)
}

// ---- 操作 ----
export function postReload() {
  return client.post<ModelBus.ActionResult>('/admin/reload', {}).then((r) => r.data)
}
/** drain 端点执行较久，超时放宽 */
export function postDrain() {
  return client.post<ModelBus.ActionResult>('/admin/drain', {}, { timeout: 60000 }).then((r) => r.data)
}

// ---- 令牌 ----
export function setAdminToken(token: string) {
  if (token) localStorage.setItem('modelbus-admin-token', token)
  else localStorage.removeItem('modelbus-admin-token')
}
export function getAdminToken() {
  return localStorage.getItem('modelbus-admin-token') || ''
}

// ---- 兼容旧命名 ----
export const fetchModelBusStats = fetchStats
export const fetchModelBusRoutes = fetchRoutes
export const fetchModelBusModels = () => fetchModels('canonical')
export const postModelBusReload = postReload


// ---- 本地数据资产（vite /data/* 只读通道）----
export function fetchCaps() {
  return client.get<ModelBus.Caps>('/data/caps', { baseURL: '' }).then((r) => r.data)
}
export function fetchUpstreamCaps() {
  return client.get<ModelBus.UpstreamCaps>('/data/upstream-caps', { baseURL: '' }).then((r) => r.data)
}
export function fetchPricingWb() {
  return client.get<ModelBus.PricingWb[]>('/data/pricing-wb', { baseURL: '' }).then((r) => r.data)
}
export function fetchPricingQd() {
  return client.get<Record<string, ModelBus.PricingQd>>('/data/pricing-qd', { baseURL: '' }).then((r) => r.data)
}
export function fetchProtocols() {
  return client.get<Record<string, string>>('/data/protocols', { baseURL: '' }).then((r) => r.data)
}
export function fetchPools() {
  return client.get<ModelBus.Pools>('/data/pools', { baseURL: '' }).then((r) => r.data)
}
export function fetchConfig() {
  return client.get<Record<string, unknown>>('/data/config', { baseURL: '' }).then((r) => r.data)
}
export function fetchLogList() {
  return client.get<{ logs: ModelBus.LogFile[] }>('/data/logs', { baseURL: '' }).then((r) => r.data)
}
export function fetchLogContent(p: string) {
  return client.get<{ path: string; lines: string[] }>('/data/log:' + encodeURIComponent(p), { baseURL: '' }).then((r) => r.data)
}
