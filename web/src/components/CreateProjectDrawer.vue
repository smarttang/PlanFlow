<template>
  <Teleport to="body">
    <Transition name="drawer">
      <div v-if="visible" class="create-project-drawer-backdrop" @click.self="$emit('close')">
        <div class="create-project-drawer">
          <header class="create-project-drawer__head">
            <h2 class="create-project-drawer__title">{{ initialProject ? '编辑项目' : '创建项目' }}</h2>
            <button type="button" class="create-project-drawer__close" aria-label="关闭" @click="$emit('close')">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
            </button>
          </header>
          <form class="create-project-drawer__body" @submit.prevent="onSubmit">
            <div class="summary-card">
              <div class="summary-card__header">
                <h3 class="summary-card__title">基本信息</h3>
              </div>
              <div class="create-project-drawer__card-body">
                <div class="create-project-drawer__row">
                  <label class="create-project-drawer__label">项目名称</label>
                  <input v-model="form.name" type="text" class="create-project-drawer__input" placeholder="如：智能体管控平台" required />
                </div>
                <div class="create-project-drawer__row">
                  <label class="create-project-drawer__label">项目级别</label>
                  <select v-model="form.levelId" class="create-project-drawer__select">
                    <option v-for="l in levels" :key="l.id" :value="l.id">{{ l.code }} {{ l.name }}</option>
                  </select>
                </div>
                <div class="create-project-drawer__row">
                  <label class="create-project-drawer__label">负责人</label>
                  <input v-model="form.owner" type="text" class="create-project-drawer__input" placeholder="如：张三" />
                </div>
              </div>
            </div>

            <div class="summary-card planned-card planned-card--comment create-project-drawer__intro-card">
              <div class="summary-card__header">
                <h3 class="summary-card__title">项目简单介绍</h3>
                <span class="planned-card__optional">选填</span>
              </div>
              <p class="planned-notes-hint">填写项目简介，方便了解项目；支持富文本与粘贴图片，可使用 AI 辅助扩写</p>
              <div class="create-project-drawer__card-inner create-project-drawer__card-inner--grow">
                <div class="comment-editor-wrap create-project-drawer__editor-wrap">
                  <div class="comment-toolbar" @mousedown.prevent>
                    <button type="button" class="comment-toolbar__btn" title="粗体" @click="execCmd('bold')"><b>B</b></button>
                    <button type="button" class="comment-toolbar__btn" title="斜体" @click="execCmd('italic')"><i>I</i></button>
                    <button type="button" class="comment-toolbar__btn" title="链接" @click="execCmdCreateLink">链接</button>
                    <button type="button" class="comment-toolbar__btn" title="无序列表" @click="execCmd('insertUnorderedList')">• 列表</button>
                    <button type="button" class="comment-toolbar__btn" title="有序列表" @click="execCmd('insertOrderedList')">1. 列表</button>
                    <button type="button" class="comment-toolbar__btn" title="插入图片" @click="insertImage">图片</button>
                    <button type="button" class="comment-toolbar__btn comment-toolbar__btn--ai" title="AI 辅助扩写" @click="openExpandModal">AI 辅助扩写</button>
                  </div>
                  <div
                    ref="editorRef"
                    class="comment-editor"
                    contenteditable="true"
                    data-placeholder="输入项目简介，支持粘贴图片、富文本…"
                    @input="onEditorInput"
                    @paste="onPaste"
                  ></div>
                </div>
              </div>
            </div>

            <div class="summary-card planned-card">
              <div class="summary-card__header">
                <h3 class="summary-card__title">项目文件</h3>
                <span class="planned-card__optional">选填</span>
              </div>
              <p class="planned-notes-hint">可上传多个文件，便于后续解析与看板构建</p>
              <div class="create-project-drawer__card-inner">
                <div class="comment-attachments">
                  <span class="comment-attachments__label">补充材料（可上传多个）</span>
                  <input ref="fileInputRef" type="file" multiple class="comment-attachments__input" accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.md,.png,.jpg,.jpeg,.gif,.webp" @change="onFilesSelected" />
                  <ul v-if="attachments.length" class="comment-attachments__list">
                    <li v-for="(att, idx) in attachments" :key="att.id" class="comment-attachment">
                      <span class="comment-attachment__name" :title="att.name">{{ att.name }}</span>
                      <span v-if="att.size != null" class="comment-attachment__size">{{ formatFileSize(att.size) }}</span>
                      <button type="button" class="comment-attachment__remove" title="移除" @click="removeAttachment(idx)">×</button>
                    </li>
                  </ul>
                  <button type="button" class="comment-attachments__add" @click="fileInputRef?.click()"><span class="comment-attachments__add-icon">+</span> 添加附件</button>
                  <p class="comment-attachments__tip">支持 PDF、Word、Excel、PPT、图片等，可多选</p>
                </div>
              </div>
            </div>
          </form>
          <div class="create-project-drawer__foot">
            <button type="button" class="create-project-drawer__btn create-project-drawer__btn--ghost" @click="$emit('close')">取消</button>
            <button type="button" class="create-project-drawer__btn create-project-drawer__btn--primary" :disabled="submitting" @click="onSubmit">
              {{ submitting ? (initialProject ? '保存中…' : '创建中…') : (initialProject ? '保存' : '创建') }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="showExpandModal" class="comment-add-attachment-backdrop" @click.self="showExpandModal = false">
          <div class="comment-add-attachment comment-expand-modal" @click.stop role="dialog" aria-modal="true" aria-labelledby="create-expand-modal-title">
            <h4 id="create-expand-modal-title">AI 辅助扩写</h4>
            <p class="comment-add-attachment__hint">下方为当前内容，点击「让 AI 扩写」后生成结果，采用并关闭会把内容写回编辑器。</p>
            <div class="comment-expand-modal__label">当前内容</div>
            <div class="comment-expand-modal__source" v-html="expandSourceContent || expandPlaceholderEmpty"></div>
            <div class="comment-expand-modal__label">扩写结果</div>
            <div class="comment-expand-modal__result" v-html="expandResult || expandPlaceholderResult"></div>
            <div class="comment-add-attachment__actions">
              <button type="button" class="review-btn review-btn--refine" :disabled="expandLoading" @click="requestExpand">{{ expandLoading ? '生成中…' : '让 AI 扩写' }}</button>
              <button type="button" class="review-btn review-btn--execute" :disabled="!expandResult" @click="applyExpandResult">采用并关闭</button>
              <button type="button" class="review-btn review-btn--primary" @click="showExpandModal = false">关闭</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </Teleport>
</template>

<script setup>
import { ref, watch, nextTick } from 'vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  levels: { type: Array, default: () => [] },
  /** 编辑时传入项目对象，创建时为 null */
  initialProject: { type: Object, default: null },
})

