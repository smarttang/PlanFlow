<template>
  <div class="page project-board-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <router-link to="/tasks" class="back-link">← 项目中心</router-link>
        <h1 class="page-title">{{ project?.name || '项目看板' }}</h1>
        <p class="page-subtitle">选择版本查看甘特图与执行计划；未选版本时右侧为整体成本预估</p>
      </div>
    </header>

    <div class="board-layout">
      <aside class="board-sidebar">
        <div class="sidebar-section">
          <h3 class="sidebar-title">版本列表</h3>
          <p class="sidebar-hint">AI 预计 {{ estimate?.estimatedVersions ?? '—' }} 个版本可完成</p>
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
          <button type="button" class="btn-clear-version" @click="selectedVersionId = null">
            取消选择版本
          </button>
        </div>
        <div v-if="selectedVersionId" class="sidebar-section">
          <router-link
            :to="taskCenterLink"
            class="link-task-center"
          >
            进入该版本的项目看板 →
          </router-link>
        </div>
      </aside>

      <main class="board-main">
        <!-- 未选版本：整体预估 -->
        <section v-if="!selectedVersionId" class="estimate-panel card-primary">
          <h2 class="panel-title">项目整体预估</h2>
          <div v-if="estimate" class="estimate-grid">
            <div class="estimate-block estimate-block--ai">
              <h4>AI 成本</h4>
              <p class="estimate-value">{{ formatNumber(estimate.ai?.estimatedTokens) }} Token</p>
              <p class="estimate-sub">预估费用 ￥{{ formatNumber(estimate.ai?.estimatedCost) }}（{{ estimate.ai?.unitPrice }}）</p>
            </div>
            <div class="estimate-block estimate-block--labor">
              <h4>人工成本</h4>
              <p class="estimate-value">共 {{ estimate.labor?.totalManDays ?? 0 }} 人天</p>
              <table class="role-table">
                <thead>
                  <tr>
                    <th>角色</th>
                    <th>人天</th>
                    <th>成本（元）</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="r in estimate.labor?.roles" :key="r.role">
                    <td>{{ r.role }}</td>
                    <td>{{ r.manDays }}</td>
                    <td>{{ r.totalCost }}</td>
                  </tr>
                </tbody>
              </table>
              <p class="estimate-sub">人工合计 ￥{{ formatNumber(estimate.labor?.totalCost) }}</p>
            </div>
            <div class="estimate-block estimate-block--total">
              <h4>总成本</h4>
              <p class="estimate-value estimate-value--large">￥{{ formatNumber(estimate.totalCost) }}</p>
            </div>
          </div>
          <p v-else class="panel-empty">加载中…</p>
        </section>

        <!-- 选版本：甘特图 + AI/人工执行计划 -->
        <template v-else>
          <section v-if="versionPlan" class="plan-panel card-primary">
            <h2 class="panel-title">甘特图</h2>
            <div class="gantt-wrap">
              <div
                v-for="item in versionPlan.gantt"
                :key="item.id"
                class="gantt-row"
                :class="'gantt-row--' + (item.type || 'human')"
              >
                <span class="gantt-row__name">{{ item.name }}</span>
                <span class="gantt-row__range">{{ item.start }} ~ {{ item.end }}</span>
                <span class="gantt-row__tag">{{ item.type === 'ai' ? 'AI' : '人工' }}</span>
              </div>
            </div>
          </section>
          <section v-if="versionPlan" class="plan-panel card-primary">
            <h2 class="panel-title">{{ versionPlan.aiPlan?.title }}</h2>
            <ol class="plan-steps">
              <li v-for="(step, i) in versionPlan.aiPlan?.steps" :key="i">{{ step }}</li>
            </ol>
          </section>
          <section v-if="versionPlan" class="plan-panel card-primary">
            <h2 class="panel-title">{{ versionPlan.humanPlan?.title }}</h2>
            <ol class="plan-steps">
              <li v-for="(step, i) in versionPlan.humanPlan?.steps" :key="i">{{ step }}</li>
            </ol>
          </section>
          <p v-else class="panel-empty">加载中…</p>
        </template>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getProject, getProjectEstimate, getVersionList, getVersionPlan } from '../api/project'

const route = useRoute()
const projectId = computed(() => route.params.projectId)

const project = ref(null)
const estimate = ref(null)
const versionList = ref([])
const selectedVersionId = ref(null)
const versionPlan = ref(null)

