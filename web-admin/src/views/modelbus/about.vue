<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="ModelBus 管理后台 - 总览">
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="网关版本" :count="health.version ? 1 : 0" :description="'当前版本：' + (health.version || '-')" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="别名模型" :count="health.alias?.models ?? 0" description="健康接口返回的别名模型数量" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="路由条目" :count="routes.total ?? 0" description="路由表返回的路由条目总数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="运行时间" :count="health.uptime_s ?? 0" :description="uptime + '（秒数由 /health 提供）'" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="数据来源规模">
            <ArtHBarChart :data="sourceBarValues" :x-axis-data="sourceBarLabels" :height="'260px'" :is-empty="!sourceOverview.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="数据来源占比">
            <ArtRingChart :data="sourceRingData" :radius="['45%', '70%']" center-text="数据源" :show-label="true" :show-legend="true" legend-position="bottom" :height="'260px'" :is-empty="!sourceOverview.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ArtProgressCard :percentage="routeCoverage" title="路由数据就绪度" color="#18a058" />
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ArtProgressCard :percentage="healthCoverage" title="健康数据就绪度" color="#409eff" />
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="功能导航">
      <ElRow :gutter="16">
        <ElCol v-for="item in navigationCards" :key="item.name" :span="6" class="mb-4">
          <ArtStatsCard :title="item.name" :count="item.count" :icon="item.icon" :icon-style="item.iconStyle" :description="item.description" />
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="系统信息 - 明细">
      <ElDescriptions :column="2" border>
        <ElDescriptionsItem label="网关地址">127.0.0.1:7871</ElDescriptionsItem>
        <ElDescriptionsItem label="网关版本">{{ health.version || '-' }}</ElDescriptionsItem>
        <ElDescriptionsItem label="别名模型数">{{ health.alias?.models ?? 0 }}</ElDescriptionsItem>
        <ElDescriptionsItem label="路由条目数">{{ routes.total ?? 0 }}</ElDescriptionsItem>
        <ElDescriptionsItem label="链路预算">{{ health.chain?.budget_s ?? '-' }} 秒</ElDescriptionsItem>
        <ElDescriptionsItem label="运行时间">{{ uptime }}</ElDescriptionsItem>
      </ElDescriptions>
      <ElAlert class="mt-4" title="数据来源" description="本后台所有数据来自本机 zgate 网关与 ModelBus 项目内的 catalog / provider 缓存文件；敏感字段已脱敏，令牌只在浏览器本地保存。" type="info" :closable="false" show-icon />
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchHealth, fetchRoutes } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusAbout' })
  const health = ref<ModelBus.Health>({})
  const routes = ref<ModelBus.Routes>({})
  const uptime = computed(() => { const s = health.value.uptime_s || 0; return Math.floor(s/3600) + '小时' + Math.floor((s%3600)/60) + '分' })
  const navigationCards = [
    { name: '网关概览', icon: 'ri:dashboard-line', iconStyle: 'bg-blue-500', description: '统计 / 延迟 / 慢请求 / 运维操作', count: 1 },
    { name: '模型目录', icon: 'ri:database-2-line', iconStyle: 'bg-indigo-500', description: 'canonical / legacy / all 三种视图', count: 1 },
    { name: '路由表', icon: 'ri:route-line', iconStyle: 'bg-cyan-500', description: '链路与回退', count: 1 },
    { name: '链路诊断', icon: 'ri:search-eye-line', iconStyle: 'bg-teal-500', description: '解析单模型走向', count: 1 },
    { name: '模型能力', icon: 'ri:cpu-line', iconStyle: 'bg-green-500', description: '上下文 / 工具 / 图像矩阵', count: 1 },
    { name: '上游能力', icon: 'ri:cloud-line', iconStyle: 'bg-lime-500', description: '上游能力对比', count: 1 },
    { name: '价格中心', icon: 'ri:money-cny-circle-line', iconStyle: 'bg-yellow-500', description: 'WB 费率 / QD 错峰', count: 1 },
    { name: '协议与池', icon: 'ri:links-line', iconStyle: 'bg-orange-500', description: '协议映射 / 连接池', count: 1 },
    { name: '渠道健康', icon: 'ri:heart-pulse-line', iconStyle: 'bg-red-500', description: '上游 / 子进程 / 跳板', count: 1 },
    { name: 'Prometheus', icon: 'ri:bar-chart-line', iconStyle: 'bg-purple-500', description: '原始指标', count: 1 },
    { name: '配置浏览', icon: 'ri:settings-3-line', iconStyle: 'bg-fuchsia-500', description: 'zgate.json 脱敏视图', count: 1 },
    { name: '日志中心', icon: 'ri:file-list-3-line', iconStyle: 'bg-slate-500', description: '日志文件与尾部', count: 1 }
  ]
  const sourceOverview = computed(() => [
    { name: '健康接口', value: health.value.version ? 1 : 0 },
    { name: '别名模型', value: health.value.alias?.models ?? 0 },
    { name: '路由条目', value: routes.value.total ?? 0 }
  ])
  const sourceBarLabels = computed(() => sourceOverview.value.map(item => item.name))
  const sourceBarValues = computed(() => sourceOverview.value.map(item => item.value))
  const sourceRingData = computed(() => sourceOverview.value.map(item => ({ name: item.name, value: item.value })))
  const routeCoverage = computed(() => routes.value.total ? 100 : 0)
  const healthCoverage = computed(() => health.value.version ? 100 : 0)
  async function load() { try { [health.value, routes.value] = await Promise.all([fetchHealth(), fetchRoutes()]) } catch {} }
  onMounted(load)
</script>
