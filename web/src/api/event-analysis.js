/**
 * 事件分析 API
 */
import { get, post } from './http'

/** 分页查询分析记录 */
export function getAnalysisList(params) {
  return post('/v1/event-analyses/list', params)
}

/** 触发分析 */
export function triggerAnalysis(weekLabel, force = false) {
  return post(`/v1/event-analyses/trigger/${weekLabel}?force=${force}`)
}

/** 获取某品种的分析 */
export function getAnalysesBySymbol(symbol) {
  return get(`/v1/event-analyses/symbol/${symbol}`)
}

/** 同步分析结果 */
export function syncAnalyses() {
  return post('/v1/event-analyses/sync')
}
