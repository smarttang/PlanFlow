<template>
  <div class="page prompts-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">提示词中心</h1>
        <p class="page-subtitle">管理提示词模板，创建任务时可引用以初步过滤与修正需求</p>
      </div>
      <button type="button" class="btn-create" @click="openDrawer()">新建提示词</button>
    </header>

    <div class="prompts-grid">
      <div
        v-for="item in promptList"
        :key="item.id"
        class="prompt-card"
      >
        <div class="prompt-card__status">
          <label class="prompt-card__switch">
            <input
              type="checkbox"
              :checked="item.enabled"
              :disabled="statusTogglingId === item.id"
              class="prompt-card__switch-input"
              @change="toggleEnabled(item)"
            />
            <span class="prompt-card__switch-slider"></span>
          </label>
        </div>
        <h3 class="prompt-card__name">{{ item.name }}</h3>
        <p class="prompt-card__desc">{{ item.description || '—' }}</p>
        <p class="prompt-card__updated">更新于 {{ item.updatedAt }}</p>
        <div class="prompt-card__actions">
          <button type="button" class="prompt-card__btn" @click="openDrawer(item)">编辑</button>
          <button type="button" class="prompt-card__btn prompt-card__btn--danger" @click="confirmDelete(item)">删除</button>
        </div>
      </div>
    </div>

    <p v-if="!loading && !promptList.length" class="prompts-empty">暂无提示词，点击「新建提示词」创建</p>

    <!-- 新建/编辑提示词抽屉 -->
    <Teleport to="body">
      <Transition name="drawer">
        <div v-if="drawerVisible" class="prompts-drawer-backdrop" @click.self="closeDrawer">
          <div class="prompts-drawer">
            <div class="prompts-drawer__head">
              <h2 class="prompts-drawer__title">{{ editingId ? '编辑提示词' : '新建提示词' }}</h2>
              <button type="button" class="prompts-drawer__close" aria-label="关闭" @click="closeDrawer">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
              </button>
            </div>
            <form id="prompts-drawer-form" class="prompts-drawer__body" @submit.prevent="submitForm">
              <div class="form-row">
                <label class="form-label">名称</label>
                <input v-model="form.name" type="text" class="form-input" placeholder="如：需求澄清模板" required />
              </div>
              <div class="form-row">
                <label class="form-label">说明</label>
                <input v-model="form.description" type="text" class="form-input" placeholder="简要描述该提示词的用途" />
              </div>
              <div class="form-row">
                <label class="form-label">内容</label>
                <div class="prompt-md-editor">
                  <textarea
                    v-model="form.content"
                    class="prompt-md-editor__edit"
                    placeholder="输入提示词正文，支持 Markdown…"
                    spellcheck="false"
                  ></textarea>
                  <div class="prompt-md-editor__preview" v-html="previewHtml"></div>
                </div>
              </div>
            </form>
            <div class="prompts-drawer__foot">
              <button type="button" class="btn-ghost" @click="closeDrawer">取消</button>
              <button type="submit" form="prompts-drawer-form" class="btn-primary" :disabled="saving">
                {{ saving ? '保存中…' : '保存' }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- 删除确认 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="deleteTarget" class="prompts-modal-backdrop" @click.self="deleteTarget = null">
          <div class="prompts-modal">
            <h3 class="prompts-modal__title">确认删除</h3>
            <p class="prompts-modal__text">确定要删除提示词「{{ deleteTarget?.name }}」吗？删除后不可恢复。</p>
            <div class="prompts-modal__actions">
              <button type="button" class="btn-ghost" @click="deleteTarget = null">取消</button>
              <button type="button" class="btn-danger" :disabled="deleting" @click="doDelete">
                {{ deleting ? '删除中…' : '删除' }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { marked } from 'marked'
import { getPromptList, createPrompt, updatePrompt, deletePrompt } from '../api/prompt'

marked.setOptions({ gfm: true, breaks: true })

const loading = ref(true)
const promptList = ref([])
const drawerVisible = ref(false)
const editingId = ref(null)
const form = ref({
  name: '',
  description: '',
  content: '',
  enabled: true,
})
const saving = ref(false)
const deleteTarget = ref(null)
const deleting = ref(false)
const statusTogglingId = ref(null)

const previewHtml = computed(() => {
  const raw = form.value.content || ''
  if (!raw.trim()) return '<p class="prompt-preview__empty">左侧输入 Markdown 后即可在此预览。</p>'
  try {
    return marked.parse(raw)
  } catch {
    return '<p class="prompt-preview__empty">预览解析失败，请检查 Markdown 语法。</p>'
  }
})

async function loadList() {
  loading.value = true
  try {
    promptList.value = await getPromptList()
  } finally {
    loading.value = false
  }
}

function openDrawer(item = null) {
  editingId.value = item?.id ?? null
  form.value = {
    name: item?.name ?? '',
    description: item?.description ?? '',
    content: item?.content ?? '',
    enabled: item ? (item.enabled !== false) : false,
  }
  drawerVisible.value = true
}

function closeDrawer() {
  if (!saving.value) drawerVisible.value = false
}

async function submitForm() {
  if (saving.value) return
  saving.value = true
  try {
    if (editingId.value) {
      await updatePrompt(editingId.value, {
        name: form.value.name,
        description: form.value.description,
        content: form.value.content,
        enabled: form.value.enabled,
      })
    } else {
      await createPrompt({
        name: form.value.name,
        description: form.value.description,
        content: form.value.content,
        enabled: form.value.enabled,
      })
    }
    drawerVisible.value = false
    await loadList()
  } finally {
    saving.value = false
  }
}

function confirmDelete(item) {
  deleteTarget.value = item
}

async function toggleEnabled(item) {
  const next = !item.enabled
  statusTogglingId.value = item.id
  try {
    await updatePrompt(item.id, { enabled: next })
    item.enabled = next
  } catch {
    // 保持原状态，可后续加 toast
  } finally {
    statusTogglingId.value = null
  }
}

async function doDelete() {
  if (!deleteTarget.value?.id || deleting.value) return
  deleting.value = true
  try {
    await deletePrompt(deleteTarget.value.id)
    deleteTarget.value = null
    await loadList()
  } finally {
    deleting.value = false
  }
}

onMounted(() => loadList())
</script>

<style scoped>
.prompts-page {
  background: transparent;
  padding: 0;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.page-header__left {
  min-width: 0;
}

.page-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 6px 0;
}

.page-subtitle {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.45;
  margin: 0;
}

.btn-create {
  flex-shrink: 0;
  padding: 10px 20px;
  font-size: 14px;
  font-weight: 500;
  color: #fff;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  border: none;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: opacity 0.2s, box-shadow 0.2s;
}

.btn-create:hover {
  opacity: 0.92;
  box-shadow: 0 4px 14px rgba(77, 162, 158, 0.35);
}

.prompts-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.prompt-card {
  position: relative;
  padding: 20px;
  background: var(--bg-card);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-card);
  transition: border-color 0.2s, box-shadow 0.2s;
}

.prompt-card:hover {
  border-color: var(--border-hover);
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.08);
}

