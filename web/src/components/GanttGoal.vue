<template>
  <div ref="ganttContainer" class="gantt-goal-container"></div>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount } from 'vue'
import gantt from 'dhtmlx-gantt'
import 'dhtmlx-gantt/codebase/dhtmlxgantt.css'

const props = defineProps({
  /** dhtmlx 格式：{ data: Task[], links: Link[] } */
  tasks: {
    type: Object,
    default: () => ({ data: [], links: [] }),
  },
})

const ganttContainer = ref(null)
let ganttInited = false
let resizeObserver = null

function initGantt() {
  if (!ganttContainer.value || ganttInited) return
  gantt.config.date_format = '%Y-%m-%d'
  gantt.config.date_grid = '%Y-%m-%d'
  gantt.config.root_id = '0'
  gantt.config.readonly = true
  gantt.config.show_chart = true
  gantt.config.show_grid = true
  gantt.config.autosize = true
  gantt.config.grid_size = 40
  gantt.config.columns = [
    { name: 'text', label: '项目 / 版本', width: 220, tree: true },
    { name: 'start_date', label: '开始', width: 90, align: 'center' },
    { name: 'end_date', label: '结束', width: 90, align: 'center' },
    { name: 'duration', label: '工期(天)', width: 72, align: 'center' },
    { name: 'progress', label: '进度', width: 70, align: 'center', template: (task) => Math.round((task.progress || 0) * 100) + '%' },
    { name: 'days_remaining', label: '距目标(天)', width: 92, align: 'center', template: (task) => (task.days_remaining != null ? (task.days_remaining === 0 ? '已达成' : task.days_remaining + ' 天') : '—') },
  ]
  gantt.templates.tooltip_text = (start, end, task) => {
    const progress = Math.round((task.progress || 0) * 100)
    const days = task.days_remaining != null ? (task.days_remaining === 0 ? '已达成' : `剩余 ${task.days_remaining} 天`) : '—'
    return `<b>${task.text}</b><br/>进度：${progress}%<br/>距目标：${days}<br/>${task.start_date ? gantt.templates.task_date(start) : ''} ${task.end_date ? '~ ' + gantt.templates.task_date(end) : ''}`
  }
  gantt.init(ganttContainer.value)
  ganttInited = true
}

function parseData() {
  if (!ganttInited || !props.tasks) return
  const { data = [], links = [] } = props.tasks
  if (data.length) {
    // 深拷贝后再传给 gantt.parse，避免 dhtmlx 修改传入对象导致 Vue 响应式递归更新
    const dataCopy = JSON.parse(JSON.stringify(data))
    const linksCopy = JSON.parse(JSON.stringify(links || []))
    gantt.parse({ data: dataCopy, links: linksCopy })
  } else {
    gantt.clear()
  }
}

watch(
  () => props.tasks,
  (val) => {
    if (val && ganttInited) parseData()
  },
  { deep: true }
)

function onResize() {
  if (ganttInited) gantt.render?.()
}

onMounted(() => {
  initGantt()
  parseData()
  window.addEventListener('resize', onResize)
  resizeObserver = new ResizeObserver(onResize)
  if (ganttContainer.value) resizeObserver.observe(ganttContainer.value)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  try {
    resizeObserver?.disconnect()
  } catch (_) {}
  resizeObserver = null
  if (ganttInited) {
    try {
      gantt.clear()
    } catch (_) {}
    // 不调用 gantt.destructor()：dhtmlx 单例在 destructor 后无法再次 init（tasksStore 等会变 undefined）
    ganttInited = false
  }
})
</script>

<style scoped>
.gantt-goal-container {
  width: 100%;
  min-height: 320px;
  height: 100%;
}
</style>

<style>
/* 使用平台主题色覆盖 dhtmlx-gantt 默认蓝，与平台蓝紫主色一致 */
.gantt-goal-container {
  --dhx-gantt-base-colors-primary: var(--color-primary);
  --dhx-gantt-base-colors-primary-hover: var(--color-primary);
  --dhx-gantt-base-colors-text-base: var(--text-primary);
  --dhx-gantt-base-colors-text-light: var(--text-secondary);
  --dhx-gantt-base-colors-border: var(--border-secondary);
  --dhx-gantt-base-colors-border-light: var(--border-secondary);
  --dhx-gantt-base-colors-background: var(--bg-card, var(--bg-secondary));
  --dhx-gantt-base-colors-background-alt: var(--bg-input, rgba(255, 255, 255, 0.06));
  --dhx-gantt-container-background: var(--bg-card, var(--bg-secondary));
  --dhx-gantt-container-color: var(--text-primary);
  --dhx-gantt-scale-background: var(--bg-secondary, rgba(20, 20, 30, 0.5));
  --dhx-gantt-scale-color: var(--text-secondary);
  --dhx-gantt-task-background: var(--color-primary);
  --dhx-gantt-task-progress-color: rgba(0, 0, 0, 0.2);
  --dhx-gantt-project-background: var(--color-success);
  --dhx-gantt-grid-body-background: transparent;
  --dhx-gantt-base-colors-icons: var(--text-muted);
}
.gantt-goal-container .gantt_container {
  font-family: var(--font-ui), sans-serif;
}
.gantt-goal-container .gantt_grid_head_cell {
  font-size: 12px;
  color: var(--text-secondary);
}
.gantt-goal-container .gantt_cell {
  font-size: 13px;
  color: var(--text-primary);
}
.gantt-goal-container .gantt_task_cell {
  border-color: var(--border-secondary);
}
.gantt-goal-container .gantt_task_line {
  border-radius: 4px;
  background: var(--color-primary) !important;
}
.gantt-goal-container .gantt_task_progress {
  border-radius: 4px;
}
.gantt-goal-container .gantt_task_line.gantt_project {
  background: var(--color-success) !important;
}
</style>
