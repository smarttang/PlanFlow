/**
 * HTTP 请求封装
 * 统一管理 API 请求
 *
 * 优先使用环境变量中的后端地址（生产 / nginx 场景）；
 * 如果没有配置，并且当前端口是 5173（Vite 默认端口，包含 docker-compose 场景），
 * 自动回退到本机 8080 端口的后端服务。
 */

let runtimeBase = import.meta.env.VITE_API_BASE_URL || ''

if (!runtimeBase && typeof window !== 'undefined') {
  const port = window.location.port
  // 开发环境（Vite 5173/5174）：使用同源，由 Vite proxy 把 /api 转到后端 8080，避免直连 8080 导致 ERR_CONNECTION_RESET
  if (port === '5173' || port === '5174') {
    runtimeBase = ''
  }
}

const BASE_URL = runtimeBase

async function request(url, options = {}) {
  const token = localStorage.getItem('tt_admin_token')
  const headers = {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...options.headers,
  }

  const response = await fetch(`${BASE_URL}${url}`, {
    ...options,
    headers,
  })

  if (!response.ok) {
    throw new Error(`HTTP ${response.status}: ${response.statusText}`)
  }

  const data = await response.json()

  // 后端成功码为 200，兼容 20000；非成功时抛出
  const ok = data.code === undefined || data.code === 200 || data.code === 20000
  if (!ok) {
    throw new Error(data.message || data.msg || '请求失败')
  }

  return data.data !== undefined ? data.data : data
}

export function get(url, params = {}) {
  // 过滤掉 undefined/null/空字符串，避免变成 ?key=undefined 导致后端筛不到数据
  const cleaned = {}
  Object.entries(params || {}).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') {
      cleaned[key] = value
    }
  })
  const query = new URLSearchParams(cleaned).toString()
  const fullUrl = query ? `${url}?${query}` : url
  return request(fullUrl, { method: 'GET' })
}

export function post(url, body = {}) {
  return request(url, {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export function put(url, body = {}) {
  return request(url, {
    method: 'PUT',
    body: JSON.stringify(body),
  })
}

export function del(url) {
  return request(url, { method: 'DELETE' })
}

export async function postForm(url, formData) {
  const token = localStorage.getItem('tt_admin_token')
  const headers = {
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  }
  const response = await fetch(`${BASE_URL}${url}`, {
    method: 'POST',
    body: formData,
    headers,
  })
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}: ${response.statusText}`)
  }
  const data = await response.json()
  const ok = data.code === undefined || data.code === 200 || data.code === 20000
  if (!ok) {
    throw new Error(data.message || data.msg || '请求失败')
  }
  return data.data !== undefined ? data.data : data
}

export default { get, post, put, del, postForm }
