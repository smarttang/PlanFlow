/**
 * 集成中心 API（与 server /api/v1/integration/frameworks 对应）
 */
import { get } from './http'

/**
 * 获取智能体框架列表（分页、搜索）
 * @param {Object} params - { page, page_size, keyword }
 */
export function getIntegrationFrameworks(params = {}) {
  return get('/api/v1/integration/frameworks', params)
}
