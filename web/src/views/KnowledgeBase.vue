<template>
  <div class="page">
    <div class="page-header">
      <h1 class="page-title">RAG 知识库</h1>
      <div class="page-actions">
        <button class="btn btn-primary" @click="handleBuild" :disabled="building">
          {{ building ? '构建中...' : '构建知识库' }}
        </button>
      </div>
    </div>

    <!-- 统计卡片 -->
    <div class="stats-row">
      <div class="page-card stat-card">
        <div class="stat-label">数据库条目</div>
        <div class="stat-value">{{ stats.dbEntries || 0 }}</div>
      </div>
      <div class="page-card stat-card">
        <div class="stat-label">向量库条目</div>
        <div class="stat-value">{{ stats.ragStats?.total_entries || 0 }}</div>
      </div>
      <div class="page-card stat-card" v-for="(count, sym) in (stats.ragStats?.symbol_counts || {})" :key="sym">
        <div class="stat-label">{{ sym }}</div>
        <div class="stat-value">{{ count }}</div>
      </div>
    </div>

    <!-- 搜索区 -->
    <div class="search-section page-card">
      <h3 class="section-title">知识搜索</h3>
      <div class="search-bar">
        <input
          v-model="searchQuery"
          class="search-input"
          placeholder="输入搜索内容，如：非农就业对黄金的影响..."
          @keyup.enter="handleSearch"
        />
        <select v-model="searchSymbol" class="filter-select">
          <option value="">全部品种</option>
          <option v-for="s in symbols" :key="s" :value="s">{{ s }}</option>
        </select>
        <button class="btn btn-primary" @click="handleSearch" :disabled="searching">搜索</button>
      </div>

      <div class="search-results" v-if="searchResults.length">
        <div v-for="(r, i) in searchResults" :key="i" class="result-card page-card">
          <div class="result-header">
            <span class="symbol-tag">{{ r.metadata?.symbol }}</span>
            <span class="importance-tag" :class="getImportanceClass(r.metadata?.importance_level)">
              {{ r.metadata?.importance_level }}
            </span>
            <span class="result-date">{{ r.metadata?.event_date }}</span>
            <span class="result-score" v-if="r.distance !== null">
              相关度: {{ (1 - r.distance).toFixed(2) }}
            </span>
          </div>
          <div class="result-content">{{ r.content }}</div>
        </div>
      </div>
    </div>

    <!-- 条目列表 -->
    <div class="section">
      <div class="section-header">
        <h3 class="section-title">知识条目</h3>
        <div class="section-filters">
          <select v-model="listSymbol" class="filter-select" @change="loadEntries">
            <option value="">全部品种</option>
            <option v-for="s in symbols" :key="s" :value="s">{{ s }}</option>
          </select>
        </div>
      </div>
      <div class="page-card">
        <table class="data-table" v-if="entries.length">
          <thead>
            <tr>
              <th>事件名称</th>
              <th>日期</th>
              <th>品种</th>
              <th>方向</th>
              <th>影响分</th>
              <th>重要性</th>
              <th>来源</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="e in entries" :key="e.id">
              <td class="td-event">{{ e.eventName }}</td>
              <td>{{ e.eventDate }}</td>
              <td><span class="symbol-tag">{{ e.symbol }}</span></td>
              <td>
                <span class="direction-tag" :class="getDirectionClass(e.impactDirection)">
                  {{ e.impactDirection || '-' }}
                </span>
              </td>
              <td>{{ e.impactScore }}</td>
              <td>
                <span class="importance-tag" :class="getImportanceClass(e.importanceLevel)">
                  {{ e.importanceLevel }}
                </span>
              </td>
              <td>{{ e.source === 'analysis' ? 'AI分析' : '手动' }}</td>
              <td>
                <button class="btn-sm btn-danger" @click="handleDeleteEntry(e)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty-state">暂无知识条目</div>

        <div class="pagination" v-if="total > pageSize">
          <button class="btn-page" :disabled="page <= 1" @click="page--; loadEntries()">上一页</button>
          <span class="page-info">第 {{ page }} 页 / 共 {{ Math.ceil(total / pageSize) }} 页</span>
          <button class="btn-page" :disabled="page >= Math.ceil(total / pageSize)" @click="page++; loadEntries()">下一页</button>
        </div>
      </div>
    </div>

    <div v-if="message" class="toast" :class="messageType">{{ message }}</div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  getEntryList, searchKnowledge, buildKnowledge,
  getKnowledgeStats, deleteKnowledgeEntry
} from '../api/knowledge'

