<template>
  <section class="task-drawer__detail task-drawer__detail--collapse">
    <button type="button" class="task-drawer__detail-head task-drawer__detail-head--btn" @click="$emit('toggle-panel')" :aria-expanded="open">
      <h3 class="task-drawer__detail-title">子任务</h3>
      <span class="task-drawer__detail-count">({{ subTasksLength }})</span>
      <span class="task-drawer__detail-chevron" :class="{ 'task-drawer__detail-chevron--open': open }">
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"/></svg>
      </span>
    </button>
    <Transition name="collapse">
      <div v-show="open" class="task-drawer__detail-body">
        <ul class="subtask-list">
          <li v-for="(st, idx) in (task?.subTasks || [])" :key="st.id" class="subtask-item">
            <button type="button" class="subtask-item__name" :class="{ 'subtask-item__name--active': expandedId === st.id }" @click="$emit('toggle-detail', st.id)">
              <span class="subtask-item__dot" :class="'subtask-item__dot--' + (st.status || 'pending')" aria-hidden></span>
              <span class="subtask-item__index">{{ idx + 1 }}</span>
              <span class="subtask-item__title">{{ st.title }}</span>
              <span class="subtask-item__badge" :class="'subtask-item__badge--' + (st.status || 'pending')">{{ statusLabel(st.status) }}</span>
            </button>
            <Transition name="collapse">
              <div v-show="expandedId === st.id" class="subtask-detail">
                <div class="subtask-detail__row">
                  <span class="subtask-detail__label">描述</span>
                  <span class="subtask-detail__value">{{ st.desc || '—' }}</span>
                </div>
                <div class="subtask-detail__row">
                  <span class="subtask-detail__label">状态</span>
                  <span class="subtask-detail__value">{{ statusLabel(st.status) }}</span>
                </div>
              </div>
            </Transition>
          </li>
        </ul>
      </div>
    </Transition>
  </section>
</template>

<script setup>
defineProps({
  task: { type: Object, default: null },
  open: { type: Boolean, default: false },
  expandedId: { type: [String, Number], default: null },
  subTasksLength: { type: Number, default: 0 },
  statusLabel: { type: Function, default: (s) => s || '—' },
})
defineEmits(['toggle-panel', 'toggle-detail'])
</script>
