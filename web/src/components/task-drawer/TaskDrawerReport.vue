<template>
  <section class="task-drawer__detail">
    <div class="task-drawer__detail-head">
      <h3 class="task-drawer__detail-title">报告明细</h3>
      <span class="task-drawer__detail-tab task-drawer__detail-tab--active">平铺展示</span>
    </div>
    <div class="task-drawer__detail-body">
      <div class="detail-row">
        <span class="detail-row__index">1</span>
        <span class="detail-row__tag detail-row__tag--info">任务</span>
        <span class="detail-row__desc">{{ task?.desc || task?.title }}</span>
        <span class="detail-row__status detail-row__status--done">{{ statusLabel }}</span>
      </div>
      <p class="task-drawer__empty">暂无更多步骤，执行引擎接入后可展示完整报告。</p>
    </div>
  </section>
</template>

<script setup>
defineProps({
  task: { type: Object, default: null },
  statusLabel: { type: String, default: '—' },
})
</script>