const symbols = ['XAUUSD', 'EURUSD', 'GBPUSD', 'AUDUSD', 'NZDUSD']
const stats = ref({})
const entries = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const listSymbol = ref('')
const searchQuery = ref('')
const searchSymbol = ref('')
const searchResults = ref([])
const searching = ref(false)
const building = ref(false)
const message = ref('')
const messageType = ref('info')

onMounted(async () => {
  await Promise.all([loadStats(), loadEntries()])
})

async function loadStats() {
  try {
    stats.value = await getKnowledgeStats()
  } catch {
    stats.value = {}
  }
}

async function loadEntries() {
  try {
    const params = { page: page.value, pageSize: pageSize.value }
    if (listSymbol.value) params.symbol = listSymbol.value
    const result = await getEntryList(params)
    entries.value = result?.records || []
    total.value = result?.total || 0
  } catch {
    entries.value = []
  }
}

async function handleSearch() {
  if (!searchQuery.value.trim()) return
  searching.value = true
  try {
    searchResults.value = await searchKnowledge(searchQuery.value, searchSymbol.value, 10)
  } catch (e) {
    showMessage('搜索失败: ' + e.message, 'error')
  }
  searching.value = false
}

async function handleBuild() {
  building.value = true
  try {
    await buildKnowledge()
    showMessage('知识库构建完成', 'success')
    await Promise.all([loadStats(), loadEntries()])
  } catch (e) {
    showMessage('构建失败: ' + e.message, 'error')
  }
  building.value = false
}

async function handleDeleteEntry(entry) {
  if (!confirm('确定删除此知识条目？')) return
  try {
    await deleteKnowledgeEntry(entry.id)
    showMessage('删除成功', 'success')
    await loadEntries()
  } catch (e) {
    showMessage(e.message, 'error')
  }
}

function getImportanceClass(level) {
  if (level === '高') return 'imp-high'
  if (level === '中') return 'imp-medium'
  return 'imp-low'
}

function getDirectionClass(dir) {
  if (dir === '利多') return 'dir-bull'
  if (dir === '利空') return 'dir-bear'
  return 'dir-neutral'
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
}
.page-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }
.page-actions { display: flex; gap: 8px; }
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

.stats-row {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
  margin-bottom: 24px;
}
.stat-card {
  text-align: center;
  padding: 16px;
}
.stat-label {
  font-size: 12px;
  color: var(--text-muted);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 8px;
}
.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: var(--color-primary);
}

.search-section {
  margin-bottom: 24px;
  padding: 20px;
}
.section-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 12px;
  color: var(--text-primary);
}
.search-bar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}
.search-input {
  flex: 1;
  padding: 10px 14px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 14px;
  outline: none;
}
.search-input:focus { border-color: var(--border-hover); }
.filter-select {
  padding: 8px 12px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 13px;
  outline: none;
}
.search-results {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.result-card {
  padding: 16px;
}
.result-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}
.result-date {
  font-size: 12px;
  color: var(--text-muted);
}
.result-score {
  font-size: 12px;
  color: var(--color-primary);
  font-weight: 600;
  margin-left: auto;
}
.result-content {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.6;
  white-space: pre-line;
}

.section { margin-bottom: 24px; }
.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.section-filters { display: flex; gap: 8px; }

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
}
.data-table td {
  padding: 8px 12px;
  border-bottom: 1px solid var(--border-secondary);
  color: var(--text-secondary);
}
.data-table tr:hover td { background: var(--bg-input); }
.td-event { max-width: 200px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.symbol-tag {
  background: rgba(77, 162, 158, 0.12);
  color: var(--color-primary);
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 600;
  font-size: 12px;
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
.direction-tag { padding: 2px 8px; border-radius: 4px; font-size: 12px; font-weight: 500; }
.dir-bull { background: rgba(16, 185, 129, 0.12); color: var(--color-success); }
.dir-bear { background: rgba(239, 68, 68, 0.12); color: var(--color-error); }
.dir-neutral { background: var(--bg-input); color: var(--text-muted); }
.btn-sm {
  padding: 4px 10px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 12px;
}
.btn-danger:hover { border-color: var(--color-error); color: var(--color-error); }

.pagination { display: flex; justify-content: center; align-items: center; gap: 16px; padding: 16px 0 0; }
.btn-page {
  padding: 6px 14px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 13px;
}
.btn-page:hover:not(:disabled) { border-color: var(--border-hover); color: var(--color-primary); }
.btn-page:disabled { opacity: 0.4; cursor: not-allowed; }
.page-info { font-size: 13px; color: var(--text-muted); }
.empty-state { text-align: center; padding: 48px; color: var(--text-muted); }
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
