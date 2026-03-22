<template>
  <div class="page">
    <div class="page-header">
      <h1 class="page-title">交易品种管理</h1>
      <button class="btn btn-primary" @click="showAddModal = true">添加品种</button>
    </div>

    <div class="instruments-grid">
      <div
        v-for="ins in instruments"
        :key="ins.id"
        class="page-card instrument-card"
        :class="{ 'card-watched': ins.watched }"
      >
        <div class="ins-header">
          <div class="ins-symbol">{{ ins.symbol }}</div>
          <button
            class="watch-btn"
            :class="{ watched: ins.watched }"
            @click="handleToggleWatch(ins)"
            :title="ins.watched ? '取消关注' : '添加关注'"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="18" height="18">
              <path v-if="ins.watched" d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z" fill="currentColor"/>
              <path v-else d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"/>
            </svg>
          </button>
        </div>
        <div class="ins-name">{{ ins.nameCn }}</div>
        <div class="ins-meta">
          <span class="meta-item">
            <span class="meta-label">类别</span>
            <span class="meta-value">{{ getCategoryLabel(ins.category) }}</span>
          </span>
          <span class="meta-item">
            <span class="meta-label">基础货币</span>
            <span class="meta-value">{{ ins.baseCurrency }}</span>
          </span>
          <span class="meta-item">
            <span class="meta-label">报价货币</span>
            <span class="meta-value">{{ ins.quoteCurrency }}</span>
          </span>
        </div>
        <div class="ins-remark" v-if="ins.remark">{{ ins.remark }}</div>
        <div class="ins-actions">
          <button class="btn-sm" @click="editInstrument(ins)">编辑</button>
          <button class="btn-sm btn-danger" @click="handleDelete(ins)">删除</button>
        </div>
      </div>
    </div>

    <!-- 添加/编辑弹窗 -->
    <div v-if="showAddModal || showEditModal" class="modal-overlay" @click.self="closeModal">
      <div class="modal page-card">
        <h3 class="modal-title">{{ showEditModal ? '编辑品种' : '添加品种' }}</h3>
        <div class="form-group">
          <label>品种代码</label>
          <input v-model="form.symbol" placeholder="如 XAUUSD" :disabled="showEditModal" />
        </div>
        <div class="form-group">
          <label>中文名称</label>
          <input v-model="form.nameCn" placeholder="如 黄金/美元" />
        </div>
        <div class="form-group">
          <label>类别</label>
          <select v-model="form.category">
            <option value="forex">外汇</option>
            <option value="commodity">商品</option>
            <option value="index">指数</option>
          </select>
        </div>
        <div class="form-row">
          <div class="form-group">
            <label>基础货币</label>
            <input v-model="form.baseCurrency" placeholder="如 XAU" />
          </div>
          <div class="form-group">
            <label>报价货币</label>
            <input v-model="form.quoteCurrency" placeholder="如 USD" />
          </div>
        </div>
        <div class="form-group">
          <label>备注</label>
          <input v-model="form.remark" placeholder="可选备注" />
        </div>
        <div class="modal-actions">
          <button class="btn btn-outline" @click="closeModal">取消</button>
          <button class="btn btn-primary" @click="handleSave">保存</button>
        </div>
      </div>
    </div>

    <div v-if="message" class="toast" :class="messageType">{{ message }}</div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import {
  getAllInstruments, createInstrument, updateInstrument,
  deleteInstrument, toggleWatch
} from '../api/trading-instrument'

const instruments = ref([])
const showAddModal = ref(false)
const showEditModal = ref(false)
const message = ref('')
const messageType = ref('info')

const form = reactive({
  id: null,
  symbol: '',
  nameCn: '',
  category: 'forex',
  baseCurrency: '',
  quoteCurrency: '',
  remark: '',
})

onMounted(async () => {
  await loadInstruments()
})

async function loadInstruments() {
  try {
    instruments.value = await getAllInstruments()
  } catch {
    instruments.value = getDefaultInstruments()
  }
}

function getDefaultInstruments() {
  return [
    { id: 1, symbol: 'XAUUSD', nameCn: '黄金/美元', category: 'commodity', baseCurrency: 'XAU', quoteCurrency: 'USD', watched: 1, remark: '现货黄金' },
    { id: 2, symbol: 'EURUSD', nameCn: '欧元/美元', category: 'forex', baseCurrency: 'EUR', quoteCurrency: 'USD', watched: 1, remark: '' },
    { id: 3, symbol: 'GBPUSD', nameCn: '英镑/美元', category: 'forex', baseCurrency: 'GBP', quoteCurrency: 'USD', watched: 1, remark: '' },
    { id: 4, symbol: 'AUDUSD', nameCn: '澳元/美元', category: 'forex', baseCurrency: 'AUD', quoteCurrency: 'USD', watched: 1, remark: '' },
    { id: 5, symbol: 'NZDUSD', nameCn: '纽元/美元', category: 'forex', baseCurrency: 'NZD', quoteCurrency: 'USD', watched: 1, remark: '' },
  ]
}

