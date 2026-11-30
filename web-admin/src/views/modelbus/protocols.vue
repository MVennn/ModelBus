<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="协议映射与连接池 · 总览">
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="模型映射数" :count="protocolRows.length" description="go_protocols.json 中的模型-协议映射条数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="协议种类" :count="protocolDistribution.length" description="映射中出现的不同协议数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="活跃池数" :count="poolRows.length" description="pools.json 中当前启用的池数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="poolCoverage" :color="poolColor" title="池配置就绪度" description="存在池配置且含有效记录的完整度指标" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="协议占比">
            <ArtRingChart :data="protocolRingData" :radius="['45%', '70%']" center-text="协议" :show-label="true" :show-legend="true" legend-position="bottom" :height="'300px'" :is-empty="!protocolRows.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="协议模型数排名">
            <ArtHBarChart :data="protocolBarData" :x-axis-data="protocolBarLabels" :height="'300px'" :is-empty="!protocolDistribution.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="池状态分布">
            <ArtRingChart :data="poolStatusRing" :radius="['45%', '70%']" center-text="池" :show-label="true" :show-legend="true" legend-position="bottom" :height="'260px'" :is-empty="!poolRows.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="池配置元信息">
            <ElDescriptions :column="1" border v-if="poolMeta.version">
              <ElDescriptionsItem label="版本">{{ poolMeta.version }}</ElDescriptionsItem>
              <ElDescriptionsItem label="来源">{{ poolMeta.source }}</ElDescriptionsItem>
              <ElDescriptionsItem label="说明">{{ poolMeta.note }}</ElDescriptionsItem>
            </ElDescriptions>
            <ElAlert v-else title="当前无活跃池（集合体已停用）" type="info" :closable="false" show-icon />
            <div class="mt-3 text-xs text-gray-500">共 {{ poolRows.length }} 个池 · {{ protocolRows.length }} 条协议映射</div>
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElRow :gutter="16" class="mt-4">
      <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
        <ElCard class="art-table-card" header="OpenCode-Go 协议映射（go_protocols.json） · 明细">
          <ElTable :data="protocolRows" v-loading="loading" stripe max-height="560">
            <ElTableColumn prop="model" label="模型" min-width="200" />
            <ElTableColumn prop="protocol" label="协议" min-width="220" />
          </ElTable>
        </ElCard>
      </ElCol>
      <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
        <ElCard class="art-table-card" header="Qwen 连接池（pools.json） · 明细">
          <ElTable v-if="poolRows.length" :data="poolRows" stripe max-height="560">
            <ElTableColumn prop="name" label="池" min-width="160" />
            <ElTableColumn prop="detail" label="详情" min-width="240" />
          </ElTable>
          <ElAlert v-else title="当前无活跃池（集合体已停用）" type="info" :closable="false" show-icon />
        </ElCard>
      </ElCol>
    </ElRow>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchProtocols, fetchPools } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusProtocols' })
  const protocols = ref<Record<string,string>>({})
  const pools = ref<ModelBus.Pools>({})
  const loading = ref(false)
  const protocolRows = computed(() => Object.entries(protocols.value).map(([model, protocol]) => ({ model, protocol })))
  const poolRows = computed(() => (pools.value.pools || []).map((p:any) => ({ name: p.name || p.id, detail: JSON.stringify(p).slice(0,120) })))
  const poolMeta = computed(() => ({ version: pools.value.version, source: pools.value.source, note: pools.value.note }))

  // 协议占比与排名
  const protocolDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const row of protocolRows.value) {
      const key = row.protocol || '-'
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const protocolRingData = computed(() => protocolDistribution.value.slice(0, 10).map(x => ({ value: x.value, name: x.name })))
  const protocolBarData = computed(() => protocolDistribution.value.slice(0, 10).map(x => x.value))
  const protocolBarLabels = computed(() => protocolDistribution.value.slice(0, 10).map(x => x.name))

  // 池状态分布：按池对象中的 state/status/enabled 字段聚合
  const poolStatusDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const p of (pools.value.pools || []) as any[]) {
      const raw = p?.state || p?.status || (p?.enabled === false ? 'disabled' : p?.enabled === true ? 'enabled' : 'unknown')
      const key = String(raw)
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const poolStatusRing = computed(() => poolStatusDistribution.value.map(x => ({ value: x.value, name: x.name })))
  const poolCoverage = computed(() => {
    if (!poolRows.value.length) return 0
    const active = poolStatusDistribution.value.filter(x => !['disabled', 'stopped', 'inactive'].includes(x.name.toLowerCase())).reduce((a, b) => a + b.value, 0)
    return Math.round(active / poolRows.value.length * 100)
  })
  const poolColor = computed(() => poolCoverage.value >= 80 ? '#67c23a' : poolCoverage.value >= 40 ? '#e6a23c' : '#f56c6c')

  async function load() { loading.value = true; try { [protocols.value, pools.value] = await Promise.all([fetchProtocols(), fetchPools()]) } finally { loading.value = false } }
  onMounted(load)
</script>
