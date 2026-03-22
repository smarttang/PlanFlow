<template>
  <div class="page completed-page">
    <div class="page-header">
      <h1 class="page-title">已完成</h1>
    </div>
    <div class="page-content">
      <div v-if="loading" class="loading">加载中...</div>
      <div v-else-if="list.length === 0" class="empty">暂无已完成任务</div>
      <ul v-else class="list">
        <li v-for="item in list" :key="item.id" class="list-item">
          <span class="item-title">{{ item.title }}</span>
          <span v-if="item.project_name" class="item-tag">{{ item.project_name }}</span>
          <span class="item-date">{{ formatDate(item.completed_at) }}</span>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import * as api from '../api/completed'

const list = ref([])
const loading = ref(false)

function formatDate(s) {
  if (!s) return ''
  const d = new Date(s)
  return d.toLocaleDateString('zh-CN')
}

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

onMounted(load)
</script>

<style scoped>
.completed-page { padding: 20px; }
.page-header { margin-bottom: 20px; }
.page-title { font-size: 20px; margin: 0; }
.list { list-style: none; padding: 0; margin: 0; }
.list-item { display: flex; align-items: center; gap: 12px; padding: 12px; border-bottom: 1px solid #eee; }
.item-title { flex: 1; }
.item-tag { font-size: 12px; color: #666; background: #f0f0f0; padding: 2px 8px; border-radius: 4px; }
.item-date { font-size: 12px; color: #999; }
</style>
