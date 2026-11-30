<template>
  <div class="modelbus-page">
    <ElTabs v-model="tab">
      <ElTabPane label="WorkBuddy 费率" name="wb">
        <ElCard class="art-table-card" header="WorkBuddy 费率 · 总览">
          <template #extra>
            <ElTag class="mr-2">模型数 {{ wb.length }}</ElTag>
            <ElTag>促销中 {{ promoCount }}</ElTag>
          </template>
          <ElRow :gutter="16">
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtStatsCard title="平均标准价" :count="avgListRate" :decimals="2" description="全部模型的标准费率均值" />
            </ElCol>
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtStatsCard title="平均有效价" :count="avgEffRate" :decimals="2" description="全部模型的实际结算费率均值" />
            </ElCol>
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtStatsCard title="思考档位型号" :count="modelsWithEfforts" description="支持 reasoning efforts 的模型数" />
            </ElCol>
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtProgressCard :percentage="discountCoverage" :color="discountColor" title="折扣覆盖率" description="有效价低于标准价的模型占比" />
            </ElCol>
          </ElRow>
          <ElRow :gutter="16" class="mt-4">
            <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
              <ElCard header="费率分布（标准价 vs 有效价）">
                <ArtHBarChart :data="rateBarData" :x-axis-data="rateBarLabels" :height="'320px'" :show-legend="true" :is-empty="!wb.length" />
              </ElCard>
            </ElCol>
            <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
              <ElCard header="efforts 档位分布">
                <ArtBarChart :data="effortBarData" :x-axis-data="effortBarLabels" :height="'320px'" :is-empty="!effortDistribution.length" />
              </ElCard>
            </ElCol>
          </ElRow>
          <ElRow :gutter="16" class="mt-4">
            <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
              <ElCard header="能力支持占比">
                <ArtRingChart :data="capabilityRingData" :radius="['45%', '70%']" center-text="能力" :show-label="true" :show-legend="true" legend-position="bottom" :height="'260px'" :is-empty="!wb.length" />
              </ElCard>
            </ElCol>
            <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
              <ElCard header="促销折扣强度">
                <ArtHBarChart :data="discountBarData" :x-axis-data="discountBarLabels" :height="'260px'" :is-empty="!discountModels.length" />
              </ElCard>
            </ElCol>
          </ElRow>
        </ElCard>

        <ElCard class="art-table-card mt-4" header="WorkBuddy 费率 · 明细">
          <ElTable :data="wb" v-loading="loading" stripe>
            <ElTableColumn prop="id" label="模型" min-width="160" fixed />
            <ElTableColumn label="标准价" width="100"><template #default="{row}">{{ row.list_rate }}</template></ElTableColumn>
            <ElTableColumn label="有效价" width="100"><template #default="{row}">{{ row.eff_rate }}</template></ElTableColumn>
            <ElTableColumn prop="credits" label="积分" width="100" />
            <ElTableColumn prop="promo_label" label="促销" width="120" />
            <ElTableColumn label="上下文" width="100"><template #default="{row}">{{ fmtK(row.ctx) }}</template></ElTableColumn>
            <ElTableColumn label="最大输出" width="100"><template #default="{row}">{{ fmtK(row.out) }}</template></ElTableColumn>
            <ElTableColumn label="工具" width="70"><template #default="{row}"><ElTag :type="row.tool?'success':'info'">{{ row.tool?'是':'否' }}</ElTag></template></ElTableColumn>
            <ElTableColumn label="图像" width="70"><template #default="{row}"><ElTag :type="row.img?'success':'info'">{{ row.img?'是':'否' }}</ElTag></template></ElTableColumn>
            <ElTableColumn label="思考档位" min-width="140"><template #default="{row}">{{ (row.efforts||[]).join(', ') || '-' }}</template></ElTableColumn>
            <ElTableColumn prop="default_effort" label="默认档" width="90" />
          </ElTable>
        </ElCard>
      </ElTabPane>

      <ElTabPane label="Qoder 错峰价" name="qd">
        <ElCard class="art-table-card" header="Qoder 错峰价 · 总览">
          <template #extra>
            <ElTag class="mr-2">模型数 {{ qdRows.length }}</ElTag>
            <ElTag>错峰启用 {{ qdActiveCount }}</ElTag>
          </template>
          <ElRow :gutter="16">
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtStatsCard title="平均标准价" :count="avgQdPrice" :decimals="2" description="Qoder 模型基准价均值" />
            </ElCol>
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtStatsCard title="峰谷平均价" :count="avgPeakValley" :decimals="2" description="峰时与谷时价格均值" />
            </ElCol>
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtProgressCard :percentage="qdActiveRate" :color="discountColor" title="错峰启用率" description="开启 off_peak 的模型占比" />
            </ElCol>
            <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
              <ArtStatsCard title="最大价差" :count="maxPeakValleyGap" :decimals="2" description="峰时减谷时的最大价差" />
            </ElCol>
          </ElRow>
          <ElRow :gutter="16" class="mt-4">
            <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
              <ElCard header="峰谷价对比">
                <ArtBarChart :data="peakValleyData" :x-axis-data="qdChartLabels" :height="'360px'" :show-legend="true" :is-empty="!qdRows.length" />
              </ElCard>
            </ElCol>
            <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
              <ElCard header="折扣系数分布">
                <ArtHBarChart :data="discountFactorData" :x-axis-data="discountFactorLabels" :height="'360px'" :is-empty="!discountFactorLabels.length" />
              </ElCard>
            </ElCol>
          </ElRow>
        </ElCard>

        <ElCard class="art-table-card mt-4" header="Qoder 错峰价 · 明细">
          <ElTable :data="qdRows" v-loading="loading" stripe>
            <ElTableColumn prop="model" label="模型" min-width="170" fixed />
            <ElTableColumn label="标准价" width="90"><template #default="{row}">{{ row.price }}</template></ElTableColumn>
            <ElTableColumn label="峰时" width="90"><template #default="{row}">{{ row.peak }}</template></ElTableColumn>
            <ElTableColumn label="谷时" width="90"><template #default="{row}">{{ row.valley }}</template></ElTableColumn>
            <ElTableColumn label="错峰启用" width="100"><template #default="{row}"><ElTag :type="row.off_peak?.active?'success':'info'">{{ row.off_peak?.active?'是':'否' }}</ElTag></template></ElTableColumn>
            <ElTableColumn label="折扣系数" width="100"><template #default="{row}">{{ row.off_peak?.discount_factor ?? '-' }}</template></ElTableColumn>
            <ElTableColumn label="窗口" min-width="180"><template #default="{row}">{{ row.off_peak?.window_start }} ~ {{ row.off_peak?.window_end }} ({{ row.off_peak?.timezone }})</template></ElTableColumn>
            <ElTableColumn prop="off_peak.badge" label="标签" width="110" />
          </ElTable>
        </ElCard>
      </ElTabPane>
    </ElTabs>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchPricingWb, fetchPricingQd } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusPricing' })
  const tab = ref('wb')
  const wb = ref<ModelBus.PricingWb[]>([])
  const qd = ref<Record<string, ModelBus.PricingQd>>({})
  const loading = ref(false)
  const qdRows = computed(() => Object.entries(qd.value).map(([model, v]) => ({ model, ...v })))
  function fmtK(n?: number) { return n ? (n >= 1000 ? (n/1000).toFixed(0) + 'K' : String(n)) : '-' }
  const num = (v?: number) => Number(v ?? 0)
  const avg = (nums: number[]) => nums.length ? nums.reduce((a, b) => a + b, 0) / nums.length : 0

  // WorkBuddy 派生统计
  const listRates = computed(() => wb.value.map(r => num(r.list_rate)).filter(v => v > 0))
  const effRates = computed(() => wb.value.map(r => num(r.eff_rate)).filter(v => v > 0))
  const avgListRate = computed(() => Number(avg(listRates.value).toFixed(2)))
  const avgEffRate = computed(() => Number(avg(effRates.value).toFixed(2)))
  const promoCount = computed(() => wb.value.filter(r => r.promo || r.promo_label).length)
  const modelsWithEfforts = computed(() => wb.value.filter(r => (r.efforts || []).length > 0).length)
  const discountedModels = computed(() => wb.value.filter(r => num(r.list_rate) > 0 && num(r.eff_rate) > 0 && num(r.eff_rate) < num(r.list_rate)))
  const discountCoverage = computed(() => wb.value.length ? Math.round(discountedModels.value.length / wb.value.length * 100) : 0)
  const discountColor = computed(() => discountCoverage.value >= 60 ? '#67c23a' : discountCoverage.value >= 30 ? '#e6a23c' : '#409eff')

  // 费率横向条：按有效价降序展示每个模型的标准价/有效价
  const rateSorted = computed(() => [...wb.value].filter(r => num(r.list_rate) > 0 || num(r.eff_rate) > 0).sort((a, b) => num(b.eff_rate) - num(a.eff_rate)))
  const rateBarData = computed(() => [
    { name: '标准价', data: rateSorted.value.map(r => num(r.list_rate)) },
    { name: '有效价', data: rateSorted.value.map(r => num(r.eff_rate)) }
  ])
  const rateBarLabels = computed(() => rateSorted.value.map(r => r.id || '-'))

  // efforts 档位频次
  const effortDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const r of wb.value) for (const e of (r.efforts || [])) counts.set(e, (counts.get(e) || 0) + 1)
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const effortBarData = computed(() => effortDistribution.value.map(x => x.value))
  const effortBarLabels = computed(() => effortDistribution.value.map(x => x.name))

  // 能力占比：工具/图像/仅推理 的命中数
  const capabilityRingData = computed(() => {
    const tool = wb.value.filter(r => r.tool).length
    const img = wb.value.filter(r => r.img).length
    const reasoning = wb.value.filter(r => r.only_reasoning).length
    const plain = Math.max(0, wb.value.length - tool - img - reasoning)
    return [
      { value: tool, name: '工具调用' }, { value: img, name: '图像输入' },
      { value: reasoning, name: '仅推理' }, { value: plain, name: '基础能力' }
    ].filter(x => x.value > 0)
  })

  // 促销折扣强度：折扣率 = 1 - 有效价 / 标准价
  const discountModels = computed(() => discountedModels.value.map(r => ({
    id: r.id || '-',
    rate: num(r.list_rate) > 0 ? Number((1 - num(r.eff_rate) / num(r.list_rate)).toFixed(2)) : 0
  })).sort((a, b) => b.rate - a.rate))
  const discountBarData = computed(() => discountModels.value.map(x => x.rate))
  const discountBarLabels = computed(() => discountModels.value.map(x => x.id))

  // Qoder 派生统计
  const qdActiveCount = computed(() => qdRows.value.filter(r => r.off_peak?.active).length)
  const qdActiveRate = computed(() => qdRows.value.length ? Math.round(qdActiveCount.value / qdRows.value.length * 100) : 0)
  const avgQdPrice = computed(() => Number(avg(qdRows.value.map(r => num(r.price)).filter(v => v > 0)).toFixed(2)))
  const avgPeakValley = computed(() => Number(avg(qdRows.value.flatMap(r => [num(r.peak), num(r.valley)]).filter(v => v > 0)).toFixed(2)))
  const maxPeakValleyGap = computed(() => Number(Math.max(0, ...qdRows.value.map(r => num(r.peak) - num(r.valley))).toFixed(2)))
  const peakValleyData = computed(() => [
    { name: '峰时', data: qdRows.value.map(r => num(r.peak)) },
    { name: '谷时', data: qdRows.value.map(r => num(r.valley)) }
  ])
  const qdChartLabels = computed(() => qdRows.value.map(r => r.model))

  // 折扣系数频次（按系数分组计数）
  const discountFactorMap = computed(() => {
    const counts = new Map<string, number>()
    for (const r of qdRows.value) {
      const f = r.off_peak?.discount_factor
      if (f !== undefined && f !== null) {
        const key = String(f)
        counts.set(key, (counts.get(key) || 0) + 1)
      }
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const discountFactorData = computed(() => discountFactorMap.value.map(x => x.value))
  const discountFactorLabels = computed(() => discountFactorMap.value.map(x => x.name))

  async function load() {
    loading.value = true
    try { [wb.value, qd.value] = await Promise.all([fetchPricingWb(), fetchPricingQd()]) }
    finally { loading.value = false }
  }
  onMounted(load)
</script>
