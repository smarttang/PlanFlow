<template>
  <div class="page expectations-page">
    <div class="page-header">
      <h1 class="page-title">期望清单</h1>
      <button class="btn btn-primary" @click="openFormModal(null)">新增</button>
    </div>
    <div class="page-content">
      <div v-if="loading" class="loading">加载中...</div>
      <div v-else-if="list.length === 0" class="empty">暂无期望项</div>
      <ul v-else class="list">
        <li v-for="item in list" :key="item.id" class="list-item">
          <span class="item-title">{{ item.title }}</span>
          <span v-if="item.project_name" class="item-tag">{{ item.project_name }}</span>
          <div class="item-actions">
            <button class="btn-sm" @click="openFormModal(item)">编辑</button>
            <button class="btn-sm" @click="toTask(item)">拉到任务</button>
            <button class="btn-sm danger" @click="removeItem(item)">删除</button>
          </div>
        </li>
      </ul>
    </div>

    <!-- 新增/编辑 弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="formModalOpen" class="modal-backdrop" @click.self="formModalOpen = false">
          <div class="modal-panel">
            <div class="modal-header">
              <h3 class="modal-title">{{ formEditId ? '编辑' : '新增' }}期望</h3>
              <button type="button" class="modal-close" aria-label="关闭" @click="formModalOpen = false">×</button>
            </div>
            <form class="modal-body" @submit.prevent="submitFormModal">
              <div class="form-row">
                <label class="form-label">标题</label>
                <input v-model="formData.title" type="text" class="form-input" placeholder="必填" required />
              </div>
              <div class="form-row">
                <label class="form-label">描述</label>
                <textarea v-model="formData.description" class="form-input form-textarea" placeholder="选填" rows="3"></textarea>
              </div>
              <div class="form-row">
                <label class="form-label">项目名</label>
                <input v-model="formData.project_name" type="text" class="form-input" placeholder="选填，用于工时统计" />
              </div>
            </form>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="formModalOpen = false">取消</button>
              <button type="button" class="btn-primary" @click="submitFormModal" :disabled="saving">{{ saving ? '保存中…' : '保存' }}</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import * as api from '../api/expectation'
import * as taskApi from '../api/task'

const list = ref([])
const loading = ref(false)
const formModalOpen = ref(false)
const formEditId = ref(null)
const saving = ref(false)
const formData = reactive({ title: '', description: '', project_name: '' })

async function load() {
  loading.value = true
  try {
    const res = await api.list({ page: 1, page_size: 50 })
    list.value = res?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function openFormModal(item) {
  formEditId.value = item?.id ?? null
  formData.title = item?.title ?? ''
  formData.description = item?.description ?? ''
  formData.project_name = item?.project_name ?? ''
  formModalOpen.value = true
}

async function submitFormModal() {
  if (saving.value) return
  saving.value = true
  try {
    if (formEditId.value) {
      await api.update(formEditId.value, {
        title: formData.title,
        description: formData.description,
        project_name: formData.project_name,
      })
    } else {
      await api.create({
        title: formData.title,
        description: formData.description,
        project_name: formData.project_name,
      })
    }
    formModalOpen.value = false
    await load()
  } catch (e) {
    alert(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function toTask(item) {
  try {
    await taskApi.create({
      expectation_id: item.id,
      title: item.title,
      description: item.description,
      project_name: item.project_name,
    })
    alert('已拉到执行任务')
    await load()
  } catch (e) {
    alert(e?.message || '操作失败')
  }
}

async function removeItem(item) {
  if (!confirm('确定删除？')) return
  try {
    await api.remove(item.id)
    await load()
  } catch (e) {
    alert(e?.message || '删除失败')
  }
}

onMounted(load)
</script>

<style scoped>
.expectations-page { padding: 20px; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.page-title { font-size: 20px; margin: 0; }
.btn { padding: 8px 16px; border-radius: 6px; border: none; cursor: pointer; }
.btn-primary { background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); color: #fff; }
.list { list-style: none; padding: 0; margin: 0; }
.list-item { display: flex; align-items: center; gap: 12px; padding: 12px; border-bottom: 1px solid var(--border-primary, #eee); }
.item-title { flex: 1; }
.item-tag { font-size: 12px; color: #666; background: #f0f0f0; padding: 2px 8px; border-radius: 4px; }
.item-actions { display: flex; gap: 8px; }
.btn-sm { padding: 4px 10px; font-size: 12px; border: 1px solid #ddd; background: #fff; border-radius: 4px; cursor: pointer; }
.btn-sm.danger { color: #dc2626; }

.modal-fade-enter-active, .modal-fade-leave-active { transition: opacity 0.2s ease; }
.modal-fade-enter-from, .modal-fade-leave-to { opacity: 0; }
.modal-backdrop { position: fixed; inset: 0; background: rgba(0,0,0,0.4); z-index: 9998; display: flex; align-items: center; justify-content: center; padding: 24px; }
.modal-panel { background: var(--bg-card, #fff); border-radius: 14px; box-shadow: 0 12px 40px rgba(0,0,0,0.15); max-width: 440px; width: 100%; overflow: hidden; }
.modal-header { display: flex; align-items: center; justify-content: space-between; padding: 18px 20px; border-bottom: 1px solid var(--border-secondary, #eee); }
.modal-title { margin: 0; font-size: 16px; font-weight: 600; }
.modal-close { width: 32px; height: 32px; border: none; background: transparent; color: #666; padding: 0; cursor: pointer; font-size: 20px; line-height: 1; }
.modal-body { padding: 20px; display: flex; flex-direction: column; gap: 16px; }
.modal-body .form-row { display: flex; flex-direction: column; gap: 6px; }
.modal-body .form-label { font-size: 13px; font-weight: 500; color: #555; }
.modal-body .form-input { width: 100%; padding: 10px 14px; font-size: 14px; border: 1px solid var(--border-primary, #ddd); border-radius: 8px; }
.modal-body .form-textarea { resize: vertical; min-height: 60px; }
.modal-foot { display: flex; justify-content: flex-end; gap: 12px; padding: 20px; border-top: 1px solid var(--border-secondary, #eee); }
.modal-foot .btn-ghost { padding: 10px 18px; font-size: 14px; color: #555; background: #f5f5f5; border: 1px solid #ddd; border-radius: 8px; cursor: pointer; }
.modal-foot .btn-primary { padding: 10px 20px; font-size: 14px; color: #fff; background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); border: none; border-radius: 8px; cursor: pointer; }
</style>
