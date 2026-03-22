import { get, post, put } from './http'

export function reportAssets(payload) {
  return post('/api/v1/aspm/report', payload)
}

export function getAssets(params = {}) {
  return get('/api/v1/aspm/assets', params)
}

export function getAssetScore(assetId) {
  return get(`/api/v1/aspm/assets/${encodeURIComponent(assetId)}/score`)
}

export function getAssetRelations(assetId) {
  return get(`/api/v1/aspm/assets/${encodeURIComponent(assetId)}/relations`)
}

export function getVulnerabilities() {
  return get('/api/v1/aspm/vulnerabilities')
}

export function getVulnerability(id) {
  return get(`/api/v1/aspm/vulnerabilities/${id}`)
}

export function getRiskSummary() {
  return get('/api/v1/aspm/risk/summary')
}

export function getTopologyGraphs() {
  return get('/api/v1/aspm/topology')
}

export function getRiskPaths() {
  return get('/api/v1/aspm/topology/risk-paths')
}

export function getIntentAnalysis() {
  return get('/api/v1/aspm/intent/analysis')
}

export function getIntentSummary() {
  return get('/api/v1/aspm/intent/summary')
}

export function getSecurityScores(params = {}) {
  return get('/api/v1/aspm/security/scores', params)
}

export function getScoreTrend(days = 7) {
  return get('/api/v1/aspm/security/scores/trend', { days })
}

export function createTask(payload) {
  return post('/api/v1/aspm/tasks', payload)
}

export function getModelReports(params = {}) {
  return get('/api/v1/aspm/model_dynamic_reports', params)
}

export function getTasks(params = {}) {
  return get('/api/v1/aspm/tasks/list', params)
}

export function getTaskDetail(id) {
  return get(`/api/v1/aspm/tasks/${id}`)
}

export function updateTaskStatus(id, status) {
  return put(`/api/v1/aspm/tasks/${id}/status`, { status })
}

export function getHealthPipeline(taskId) {
  return get(`/api/v1/aspm/health_tasks/${taskId}/pipeline`)
}

export function getExtractedConfigs(params = {}) {
  return get('/api/v1/aspm/extracted_configs', params)
}

export function getExtractedConfigStats() {
  return get('/api/v1/aspm/extracted_configs/stats')
}

export function getExtractedConfigsByAsset(assetId) {
  return get(`/api/v1/aspm/extracted_configs/asset/${encodeURIComponent(assetId)}`)
}

export default {
  reportAssets,
  getAssets,
  getAssetScore,
  getAssetRelations,
  getVulnerabilities,
  getVulnerability,
  getRiskSummary,
  getTopologyGraphs,
  getRiskPaths,
  getIntentAnalysis,
  getIntentSummary,
  getSecurityScores,
  getScoreTrend,
  createTask,
  getModelReports,
  getTasks,
  getTaskDetail,
  updateTaskStatus,
  getHealthPipeline,
  getExtractedConfigs,
  getExtractedConfigStats,
  getExtractedConfigsByAsset,
}
