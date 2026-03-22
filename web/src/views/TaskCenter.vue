<template>
  <div class="page task-center-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">项目中心</h1>
        <p class="page-subtitle">选择项目进入任务看板，按阶段管理待思考、待评审、执行中与已完成任务</p>
      </div>
      <button type="button" class="btn-create" @click="openCreateDrawer">创建项目</button>
    </header>

    <div v-if="projectList.length === 0" class="project-empty">
      <div class="project-empty__icon">
        <svg viewBox="0 0 64 64" fill="none" xmlns="http://www.w3.org/2000/svg" aria-hidden>
          <circle cx="32" cy="32" r="28" stroke="currentColor" stroke-width="2" stroke-dasharray="4 4" opacity="0.4"/>
          <path d="M24 28h16M24 34h12M24 40h8" stroke="currentColor" stroke-width="2" stroke-linecap="round" opacity="0.6"/>
        </svg>
      </div>
      <p class="project-empty__text">暂无项目</p>
      <p class="project-empty__hint">点击「创建项目」开始第一个项目</p>
    </div>
    <div v-else class="project-grid">
      <div
        v-for="proj in paginatedProjects"
        :key="proj.id"
        class="project-card"
        :class="'project-card--' + proj.status"
      >
        <div class="project-card__title-row">
          <router-link :to="'/tasks/' + proj.id + '/iterations'" class="project-card__name-link">{{ proj.name }}</router-link>
          <div class="project-card__actions">
            <button type="button" class="project-card__action" title="编辑" @click.stop="openEditDrawer(proj)">编辑</button>
            <button type="button" class="project-card__action project-card__action--danger" title="删除" @click.stop="confirmDelete(proj)">删除</button>
          </div>
        </div>
        <router-link :to="'/tasks/' + proj.id + '/iterations'" class="project-card__main">
          <p v-if="projectIntroShort(proj.description)" class="project-card__intro">{{ projectIntroShort(proj.description) }}</p>
          <div class="project-card__meta">
            <span class="project-card__level" :class="'project-card__level--' + (levelMap[proj.levelId]?.code || 'P0').toLowerCase()">
              {{ levelMap[proj.levelId]?.code || 'P0' }}
            </span>
            <span class="project-card__owner">{{ proj.owner }}</span>
          </div>
          <div class="project-card__date-row">
            <span class="project-card__date">{{ proj.createdAt }}</span>
            <span class="project-card__status" :class="'project-card__status--' + proj.status">
              <span class="project-card__status-dot" :class="'project-card__status-dot--' + proj.status" aria-hidden></span>
              {{ projectStatusLabel(proj.status) }}
            </span>
          </div>
        </router-link>
      </div>
    </div>

    <CreateProjectDrawer
      :visible="createDrawerOpen"
      :levels="levels"
      :initial-project="editingProject"
      @close="closeCreateDrawer"
      @submit="onProjectSubmit"
    />

    <div v-if="totalPages > 1" class="pagination">
      <span class="pagination__info">
        共 {{ projectList.length }} 条，第 {{ currentPage }} / {{ totalPages }} 页
      </span>
      <div class="pagination__controls">
        <button
          type="button"
          class="pagination__btn"
          :disabled="currentPage <= 1"
          @click="currentPage = Math.max(1, currentPage - 1)"
        >
          上一页
        </button>
        <button
          type="button"
          class="pagination__btn"
          :disabled="currentPage >= totalPages"
          @click="currentPage = Math.min(totalPages, currentPage + 1)"
        >
          下一页
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { getProjectList, getProjectLevels, createProject, updateProject, deleteProject } from '../api/project'
import CreateProjectDrawer from '../components/CreateProjectDrawer.vue'

const PAGE_SIZE = 16
const projectList = ref([])
const levels = ref([])
const currentPage = ref(1)
const createDrawerOpen = ref(false)
const editingProject = ref(null)

