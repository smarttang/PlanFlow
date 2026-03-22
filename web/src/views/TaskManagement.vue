<template>
  <div class="page task-management-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">任务管理</h1>
        <p class="page-subtitle">期望清单 · 执行任务 · 已完成</p>
      </div>
      <div class="page-header__right">
        <router-link to="/tasks/calendar" class="btn btn-outline">日历视图</router-link>
      </div>
    </header>

    <div v-if="loading" class="board-loading">加载中…</div>
    <section v-else class="board-wrap page-card card-primary">
      <div class="board-columns">
      <!-- 期望清单 -->
      <div
        class="board-column board-column--expectation"
        :class="{ 'board-column--drag-over': dragOverColumn === 'expectation' }"
        @dragover.prevent="onDragOver($event, 'expectation')"
        @dragleave="onDragLeave"
        @drop="onDrop($event, 'expectation')"
      >
        <div class="board-column__head">
          <span class="board-column__title">期望清单</span>
          <span class="board-column__count">{{ expectations.length }}</span>
          <router-link to="/task-management/expectation/new" class="board-column__add">+ 新建期望</router-link>
        </div>
        <div class="board-column__body">
          <div v-if="expectations.length === 0" class="board-empty">
            <p class="board-empty__text">暂无期望任务</p>
            <p class="board-empty__hint">你可以新建一个期望清单的任务</p>
            <router-link to="/task-management/expectation/new" class="btn-empty">+ 新建期望</router-link>
          </div>
          <div
            v-for="item in expectations"
            :key="'e-' + item.id"
            class="task-card"
            draggable="true"
            @dragstart="onDragStart($event, 'expectation', item)"
          >
            <div class="task-card__head">
              <div class="task-card__title">{{ item.title || '未命名' }}</div>
              <span v-if="item.project_name" class="task-card__tag task-card__tag--head">{{ item.project_name }}</span>
            </div>
            <div v-if="item.description" class="task-card__desc">{{ item.description }}</div>
            <div v-if="(item.sub_tasks || []).length" class="task-card__subs task-card__subs--scroll">
              <div class="task-card__subs-inner">
                <div
                  v-for="st in (item.sub_tasks || [])"
                  :key="st.id"
                  class="task-card__sub-row"
                  :class="'task-card__sub--' + (st.status ?? 0)"
                >
                  <span class="task-card__sub-dot"></span>
                  <span class="task-card__sub-title">{{ st.title }}</span>
                </div>
              </div>
            </div>
            <div class="task-card__actions">
              <router-link :to="'/task-management/expectation/' + item.id + '/edit'" class="btn-card" @click.stop>编辑</router-link>
              <button class="btn-card" @click.stop="toTask(item)">拉到任务</button>
              <button class="btn-card btn-card--danger" @click.stop="removeExpectation(item)">删除</button>
            </div>
          </div>
        </div>
      </div>

      <!-- 执行任务 -->
      <div
        class="board-column board-column--task"
        :class="{ 'board-column--drag-over': dragOverColumn === 'task' }"
        @dragover.prevent="onDragOver($event, 'task')"
        @dragleave="onDragLeave"
        @drop="onDrop($event, 'task')"
      >
        <div class="board-column__head">
          <span class="board-column__title">执行任务</span>
          <span class="board-column__count">{{ tasks.length }}</span>
          <router-link to="/task-management/task/new" class="board-column__add">+ 新建任务</router-link>
        </div>
        <div class="board-column__body">
          <div
            v-for="item in tasks"
            :key="'t-' + item.id"
            class="task-card"
            draggable="true"
            @dragstart="onDragStart($event, 'task', item)"
          >
            <div class="task-card__head">
              <div class="task-card__title">{{ item.title || '未命名' }}</div>
              <span class="task-card__status task-card__status--head" :class="'status-' + item.status">{{ statusText(item.status) }}</span>
            </div>
            <div v-if="item.description" class="task-card__desc">{{ item.description }}</div>
            <div v-if="(item.sub_tasks || []).length" class="task-card__subs task-card__subs--scroll">
              <div class="task-card__subs-inner">
                <div
                  v-for="st in (item.sub_tasks || [])"
                  :key="st.id"
                  class="task-card__sub-row"
                  :class="'task-card__sub--' + st.status"
                >
                  <span class="task-card__sub-dot"></span>
                  <span class="task-card__sub-title">{{ st.title }}</span>
                </div>
              </div>
            </div>
            <div v-if="item.project_name" class="task-card__meta">
              <span class="task-card__tag">{{ item.project_name }}</span>
            </div>
            <div class="task-card__actions">
              <router-link :to="'/task-management/task/' + item.id + '/edit'" class="btn-card" @click.stop>编辑</router-link>
              <button class="btn-card" @click.stop="doComplete(item)">完成</button>
              <button class="btn-card btn-card--danger" @click.stop="removeTask(item)">删除</button>
            </div>
          </div>
        </div>
      </div>

      <!-- 已完成 -->
      <div
        class="board-column board-column--completed"
        :class="{ 'board-column--drag-over': dragOverColumn === 'completed' }"
        @dragover.prevent="onDragOver($event, 'completed')"
        @dragleave="onDragLeave"
        @drop="onDrop($event, 'completed')"
      >
        <div class="board-column__head">
          <span class="board-column__title">已完成</span>
          <span class="board-column__count">{{ completedList.length }}</span>
        </div>
        <div class="board-column__body">
          <div
            v-for="item in completedList"
            :key="'c-' + item.id"
            class="task-card task-card--readonly task-card--clickable"
            @click="openCompletedDetail(item)"
          >
            <div class="task-card__title">{{ item.title || '未命名' }}</div>
            <div v-if="item.description" class="task-card__desc">{{ item.description }}</div>
            <div class="task-card__meta">
              <span v-if="item.project_name" class="task-card__tag">{{ item.project_name }}</span>
              <span class="task-card__date">{{ formatDate(item.completed_at) }}</span>
            </div>
          </div>
        </div>
      </div>
      </div>
    </section>

    <!-- 已完成任务详情抽屉 -->
    <Teleport to="body">
      <Transition name="drawer-fade">
        <div v-if="completedDetail.show" class="completed-drawer-mask" @click="closeCompletedDetail">
          <div class="completed-drawer" @click.stop>
            <div class="completed-drawer__head">
              <h3>{{ completedDetail.item?.title || '任务详情' }}</h3>
              <button type="button" class="completed-drawer__close" @click="closeCompletedDetail">×</button>
            </div>
            <div class="completed-drawer__body">
              <div v-if="completedDetail.item?.project_name" class="completed-drawer__meta">
                <span class="task-card__tag">{{ completedDetail.item.project_name }}</span>
              </div>
              <div v-if="completedDetail.item?.completed_at" class="completed-drawer__meta">
                完成时间：{{ formatDate(completedDetail.item.completed_at) }}
              </div>
              <div v-if="completedDetail.item?.description" class="completed-drawer__desc" v-html="completedDetailDescHtml"></div>
              <p v-else class="completed-drawer__empty">暂无描述</p>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { marked } from 'marked'