.prompt-card__status {
  position: absolute;
  top: 16px;
  right: 16px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.prompt-card__status-label {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
}

.prompt-card__switch {
  position: relative;
  display: inline-block;
  width: 40px;
  height: 22px;
  flex-shrink: 0;
}

.prompt-card__switch-input {
  opacity: 0;
  width: 0;
  height: 0;
}

.prompt-card__switch-slider {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background: var(--bg-input);
  border: 1px solid var(--border-primary);
  border-radius: 22px;
  transition: 0.2s;
}

.prompt-card__switch-slider::before {
  content: '';
  position: absolute;
  height: 16px;
  width: 16px;
  left: 2px;
  bottom: 2px;
  background: var(--text-muted);
  border-radius: 50%;
  transition: 0.2s;
}

.prompt-card__switch-input:checked + .prompt-card__switch-slider {
  background: rgba(16, 185, 129, 0.25);
  border-color: var(--color-success);
}

.prompt-card__switch-input:checked + .prompt-card__switch-slider::before {
  transform: translateX(18px);
  background: var(--color-success);
}

.prompt-card__switch-input:disabled + .prompt-card__switch-slider {
  opacity: 0.7;
  cursor: not-allowed;
}

.prompt-card__name {
  margin: 0 0 10px 0;
  padding-right: 52px;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  line-height: 1.35;
}

.prompt-card__desc {
  margin: 0 0 12px 0;
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.prompt-card__updated {
  margin: 0 0 14px 0;
  font-size: 12px;
  color: var(--text-muted);
  font-family: var(--font-code);
}

.prompt-card__actions {
  display: flex;
  gap: 10px;
}

.prompt-card__btn {
  padding: 8px 14px;
  font-size: 13px;
  color: var(--color-primary);
  background: rgba(77, 162, 158, 0.1);
  border: 1px solid rgba(77, 162, 158, 0.3);
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: background 0.2s, border-color 0.2s;
}

.prompt-card__btn:hover {
  background: rgba(77, 162, 158, 0.15);
  border-color: var(--color-primary);
}

.prompt-card__btn--danger {
  color: var(--color-error);
  background: rgba(239, 68, 68, 0.08);
  border-color: rgba(239, 68, 68, 0.25);
}

.prompt-card__btn--danger:hover {
  background: rgba(239, 68, 68, 0.12);
  border-color: var(--color-error);
}

.prompts-empty {
  margin: 0;
  padding: 48px 0;
  text-align: center;
  font-size: 14px;
  color: var(--text-muted);
}

/* 抽屉 */
.prompts-drawer-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.35);
  z-index: 9999;
  display: flex;
  justify-content: flex-end;
}