const levelMap = computed(() => {
  const map = {}
  levels.value.forEach((l) => { map[l.id] = l })
  return map
})

const totalPages = computed(() => Math.max(1, Math.ceil(projectList.value.length / PAGE_SIZE)))

const paginatedProjects = computed(() => {
  const list = projectList.value
  const start = (currentPage.value - 1) * PAGE_SIZE
  return list.slice(start, start + PAGE_SIZE)
})

watch(totalPages, (max) => {
  if (currentPage.value > max) currentPage.value = Math.max(1, max)
})

const PROJECT_STATUS_MAP = {
  planning: '规划阶段',
  in_progress: '进行中',
  completed: '已完工',
}

function projectStatusLabel(status) {
  return PROJECT_STATUS_MAP[status] || status
}

function stripHtml(html) {
  if (!html) return ''
  const div = document.createElement('div')
  div.innerHTML = html
  return div.textContent || div.innerText || ''
}

function projectIntroShort(description) {
  const text = stripHtml(description || '').trim()
  if (!text) return ''
  return text.length > 20 ? text.slice(0, 20) + '…' : text
}

async function loadProjects() {
  projectList.value = await getProjectList()
  currentPage.value = 1
}

async function loadLevels() {
  levels.value = await getProjectLevels()
}

function openCreateDrawer() {
  editingProject.value = null
  createDrawerOpen.value = true
}

function openEditDrawer(proj) {
  editingProject.value = proj
  createDrawerOpen.value = true
}

function closeCreateDrawer() {
  createDrawerOpen.value = false
  editingProject.value = null
}

async function onProjectSubmit(payload) {
  try {
    if (payload.id) {
      await updateProject(payload.id, {
        name: payload.name,
        levelId: payload.levelId,
        owner: payload.owner,
        description: payload.description ?? '',
        uploadedFileNames: payload.uploadedFileNames ?? [],
      })
    } else {
      await createProject({
        name: payload.name,
        levelId: payload.levelId,
        owner: payload.owner,
        description: payload.description ?? '',
        uploadedFileNames: payload.uploadedFileNames ?? [],
      })
    }
    closeCreateDrawer()
    await loadProjects()
  } catch (_) {}
}

async function confirmDelete(proj) {
  if (!confirm(`确定删除项目「${proj.name || '未命名'}」吗？此操作不可恢复。`)) return
  try {
    await deleteProject(proj.id)
    await loadProjects()
  } catch (_) {}
}

onMounted(() => {
  loadProjects()
  loadLevels()
})
</script>

<style scoped>
.task-center-page {
  background: transparent;
  padding: 0;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.page-header__left {
  min-width: 0;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 6px 0;
}

.page-subtitle {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.45;
  margin: 0;
}

.project-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.project-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 0;
  padding: 18px;
  background: var(--bg-card);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-card);
  border-left-width: 4px;
  border-left-style: solid;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast), transform var(--transition-smooth);
}

.project-card__title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
  flex-shrink: 0;
  min-width: 0;
}

.project-card__name-link {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
  line-height: 1.35;
  text-decoration: none;
  transition: color 0.2s;
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.project-card__name-link:hover {
  color: var(--color-primary);
}

.project-card__date-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 8px;
  flex-shrink: 0;
}

.project-card__actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.project-card__action {
  padding: 4px 10px;
  font-size: 12px;
  color: var(--text-secondary);
  background: var(--bg-input);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s, background 0.2s;
}

.project-card__action:hover {
  color: var(--color-primary);
  border-color: var(--color-primary);
  background: rgba(77, 162, 158, 0.08);
}

.project-card__action--danger:hover {
  color: var(--color-error);
  border-color: var(--color-error);
  background: rgba(239, 68, 68, 0.08);
}

