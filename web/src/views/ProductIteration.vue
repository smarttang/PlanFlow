<template>
  <div class="page iteration-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">产品迭代管理</h1>
        <p class="page-subtitle">{{ project?.name }} · 管理所有项目迭代与工时统计</p>
      </div>
      <router-link to="/tasks" class="back-link">← 项目中心</router-link>
    </header>

    <div class="iteration-layout">
      <aside class="iteration-sidebar">
        <div class="sidebar-section">
          <h3 class="sidebar-title">版本列表</h3>
          <p class="sidebar-hint">版本号格式 vXX.XX.XX</p>
          <ul class="version-list">
            <li
              v-for="v in versionList"
              :key="v.id"
              class="version-item"
              :class="{ 'version-item--active': selectedVersionId === v.id }"
              @click="selectedVersionId = v.id"
            >
              <span class="version-item__name">{{ v.name }}</span>
              <span class="version-item__desc">{{ v.description }}</span>
            </li>
          </ul>
          <button v-if="selectedVersionId" type="button" class="btn-clear-version" @click="selectedVersionId = null">
            取消选择版本
          </button>
        </div>
        <div v-if="selectedVersionId" class="sidebar-section">
          <router-link :to="boardLink" class="link-board">
            进入项目看板 →
          </router-link>
        </div>
      </aside>

      <main class="iteration-main">
        <section class="stats-panel card-primary">
          <div class="panel-head-row">
            <h2 class="panel-title">
              {{ selectedVersionId ? `版本 ${selectedVersionName} 工时统计` : '当前工时统计' }}
            </h2>
            <div class="time-range-tabs">
              <button
                v-for="tab in timeRangeTabs"
                :key="tab.value"
                type="button"
                class="time-range-tab"
                :class="{ 'time-range-tab--active': timeRange === tab.value }"
                @click="timeRange = tab.value"
              >
                {{ tab.label }}
              </button>
            </div>
          </div>

          <div class="charts-row">
            <div class="chart-block">
              <h4 class="chart-block__title">员工工时（按角色）</h4>
              <div ref="laborChartRef" class="chart-container chart-container--bar"></div>
            </div>
            <div class="chart-block">
              <h4 class="chart-block__title">AI 工时（Token 消耗）</h4>
              <div ref="aiChartRef" class="chart-container chart-container--bar"></div>
            </div>
          </div>

          <div class="chart-block chart-block--full">
            <h4 class="chart-block__title">任务执行心跳</h4>
            <div ref="heartbeatChartRef" class="chart-container chart-container--line"></div>
          </div>
        </section>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import * as echarts from 'echarts'
import { getProject, getVersionList, getWorkHours, getHeartbeatStats } from '../api/project'

const route = useRoute()
const projectId = computed(() => route.params.projectId)

const project = ref(null)
const versionList = ref([])
const selectedVersionId = ref(null)
const workHours = ref(null)
const heartbeatData = ref(null)

const timeRangeTabs = [
  { value: 'day', label: '今日' },
  { value: 'week', label: '本周' },
  { value: 'month', label: '本月' },
  { value: 'year', label: '本年' },
]
const timeRange = ref('week')

const boardLink = computed(() => ({ path: `/tasks/${projectId.value}` }))

const selectedVersionName = computed(() => {
  if (!selectedVersionId.value) return ''
  const v = versionList.value.find((x) => x.id === selectedVersionId.value)
  return v?.name ?? ''
})

const laborChartRef = ref(null)
const aiChartRef = ref(null)
const heartbeatChartRef = ref(null)
let laborChart = null
let aiChart = null
let heartbeatChart = null

async function loadProject() {
  if (!projectId.value) return
  project.value = await getProject(projectId.value)
}

async function loadVersions() {
  if (!projectId.value) return
  versionList.value = await getVersionList(projectId.value)
}

async function loadWorkHours() {
  if (!projectId.value) return
  workHours.value = await getWorkHours(projectId.value, selectedVersionId.value || undefined, timeRange.value)
  await nextTick()
  initLaborChart()
  initAiChart()
}

async function loadHeartbeat() {
  if (!projectId.value) return
  heartbeatData.value = await getHeartbeatStats(
    projectId.value,
    selectedVersionId.value || undefined,
    timeRange.value
  )
  await nextTick()
  initHeartbeatChart()
}

function initLaborChart() {
  if (!laborChartRef.value || !workHours.value) return
  if (laborChart) laborChart.dispose()
  laborChart = echarts.init(laborChartRef.value, null, { renderer: 'canvas' })
  const roles = workHours.value.labor.map((x) => x.role)
  const hours = workHours.value.labor.map((x) => x.hours)
  laborChart.setOption({
    grid: { left: 56, right: 24, top: 24, bottom: 56 },
    xAxis: {
      type: 'category',
      data: roles,
      axisLabel: { rotate: 35, fontSize: 11, interval: 0 },
    },
    yAxis: { type: 'value', name: '人天', nameTextStyle: { fontSize: 11 } },
    series: [{ type: 'bar', data: hours, itemStyle: { color: '#4da29e' }, barMaxWidth: 36 }],
  })
}

function initAiChart() {
  if (!aiChartRef.value || !workHours.value) return
  if (aiChart) aiChart.dispose()
  aiChart = echarts.init(aiChartRef.value, null, { renderer: 'canvas' })
  const agents = workHours.value.ai.map((x) => x.agent)
  const tokens = workHours.value.ai.map((x) => x.tokens)
  aiChart.setOption({
    grid: { left: 56, right: 24, top: 24, bottom: 56 },
    xAxis: {
      type: 'category',
      data: agents,
      axisLabel: { rotate: 35, fontSize: 11, interval: 0 },
    },
    yAxis: { type: 'value', name: 'Token', nameTextStyle: { fontSize: 11 } },
    series: [{ type: 'bar', data: tokens, itemStyle: { color: '#8b5cf6' }, barMaxWidth: 36 }],
  })
}

