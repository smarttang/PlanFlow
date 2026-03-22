<template>
  <div class="page integration-page animate-enter">
    <header class="page-header">
      <h1 class="page-title">集成中心</h1>
      <p class="page-subtitle">智能体与工具统一展示，按类型筛选查看</p>
    </header>

    <div class="filter-tabs">
      <button
        v-for="opt in filterOptions"
        :key="opt.value"
        type="button"
        class="filter-tab"
        :class="{ 'filter-tab--active': filter === opt.value }"
        @click="filter = opt.value"
      >
        {{ opt.label }}
        <span class="filter-tab__count">{{ opt.count }}</span>
      </button>
    </div>

    <div class="card-grid">
      <div
        v-for="item in filteredItems"
        :key="item.id + '-' + item.type"
        class="integral-card"
        :class="[
          'integral-card--' + item.type,
          item.type === 'agent' ? 'integral-card--' + statusVariant(item.status) : ''
        ]"
      >
        <div class="integral-card__body">
          <div class="integral-card__head">
            <span class="integral-card__tag">{{ item.type === 'agent' ? '智能体' : '工具' }}</span>
            <span v-if="item.type === 'agent'" class="integral-card__badge" :class="item.status">
              <span class="status-dot" :class="statusVariant(item.status)"></span>
              {{ statusLabel(item.status) }}
            </span>
            <span v-else class="integral-card__badge integral-card__badge--category">
              {{ item.category }}
            </span>
          </div>
          <h3 class="integral-card__name">{{ item.name }}</h3>
          <p class="integral-card__desc">{{ item.desc }}</p>
          <div v-if="item.type === 'agent'" class="integral-card__footer">
            <span class="integral-card__meta-label">模型</span>
            <code class="integral-card__meta-value">{{ item.model }}</code>
          </div>
          <div v-else class="integral-card__footer">
            <span class="integral-card__meta-label">分类</span>
            <code class="integral-card__meta-value">{{ item.category }}</code>
          </div>
        </div>
      </div>
    </div>

    <div v-if="!filteredItems.length" class="empty-block">
      <p class="empty-block-text">{{ emptyHint }}</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getAgentList, getToolList } from '../api/integration'

const filter = ref('all') // 'all' | 'agent' | 'tool'

const agents = ref([])
const tools = ref([])

const filterOptions = computed(() => [
  { value: 'all', label: '全部', count: agents.value.length + tools.value.length },
  { value: 'agent', label: '智能体', count: agents.value.length },
  { value: 'tool', label: '工具', count: tools.value.length },
])

const mergedItems = computed(() => {
  const list = []
  agents.value.forEach(a => list.push({ ...a, type: 'agent' }))
  tools.value.forEach(t => list.push({ ...t, type: 'tool' }))
  return list
})

const filteredItems = computed(() => {
  if (filter.value === 'all') return mergedItems.value
  return mergedItems.value.filter(item => item.type === filter.value)
})

const emptyHint = computed(() => {
  if (filter.value === 'all') return '暂无智能体与工具'
  if (filter.value === 'agent') return '暂无智能体'
  return '暂无工具'
})

function statusLabel(s) {
  const map = { running: '运行中', error: '异常', stopped: '已停止', warning: '警告' }
  return map[s] || s
}

function statusVariant(s) {
  if (s === 'running') return 'success'
  if (s === 'error') return 'error'
  return 'warning'
}

onMounted(async () => {
  const [a, t] = await Promise.all([getAgentList(), getToolList()])
  agents.value = a
  tools.value = t
})
</script>

<style scoped>
.integration-page {
  padding: 0;
  background: transparent;
}

.page-header {
  margin-bottom: 20px;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 6px;
}

.page-subtitle {
  font-size: 14px;
  color: var(--text-muted);
}

/* 筛选标签 */
.filter-tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
}

.filter-tab {
  display: inline-flex;
  align-items: center;
  gap: 8px;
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

.filter-tab:hover {
  border-color: var(--border-hover);
  color: var(--text-primary);
}

.filter-tab--active {
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.2), rgba(61, 138, 134, 0.15));
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.filter-tab__count {
  font-family: var(--font-code);
  font-size: 12px;
  opacity: 0.9;
}

/* 统一卡片网格 */
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 20px;
}

.integral-card {
  position: relative;
  border-radius: var(--radius-card);
  border: 1px solid var(--border-primary);
  overflow: hidden;
  background: var(--bg-card);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  transition: transform var(--transition-fast), box-shadow var(--transition-fast), border-color var(--transition-fast);
}

.integral-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-card);
  border-color: var(--border-hover);
}

.integral-card__body {
  padding: 20px;
}

.integral-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 14px;
}

.integral-card__tag {
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  padding: 4px 10px;
  border-radius: 6px;
  background: rgba(77, 162, 158, 0.2);
  color: var(--color-primary);
}

.integral-card--tool .integral-card__tag {
  background: rgba(77, 162, 158, 0.15);
  color: var(--color-primary-end);
}

.integral-card__badge {
  font-size: 11px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 8px;
  border-radius: 6px;
  font-weight: 500;
}

.integral-card__badge.running {
  background: rgba(16, 185, 129, 0.2);
  color: var(--color-success);
}

.integral-card__badge.error {
  background: rgba(239, 68, 68, 0.2);
  color: var(--color-error);
}

.integral-card__badge.stopped,
.integral-card__badge.warning {
  background: rgba(245, 158, 11, 0.2);
  color: var(--color-warning);
}

.integral-card__badge--category {
  background: var(--bg-input);
  color: var(--text-muted);
  font-family: var(--font-code);
}

.integral-card__name {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 8px 0;
  line-height: 1.3;
}

.integral-card__desc {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.45;
  margin: 0 0 14px 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.integral-card__footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-top: 12px;
  border-top: 1px solid var(--border-secondary);
}

.integral-card__meta-label {
  font-size: 11px;
  color: var(--text-muted);
  text-transform: uppercase;
}

.integral-card__meta-value {
  font-family: var(--font-code);
  font-size: 12px;
  color: var(--text-secondary);
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--bg-input);
}

/* 空状态 */
.empty-block {
  padding: 48px 24px;
  text-align: center;
}

.empty-block-text {
  margin: 0;
  font-size: 14px;
  color: var(--text-muted);
}
</style>
