<template>
  <div class="page stats-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
    <h1 class="page-title">数据统计</h1>
        <p class="page-subtitle">核心指标、工时与 Token 趋势、项目目标距离</p>
      </div>
      <div class="stats-tabs">
        <button
          v-for="tab in timeTabs"
          :key="tab.value"
          type="button"
          class="stats-tab"
          :class="{ 'stats-tab--active': timeRange === tab.value }"
          @click="timeRange = tab.value"
        >
          <span class="stats-tab__label">{{ tab.label }}</span>
          <span v-if="tab.days" class="stats-tab__days">{{ tab.days }}</span>
        </button>
      </div>
    </header>

    <!-- 第一层：核心指标（任务执行情况、平台承载、Token 与工时） -->
    <section class="stats-section stats-kpi page-card card-primary">
      <h2 class="stats-section__title">核心指标</h2>
      <p class="stats-section__lead">任务执行情况、平台承载任务量、Token 开销、总工时与剩余未结工时。</p>
      <div class="kpi-grid kpi-grid--6">
        <div class="kpi-card">
          <span class="kpi-card__value">{{ statsOverview.humanTaskCount }}</span>
          <span class="kpi-card__label">人工执行任务数</span>
        </div>
        <div class="kpi-card">
          <span class="kpi-card__value">{{ statsOverview.aiTaskCount }}</span>
          <span class="kpi-card__label">AI 执行任务数</span>
        </div>
        <div class="kpi-card">
          <span class="kpi-card__value">{{ statsOverview.projectTotal }}</span>
          <span class="kpi-card__label">项目总数</span>
        </div>
        <div class="kpi-card">
          <span class="kpi-card__value">{{ formatNumber(statsOverview.tokenConsumed) }}</span>
          <span class="kpi-card__label">Token 消耗</span>
        </div>
        <div class="kpi-card">
          <span class="kpi-card__value">{{ statsOverview.totalWorkHours }}</span>
          <span class="kpi-card__label">总工时消耗（人天）</span>
        </div>
        <div class="kpi-card kpi-card--highlight">
          <span class="kpi-card__value">{{ statsOverview.remainingWorkHours }}</span>
          <span class="kpi-card__label">剩余未结工时（人天）</span>
        </div>
      </div>
    </section>

    <!-- 每天工时消耗 / 每天 Token 消耗 趋势图 -->
    <section class="stats-section stats-charts page-card card-primary">
      <h2 class="stats-section__title">工时与 Token 消耗趋势</h2>
      <p class="stats-section__lead">评估实际任务量、人工/AI 工时与 Token 消耗趋势，便于对比成本。</p>
      <div class="stats-charts-row">
        <div class="stats-chart-block">
          <h3 class="stats-chart-block__title">每天工时消耗</h3>
          <div ref="workHoursChartRef" class="stats-chart-container"></div>
        </div>
        <div class="stats-chart-block">
          <h3 class="stats-chart-block__title">每天 Token 消耗</h3>
          <div ref="tokenChartRef" class="stats-chart-container"></div>
        </div>
      </div>
    </section>

    <!-- 项目目标距离：dhtmlx 甘特图，项目可折叠展开多版本，距目标(天)一目了然 -->
    <section class="stats-section stats-gantt page-card card-primary">
      <h2 class="stats-section__title">项目目标距离</h2>
      <p class="stats-section__lead">各项目及版本的进度与时间线，左侧可折叠项目查看版本；表格中「距目标(天)」表示距离目标达成剩余天数，0 表示已达成。</p>
      <div class="stats-gantt-wrap">
        <p v-if="!ganttData.data.length" class="stats-gantt-empty">暂无项目或版本数据，创建项目并在产品迭代管理中维护版本后此处将展示甘特进度与目标距离。</p>
        <template v-else>
          <GanttGoal :tasks="ganttData" class="stats-gantt-container" />
        </template>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getTaskStats, getStatsOverview, getDailyWorkHoursChart, getDailyTokenChart } from '../api/task'
import { getProjectList, getProjectGoalGanttDhtmlx } from '../api/project'
import GanttGoal from '../components/GanttGoal.vue'
import { getPromptList } from '../api/prompt'
import { getAgentList, getToolList } from '../api/integration'

const timeRange = ref('week')

const timeTabs = [
  { value: 'today', label: '今日' },
  { value: 'week', label: '本周', days: 7 },
  { value: 'month', label: '本月', days: 30 },
  { value: 'year', label: '本年', days: 365 },
]

