<template>
  <section class="task-drawer__summary">
    <div class="summary-card summary-card--overview">
      <div class="summary-card__header">
        <h3 class="summary-card__title">任务概览</h3>
      </div>
      <div class="overview-fields">
        <div class="overview-field">
          <span class="overview-field__label">任务名称</span>
          <span class="overview-field__value overview-field__value--title">{{ task?.title || '—' }}</span>
        </div>
        <div class="overview-field overview-field--status">
          <span class="overview-field__label">状态</span>
          <span class="summary-card__badge" :class="'summary-card__badge--' + (statusVariant || 'primary')">{{ statusLabel || '—' }}</span>
        </div>
        <div class="overview-field">
          <span class="overview-field__label">任务类型</span>
          <span class="overview-field__value">开发型</span>
        </div>
        <div class="overview-field">
          <span class="overview-field__label">创建时间</span>
          <span class="overview-field__value overview-field__value--mono">{{ task?.createdAt || '—' }}</span>
        </div>
        <div class="overview-field">
          <span class="overview-field__label">引用的提示词</span>
          <span class="overview-field__value">{{ promptRef?.name || '—' }}</span>
        </div>
        <div class="overview-field">
          <span class="overview-field__label">最后处理时间</span>
          <span class="overview-field__value overview-field__value--mono">{{ task?.updatedAt || '—' }}</span>
        </div>
        <template v-if="showOverviewExtra">
          <div class="overview-field overview-field--full">
            <span class="overview-field__label">原始需求</span>
            <p class="overview-field__value overview-field__value--desc overview-field__value--desc-full">{{ task?.requirement || '—' }}</p>
          </div>
          <div class="overview-field overview-field--full">
            <span class="overview-field__label">当前处理的任务</span>
            <p class="overview-field__value overview-field__value--desc overview-field__value--desc-full">{{ task?.desc || '—' }}</p>
          </div>
        </template>
      </div>
    </div>
    <div v-if="showDonutAndStage" class="summary-card">
      <div class="summary-card__header">
        <h3 class="summary-card__title">子任务分析</h3>
      </div>
      <div v-if="hasSubTasks" class="summary-donut-wrap">
        <div class="summary-donut">
          <div class="summary-donut__ring" :style="donutStyle"></div>
          <div class="summary-donut__center">
            <span class="summary-donut__total">总数(个)</span>
            <span class="summary-donut__num">{{ subTasksLength }}</span>
          </div>
        </div>
        <div class="summary-donut-legend">
          <span><i class="dot dot--success"></i> 已结束 {{ subTaskDone }}</span>
          <span><i class="dot dot--primary"></i> 运行中 {{ subTaskRunning }}</span>
          <span><i class="dot dot--muted"></i> 待运行 {{ subTaskPending }}</span>
        </div>
      </div>
      <p v-else class="summary-card__empty">无子任务</p>
    </div>
    <div v-if="showDonutAndStage" class="summary-card">
      <div class="summary-card__header">
        <h3 class="summary-card__title">阶段</h3>
      </div>
      <div v-if="task?.progress != null" class="summary-progress">
        <div class="summary-progress__bar">
          <div class="summary-progress__fill" :style="{ width: task.progress + '%' }"></div>
        </div>
        <span class="summary-progress__text">{{ task.progress }}%</span>
      </div>
      <p v-else class="summary-card__desc">{{ task?.desc || '—' }}</p>
    </div>
  </section>
</template>

<script setup>
defineProps({
  task: { type: Object, default: null },
  promptRef: { type: Object, default: null },
  statusLabel: { type: String, default: '—' },
  statusVariant: { type: String, default: 'primary' },
  showOverviewExtra: { type: Boolean, default: true },
  showDonutAndStage: { type: Boolean, default: true },
  hasSubTasks: { type: Boolean, default: false },
  subTasksLength: { type: Number, default: 0 },
  donutStyle: { type: Object, default: () => ({}) },
  subTaskDone: { type: Number, default: 0 },
  subTaskRunning: { type: Number, default: 0 },
  subTaskPending: { type: Number, default: 0 },
})
</script>
