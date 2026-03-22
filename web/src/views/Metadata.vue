<template>
  <div class="page system-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">元数据配置</h1>
        <p class="page-subtitle">配置项目级别、项目类型等元数据，支持编码、名称与说明备注</p>
      </div>
    </header>

    <div class="system-tabs">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        class="system-tab"
        :class="{ 'system-tab--active': activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        {{ tab.label }}
      </button>
    </div>

    <!-- 项目级别 -->
    <section v-show="activeTab === 'levels'" class="system-panel page-card card-primary">
      <div class="system-panel__toolbar">
        <button type="button" class="btn-add" @click="openModal(null)">新增级别</button>
      </div>
      <div class="system-table-wrap">
        <table class="system-table">
          <thead>
            <tr>
              <th>编码</th>
              <th>名称</th>
              <th>说明备注</th>
              <th width="140">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in levels" :key="item.id">
              <td>{{ item.code }}</td>
              <td>{{ item.name }}</td>
              <td>{{ item.description || '—' }}</td>
              <td>
                <button type="button" class="btn-link" @click="openModal(item)">编辑</button>
                <button type="button" class="btn-link btn-link--danger" @click="removeLevel(item)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!levels.length" class="system-empty">暂无项目级别，点击「新增级别」添加</p>
    </section>

    <!-- 项目类型 -->
    <section v-show="activeTab === 'types'" class="system-panel page-card card-primary">
      <div class="system-panel__toolbar">
        <button type="button" class="btn-add" @click="openModal(null)">新增类型</button>
      </div>
      <div class="system-table-wrap">
        <table class="system-table">
          <thead>
            <tr>
              <th>编码</th>
              <th>名称</th>
              <th>说明备注</th>
              <th width="140">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in types" :key="item.id">
              <td>{{ item.code }}</td>
              <td>{{ item.name }}</td>
              <td>{{ item.description || '—' }}</td>
              <td>
                <button type="button" class="btn-link" @click="openModal(item)">编辑</button>
                <button type="button" class="btn-link btn-link--danger" @click="removeType(item)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!types.length" class="system-empty">暂无项目类型，点击「新增类型」添加</p>
    </section>

    <!-- 新增/编辑 弹层（与系统管理一致） -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="modalOpen" class="modal-backdrop" @click.self="closeModal">
          <div class="modal-panel">
            <div class="modal-header">
              <h3 class="modal-title">{{ editId ? '编辑' : '新增' }}{{ tabLabel }}</h3>
              <button type="button" class="modal-close" aria-label="关闭" @click="closeModal">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6L6 18M6 6l12 12"/></svg>
              </button>
            </div>
            <form class="modal-body" @submit.prevent="submitModal">
              <div class="form-row">
                <label class="form-label">编码</label>
                <input
                  v-model="form.code"
                  type="text"
                  class="form-input"
                  :placeholder="activeTab === 'levels' ? '如 P0、P1' : '如 feature、maintain'"
                  :readonly="!!editId"
                  required
                />
              </div>
              <div class="form-row">
                <label class="form-label">名称</label>
                <input v-model="form.name" type="text" class="form-input" placeholder="显示名称" required />
              </div>
              <div class="form-row">
                <label class="form-label">说明备注</label>
                <input v-model="form.description" type="text" class="form-input" placeholder="可选" />
              </div>
              <p v-if="modalError" class="modal-error">{{ modalError }}</p>
            </form>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="closeModal">取消</button>
              <button type="button" class="btn-primary" @click="submitModal" :disabled="saving">{{ saving ? '保存中…' : '保存' }}</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  getProjectLevels,
  getProjectTypes,
  createProjectLevel,
  updateProjectLevel,
  deleteProjectLevel,
  createProjectType,
  updateProjectType,
  deleteProjectType,
} from '../api/project'

const tabs = [
  { key: 'levels', label: '项目级别' },
  { key: 'types', label: '项目类型' },
]

const activeTab = ref('levels')
const levels = ref([])
const types = ref([])
const modalOpen = ref(false)
const editId = ref(null)
const saving = ref(false)
const modalError = ref('')
const form = ref({ code: '', name: '', description: '' })

const tabLabel = computed(() => {
  const t = tabs.find((x) => x.key === activeTab.value)
  return t ? t.label : ''
})

async function loadLevels() {
  levels.value = await getProjectLevels()
}

async function loadTypes() {
  types.value = await getProjectTypes()
}

async function loadAll() {
  await Promise.all([loadLevels(), loadTypes()])
}

function openModal(row) {
  editId.value = row?.id ?? null
  form.value = {
    code: row?.code ?? '',
    name: row?.name ?? '',
    description: row?.description ?? '',
  }
  modalError.value = ''
  modalOpen.value = true
}

function closeModal() {
  if (!saving.value) {
    modalOpen.value = false
    modalError.value = ''
  }
}