const emit = defineEmits(['close', 'submit'])

const form = ref({ name: '', levelId: '', owner: '' })
const introHtml = ref('')
const attachments = ref([])
let attachmentId = 0
const fileInputRef = ref(null)
const editorRef = ref(null)
const submitting = ref(false)
const showExpandModal = ref(false)
const expandSourceContent = ref('')
const expandResult = ref('')
const expandLoading = ref(false)
const expandPlaceholderEmpty = '<span class="comment-expand-placeholder">(无内容)</span>'
const expandPlaceholderResult = '<span class="comment-expand-placeholder">(点击「让 AI 扩写」生成)</span>'

watch(
  () => props.visible,
  (v) => {
    if (v) {
      const proj = props.initialProject
      if (proj) {
        form.value = {
          name: proj.name ?? '',
          levelId: proj.levelId ?? props.levels[0]?.id ?? '',
          owner: proj.owner ?? '',
        }
        introHtml.value = proj.description ?? ''
        attachments.value = (proj.uploadedFileNames || []).map((name, i) => ({ id: `existing-${i}`, name }))
      } else {
        form.value = { name: '', levelId: props.levels[0]?.id ?? '', owner: '' }
        introHtml.value = ''
        attachments.value = []
      }
      attachments.value.forEach((a) => { if (a?.url?.startsWith?.('blob:')) URL.revokeObjectURL(a.url) })
      if (!proj) attachments.value = []
      showExpandModal.value = false
      expandResult.value = ''
      nextTick(() => {
        if (editorRef.value) editorRef.value.innerHTML = introHtml.value || ''
      })
    }
  }
)

watch(
  () => (props.visible && props.levels?.length ? props.levels[0]?.id : null),
  (id) => { if (id && !form.value.levelId) form.value.levelId = id }
)

