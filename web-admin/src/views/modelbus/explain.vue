<template>
  <div class="modelbus-page">
    <ElCard header="链路解析诊断（/admin/explain）">
      <ElAlert title="输入模型名，查看它会走哪条上游链路、回退顺序和 reasoning guard 规则。" type="info" :closable="false" show-icon class="mb-3" />
      <ElInput v-model="model" placeholder="输入模型名，如 DeepSeek-4.1-Flash" clearable style="width: 380px" @keyup.enter="doExplain">
        <template #append><ElButton :loading="loading" @click="doExplain">解析</ElButton></template>
      </ElInput>
    </ElCard>

    <template v-if="result">
      <ElCard class="art-table-card mt-4" header="解析结果 · 诊断总览">
        <template #extra>
          <ElTag class="mr-2">{{ result.model || '(当前策略)' }}</ElTag>
          <ElTag :type="result.resolved ? 'success' : 'warning'">{{ result.resolved ? '已解析' : '未命中' }}</ElTag>
        </template>
        <ElRow :gutter="16">
          <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
            <ArtStatsCard title="链路跳数" :count="chainLength" description="目标链路中的 hop 总数" />
          </ElCol>
          <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
            <ArtStatsCard title="回退数量" :count="fallbackCount" description="目标配置中的 fallback 渠道数" />
          </ElCol>
          <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
            <ArtStatsCard title="候选状态" :count="stateCount" description="候选渠道的上游状态条数" />
          </ElCol>
          <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
            <ArtProgressCard :percentage="guardCoverage" title="Guard 策略覆盖率" :color="guardCoverage >= 80 ? '#18a058' : '#409eff'" description="guard.models 与 force_effort_models 去重后的覆盖数" />
          </ElCol>
        </ElRow>

        <ElRow :gutter="16" class="mt-4">
          <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
            <ElCard header="路由链路时间线">
              <ArtTimelineListCard :list="chainTimeline" title="Hop 顺序" subtitle="按返回顺序展示每条链路跳点" :max-count="10" />
            </ElCard>
          </ElCol>
          <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
            <ElCard header="候选渠道状态">
              <ArtRingChart :data="stateRingData" :radius="['45%', '70%']" center-text="状态" :show-label="true" :show-legend="true" legend-position="bottom" :height="'240px'" :is-empty="!stateCount" />
            </ElCard>
          </ElCol>
        </ElRow>

        <ElRow :gutter="16" class="mt-4">
          <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
            <ElCard header="链路配置摘要">
              <ElDescriptions :column="1" border>
                <ElDescriptionsItem label="解析模型">{{ result.model || '(当前策略)' }}</ElDescriptionsItem>
                <ElDescriptionsItem label="是否命中"><ElTag :type="result.resolved ? 'success' : 'warning'">{{ result.resolved ? '已解析' : '未命中' }}</ElTag></ElDescriptionsItem>
                <ElDescriptionsItem label="兜底渠道">{{ result.fallback_channel || '-' }}</ElDescriptionsItem>
                <ElDescriptionsItem label="Guard 启用"><ElTag :type="result.guard?.enabled ? 'success' : 'info'">{{ result.guard?.enabled ? '是' : '否' }}</ElTag></ElDescriptionsItem>
                <ElDescriptionsItem label="强制 effort">{{ result.guard?.force_effort || '-' }}</ElDescriptionsItem>
                <ElDescriptionsItem label="目标上游">{{ result.target ? (result.target.channel || '-') + ' · ' + (result.target.upstream || '-') + ' · ' + (result.target.protocol || '-') : '-' }}</ElDescriptionsItem>
              </ElDescriptions>
              <div class="mt-2 text-sm" v-if="result.target && result.target.fallbacks && result.target.fallbacks.length"><b>回退：</b>{{ result.target.fallbacks.join(' → ') }}</div>
            </ElCard>
          </ElCol>
          <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
            <ElCard header="渠道 × 协议矩阵">
              <ArtRadarChart :indicator="channelIndicators" :data="channelRadarData" :height="'252px'" :is-empty="!channelIndicators.length" />
            </ElCard>
          </ElCol>
        </ElRow>
      </ElCard>

      <ElCard class="art-table-card mt-4" header="解析结果 · 明细">
        <ElRow :gutter="16">
          <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
            <div class="mb-2"><b>目标链路：</b>{{ result.target ? (result.target.channel || '-') + ' · ' + (result.target.upstream || '-') + ' · ' + (result.target.base || '-') : '未命中路由，走兜底渠道' }}</div>
            <ElTable :data="result.target && result.target.chain || []" stripe size="small" max-height="260">
              <ElTableColumn type="index" label="#" width="50" />
              <ElTableColumn prop="channel" label="渠道" width="90" />
              <ElTableColumn prop="upstream" label="上游" min-width="180" />
              <ElTableColumn prop="base" label="Base URL" min-width="200" />
              <ElTableColumn prop="protocol" label="协议" width="100" />
              <ElTableColumn label="价格" width="90"><template #default="{row}">{{ row.price }}</template></ElTableColumn>
            </ElTable>
            <ElEmpty v-if="!result.target" description="该模型未命中路由，走兜底渠道" />
          </ElCol>
          <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
            <div class="mb-2"><b>候选状态：</b>{{ stateCount }} 条</div>
            <ElTable :data="result.states || []" stripe size="small" max-height="260">
              <ElTableColumn prop="channel" label="渠道" width="110" />
              <ElTableColumn prop="upstream" label="上游" min-width="180" />
              <ElTableColumn prop="state" label="状态" width="100">
                <template #default="{row}"><ElTag :type="row.state === 'ready' ? 'success' : 'warning'">{{ row.state || '-' }}</ElTag></template>
              </ElTableColumn>
              <ElTableColumn prop="proxy" label="代理" min-width="140" />
            </ElTable>
            <ElEmpty v-if="!stateCount" description="没有候选状态" />
          </ElCol>
        </ElRow>
      </ElCard>
    </template>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { explainModel } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusExplain' })
  const model = ref('')
  const result = ref<ModelBus.Explain | null>(null)
  const loading = ref(false)

  const chainLength = computed(() => result.value?.target?.chain?.length || 0)
  const fallbackCount = computed(() => result.value?.target?.fallbacks?.length || 0)
  const stateCount = computed(() => result.value?.states?.length || 0)
  const guardCoverage = computed(() => {
    const guard = result.value?.guard
    if (!guard?.enabled) return 0
    const all = new Set<string>([...(guard.models || []), ...(guard.force_effort_models || [])])
    return all.size ? Math.min(100, Math.round((all.size / Math.max(all.size, fallbackCount.value + chainLength.value)) * 100)) : 100
  })
  const chainTimeline = computed(() => {
    const items: Array<{ time: string, status: string, content: string, code?: string }> = []
    for (const [index, hop] of (result.value?.target?.chain || []).entries()) {
      items.push({
        time: 'hop ' + (index + 1),
        status: index === 0 ? 'success' : index === chainLength.value - 1 ? 'warning' : 'primary',
        content: (hop.channel || '-') + ' → ' + (hop.upstream || '-'),
        code: hop.protocol || hop.base || ''
      })
    }
    for (const [index, name] of (result.value?.target?.fallbacks || []).entries()) {
      items.push({
        time: 'fallback ' + (index + 1),
        status: 'warning',
        content: '回退渠道 ' + name,
        code: result.value?.fallback_channel || ''
      })
    }
    return items
  })
  const stateDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const s of result.value?.states || []) {
      const key = s.state || '-'
      counts.set(key, (counts.get(key) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value }))
  })
  const stateRingData = computed(() => stateDistribution.value.map(item => ({ name: item.name, value: item.value })))
  const channelRadarValues = computed(() => {
    const channels = new Set<string>()
    for (const hop of result.value?.target?.chain || []) if (hop.channel) channels.add(hop.channel)
    for (const s of result.value?.states || []) if (s.channel) channels.add(s.channel)
    return Array.from(channels).slice(0, 6).map(name => {
      const inChain = (result.value?.target?.chain || []).filter(h => h.channel === name).length
      const inStates = (result.value?.states || []).filter(s => s.channel === name && s.state === 'ready').length
      return { name, value: inChain + inStates }
    })
  })
  const channelIndicators = computed(() => {
    const rawMax = Math.max(1, ...channelRadarValues.value.map(v => v.value))
    const step = rawMax <= 10 ? 1 : Math.ceil(rawMax / 10)
    const max = Math.ceil(rawMax / step) * step
    return channelRadarValues.value.map(item => ({ name: item.name, max }))
  })
  const channelRadarData = computed(() => {
    if (!channelRadarValues.value.length) return []
    return [{ name: '链路与就绪状态', value: channelRadarValues.value.map(v => v.value) }]
  })

  async function doExplain() {
    loading.value = true
    try { result.value = await explainModel(model.value.trim()) } catch { result.value = null } finally { loading.value = false }
  }
  onMounted(doExplain)
</script>
