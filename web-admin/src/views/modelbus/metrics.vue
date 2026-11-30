<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="Prometheus 指标 - 总览">
      <template #extra>
        <ElButton size="small" @click="load">刷新</ElButton>
        <ElTag class="ml-2">{{ metricCount }} 个指标族</ElTag>
      </template>
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="指标族" :count="metricCount" description="Prometheus 文本中解析出的 # TYPE 指标族数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="样本总数" :count="totalSamples" description="所有指标族展开后的样本行数合计" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="指标类型" :count="typeDistribution.length" description="已解析指标族覆盖的 Prometheus 类型数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="maxFamilyShare" title="最大指标族样本占比" color="#409eff" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="指标族样本数排行（Top 12）">
            <ArtHBarChart :data="familyBarValues" :x-axis-data="familyBarLabels" :height="'280px'" :is-empty="!metrics.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="指标类型占比">
            <ArtRingChart :data="typeRingData" :radius="['45%', '70%']" center-text="类型" :show-label="true" :show-legend="true" legend-position="bottom" :height="'280px'" :is-empty="!typeDistribution.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="样本规模分层">
            <ArtBarChart :data="scaleBarValues" :x-axis-data="scaleBarLabels" :height="'240px'" :is-empty="!scaleDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="指标类型 × 样本规模">
            <ArtRadarChart :indicator="radarIndicators" :data="radarSeries" :height="'240px'" :is-empty="!radarIndicators.length" />
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="Prometheus 指标 - 明细">
      <template #extra>
        <ElInput v-model="filter" placeholder="过滤指标名" clearable style="width: 260px" />
      </template>
      <ElTable :data="filtered" v-loading="loading" stripe height="100%">
        <ElTableColumn prop="name" label="指标名" min-width="240" />
        <ElTableColumn prop="type" label="类型" width="110" />
        <ElTableColumn prop="series" label="样本数" width="90" />
        <ElTableColumn type="expand" width="50">
          <template #default="{row}">
            <div class="metric-raw"><div v-for="(l,i) in row.raw" :key="i">{{ l }}</div></div>
          </template>
        </ElTableColumn>
      </ElTable>
      <template #footer>
        <div class="text-sm text-gray-500">共 {{ filtered.length }} 个指标族，样本 {{ totalSamples }} 条</div>
      </template>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchMetrics } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusMetrics' })
  const text = ref('')
  const filter = ref('')
  const loading = ref(false)
  const metrics = computed(() => {
    const groups: Record<string, { name:string; type:string; raw:string[] }> = {}
    let cur = ''
    for (const line of text.value.split('\n')) {
      if (line.startsWith('# TYPE ')) {
        const [, , name, type] = line.split(/\s+/)
        cur = name
        groups[name] = { name, type: type || '', raw: [] }
      } else if (line.startsWith('# ')) continue
      else if (line.trim() && cur && groups[cur]) groups[cur].raw.push(line)
    }
    return Object.values(groups).map(g => ({ ...g, series: g.raw.length }))
  })
  const filtered = computed(() => metrics.value.filter(m => !filter.value || m.name.toLowerCase().includes(filter.value.toLowerCase())))
  const metricCount = computed(() => metrics.value.length)
  const totalSamples = computed(() => metrics.value.reduce((sum, m) => sum + m.series, 0))
  const typeDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const m of metrics.value) {
      const key = m.type || '未标注'
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const typeRingData = computed(() => typeDistribution.value.map(item => ({ name: item.name, value: item.value })))
  const topFamilies = computed(() => [...metrics.value].sort((a, b) => b.series - a.series).slice(0, 12))
  const familyBarLabels = computed(() => topFamilies.value.map(m => m.name))
  const familyBarValues = computed(() => topFamilies.value.map(m => m.series))
  const topFamily = computed(() => topFamilies.value[0])
  const maxFamilyShare = computed(() => totalSamples.value
    ? Math.round((topFamily.value?.series || 0) / totalSamples.value * 100)
    : 0)
  const scaleBuckets = [
    { name: '无样本', min: 0, max: 0 },
    { name: '1-4', min: 1, max: 4 },
    { name: '5-19', min: 5, max: 19 },
    { name: '20-99', min: 20, max: 99 },
    { name: '100+', min: 100, max: Number.MAX_SAFE_INTEGER }
  ]
  const scaleDistribution = computed(() => scaleBuckets.map(bucket => ({
    name: bucket.name,
    value: metrics.value.filter(m => m.series >= bucket.min && m.series <= bucket.max).length
  })))
  const scaleBarLabels = computed(() => scaleDistribution.value.map(item => item.name))
  const scaleBarValues = computed(() => scaleDistribution.value.map(item => item.value))
  // series 是 value/metricCount*100 的真实百分比，满刻度固定 100
  const radarIndicators = computed(() => typeDistribution.value.slice(0, 6).map(item => ({
    name: item.name,
    max: 100
  })))
  const radarSeries = computed(() => {
    const values = radarIndicators.value.map(indicator => {
      const entry = typeDistribution.value.find(item => item.name === indicator.name)
      return Math.round(((entry?.value || 0) / Math.max(metricCount.value, 1)) * 100)
    })
    return values.length ? [{ name: '类型占比（%）', value: values }] : []
  })
  async function load() { loading.value = true; try { text.value = await fetchMetrics() } finally { loading.value = false } }
  onMounted(load)
</script>
<style scoped>.metric-raw { font-family: monospace; font-size: 12px; max-height: 300px; overflow: auto; background: var(--el-fill-color-light); padding: 10px; }</style>
