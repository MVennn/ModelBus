<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="渠道健康 · 总览">
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="渠道总数" :count="channels.length" description="已配置的上下游通道数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="就绪渠道" :count="readyChannelCount" description="状态为 ready 的通道数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="子进程数" :count="childRows.length" description="当前运行的子进程数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="healthyRate" :color="healthyColor" title="整体健康度" description="就绪渠道占比 × 子进程在线占比的综合指标" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
          <ElCard header="渠道健康雷达">
            <ArtRadarChart :indicator="radarIndicators" :data="radarSeries" :height="'300px'" :is-empty="!channels.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
          <ElCard header="Upstream 分布">
            <ArtBarChart :data="upstreamBarData" :x-axis-data="upstreamBarLabels" :height="'300px'" :is-empty="!upstreamDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
          <ElCard header="子进程进度">
            <div class="flex flex-col gap-3">
              <ArtProgressCard v-for="p in childProgress" :key="p.title" :title="p.title" :percentage="p.percentage" :color="p.color" :stroke-width="6" />
              <div v-if="!childProgress.length" class="text-sm text-gray-400">暂无子进程数据</div>
            </div>
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="24" :xs="24" :sm="24" :md="24" :lg="24">
          <ArtTimelineListCard title="跳板状态时间线" subtitle="按跳板成功率排序，展示尝试/成功/忙/5xx/静默/无首块的健康画像" :list="hopTimeline" :max-count="8" />
        </ElCol>
      </ElRow>
    </ElCard>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12" v-for="ch in channels" :key="ch.name">
        <ElCard :header="ch.name + ' 上游通道'" class="mb-4">
          <ElDescriptions :column="1" border size="small">
            <ElDescriptionsItem label="状态"><ElTag :type="ch.data?.state==='ready'?'success':(ch.data?.state?'warning':'info')">{{ ch.data?.state || '未配置' }}</ElTag></ElDescriptionsItem>
            <ElDescriptionsItem label="Base URL">{{ ch.data?.base || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="端口">{{ ch.data?.port || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="PID">{{ ch.data?.pid || '-' }}</ElDescriptionsItem>
            <ElDescriptionsItem label="密钥"><ElTag :type="ch.data?.key?'success':'info'">{{ ch.data?.key?'已配置':'未配置' }}</ElTag></ElDescriptionsItem>
            <ElDescriptionsItem label="最近错误" v-if="ch.data?.last_error"><span class="text-red-500">{{ ch.data.last_error }}</span></ElDescriptionsItem>
          </ElDescriptions>
        </ElCard>
      </ElCol>
    </ElRow>

    <ElCard header="子进程（children） · 明细" class="art-table-card mt-2">
      <ElTable :data="childRows" v-loading="loading" stripe>
        <ElTableColumn prop="name" label="进程" width="140" />
        <ElTableColumn prop="pid" label="PID" width="90" />
        <ElTableColumn prop="port" label="端口" width="90" />
        <ElTableColumn label="状态" width="100"><template #default="{row}"><ElTag :type="row.state==='ready'?'success':'warning'">{{ row.state || '-' }}</ElTag></template></ElTableColumn>
        <ElTableColumn prop="policy" label="策略" width="120" />
        <ElTableColumn prop="idle_s" label="空闲(s)" width="100" />
        <ElTableColumn prop="last_error" label="最近错误" min-width="200" show-overflow-tooltip />
      </ElTable>
    </ElCard>

    <ElCard header="跳板健康统计（hops） · 明细" class="art-table-card mt-4">
      <ElTable :data="hopRows" stripe max-height="300">
        <ElTableColumn prop="name" label="跳板" min-width="260" />
        <ElTableColumn prop="try" label="尝试" width="90" />
        <ElTableColumn prop="ok" label="成功" width="90" />
        <ElTableColumn prop="busy" label="忙" width="90" />
        <ElTableColumn prop="e5xx" label="5xx" width="90" />
        <ElTableColumn prop="silent" label="静默" width="90" />
        <ElTableColumn prop="no_first_block" label="无首块" width="100" />
      </ElTable>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, onUnmounted, ref } from 'vue'
  import { fetchHealth } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusChannels' })
  const health = ref<ModelBus.Health>({})
  const loading = ref(false)
  let timer: any = null
  const channelNames = ['gemini','hajimi','opencode','qoder','qwen','workbuddy']
  const channels = computed(() => channelNames.map(name => ({ name, data: (health.value as any)[name] as ModelBus.ChannelState })))
  const childRows = computed(() => Object.entries(health.value.children || {}).map(([name, c]) => ({ name, ...c })))
  const hopRows = computed(() => Object.entries(health.value.hops || {}).map(([name, h]) => ({ name, ...h })))
  const num = (v?: number) => Number(v ?? 0)

  // 渠道健康度
  const readyChannelCount = computed(() => channels.value.filter(c => c.data?.state === 'ready').length)
  const childOnlineCount = computed(() => childRows.value.filter(c => ['ready','running','up'].includes(String(c.state || '').toLowerCase())).length)
  const channelReadyRate = computed(() => channels.value.length ? Math.round(readyChannelCount.value / channels.value.length * 100) : 0)
  const childOnlineRate = computed(() => childRows.value.length ? Math.round(childOnlineCount.value / childRows.value.length * 100) : 0)
  const healthyRate = computed(() => Math.round((channelReadyRate.value + childOnlineRate.value) / 2))
  const healthyColor = computed(() => healthyRate.value >= 80 ? '#67c23a' : healthyRate.value >= 50 ? '#e6a23c' : '#f56c6c')

  // 渠道健康雷达：每个渠道在「配置/端口/PID/密钥/就绪」五个维度的命中率
  const radarIndicators = computed(() => [
    { name: '就绪', max: 1 }, { name: 'Base URL', max: 1 },
    { name: '端口', max: 1 }, { name: 'PID', max: 1 }, { name: '密钥', max: 1 }
  ])
  const radarSeries = computed(() => channels.value.map(c => ({
    name: c.name,
    value: [
      c.data?.state === 'ready' ? 1 : 0,
      c.data?.base ? 1 : 0,
      num(c.data?.port) > 0 ? 1 : 0,
      num(c.data?.pid) > 0 ? 1 : 0,
      c.data?.key ? 1 : 0
    ]
  })))

  // Upstream 分布：按 health.upstream 对象计数，未配置时用通道 base 作为来源
  const upstreamDistribution = computed(() => {
    const counts = new Map<string, number>()
    const up = health.value.upstream || {}
    for (const [key, val] of Object.entries(up)) {
      const name = typeof val === 'object' && val !== null ? (val as any).channel || (val as any).name || key : key
      counts.set(String(name), (counts.get(String(name)) || 0) + 1)
    }
    if (!counts.size) {
      for (const c of channels.value) if (c.data?.base) counts.set(c.data.base, (counts.get(c.data.base) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const upstreamBarData = computed(() => upstreamDistribution.value.slice(0, 10).map(x => x.value))
  const upstreamBarLabels = computed(() => upstreamDistribution.value.slice(0, 10).map(x => x.name))

  // 子进程进度卡：按子进程核心指标映射为完成度
  const childProgress = computed(() => childRows.value.map(c => {
    const idle = num(c.idle_s)
    const hasError = Boolean(c.last_error)
    const percentage = hasError ? Math.max(10, 100 - idle) : (c.state === 'ready' || c.state === 'running' ? 100 : Math.max(5, 100 - Math.min(idle, 100)))
    return {
      title: c.name,
      percentage,
      color: hasError ? '#f56c6c' : percentage >= 80 ? '#67c23a' : '#e6a23c'
    }
  }))

  // 跳板时间线：按成功率排序，颜色反映健康等级
  const hopTimeline = computed(() => {
    const sorted = hopRows.value.map(h => {
      const tries = num((h as any).try), ok = num((h as any).ok)
      const rate = tries ? Math.round(ok / tries * 100) : 0
      return { name: h.name, tries, ok, rate, busy: num((h as any).busy), e5xx: num((h as any).e5xx), silent: num((h as any).silent) }
    }).sort((a, b) => b.rate - a.rate)
    return sorted.slice(0, 8).map(h => ({
      time: h.name,
      status: h.rate >= 90 ? 'success' : h.rate >= 60 ? 'warning' : 'danger',
      content: '成功率 ' + h.rate + '% · 尝试 ' + h.tries + ' / 成功 ' + h.ok,
      code: '忙 ' + h.busy + ' · 5xx ' + h.e5xx + ' · 静默 ' + h.silent
    }))
  })

  async function load() { loading.value = true; try { health.value = await fetchHealth() } finally { loading.value = false } }
  onMounted(() => { load(); timer = setInterval(load, 5000) })
  onUnmounted(() => { if (timer) clearInterval(timer) })
</script>
