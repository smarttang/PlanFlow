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
    <div class="summary-card planned-card">
      <div class="summary-card__header">
        <h3 class="summary-card__title">子任务评审</h3>
        <span class="planned-card__count">({{ editingSubTasks.length }})</span>
      </div>
      <p class="planned-notes-hint">评估并保留需要执行的子任务，移除不需要的项后点击保存。保存后可拖拽卡片到「执行中」或直接点击「开始执行」。</p>
      <ul class="planned-review-list">
        <li v-for="(st, idx) in editingSubTasks" :key="st.id" class="planned-review-item">
          <span class="planned-review-item__index">{{ idx + 1 }}</span>
          <span class="planned-review-item__title">{{ st.title }}</span>
          <button type="button" class="planned-review-item__remove" title="移除" @click="removeSubTask(idx)">移除</button>
        </li>
      </ul>
      <p v-if="!editingSubTasks.length" class="planned-review-empty">当前无子任务，保存后可将卡片拖至执行中。</p>
      <div class="planned-review-actions">
        <button type="button" class="review-btn review-btn--secondary" @click="saveSubTasks">保存</button>
        <button type="button" class="review-btn review-btn--primary" @click="startExecute">开始执行</button>
      </div>
    </div>
    <div class="summary-card planned-card planned-card--comment">
      <div class="summary-card__header">
        <h3 class="summary-card__title">给 AI 的批注</h3>
        <span class="planned-card__optional">选填</span>
      </div>
      <p class="planned-notes-hint">对子任务不满意时在此填写批注并提交，AI 将根据批注重新优化与拆解子任务。可上传材料、富文本（支持粘贴图片），使用 AI 辅助扩写后点击「让 AI 继续完善」提交，历史以时间线展示。</p>
      <div class="comment-tabs">
        <button type="button" class="comment-tab" :class="{ 'comment-tab--active': commentTab === 'write' }" @click="commentTab = 'write'">填写批注</button>
        <button type="button" class="comment-tab" :class="{ 'comment-tab--active': commentTab === 'history' }" @click="commentTab = 'history'">
          历史记录
          <span v-if="commentHistoryLength > 0" class="comment-tab__badge">{{ commentHistoryBadgeText }}</span>
        </button>
      </div>
      <div ref="commentTabViewportRef" class="comment-tab-viewport">
        <!-- 填写批注 -->
        <div v-show="commentTab === 'write'" class="comment-panel comment-panel--write">
          <div class="comment-attachments">
            <span class="comment-attachments__label">补充材料（可上传多个）</span>
            <input ref="commentFileInputRef" type="file" multiple class="comment-attachments__input" accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.md,.png,.jpg,.jpeg,.gif,.webp" @change="onCommentFilesSelected" />
            <ul v-if="reviewCommentAttachments.length" class="comment-attachments__list">
              <li v-for="(att, idx) in reviewCommentAttachments" :key="att.id" class="comment-attachment">
                <span class="comment-attachment__name" :title="att.name">{{ att.name }}</span>
                <span v-if="att.size != null" class="comment-attachment__size">{{ formatFileSize(att.size) }}</span>
                <a v-if="att.url" :href="att.url" target="_blank" rel="noopener" class="comment-attachment__link">下载</a>
                <button type="button" class="comment-attachment__remove" title="移除" @click="removeCommentAttachment(idx)">×</button>
              </li>
            </ul>
            <button type="button" class="comment-attachments__add" @click="triggerCommentFileInput"><span class="comment-attachments__add-icon">+</span> 添加附件</button>
            <p class="comment-attachments__tip">支持 PDF、Word、Excel、PPT、图片等，可多选；批注编辑器内可直接粘贴图片</p>
          </div>
          <div class="comment-editor-wrap">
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
              ref="commentEditorRef"
              class="comment-editor"
              contenteditable="true"
              data-placeholder="输入批注内容，支持粘贴图片、富文本…"
              @input="onCommentEditorInput"
              @paste="onCommentPaste"
            ></div>
          </div>
          <button type="button" class="review-btn review-btn--refine" @click="requestAiRefine">让 AI 继续完善</button>
        </div>
        <!-- 历史记录 Timeline -->
        <div v-show="commentTab === 'history'" class="comment-panel comment-panel--history">
          <div v-if="commentHistoryLength === 0" class="comment-history-empty">暂无批注记录，在「填写批注」中提交后会出现在这里。</div>
          <div v-else class="comment-timeline">
            <div v-for="(item, index) in commentHistoryListNewestFirst" :key="item.id" class="comment-timeline__item">
              <div class="comment-timeline__dot"></div>
              <div class="comment-timeline__line" v-if="index < commentHistoryListNewestFirst.length - 1"></div>
              <div class="comment-timeline__content">
                <div class="comment-timeline__time">{{ item.createdAt }}</div>
                <div class="comment-timeline__preview">{{ stripHtml(item.content || '').slice(0, 30) }}{{ stripHtml(item.content || '').length > 30 ? '…' : '' }}</div>
                <div v-if="item.attachments?.length" class="comment-timeline__files">附件 {{ item.attachments.length }} 个</div>
                <button type="button" class="comment-timeline__action" @click="openHistoryDetail(item)">点击查看详情</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
    <!-- AI 辅助扩写弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="showExpandModal" class="comment-add-attachment-backdrop" @click.self="showExpandModal = false">
          <div class="comment-add-attachment comment-expand-modal" @click.stop role="dialog" aria-modal="true" aria-labelledby="expand-modal-title">
            <h4 id="expand-modal-title">AI 辅助扩写</h4>
            <p class="comment-add-attachment__hint">下方为当前批注内容，点击「让 AI 扩写」后生成结果，采用并关闭会把内容写回编辑器，可继续修改或再次扩写。</p>
            <div class="comment-expand-modal__label">当前内容</div>
            <div class="comment-expand-modal__source" v-html="expandSourceContent || commentPlaceholderEmpty"></div>
            <div class="comment-expand-modal__label">扩写结果</div>
            <div class="comment-expand-modal__result" v-html="expandResult || commentPlaceholderResult"></div>
            <div class="comment-add-attachment__actions">
              <button type="button" class="review-btn review-btn--refine" :disabled="expandLoading" @click="requestExpand">{{ expandLoading ? '生成中…' : '让 AI 扩写' }}</button>
              <button type="button" class="review-btn review-btn--execute" :disabled="!expandResult" @click="applyExpandResult">采用并关闭</button>
              <button type="button" class="review-btn review-btn--primary" @click="showExpandModal = false">关闭</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
    <!-- 历史批注详情弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="historyDetailItem" class="comment-add-attachment-backdrop" @click.self="historyDetailItem = null">
          <div class="comment-history-detail-modal" @click.stop role="dialog" aria-modal="true" aria-labelledby="history-detail-title">
            <div class="comment-history-detail-modal__head">
              <h4 id="history-detail-title">批注详情</h4>
              <button type="button" class="comment-history-detail-modal__close" aria-label="关闭" @click="historyDetailItem = null">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
              </button>
            </div>
            <div class="comment-history-detail-modal__body">
              <div class="comment-history-detail-modal__time">{{ historyDetailItem?.createdAt }}</div>
              <section class="comment-history-detail-modal__section">
                <h5 class="comment-history-detail-modal__section-title">批注内容</h5>
                <div class="comment-history-detail-modal__content" v-html="historyDetailItem?.content || ''"></div>
              </section>
              <section v-if="historyDetailItem?.attachments?.length" class="comment-history-detail-modal__section">
                <h5 class="comment-history-detail-modal__section-title">附件列表</h5>
                <ul class="comment-history-detail-modal__files">
                  <li v-for="(a, i) in historyDetailItem.attachments" :key="i">
                    <a v-if="a.url" :href="a.url" target="_blank" rel="noopener">{{ a.name }}</a>
                    <span v-else>{{ a.name }}</span>
                  </li>
                </ul>
              </section>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script setup>
