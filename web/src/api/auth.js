import { get, post } from './http'

// 登录：对接 PlanFlow /api/v1/auth/login
export async function login(username, password) {
  if (!username?.trim()) throw new Error('请输入账号')
  if (!password) throw new Error('请输入密码')
  try {
    const res = await post('/api/v1/auth/login', { email: username.trim(), password })
    if (!res?.token) {
      throw new Error('账号或密码错误')
    }
    return res
  } catch (e) {
    throw new Error(e?.message || '账号或密码错误')
  }
}

export async function getPermissions() {
  return get('/api/v1/auth/permissions')
}

export async function getMenus() {
  return get('/api/v1/auth/menus')
}

// 登出：前端只需清理本地状态
export async function logout() {
  return {}
}