function initHeartbeatChart() {
  if (!heartbeatChartRef.value || !heartbeatData.value) return
  if (heartbeatChart) heartbeatChart.dispose()
  heartbeatChart = echarts.init(heartbeatChartRef.value, null, { renderer: 'canvas' })
  const d = heartbeatData.value
  heartbeatChart.setOption({
    grid: { left: 48, right: 24, top: 24, bottom: 48 },
    tooltip: { trigger: 'axis' },
    legend: { data: ['AI 交活', '人工交活'], bottom: 8, z: 10 },
    xAxis: { type: 'category', data: d.labels, boundaryGap: false },
    yAxis: { type: 'value', name: '提交次数' },
    series: [
      { name: 'AI 交活', type: 'line', data: d.ai, smooth: true, itemStyle: { color: '#4da29e' } },
      { name: '人工交活', type: 'line', data: d.human, smooth: true, itemStyle: { color: '#f59e0b' } },
    ],
  })
}

watch(selectedVersionId, () => {
  loadWorkHours()
  loadHeartbeat()
})

watch(timeRange, () => {
  loadWorkHours()
  loadHeartbeat()
})

function onResize() {
  laborChart?.resize()
  aiChart?.resize()
  heartbeatChart?.resize()
}

onMounted(async () => {
  await loadProject()
  await loadVersions()
  await loadWorkHours()
  await loadHeartbeat()
  window.addEventListener('resize', onResize)
})

watch(projectId, () => {
  loadProject()
  loadVersions()
  selectedVersionId.value = null
  loadWorkHours()
  loadHeartbeat()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  laborChart?.dispose()
  aiChart?.dispose()
  heartbeatChart?.dispose()
})
</script>

<style scoped>
.iteration-page {
  background: transparent;
  padding: 0;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.page-header__left {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.back-link {
  flex-shrink: 0;
  font-size: 13px;
  color: var(--text-muted);
  text-decoration: none;
  transition: color 0.2s;
}

.back-link:hover {
  color: var(--color-primary);
}

.page-title {
  font-size: 22px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.page-subtitle {
  font-size: 13px;
  color: var(--text-muted);
  margin: 0;
}

.iteration-layout {
  display: grid;
  grid-template-columns: 260px 1fr;
  gap: 24px;
  min-height: 400px;
}

.iteration-sidebar {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sidebar-section {
  background: var(--bg-card);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-card);
  padding: 16px;
}

.sidebar-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 8px 0;
}

.sidebar-hint {
  font-size: 12px;
  color: var(--text-muted);
  margin: 0 0 12px 0;
}

.version-list {
  list-style: none;
  padding: 0;
  margin: 0 0 12px 0;
}

.version-item {
  padding: 10px 12px;
  border-radius: var(--radius-input);
  cursor: pointer;
  transition: background 0.2s;
  margin-bottom: 4px;
}

.version-item:hover {
  background: var(--bg-input);
}

.version-item--active {
  background: rgba(77, 162, 158, 0.15);
  border: 1px solid var(--color-primary);
}

.version-item__name {
  display: block;
  font-weight: 500;
  color: var(--text-primary);
  font-family: var(--font-code);
}

.version-item__desc {
  display: block;
  font-size: 12px;
  color: var(--text-muted);
}

.btn-clear-version {
  width: 100%;
  padding: 8px 12px;
  font-size: 13px;
  color: var(--text-muted);
  background: transparent;
  border: 1px dashed var(--border-primary);
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s;
}

.btn-clear-version:hover {
  color: var(--text-secondary);
  border-color: var(--border-hover);
}

.link-board {
  display: block;
  padding: 10px 12px;
  font-size: 14px;
  font-weight: 500;
  color: var(--color-primary);
  text-decoration: none;
  border-radius: var(--radius-button);
  background: rgba(77, 162, 158, 0.1);
  text-align: center;
  transition: background 0.2s;
}

.link-board:hover {
  background: rgba(77, 162, 158, 0.2);
}

.iteration-main {
  min-width: 0;
}

.stats-panel {
  padding: 20px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-card);
}

.panel-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 20px;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.time-range-tabs {
  display: flex;
  gap: 8px;
}

.time-range-tab {
  padding: 6px 12px;
  font-size: 12px;
  color: var(--text-muted);
  background: transparent;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s, background 0.2s;
}

.time-range-tab:hover {
  color: var(--text-secondary);
  border-color: var(--border-hover);
}

.time-range-tab--active {
  color: var(--color-primary);
  border-color: var(--color-primary);
  background: rgba(77, 162, 158, 0.08);
}

.chart-block__title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
  margin: 0 0 12px 0;
  white-space: normal;
  word-break: keep-all;
}

.charts-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 24px;
}

.chart-block {
  background: var(--bg-input);
  border: 1px solid var(--border-secondary);
  border-radius: var(--radius-card);
  padding: 16px;
  border-left: 3px solid var(--color-primary);
}

.chart-block--full {
  grid-column: 1 / -1;
}

.chart-container {
  width: 100%;
  height: 220px;
}

.chart-container--line {
  height: 280px;
}

@media (max-width: 900px) {
  .iteration-layout {
    grid-template-columns: 1fr;
  }

  .charts-row {
    grid-template-columns: 1fr;
  }
}
</style>