import * as expectationApi from '../api/expectation'
import * as taskApi from '../api/task'
import * as completedApi from '../api/completed'

marked.setOptions({ gfm: true, breaks: true })

const loading = ref(true)
const expectations = ref([])
const tasks = ref([])
const completedList = ref([])
const dragOverColumn = ref(null)
const dragSource = ref({ type: null, item: null })
const completedDetail = reactive({ show: false, item: null })

const completedDetailDescHtml = computed(() => {
  const desc = completedDetail.item?.description || ''
  if (!desc.trim()) return ''
  try {
    return marked.parse(desc)
  } catch {
    return desc
  }
})

function openCompletedDetail(item) {
  completedDetail.item = item
  completedDetail.show = true
}

function closeCompletedDetail() {
  completedDetail.show = false
  completedDetail.item = null
}

function statusText(s) {
  const m = { 0: '待办', 1: '进行中', 2: '已完成' }
  return m[s] || '未知'
}

function formatDate(s) {
  if (!s) return ''
  return new Date(s).toLocaleDateString('zh-CN')
}

async function loadAll(showLoading = true) {
  if (showLoading) loading.value = true
  try {
    const [expRes, taskRes, completedRes] = await Promise.all([
      expectationApi.list({ page: 1, page_size: 100 }),
      taskApi.list({ page: 1, page_size: 100 }),
      completedApi.list({ page: 1, page_size: 100 }),
    ])
    expectations.value = expRes?.list || []
    tasks.value = taskRes?.list || []
    completedList.value = completedRes?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function onDragStart(e, type, item) {
  dragSource.value = { type, item }
  e.dataTransfer.effectAllowed = 'move'
  e.dataTransfer.setData('text/plain', JSON.stringify({ type, id: item.id }))
}

function onDragOver(e, col) {
  e.preventDefault()
  e.dataTransfer.dropEffect = 'move'
  dragOverColumn.value = col
}

function onDragLeave() {
  dragOverColumn.value = null
}

async function onDrop(e, targetCol) {
  e.preventDefault()
  dragOverColumn.value = null
  const src = dragSource.value
  if (!src.type || !src.item) return

  if (src.type === 'expectation' && targetCol === 'task') {
    await toTask(src.item)
  } else if (src.type === 'task' && targetCol === 'completed') {
    await doComplete(src.item)
  }
  dragSource.value = { type: null, item: null }
}

async function toTask(item) {
  try {
    await taskApi.create({
      expectation_id: item.id,
      title: item.title,
      description: item.description,
      project_name: item.project_name,
    })
    await expectationApi.remove(item.id)
    await loadAll(false)
  } catch (err) {
    alert(err?.message || '操作失败')
  }
}

async function doComplete(item) {
  try {
    await taskApi.complete(item.id)
    await loadAll(false)
  } catch (err) {
    alert(err?.message || '操作失败')
  }
}

async function removeExpectation(item) {
  if (!confirm('确定删除该期望？')) return
  try {
    await expectationApi.remove(item.id)
    await loadAll(false)
  } catch (err) {
    alert(err?.message || '删除失败')
  }
}

async function removeTask(item) {
  if (!confirm('确定删除该任务？')) return
  try {
    await taskApi.remove(item.id)
    await loadAll(false)
  } catch (err) {
    alert(err?.message || '删除失败')
  }
}

onMounted(loadAll)
</script>

<style scoped>
.task-management-page { padding: 0; background: transparent; }
.page-header { margin-bottom: 24px; display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; }
.page-header__left { flex: 1; min-width: 0; }
.page-title { font-size: 20px; font-weight: 600; margin: 0 0 6px 0; color: var(--text-primary); }
.page-subtitle { font-size: 14px; color: var(--text-muted); margin: 0; }
.page-header__right { display: flex; gap: 12px; align-items: center; flex-wrap: wrap; }
.btn { padding: 8px 16px; border-radius: var(--radius-button, 8px); font-size: 14px; font-weight: 500; text-decoration: none; display: inline-flex; align-items: center; border: none; cursor: pointer; }
.btn-primary { background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); color: #fff; }
.btn-outline { border: 1px solid var(--color-primary); color: var(--color-primary); background: transparent; }

.board-loading { padding: 48px; text-align: center; color: var(--text-muted); }
.board-wrap { padding: 20px 24px; }
.board-columns { display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; min-height: 400px; }
.board-column { background: var(--bg-card, #fff); border-radius: 12px; border: 1px solid var(--border-primary, #e5e7eb); overflow: hidden; display: flex; flex-direction: column; min-width: 0; transition: box-shadow 0.2s, border-color 0.2s; }
.board-column--drag-over { border-color: var(--color-primary); box-shadow: 0 0 0 2px rgba(77, 162, 158, 0.3); }
.board-column__head { padding: 14px 16px; border-bottom: 1px solid var(--border-secondary, #eee); display: flex; align-items: center; gap: 8px; background: var(--bg-input, #f9fafb); flex-wrap: wrap; }
.board-column__title { font-size: 15px; font-weight: 600; color: var(--text-primary); }
.board-column__count { font-size: 12px; color: var(--text-muted); background: var(--border-primary, #e5e7eb); padding: 2px 8px; border-radius: 10px; }
.board-column__add { margin-left: auto; padding: 6px 12px; font-size: 13px; color: var(--color-primary); background: transparent; border: 1px dashed var(--color-primary); border-radius: 6px; cursor: pointer; text-decoration: none; }
.board-column__add:hover { background: rgba(77, 162, 158, 0.08); }
.board-column__body { flex: 1; padding: 12px; overflow-y: auto; display: flex; flex-direction: column; gap: 10px; }
.board-add-btn { padding: 10px 14px; font-size: 14px; color: var(--color-primary); background: transparent; border: 1px dashed var(--color-primary); border-radius: 8px; cursor: pointer; margin-bottom: 4px; }
.board-add-btn:hover { background: rgba(77, 162, 158, 0.08); }

.task-card { background: #fff; border: 1px solid var(--border-primary, #e5e7eb); border-radius: 8px; padding: 12px 14px; cursor: grab; transition: box-shadow 0.2s; }
.task-card:hover { box-shadow: 0 2px 8px rgba(0,0,0,0.08); }
.task-card:active { cursor: grabbing; }
.task-card--readonly { cursor: default; }
.task-card--readonly:hover { box-shadow: none; }
.task-card--clickable { cursor: pointer; }
.task-card--clickable:hover { box-shadow: 0 2px 8px rgba(0,0,0,0.08); }
.task-card__head { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; margin-bottom: 6px; min-height: 0; }
.task-card__head .task-card__title { margin-bottom: 0; flex: 1; min-width: 0; }
.task-card__tag--head { flex-shrink: 0; }
.task-card__status--head { flex-shrink: 0; }
.task-card__title { font-size: 14px; font-weight: 500; color: var(--text-primary); margin-bottom: 6px; word-break: break-word; }
.task-card__desc { font-size: 12px; color: var(--text-muted); margin-bottom: 8px; line-height: 1.4; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.task-card__subs { margin-bottom: 8px; font-size: 12px; }
.task-card__subs--scroll { max-height: 100px; overflow-y: auto; }
.task-card__subs-inner { display: flex; flex-direction: column; gap: 4px; }
.task-card__sub-row { display: flex; align-items: center; gap: 6px; }
.task-card__sub-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--text-muted); flex-shrink: 0; }
.task-card__sub-row.task-card__sub--2 .task-card__sub-dot { background: var(--color-success, #10b981); }
.task-card__sub-title { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text-secondary); }
.task-card__sub { padding: 2px 8px; background: #f0f0f0; border-radius: 4px; color: var(--text-secondary); }
.task-card__sub-row.task-card__sub--2 .task-card__sub-title { color: #059669; }
.task-card__sub-more { color: var(--text-muted); font-size: 11px; }
.task-card__meta { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 10px; }
.task-card__tag { font-size: 11px; color: #666; background: #f0f0f0; padding: 2px 8px; border-radius: 4px; }
.task-card__status { font-size: 11px; padding: 2px 8px; border-radius: 4px; }
.status-0 { background: #fef3c7; }
.status-1 { background: #dbeafe; }
.status-2 { background: #d1fae5; }
.task-card__date { font-size: 11px; color: var(--text-muted); }
.board-empty { padding: 24px 16px; text-align: center; background: var(--bg-input, #f9fafb); border-radius: 8px; margin-bottom: 8px; }
.board-empty__text { font-size: 14px; color: var(--text-secondary); margin: 0 0 6px 0; }
.board-empty__hint { font-size: 12px; color: var(--text-muted); margin: 0 0 14px 0; }
.btn-empty { padding: 8px 16px; font-size: 13px; color: var(--color-primary); background: transparent; border: 1px dashed var(--color-primary); border-radius: 8px; cursor: pointer; text-decoration: none; display: inline-block; }
.btn-empty:hover { background: rgba(77, 162, 158, 0.08); }
.task-card__actions { display: flex; gap: 6px; flex-wrap: wrap; }
.task-card__actions a { text-decoration: none; }
.btn-card { padding: 4px 10px; font-size: 12px; border: 1px solid var(--border-primary, #ddd); background: #fff; border-radius: 4px; cursor: pointer; color: var(--text-secondary); }
.btn-card:hover { color: var(--color-primary); border-color: var(--color-primary); }
.btn-card--danger { color: #dc2626; border-color: #fecaca; }
.btn-card--danger:hover { background: #fef2f2; }

.drawer-fade-enter-active, .drawer-fade-leave-active { transition: opacity 0.2s ease; }
.drawer-fade-enter-from, .drawer-fade-leave-to { opacity: 0; }
.completed-drawer-mask {
  position: fixed; inset: 0; background: rgba(0,0,0,0.5); z-index: 1000;
  display: flex; align-items: center; justify-content: center; padding: 24px;
}
.completed-drawer {
  background: var(--bg-card, #fff); border-radius: 12px; box-shadow: 0 12px 40px rgba(0,0,0,0.15);
  max-width: 520px; width: 100%; max-height: 80vh; overflow: hidden; display: flex; flex-direction: column;
}
.completed-drawer__head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 18px 20px; border-bottom: 1px solid var(--border-secondary); flex-shrink: 0;
}
.completed-drawer__head h3 { margin: 0; font-size: 16px; font-weight: 600; color: var(--text-primary); flex: 1; min-width: 0; }
.completed-drawer__close {
  width: 32px; height: 32px; border: none; background: transparent; color: #666;
  font-size: 20px; cursor: pointer; flex-shrink: 0;
}
.completed-drawer__close:hover { color: var(--color-primary); }
.completed-drawer__body { padding: 20px; overflow-y: auto; flex: 1; }
.completed-drawer__meta { margin-bottom: 12px; font-size: 14px; color: var(--text-secondary); }
.completed-drawer__desc {
  font-size: 14px; line-height: 1.6; color: var(--text-primary);
}
.completed-drawer__desc :deep(p) { margin: 0 0 0.6em 0; }
.completed-drawer__desc :deep(ul), .completed-drawer__desc :deep(ol) { margin: 0.6em 0; padding-left: 1.5em; }
.completed-drawer__desc :deep(code) { background: rgba(0,0,0,0.06); padding: 2px 6px; border-radius: 4px; }
.completed-drawer__empty { margin: 0; color: var(--text-muted); font-size: 14px; }
</style>
