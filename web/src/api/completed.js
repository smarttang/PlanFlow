import { get } from './http'

export function list(params = {}) {
  return get('/api/v1/completed', params)
}

export function getById(id) {
  return get(`/api/v1/completed/${id}`)
}
