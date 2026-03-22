<template>
  <div class="page report-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">项目工时统计</h1>
        <p class="page-subtitle">按项目汇总任务数与工时</p>
      </div>
      <div class="page-header__right">
        <div class="filters">
          <input v-model="filters.start_date" type="date" class="filter-input" />
          <input v-model="filters.end_date" type="date" class="filter-input" />
          <button class="btn btn-primary" @click="load">查询</button>
        </div>
      </div>
    </header>

    <!-- 列表 -->
    <section class="report-panel page-card card-primary">
      <h3 class="report-panel__title">列表</h3>
      <div class="report-table-wrap">
        <table v-if="list.length" class="report-table">
          <thead>
            <tr>
              <th>项目名</th>
              <th>任务数</th>
              <th>工时</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in list" :key="`${item.project_name}-${item.user_id}`">
              <td>{{ item.project_name || '(未归类)' }}</td>
              <td>{{ item.task_count }}</td>
              <td>{{ item.total_hours?.toFixed(2) ?? 0 }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else class="report-empty">暂无数据</p>
      </div>
    </section>

    <!-- 环形图 + 柱状图 并排 -->
    <section class="report-panel report-panel--charts page-card card-primary">
      <h3 class="report-panel__title">图表</h3>
      <div class="report-charts-row">
        <div class="report-chart-wrap">
          <h4 class="report-chart__subtitle">环形图</h4>
          <div ref="pieChartRef" class="report-chart"></div>
          <p v-if="!list.length" class="report-empty">暂无数据</p>
        </div>
        <div class="report-chart-wrap">
          <h4 class="report-chart__subtitle">柱状图</h4>
          <div ref="barChartRef" class="report-chart"></div>
          <p v-if="!list.length" class="report-empty">暂无数据</p>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onBeforeUnmount, nextTick } from 'vue'
import * as echarts from 'echarts'
import * as api from '../api/report'

const list = ref([])
const filters = reactive({
  start_date: '',
  end_date: '',
})

function setDefaultDates() {
  const end = new Date()
  const start = new Date()
  start.setDate(start.getDate() - 30)
  filters.start_date = start.toISOString().slice(0, 10)
  filters.end_date = end.toISOString().slice(0, 10)
}

const pieChartRef = ref(null)
const barChartRef = ref(null)
let pieChart = null
let barChart = null

const BAR_COLORS = ['#4DA29E', '#6B9BD1', '#E8A838', '#7CAA7C', '#C47B7B', '#9B7BBF', '#5BA3C6', '#E07B7B']

async function load() {
  try {
    const res = await api.projectHours({
      start_date: filters.start_date || undefined,
      end_date: filters.end_date || undefined,
    })
    list.value = Array.isArray(res) ? res : (res?.list ?? [])
    await nextTick()
    updateCharts()
  } catch (e) {
    console.error(e)
    list.value = []
  }
}

function updateCharts() {
  if (pieChartRef.value && list.value.length) {
    if (!pieChart) pieChart = echarts.init(pieChartRef.value)
    const data = list.value.map((item) => ({
      name: item.project_name || '(未归类)',
      value: parseFloat(item.total_hours) || 0,
    })).filter((d) => d.value > 0)
    if (!data.length) data.push({ name: '无数据', value: 1 })
    pieChart.setOption({
      tooltip: {
        trigger: 'item',
        formatter: (p) => `${p.name}<br/>${(p.value || 0).toFixed(2)} 小时`,
      },
      legend: { orient: 'vertical', left: 'left' },
      series: [{
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: { borderColor: '#fff', borderWidth: 2 },
        label: { show: true, formatter: '{b}: {c}h' },
        data,
      }],
    })
    pieChart.resize()
  }
  if (barChartRef.value) {
    if (!barChart) barChart = echarts.init(barChartRef.value)
    if (!list.value.length) {
      barChart.setOption({ series: [{ data: [] }] }, { replaceMerge: ['series'] })
      barChart.resize()
      return
    }
    const names = list.value.map((item) => item.project_name || '(未归类)')
    const barData = list.value.map((item, i) => ({
      value: parseFloat(item.total_hours) || 0,
      itemStyle: { color: BAR_COLORS[i % BAR_COLORS.length] },
    }))
    barChart.setOption({
      animationDuration: 200,
      tooltip: {
        trigger: 'axis',
        formatter: (params) => {
          if (!params?.length) return ''
          const p = params[0]
          const idx = p.dataIndex
          const name = names[idx] || '(未归类)'
          const val = p.value ?? barData[idx]?.value ?? 0
          return `${name}<br/>${(parseFloat(val) || 0).toFixed(2)} 小时`
        },
      },
      xAxis: { type: 'category', data: names, axisLabel: { rotate: 30 } },
      yAxis: { type: 'value', name: '工时 (小时)' },
      series: [{ type: 'bar', data: barData }],
    }, { notMerge: false })
    barChart.resize()
  }
}

let resizeCleanup = null

function resizeCharts() {
  pieChart?.resize()
  barChart?.resize()
}

onMounted(() => {
  if (!filters.start_date && !filters.end_date) setDefaultDates()
  load()
  window.addEventListener('resize', resizeCharts)
  const ro = new ResizeObserver(resizeCharts)
  nextTick(() => {
    if (pieChartRef.value) ro.observe(pieChartRef.value)
    if (barChartRef.value) ro.observe(barChartRef.value)
  })
  resizeCleanup = () => {
    window.removeEventListener('resize', resizeCharts)
    ro.disconnect()
  }
})

onBeforeUnmount(() => {
  resizeCleanup?.()
})
</script>

<style scoped>
.report-page { padding: 0; background: transparent; }
.page-header { margin-bottom: 24px; display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; }
.page-header__left { flex: 1; min-width: 0; }
.page-title { font-size: 20px; font-weight: 600; margin: 0 0 6px 0; color: var(--text-primary); }
.page-subtitle { font-size: 14px; color: var(--text-muted); margin: 0; }
.page-header__right { display: flex; align-items: center; }
.filters { display: flex; gap: 8px; align-items: center; }
.filter-input { padding: 8px 12px; border: 1px solid var(--border-primary); border-radius: var(--radius-input); font-size: 14px; }
.btn { padding: 8px 16px; border-radius: var(--radius-button); border: none; cursor: pointer; font-size: 14px; }
.btn-primary { background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); color: #fff; }

.report-panel { padding: 20px 24px; background: var(--bg-card); margin-bottom: 24px; }
.report-panel:last-child { margin-bottom: 0; }
.report-panel__title { margin: 0 0 16px 0; font-size: 15px; font-weight: 600; color: var(--text-primary); }
.report-table-wrap { overflow-x: auto; }
.report-table { width: 100%; border-collapse: collapse; font-size: 14px; }
.report-table th { text-align: left; padding: 10px 12px; font-weight: 600; color: var(--text-secondary); border-bottom: 1px solid var(--border-secondary); background: var(--bg-input); }
.report-table td { padding: 12px; border-bottom: 1px solid var(--border-secondary); color: var(--text-primary); }
.report-table tbody tr:last-child td { border-bottom: none; }
.report-empty { margin: 0; padding: 40px; text-align: center; font-size: 14px; color: var(--text-muted); }

.report-charts-row { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; width: 100%; }
@media (max-width: 900px) { .report-charts-row { grid-template-columns: 1fr; } }
.report-chart-wrap { min-width: 0; position: relative; }
.report-chart__subtitle { margin: 0 0 12px 0; font-size: 14px; font-weight: 500; color: var(--text-secondary); }
.report-chart { width: 100%; height: 360px; min-height: 280px; }
</style>
