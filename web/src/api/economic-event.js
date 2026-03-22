/**
 * 经济日历事件 API
 */
import { get, post } from './http'

/** 分页查询事件列表 */
export function getEventList(params) {
  return post('/v1/economic-events/list', params)
}

/** 获取事件详情 */
export function getEventDetail(id) {
  return get(`/v1/economic-events/${id}`)
}

/** 同步事件数据 */
export function syncEvents(weekLabel) {
  return post(`/v1/economic-events/sync/${weekLabel}`)
}

/** 执行完整流水线 */
export function runPipeline(force = false) {
  return post(`/v1/economic-events/pipeline?force=${force}`)
}

/** 获取周标签列表 */
export function getWeekLabels() {
  return get('/v1/economic-events/week-labels')
}