async function submitModal() {
  if (saving.value) return
  modalError.value = ''
  const code = (form.value.code ?? '').trim()
  const name = (form.value.name ?? '').trim()
  if (!code) {
    modalError.value = '请输入编码'
    return
  }
  if (!name) {
    modalError.value = '请输入名称'
    return
  }
  saving.value = true
  try {
    if (activeTab.value === 'levels') {
      if (editId.value) {
        await updateProjectLevel(editId.value, { code, name, description: form.value.description ?? '' })
      } else {
        await createProjectLevel({ code, name, description: form.value.description ?? '' })
      }
      await loadLevels()
    } else {
      if (editId.value) {
        await updateProjectType(editId.value, { code, name, description: form.value.description ?? '' })
      } else {
        await createProjectType({ code, name, description: form.value.description ?? '' })
      }
      await loadTypes()
    }
    modalOpen.value = false
    modalError.value = ''
  } catch (e) {
    modalError.value = e.message || '保存失败'
  } finally {
    saving.value = false
  }
}

function removeLevel(item) {
  if (!window.confirm(`确定删除级别「${item.code} ${item.name}」？`)) return
  deleteProjectLevel(item.id).then(loadLevels)
}

function removeType(item) {
  if (!window.confirm(`确定删除类型「${item.code} ${item.name}」？`)) return
  deleteProjectType(item.id).then(loadTypes)
}

onMounted(loadAll)
</script>

<style scoped>
.system-page {
  padding: 0;
  background: transparent;
}

.page-header {
  margin-bottom: 24px;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 6px 0;
}

.page-subtitle {
  font-size: 14px;
  color: var(--text-muted);
  margin: 0;
}

.system-tabs {
  display: flex;
  gap: 4px;
  margin-bottom: 24px;
  border-bottom: 1px solid var(--border-secondary);
}

.system-tab {
  padding: 12px 20px;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-secondary);
  background: transparent;
  border: none;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s;
}

.system-tab:hover {
  color: var(--text-primary);
}

.system-tab--active {
  color: var(--color-primary);
  border-bottom-color: var(--color-primary);
}

.system-panel {
  padding: 20px 24px;
}

.system-panel__toolbar {
  margin-bottom: 16px;
}

.btn-add {
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 500;
  color: #fff;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  border: none;
  border-radius: var(--radius-button);
  cursor: pointer;
}

.btn-add:hover {
  filter: brightness(1.05);
}

.system-table-wrap {
  overflow-x: auto;
}

.system-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.system-table th {
  text-align: left;
  padding: 10px 12px;
  font-weight: 600;
  color: var(--text-secondary);
  border-bottom: 1px solid var(--border-secondary);
}

.system-table td {
  padding: 12px;
  border-bottom: 1px solid var(--border-secondary);
  color: var(--text-primary);
}

.system-table tbody tr:last-child td {
  border-bottom: none;
}

.btn-link {
  padding: 0 8px;
  font-size: 13px;
  color: var(--color-primary);
  background: none;
  border: none;
  cursor: pointer;
  margin-right: 8px;
}

.btn-link:hover {
  text-decoration: underline;
}

.btn-link--danger {
  color: var(--color-error);
}

.system-empty {
  margin: 0;
  padding: 24px;
  text-align: center;
  font-size: 14px;
  color: var(--text-muted);
}

/* 弹层（与系统管理一致） */
.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 0.2s ease;
}

.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}

.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 9998;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.modal-panel {
  background: var(--bg-card);
  border-radius: 14px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
  border: 1px solid var(--border-secondary);
  max-width: 440px;
  width: 100%;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 20px;
  border-bottom: 1px solid var(--border-secondary);
}

.modal-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.modal-close {
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  padding: 0;
  cursor: pointer;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: color 0.2s, background 0.2s;
}

.modal-close:hover {
  color: var(--text-primary);
  background: var(--bg-input);
}

.modal-body {
  padding: 20px 20px 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.modal-body .form-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.modal-body .form-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
}

.modal-body .form-input {
  width: 100%;
  padding: 10px 14px;
  font-size: 14px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-input);
  background: var(--bg-input);
  color: var(--text-primary);
}

.modal-body .form-input:focus {
  outline: none;
  border-color: var(--color-primary);
}

.modal-body .form-input[readonly] {
  opacity: 0.85;
  cursor: not-allowed;
}

.modal-error {
  font-size: 13px;
  color: var(--color-error);
  margin: 0;
}

.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 20px;
  border-top: 1px solid var(--border-secondary);
}

.modal-foot .btn-ghost {
  padding: 10px 18px;
  font-size: 14px;
  color: var(--text-secondary);
  background: var(--bg-input);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s, background 0.2s;
}

.modal-foot .btn-ghost:hover {
  color: var(--text-primary);
  border-color: var(--border-hover);
  background: rgba(77, 162, 158, 0.06);
}

.modal-foot .btn-primary {
  padding: 10px 20px;
  font-size: 14px;
  font-weight: 500;
  color: #fff;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  border: none;
  border-radius: var(--radius-button);
  cursor: pointer;
  transition: opacity 0.2s;
}

.modal-foot .btn-primary:hover:not(:disabled) {
  opacity: 0.92;
}

.modal-foot .btn-primary:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}
</style>
