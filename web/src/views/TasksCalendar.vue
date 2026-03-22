<template>
  <div class="page tasks-calendar-page">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">日历视图</h1>
        <p class="page-subtitle">任务与日程一览</p>
      </div>
      <router-link to="/task-management" class="btn btn-outline">任务管理</router-link>
    </header>
    <div class="page-content">
      <FullCalendar ref="calendarRef" :options="calendarOptions" />
    </div>
    <!-- 延期复盘抽屉 -->
    <div v-if="overdueDrawer.show" class="overdue-drawer-mask" @click="closeOverdueDrawer">
      <div class="overdue-drawer" @click.stop>
        <h3>延期复盘 · {{ overdueDrawer.task?.title }}</h3>
        <div class="form-group">
          <label>复盘内容（延期原因、阻碍因素、经验教训）</label>
          <textarea
            v-model="overdueDrawer.review"
            rows="6"
            placeholder="请填写 Markdown 格式的复盘内容..."
            class="review-input"
          ></textarea>
        </div>
        <div class="drawer-actions">
          <button class="btn btn-putback" :disabled="overdueDrawer.loading" @click="submitOverdue('put_back')">
            放回期望池
          </button>
          <button class="btn btn-abandon" :disabled="overdueDrawer.loading" @click="submitOverdue('abandon')">
            直接放弃
          </button>
          <button class="btn btn-cancel" @click="closeOverdueDrawer">取消</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/daygrid'
import timeGridPlugin from '@fullcalendar/timegrid'
import interactionPlugin from '@fullcalendar/interaction'
import * as api from '../api/task'

const calendarRef = ref(null)
const overdueDrawer = reactive({
  show: false,
  task: null,
  review: '',
  loading: false,
})