import { computed, ref, watch, nextTick } from 'vue'

const props = defineProps({
  task: { type: Object, default: null },
  visible: { type: Boolean, default: false },
})
const emit = defineEmits(['saveSubTasks', 'startExecute', 'requestAiRefine', 'requestAiExpand'])

const editingSubTasks = ref([])
watch(
  () => (props.visible && props.task?.status === 'review' ? props.task?.subTasks : null),
  (subTasks) => { editingSubTasks.value = Array.isArray(subTasks) ? subTasks.map((s) => ({ ...s })) : [] },
  { immediate: true }
)
watch(() => props.task?.id, () => { editingSubTasks.value = Array.isArray(props.task?.subTasks) ? props.task.subTasks.map((s) => ({ ...s })) : [] })

function removeSubTask(index) {
  editingSubTasks.value = editingSubTasks.value.filter((_, i) => i !== index)
}
function saveSubTasks() {
  if (!props.task?.id) return
  emit('saveSubTasks', { taskId: props.task.id, subTasks: [...editingSubTasks.value] })
}
function startExecute() {
  if (!props.task?.id) return
  emit('startExecute', props.task.id)
}

const commentTab = ref('write')
const commentTabViewportRef = ref(null)

watch(commentTab, (newTab, oldTab) => {
  if (newTab === 'write' && oldTab !== undefined) {
    nextTick(() => {
      commentTabViewportRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    })
  }
})
const commentEditorRef = ref(null)
const reviewCommentHtml = ref('')
const reviewCommentAttachments = ref([])
let attachmentId = 0
const commentFileInputRef = ref(null)
const showExpandModal = ref(false)
const expandSourceContent = ref('')
const expandResult = ref('')
const expandLoading = ref(false)
const historyDetailItem = ref(null)
const commentPlaceholderEmpty = '<span class="comment-expand-placeholder">(无内容)</span>'
const commentPlaceholderResult = '<span class="comment-expand-placeholder">(点击「让 AI 扩写」生成)</span>'

