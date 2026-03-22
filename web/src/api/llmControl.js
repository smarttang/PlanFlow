/**
 * LLM 管控 API
 */
import { get, post, put, del } from './http'

export function getIpPolicy() {
  return get('/api/v1/llm-control/ip-policy')
}

export function saveIpPolicy(body) {
  return put('/api/v1/llm-control/ip-policy', body)
}

export function getIpWhitelist() {
  return get('/api/v1/llm-control/ip-whitelist')
}

export function getIpBlacklist() {
  return get('/api/v1/llm-control/ip-blacklist')
}

export function createIpWhitelist(body) {
  return post('/api/v1/llm-control/ip-whitelist', body)
}

export function createIpBlacklist(body) {
  return post('/api/v1/llm-control/ip-blacklist', body)
}

export function updateIpWhitelist(id, body) {
  return put(`/api/v1/llm-control/ip-whitelist/${id}`, body)
}

export function updateIpBlacklist(id, body) {
  return put(`/api/v1/llm-control/ip-blacklist/${id}`, body)
}

export function deleteIpWhitelist(id) {
  return del(`/api/v1/llm-control/ip-whitelist/${id}`)
}

export function deleteIpBlacklist(id) {
  return del(`/api/v1/llm-control/ip-blacklist/${id}`)
}

export function getUpstreamConfigList() {
  return get('/api/v1/llm-control/upstream-configs')
}

export function getUpstreamConfig(id) {
  return get(`/api/v1/llm-control/upstream-configs/${id}`)
}

export function createUpstreamConfig(body) {
  return post('/api/v1/llm-control/upstream-configs', body)
}

export function updateUpstreamConfig(id, body) {
  return put(`/api/v1/llm-control/upstream-configs/${id}`, body)
}

export function deleteUpstreamConfig(id) {
  return del(`/api/v1/llm-control/upstream-configs/${id}`)
}
