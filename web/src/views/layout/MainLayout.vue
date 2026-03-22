<template>
  <div class="layout">
    <aside class="sidebar" :class="{ 'sidebar--collapsed': sidebarCollapsed }">
      <div class="sidebar-header">
        <span class="sidebar-title">PlanFlow 工作台</span>
        <button
          type="button"
          class="sidebar-toggle"
          :aria-label="sidebarCollapsed ? '展开菜单' : '折叠菜单'"
          @click="toggleSidebar"
          v-html="sidebarToggleIcon"
        ></button>
      </div>
      <nav class="nav">
        <router-link to="/task-management" class="nav-item" :class="{ active: $route.path === '/task-management' || $route.path.startsWith('/tasks/') || $route.path.startsWith('/task-management/') }" title="任务管理">
          <span class="nav-item__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 11l3 3L22 4"/><path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/></svg>
          </span>
          <span class="nav-item__text">任务管理</span>
        </router-link>
        <router-link to="/report/project-hours" class="nav-item" :class="{ active: $route.path === '/report/project-hours' }" title="项目工时">
          <span class="nav-item__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 3v18h18"/><path d="M18 9v4"/><path d="M13 3v12"/><path d="M8 8v8"/></svg>
          </span>
          <span class="nav-item__text">项目工时</span>
        </router-link>
        <router-link to="/system" class="nav-item" active-class="active" title="系统管理">
          <span class="nav-item__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>
          </span>
          <span class="nav-item__text">系统管理</span>
        </router-link>
      </nav>
    </aside>
    <div class="main-wrap">
      <header class="header">
        <div class="header-placeholder"></div>
        <div class="header-right">
          <button type="button" class="header-icon-btn skin-switch" @click="toggleSkin" :title="skinLabel">
            <svg v-if="skin === 'advanced'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3c.132 0 .263 0 .393 0a7.5 7.5 0 0 0 7.92 12.446A9 9 0 1 1 12 3z"/></svg>
          </button>
          <span class="user-name">{{ user?.name || '用户' }}</span>
          <div class="avatar" @click="logout" title="点击退出">{{ (user?.name || '用')[0] }}</div>
        </div>
      </header>
      <main class="content">
        <router-view v-slot="{ Component }">
          <transition name="page" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getUser, clearAuth } from '../../utils/auth'

const router = useRouter()
const user = computed(() => getUser())

const theme = ref('') // '' = 跟随系统, 'light', 'dark'
const sidebarCollapsed = ref(false)
const skin = ref('advanced') // 'advanced' | 'vintage'

function applySkin(value) {
  if (value === 'vintage') {
    document.documentElement.setAttribute('data-skin', 'vintage')
  } else {
    document.documentElement.removeAttribute('data-skin')
  }
}

function toggleSkin() {
  skin.value = skin.value === 'advanced' ? 'vintage' : 'advanced'
  localStorage.setItem('skin', skin.value)
  applySkin(skin.value)
}

const skinLabel = computed(() => skin.value === 'advanced' ? '切换古董皮肤' : '切换高级皮肤')

onMounted(() => {
  const saved = localStorage.getItem('theme')
  if (saved === 'light' || saved === 'dark') {
    theme.value = saved
    document.documentElement.setAttribute('data-theme', saved)
  }
  const collapsed = localStorage.getItem('sidebarCollapsed')
  if (collapsed === 'true') sidebarCollapsed.value = true

  const savedSkin = localStorage.getItem('skin') || 'advanced'
  skin.value = savedSkin
  applySkin(savedSkin)
})

const sidebarToggleIcon = computed(() =>
  sidebarCollapsed.value
    ? '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 18l6-6-6-6"/></svg>'
    : '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M15 18l-6-6 6-6"/></svg>'
)

function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
  localStorage.setItem('sidebarCollapsed', String(sidebarCollapsed.value))
}

function logout() {
  clearAuth()
  router.push('/login')
}
</script>

<style scoped>
.layout {
  display: flex;
  height: 100vh;
  background: var(--bg-primary);
  font-family: var(--font-ui);
}

