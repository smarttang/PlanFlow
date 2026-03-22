import { get } from './http'

export function projectHours(params = {}) {
  return get('/api/v1/report/project-hours', params)
}
