<template>
  <div class="page">
    <div class="page-header">
      <h1 class="page-title">经济日历</h1>
      <div class="page-actions">
        <select v-model="filters.weekLabel" class="filter-select" @change="loadEvents">
          <option value="">全部周</option>
          <option v-for="w in weekLabels" :key="w" :value="w">{{ w }}</option>
        </select>
        <select v-model="filters.importanceLevel" class="filter-select" @change="loadEvents">
          <option value="">全部重要性</option>
          <option value="高">高</option>
          <option value="中">中</option>
          <option value="低">低</option>
        </select>
        <select v-model="filters.currencyCode" class="filter-select" @change="loadEvents">
          <option value="">全部货币</option>
          <option v-for="c in currencies" :key="c" :value="c">{{ c }}</option>
        </select>
        <input v-model="filters.keyword" class="filter-input" placeholder="搜索事件..." @keyup.enter="loadEvents" />
        <button class="btn btn-primary" @click="handleSync" :disabled="syncing">
          {{ syncing ? '同步中...' : '同步本周' }}
        </button>
      </div>
    </div>

    <div class="page-card">
      <table class="data-table" v-if="events.length">
        <thead>
          <tr>
            <th>日期</th>
            <th>时间</th>
            <th>货币</th>
            <th>重要性</th>
            <th>事件（中文）</th>
            <th>事件（英文）</th>
            <th>实际值</th>
            <th>预测值</th>
            <th>前值</th>
            <th>已分析</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in events" :key="e.id">
            <td>{{ e.eventDate }}</td>
            <td>{{ e.eventTime }}</td>
            <td>
              <span class="currency-tag">{{ e.currencyCn || e.currencyCode }}</span>
            </td>
            <td>
              <span class="importance-tag" :class="getImportanceClass(e.importanceLevel)">
                {{ e.importanceLevel }}
              </span>
            </td>
            <td class="td-event">{{ e.eventNameCn }}</td>
            <td class="td-event">{{ e.eventNameEn }}</td>
            <td>{{ e.actualValue || '-' }}</td>
            <td>{{ e.forecastValue || '-' }}</td>
            <td>{{ e.previousValue || '-' }}</td>
            <td>
              <span class="status-dot" :class="e.analyzed ? 'success' : ''"></span>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-else class="empty-state">暂无数据，请先同步经济日历</div>

      <!-- 分页 -->
      <div class="pagination" v-if="total > pageSize">
        <button class="btn-page" :disabled="page <= 1" @click="page--; loadEvents()">上一页</button>
        <span class="page-info">第 {{ page }} 页 / 共 {{ Math.ceil(total / pageSize) }} 页 ({{ total }} 条)</span>
        <button class="btn-page" :disabled="page >= Math.ceil(total / pageSize)" @click="page++; loadEvents()">下一页</button>
      </div>
    </div>

    <div v-if="message" class="toast" :class="messageType">{{ message }}</div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getEventList, syncEvents, getWeekLabels } from '../api/economic-event'

const events = ref([])
const weekLabels = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const syncing = ref(false)
const message = ref('')
const messageType = ref('info')

const currencies = ['USD', 'EUR', 'GBP', 'AUD', 'NZD', 'JPY', 'CHF', 'CAD']

const filters = reactive({
  weekLabel: '',
  importanceLevel: '',
  currencyCode: '',
  keyword: '',
})

onMounted(async () => {
  await loadWeekLabels()
  await loadEvents()
})

async function loadWeekLabels() {
  try {
    weekLabels.value = await getWeekLabels()
  } catch {
    weekLabels.value = []
  }
}

async function loadEvents() {
  try {
    const params = {
      page: page.value,
      pageSize: pageSize.value,
    }
    if (filters.weekLabel) params.weekLabel = filters.weekLabel
    if (filters.importanceLevel) params.importanceLevel = filters.importanceLevel
    if (filters.currencyCode) params.currencyCode = filters.currencyCode
    if (filters.keyword) params.keyword = filters.keyword

    const result = await getEventList(params)
    events.value = result?.records || []
    total.value = result?.total || 0
  } catch {
    events.value = []
    total.value = 0
  }
}

