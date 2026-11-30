<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="模型能力矩阵 · 总览（catalog/model_caps.json）">
      <template #extra>
        <ElTag class="mr-2">模型 {{ filtered.length }}</ElTag>
        <ElTag>置信度均值 {{ confidenceAvg }}%</ElTag>
      </template>
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="模型总数" :count="filtered.length" description="当前筛选条件下的模型条目数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="toolCoverage" title="工具支持率" color="#409eff" description="supports_tool_call 为 true 的模型占比" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="imageCoverage" title="图像支持率" color="#18a058" description="supports_image 为 true 的模型占比" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="confidenceAvg" title="置信度均值" color="#f0a020" description="confidence 数字置信度平均值" />
        </ElCol>
      </ElRow>

      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="上下文档位">
            <ArtBarChart :data="contextBarData" :x-axis-data="contextBarLabels" :height="'240px'" :is-empty="!contextDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="最大输出档位">
            <ArtBarChart :data="outputBarData" :x-axis-data="outputBarLabels" :height="'240px'" :is-empty="!outputDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="工具支持率">
            <ArtRingChart :data="toolRingData" :radius="['45%', '70%']" center-text="工具" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!filtered.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="图像支持率">
            <ArtRingChart :data="imageRingData" :radius="['45%', '70%']" center-text="图像" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!filtered.length" />
          </ElCard>
        </ElCol>
      </ElRow>

      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="Reasoning 档位分布">
            <ArtHBarChart :data="reasoningBarData" :x-axis-data="reasoningBarLabels" :height="'260px'" :is-empty="!reasoningDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="Confidence 分布">
            <ArtHBarChart :data="confidenceBarData" :x-axis-data="confidenceBarLabels" :height="'260px'" :is-empty="!confidenceDistribution.length" />
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="模型能力矩阵 · 明细">
      <template #extra>
        <ElInput v-model="keyword" placeholder="搜索模型" clearable style="width: 220px" />
      </template>
      <ElTable :data="filtered" v-loading="loading" stripe height="100%">
        <ElTableColumn prop="display" label="模型" min-width="180" fixed />
        <ElTableColumn prop="channel" label="渠道" width="80" />
        <ElTableColumn prop="base_model" label="基础模型" min-width="180" />
        <ElTableColumn label="上下文" width="110"><template #default="{row}">{{ fmtK(row.context_window) }}</template></ElTableColumn>
        <ElTableColumn label="最大输出" width="110"><template #default="{row}">{{ fmtK(row.max_output_tokens) }}</template></ElTableColumn>
        <ElTableColumn label="工具" width="70"><template #default="{row}"><ElTag :type="row.supports_tool_call?'success':'info'">{{ row.supports_tool_call?'是':'否' }}</ElTag></template></ElTableColumn>
        <ElTableColumn label="图像" width="70"><template #default="{row}"><ElTag :type="row.supports_image?'success':'info'">{{ row.supports_image?'是':'否' }}</ElTag></template></ElTableColumn>
        <ElTableColumn label="思考档位" min-width="140"><template #default="{row}">{{ (row.reasoning_values||[]).join(', ') || '-' }}</template></ElTableColumn>
        <ElTableColumn prop="confidence" label="置信度" width="90" />
        <ElTableColumn prop="source" label="来源" width="120" />
        <ElTableColumn type="expand" width="50">
          <template #default="{row}">
            <ElDescriptions :column="2" border size="small">
              <ElDescriptionsItem label="原始模型">{{ row.base_model }}</ElDescriptionsItem>
              <ElDescriptionsItem label="API 类型">{{ row.api_type }}</ElDescriptionsItem>
              <ElDescriptionsItem label="推理映射">{{ row.reasoning_map }}</ElDescriptionsItem>
              <ElDescriptionsItem label="备注">{{ row.notes }}</ElDescriptionsItem>
            </ElDescriptions>
          </template>
        </ElTableColumn>
      </ElTable>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchCaps } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusCapabilities' })
  const data = ref<ModelBus.Caps>({})
  const loading = ref(false)
  const keyword = ref('')
  const filtered = computed(() => (data.value.models || []).filter(m =>
    !keyword.value || (m.display || '').toLowerCase().includes(keyword.value.toLowerCase()) || (m.base_model || '').toLowerCase().includes(keyword.value.toLowerCase())
  ))
  function fmtK(n?: number) { return n ? (n >= 1000 ? (n/1000).toFixed(0) + 'K' : String(n)) : '-' }

  function countBy<T>(items: T[], keyOf: (item: T) => string): Array<{ name: string, value: number }> {
    const counts = new Map<string, number>()
    for (const item of items) {
      const key = keyOf(item) || '-'
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  }
  function bucket(n: number | undefined, step: number) {
    if (typeof n !== 'number' || n <= 0) return '-'
    return Math.ceil(n / step) * step >= 1000
      ? (Math.ceil(n / step) * step / 1000).toFixed(0) + 'K'
      : String(Math.ceil(n / step) * step)
  }

  const contextDistribution = computed(() => countBy(filtered.value, m => bucket(m.context_window, 32768)))
  const contextBarLabels = computed(() => contextDistribution.value.slice(0, 10).map(item => item.name))
  const contextBarData = computed(() => contextDistribution.value.slice(0, 10).map(item => item.value))
  const outputDistribution = computed(() => countBy(filtered.value, m => bucket(m.max_output_tokens, 4096)))
  const outputBarLabels = computed(() => outputDistribution.value.slice(0, 10).map(item => item.name))
  const outputBarData = computed(() => outputDistribution.value.slice(0, 10).map(item => item.value))
  const toolCoverage = computed(() => filtered.value.length ? Math.round(filtered.value.filter(m => m.supports_tool_call).length / filtered.value.length * 100) : 0)
  const imageCoverage = computed(() => filtered.value.length ? Math.round(filtered.value.filter(m => m.supports_image).length / filtered.value.length * 100) : 0)
  const toolRingData = computed(() => [
    { name: '支持工具', value: filtered.value.filter(m => m.supports_tool_call).length },
    { name: '不支持', value: filtered.value.filter(m => !m.supports_tool_call).length }
  ].filter(item => item.value > 0))
  const imageRingData = computed(() => [
    { name: '支持图像', value: filtered.value.filter(m => m.supports_image).length },
    { name: '不支持', value: filtered.value.filter(m => !m.supports_image).length }
  ].filter(item => item.value > 0))
  const reasoningDistribution = computed(() => {
    const values: string[] = []
    for (const m of filtered.value) for (const r of (m.reasoning_values || [])) if (r) values.push(r)
    return countBy(values.map(v => ({ name: v })), item => item.name)
  })
  const reasoningBarLabels = computed(() => reasoningDistribution.value.slice(0, 12).map(item => item.name))
  const reasoningBarData = computed(() => reasoningDistribution.value.slice(0, 12).map(item => item.value))
  const confidenceDistribution = computed(() => countBy(filtered.value, m => m.confidence || '-'))
  const confidenceBarLabels = computed(() => confidenceDistribution.value.map(item => item.name))
  const confidenceBarData = computed(() => confidenceDistribution.value.map(item => item.value))
  const confidenceScore: Record<string, number> = { high: 100, medium: 75, low: 50 }
  const confidenceAvg = computed(() => {
    const values = filtered.value
      .map(m => {
        const c = String(m.confidence || '').toLowerCase()
        if (confidenceScore[c] !== undefined) return confidenceScore[c]
        const n = Number(c)
        return Number.isFinite(n) && n > 0 ? (n > 1 ? n : n * 100) : undefined
      })
      .filter((n): n is number => n !== undefined && n > 0)
    return values.length ? Math.round(values.reduce((a, b) => a + b, 0) / values.length) : 0
  })

  async function load() { loading.value = true; try { data.value = await fetchCaps() } finally { loading.value = false } }
  onMounted(load)
</script>
