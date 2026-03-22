import { get, put } from './http'

export function getEvents(params) {
  return get('/api/v1/events', params)
}

export function getEventById(id) {
  return get(`/api/v1/events/${id}`)
}

export function updateEventStatus(id, status) {
  return put(`/api/v1/events/${id}/status`, { status })
}
