<template>
  <Teleport to="body">
    <Transition name="drawer">
      <div v-if="visible" class="task-drawer-backdrop" @click.self="$emit('close')">
        <div class="task-drawer">
          <TaskDrawerHead :task="task" @close="$emit('close')" />

          <div class="task-drawer__body">
            <TaskDrawerSummary
              :task="task"
              :prompt-ref="promptRef"
              :status-label="statusLabel"
              :status-variant="statusVariant"
              :show-overview-extra="showSummaryCards"
              :show-donut-and-stage="showSummaryCards"
              :has-sub-tasks="hasSubTasks"
              :sub-tasks-length="subTasksLength"
              :donut-style="donutStyle"
              :sub-task-done="subTaskDone"
              :sub-task-running="subTaskRunning"
              :sub-task-pending="subTaskPending"
            />

            <TaskDrawerPlanned v-if="isDevPlanned" :task="task" :has-attachments="hasAttachments" />

            <TaskDrawerReview
              v-if="isDevReview"
              :task="task"
              :visible="visible"
              @save-sub-tasks="$emit('saveSubTasks', $event)"
              @start-execute="$emit('startExecute', $event)"
              @request-ai-refine="$emit('requestAiRefine', $event)"
              @request-ai-expand="$emit('requestAiExpand', $event)"
            />

            <TaskDrawerExecution v-if="isDevDoing || isDevDone" :task="task" :visible="visible" />

            <TaskDrawerSubTasks
              v-else-if="hasSubTasks && showSummaryCards"
              :task="task"
              :open="subTasksPanelOpen"
              :expanded-id="expandedSubTaskId"
              :sub-tasks-length="subTasksLength"
              :status-label="subTaskStatusLabel"
              @toggle-panel="toggleSubTasksPanel"
              @toggle-detail="toggleSubTaskDetail"
            />

            <TaskDrawerReport v-else-if="showSummaryCards" :task="task" :status-label="statusLabel" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { getPromptById } from '../api/prompt'
import { useTaskDrawerPhase } from '../composables/useTaskDrawerPhase'
import TaskDrawerHead from './task-drawer/TaskDrawerHead.vue'
import TaskDrawerSummary from './task-drawer/TaskDrawerSummary.vue'
import TaskDrawerPlanned from './task-drawer/TaskDrawerPlanned.vue'
import TaskDrawerReview from './task-drawer/TaskDrawerReview.vue'
import TaskDrawerExecution from './task-drawer/TaskDrawerExecution.vue'
import TaskDrawerSubTasks from './task-drawer/TaskDrawerSubTasks.vue'
import TaskDrawerReport from './task-drawer/TaskDrawerReport.vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  task: { type: Object, default: null },
  mode: { type: String, default: 'dev' },
})

defineEmits(['close', 'saveSubTasks', 'startExecute', 'requestAiRefine', 'requestAiExpand'])

const { isDevPlanned, isDevReview, isDevDoing, isDevDone, showSummaryCards } = useTaskDrawerPhase(props)

const promptRef = ref(null)
watch(
  () => props.task?.promptId,
  async (id) => {
    promptRef.value = null
    if (id) {
      try {
        promptRef.value = await getPromptById(id)
      } catch {
        promptRef.value = null
      }
    }
  },
  { immediate: true }
)

const STATUS_LABELS = { planned: '待思考', review: '待评审', doing: '执行中', done: '已完成' }
const STATUS_VARIANTS = { planned: 'muted', review: 'warning', doing: 'primary', done: 'success' }

const statusLabel = computed(() => STATUS_LABELS[props.task?.status] || props.task?.status || '—')
const statusVariant = computed(() => STATUS_VARIANTS[props.task?.status] || 'primary')

const hasAttachments = computed(() => Array.isArray(props.task?.attachments) && props.task.attachments.length > 0)

const subTasksList = computed(() => props.task?.subTasks || [])
const hasSubTasks = computed(() => subTasksList.value.length > 0)
const subTasksLength = computed(() => subTasksList.value.length)

const subTaskDone = computed(() => subTasksList.value.filter((s) => s.status === 'done').length)
const subTaskRunning = computed(() => subTasksList.value.filter((s) => s.status === 'doing' || s.status === 'running').length)
const subTaskPending = computed(() => subTasksList.value.filter((s) => s.status !== 'done' && s.status !== 'doing' && s.status !== 'running').length)

const donutStyle = computed(() => {
  const total = subTasksLength.value || 1
  const done = (subTaskDone.value / total) * 360
  const running = (subTaskRunning.value / total) * 360
  const pending = (subTaskPending.value / total) * 360
  return {
    background: `conic-gradient(
      var(--color-success) 0deg ${done}deg,
      var(--color-primary) ${done}deg ${done + running}deg,
      var(--text-muted) ${done + running}deg 360deg
    )`,
  }
})

const subTasksPanelOpen = ref(false)
const expandedSubTaskId = ref(null)

function toggleSubTasksPanel() {
  subTasksPanelOpen.value = !subTasksPanelOpen.value
}

function toggleSubTaskDetail(id) {
  expandedSubTaskId.value = expandedSubTaskId.value === id ? null : id
}

function subTaskStatusLabel(s) {
  return STATUS_LABELS[s] || s || '—'
}
</script>