async function handleSync() {
  syncing.value = true
  try {
    const now = new Date()
    const year = now.getFullYear()
    const weekNum = getISOWeek(now)
    const weekLabel = `${year}-W${String(weekNum).padStart(2, '0')}`

    await syncEvents(weekLabel)
    showMessage('同步完成', 'success')
    await loadWeekLabels()
    await loadEvents()
  } catch (e) {
    showMessage('同步失败: ' + e.message, 'error')
  }
  syncing.value = false
}

function getISOWeek(date) {
  const d = new Date(date)
  d.setHours(0, 0, 0, 0)
  d.setDate(d.getDate() + 3 - ((d.getDay() + 6) % 7))
  const week1 = new Date(d.getFullYear(), 0, 4)
  return 1 + Math.round(((d - week1) / 86400000 - 3 + ((week1.getDay() + 6) % 7)) / 7)
}

function getImportanceClass(level) {
  if (level === '高') return 'imp-high'
  if (level === '中') return 'imp-medium'
  if (level === '低') return 'imp-low'
  return ''
}

function showMessage(msg, type = 'info') {
  message.value = msg
  messageType.value = type
  setTimeout(() => { message.value = '' }, 3000)
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  flex-wrap: wrap;
  gap: 12px;
}
.page-title {
  font-size: 22px;
  font-weight: 700;
  color: var(--text-primary);
}
.page-actions {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.filter-select, .filter-input {
  padding: 8px 12px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 13px;
  outline: none;
  transition: border-color var(--transition-fast);
}
.filter-select:focus, .filter-input:focus {
  border-color: var(--border-hover);
}
.filter-input {
  width: 160px;
}
.btn {
  padding: 8px 16px;
  border-radius: var(--radius-button);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  border: none;
  transition: all var(--transition-fast);
}
.btn:disabled { opacity: 0.6; cursor: not-allowed; }
.btn-primary {
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  color: #fff;
}
.btn-primary:hover:not(:disabled) { transform: translateY(-1px); }

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
.data-table th {
  text-align: left;
  padding: 10px 12px;
  border-bottom: 2px solid var(--border-primary);
  color: var(--text-muted);
  font-weight: 600;
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  white-space: nowrap;
}
.data-table td {
  padding: 8px 12px;
  border-bottom: 1px solid var(--border-secondary);
  color: var(--text-secondary);
}
.data-table tr:hover td {
  background: var(--bg-input);
}
.td-event {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.currency-tag {
  background: rgba(77, 162, 158, 0.1);
  color: var(--color-primary);
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}
.importance-tag {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
}
.imp-high { background: rgba(239, 68, 68, 0.12); color: var(--color-error); }
.imp-medium { background: rgba(245, 158, 11, 0.12); color: var(--color-warning); }
.imp-low { background: rgba(100, 116, 139, 0.12); color: var(--text-muted); }

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  display: inline-block;
  background: var(--border-primary);
}
.status-dot.success {
  background: var(--color-success);
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  padding: 16px 0 0;
}
.btn-page {
  padding: 6px 14px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 13px;
  transition: all var(--transition-fast);
}
.btn-page:hover:not(:disabled) {
  border-color: var(--border-hover);
  color: var(--color-primary);
}
.btn-page:disabled { opacity: 0.4; cursor: not-allowed; }
.page-info {
  font-size: 13px;
  color: var(--text-muted);
}
.empty-state {
  text-align: center;
  padding: 48px;
  color: var(--text-muted);
}
.toast {
  position: fixed;
  bottom: 24px;
  right: 24px;
  padding: 12px 24px;
  border-radius: var(--radius-button);
  font-size: 14px;
  color: #fff;
  box-shadow: var(--shadow-notification);
  z-index: 1000;
  animation: enter-elastic 0.4s var(--ease-elastic) forwards;
}
.toast.success { background: var(--color-success); }
.toast.error { background: var(--color-error); }
.toast.info { background: var(--color-primary); }
</style>