.project-card__main {
  flex: 1;
  min-width: 0;
  text-decoration: none;
  color: inherit;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.project-card--planning {
  border-left-color: var(--text-muted);
}

.project-card--in_progress {
  border-left-color: var(--color-primary);
}

.project-card--completed {
  border-left-color: var(--color-success);
}

.project-card:hover {
  border-color: var(--border-hover);
  box-shadow: var(--shadow-card);
  transform: translateY(-2px);
}


.project-card__intro {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.45;
  margin: 4px 0 8px 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.project-card__meta {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.project-card__level {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--bg-input);
  color: var(--text-secondary);
}

.project-card__level--p0 { background: rgba(239, 68, 68, 0.12); color: var(--color-error); }
.project-card__level--p1 { background: rgba(245, 158, 11, 0.18); color: var(--color-warning); }
.project-card__level--p2 { background: rgba(77, 162, 158, 0.18); color: var(--color-primary); }
.project-card__level--p3 { background: var(--bg-input); color: var(--text-muted); }

.project-card__owner {
  font-size: 13px;
  color: var(--text-secondary);
}

.project-card__date {
  font-size: 12px;
  color: var(--text-muted);
  font-family: var(--font-code);
}

.project-card__date-row .project-card__status {
  font-size: 12px;
}

.project-card__status {
  font-size: 12px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.project-card__status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.project-card__status-dot--planning {
  background: var(--text-muted);
  opacity: 0.8;
}

.project-card__status-dot--in_progress {
  background: var(--color-primary);
  animation: pulse-dot 2s ease-in-out infinite;
}

.project-card__status-dot--completed {
  background: var(--color-success);
  animation: pulse-dot 2s ease-in-out infinite;
}

.project-card__status--planning { color: var(--text-muted); }
.project-card__status--in_progress { color: var(--color-primary); }
.project-card__status--completed { color: var(--color-success); }

@keyframes pulse-dot {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.6; transform: scale(1.15); }
}

/* 空状态：玻璃拟态 + 左指示线 + 脉冲图标 */
.project-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 24px;
  background: var(--bg-card);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border: 1px dashed var(--border-secondary);
  border-radius: var(--radius-card);
  border-left: 4px solid var(--text-muted);
}

.project-empty__icon {
  width: 64px;
  height: 64px;
  color: var(--text-muted);
  margin-bottom: 16px;
  animation: pulse-dot 2.5s ease-in-out infinite;
}

.project-empty__icon svg {
  width: 100%;
  height: 100%;
}

.project-empty__text {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 6px 0;
}

.project-empty__hint {
  font-size: 13px;
  color: var(--text-muted);
  margin: 0;
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 24px;
  padding-top: 20px;
  border-top: 1px solid var(--border-secondary);
}

.pagination__info {
  font-size: 13px;
  color: var(--text-muted);
}

.pagination__controls {
  display: flex;
  gap: 8px;
}

.pagination__btn {
  padding: 8px 16px;
  font-size: 13px;
  color: var(--text-primary);
  background: var(--bg-card);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: border-color var(--transition-fast), background var(--transition-fast), transform var(--transition-smooth), box-shadow var(--transition-fast);
}

.pagination__btn:hover:not(:disabled) {
  border-color: var(--color-primary);
  background: rgba(77, 162, 158, 0.08);
  transform: translateY(-1px);
  box-shadow: var(--shadow-card);
}

.pagination__btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 创建项目按钮：渐变 + 悬浮上浮 + 阴影 */
.btn-create {
  flex-shrink: 0;
  padding: 10px 20px;
  font-size: 14px;
  font-weight: 500;
  color: #fff;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  border: none;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: transform var(--transition-smooth), box-shadow var(--transition-fast), opacity var(--transition-fast);
  box-shadow: var(--shadow-card);
}

.btn-create:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-glow), 0 6px 20px rgba(77, 162, 158, 0.25);
  opacity: 0.98;
}

/* 创建项目弹层 */
@media (max-width: 900px) {
  .project-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 520px) {
  .project-grid {
    grid-template-columns: 1fr;
  }
}
</style>
