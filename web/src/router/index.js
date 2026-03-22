import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from '../utils/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { guest: true },
  },
  {
    path: '/',
    component: () => import('../views/layout/MainLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', redirect: '/task-management' },
      { path: 'task-management', name: 'TaskManagement', component: () => import('../views/TaskManagement.vue'), meta: { title: '任务管理' } },
      { path: 'task-management/expectation/new', name: 'ExpectationNew', component: () => import('../views/ExpectationForm.vue'), meta: { title: '新建期望' } },
      { path: 'task-management/expectation/:id/edit', name: 'ExpectationEdit', component: () => import('../views/ExpectationForm.vue'), meta: { title: '编辑期望' } },
      { path: 'task-management/task/new', name: 'TaskNew', component: () => import('../views/TaskForm.vue'), meta: { title: '新建任务' } },
      { path: 'task-management/task/:id/edit', name: 'TaskEdit', component: () => import('../views/TaskForm.vue'), meta: { title: '编辑任务' } },
      { path: 'tasks/calendar', name: 'TasksCalendar', component: () => import('../views/TasksCalendar.vue'), meta: { title: '日历视图' } },
      { path: 'report/project-hours', name: 'ReportProjectHours', component: () => import('../views/ReportProjectHours.vue'), meta: { title: '项目工时' } },
      { path: 'system', name: 'System', component: () => import('../views/System.vue'), meta: { title: '系统管理' } },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, from, next) => {
  const token = getToken()
  if (to.meta.requiresAuth && !token) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
    return
  }
  if (to.meta.guest && token && to.name === 'Login') {
    next({ path: '/' })
    return
  }
  next()
})

export default router