const commentHistoryList = computed(() => props.task?.reviewCommentHistory || [])
const commentHistoryListNewestFirst = computed(() => [...commentHistoryList.value].reverse())
const commentHistoryLength = computed(() => commentHistoryList.value.length)
const commentHistoryBadgeText = computed(() => (commentHistoryLength.value > 99 ? '99+' : String(commentHistoryLength.value)))

watch(
  () => (props.visible && props.task?.status === 'review' ? props.task?.id : null),
  () => {
    reviewCommentAttachments.value.forEach((a) => { if (a?.url?.startsWith('blob:')) URL.revokeObjectURL(a.url) })
    reviewCommentHtml.value = ''
    reviewCommentAttachments.value = []
    showExpandModal.value = false
    expandResult.value = ''
    if (commentEditorRef.value) commentEditorRef.value.innerHTML = ''
  }
)
watch(() => props.visible, (v) => { if (v && commentEditorRef.value && props.task?.status === 'review') commentEditorRef.value.innerHTML = reviewCommentHtml.value || '' })

function stripHtml(html) {
  if (!html) return ''
  const div = document.createElement('div')
  div.innerHTML = html
  return div.textContent || div.innerText || ''
}
function onCommentEditorInput() { if (commentEditorRef.value) reviewCommentHtml.value = commentEditorRef.value.innerHTML }
function execCmd(cmd, value = null) {
  commentEditorRef.value?.focus()
  document.execCommand(cmd, false, value)
}
function execCmdCreateLink() {
  commentEditorRef.value?.focus()
  const url = prompt('请输入链接地址', 'https://')
  if (url) document.execCommand('createLink', false, url)
}
function insertImage() {
  commentEditorRef.value?.focus()
  const url = prompt('请输入图片链接', 'https://')
  if (url) document.execCommand('insertImage', false, url)
}

function onCommentPaste(e) {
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
        if (dataUrl && commentEditorRef.value) {
          document.execCommand('insertImage', false, dataUrl)
          if (commentEditorRef.value) reviewCommentHtml.value = commentEditorRef.value.innerHTML
        }
      }
      reader.readAsDataURL(file)
      return
    }
  }
}

function openHistoryDetail(item) {
  historyDetailItem.value = item
}
function formatFileSize(bytes) {
  if (bytes == null || bytes === 0) return ''
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}
function triggerCommentFileInput() { commentFileInputRef.value?.click() }
function onCommentFilesSelected(e) {
  const files = e.target.files
  if (!files?.length) return
  for (let i = 0; i < files.length; i++) {
    const file = files[i]
    reviewCommentAttachments.value.push({ id: ++attachmentId, name: file.name, size: file.size, url: URL.createObjectURL(file), file })
  }
  e.target.value = ''
}
function removeCommentAttachment(index) {
  const att = reviewCommentAttachments.value[index]
  if (att?.url?.startsWith('blob:')) URL.revokeObjectURL(att.url)
  reviewCommentAttachments.value = reviewCommentAttachments.value.filter((_, i) => i !== index)
}
function openExpandModal() { expandSourceContent.value = reviewCommentHtml.value || commentEditorRef.value?.innerHTML || ''; expandResult.value = ''; showExpandModal.value = true }
function requestExpand() {
  expandLoading.value = true
  emit('requestAiExpand', { taskId: props.task?.id, content: expandSourceContent.value })
  setTimeout(() => {
    expandLoading.value = false
    expandResult.value = expandSourceContent.value ? expandSourceContent.value + '<p><em>（此处为模拟）</em></p>' : '<p><em>（请先输入内容）</em></p>'
  }, 600)
}
function applyExpandResult() {
  if (expandResult.value && commentEditorRef.value) { commentEditorRef.value.innerHTML = expandResult.value; reviewCommentHtml.value = expandResult.value }
  showExpandModal.value = false; expandSourceContent.value = ''; expandResult.value = ''
}
function requestAiRefine() {
  if (!props.task?.id) return
  emit('requestAiRefine', { taskId: props.task.id, comment: reviewCommentHtml.value || commentEditorRef.value?.innerHTML || '', attachments: [...reviewCommentAttachments.value] })
}
</script>
