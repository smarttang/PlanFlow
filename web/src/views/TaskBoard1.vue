<template>
  <div class="page task-board-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">项目看板</h1>
        <p class="page-subtitle">按阶段管理：待思考、待评审、执行中、已完成</p>
      </div>
      <router-link :to="'/tasks/' + $route.params.projectId + '/iterations'" class="back-link">← 产品迭代管理</router-link>
    </header>

    <div v-if="loading" class="board-loading">加载中…</div>
    <div v-else class="board-columns">
      <div
        v-for="col in columns"
        :key="col.status"
        class="board-column"
        :class="'board-column--' + col.status"
        @dragover.prevent="onDragOver($event, col.status)"
        @drop="onDrop($event, col.status)"
      >
        <div class="board-column__head">
          <span class="board-column__title">{{ col.title }} {{ (taskGroups[col.status] || []).length }}</span>
        </div>
        <div class="board-column__body">
          <div
            v-for="task in (taskGroups[col.status] || [])"
            :key="task.id"
            class="task-card"
            :class="'task-card--' + (task.status || col.status)"
            draggable="true"
            @click="openTask(task)"
            @dragstart="onDragStart($event, task)"
          >
            <div class="task-card__title">{{ task.title || '未命名' }}</div>
            <div v-if="task.desc" class="task-card__desc">{{ task.desc }}</div>

            <!-- 有子任务：进度条 + 子任务列表 -->
            <template v-if="(task.subTasks || []).length">
              <template v-if="task.progress != null && (task.status === 'doing' || task.status === 'done')">
                <div class="task-card__progress">
                  <div class="task-card__progress-bar">
                    <div class="task-card__progress-fill" :style="{ width: task.progress + '%' }"></div>
                  </div>
                  <span class="task-card__progress-pct">{{ task.progress }}%</span>
                </div>
              </template>
              <ul class="task-card__sublist">
                <li
                  v-for="(st, idx) in (task.subTasks || []).slice(0, 5)"
                  :key="st.id"
                  class="task-card__subitem"
                >
                  <span class="task-card__subitem-dot" :class="'task-card__subitem-dot--' + (st.status || 'pending')" aria-hidden></span>
                  <span class="task-card__subitem-title">{{ st.title }}</span>
                  <span
                    v-if="task.status === 'doing' || task.status === 'done'"
                    class="task-card__subitem-status"
                    :class="'task-card__subitem-status--' + (st.status || 'pending')"
                  >{{ subStatusLabel(st.status) }}</span>
                </li>
              </ul>
            </template>

            <!-- 无子任务：与待思考一致，仅多进度条 -->
            <template v-else>
              <template v-if="task.progress != null && (task.status === 'doing' || task.status === 'done')">
                <div class="task-card__progress">
                  <div class="task-card__progress-bar">
                    <div class="task-card__progress-fill" :style="{ width: task.progress + '%' }"></div>
                  </div>
                  <span class="task-card__progress-pct">{{ task.progress }}%</span>
                </div>
              </template>
            </template>
          </div>
        </div>
      </div>
    </div>

    <TaskDrawer
      :visible="!!drawerTask"
      :task="drawerTask"
      @close="drawerTask = null"
      @save-sub-tasks="onSaveSubTasks"
      @start-execute="onStartExecute"
      @request-ai-refine="onRequestAiRefine"
      @request-ai-expand="onRequestAiExpand"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getTaskList, updateTaskStatus, saveDevTaskSubTasks, submitReviewComment } from '../api/task'
import TaskDrawer from '../components/TaskDrawer.vue'

const route = useRoute()
const projectId = computed(() => route.params.projectId)

const columns = [
  { status: 'planned', title: '待思考' },
  { status: 'review', title: '待评审' },
  { status: 'doing', title: '执行中' },
  { status: 'done', title: '已完成' },
]

const loading = ref(true)
const taskGroups = ref({})
const drawerTask = ref(null)
const dragTask = ref(null)

async function loadTasks() {
  if (!projectId.value) return
  loading.value = true
  try {
    const data = await getTaskList(projectId.value)
    taskGroups.value = { ...data }
  } finally {
    loading.value = false
  }
}

function subStatusLabel(status) {
  const map = { done: '已结束', doing: '运行中', running: '运行中', pending: '待运行' }
  return map[status] || '待运行'
}

function openTask(task) {
  drawerTask.value = task
}

function onDragStart(e, task) {
  dragTask.value = task
  e.dataTransfer.effectAllowed = 'move'
  e.dataTransfer.setData('text/plain', task.id)
}

function onDragOver(e) {
  e.preventDefault()
  e.dataTransfer.dropEffect = 'move'
}

function onDrop(e, newStatus) {
  e.preventDefault()
  const task = dragTask.value
  if (!task || task.status === newStatus) {
    dragTask.value = null
    return
  }
  const oldStatus = task.status
  task.status = newStatus
  taskGroups.value = {
    ...taskGroups.value,
    [oldStatus]: (taskGroups.value[oldStatus] || []).filter((t) => t.id !== task.id),
    [newStatus]: [...(taskGroups.value[newStatus] || []), task],
  }
  dragTask.value = null

  updateTaskStatus(task.id, newStatus).catch(() => {
    task.status = oldStatus
    taskGroups.value = {
      ...taskGroups.value,
      [oldStatus]: [...(taskGroups.value[oldStatus] || []), task],
      [newStatus]: (taskGroups.value[newStatus] || []).filter((t) => t.id !== task.id),
    }
  })
}