.prompts-drawer {
  width: 1080px;
  max-width: 95vw;
  height: 100%;
  background: var(--bg-card);
  border-left: 1px solid var(--border-primary);
  box-shadow: -8px 0 32px rgba(0, 0, 0, 0.12);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.prompts-drawer__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 20px 16px;
  border-bottom: 1px solid var(--border-secondary);
  flex-shrink: 0;
}

.prompts-drawer__title {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
  color: var(--text-primary);
}

.prompts-drawer__close {
  width: 36px;
  height: 36px;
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

.prompts-drawer__close:hover {
  color: var(--text-primary);
  background: rgba(77, 162, 158, 0.1);
}

.prompts-drawer__body {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

.prompts-drawer__body .form-row {
  margin-bottom: 18px;
}

.prompts-drawer__body .form-row:last-child {
  margin-bottom: 0;
}

.prompts-drawer__body .form-label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.prompts-drawer__body .form-input {
  width: 100%;
  padding: 10px 14px;
  font-size: 14px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
}

.prompts-drawer__body .form-input:focus {
  outline: none;
  border-color: var(--color-primary);
}

.form-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 8px;
}

.form-label-row .form-label {
  margin-bottom: 0;
}

/* Markdown 编辑器：左编辑 + 右预览，固定高度 */
.prompt-md-editor {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  height: 320px;
  min-width: 0;
}

.prompt-md-editor__edit {
  width: 100%;
  height: 100%;
  padding: 12px 14px;
  font-size: 14px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
  line-height: 1.6;
  resize: none;
  font-family: var(--font-code);
  box-sizing: border-box;
}

.prompt-md-editor__edit:focus {
  outline: none;
  border-color: var(--color-primary);
}

.prompt-md-editor__preview {
  height: 100%;
  overflow-y: auto;
  padding: 12px 14px;
  font-size: 14px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
  line-height: 1.6;
  box-sizing: border-box;
}

.prompt-md-editor__preview :deep(h1) { font-size: 1.35em; margin: 0 0 0.5em 0; font-weight: 600; }
.prompt-md-editor__preview :deep(h2) { font-size: 1.2em; margin: 1em 0 0.4em 0; font-weight: 600; }
.prompt-md-editor__preview :deep(h3) { font-size: 1.1em; margin: 0.8em 0 0.35em 0; font-weight: 600; }
.prompt-md-editor__preview :deep(p) { margin: 0 0 0.75em 0; }
.prompt-md-editor__preview :deep(p:last-child) { margin-bottom: 0; }
.prompt-md-editor__preview :deep(ul), .prompt-md-editor__preview :deep(ol) { margin: 0 0 0.75em 0; padding-left: 1.5em; }
.prompt-md-editor__preview :deep(li) { margin-bottom: 0.25em; }
.prompt-md-editor__preview :deep(code) { font-family: var(--font-code); font-size: 0.92em; padding: 0.15em 0.4em; border-radius: 4px; background: rgba(0,0,0,0.06); }
.prompt-md-editor__preview :deep(pre) { margin: 0 0 0.75em 0; padding: 12px; border-radius: var(--radius-input); background: rgba(0,0,0,0.06); overflow-x: auto; }
.prompt-md-editor__preview :deep(pre code) { padding: 0; background: none; }
.prompt-md-editor__preview :deep(blockquote) { margin: 0 0 0.75em 0; padding-left: 1em; border-left: 4px solid var(--border-hover); color: var(--text-secondary); }
.prompt-md-editor__preview :deep(hr) { border: none; border-top: 1px solid var(--border-secondary); margin: 1em 0; }
.prompt-md-editor__preview :deep(a) { color: var(--color-primary); text-decoration: none; }
.prompt-md-editor__preview :deep(a:hover) { text-decoration: underline; }

.prompt-preview__empty {
  color: var(--text-muted);
  font-style: italic;
  margin: 0;
}

.form-row--row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.form-row--row .form-label {
  margin-bottom: 0;
}

.form-switch {
  position: relative;
  display: inline-block;
  width: 44px;
  height: 24px;
}

.form-switch__input {
  opacity: 0;
  width: 0;
  height: 0;
}

.form-switch__slider {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background: var(--bg-input);
  border: 1px solid var(--border-primary);
  border-radius: 24px;
  transition: 0.2s;
}

.form-switch__slider::before {
  content: '';
  position: absolute;
  height: 18px;
  width: 18px;
  left: 2px;
  bottom: 2px;
  background: var(--text-muted);
  border-radius: 50%;
  transition: 0.2s;
}

.form-switch__input:checked + .form-switch__slider {
  background: rgba(77, 162, 158, 0.25);
  border-color: var(--color-primary);
}

.form-switch__input:checked + .form-switch__slider::before {
  transform: translateX(20px);
  background: var(--color-primary);
}

.prompts-drawer__foot {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 16px 20px 20px;
  border-top: 1px solid var(--border-secondary);
  flex-shrink: 0;
}

.prompts-drawer__foot .btn-ghost {
  padding: 10px 18px;
  font-size: 14px;
  color: var(--text-secondary);
  background: var(--bg-input);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-button);
  cursor: pointer;
}

