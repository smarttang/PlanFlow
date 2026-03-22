/**
 * RAG 知识库 API
 */
import { get, post } from './http'

/** 分页查询知识库条目 */
export function getEntryList(params) {
  return post('/v1/knowledge/list', params)
}

/** 搜索知识库 */
export function searchKnowledge(query, symbol, limit = 10) {
  const params = { query, limit }
  if (symbol) params.symbol = symbol
  return get('/v1/knowledge/search', params)
}

/** 构建知识库 */
export function buildKnowledge(weekLabel) {
  const params = weekLabel ? { weekLabel } : {}
  return post('/v1/knowledge/build', params)
}

/** 获取知识库统计 */
export function getKnowledgeStats() {
  return get('/v1/knowledge/stats')
}

/** 删除知识库条目 */
export function deleteKnowledgeEntry(id) {
  return post('/v1/knowledge/delete', { id })
}
