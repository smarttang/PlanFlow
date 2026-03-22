/**
 * 风险评估 API
 */
import { get, post } from './http'

/** 分页查询风险评估记录 */
export function getAssessmentList(params) {
  return post('/v1/risk-assessments/list', params)
}

/** 触发风险评估 */
export function triggerAssessment(targetDate, symbols) {
  return post('/v1/risk-assessments/trigger', { targetDate, symbols })
}

/** 获取指定品种最新评估 */
export function getLatestAssessment(symbol) {
  return get(`/v1/risk-assessments/latest/${symbol}`)
}

/** 获取评估概览 */
export function getAssessmentOverview() {
  return get('/v1/risk-assessments/overview')
}
