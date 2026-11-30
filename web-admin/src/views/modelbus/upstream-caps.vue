<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="上游能力对比 · 总览（catalog/upstream_caps.json）">
      <template #extra>
        <ElTag class="mr-2">模型 {{ rows.length }}</ElTag>
        <ElTag type="warning">冲突 {{ conflictTotal }}</ElTag>
      </template>
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="上游模型" :count="rows.length" description="比较视图覆盖的模型条目数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="冲突总数" :count="conflictTotal" description="所有模型 conflicts 数组长度之和" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="conflictModelRate" title="冲突模型占比" color="#f0a020" description="至少含一条 conflict 的模型比例" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="toolRate" title="工具支持率" color="#409eff" description="upstream supports_tool_call 为 true 的占比" />
        </ElCol>
      </ElRow>

      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="上下文窗口：本地 vs 上游">
            <ArtBarChart :data="contextCompareData" :x-axis-data="contextLabels" :height="'260px'" :show-legend="true" :is-empty="!contextLabels.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="最大输出：本地 vs 上游">
            <ArtBarChart :data="outputCompareData" :x-axis-data="outputLabels" :height="'260px'" :show-legend="true" :is-empty="!outputLabels.length" />
          </ElCard>
        </ElCol>
      </ElRow>

      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="工具支持率">
            <ArtRingChart :data="toolSupportData" :radius="['45%', '70%']" center-text="工具" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!rows.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ElCard header="图像支持率">
            <ArtRingChart :data="imageSupportData" :radius="['45%', '70%']" center-text="图像" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!rows.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="冲突时间线">
            <ArtTimelineListCard :list="conflictTimeline" title="Conflicts" subtitle="按模型顺序展开所有冲突项" :max-count="12" />
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="上游能力对比 · 明细">
      <ElTable :data="rows" v-loading="loading" stripe height="100%">
        <ElTableColumn prop="display" label="模型" min-width="180" fixed />
        <ElTableColumn prop="channel" label="渠道" width="80" />
        <ElTableColumn label="上下文" width="110"><template #default="{row}">{{ fmtK(row.context_window) }}</template></ElTableColumn>
        <ElTableColumn label="最大输出" width="110"><template #default="{row}">{{ fmtK(row.max_output_tokens) }}</template></ElTableColumn>
        <ElTableColumn label="工具" width="70"><template #default="{row}"><ElTag :type="row.supports_tool_call?'success':'info'">{{ row.supports_tool_call?'是':'否' }}</ElTag></template></ElTableColumn>
        <ElTableColumn label="图像" width="70"><template #default="{row}"><ElTag :type="row.supports_image?'success':'info'">{{ row.supports_image?'是':'否' }}</ElTag></template></ElTableColumn>
        <ElTableColumn label="冲突" width="80"><template #default="{row}"><ElTag :type="(row.conflicts||[]).length?'warning':'success'">{{ (row.conflicts||[]).length }}</ElTag></template></ElTableColumn>
        <ElTableColumn prop="notes" label="备注" min-width="200" show-overflow-tooltip />
      </ElTable>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchUpstreamCaps } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusUpstreamCaps' })
  const data = ref<ModelBus.UpstreamCaps>({})
  const loading = ref(false)
  const rows = computed(() => data.value.models || [])
  function fmtK(n?: number) { return n ? (n >= 1000 ? (n/1000).toFixed(0) + 'K' : String(n)) : '-' }

  function localValue(row: ModelBus.UpstreamCapsModel, field: 'context_window' | 'max_output_tokens'): number {
    const sources = (row.field_sources || {}) as Record<string, unknown>
    const raw = sources[field]
    if (typeof raw === 'number' && Number.isFinite(raw)) return raw
    if (raw && typeof raw === 'object') {
      const obj = raw as Record<string, unknown>
      for (const key of ['local', 'value', 'catalog']) {
        const v = obj[key]
        if (typeof v === 'number' && Number.isFinite(v)) return v
      }
    }
    return 0
  }
  function upstreamValue(row: ModelBus.UpstreamCapsModel, field: 'context_window' | 'max_output_tokens'): number {
    const sources = (row.field_sources || {}) as Record<string, unknown>
    const raw = sources[field]
    if (raw && typeof raw === 'object') {
      const obj = raw as Record<string, unknown>
      for (const key of ['upstream', 'remote', 'value']) {
        const v = obj[key]
        if (typeof v === 'number' && Number.isFinite(v)) return v
      }
    }
    const cross = row.cross as Record<string, unknown> | undefined
    if (cross && typeof cross[field] === 'number') return cross[field] as number
    return Number(row[field]) || 0
  }

  const contextRows = computed(() => rows.value.filter(r => localValue(r, 'context_window') > 0 || upstreamValue(r, 'context_window') > 0).slice(0, 12))
  const contextLabels = computed(() => contextRows.value.map(r => r.display || r.base || '-'))
  const contextLocalData = computed(() => contextRows.value.map(r => localValue(r, 'context_window')))
  const contextUpstreamData = computed(() => contextRows.value.map(r => upstreamValue(r, 'context_window')))
  const contextCompareData = computed(() => [
    { name: '本地', data: contextLocalData.value },
    { name: '上游', data: contextUpstreamData.value }
  ])
  const outputRows = computed(() => rows.value.filter(r => localValue(r, 'max_output_tokens') > 0 || upstreamValue(r, 'max_output_tokens') > 0).slice(0, 12))
  const outputLabels = computed(() => outputRows.value.map(r => r.display || r.base || '-'))
  const outputLocalData = computed(() => outputRows.value.map(r => localValue(r, 'max_output_tokens')))
  const outputUpstreamData = computed(() => outputRows.value.map(r => upstreamValue(r, 'max_output_tokens')))
  const outputCompareData = computed(() => [
    { name: '本地', data: outputLocalData.value },
    { name: '上游', data: outputUpstreamData.value }
  ])
  const toolSupportData = computed(() => [
    { name: '支持工具', value: rows.value.filter(r => r.supports_tool_call).length },
    { name: '不支持', value: rows.value.filter(r => !r.supports_tool_call).length }
  ].filter(item => item.value > 0))
  const imageSupportData = computed(() => [
    { name: '支持图像', value: rows.value.filter(r => r.supports_image).length },
    { name: '不支持', value: rows.value.filter(r => !r.supports_image).length }
  ].filter(item => item.value > 0))
  const toolRate = computed(() => rows.value.length ? Math.round(rows.value.filter(r => r.supports_tool_call).length / rows.value.length * 100) : 0)
  const conflictTotal = computed(() => rows.value.reduce((sum, r) => sum + (r.conflicts || []).length, 0))
  const conflictModelRate = computed(() => rows.value.length ? Math.round(rows.value.filter(r => (r.conflicts || []).length > 0).length / rows.value.length * 100) : 0)
  const conflictTimeline = computed(() => {
    const items: Array<{ time: string, status: string, content: string, code?: string }> = []
    for (const row of rows.value) {
      for (const [index, conflict] of (row.conflicts || []).entries()) {
        items.push({
          time: (row.display || row.base || '-') + ' #' + (index + 1),
          status: 'warning',
          content: typeof conflict === 'string' ? conflict : JSON.stringify(conflict),
          code: row.channel || ''
        })
      }
    }
    return items
  })

  async function load() { loading.value = true; try { data.value = await fetchUpstreamCaps() } finally { loading.value = false } }
  onMounted(load)
</script>