function onSaveSubTasks({ taskId, subTasks }) {
  saveDevTaskSubTasks(taskId, subTasks).then(() => {
    loadTasks()
    drawerTask.value = null
  })
}

function onStartExecute(taskId) {
  updateTaskStatus(taskId, 'doing').then(() => {
    loadTasks()
    drawerTask.value = null
  })
}

async function onRequestAiRefine(payload) {
  if (!payload?.taskId) return
  const res = await submitReviewComment(
    payload.taskId,
    payload.comment ?? '',
    payload.attachments ?? []
  )
  const idMatch = drawerTask.value != null && String(drawerTask.value.id) === String(payload.taskId)
  if (res?.reviewCommentHistory && idMatch) {
    drawerTask.value = {
      ...drawerTask.value,
      reviewCommentHistory: [...(res.reviewCommentHistory || [])],
    }
  }
}

function onRequestAiExpand() {
  /* AI 辅助扩写在弹窗内本地处理，不改变任务列表，无需刷新看板 */
}

onMounted(() => loadTasks())
watch(projectId, () => loadTasks())
</script>

<style scoped>
.task-board-page {
  padding: 0;
  min-height: 100%;
  background: transparent;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.page-header__left {
  min-width: 0;
}

.back-link {
  font-size: 13px;
  color: var(--color-primary);
  text-decoration: none;
  display: inline-block;
  transition: opacity var(--transition-fast);
  flex-shrink: 0;
}

.back-link:hover {
  opacity: 0.85;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 4px 0;
}

.page-subtitle {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.45;
  margin: 0;
}

.board-loading {
  padding: 48px;
  text-align: center;
  font-size: 14px;
  color: var(--text-muted);
}

.board-columns {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  height: 616px;
}

/* 列：玻璃拟态 + 24px 圆角，列外无左侧色条 */
.board-column {
  background: var(--bg-card);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-card);
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.board-column__head {
  padding: 16px 18px;
  border-bottom: 1px solid var(--border-secondary);
  flex-shrink: 0;
}

.board-column__title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
}

/* 列内容区固定高度内上下滚动 */
.board-column__body {
  flex: 1;
  min-height: 0;
  padding: 14px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.board-column__body::-webkit-scrollbar {
  display: none;
}

/* 任务卡片：玻璃拟态 + 24px 圆角 + 左侧状态色 */
.task-card {
  padding: 16px 18px;
  background: var(--bg-secondary);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-card);
  border-left-width: 4px;
  border-left-style: solid;
  box-shadow: var(--shadow-card);
  cursor: pointer;
  transition: box-shadow var(--transition-fast), border-color var(--transition-fast), transform var(--transition-smooth);
}

.task-card--planned { border-left-color: var(--text-muted); }
.task-card--review { border-left-color: var(--color-warning); }
.task-card--doing { border-left-color: var(--color-primary); }
.task-card--done { border-left-color: var(--color-success); }

.task-card:hover {
  box-shadow: var(--shadow-card);
  border-color: var(--border-hover);
  transform: translateY(-2px);
}

.task-card__title {
  font-size: 15px;
  font-weight: 700;
  color: var(--text-primary);
  line-height: 1.4;
  margin-bottom: 6px;
}

.task-card__desc {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.5;
  margin-bottom: 10px;
}

.task-card__progress {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}

.task-card__progress-bar {
  flex: 1;
  height: 6px;
  background: var(--bg-input);
  border-radius: 6px;
  overflow: hidden;
}

.task-card__progress-fill {
  height: 100%;
  background: var(--color-success);
  border-radius: 6px;
  transition: width 0.3s ease;
}

.task-card__progress-pct {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
  min-width: 36px;
  font-family: var(--font-code);
}

.task-card__sublist {
  margin: 0;
  padding-left: 0;
  list-style: none;
}

.task-card__subitem {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.6;
  margin-bottom: 4px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.task-card__subitem-dot {
  flex-shrink: 0;
  width: 6px;
  height: 6px;
  border-radius: 50%;
}

.task-card__subitem-dot--done {
  background: var(--color-success);
}

.task-card__subitem-dot--doing,
.task-card__subitem-dot--running {
  background: var(--color-primary);
  animation: pulse-dot 2s ease-in-out infinite;
}

.task-card__subitem-dot--pending {
  background: var(--text-muted);
  opacity: 0.8;
}

.task-card__subitem-title {
  flex: 1;
  min-width: 0;
}

.task-card__subitem-status {
  flex-shrink: 0;
  font-size: 12px;
}

.task-card__subitem-status--done {
  color: var(--color-success);
}

.task-card__subitem-status--doing,
.task-card__subitem-status--running {
  color: var(--color-primary);
}

.task-card__subitem-status--pending {
  color: var(--text-muted);
}

@media (max-width: 1000px) {
  .board-columns {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 560px) {
  .board-columns {
    grid-template-columns: 1fr;
  }
}
</style>
