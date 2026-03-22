import { get, post, put, postForm } from './http'

export function getFingerprintDiscoveries(params = {}) {
  return get('/api/v1/asset-discovery/fingerprint/discoveries', params)
}

export function getCurrentFingerprintScanJob() {
  return get('/api/v1/asset-discovery/fingerprint/scan-jobs/current')
}

export function createFingerprintScanJob(body) {
  return post('/api/v1/asset-discovery/fingerprint/scan-jobs', body)
}

export function cancelFingerprintScanJob(id) {
  return post(`/api/v1/asset-discovery/fingerprint/scan-jobs/${id}/cancel`)
}

export function claimFingerprintDiscovery(id) {
  return post(`/api/v1/asset-discovery/fingerprint/discoveries/${id}/claim`)
}

export function startFingerprintDiscoveryClaim(id, { name, ip, file }) {
  const fd = new FormData()
  if (name) fd.append('name', name)
  if (ip) fd.append('ip', ip)
  if (file) fd.append('file', file)
  return postForm(`/api/v1/asset-discovery/fingerprint/discoveries/${id}/claim/start`, fd)
}

export function updateFingerprintScanJobStatus(id, status) {
  return put(`/api/v1/asset-discovery/fingerprint/scan-jobs/${id}/status`, { status })
}

export default {
  getFingerprintDiscoveries,
  getCurrentFingerprintScanJob,
  createFingerprintScanJob,
  cancelFingerprintScanJob,
  claimFingerprintDiscovery,
  startFingerprintDiscoveryClaim,
  updateFingerprintScanJobStatus,
}