.prompts-drawer__foot .btn-ghost:hover {
  color: var(--text-primary);
  border-color: var(--border-hover);
}

.prompts-drawer__foot .btn-primary {
  padding: 10px 20px;
  font-size: 14px;
  font-weight: 500;
  color: #fff;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  border: none;
  border-radius: var(--radius-button);
  cursor: pointer;
}

.prompts-drawer__foot .btn-primary:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.drawer-enter-active,
.drawer-leave-active {
  transition: opacity 0.22s ease;
}

.drawer-enter-active .prompts-drawer,
.drawer-leave-active .prompts-drawer {
  transition: transform 0.28s var(--ease-elastic);
}

.drawer-enter-from,
.drawer-leave-to {
  opacity: 0;
}

.drawer-enter-from .prompts-drawer,
.drawer-leave-to .prompts-drawer {
  transform: translateX(100%);
}

/* 删除确认弹层 */
.prompts-modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 10000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.prompts-modal {
  background: var(--bg-card);
  border-radius: var(--radius-card);
  padding: 24px;
  max-width: 400px;
  width: 100%;
  border: 1px solid var(--border-primary);
  box-shadow: var(--shadow-card);
}

.prompts-modal__title {
  margin: 0 0 12px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.prompts-modal__text {
  margin: 0 0 20px 0;
  font-size: 14px;
  color: var(--text-secondary);
  line-height: 1.5;
}

.prompts-modal__actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.btn-danger {
  padding: 10px 18px;
  font-size: 14px;
  font-weight: 500;
  color: #fff;
  background: var(--color-error);
  border: none;
  border-radius: var(--radius-button);
  cursor: pointer;
}

.btn-danger:hover:not(:disabled) {
  opacity: 0.9;
}

.btn-danger:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 0.2s ease;
}

.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}
</style>
