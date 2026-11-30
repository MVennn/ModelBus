<template>
  <div class="modelbus-page">
    <ElAlert
      title="配置只读视图"
      description="来自 gateways/zgate/zgate.json；token / apiKey / session / keyEnv 等敏感字段已自动替换为占位符。"
      type="warning" :closable="false" show-icon class="mb-3"
    />
    <ElCard class="art-table-card" header="zgate 配置 - 总览">
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="配置字段" :count="flattened.length" description="脱敏配置树展开后的叶子字段总数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="配置分块" :count="topLevelSections.length" description="顶层配置块数量（listen / upstreams / children 等）" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="敏感占位" :count="maskedFields.length" description="以 <SET> / <EMPTY> 占位展示的敏感字段数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="maskedRatio" title="敏感字段占比" color="#f0a020" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="配置分块字段规模">
            <ArtHBarChart :data="sectionBarValues" :x-axis-data="sectionBarLabels" :height="'280px'" :is-empty="!topLevelSections.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="字段值形态分布">
            <ArtRingChart :data="valueRingData" :radius="['45%', '70%']" center-text="字段" :show-label="true" :show-legend="true" legend-position="bottom" :height="'280px'" :is-empty="!valueDistribution.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
          <ArtProgressCard :percentage="sectionCoverage" title="Top 6 分块字段覆盖率" color="#409eff" />
        </ElCol>
        <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
          <ArtProgressCard :percentage="booleanRatio" title="布尔开关占比" color="#18a058" />
        </ElCol>
        <ElCol :span="8" :xs="24" :sm="12" :md="12" :lg="8">
          <ArtProgressCard :percentage="arrayRatio" title="数组字段占比" color="#909399" />
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="zgate 配置 - 脱敏配置树">
      <template #extra>
        <ElInput v-model="filter" placeholder="过滤字段名" clearable style="width: 220px" />
      </template>
      <ElTree :data="treeData" :filter-node-method="filterNode" :default-expanded-keys="['listen','channelPolicy','reasoningGuard','log','upstreams','children']" node-key="key" ref="treeRef">
        <template #default="{ data }">
          <span class="tree-node">
            <span class="font-medium">{{ data.label }}</span>
            <ElTag v-if="data.value !== undefined" size="small" :type="data.masked ? 'danger' : 'info'">{{ data.value }}</ElTag>
          </span>
        </template>
      </ElTree>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { ref, watch, computed, nextTick } from 'vue'
  import { fetchConfig } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusConfig' })
  const config = ref<Record<string, unknown>>({})
  const filter = ref('')
  const treeRef = ref<any>(null)
  const treeData = computed(() => buildTree(config.value, ''))
  function isMasked(v: unknown): boolean {
    return typeof v === 'string' && /<SET>|<EMPTY>/.test(v)
  }
  function formatValue(v: unknown): string {
    if (Array.isArray(v)) return '[' + v.length + ' 项]'
    if (v !== null && typeof v === 'object') return '{...}'
    return String(v)
  }
  function buildTree(obj: any, prefix: string): any[] {
    return Object.entries(obj || {}).map(([k, v]) => {
      const key = prefix ? prefix + '.' + k : k
      const masked = typeof v === 'string' && /<SET>|<EMPTY>/.test(v)
      if (v && typeof v === 'object' && !Array.isArray(v) && !masked) {
        return { key, label: k, children: buildTree(v, key) }
      }
      let display: string | undefined
      if (Array.isArray(v)) display = '[' + v.length + ' 项]'
      else if (v !== null && typeof v === 'object') display = '{...}'
      else display = String(v)
      return { key, label: k, value: display, masked }
    })
  }
  function flattenTree(nodes: any[]): any[] {
    return nodes.flatMap(node => node.children ? [node, ...flattenTree(node.children)] : [node])
  }
  const flattened = computed(() => flattenTree(treeData.value).filter(node => node.value !== undefined))
  const topLevelSections = computed(() => treeData.value.map(node => ({
    name: node.label,
    count: flattenTree(node.children || []).filter(child => child.value !== undefined).length
  })).sort((a, b) => b.count - a.count))
  const sectionBarLabels = computed(() => topLevelSections.value.map(item => item.name))
  const sectionBarValues = computed(() => topLevelSections.value.map(item => item.count))
  const sectionCoverage = computed(() => {
    const topCount = topLevelSections.value.slice(0, 6).reduce((sum, item) => sum + item.count, 0)
    return flattened.value.length ? Math.round(topCount / flattened.value.length * 100) : 0
  })
  const maskedFields = computed(() => flattened.value.filter(node => node.masked))
  const maskedRatio = computed(() => flattened.value.length
    ? Math.round(maskedFields.value.length / flattened.value.length * 100)
    : 0)
  const valueDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const node of flattened.value) {
      let kind = '文本'
      if (node.masked) kind = '敏感占位'
      else if (/^\[\d+ 项\]$/.test(node.value || '')) kind = '数组'
      else if (node.value === 'true' || node.value === 'false') kind = '布尔开关'
      else if (/^-?\d+(\.\d+)?$/.test(node.value || '')) kind = '数值'
      counts.set(kind, (counts.get(kind) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const valueRingData = computed(() => valueDistribution.value.map(item => ({ name: item.name, value: item.value })))
  const booleanRatio = computed(() => flattened.value.length
    ? Math.round(flattened.value.filter(node => node.value === 'true' || node.value === 'false').length / flattened.value.length * 100)
    : 0)
  const arrayRatio = computed(() => flattened.value.length
    ? Math.round(flattened.value.filter(node => /^\[\d+ 项\]$/.test(node.value || '')).length / flattened.value.length * 100)
    : 0)
  function filterNode(value: string, data: any) {
    if (!value) return true
    return (data.label || '').toLowerCase().includes(value.toLowerCase()) || (data.key || '').toLowerCase().includes(value.toLowerCase())
  }
  watch(filter, (v) => { nextTick(() => treeRef.value?.filter(v)) })
  async function load() { try { config.value = await fetchConfig() } catch {} }
  load()
</script>
<style scoped>
.tree-node { display: inline-flex; align-items: center; gap: 8px; }
</style>
