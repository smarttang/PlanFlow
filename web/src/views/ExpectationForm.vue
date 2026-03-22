<template>
  <div class="page expectation-form-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">{{ isEdit ? '编辑期望' : '新建期望' }}</h1>
        <p class="page-subtitle">期望清单 · 任务拆解</p>
      </div>
      <div class="page-header__right">
        <router-link to="/task-management" class="btn btn-outline">返回</router-link>
      </div>
    </header>

    <section class="form-section page-card card-primary">
      <form @submit.prevent="submit">
        <div class="form-grid">
          <div class="form-row">
            <label class="form-label">标题</label>
            <input v-model="form.title" type="text" class="form-input" placeholder="必填" required />
          </div>
          <div class="form-row">
            <label class="form-label">描述</label>
            <MarkdownEditor v-model="form.description" placeholder="选填，支持 Markdown" :rows="6" />
          </div>
          <div class="form-row">
            <label class="form-label">项目名</label>
            <input v-model="form.project_name" type="text" class="form-input" placeholder="选填" />
          </div>
          <div class="form-row form-row--cards">
            <label class="form-label">子任务</label>
            <div class="card-options">
              <label class="card-option" :class="{ active: !form.has_sub_tasks }">
                <input v-model="form.has_sub_tasks" type="radio" :value="false" />
                <span>无子任务</span>
              </label>
              <label class="card-option" :class="{ active: form.has_sub_tasks }">
                <input v-model="form.has_sub_tasks" type="radio" :value="true" />
                <span>有子任务</span>
              </label>
            </div>
          </div>
          <div v-if="form.has_sub_tasks" class="form-row form-row--subtasks">
            <label class="form-label">子任务列表（一行一条）</label>
            <div class="subtasks-list">
              <div v-for="(st, idx) in subTasks" :key="'es-' + idx" class="subtask-row">
                <span class="subtask-index">{{ idx + 1 }}</span>
                <input v-model="subTasks[idx]" type="text" class="form-input form-input-sm" placeholder="子任务标题" />
                <button type="button" class="btn-subtask-del" @click="removeSubTask(idx)" title="删除">×</button>
              </div>
              <div class="subtask-add">
                <input v-model="newSubTaskTitle" type="text" class="form-input form-input-sm" placeholder="添加子任务" @keydown.enter.prevent="addSubTask" />
                <button type="button" class="btn-subtask-add" @click="addSubTask">添加</button>
              </div>
            </div>
          </div>
        </div>
        <div class="form-actions">
          <router-link to="/task-management" class="btn btn-ghost">取消</router-link>
          <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? '保存中…' : '保存' }}</button>
        </div>
      </form>
    </section>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import MarkdownEditor from '../components/MarkdownEditor.vue'
import * as api from '../api/expectation'

const route = useRoute()
const router = useRouter()
const editId = computed(() => route.params.id ? Number(route.params.id) : null)
const isEdit = computed(() => !!editId.value)

const saving = ref(false)
const form = reactive({ title: '', description: '', project_name: '', has_sub_tasks: false })
const subTasks = ref([])
const newSubTaskTitle = ref('')

function addSubTask() {
  const title = newSubTaskTitle.value?.trim()
  if (!title) return
  subTasks.value = [...subTasks.value, title]
  newSubTaskTitle.value = ''
}

function removeSubTask(idx) {
  subTasks.value = subTasks.value.filter((_, i) => i !== idx)
}

async function load() {
  if (!editId.value) return
  try {
    const item = await api.getById(editId.value)
    form.title = item?.title ?? ''
    form.description = item?.description ?? ''
    form.project_name = item?.project_name ?? ''
    form.has_sub_tasks = (item?.sub_tasks?.length ?? 0) > 0
    subTasks.value = (item?.sub_tasks || []).map((s) => s.title)
  } catch (e) {
    console.error(e)
    alert('加载失败')
  }
}

async function submit() {
  if (saving.value) return
  saving.value = true
  try {
    const payload = {
      title: form.title,
      description: form.description,
      project_name: form.project_name,
      has_sub_tasks: form.has_sub_tasks,
      sub_task_titles: form.has_sub_tasks ? subTasks.value.filter((t) => t?.trim()) : [],
    }
    if (editId.value) {
      await api.update(editId.value, payload)
    } else {
      await api.create(payload)
    }
    router.push('/task-management')
  } catch (err) {
    alert(err?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.expectation-form-page { padding: 0; background: transparent; width: 100%; max-width: 100%; box-sizing: border-box; }
.page-header { margin-bottom: 24px; display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; flex-wrap: wrap; }
.page-header__left { flex: 1; min-width: 0; }
.page-title { font-size: 20px; font-weight: 600; margin: 0 0 6px 0; color: var(--text-primary); }
.page-subtitle { font-size: 14px; color: var(--text-muted); margin: 0; }
.page-header__right { display: flex; gap: 12px; align-items: center; }
.btn { padding: 8px 16px; border-radius: var(--radius-button); font-size: 14px; font-weight: 500; text-decoration: none; display: inline-flex; align-items: center; cursor: pointer; border: none; }
.btn-primary { background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); color: #fff; }
.btn-outline { border: 1px solid var(--color-primary); color: var(--color-primary); background: transparent; }
.btn-ghost { background: var(--bg-input); color: var(--text-secondary); border: 1px solid var(--border-primary); }

.form-section { padding: 24px; width: 100%; box-sizing: border-box; }
.form-grid { display: flex; flex-direction: column; gap: 20px; }
.form-row { display: flex; flex-direction: column; gap: 8px; }
.form-label { font-size: 13px; font-weight: 500; color: var(--text-secondary); }
.form-input { width: 100%; padding: 10px 14px; font-size: 14px; border: 1px solid var(--border-primary); border-radius: var(--radius-input); background: var(--bg-input); color: var(--text-primary); }
.form-textarea { resize: vertical; min-height: 80px; }
.form-row--cards .form-label { margin-bottom: 4px; }
.card-options { display: flex; gap: 12px; flex-wrap: wrap; }
.card-option { display: flex; align-items: center; gap: 8px; padding: 12px 20px; border: 1px solid var(--border-primary); border-radius: 8px; cursor: pointer; font-size: 14px; color: var(--text-secondary); transition: all 0.2s; }
.card-option:hover { border-color: var(--color-primary); color: var(--color-primary); }
.card-option.active { border-color: var(--color-primary); background: rgba(77, 162, 158, 0.08); color: var(--color-primary); }
.card-option input { display: none; }
.form-row--subtasks .form-label { margin-bottom: 8px; }
.subtasks-list { display: flex; flex-direction: column; gap: 8px; }
.subtask-row { display: flex; align-items: center; gap: 8px; padding: 6px 10px; background: var(--bg-input); border-radius: 6px; }
.subtask-index { font-size: 13px; color: var(--text-muted); min-width: 20px; }
.form-input-sm { flex: 1; }
.btn-subtask-del { width: 24px; height: 24px; border: none; background: transparent; color: #999; cursor: pointer; font-size: 18px; line-height: 1; padding: 0; }
.btn-subtask-del:hover { color: #dc2626; }
.subtask-add { display: flex; gap: 8px; }
.btn-subtask-add { padding: 8px 14px; font-size: 13px; color: var(--color-primary); background: transparent; border: 1px solid var(--color-primary); border-radius: 6px; cursor: pointer; white-space: nowrap; }
.btn-subtask-add:hover { background: rgba(77, 162, 158, 0.08); }
.form-actions { display: flex; justify-content: flex-end; gap: 12px; margin-top: 28px; padding-top: 24px; border-top: 1px solid var(--border-secondary); }
</style>
