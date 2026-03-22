import http, { get } from './http'

// 仪表盘统计
export function getDashboardStats() {
  return get('/api/v1/dashboard/stats')
}

// 风险等级分布（独立接口，供图表使用）
export function getRiskDistribution() {
  return get('/api/v1/dashboard/risk-distribution')
}

// 告警列表
export function getAlerts(params = {}) {
  return get('/api/v1/alerts', params)
}

// 审计日志
export function getAuditLogs(params = {}) {
  return get('/api/v1/audit/logs', params)
}

// 引擎统计
export function getEngineStats() {
  return get('/api/v1/engine/stats')
}

export default {
  getDashboardStats,
  getRiskDistribution,
  getAlerts,
  getAuditLogs,
  getEngineStats,
}