function formatFileSize(bytes) {
  if (bytes == null || bytes === 0) return ''
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

function onFilesSelected(e) {
  const files = e.target.files
  if (!files?.length) return
  for (let i = 0; i < files.length; i++) {
    const file = files[i]
    attachments.value.push({ id: ++attachmentId, name: file.name, size: file.size, url: URL.createObjectURL(file), file })
  }
  e.target.value = ''
}

function removeAttachment(index) {
  const att = attachments.value[index]
  if (att?.url?.startsWith?.('blob:')) URL.revokeObjectURL(att.url)
  attachments.value = attachments.value.filter((_, i) => i !== index)
}

function onEditorInput() {
  if (editorRef.value) introHtml.value = editorRef.value.innerHTML
}

function execCmd(cmd, value = null) {
  editorRef.value?.focus()
  document.execCommand(cmd, false, value)
}

function execCmdCreateLink() {
  editorRef.value?.focus()
  const url = prompt('请输入链接地址', 'https://')
  if (url) document.execCommand('createLink', false, url)
}

function insertImage() {
  editorRef.value?.focus()
  const url = prompt('请输入图片链接', 'https://')
  if (url) document.execCommand('insertImage', false, url)
}

function onPaste(e) {
  const items = e.clipboardData?.items
  if (!items) return
  for (let i = 0; i < items.length; i++) {
    if (items[i].type.indexOf('image') !== -1) {
      e.preventDefault()
      const file = items[i].getAsFile()
      if (!file) return
      const reader = new FileReader()
      reader.onload = (ev) => {
        const dataUrl = ev.target?.result
        if (dataUrl && editorRef.value) {
          document.execCommand('insertImage', false, dataUrl)
          if (editorRef.value) introHtml.value = editorRef.value.innerHTML
        }
      }
      reader.readAsDataURL(file)
      return
    }
  }
}

function openExpandModal() {
  expandSourceContent.value = introHtml.value || editorRef.value?.innerHTML || ''
  expandResult.value = ''
  showExpandModal.value = true
}

function requestExpand() {
  expandLoading.value = true
  setTimeout(() => {
    expandLoading.value = false
    expandResult.value = expandSourceContent.value ? expandSourceContent.value + '<p><em>（此处为模拟扩写）</em></p>' : '<p><em>（请先输入内容）</em></p>'
  }, 600)
}

function applyExpandResult() {
  if (expandResult.value && editorRef.value) {
    editorRef.value.innerHTML = expandResult.value
    introHtml.value = expandResult.value
  }
  showExpandModal.value = false
  expandSourceContent.value = ''
  expandResult.value = ''
}

async function onSubmit() {
  if (submitting.value) return
  const name = form.value.name?.trim()
  if (!name) return
  submitting.value = true
  try {
    const description = introHtml.value || editorRef.value?.innerHTML || ''
    const uploadedFileNames = attachments.value.map((a) => a.name || '')
    const payload = { name, levelId: form.value.levelId, owner: form.value.owner, description, uploadedFileNames }
    if (props.initialProject) payload.id = props.initialProject.id
    emit('submit', payload)
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.create-project-drawer-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.35);
  backdrop-filter: blur(4px);
  -webkit-backdrop-filter: blur(4px);
  z-index: 9999;
  display: flex;
  justify-content: flex-end;
}

.create-project-drawer {
  width: 480px;
  max-width: 95vw;
  height: 100%;
  background: var(--bg-card);
  border-left: 1px solid var(--border-primary);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-shadow: -8px 0 32px rgba(0, 0, 0, 0.12);
}

.create-project-drawer__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 20px;
  border-bottom: 1px solid var(--border-secondary);
  flex-shrink: 0;
}

.create-project-drawer__title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.create-project-drawer__close {
  width: 32px;
  height: 32px;
  border: none;
  background: var(--bg-input);
  color: var(--text-muted);
  border-radius: var(--radius-input);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: color 0.2s, background 0.2s;
}

.create-project-drawer__close:hover {
  color: var(--text-primary);
  background: rgba(77, 162, 158, 0.1);
}

.create-project-drawer__body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
}

.create-project-drawer__body > .summary-card {
  flex-shrink: 0;
}

.create-project-drawer__row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.create-project-drawer__label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
}

.create-project-drawer__input,
.create-project-drawer__select {
  width: 100%;
  padding: 10px 14px;
  font-size: 14px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
  transition: border-color 0.2s, box-shadow 0.2s;
}

.create-project-drawer__input:focus,
.create-project-drawer__select:focus {
  outline: none;
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(77, 162, 158, 0.2);
}

.create-project-drawer__card-body {
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.create-project-drawer__card-inner {
  padding: 0 18px 18px;
  min-width: 0;
}

/* 项目简单介绍卡片：占据剩余空间，撑满空白区域 */
.create-project-drawer__intro-card {
  flex: 1 1 auto;
  min-height: 280px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.create-project-drawer__intro-card .summary-card__header {
  flex-shrink: 0;
}

.create-project-drawer__intro-card .planned-notes-hint {
  flex-shrink: 0;
}

.create-project-drawer__card-inner--grow {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.create-project-drawer__editor-wrap {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 简介编辑器填满可用高度，内容多时内部滚动 */
.create-project-drawer__editor-wrap :deep(.comment-editor) {
  flex: 1;
  min-height: 120px;
  max-height: none;
  overflow-y: auto;
}

.create-project-drawer__foot {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 16px 20px 20px;
  border-top: 1px solid var(--border-secondary);
  flex-shrink: 0;
}

.create-project-drawer__btn {
  padding: 10px 20px;
  font-size: 14px;
  font-weight: 500;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: opacity 0.2s, background 0.2s, border-color 0.2s;
}

.create-project-drawer__btn--ghost {
  color: var(--text-secondary);
  background: var(--bg-input);
  border: 1px solid var(--border-primary);
}

.create-project-drawer__btn--ghost:hover {
  color: var(--text-primary);
  border-color: var(--border-hover);
  background: rgba(77, 162, 158, 0.06);
}

.create-project-drawer__btn--primary {
  color: #fff;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  border: none;
}

.create-project-drawer__btn--primary:hover:not(:disabled) {
  opacity: 0.92;
}

.create-project-drawer__btn--primary:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>

<style src="../styles/task-drawer.css"></style>

<style>
.drawer-enter-active,
.drawer-leave-active {
  transition: opacity 0.22s ease;
}
.drawer-enter-active .create-project-drawer,
.drawer-leave-active .create-project-drawer {
  transition: transform 0.28s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.drawer-enter-from,
.drawer-leave-to {
  opacity: 0;
}
.drawer-enter-from .create-project-drawer,
.drawer-leave-to .create-project-drawer {
  transform: translateX(100%);
}
</style>
