/**
 * 交易品种管理 API
 */
import { get, post } from './http'

/** 获取所有品种 */
export function getAllInstruments() {
  return get('/v1/trading-instruments/list')
}

/** 获取关注的品种 */
export function getWatchedInstruments() {
  return get('/v1/trading-instruments/watched')
}

/** 创建品种 */
export function createInstrument(data) {
  return post('/v1/trading-instruments/create', data)
}

/** 更新品种 */
export function updateInstrument(data) {
  return post('/v1/trading-instruments/update', data)
}

/** 删除品种 */
export function deleteInstrument(id) {
  return post('/v1/trading-instruments/delete', { id })
}

/** 切换关注状态 */
export function toggleWatch(id) {
  return post(`/v1/trading-instruments/toggle-watch/${id}`)
}