const statsOverview = ref({
  humanTaskCount: 0,
  aiTaskCount: 0,
  projectTotal: 0,
  tokenConsumed: 0,
  totalWorkHours: 0,
  remainingWorkHours: 0,
})

const taskStats = ref({
  total: 0,
  newInPeriod: 0,
  planned: 0,
  review: 0,
  doing: 0,
  done: 0,
})

const projectList = ref([])
const resourceCounts = ref({ prompts: 0, agents: 0, tools: 0 })

const workHoursChartRef = ref(null)
const tokenChartRef = ref(null)
const ganttData = ref({ data: [], links: [] })
let workHoursChart = null
let tokenChart = null

function formatNumber(n) {
  if (n == null) return '0'
  const num = Number(n)
  if (Number.isNaN(num)) return '0'
  if (num >= 10000) return (num / 10000).toFixed(1) + '万'
  return num.toLocaleString()
}

const completionRate = computed(() => {
  const t = taskStats.value.total
  if (t === 0) return 0
  return Math.round((taskStats.value.done / t) * 100)
})

const actionableCount = computed(() => taskStats.value.review + taskStats.value.doing)

const stages = computed(() => [
  { key: 'new', label: '新建', value: taskStats.value.newInPeriod },
  { key: 'planned', label: '待思考', value: taskStats.value.planned },
  { key: 'review', label: '待评审', value: taskStats.value.review },
  { key: 'doing', label: '执行中', value: taskStats.value.doing },
  { key: 'done', label: '已完成', value: taskStats.value.done },
])

const stageMax = computed(() => Math.max(1, ...stages.value.map((s) => s.value)))

const projectTotal = computed(() => projectList.value.length)

const PROJECT_STATUS_LABELS = {
  planning: '规划阶段',
  in_progress: '进行中',
  completed: '已完工',
}

const projectByStatus = computed(() => {
  const list = projectList.value
  const counts = { planning: 0, in_progress: 0, completed: 0 }
  list.forEach((p) => {
    if (counts[p.status] !== undefined) counts[p.status]++
  })
  return [
    { value: 'planning', label: PROJECT_STATUS_LABELS.planning, count: counts.planning },
    { value: 'in_progress', label: PROJECT_STATUS_LABELS.in_progress, count: counts.in_progress },
    { value: 'completed', label: PROJECT_STATUS_LABELS.completed, count: counts.completed },
  ]
})

function funnelPct(value, max) {
  return Math.min(100, Math.round((value / max) * 100)) + '%'
}

function projectBarPct(count) {
  const total = projectTotal.value || 1
  return Math.min(100, Math.round((count / total) * 100)) + '%'
}

async function loadStatsOverview() {
  statsOverview.value = await getStatsOverview()
}

async function loadTaskStats() {
  taskStats.value = await getTaskStats(timeRange.value)
}

async function loadProjects() {
  projectList.value = await getProjectList()
}

async function loadResources() {
  const [prompts, agents, tools] = await Promise.all([
    getPromptList(),
    getAgentList(),
    getToolList(),
  ])
  resourceCounts.value = {
    prompts: Array.isArray(prompts) ? prompts.length : 0,
    agents: Array.isArray(agents) ? agents.length : 0,
    tools: Array.isArray(tools) ? tools.length : 0,
  }
}

function initWorkHoursChart(data) {
  if (!workHoursChartRef.value || !data) return
  if (workHoursChart) workHoursChart.dispose()
  workHoursChart = echarts.init(workHoursChartRef.value, null, { renderer: 'canvas' })
  workHoursChart.setOption({
    grid: { left: 56, right: 32, top: 32, bottom: 56 },
    tooltip: { trigger: 'axis' },
    legend: { data: ['人工工时', 'AI 工时'], bottom: 12, z: 10 },
    xAxis: { type: 'category', data: data.labels, boundaryGap: false, axisLabel: { margin: 10 } },
    yAxis: { type: 'value', name: '人天', nameGap: 36, nameTextStyle: { align: 'left' } },
    series: [
      { name: '人工工时', type: 'line', data: data.human, smooth: true, itemStyle: { color: '#4da29e' } },
      { name: 'AI 工时', type: 'line', data: data.ai, smooth: true, itemStyle: { color: '#8b5cf6' } },
    ],
  })
}

