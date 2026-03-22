<template>
  <div class="markdown-editor">
    <div class="markdown-editor__edit">
      <textarea
        :value="modelValue"
        class="markdown-editor__textarea"
        :placeholder="placeholder"
        :rows="rows"
        @input="$emit('update:modelValue', ($event.target || {}).value)"
      />
    </div>
    <div class="markdown-editor__preview">
      <div v-if="!modelValue?.trim()" class="markdown-editor__empty">支持 Markdown 格式，输入后在此预览</div>
      <div v-else class="markdown-editor__html" v-html="previewHtml"></div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { marked } from 'marked'

marked.setOptions({ gfm: true, breaks: true })

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '选填，支持 Markdown' },
  rows: { type: Number, default: 6 },
})

defineEmits(['update:modelValue'])

const previewHtml = computed(() => {
  const raw = props.modelValue || ''
  if (!raw.trim()) return ''
  try {
    return marked.parse(raw)
  } catch {
    return '<p class="markdown-editor__err">解析失败</p>'
  }
})
</script>

<style scoped>
.markdown-editor {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  min-height: 200px;
}
@media (max-width: 768px) {
  .markdown-editor { grid-template-columns: 1fr; }
}
.markdown-editor__edit { min-width: 0; }
.markdown-editor__textarea {
  width: 100%;
  min-height: 160px;
  padding: 10px 14px;
  font-size: 14px;
  font-family: inherit;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
  resize: vertical;
  box-sizing: border-box;
}
.markdown-editor__preview {
  min-height: 160px;
  padding: 10px 14px;
  font-size: 14px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
  overflow-y: auto;
}
.markdown-editor__empty {
  color: var(--text-muted);
  font-size: 13px;
}
.markdown-editor__html :deep(p) { margin: 0 0 0.6em 0; }
.markdown-editor__html :deep(p:last-child) { margin-bottom: 0; }
.markdown-editor__html :deep(ul), .markdown-editor__html :deep(ol) { margin: 0.6em 0; padding-left: 1.5em; }
.markdown-editor__html :deep(h1), .markdown-editor__html :deep(h2), .markdown-editor__html :deep(h3) { margin: 0.8em 0 0.4em 0; font-weight: 600; }
.markdown-editor__html :deep(code) { background: rgba(0,0,0,0.06); padding: 2px 6px; border-radius: 4px; font-size: 0.9em; }
.markdown-editor__html :deep(pre) { background: rgba(0,0,0,0.06); padding: 12px; border-radius: 6px; overflow-x: auto; }
.markdown-editor__html :deep(pre code) { padding: 0; background: none; }
.markdown-editor__err { color: var(--color-error, #dc2626); }
</style>
