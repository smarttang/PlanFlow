<template>
  <header class="task-drawer__head">
    <div class="task-drawer__title-wrap">
      <h2 class="task-drawer__title">{{ task?.title || '任务详情' }}</h2>
    </div>
    <div class="task-drawer__actions">
      <button type="button" class="task-drawer__btn" title="刷新" aria-label="刷新">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M23 4v6h-6M1 20v-6h6"/><path d="M3.51 9a9 9 0 0114.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0020.49 15"/></svg>
      </button>
      <button type="button" class="task-drawer__btn task-drawer__btn--close" title="关闭" aria-label="关闭" @click="$emit('close')">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
      </button>
    </div>
  </header>
</template>

<script setup>
defineProps({
  task: { type: Object, default: null },
})
defineEmits(['close'])
</script>
