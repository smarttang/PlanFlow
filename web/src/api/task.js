import { get, post, put, del } from './http'

export function list(params = {}) {
  return get('/api/v1/tasks', params)
}

export function listForCalendar(start, end) {
  return get('/api/v1/tasks/calendar', { start, end })
}

export function create(body) {
  return post('/api/v1/tasks', body)
}

export function getById(id) {
  return get(`/api/v1/tasks/${id}`)
}

export function update(id, body) {
  return put(`/api/v1/tasks/${id}`, body)
}

export function remove(id) {
  return del(`/api/v1/tasks/${id}`)
}

export function complete(id) {
  return post(`/api/v1/tasks/${id}/complete`, {})
}

export function overdueReview(id, body) {
  return post(`/api/v1/tasks/${id}/overdue-review`, body)
}

// 子任务
export function listSubtasks(taskId) {
  return get(`/api/v1/tasks/${taskId}/subtasks`)
}

export function createSubtask(taskId, body) {
  return post(`/api/v1/tasks/${taskId}/subtasks`, body)
}

export function updateSubtask(taskId, subtaskId, body) {
  return put(`/api/v1/tasks/${taskId}/subtasks/${subtaskId}`, body)
}

export function removeSubtask(taskId, subtaskId) {
  return del(`/api/v1/tasks/${taskId}/subtasks/${subtaskId}`)
}
