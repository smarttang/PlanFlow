import { get, post, put, del } from './http'

/**
 * Agent 发现相关 API（与 server /api/v1/agents 对应）
 */

export function getAgents(params = {}) {
  return get('/api/v1/agents', params)
}

export function getAgent(agentId) {
  return get(`/api/v1/agents/${encodeURIComponent(agentId)}`)
}

export function createAgent(body) {
  return post('/api/v1/agents', body)
}

export function updateAgent(agentId, body) {
  return put(`/api/v1/agents/${encodeURIComponent(agentId)}`, body)
}

export function deleteAgent(agentId) {
  return del(`/api/v1/agents/${encodeURIComponent(agentId)}`)
}

export function getAgentHeartbeats(agentId, params = {}) {
  return get(`/api/v1/agents/${encodeURIComponent(agentId)}/heartbeats`, params)
}

export function getAgentSessions(agentId, params = {}) {
  return get(`/api/v1/agents/${encodeURIComponent(agentId)}/sessions`, params)
}

export function getAgentSessionTrace(agentId, sessionId, params = {}) {
  return get(`/api/v1/agents/${encodeURIComponent(agentId)}/sessions/${encodeURIComponent(sessionId)}/trace`, params)
}

export function getAgentSessionTraces(agentId, sessionId) {
  return get(`/api/v1/agents/${encodeURIComponent(agentId)}/sessions/${encodeURIComponent(sessionId)}/traces`)
}

export function getShadowAgents(params = {}) {
  return get('/api/v1/agents/shadow', params)
}

export function downloadShadowAgentSbom(assetId) {
  return `/api/v1/agents/shadow/${encodeURIComponent(assetId)}/sbom`
}

export default {
  getAgents,
  getAgent,
  createAgent,
  updateAgent,
  deleteAgent,
  getAgentHeartbeats,
  getAgentSessions,
  getAgentSessionTrace,
  getAgentSessionTraces,
  getShadowAgents,
  downloadShadowAgentSbom,
}
