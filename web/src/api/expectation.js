import { get, post, put, del } from './http'

export function list(params = {}) {
  return get('/api/v1/expectations', params)
}

export function create(body) {
  return post('/api/v1/expectations', body)
}

export function getById(id) {
  return get(`/api/v1/expectations/${id}`)
}

export function update(id, body) {
  return put(`/api/v1/expectations/${id}`, body)
}

export function remove(id) {
  return del(`/api/v1/expectations/${id}`)
}
