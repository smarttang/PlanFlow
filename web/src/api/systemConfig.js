/**
 * 系统配置 API
 * 对接 GET/PUT /api/v1/system-config
 */

import { get, put } from './http'

/**
 * 获取所有系统配置
 * @returns {Promise<{items: Array<{key: string, value: string}>, encryptionConfigured: boolean}>}
 */
export async function getSystemConfig() {
  const res = await get('/api/v1/system-config')
  if (res && typeof res === 'object' && Array.isArray(res.items)) {
    return res
  }
  return { items: [], encryptionConfigured: false }
}

/**
 * 更新系统配置
 * @param {Array<{key: string, value: string}>} items
 * @returns {Promise<Array<{key: string, value: string}>>}
 */
export async function updateSystemConfig(items) {
  return put('/api/v1/system-config', { items })
}
