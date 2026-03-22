<template>
  <section class="task-drawer__planned">
    <div class="summary-card planned-card planned-card--requirement">
      <div class="summary-card__header">
        <h3 class="summary-card__title">需求说明</h3>
      </div>
      <div class="planned-requirement">
        <div class="planned-requirement__row">
          <span class="planned-requirement__label">原始需求</span>
          <p class="planned-requirement__text">{{ task?.requirement || '—' }}</p>
        </div>
        <div class="planned-requirement__row">
          <span class="planned-requirement__label">当前描述</span>
          <p class="planned-requirement__text">{{ task?.desc || '—' }}</p>
        </div>
      </div>
    </div>
    <div class="summary-card planned-card execution-bar-card">
      <div class="summary-card__header">
        <h3 class="summary-card__title">执行状态</h3>
      </div>
      <div v-if="executionStats.total > 0" ref="chartRef" class="execution-chart-container"></div>
      <p v-else class="summary-card__empty">暂无子任务</p>
    </div>
    <div class="summary-card planned-card planned-card--task-list">
      <div class="summary-card__header">
        <h3 class="summary-card__title">任务清单</h3>
        <span class="planned-card__count">({{ subTasksLength }})</span>
        <template v-if="task?.progress != null">
          <span class="planned-card__progress">
            <span class="planned-card__progress-track">
              <span class="planned-card__progress-fill" :style="{ width: task.progress + '%' }"></span>
            </span>
            <span class="planned-card__progress-pct">{{ task.progress }}%</span>
          </span>
        </template>
      </div>
      <ul v-if="hasSubTasks" class="planned-review-list planned-review-list--readonly execution-task-list">
        <li v-for="(st, idx) in paginatedList" :key="st.id" class="planned-review-item">
          <span class="planned-review-item__index">{{ (currentPage - 1) * PAGE_SIZE + idx + 1 }}</span>
          <span class="planned-review-item__title">{{ st.title }}</span>
          <span
            class="planned-review-item__status subtask-item__badge"
            :class="[executionBadgeClass(st), { 'has-tooltip': executionRetryTooltip(st) }]"
            :title="executionRetryTooltip(st) || undefined"
          >{{ executionStatusLabel(st) }}</span>
        </li>
      </ul>
      <p v-else class="planned-review-empty">暂无子任务</p>
      <div v-if="hasSubTasks && totalPages > 1" class="execution-task-pagination">
        <button type="button" class="execution-task-pagination__btn" :disabled="currentPage <= 1" @click="currentPage = Math.max(1, currentPage - 1)">上一页</button>
        <span class="execution-task-pagination__info">{{ currentPage }} / {{ totalPages }}，共 {{ subTasksLength }} 条</span>
        <button type="button" class="execution-task-pagination__btn" :disabled="currentPage >= totalPages" @click="currentPage = Math.min(totalPages, currentPage + 1)">下一页</button>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import * as echarts from 'echarts'

const props = defineProps({
  task: { type: Object, default: null },
  visible: { type: Boolean, default: false },
})

const PAGE_SIZE = 10
const BAR_COLORS = ['#10b981', '#ef4444', '#4da29e', '#9ca3af']

const subTasksLength = computed(() => (props.task?.subTasks || []).length)
const hasSubTasks = computed(() => subTasksLength.value > 0)

const executionStats = computed(() => {
  const list = props.task?.subTasks || []
  let success = 0, failed = 0, doing = 0, pending = 0
  list.forEach((st) => {
    if (st.status === 'done') {
      if (st.executionResult === 'success') success++
      else if (st.executionResult === 'failed') failed++
      else success++
    } else if (st.status === 'doing' || st.status === 'running') doing++
    else pending++
  })
  return { success, failed, doing, pending, total: list.length }
})

const executionBarItems = computed(() => {
  const { success, failed, doing, pending, total } = executionStats.value
  if (total === 0) return []
  const pct = (n) => Math.round((n / total) * 100)
  return [
    { key: 'done', label: '已完成', count: success, pct: pct(success) },
    { key: 'retry', label: '失败重试', count: failed, pct: pct(failed) },
    { key: 'doing', label: '执行中', count: doing, pct: pct(doing) },
    { key: 'pending', label: '待执行', count: pending, pct: pct(pending) },
  ]
})

function executionStatusLabel(st) {
  if (st.status === 'done') return st.executionResult === 'failed' ? '失败重试' : '已完成'
  if (st.status === 'doing' || st.status === 'running') return '执行中'
  return '待执行'
}
function executionRetryTooltip(st) {
  if (st.status === 'done' && st.executionResult === 'failed') return `失败重试 ${Number(st.retryCount) || 0} 次`
  return ''
}
function executionBadgeClass(st) {
  if (st.status === 'done') return st.executionResult === 'failed' ? 'subtask-item__badge--failed' : 'subtask-item__badge--done'
  if (st.status === 'doing' || st.status === 'running') return 'subtask-item__badge--doing'
  return 'subtask-item__badge--pending'
}

const currentPage = ref(1)
const totalPages = computed(() => Math.max(1, Math.ceil(subTasksLength.value / PAGE_SIZE)))
const paginatedList = computed(() => {
  const list = props.task?.subTasks || []
  const start = (currentPage.value - 1) * PAGE_SIZE
  return list.slice(start, start + PAGE_SIZE)
})
watch(() => props.task?.id, () => { currentPage.value = 1 })

const chartRef = ref(null)
let chartInstance = null

function initOrUpdateChart() {
  const visible = props.visible
  const status = props.task?.status
  const items = executionBarItems.value
  const show = visible && (status === 'doing' || status === 'done') && Array.isArray(items) && items.length > 0
  if (!show) {
    if (chartInstance) { chartInstance.dispose(); chartInstance = null }
    return
  }
  const el = chartRef.value
  if (!el) return
  if (!chartInstance) chartInstance = echarts.init(el, null, { renderer: 'canvas' })
  chartInstance.setOption({
    xAxis: { type: 'category', data: items.map((i) => i.label), axisLabel: { fontSize: 12 } },
    yAxis: { type: 'value', axisLabel: { fontSize: 11 }, splitLine: { lineStyle: { type: 'dashed', opacity: 0.4 } } },
    grid: { left: 48, right: 24, top: 16, bottom: 32 },
    series: [{
      type: 'bar',
      data: items.map((i) => i.count),
      itemStyle: { color: (params) => BAR_COLORS[params.dataIndex] ?? '#9ca3af' },
      barWidth: '50%',
    }],
    tooltip: { trigger: 'axis' },
  })
  chartInstance.resize()
}

watch(
  () => [props.visible, props.task?.status, executionBarItems.value],
  () => {
    nextTick(() => {
      requestAnimationFrame(() => initOrUpdateChart())
    })
  },
  { deep: true, flush: 'post' }
)
onMounted(() => {
  nextTick(() => {
    requestAnimationFrame(() => initOrUpdateChart())
  })
})
onUnmounted(() => {
  if (chartInstance) { chartInstance.dispose(); chartInstance = null }
})
</script>

<style scoped>
.execution-chart-container {
  width: 100%;
  height: 200px;
}
</style>
