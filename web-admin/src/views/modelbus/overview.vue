<template>
  <div class="modelbus-page">
    <!-- 顶部状态条：一屏总览的核心指标 -->
    <ElRow :gutter="16" class="mb-4">
      <ElCol :span="8" :xs="24" :sm="12" :md="8" :lg="8" v-for="k in kpiCards" :key="k.title">
        <ArtStatsCard :title="k.title" :count="k.value" :description="k.desc" :icon="k.icon"
          :iconStyle="k.iconStyle" :decimals="k.decimals || 0" />
      </ElCol>
    </ElRow>

    <!-- 第一行：流量趋势 + 延迟分位 + 状态占比 -->
    <ElRow :gutter="16" class="mb-4">
      <ElCol :span="10" :xs="24" :sm="12" :md="12" :lg="10">
        <ElCard header="请求 / 错误趋势" class="art-table-card">
          <ArtLineChart :height="'240px'" :data="trendData" :xAxisData="trendLabels"
            :showLegend="true" :showAreaColor="true" :smooth="true"
            :colors="['#409eff', '#f56c6c']" :isEmpty="!s.requests" />
          <div class="text-xs text-g-500 mt-2">累计 {{ s.requests || 0 }} 次 / 失败 {{ s.errors || 0 }} 次；曲线为每次 5s 轮询的真实增量（启动后开始采样）</div>
        </ElCard>
      </ElCol>
      <ElCol :span="7" :xs="24" :sm="12" :md="12" :lg="7">
        <ElCard header="响应延迟分位 (ms)" class="art-table-card">
          <ArtBarChart :height="'240px'" :data="latencyData" :xAxisData="['P50', 'P90', 'P99']"
            :colors="['#409eff', '#e6a23c', '#f56c6c']" :borderRadius="6"
            :isEmpty="!s.latency_ms" />
        </ElCard>
      </ElCol>
      <ElCol :span="7" :xs="24" :sm="12" :md="12" :lg="7">
        <ElCard header="流量与状态分布" class="art-table-card">
          <ArtRingChart :height="'240px'" :data="trafficPie" :centerText="trafficTotal"
            :showLegend="true" legendPosition="right" :showLabel="false" />
        </ElCard>
      </ElCol>
    </ElRow>

    <!-- 第二行：进程健康 + 早到策略 + 跳板健康 -->
    <ElRow :gutter="16" class="mb-4">
      <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
        <ElCard header="运行态势" class="art-table-card">
          <ArtProgressCard v-for="p in healthProgress" :key="p.title" :title="p.title"
            :percentage="p.percentage" :color="p.color" :icon="p.icon" />
          <div class="text-xs text-g-500 mt-3 leading-6">
            运行 {{ uptimeText }} · 版本 {{ health.version || '-' }} · 别名模型 {{ health.alias?.models || 0 }}
            · revision {{ health.alias?.revision || 0 }}<br />
            链预算 {{ health.chain?.budget_s ?? '-' }}s · 冷却中 {{ health.cooling || 0 }} · 排空 {{ health.draining ? '是' : '否' }}
          </div>
        </ElCard>
      </ElCol>
      <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
        <ElCard header="Early 早到策略" class="art-table-card">
          <ArtProgressCard v-for="p in earlyProgress" :key="p.title" :title="p.title"
            :percentage="p.percentage" :color="p.color" :icon="p.icon" />
          <div class="text-xs text-g-500 mt-3">
            窗口 {{ health.early?.window_ms || 0 }}ms · keepalive {{ health.early?.keepalive_s || 0 }}s ·
            已确认 {{ health.early?.committed || 0 }} · 跳过 {{ health.early?.skipping || 0 }}
          </div>
        </ElCard>
      </ElCol>
      <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
        <ElCard header="渠道健康" class="art-table-card">
          <div class="flex flex-wrap gap-2">
            <ElTag v-for="c in channelTags" :key="c.name" :type="c.type" effect="dark" size="large">
              {{ c.name }} · {{ c.state }}
            </ElTag>
          </div>
          <div class="mt-4 text-xs text-g-500">
            子进程 {{ childSummary }} · 跳板 {{ hopSummary }}
          </div>
        </ElCard>
      </ElCol>
    </ElRow>

    <!-- 第三行：跳板成功率排行 + 慢请求时间线 -->
    <ElRow :gutter="16" class="mb-4">
      <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
        <ElCard header="跳板通道成功率排行" class="art-table-card">
          <ArtHBarChart :height="'300px'" :data="hopBarData" :xAxisData="hopBarLabels"
            :colors="['#67c23a']" :isEmpty="!hopBarData.length" />
        </ElCard>
      </ElCol>
      <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
        <ArtTimelineListCard title="慢请求 Top" subtitle="按耗时降序，反映当前链路最长尾延迟"
          :list="slowTimeline" :maxCount="8" />
      </ElCol>
    </ElRow>

    <!-- 明细与操作 -->
    <ElRow :gutter="16">
      <ElCol :span="16" :xs="24" :sm="24" :md="24" :lg="16">
        <ElCard header="慢请求明细" class="art-table-card">
          <ElTable :data="slowRequests" height="260" size="small" stripe>
            <ElTableColumn prop="at" label="时间" width="100" />
            <ElTableColumn prop="model" label="模型" min-width="140" />
            <ElTableColumn prop="path" label="路径" min-width="140" />
            <ElTableColumn prop="status" label="状态" width="80" />
            <ElTableColumn prop="ms" label="耗时 (ms)" width="110" />
          </ElTable>
        </ElCard>
      </ElCol>
      <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
        <ElCard header="运维操作" class="art-table-card">
          <div class="text-xs text-g-500 mb-3">数据来自本机 zgate（127.0.0.1:7871），管理令牌只存浏览器本地。</div>
          <ElInput v-model="token" placeholder="管理面令牌（可选）" size="small" clearable class="mb-3" />
          <div class="flex gap-2 mb-3">
            <ElButton type="primary" size="small" :loading="acting" @click="saveToken">保存令牌</ElButton>
            <ElButton size="small" :loading="acting" @click="handleReload">热加载</ElButton>
            <ElButton type="danger" size="small" :loading="acting" @click="handleDrain">排空</ElButton>
          </div>
          <div class="text-xs text-g-500">自动刷新 5s · 上次更新 {{ lastUpdated || '-' }}</div>
          <div v-if="actionResult" class="mt-2 text-xs">{{ actionResult }}</div>
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>