function initTokenChart(data) {
  if (!tokenChartRef.value || !data) return
  if (tokenChart) tokenChart.dispose()
  tokenChart = echarts.init(tokenChartRef.value, null, { renderer: 'canvas' })
  tokenChart.setOption({
    grid: { left: 56, right: 32, top: 32, bottom: 48 },
    tooltip: { trigger: 'axis' },
    xAxis: { type: 'category', data: data.labels, boundaryGap: false, axisLabel: { margin: 10 } },
    yAxis: { type: 'value', name: 'Token', nameGap: 36, nameTextStyle: { align: 'left' } },
    series: [{ name: 'Token 消耗', type: 'line', data: data.token, smooth: true, itemStyle: { color: '#f59e0b' } }],
  })
}

function onResize() {
  workHoursChart?.resize()
  tokenChart?.resize()
}

async function loadCharts() {
  const [workData, tokenData, dhtmlxTasks] = await Promise.all([
    getDailyWorkHoursChart(),
    getDailyTokenChart(),
    getProjectGoalGanttDhtmlx(),
  ])
  ganttData.value = dhtmlxTasks && dhtmlxTasks.data ? dhtmlxTasks : { data: [], links: [] }
  await nextTick()
  initWorkHoursChart(workData)
  initTokenChart(tokenData)
}

async function loadAll() {
  await Promise.all([loadStatsOverview(), loadTaskStats(), loadProjects(), loadResources(), loadCharts()])
}

watch(timeRange, loadTaskStats)
onMounted(() => {
  loadAll()
  window.addEventListener('resize', onResize)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  workHoursChart?.dispose()
  tokenChart?.dispose()
})
</script>

<style scoped>
.stats-page {
  padding: 0;
  background: transparent;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.page-header__left {
  min-width: 0;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 6px;
}

.page-subtitle {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.45;
}

.stats-tabs {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.stats-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 10px 18px;
  border-radius: var(--radius-button);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-secondary);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color var(--transition-fast), background var(--transition-fast), color var(--transition-fast);
}

.stats-tab:hover {
  border-color: var(--border-hover);
  color: var(--text-primary);
}

.stats-tab--active {
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.2), rgba(61, 138, 134, 0.15));
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.stats-tab__days {
  font-family: var(--font-code);
  font-size: 12px;
  opacity: 0.85;
}

.stats-section {
  padding: 24px;
  margin-bottom: 24px;
}

.stats-section__title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 6px 0;
}

.stats-section__lead {
  font-size: 13px;
  color: var(--text-muted);
  margin: 0 0 20px 0;
  line-height: 1.5;
}

/* 核心结论 KPI */
.stats-kpi .stats-section__lead {
  margin-bottom: 20px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.kpi-grid--6 {
  grid-template-columns: repeat(6, 1fr);
}

@media (max-width: 1100px) {
  .kpi-grid--6 {
    grid-template-columns: repeat(3, 1fr);
  }
}

@media (max-width: 760px) {
  .kpi-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .kpi-grid--6 {
    grid-template-columns: repeat(2, 1fr);
  }
}

.kpi-card {
  background: var(--bg-secondary);
  border: 1px solid var(--border-secondary);
  border-radius: var(--radius-input);
  padding: 20px;
  text-align: center;
}

.kpi-card--highlight {
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.12), rgba(61, 138, 134, 0.08));
  border-color: var(--color-primary);
}

.kpi-card__value {
  display: block;
  font-size: 28px;
  font-weight: 700;
  color: var(--color-primary);
  font-family: var(--font-code);
  line-height: 1.2;
}

.kpi-card__label {
  display: block;
  font-size: 13px;
  color: var(--text-muted);
  margin-top: 6px;
}

.kpi-insight {
  margin: 16px 0 0;
  font-size: 13px;
  color: var(--text-secondary);
}

.kpi-insight strong {
  color: var(--color-primary);
  font-weight: 600;
}

/* 工时与 Token 趋势图 */
.stats-charts-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}

.stats-chart-block {
  padding: 16px 0 0;
}

.stats-chart-block__title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-secondary);
  margin: 0 0 12px 0;
}

.stats-chart-container {
  width: 100%;
  height: 280px;
}

@media (max-width: 900px) {
  .stats-charts-row {
    grid-template-columns: 1fr;
  }
}

/* 项目目标距离甘特图 */
.stats-gantt-wrap {
  padding: 16px 0 0;
}

.stats-gantt-container {
  width: 100%;
  min-height: 320px;
  height: 420px;
}

.stats-gantt-empty {
  margin: 0;
  padding: 32px 24px;
  text-align: center;
  font-size: 14px;
  color: var(--text-muted);
}

</style>