function editInstrument(ins) {
  form.id = ins.id
  form.symbol = ins.symbol
  form.nameCn = ins.nameCn
  form.category = ins.category
  form.baseCurrency = ins.baseCurrency
  form.quoteCurrency = ins.quoteCurrency
  form.remark = ins.remark || ''
  showEditModal.value = true
}

function closeModal() {
  showAddModal.value = false
  showEditModal.value = false
  resetForm()
}

function resetForm() {
  form.id = null
  form.symbol = ''
  form.nameCn = ''
  form.category = 'forex'
  form.baseCurrency = ''
  form.quoteCurrency = ''
  form.remark = ''
}

async function handleSave() {
  try {
    if (showEditModal.value) {
      await updateInstrument({ ...form })
      showMessage('更新成功', 'success')
    } else {
      await createInstrument({ ...form, watched: 1 })
      showMessage('添加成功', 'success')
    }
    closeModal()
    await loadInstruments()
  } catch (e) {
    showMessage(e.message, 'error')
  }
}

async function handleDelete(ins) {
  if (!confirm(`确定删除 ${ins.symbol}？`)) return
  try {
    await deleteInstrument(ins.id)
    showMessage('删除成功', 'success')
    await loadInstruments()
  } catch (e) {
    showMessage(e.message, 'error')
  }
}

async function handleToggleWatch(ins) {
  try {
    await toggleWatch(ins.id)
    await loadInstruments()
  } catch (e) {
    showMessage(e.message, 'error')
  }
}

function getCategoryLabel(cat) {
  return { forex: '外汇', commodity: '商品', index: '指数' }[cat] || cat
}

function showMessage(msg, type = 'info') {
  message.value = msg
  messageType.value = type
  setTimeout(() => { message.value = '' }, 3000)
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}
.page-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }
.btn {
  padding: 8px 16px;
  border-radius: var(--radius-button);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  border: none;
  transition: all var(--transition-fast);
}
.btn-primary {
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  color: #fff;
}
.btn-primary:hover { transform: translateY(-1px); }
.btn-outline {
  background: var(--bg-input);
  color: var(--text-primary);
  border: 1px solid var(--border-primary);
}

.instruments-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}
.instrument-card {
  padding: 20px;
  transition: transform var(--transition-fast);
}
.instrument-card:hover { transform: translateY(-2px); }
.card-watched { border-left: 3px solid var(--color-primary); }
.ins-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.ins-symbol { font-size: 20px; font-weight: 700; color: var(--text-primary); }
.watch-btn {
  background: none;
  border: none;
  cursor: pointer;
  color: var(--text-muted);
  transition: color var(--transition-fast);
}
.watch-btn.watched { color: var(--color-warning); }
.watch-btn:hover { color: var(--color-primary); }
.ins-name { font-size: 14px; color: var(--text-secondary); margin-bottom: 12px; }
.ins-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
}
.meta-item { display: flex; flex-direction: column; gap: 2px; }
.meta-label { font-size: 11px; color: var(--text-muted); text-transform: uppercase; letter-spacing: 0.5px; }
.meta-value { font-size: 13px; color: var(--text-primary); font-weight: 500; }
.ins-remark { font-size: 12px; color: var(--text-muted); margin-bottom: 12px; }
.ins-actions { display: flex; gap: 8px; }
.btn-sm {
  padding: 4px 10px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 12px;
  transition: all var(--transition-fast);
}
.btn-sm:hover { border-color: var(--border-hover); color: var(--color-primary); }
.btn-danger:hover { border-color: var(--color-error); color: var(--color-error); }

.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.modal {
  width: 480px;
  max-width: 90vw;
  padding: 24px;
}
.modal-title { font-size: 18px; font-weight: 600; margin-bottom: 20px; color: var(--text-primary); }
.form-group {
  margin-bottom: 16px;
}
.form-group label {
  display: block;
  margin-bottom: 4px;
  font-size: 12px;
  color: var(--text-muted);
  font-weight: 600;
}
.form-group input, .form-group select {
  width: 100%;
  padding: 8px 12px;
  border-radius: var(--radius-input);
  border: 1px solid var(--border-primary);
  background: var(--bg-input);
  color: var(--text-primary);
  font-size: 14px;
  outline: none;
}
.form-group input:focus, .form-group select:focus { border-color: var(--border-hover); }
.form-row { display: flex; gap: 12px; }
.form-row .form-group { flex: 1; }
.modal-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 20px; }

.toast {
  position: fixed;
  bottom: 24px;
  right: 24px;
  padding: 12px 24px;
  border-radius: var(--radius-button);
  font-size: 14px;
  color: #fff;
  box-shadow: var(--shadow-notification);
  z-index: 1001;
  animation: enter-elastic 0.4s var(--ease-elastic) forwards;
}
.toast.success { background: var(--color-success); }
.toast.error { background: var(--color-error); }
.toast.info { background: var(--color-primary); }
</style>
