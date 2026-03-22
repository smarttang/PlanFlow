import { get } from './http'

export function getModelAssets(params = {}) {
  return get('/api/v1/asset-discovery/models', params)
}

export function getToolAssets(params = {}) {
  return get('/api/v1/asset-discovery/tools', params)
}

export function getMcpAssets(params = {}) {
  return get('/api/v1/asset-discovery/mcp', params)
}

export function getShadowAssets(params = {}) {
  return get('/api/v1/asset-discovery/shadow', params)
}

export function getActiveAssets(params = {}) {
  return get('/api/v1/asset-discovery/active', params)
}

export function getAssetStats() {
  return get('/api/v1/asset-discovery/stats')
}

export default {
  getModelAssets,
  getToolAssets,
  getMcpAssets,
  getShadowAssets,
  getActiveAssets,
  getAssetStats,
}
