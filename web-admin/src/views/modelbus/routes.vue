<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="路由表 - 总览">
      <template #extra>
        <ElTag class="mr-2">revision {{ data.revision ?? 0 }}</ElTag>
        <ElTag>共 {{ data.total ?? rows.length }} 条</ElTag>
      </template>
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="路由总数" :count="filtered.length" description="按当前筛选条件可见的路由条目数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="分组数" :count="groupDistribution.length" description="当前路由覆盖的 group 数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="协议数" :count="protocolDistribution.length" description="当前路由覆盖的协议种类" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="fallbackCoverage" title="回退覆盖率" color="#409eff" description="配置了 fallback 的路由占比" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="分组分布">
            <ArtHBarChart :data="groupBarData" :x-axis-data="groupBarLabels" :height="'240px'" :is-empty="!groupDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="协议占比">
            <ArtRingChart :data="protocolRingData" :radius="['45%', '70%']" center-text="协议" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!protocolDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="跳数分布">
            <ArtBarChart :data="hopBarData" :x-axis-data="hopBarLabels" :height="'240px'" :is-empty="!hopDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="Fallback 深度排行">
            <ArtHBarChart :data="fallbackRankValues" :x-axis-data="fallbackRankLabels" :height="'240px'" :is-empty="!fallbackRanking.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="主要链路时间线">
            <ArtTimelineListCard :list="timelineData" title="链路跳点" subtitle="按路由顺序展示前 12 条链路的跳点" :max-count="24" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="路由质量雷达">
            <ArtRadarChart :indicator="radarIndicators" :data="radarSeries" :height="'260px'" :is-empty="!radarIndicators.length" />
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="路由表 - 明细">
      <template #extra>
        <ElInput v-model="keyword" placeholder="搜索模型/分组/上游" clearable style="width: 260px" />
      </template>
      <ElTable :data="filtered" v-loading="loading" stripe height="100%">
        <ElTableColumn prop="model" label="统一模型" min-width="200" fixed />
        <ElTableColumn prop="group" label="分组" width="100" />
        <ElTableColumn label="协议" width="100"><template #default="{row}">{{ row.protocol || '-' }}</template></ElTableColumn>
        <ElTableColumn label="价格" width="90"><template #default="{row}">{{ row.price ?? '-' }}</template></ElTableColumn>
        <ElTableColumn label="链路" min-width="280">
          <template #default="{row}">
            <ElTag v-for="hop in row.hops || []" :key="hop.channel+hop.upstream" class="mr-1 mb-1" :type="hop.state==='ready'?'success':'warning'">
              {{ hop.channel }} → {{ hop.upstream }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="旧名" min-width="160"><template #default="{row}">{{ (row.legacy_ids||[]).join(', ') || '-' }}</template></ElTableColumn>
        <ElTableColumn type="expand" width="50">
          <template #default="{row}">
            <ElDescriptions :column="2" border size="small">
              <ElDescriptionsItem label="回退链">{{ (row.fallbacks||[]).join(' → ') || '-' }}</ElDescriptionsItem>
              <ElDescriptionsItem label="分组">{{ row.group }}</ElDescriptionsItem>
              <ElDescriptionsItem v-for="(hop,i) in row.hops||[]" :key="i" :label="'跳'+(i+1)">
                {{ hop.channel }} / {{ hop.upstream }} / {{ hop.base }} / {{ hop.protocol }} / {{ hop.price }}
              </ElDescriptionsItem>
            </ElDescriptions>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchRoutes } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusRoutes' })
  const data = ref<ModelBus.Routes>({})
  const loading = ref(false)
  const keyword = ref('')
  const rows = computed(() => data.value.models || [])
  const filtered = computed(() => rows.value.filter(r =>
    !keyword.value || JSON.stringify(r).toLowerCase().includes(keyword.value.toLowerCase())
  ))

  function countBy<T>(items: T[], keyOf: (item: T) => string): Array<{ name: string, value: number }> {
    const counts = new Map<string, number>()
    for (const item of items) {
      const key = keyOf(item) || '-'
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  }

  const groupDistribution = computed(() => countBy(filtered.value, r => r.group || '-'))
  const groupBarData = computed(() => groupDistribution.value.slice(0, 10).map(item => item.value))
  const groupBarLabels = computed(() => groupDistribution.value.slice(0, 10).map(item => item.name))
  const protocolDistribution = computed(() => countBy(filtered.value, r => r.protocol || '-'))
  const protocolRingData = computed(() => protocolDistribution.value.slice(0, 8).map(item => ({ value: item.value, name: item.name })))
  const hopDistribution = computed(() => {
    const raw = countBy(filtered.value, r => String((r.hops || []).length))
    return raw.sort((a, b) => Number(a.name) - Number(b.name))
  })
  const hopBarData = computed(() => hopDistribution.value.map(item => item.value))
  const hopBarLabels = computed(() => hopDistribution.value.map(item => item.name))
  const fallbackRanking = computed(() => filtered.value
    .map(r => ({ model: r.model, depth: (r.fallbacks || []).length }))
    .filter(item => item.depth > 0)
    .sort((a, b) => b.depth - a.depth)
    .slice(0, 10))
  const fallbackRankValues = computed(() => fallbackRanking.value.map(item => item.depth))
  const fallbackRankLabels = computed((): string[] => fallbackRanking.value.map(item => String(item.model ?? '-')))
  const fallbackCoverage = computed(() => filtered.value.length
    ? Math.round(filtered.value.filter(r => (r.fallbacks || []).length > 0).length / filtered.value.length * 100)
    : 0)
  const timelineData = computed(() => {
    const items: Array<{ time: string, status: string, content: string, code?: string }> = []
    for (const route of filtered.value.slice(0, 12)) {
      for (const [index, hop] of (route.hops || []).entries()) {
        items.push({
          time: route.model + " - hop" + (index + 1),
          status: hop.state === 'ready' ? 'success' : 'warning',
          content: hop.channel + " -> " + hop.upstream,
          code: hop.protocol || hop.base || ''
        })
      }
    }
    return items
  })
  const radarIndicators = computed(() => {
    const rawMax = Math.max(1, ...groupDistribution.value.map(g => g.value))
    const step = rawMax <= 10 ? 1 : Math.ceil(rawMax / 10)
    const max = Math.ceil(rawMax / step) * step
    return groupDistribution.value.slice(0, 6).map(item => ({ name: item.name, max }))
  })
  const radarSeries = computed(() => {
    const values = radarIndicators.value.map(indicator => {
      const entry = groupDistribution.value.find(g => g.name === indicator.name)
      return entry?.value ?? 0
    })
    return values.length ? [{ name: '分组规模（真实值）', value: values }] : []
  })

  async function load() { loading.value = true; try { data.value = await fetchRoutes() } finally { loading.value = false } }
  onMounted(load)
</script>