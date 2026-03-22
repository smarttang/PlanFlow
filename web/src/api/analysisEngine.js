/**
 * 分析引擎 API（与 server /api/v1/analysis-engines 对应）
 */
import { get, post, put, del } from './http'

export function getAnalysisEngines(params = {}) {
  return get('/api/v1/analysis-engines', params)
}

export function getAnalysisEngine(id) {
  return get(`/api/v1/analysis-engines/${id}`)
}

export function createAnalysisEngine(body) {
  return post('/api/v1/analysis-engines', body)
}

export function updateAnalysisEngine(id, body) {
  return put(`/api/v1/analysis-engines/${id}`, body)
}

export function deleteAnalysisEngine(id) {
  return del(`/api/v1/analysis-engines/${id}`)
}

/** Proxy 上报用（一般前端不直接调） */
export function reportAnalysisResult(body) {
  return post('/api/v1/analysis-engines/report', body)
}

/** 引擎编排 */
export function getOrchestration() {
  return get('/api/v1/analysis-engines/orchestration')
}

export function saveOrchestration(nodes, edges) {
  return put('/api/v1/analysis-engines/orchestration', { nodes, edges })
}