.sidebar {
  width: 232px;
  background: var(--bg-secondary);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-right: 1px solid var(--border-primary);
  display: flex;
  flex-direction: column;
  box-shadow: var(--shadow-card);
  transition: width 0.25s var(--ease-elastic);
  flex-shrink: 0;
}

.sidebar--collapsed {
  width: 64px;
  min-width: 64px;
  max-width: 64px;
}

.sidebar--collapsed .sidebar-title {
  opacity: 0;
  width: 0;
  min-width: 0;
  overflow: hidden;
  padding: 0;
  flex-shrink: 0;
}

.sidebar--collapsed .nav-item__text {
  position: absolute;
  width: 0;
  height: 0;
  overflow: hidden;
  opacity: 0;
  pointer-events: none;
}

.sidebar--collapsed .nav-item__short {
  display: none;
}

.sidebar-header {
  height: 60px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 18px;
  font-weight: 700;
  color: var(--text-primary);
  border-bottom: 1px solid var(--border-secondary);
  flex-shrink: 0;
}

.sidebar-title {
  white-space: nowrap;
  overflow: hidden;
  transition: opacity 0.2s, width 0.2s, padding 0.2s;
}

.sidebar-toggle {
  width: 22px;
  height: 22px;
  border-radius: var(--radius-input);
  border: none;
  background: var(--bg-input);
  color: var(--text-secondary);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: color var(--transition-fast), background var(--transition-fast), transform var(--transition-fast);
}

.sidebar-toggle:hover {
  color: var(--color-primary);
  background: rgba(77, 162, 158, 0.18);
}

.sidebar--collapsed .sidebar-header {
  justify-content: center;
  padding: 0 12px;
  min-width: 0;
}

.nav {
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.nav-item {
  padding: 12px 16px;
  color: var(--text-secondary);
  border-radius: var(--radius-button);
  transition: background var(--transition-fast), color var(--transition-fast), box-shadow var(--transition-fast);
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 12px;
  min-width: 0;
}

.sidebar--collapsed .nav-item {
  justify-content: center;
  padding: 10px 12px;
  min-width: 0;
}

.nav-item__icon {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0.85;
}

.nav-item__icon svg {
  width: 100%;
  height: 100%;
}

.nav-item:hover .nav-item__icon,
.nav-item.active .nav-item__icon {
  opacity: 1;
}

.nav-item.active .nav-item__icon {
  color: var(--color-primary);
}

.nav-item__short {
  opacity: 0;
  width: 0;
  overflow: hidden;
  padding: 0;
  font-weight: 600;
  transition: opacity 0.2s, width 0.2s, padding 0.2s;
}

.nav-item:hover {
  background: var(--bg-input);
  color: var(--text-primary);
}

.nav-item.active {
  background: linear-gradient(135deg, rgba(77, 162, 158, 0.2), rgba(61, 138, 134, 0.15));
  color: var(--color-primary);
  font-weight: 500;
  border: 1px solid var(--border-hover);
  box-shadow: 0 2px 12px rgba(77, 162, 158, 0.2);
}

.main-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.header {
  height: 60px;
  background: var(--bg-secondary);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--border-primary);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 28px;
  box-shadow: 0 1px 0 0 var(--border-secondary);
}

.header-placeholder {
  flex: 1;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-icon-btn {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-button);
  border: none;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: color var(--transition-fast), background var(--transition-fast);
  text-decoration: none;
}

.header-icon-btn:hover {
  color: var(--color-primary);
  background: rgba(77, 162, 158, 0.15);
}

.header-icon-btn svg {
  width: 20px;
  height: 20px;
}

.user-name {
  font-size: 14px;
  color: var(--text-secondary);
}

.avatar {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end));
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 14px;
  cursor: pointer;
  transition: transform var(--transition-fast), box-shadow var(--transition-fast);
}

.avatar:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-glow);
}

.content {
  flex: 1;
  overflow: auto;
  padding: 28px;
}

/* 弹性入场过渡 */
.page-enter-active {
  transition: opacity 0.3s ease, transform 0.35s var(--ease-elastic);
}
.page-leave-active {
  transition: opacity 0.2s ease;
}
.page-enter-from {
  opacity: 0;
  transform: translateY(8px);
}
.page-leave-to {
  opacity: 0;
}
</style>
