<template>
  <section class="task-drawer__planned">
    <div class="summary-card planned-card planned-card--requirement">
      <div class="summary-card__header">
        <h3 class="summary-card__title">需求说明</h3>
      </div>
      <div class="planned-requirement">
        <div class="planned-requirement__row">
          <span class="planned-requirement__label">原始需求</span>
          <p class="planned-requirement__text">{{ task?.requirement || '—' }}</p>
        </div>
        <div class="planned-requirement__row">
          <span class="planned-requirement__label">当前描述</span>
          <p class="planned-requirement__text">{{ task?.desc || '—' }}</p>
        </div>
      </div>
    </div>
    <div v-if="task?.parseResult" class="summary-card planned-card">
      <div class="summary-card__header">
        <h3 class="summary-card__title">解析内容</h3>
      </div>
      <p class="planned-parse-text">{{ task.parseResult }}</p>
    </div>
    <div v-if="hasAttachments" class="summary-card planned-card">
      <div class="summary-card__header">
        <h3 class="summary-card__title">附件</h3>
      </div>
      <ul class="planned-attachments">
        <li v-for="(att, idx) in (task?.attachments || [])" :key="idx" class="planned-attachment">
          <a :href="att.url" target="_blank" rel="noopener noreferrer" class="planned-attachment__link">{{ att.name || '下载' }}</a>
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup>
defineProps({
  task: { type: Object, default: null },
  hasAttachments: { type: Boolean, default: false },
})
</script>
