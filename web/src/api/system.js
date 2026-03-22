/**
 * 系统管理：用户、角色、功能与数据权限（对接后端 API）
 */

import http, { get, post, put, del } from './http'

// ---------- 用户 ----------
export async function getUserList() {
  const list = await get('/api/v1/system/users')
  return Array.isArray(list) ? list : []
}

export async function createUser(payload) {
  return post('/api/v1/system/users', {
    username: payload?.username,
    email: payload?.email,
    password: payload?.password || 'Admin123',
    realName: payload?.realName,
    status: payload?.status ?? 'enabled',
    roleIds: payload?.roleIds ?? [],
  })
}

export async function updateUser(id, payload) {
  return put(`/api/v1/system/users/${id}`, {
    username: payload?.username,
    email: payload?.email,
    realName: payload?.realName,
    status: payload?.status,
    roleIds: payload?.roleIds,
  })
}

export async function updateUserPassword(id, password) {
  return put(`/api/v1/system/users/${id}/password`, { password })
}

export async function deleteUser(id) {
  return del(`/api/v1/system/users/${id}`)
}

export async function getUserRoles(id) {
  const res = await get(`/api/v1/system/users/${id}/roles`)
  return res?.roleIds ?? []
}

// ---------- 角色 ----------
export async function getRoleList() {
  const list = await get('/api/v1/system/roles')
  return Array.isArray(list) ? list : []
}

export async function createRole(payload) {
  return post('/api/v1/system/roles', payload)
}

export async function updateRole(id, payload) {
  return put(`/api/v1/system/roles/${id}`, payload)
}

export async function setRoleDefault(id) {
  return put(`/api/v1/system/roles/${id}/default`, {})
}

export async function deleteRole(id) {
  return del(`/api/v1/system/roles/${id}`)
}

export async function getRolePermissionTree(id) {
  return get(`/api/v1/system/roles/${id}/permissions`)
}

export async function saveRolePermissionTree(id, permissions) {
  return put(`/api/v1/system/roles/${id}/permissions`, { permissions })
}

// ---------- 功能与数据权限（统一权限表） ----------
export async function getPermissionList() {
  const list = await get('/api/v1/system/permissions')
  return Array.isArray(list) ? list : []
}

export async function getPermissionTree() {
  return get('/api/v1/system/permissions/tree')
}

export async function createPermission(payload) {
  return post('/api/v1/system/permissions', payload)
}

export async function updatePermission(id, payload) {
  return put(`/api/v1/system/permissions/${id}`, payload)
}

export async function deletePermission(id) {
  return del(`/api/v1/system/permissions/${id}`)
}
