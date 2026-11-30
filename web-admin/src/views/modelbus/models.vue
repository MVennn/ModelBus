<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="模型目录 - 总览">
      <template #extra>
        <ElTag class="mr-2">当前 scope: {{ scope }}</ElTag>
        <ElTag>目录总数 {{ data.catalog_total ?? 0 }}</ElTag>
      </template>
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="当前模型" :count="filtered.length" description="按当前筛选条件可见的模型条目数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="分组数" :count="groupDistribution.length" description="当前模型覆盖的 group 数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="归属方" :count="ownerDistribution.length" description="当前模型覆盖的 owned_by 数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="hopCompletionRate" title="链路完整率" :color="hopCompletionColor" description="具备 chain_hops 的模型占比" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="Scope 分布">
            <ArtRingChart :data="scopeRingData" :radius="['45%', '70%']" center-text="模型" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!filtered.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="分组排名">
            <ArtHBarChart :data="groupBarData" :x-axis-data="groupBarLabels" :height="'240px'" :is-empty="!groupDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="链跳深度">
            <ArtBarChart :data="hopBarData" :x-axis-data="hopBarLabels" :height="'240px'" :is-empty="!hopDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="归属占比">
            <ArtRingChart :data="ownerRingData" :radius="['45%', '70%']" center-text="归属" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!ownerDistribution.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="分组与链跳热力透视">
            <ArtRadarChart :indicator="radarIndicators" :data="radarSeries" :height="'260px'" :is-empty="!radarIndicators.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="链跳与分组散点">
            <ArtScatterChart :data="hopScatterData" :symbol-size="Number(16)" :height="'260px'" :is-empty="!hopScatterData.length" />
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="模型目录 - 明细">
      <template #extra>
        <ElRadioGroup v-model="scope" size="small" @change="load">
          <ElRadioButton value="canonical">统一名</ElRadioButton>
          <ElRadioButton value="legacy">旧名</ElRadioButton>
          <ElRadioButton value="all">全部</ElRadioButton>
        </ElRadioGroup>
        <ElInput v-model="keyword" placeholder="搜索模型" clearable style="width: 200px;margin-left:12px" />
      </template>
      <ElTable :data="filtered" v-loading="loading" stripe height="100%">
        <ElTableColumn prop="id" label="模型 ID" min-width="220" />
        <ElTableColumn prop="canonical_id" label="统一名" min-width="200" />
        <ElTableColumn prop="group" label="分组" width="110" />
        <ElTableColumn prop="owned_by" label="归属" width="120" />
        <ElTableColumn label="链跳" width="90"><template #default="{row}">{{ row.chain_hops ?? '-' }}</template></ElTableColumn>
        <ElTableColumn prop="object" label="类型" width="100" />
      </ElTable>
      <template #footer>
        <div class="text-sm text-gray-500">共 {{ filtered.length }} 条，当前 scope: {{ scope }}，目录总数 {{ data.catalog_total ?? 0 }}</div>
      </template>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchModels } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusModels' })
  const scope = ref<'canonical'|'legacy'|'all'>('canonical')
  const data = ref<ModelBus.Models>({})
  const loading = ref(false)
  const keyword = ref('')
  const filtered = computed(() => (data.value.data || []).filter(m =>
    !keyword.value || JSON.stringify(m).toLowerCase().includes(keyword.value.toLowerCase())
  ))

  function countBy<T>(items: T[], keyOf: (item: T) => string): Array<{ name: string, value: number }> {
    const counts = new Map<string, number>()
    for (const item of items) {
      const key = keyOf(item) || '-'
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  }

  const scopeRingData = computed(() => [
    { name: scope.value, value: filtered.value.length }
  ])
  const groupDistribution = computed(() => countBy(filtered.value, m => m.group || '-'))
  const groupBarData = computed(() => groupDistribution.value.slice(0, 10).map(item => item.value))
  const groupBarLabels = computed(() => groupDistribution.value.slice(0, 10).map(item => item.name))
  const ownerDistribution = computed(() => countBy(filtered.value, m => m.owned_by || '-'))
  const ownerRingData = computed(() => ownerDistribution.value.slice(0, 8).map(item => ({ value: item.value, name: item.name })))
  const hopDistribution = computed(() => {
    const raw = countBy(filtered.value, m => String(m.chain_hops ?? '未标注'))
    const order = (name: string) => name === '未标注' ? Number.MAX_SAFE_INTEGER : Number(name)
    return raw.sort((a, b) => order(a.name) - order(b.name))
  })
  const hopBarData = computed(() => hopDistribution.value.map(item => item.value))
  const hopBarLabels = computed(() => hopDistribution.value.map(item => item.name))
  const hopCompletionRate = computed(() => filtered.value.length
    ? Math.round(filtered.value.filter(m => m.chain_hops !== undefined && m.chain_hops !== null).length / filtered.value.length * 100)
    : 0)
  const hopCompletionColor = computed(() => hopCompletionRate.value >= 80 ? '#18a058' : hopCompletionRate.value >= 50 ? '#f0a020' : '#d03050')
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
  const hopScatterData = computed(() => filtered.value
    .filter(m => typeof m.chain_hops === 'number')
    .map((m, index) => ({ value: [index + 1, m.chain_hops as number] })))

  async function load() { loading.value = true; try { data.value = await fetchModels(scope.value) } finally { loading.value = false } }
  onMounted(load)
</script>