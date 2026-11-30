<template>
  <div class="modelbus-page">
    <ElCard class="art-table-card" header="日志中心 - 总览">
      <template #extra><ElButton size="small" @click="loadList">刷新</ElButton></template>
      <ElRow :gutter="16">
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="日志文件" :count="files.length" description="当前 /data/logs 可见的日志文件数" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="日志总大小" :count="totalSizeKB" :decimals="1" description="所有日志文件大小合计（KB）" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtStatsCard title="最大文件" :count="maxSizeKB" :decimals="1" :description="'最大日志：' + (String(largestFile?.path || '-').split('/').pop()) + '（KB）'" />
        </ElCol>
        <ElCol :span="6" :xs="24" :sm="12" :md="12" :lg="6">
          <ArtProgressCard :percentage="topFileShare" title="最大文件占比" color="#409eff" />
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="日志文件大小排行">
            <ArtHBarChart :data="sizeBarValues" :x-axis-data="sizeBarLabels" :height="'300px'" :is-empty="!files.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="修改时间分布（按天）">
            <ArtBarChart :data="dayBarValues" :x-axis-data="dayBarLabels" :height="'300px'" :is-empty="!dayDistribution.length" />
          </ElCard>
        </ElCol>
      </ElRow>
      <ElRow :gutter="16" class="mt-4">
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="文件类型占比">
            <ArtRingChart :data="typeRingData" :radius="['45%', '70%']" center-text="文件" :show-label="true" :show-legend="true" legend-position="bottom" :height="'260px'" :is-empty="!typeDistribution.length" />
          </ElCard>
        </ElCol>
        <ElCol :span="12" :xs="24" :sm="24" :md="12" :lg="12">
          <ElCard header="最近更新日志">
            <ArtTimelineListCard :list="recentTimeline" title="最近修改" subtitle="按 mtime 倒序展示最近 8 个日志文件" :max-count="8" />
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>

    <ElCard class="art-table-card mt-4" header="日志查看器">
      <ElRow :gutter="16">
        <ElCol :span="7" :xs="24" :sm="12" :md="12" :lg="7">
          <ElCard header="日志文件">
            <ElMenu :default-active="selected" @select="selectLog">
              <ElMenuItem v-for="f in files" :key="f.path" :index="f.path">
                <div class="flex flex-col items-start log-item">
                  <span class="text-xs">{{ f.path }}</span>
                  <span class="text-gray-400 text-xs">{{ fmtSize(f.size) }} · {{ fmtTime(f.mtime) }}</span>
                </div>
              </ElMenuItem>
            </ElMenu>
          </ElCard>
        </ElCol>
        <ElCol :span="17" :xs="24" :sm="12" :md="12" :lg="17">
          <ElCard :header="selected ? '日志内容：' + selected + '（尾部 200 行）' : '日志内容'">
            <ElAlert v-if="!selected" title="从左侧选择一个日志文件" type="info" :closable="false" />
            <div v-else v-loading="loading" class="log-view">
              <div v-for="(line,i) in lines" :key="i" class="log-line">{{ line || ' ' }}</div>
            </div>
          </ElCard>
        </ElCol>
      </ElRow>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { fetchLogList, fetchLogContent } from '@/api/modelbus'
  defineOptions({ name: 'ModelBusLogs' })
  const files = ref<ModelBus.LogFile[]>([])
  const selected = ref('')
  const lines = ref<string[]>([])
  const loading = ref(false)
  function fmtSize(n?: number) { return n ? (n > 1024 ? (n/1024).toFixed(1)+'KB' : n+'B') : '0B' }
  function fmtTime(s?: string) { return s ? s.replace('T',' ').slice(0,19) : '-' }
  const sortedBySize = computed(() => [...files.value].sort((a, b) => (b.size || 0) - (a.size || 0)))
  const sizeBarLabels = computed(() => sortedBySize.value.map(f => String(String(f.path || '').split('/').pop() || f.path || '')))
  const sizeBarValues = computed(() => sortedBySize.value.map(f => Number((((f.size || 0) / 1024).toFixed(1)))))
  const totalSizeKB = computed(() => Number((files.value.reduce((sum, f) => sum + (f.size || 0), 0) / 1024).toFixed(1)))
  const largestFile = computed(() => sortedBySize.value[0])
  const maxSizeKB = computed(() => Number((((largestFile.value?.size || 0) / 1024).toFixed(1))))
  const topFileShare = computed(() => totalSizeKB.value
    ? Math.round(maxSizeKB.value / totalSizeKB.value * 100)
    : 0)
  const dayDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const f of files.value) {
      const day = (f.mtime || '').slice(0, 10) || '未知'
      counts.set(day, (counts.get(day) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => a.name.localeCompare(b.name)).slice(-10)
  })
  const dayBarLabels = computed(() => dayDistribution.value.map(item => item.name))
  const dayBarValues = computed(() => dayDistribution.value.map(item => item.value))
  const typeDistribution = computed(() => {
    const counts = new Map<string, number>()
    for (const f of files.value) {
      const name = String(f.path || '').split('/').pop() || f.path || ''
      const ext = name.includes('.') ? name.slice(name.lastIndexOf('.') + 1) : '无扩展名'
      counts.set(ext, (counts.get(ext) || 0) + 1)
    }
    return Array.from(counts, ([name, value]) => ({ name, value })).sort((a, b) => b.value - a.value)
  })
  const typeRingData = computed(() => typeDistribution.value.map(item => ({ name: item.name, value: item.value })))
  const recentTimeline = computed(() => [...files.value]
    .sort((a, b) => String(b.mtime || '').localeCompare(String(a.mtime || '')))
    .slice(0, 8)
    .map(f => ({
      time: fmtTime(f.mtime),
      status: 'info',
      content: String(String(f.path || '').split('/').pop() || f.path || ''),
      code: fmtSize(f.size)
    })))
  async function loadList() { const r = await fetchLogList(); files.value = r.logs || [] }
  async function selectLog(p: string) {
    selected.value = p; loading.value = true
    try { lines.value = (await fetchLogContent(p)).lines || [] } catch { lines.value = ['读取失败'] } finally { loading.value = false }
  }
  onMounted(loadList)
</script>
<style scoped>
.log-item { height: auto; padding: 6px 0; line-height: 1.3; white-space: normal; }
.log-view { font-family: monospace; font-size: 12px; background: var(--el-fill-color-light); padding: 12px; border-radius: 6px; height: calc(100vh - 420px); overflow: auto; }
.log-line { white-space: pre-wrap; word-break: break-all; line-height: 1.5; }
</style>