function taskToEvent(t) {
  const start = t.plan_start_at ? new Date(t.plan_start_at) : new Date()
  const end = t.plan_end_at ? new Date(t.plan_end_at) : new Date(start.getTime() + 3600000)
  const now = new Date()
  const isCompleted = t.source === 'completed' || t.status === 2
  const isOverdue = !isCompleted && t.plan_end_at && new Date(t.plan_end_at) < now
  const classNames = []
  if (isOverdue) classNames.push('fc-event-overdue')
  if (isCompleted) classNames.push('fc-event-completed')
  return {
    id: String(t.id),
    title: (t.plan_start_at ? new Date(t.plan_start_at).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' }) + ' ' : '') + t.title,
    start,
    end,
    extendedProps: { task: t, isOverdue, isCompleted },
    classNames,
  }
}

const calendarOptions = ref({
  plugins: [dayGridPlugin, timeGridPlugin, interactionPlugin],
  initialView: 'dayGridMonth',
  headerToolbar: {
    left: 'prev,next',
    center: 'title',
    right: 'today timeGridDay,timeGridWeek,dayGridMonth',
  },
  buttonText: {
    today: '今天',
    day: '日',
    week: '周',
    month: '月',
  },
  locale: 'zh-cn',
  height: 'auto',
  contentHeight: 'calc(100vh - 200px)',
  events: (info, successCallback, failureCallback) => {
    api
      .listForCalendar(info.startStr.slice(0, 10), info.endStr.slice(0, 10))
      .then((res) => {
        const list = Array.isArray(res) ? res : res?.list || []
        successCallback(list.map(taskToEvent))
      })
      .catch(() => failureCallback())
  },
  eventClick: (arg) => {
    const task = arg.event.extendedProps.task
    if (arg.event.extendedProps.isOverdue) {
      overdueDrawer.show = true
      overdueDrawer.task = task
      overdueDrawer.review = ''
    }
  },
  dateClick: () => {},
})

function closeOverdueDrawer() {
  overdueDrawer.show = false
  overdueDrawer.task = null
  overdueDrawer.review = ''
}

async function submitOverdue(action) {
  if (!overdueDrawer.task) return
  overdueDrawer.loading = true
  try {
    await api.overdueReview(overdueDrawer.task.id, {
      review: overdueDrawer.review,
      action,
    })
    closeOverdueDrawer()
    calendarRef.value?.getApi()?.refetchEvents()
  } catch (e) {
    alert(e.message || '提交失败')
  } finally {
    overdueDrawer.loading = false
  }
}
</script>

<style>
.fc-event-overdue {
  background-color: #dc2626 !important;
  border-color: #b91c1c !important;
}
.fc-event-overdue::after {
  content: '延期';
  font-size: 10px;
  margin-left: 4px;
}
.fc-event-completed {
  background-color: #d1fae5 !important;
  border-color: #10b981 !important;
  opacity: 0.95;
}
.fc-event-completed::after {
  content: '✓';
  font-size: 10px;
  margin-left: 4px;
}
</style>

<style>
/* 日历白色背景，日/周/月视图文字颜色修复（避免继承主题导致文字变白） */
.tasks-calendar-page .fc {
  --fc-page-bg-color: #fff;
  --fc-neutral-bg-color: #fff;
  color: #374151;
}
.tasks-calendar-page .fc-scrollgrid,
.tasks-calendar-page .fc-scrollgrid-liquid,
.tasks-calendar-page .fc-daygrid-body,
.tasks-calendar-page .fc-timegrid-body,
.tasks-calendar-page .fc-timegrid-axis,
.tasks-calendar-page .fc-timegrid-slot,
.tasks-calendar-page .fc-timegrid-col {
  background: #fff !important;
  color: #374151 !important;
}
.tasks-calendar-page .fc-theme-standard td,
.tasks-calendar-page .fc-theme-standard th {
  border-color: #e5e7eb;
}
.tasks-calendar-page .fc-daygrid-day-frame {
  background: #fff !important;
  min-height: 120px;
  color: #374151 !important;
}
.tasks-calendar-page .fc-col-header-cell,
.tasks-calendar-page .fc-col-header-cell-cushion,
.tasks-calendar-page .fc-timegrid-slot-label,
.tasks-calendar-page .fc-timegrid-slot-label-cushion,
.tasks-calendar-page .fc-timegrid-axis,
.tasks-calendar-page .fc-timegrid-axis-frame {
  color: #374151 !important;
}
.tasks-calendar-page .fc-scrollgrid-sync-inner,
.tasks-calendar-page .fc-daygrid-day-number,
.tasks-calendar-page .fc-daygrid-day-top {
  color: #374151 !important;
}
.tasks-calendar-page .fc-event .fc-event-main {
  color: #1f2937;
}
.tasks-calendar-page .fc-event-title {
  color: #1f2937 !important;
}
.tasks-calendar-page .fc-event-title,
.tasks-calendar-page .fc-event-time {
  color: #1f2937 !important;
}
.tasks-calendar-page .fc-daygrid-event-dot,
.tasks-calendar-page .fc-list-event-dot {
  border-color: #1f2937 !important;
}
</style>

<style scoped>
.tasks-calendar-page {
  padding: 20px;
  background: #fff;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}
.page-header__left { flex: 1; }
.page-title { font-size: 20px; font-weight: 600; margin: 0 0 6px 0; color: var(--text-primary); }
.page-subtitle { font-size: 14px; color: var(--text-muted); margin: 0; }
.btn {
  padding: 8px 16px;
  border-radius: 6px;
  text-decoration: none;
  display: inline-block;
}
.btn-outline {
  border: 1px solid var(--color-primary);
  color: var(--color-primary);
}

.overdue-drawer-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.overdue-drawer {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  min-width: 400px;
  max-width: 90vw;
}
.overdue-drawer h3 {
  margin: 0 0 16px;
  font-size: 18px;
}
.form-group {
  margin-bottom: 16px;
}
.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
}
.review-input {
  width: 100%;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-family: inherit;
  resize: vertical;
}
.drawer-actions {
  display: flex;
  gap: 8px;
  margin-top: 16px;
}
.btn-putback { background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); color: #fff; border: none; padding: 8px 16px; border-radius: 6px; cursor: pointer; }
.btn-abandon { background: #dc2626; color: #fff; border: none; padding: 8px 16px; border-radius: 6px; cursor: pointer; }
.btn-cancel { background: #e5e7eb; color: #374151; border: none; padding: 8px 16px; border-radius: 6px; cursor: pointer; }
</style>