const taskCenterLink = computed(() => ({
  path: `/tasks/${projectId.value}/center`,
  query: selectedVersionId.value ? { version: selectedVersionId.value } : {},
}))

function formatNumber(n) {
  if (n == null) return '—'
  const num = Number(n)
  if (Number.isNaN(num)) return '—'
  return num.toLocaleString()
}

async function loadProject() {
  if (!projectId.value) return
  project.value = await getProject(projectId.value)
}

async function loadEstimate() {
  if (!projectId.value) return
  estimate.value = await getProjectEstimate(projectId.value)
}

async function loadVersions() {
  if (!projectId.value) return
  versionList.value = await getVersionList(projectId.value)
}

async function loadVersionPlan() {
  if (!projectId.value || !selectedVersionId.value) {
    versionPlan.value = null
    return
  }
  versionPlan.value = await getVersionPlan(projectId.value, selectedVersionId.value)
}

watch(selectedVersionId, (id) => {
  if (id) loadVersionPlan()
  else versionPlan.value = null
})

onMounted(async () => {
  await loadProject()
  await loadEstimate()
  await loadVersions()
})

watch(projectId, () => {
  loadProject()
  loadEstimate()
  loadVersions()
  selectedVersionId.value = null
  versionPlan.value = null
})
</script>

<style scoped>
.project-board-page {
  background: transparent;
  padding: 0;
}

.page-header {
  margin-bottom: 20px;
}

.page-header__left {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.back-link {
  font-size: 13px;
  color: var(--color-primary);
  text-decoration: none;
  align-self: flex-start;
  transition: opacity 0.2s;
}

.back-link:hover {
  opacity: 0.85;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0;
}

.page-subtitle {
  font-size: 13px;
  color: var(--text-muted);
  margin: 0;
}

.board-layout {
  display: grid;
  grid-template-columns: 260px 1fr;
  gap: 24px;
  min-height: 400px;
}

.board-sidebar {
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

.link-task-center {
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

.link-task-center:hover {
  background: rgba(77, 162, 158, 0.2);
}

.board-main {
  min-width: 0;
}

.estimate-panel,
.plan-panel {
  padding: 20px;
  margin-bottom: 16px;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 16px 0;
}

.estimate-grid {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 20px;
}

.estimate-block {
  padding: 16px;
  border-radius: var(--radius-card);
  background: var(--bg-input);
  border: 1px solid var(--border-secondary);
}

.estimate-block--ai {
  border-left: 3px solid var(--color-primary);
}

.estimate-block--labor {
  border-left: 3px solid var(--color-warning);
}

.estimate-block--total {
  border-left: 3px solid var(--color-success);
}

.estimate-block h4 {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
  margin: 0 0 8px 0;
}

.estimate-value {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 4px 0;
}

.estimate-value--large {
  font-size: 22px;
  color: var(--color-primary);
}

.estimate-sub {
  font-size: 12px;
  color: var(--text-muted);
  margin: 0;
}

.role-table {
  width: 100%;
  font-size: 13px;
  margin: 10px 0;
  border-collapse: collapse;
}

.role-table th,
.role-table td {
  padding: 6px 8px;
  text-align: left;
  border-bottom: 1px solid var(--border-secondary);
}

.role-table th {
  color: var(--text-muted);
  font-weight: 500;
}

.gantt-wrap {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.gantt-row {
  display: grid;
  grid-template-columns: 140px 1fr 60px;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  border-radius: var(--radius-input);
  background: var(--bg-input);
  font-size: 13px;
}

.gantt-row--ai {
  border-left: 3px solid var(--color-primary);
}

.gantt-row--human {
  border-left: 3px solid var(--color-warning);
}

.gantt-row__name {
  font-weight: 500;
  color: var(--text-primary);
}

.gantt-row__range {
  color: var(--text-muted);
  font-family: var(--font-code);
}

.gantt-row__tag {
  font-size: 12px;
  color: var(--text-secondary);
}

.plan-steps {
  margin: 0;
  padding-left: 20px;
  color: var(--text-primary);
  line-height: 1.7;
}

.plan-steps li {
  margin-bottom: 6px;
}

.panel-empty {
  margin: 0;
  color: var(--text-muted);
  font-size: 14px;
}

@media (max-width: 900px) {
  .board-layout {
    grid-template-columns: 1fr;
  }

  .estimate-grid {
    grid-template-columns: 1fr;
  }
}
</style>