<script setup lang="ts">
  import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { fetchHealth, fetchStats, postReload, postDrain, setAdminToken, getAdminToken } from '@/api/modelbus'

  defineOptions({ name: 'ModelBusOverview' })

  const health = ref<ModelBus.Health>({})
  const stats = ref<ModelBus.Stats>({})
  const token = ref(getAdminToken())
  const acting = ref(false)
  const actionResult = ref('')
  const lastUpdated = ref('')

  const s = computed(() => stats.value.stats || {})
  const slowRequests = computed(() => s.value.slow || [])

  const formatNum = (n?: number) => (n === undefined || n === null ? '0' : n >= 1e9 ? (n / 1e9).toFixed(2) + 'B' : n >= 1e6 ? (n / 1e6).toFixed(2) + 'M' : n >= 1e3 ? (n / 1e3).toFixed(1) + 'K' : String(n))
  const uptimeText = computed(() => {
    const u = health.value.uptime_s || 0
    const h = Math.floor(u / 3600), m = Math.floor((u % 3600) / 60)
    return h + '小时' + m + '分'
  })

  const kpiCards = computed(() => [
    { title: '请求总数', value: Number(s.value.requests || 0), desc: '累计处理请求', icon: 'ri:bar-chart-line', iconStyle: 'bg-blue-500' },
    { title: '失败请求', value: Number(s.value.errors || 0), desc: '错误累计', icon: 'ri:close-circle-line', iconStyle: 'bg-red-500' },
    { title: 'RPS', value: Number(s.value.rps || 0), desc: '每秒请求数', icon: 'ri:speed-line', iconStyle: 'bg-cyan-600', decimals: 2 },
    { title: '在途请求', value: Number(s.value.inflight || 0), desc: '当前处理中', icon: 'ri:loader-4-line', iconStyle: 'bg-purple-500' },
    { title: '流入流量', value: Number(((s.value.bytes_in || 0) / 1e9).toFixed(2)), desc: 'GB（累计）', icon: 'ri:download-line', iconStyle: 'bg-green-600', decimals: 2 },
    { title: '流出流量', value: Number(((s.value.bytes_out || 0) / 1e9).toFixed(2)), desc: 'GB（累计）', icon: 'ri:upload-line', iconStyle: 'bg-orange-500', decimals: 2 }
  ])

  // zgate /admin/stats 只给累计值，无历史时序端点。
  // 每次 refresh 记录真实累计数的增量：第 1 个点为启动采样基准 0，之后每点 = 本次读数 - 上次读数，全部来自网关真值。
  const MAX_TREND_POINTS = 12
  const reqDeltas = ref<number[]>([0])
  const errDeltas = ref<number[]>([0])
  let lastReq: number | null = null, lastErr: number | null = null
  // 趋势数据用普通 ref：每次采样 push 新数组引用，确保 ECharts 观测到变化
  const trendData = ref<{ name: string, data: number[] }[]>([
    { name: '请求', data: [0] },
    { name: '错误', data: [0] }
  ])
  const trendLabels = ref<string[]>(['start'])
  function recordSample(req: number, err: number) {
    if (lastReq === null) { lastReq = req; lastErr = err }
    const dr = Math.max(0, req - lastReq), de = Math.max(0, err - (lastErr ?? err))
    lastReq = req; lastErr = err
    reqDeltas.value.push(dr); errDeltas.value.push(de)
    if (reqDeltas.value.length > MAX_TREND_POINTS) reqDeltas.value.shift()
    if (errDeltas.value.length > MAX_TREND_POINTS) errDeltas.value.shift()
    trendData.value = [
      { name: '请求', data: [...reqDeltas.value] },
      { name: '错误', data: [...errDeltas.value] }
    ]
    trendLabels.value = trendData.value[0].data.map((_, i) => i === 0 ? 'start' : String(i))
  }

  const latencyData = computed(() => {
    const l = s.value.latency_ms || {}
    return [Number(l.p50 || 0), Number(l.p90 || 0), Number(l.p99 || 0)]
  })

  const trafficPie = computed(() => {
    const bin = Number(s.value.bytes_in || 0), bout = Number(s.value.bytes_out || 0)
    const other = Math.max(1, Number(s.value.requests || 0) - Number(s.value.errors || 0))
    return [
      { value: bin, name: '流入字节' }, { value: bout, name: '流出字节' },
      { value: other, name: '成功请求' }, { value: Number(s.value.errors || 0), name: '失败请求' }
    ].filter((p) => p.value > 0)
  })
  const trafficTotal = computed(() => formatNum(Number(s.value.requests || 0)) + ' 次')

  const healthProgress = computed(() => {
    const h = health.value
    const children = h.children || {}
    const childList = Object.values(children)
    const up = childList.filter((c) => c.state === 'running' || c.state === 'up').length
    const req = Number(s.value.requests || 0), err = Number(s.value.errors || 0)
    return [
      { title: '成功率', percentage: req ? Math.round(((req - err) / req) * 100) : 100, color: '#67c23a', icon: 'ri:check-line' },
      { title: '子进程在线', percentage: childList.length ? Math.round((up / childList.length) * 100) : 0, color: '#409eff', icon: 'ri:server-line' },
      { title: '别名就绪', percentage: h.alias?.models ? 100 : 0, color: '#e6a23c', icon: 'ri:database-line' }
    ]
  })

  const earlyProgress = computed(() => {
    const e = health.value.early || {}
    const passed = Number(e.passed_in_window || 0), committed = Number(e.committed || 0)
    const total = Math.max(1, Number(e.wrapped || 0), passed + committed)
    return [
      { title: '窗口内通过', percentage: Math.round((passed / total) * 100), color: '#67c23a', icon: 'ri:time-line' },
      { title: '已确认', percentage: Math.round((committed / total) * 100), color: '#409eff', icon: 'ri:checkbox-circle-line' },
      { title: '早到失败', percentage: Math.round((Number(e.failed_after_wait || 0) / total) * 100), color: '#f56c6c', icon: 'ri:close-circle-line' }
    ]
  })

  const channelTags = computed(() => {
    const h = health.value as unknown as Record<string, unknown>
    const keys = ['gemini', 'hajimi', 'opencode', 'qoder', 'qwen', 'workbuddy']
    return keys.map((k) => {
      const c = (h[k] || {}) as ModelBus.ChannelState
      const state = c.state || (c.pid ? 'running' : 'unknown')
      const type: 'success' | 'info' | 'warning' = state === 'up' || state === 'running' ? 'success' : state === 'stopped' ? 'info' : 'warning'
      return { name: k, state, type }
    })
  })
  const childSummary = computed(() => {
    const list = Object.values(health.value.children || {})
    return list.map((c) => (c as unknown as { child?: string; pid?: number }).child || String(c.pid || '?')).join(' / ') || '无'
  })

  const hopSummary = computed(() => {
    const hops = health.value.hops || {}
    const keys = Object.keys(hops)
    return keys.length + ' 条'
  })
  const hopBarData = computed(() => {
    const hops = health.value.hops || {}
    return Object.entries(hops)
      .map(([key, v]) => {
        const ok = Number(v.ok || 0), tries = Number(v.try || 0)
        return { name: key, rate: tries ? Math.round((ok / tries) * 100) : 0 }
      })
      .sort((a, b) => b.rate - a.rate)
      .slice(0, 10)
      .map((x) => x.rate)
  })
  const hopBarLabels = computed(() => {
    const hops = health.value.hops || {}
    return Object.entries(hops)
      .map(([key, v]) => ({ key, rate: Number(v.try || 0) ? Math.round((Number(v.ok || 0) / Number(v.try || 0)) * 100) : 0 }))
      .sort((a, b) => b.rate - a.rate)
      .slice(0, 10)
      .map((x) => x.key)
  })

  const slowTimeline = computed(() => slowRequests.value.slice(0, 8).map((r) => ({
    time: r.at || '-', status: Number(r.ms || 0) > 10000 ? 'danger' : 'warning',
    content: (r.model || '?') + ' · ' + (r.ms || 0) + 'ms · ' + (r.status || ''),
    code: r.path || ''
  })))

  async function refresh() {
    try {
      const [h, st] = await Promise.all([fetchHealth(), fetchStats()])
      health.value = h || {}
      stats.value = st || h as unknown as ModelBus.Stats
      const acc = stats.value?.stats ?? (stats.value as unknown as Record<string, unknown>)
      recordSample(Number(acc?.requests ?? 0), Number(acc?.errors ?? 0))
      lastUpdated.value = new Date().toLocaleTimeString('zh-CN')
    } catch (e: unknown) {
      // 首次加载失败时保持空态，不打断页面
    }
  }
  function saveToken() {
    setAdminToken(token.value.trim())
    ElMessage.success('令牌已保存到浏览器本地')
    refresh()
  }
  async function handleReload() {
    acting.value = true
    try { const r = await postReload(); actionResult.value = typeof (r as unknown as { note?: unknown })?.note === 'string' ? (r as unknown as { note: string }).note : '热加载完成'; ElMessage.success('热加载完成') }
    catch (e: unknown) { actionResult.value = '热加载失败'; ElMessage.error('热加载失败') }
    finally { acting.value = false; refresh() }
  }
  async function handleDrain() {
    acting.value = true
    try { const r = await postDrain(); actionResult.value = '排空完成，等待 ' + (r?.waited_ms || 0) + 'ms'; ElMessage.success('排空完成') }
    catch (e: unknown) { actionResult.value = '排空失败'; ElMessage.error('排空失败') }
    finally { acting.value = false; refresh() }
  }

  let timer: ReturnType<typeof setInterval> | undefined
  onMounted(() => { refresh(); timer = setInterval(refresh, 5000) })
  onBeforeUnmount(() => { if (timer) clearInterval(timer) })
</script>
