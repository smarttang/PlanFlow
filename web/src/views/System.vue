<template>
  <div class="page system-page animate-enter">
    <header class="page-header">
      <div class="page-header__left">
        <h1 class="page-title">系统管理</h1>
        <p class="page-subtitle">用户、角色、功能与数据权限</p>
      </div>
    </header>

    <p v-if="loadError" class="system-error">{{ loadError }}</p>
    <div class="system-tabs">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        class="system-tab"
        :class="{ 'system-tab--active': activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        {{ tab.label }}
      </button>
    </div>

    <!-- 用户 -->
    <section v-show="activeTab === 'users'" class="system-panel page-card card-primary">
      <div class="system-panel__toolbar">
        <button type="button" class="btn-add" @click="openUserModal(null)">新增用户</button>
      </div>
      <div class="system-table-wrap">
        <table class="system-table">
          <thead>
            <tr>
              <th>用户名</th>
              <th>邮箱</th>
              <th>姓名</th>
              <th>角色</th>
              <th>状态</th>
              <th>创建/更新</th>
              <th width="200">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in userList" :key="u.id">
              <td>{{ u.username }}</td>
              <td>{{ u.email || '—' }}</td>
              <td>{{ u.realName || '—' }}</td>
              <td>{{ roleNames(u.roleIds) }}</td>
              <td>{{ u.status === 'enabled' ? '启用' : '禁用' }}</td>
              <td class="text-muted">{{ formatTime(u.createdAt) }} / {{ formatTime(u.updatedAt) }}</td>
              <td>
                <button type="button" class="btn-link" @click="openUserModal(u)">编辑</button>
                <button type="button" class="btn-link" @click="openPasswordModal(u)">改密</button>
                <button type="button" class="btn-link btn-link--danger" @click="removeUser(u)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!userList.length" class="system-empty">暂无用户</p>
    </section>

    <!-- 角色 -->
    <section v-show="activeTab === 'roles'" class="system-panel page-card card-primary">
      <div class="system-panel__toolbar">
        <button type="button" class="btn-add" @click="openRoleModal(null)">新增角色</button>
      </div>
      <div class="system-table-wrap">
        <table class="system-table">
          <thead>
            <tr>
              <th>名称</th>
              <th>描述</th>
              <th>默认角色</th>
              <th width="200">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in roleList" :key="r.id">
              <td>{{ r.name }}</td>
              <td>{{ r.description || '—' }}</td>
              <td>
                <label class="switch-wrap">
                  <input type="checkbox" :checked="r.isDefault" @change="toggleRoleDefault(r)" />
                  <span class="switch-slider"></span>
                </label>
              </td>
              <td>
                <button type="button" class="btn-link" @click="openRoleModal(r)">编辑</button>
                <button type="button" class="btn-link" @click="openPermTreeModal(r)">配置权限</button>
                <button type="button" class="btn-link btn-link--danger" @click="removeRole(r)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!roleList.length" class="system-empty">暂无角色</p>
    </section>

    <!-- 系统设置 -->
    <section v-show="activeTab === 'settings'" class="system-panel page-card card-primary">
      <div class="settings-form-wrap">
        <p class="settings-hint">
          加密密钥：{{ encryptionConfigured ? '已配置（环境变量 CONFIG_ENCRYPTION_KEY）' : '未配置，敏感项将明文存储' }}
        </p>
        <div class="settings-section">
          <h4 class="settings-section-title">SMTP 配置</h4>
          <div class="form-row">
            <label class="form-label">Host</label>
            <input v-model="settingsForm.smtp_host" type="text" class="form-input" placeholder="smtp.example.com" />
          </div>
          <div class="form-row">
            <label class="form-label">Port</label>
            <input v-model="settingsForm.smtp_port" type="text" class="form-input" placeholder="587" />
          </div>
          <div class="form-row">
            <label class="form-label">User</label>
            <input v-model="settingsForm.smtp_user" type="text" class="form-input" placeholder="发件邮箱" />
          </div>
          <div class="form-row">
            <label class="form-label">Password</label>
            <input v-model="settingsForm.smtp_password" type="password" class="form-input" placeholder="留空表示不修改" />
          </div>
          <div class="form-row">
            <label class="form-label">From</label>
            <input v-model="settingsForm.smtp_from" type="text" class="form-input" placeholder="发件人地址" />
          </div>
        </div>
        <div class="settings-actions">
          <button type="button" class="btn-primary" @click="saveSettings" :disabled="settingsSaving">
            {{ settingsSaving ? '保存中…' : '保存' }}
          </button>
        </div>
      </div>
    </section>

    <!-- 功能与数据权限（父级/子级层级展示） -->
    <section v-show="activeTab === 'permissions'" class="system-panel page-card card-primary">
      <div class="system-panel__toolbar">
        <button type="button" class="btn-add" @click="openPermModal(null)">新增权限</button>
      </div>
      <div class="system-table-wrap">
        <table class="system-table">
          <thead>
            <tr>
              <th>功能菜单</th>
              <th>子模块</th>
              <th>代码</th>
              <th>类型</th>
              <th>排序</th>
              <th>禁用</th>
              <th width="140">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in permissionTreeRows" :key="p.id">
              <td>{{ p.menuName }}</td>
              <td>{{ p.subName }}</td>
              <td>{{ p.code }}</td>
              <td>{{ permTypeLabel(p.type) }}</td>
              <td>{{ p.sortOrder }}</td>
              <td>{{ p.disabled ? '是' : '否' }}</td>
              <td>
                <button type="button" class="btn-link" @click="openPermModal(p)">编辑</button>
                <button type="button" class="btn-link btn-link--danger" @click="removePerm(p)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!permissionList.length" class="system-empty">暂无权限项</p>
    </section>

    <!-- 用户 新增/编辑 弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="userModalOpen" class="modal-backdrop" @click.self="userModalOpen = false">
          <div class="modal-panel">
            <div class="modal-header">
              <h3 class="modal-title">{{ userEditId ? '编辑' : '新增' }}用户</h3>
              <button type="button" class="modal-close" aria-label="关闭" @click="userModalOpen = false">×</button>
            </div>
            <form class="modal-body" @submit.prevent="submitUserModal">
              <div class="form-row">
                <label class="form-label">用户名（英文，登录用）</label>
                <input v-model="userForm.username" type="text" class="form-input" placeholder="必填" required />
              </div>
              <div class="form-row">
                <label class="form-label">邮箱（可选，也可用于登录）</label>
                <input v-model="userForm.email" type="email" class="form-input" placeholder="选填" />
              </div>
              <div class="form-row" v-if="!userEditId">
                <label class="form-label">密码</label>
                <input v-model="userForm.password" type="password" class="form-input" placeholder="必填" required />
              </div>
              <div class="form-row">
                <label class="form-label">姓名</label>
                <input v-model="userForm.realName" type="text" class="form-input" placeholder="选填" />
              </div>
              <div class="form-row">
                <label class="form-label">角色（可多选）</label>
                <div class="form-multi-select">
                  <label v-for="r in roleList" :key="r.id" class="form-check-item">
                    <input type="checkbox" :value="r.id" v-model="userForm.roleIds" />
                    <span>{{ r.name }}</span>
                  </label>
                </div>
              </div>
              <div class="form-row">
                <label class="form-label">状态</label>
                <label class="switch-wrap">
                  <input type="checkbox" v-model="userForm.status" true-value="enabled" false-value="disabled" />
                  <span class="switch-slider"></span>
                  <span class="switch-label">{{ userForm.status === 'enabled' ? '启用' : '禁用' }}</span>
                </label>
              </div>
            </form>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="userModalOpen = false">取消</button>
              <button type="button" class="btn-primary" @click="submitUserModal" :disabled="saving">{{ saving ? '保存中…' : '保存' }}</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- 修改密码 弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="passwordModalOpen" class="modal-backdrop" @click.self="passwordModalOpen = false">
          <div class="modal-panel">
            <div class="modal-header">
              <h3 class="modal-title">修改密码 - {{ passwordUser?.username }}</h3>
              <button type="button" class="modal-close" @click="passwordModalOpen = false">×</button>
            </div>
            <form class="modal-body" @submit.prevent="submitPassword">
              <div class="form-row">
                <label class="form-label">新密码</label>
                <input v-model="passwordForm.password" type="password" class="form-input" placeholder="必填" required />
              </div>
            </form>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="passwordModalOpen = false">取消</button>
              <button type="button" class="btn-primary" @click="submitPassword" :disabled="saving">确定</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- 角色 新增/编辑 弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="roleModalOpen" class="modal-backdrop" @click.self="roleModalOpen = false">
          <div class="modal-panel">
            <div class="modal-header">
              <h3 class="modal-title">{{ roleEditId ? '编辑' : '新增' }}角色</h3>
              <button type="button" class="modal-close" @click="roleModalOpen = false">×</button>
            </div>
            <form class="modal-body" @submit.prevent="submitRoleModal">
              <div class="form-row">
                <label class="form-label">名称</label>
                <input v-model="roleForm.name" type="text" class="form-input" placeholder="必填" required />
              </div>
              <div class="form-row">
                <label class="form-label">描述</label>
                <input v-model="roleForm.description" type="text" class="form-input" placeholder="选填" />
              </div>
              <div class="form-row">
                <label class="form-label">默认角色（仅能有一个）</label>
                <label class="switch-wrap">
                  <input type="checkbox" v-model="roleForm.isDefault" />
                  <span class="switch-slider"></span>
                </label>
              </div>
            </form>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="roleModalOpen = false">取消</button>
              <button type="button" class="btn-primary" @click="submitRoleModal" :disabled="saving">保存</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- 权限 新增/编辑 弹层 -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="permModalOpen" class="modal-backdrop" @click.self="permModalOpen = false">
          <div class="modal-panel">
            <div class="modal-header">
              <h3 class="modal-title">{{ permEditId ? '编辑' : '新增' }}权限</h3>
              <button type="button" class="modal-close" @click="permModalOpen = false">×</button>
            </div>
            <form class="modal-body" @submit.prevent="submitPermModal">
              <div class="form-row">
                <label class="form-label">代码</label>
                <input v-model="permForm.code" type="text" class="form-input" placeholder="唯一，如 system.users" required />
              </div>
              <div class="form-row">
                <label class="form-label">名称</label>
                <input v-model="permForm.name" type="text" class="form-input" placeholder="显示名称" required />
              </div>
              <div class="form-row">
                <label class="form-label">描述</label>
                <input v-model="permForm.description" type="text" class="form-input" />
              </div>
              <div class="form-row">
                <label class="form-label">父级</label>
                <select v-model="permForm.parentId" class="form-select">
                  <option :value="0">无（顶级）</option>
                  <option v-for="p in permissionList.filter(x => x.id !== permEditId)" :key="p.id" :value="p.id">{{ p.name }}</option>
                </select>
              </div>
              <div class="form-row">
                <label class="form-label">类型</label>
                <select v-model="permForm.type" class="form-select">
                  <option value="menu">菜单</option>
                  <option value="function">功能</option>
                  <option value="data">数据权限</option>
                </select>
              </div>
              <div class="form-row">
                <label class="form-label">排序</label>
                <input v-model.number="permForm.sortOrder" type="number" class="form-input" min="0" />
              </div>
              <div class="form-row">
                <label class="form-label">禁用</label>
                <label class="switch-wrap">
                  <input type="checkbox" v-model="permForm.disabled" />
                  <span class="switch-slider"></span>
                </label>
              </div>
            </form>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="permModalOpen = false">取消</button>
              <button type="button" class="btn-primary" @click="submitPermModal" :disabled="saving">保存</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- 角色权限配置弹层：功能菜单 / 子模块 / 可访问菜单 / 可操作的功能（无可查看数据列；安全总览仅菜单、不可改） -->
    <Teleport to="body">
      <Transition name="modal-fade">
        <div v-if="permTreeModalOpen" class="modal-backdrop" @click.self="permTreeModalOpen = false">
          <div class="modal-panel modal-panel--wide">
            <div class="modal-header">
              <h3 class="modal-title">配置权限 - {{ permTreeRole?.name }}</h3>
              <button type="button" class="modal-close" @click="permTreeModalOpen = false">×</button>
            </div>
            <div class="modal-body perm-table-body">
              <table class="perm-config-table">
                <thead>
                  <tr>
                    <th class="perm-col-menu-name">功能菜单</th>
                    <th class="perm-col-sub-name">子模块</th>
                    <th class="perm-col-menu">
                      <label class="perm-select-all">
                        <input type="checkbox" :checked="permTableSelectAll" @change="togglePermTableSelectAll" />
                        全选
                      </label>
                      可访问菜单
                    </th>
                    <th class="perm-col-ops">可操作的功能</th>
                  </tr>
                </thead>
                <tbody>
                  <template v-for="row in permTableRows" :key="row.id">
                    <tr v-if="row.type !== 'data'" :class="{ 'perm-row--readonly': row.isSecurityOverview }">
                      <td class="perm-col-menu-name">{{ row.menuName }}</td>
                      <td class="perm-col-sub-name">{{ row.subName }}</td>
                      <td class="perm-col-menu">
                        <label class="perm-check" v-if="!row.isSecurityOverview">
                          <input
                            type="checkbox"
                            :checked="row.accessible"
                            @change="togglePermAccessible(row)"
                          />
                        </label>
                        <span v-else class="perm-dash">默认开启（不可修改）</span>
                      </td>
                      <td class="perm-col-ops">
                        <template v-if="row.isSecurityOverview || !row.hasOperations">
                          <span class="perm-dash">—</span>
                        </template>
                        <template v-else>
                          <label class="perm-op"><input type="checkbox" v-model="row.canCreate" /> 新增</label>
                          <label class="perm-op"><input type="checkbox" v-model="row.canUpdate" /> 编辑</label>
                          <label class="perm-op"><input type="checkbox" v-model="row.canDelete" /> 删除</label>
                          <label class="perm-op"><input type="checkbox" v-model="row.canRead" /> 审计</label>
                        </template>
                      </td>
                    </tr>
                  </template>
                </tbody>
              </table>
            </div>
            <div class="modal-foot">
              <button type="button" class="btn-ghost" @click="permTreeModalOpen = false">取消</button>
              <button type="button" class="btn-primary" @click="submitPermTree" :disabled="saving">保存</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import {
  getUserList, createUser, updateUser, deleteUser, updateUserPassword,
  getRoleList, createRole, updateRole, deleteRole, setRoleDefault,
  getRolePermissionTree, saveRolePermissionTree,
  getPermissionList, createPermission, updatePermission, deletePermission,
} from '../api/system'
import { getSystemConfig, updateSystemConfig } from '../api/systemConfig'

const tabs = [
  { key: 'users', label: '用户' },
  { key: 'roles', label: '角色' },
  { key: 'permissions', label: '功能与数据权限' },
  { key: 'settings', label: '系统设置' },
]

const activeTab = ref('users')
const userList = ref([])
const roleList = ref([])
const permissionList = ref([])
const saving = ref(false)

const userModalOpen = ref(false)
const userEditId = ref(null)
const userForm = ref({ username: '', email: '', password: '', realName: '', roleIds: [], status: 'enabled' })

const passwordModalOpen = ref(false)
const passwordUser = ref(null)
const passwordForm = ref({ password: '' })

const roleModalOpen = ref(false)
const roleEditId = ref(null)
const roleForm = ref({ name: '', description: '', isDefault: false })

const permModalOpen = ref(false)
const permEditId = ref(null)
const permForm = ref({ code: '', name: '', description: '', parentId: 0, type: 'function', sortOrder: 0, disabled: false })

const permTreeModalOpen = ref(false)
const permTreeRole = ref(null)
const permTree = ref([])
const permTableRows = ref([])

const settingsForm = ref({
  smtp_host: '',
  smtp_port: '',
  smtp_user: '',
  smtp_password: '',
  smtp_from: '',
})
const settingsSaving = ref(false)
const encryptionConfigured = ref(false)

function formatTime(t) {
  if (!t) return '—'
  const d = new Date(t)
  return d.toLocaleString('zh-CN', { dateStyle: 'short', timeStyle: 'short' })
}

function roleNames(roleIds) {
  if (!roleIds?.length) return '—'
  return roleIds.map((id) => roleList.value.find((r) => r.id === id)?.name || id).join('、')
}

function roleName(roleId) {
  const r = roleList.value.find((x) => x.id === roleId)
  return r ? r.name : '—'
}

function parentName(parentId) {
  if (!parentId) return '—'
  const p = permissionList.value.find((x) => x.id === parentId)
  return p ? p.name : parentId
}

// 功能与数据权限 Tab：按父子层级排序，每行带 功能菜单/子模块 列（父级名 / 本节点名或 —）
const permissionTreeRows = computed(() => {
  const list = permissionList.value || []
  const byId = {}
  list.forEach((p) => { byId[p.id] = p })
  const roots = list.filter((p) => !p.parentId).sort((a, b) => a.sortOrder - b.sortOrder)
  const out = []
  function append(perm, menuName, subName) {
    out.push({ ...perm, menuName, subName })
    const children = list.filter((p) => p.parentId === perm.id).sort((a, b) => a.sortOrder - b.sortOrder)
    children.forEach((c) => append(c, menuName, c.name))
  }
  roots.forEach((r) => append(r, r.name, '—'))
  return out
})

function permTypeLabel(type) {
  return type === 'menu' ? '菜单' : type === 'data' ? '数据权限' : '功能'
}

async function loadUsers() {
  userList.value = await getUserList()
}

async function loadRoles() {
  roleList.value = await getRoleList()
}

async function loadPermissions() {
  permissionList.value = await getPermissionList()
}

const loadError = ref('')

async function loadAll() {
  loadError.value = ''
  try {
    await Promise.all([loadUsers(), loadRoles(), loadPermissions()])
  } catch (e) {
    loadError.value = e?.message || '加载失败，请检查后端服务是否正常'
  }
}

function openUserModal(row) {
  userEditId.value = row?.id ?? null
  const roleIds = Array.isArray(row?.roleIds) ? [...row.roleIds] : (roleList.value.length ? [roleList.value.find((r) => r.isDefault)?.id || roleList.value[0].id] : [])
  userForm.value = {
    username: row?.username ?? '',
    email: row?.email ?? '',
    password: '',
    realName: row?.realName ?? '',
    roleIds,
    status: row?.status ?? 'enabled',
  }
  userModalOpen.value = true
}

async function submitUserModal() {
  if (saving.value) return
  saving.value = true
  try {
    if (userEditId.value) {
      await updateUser(userEditId.value, userForm.value)
    } else {
      await createUser({ ...userForm.value, password: userForm.value.password || 'Admin123' })
    }
    userModalOpen.value = false
    await loadUsers()
  } finally {
    saving.value = false
  }
}

function openPasswordModal(u) {
  passwordUser.value = u
  passwordForm.value = { password: '' }
  passwordModalOpen.value = true
}

async function submitPassword() {
  if (!passwordUser.value?.id || !passwordForm.value.password) return
  saving.value = true
  try {
    await updateUserPassword(passwordUser.value.id, passwordForm.value.password)
    passwordModalOpen.value = false
  } finally {
    saving.value = false
  }
}

function removeUser(u) {
  if (!confirm(`确定删除用户「${u.realName || u.username}」？`)) return
  deleteUser(u.id).then(loadUsers)
}

function openRoleModal(row) {
  roleEditId.value = row?.id ?? null
  roleForm.value = {
    name: row?.name ?? '',
    description: row?.description ?? '',
    isDefault: row?.isDefault ?? false,
  }
  roleModalOpen.value = true
}

async function submitRoleModal() {
  if (saving.value) return
  saving.value = true
  try {
    if (roleEditId.value) {
      await updateRole(roleEditId.value, roleForm.value)
    } else {
      await createRole(roleForm.value)
    }
    roleModalOpen.value = false
    await loadRoles()
  } finally {
    saving.value = false
  }
}

async function toggleRoleDefault(r) {
  if (r.isDefault) return
  try {
    await setRoleDefault(r.id)
    await loadRoles()
  } catch (e) {
    alert(e?.message || '设置失败')
  }
}

async function openPermTreeModal(r) {
  permTreeRole.value = r
  permTree.value = await getRolePermissionTree(r.id)
  permTableRows.value = flattenTreeToTableRows(permTree.value)
  permTreeModalOpen.value = true
}

// 只展开菜单和功能节点（不展示数据权限行）；功能菜单/子模块列：顶层为菜单名+「—」，子级为父名+本节点名
function flattenTreeToTableRows(nodes, parentName = null) {
  const rows = []
  for (const n of nodes || []) {
    if (n.type === 'data') continue
    const childNodes = (n.children || []).filter((c) => c.type !== 'data')
    const isSecurityOverview = n.code === 'risk-dashboard'
    const hasOperations = n.type === 'function' && !isSecurityOverview
    const accessible = isSecurityOverview ? true : !!(n.canCreate || n.canRead || n.canUpdate || n.canDelete)
    const menuName = parentName == null ? n.name : parentName
    const subName = parentName == null ? '—' : n.name
    rows.push({
      ...n,
      menuName,
      subName,
      accessible,
      isSecurityOverview,
      hasOperations,
    })
    rows.push(...flattenTreeToTableRows(childNodes, parentName == null ? n.name : parentName))
  }
  return rows
}

const permTableSelectAll = computed(() => {
  const rows = permTableRows.value.filter((r) => r.type !== 'data' && !r.isSecurityOverview)
  if (!rows.length) return false
  return rows.every((r) => r.accessible)
})

function togglePermTableSelectAll() {
  const checked = !permTableSelectAll.value
  permTableRows.value.forEach((r) => {
    if (r.type === 'data' || r.isSecurityOverview) return
    r.accessible = checked
    if (checked && r.hasOperations) {
      r.canCreate = r.canRead = r.canUpdate = r.canDelete = true
    } else if (!checked) {
      r.canCreate = r.canRead = r.canUpdate = r.canDelete = false
    }
  })
}

function togglePermAccessible(row) {
  if (row.isSecurityOverview) return
  row.accessible = !row.accessible
  if (row.accessible && row.hasOperations) {
    row.canCreate = row.canRead = row.canUpdate = row.canDelete = true
  } else if (!row.accessible) {
    row.canCreate = row.canRead = row.canUpdate = row.canDelete = false
  }
}

function collectPermsFromTableRows(rows) {
  const out = []
  for (const r of rows || []) {
    if (r.type === 'data') continue
    const hasAny = r.accessible || r.canCreate || r.canRead || r.canUpdate || r.canDelete
    if (r.isSecurityOverview) {
      out.push({ permissionId: r.id, canCreate: false, canRead: true, canUpdate: false, canDelete: false })
    } else if (hasAny) {
      out.push({
        permissionId: r.id,
        canCreate: r.hasOperations ? r.canCreate : false,
        canRead: r.canRead || r.accessible,
        canUpdate: r.hasOperations ? r.canUpdate : false,
        canDelete: r.hasOperations ? r.canDelete : false,
      })
    }
  }
  return out
}

async function submitPermTree() {
  if (!permTreeRole.value?.id || saving.value) return
  const flat = collectPermsFromTableRows(permTableRows.value)
  saving.value = true
  try {
    await saveRolePermissionTree(permTreeRole.value.id, flat)
    permTreeModalOpen.value = false
  } finally {
    saving.value = false
  }
}

function removeRole(r) {
  if (!confirm(`确定删除角色「${r.name}」？已赋予该角色的用户将改为默认角色。`)) return
  deleteRole(r.id).then(loadRoles).catch((e) => alert(e?.message || '删除失败'))
}

function openPermModal(row) {
  permEditId.value = row?.id ?? null
  permForm.value = {
    code: row?.code ?? '',
    name: row?.name ?? '',
    description: row?.description ?? '',
    parentId: row?.parentId ?? 0,
    type: row?.type ?? 'function',
    sortOrder: row?.sortOrder ?? 0,
    disabled: row?.disabled ?? false,
  }
  permModalOpen.value = true
}

async function submitPermModal() {
  if (saving.value) return
  saving.value = true
  try {
    if (permEditId.value) {
      await updatePermission(permEditId.value, permForm.value)
    } else {
      await createPermission(permForm.value)
    }
    permModalOpen.value = false
    await loadPermissions()
  } finally {
    saving.value = false
  }
}

function removePerm(p) {
  if (!confirm(`确定删除权限「${p.name}」？`)) return
  deletePermission(p.id).then(loadPermissions)
}

function configToMap(list) {
  const m = {}
  ;(list || []).forEach((it) => { m[it.key] = it.value ?? '' })
  return m
}

async function loadSettings() {
  try {
    const res = await getSystemConfig()
    encryptionConfigured.value = res.encryptionConfigured ?? false
    const m = configToMap(res.items || [])
    settingsForm.value = {
      smtp_host: m.smtp_host ?? '',
      smtp_port: m.smtp_port ?? '',
      smtp_user: m.smtp_user ?? '',
      smtp_password: m.smtp_password ?? '', // 掩码 ******** 或空
      smtp_from: m.smtp_from ?? '',
    }
  } catch (e) {
    console.error('加载系统设置失败', e)
  }
}

async function saveSettings() {
  if (settingsSaving.value) return
  settingsSaving.value = true
  try {
    const items = [
      { key: 'smtp_host', value: settingsForm.value.smtp_host },
      { key: 'smtp_port', value: settingsForm.value.smtp_port },
      { key: 'smtp_user', value: settingsForm.value.smtp_user },
      { key: 'smtp_password', value: settingsForm.value.smtp_password },
      { key: 'smtp_from', value: settingsForm.value.smtp_from },
    ]
    await updateSystemConfig(items)
    await loadSettings()
  } catch (e) {
    alert(e?.message || '保存失败')
  } finally {
    settingsSaving.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'settings') loadSettings()
})

onMounted(() => {
  loadAll()
  if (activeTab.value === 'settings') loadSettings()
})
</script>

<style scoped>
.system-page { padding: 0; background: transparent; }
.page-header { margin-bottom: 24px; }
.page-title { font-size: 20px; font-weight: 600; color: var(--text-primary); margin: 0 0 6px 0; }
.page-subtitle { font-size: 14px; color: var(--text-muted); margin: 0; }
.system-tabs { display: flex; gap: 4px; margin-bottom: 24px; border-bottom: 1px solid var(--border-secondary); }
.system-tab { padding: 12px 20px; font-size: 14px; font-weight: 500; color: var(--text-secondary); background: transparent; border: none; border-bottom: 2px solid transparent; margin-bottom: -1px; cursor: pointer; }
.system-tab:hover { color: var(--text-primary); }
.system-tab--active { color: var(--color-primary); border-bottom-color: var(--color-primary); }
.system-panel { padding: 20px 24px; }
.system-panel__toolbar { margin-bottom: 16px; }
.btn-add { padding: 8px 16px; font-size: 13px; font-weight: 500; color: #fff; background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); border: none; border-radius: var(--radius-button); cursor: pointer; }
.btn-add:hover { filter: brightness(1.05); }
.system-table-wrap { overflow-x: auto; }
.system-table { width: 100%; border-collapse: collapse; font-size: 14px; }
.system-table th { text-align: left; padding: 10px 12px; font-weight: 600; color: var(--text-secondary); border-bottom: 1px solid var(--border-secondary); }
.system-table td { padding: 12px; border-bottom: 1px solid var(--border-secondary); color: var(--text-primary); }
.system-table tbody tr:last-child td { border-bottom: none; }
.text-muted { color: var(--text-muted); font-size: 13px; }
.btn-link { padding: 0 8px; font-size: 13px; color: var(--color-primary); background: none; border: none; cursor: pointer; margin-right: 8px; }
.btn-link:hover { text-decoration: underline; }
.btn-link--danger { color: var(--error, #c00); }
.system-empty { margin: 0; padding: 24px; text-align: center; font-size: 14px; color: var(--text-muted); }
.system-error { margin: 0 0 16px 0; padding: 12px 16px; background: #fef2f2; color: #b91c1c; border-radius: 8px; font-size: 14px; }

.modal-fade-enter-active, .modal-fade-leave-active { transition: opacity 0.2s ease; }
.modal-fade-enter-from, .modal-fade-leave-to { opacity: 0; }
.modal-backdrop { position: fixed; inset: 0; background: rgba(0,0,0,0.4); z-index: 9998; display: flex; align-items: center; justify-content: center; padding: 24px; }
.modal-panel { background: var(--bg-card); border-radius: 14px; box-shadow: 0 12px 40px rgba(0,0,0,0.15); border: 1px solid var(--border-secondary); max-width: 440px; width: 100%; overflow: hidden; display: flex; flex-direction: column; }
.modal-panel--wide { max-width: 720px; }
.modal-header { display: flex; align-items: center; justify-content: space-between; padding: 18px 20px; border-bottom: 1px solid var(--border-secondary); }
.modal-title { margin: 0; font-size: 16px; font-weight: 600; color: var(--text-primary); }
.modal-close { width: 32px; height: 32px; border: none; background: transparent; color: var(--text-muted); padding: 0; cursor: pointer; font-size: 20px; line-height: 1; }
.modal-close:hover { color: var(--text-primary); }
.modal-body { padding: 20px; display: flex; flex-direction: column; gap: 16px; max-height: 60vh; overflow-y: auto; }
.modal-body .form-row { display: flex; flex-direction: column; gap: 6px; }
.modal-body .form-label { font-size: 13px; font-weight: 500; color: var(--text-secondary); }
.modal-body .form-input, .modal-body .form-select { width: 100%; padding: 10px 14px; font-size: 14px; border: 1px solid var(--border-primary); border-radius: var(--radius-input); background: var(--bg-input); color: var(--text-primary); }
.modal-foot { display: flex; justify-content: flex-end; gap: 12px; padding: 20px; border-top: 1px solid var(--border-secondary); }
.modal-foot .btn-ghost { padding: 10px 18px; font-size: 14px; color: var(--text-secondary); background: var(--bg-input); border: 1px solid var(--border-primary); border-radius: var(--radius-button); cursor: pointer; }
.modal-foot .btn-primary { padding: 10px 20px; font-size: 14px; font-weight: 500; color: #fff; background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); border: none; border-radius: var(--radius-button); cursor: pointer; }
.modal-foot .btn-primary:disabled { opacity: 0.65; cursor: not-allowed; }

.form-multi-select { display: flex; flex-wrap: wrap; gap: 12px 20px; }
.form-check-item { display: inline-flex; align-items: center; gap: 6px; cursor: pointer; font-size: 14px; }
.form-check-item input { margin: 0; }
.switch-wrap { position: relative; display: inline-flex; align-items: center; gap: 10px; min-height: 22px; }
.switch-wrap .switch-label { font-size: 14px; color: var(--text-secondary); }
.switch-wrap input { opacity: 0; width: 0; height: 0; }
.switch-slider { position: relative; display: inline-block; width: 40px; height: 22px; flex-shrink: 0; background: var(--border-primary); border-radius: 22px; transition: 0.2s; cursor: pointer; }
.switch-slider::before { content: ''; position: absolute; height: 16px; width: 16px; left: 3px; bottom: 3px; background: #fff; border-radius: 50%; transition: 0.2s; box-shadow: 0 1px 3px rgba(0,0,0,0.2); }
.switch-wrap input:checked + .switch-slider { background: var(--color-primary); }
.switch-wrap input:checked + .switch-slider::before { transform: translateX(18px); }

.perm-table-body { max-height: 70vh; overflow: auto; }
.perm-config-table { width: 100%; border-collapse: collapse; font-size: 14px; }
.perm-config-table th, .perm-config-table td { padding: 10px 12px; text-align: left; border-bottom: 1px solid var(--border-secondary); vertical-align: middle; }
.perm-config-table th { font-weight: 600; color: var(--text-secondary); background: var(--bg-input, #f8f9fa); }
.perm-col-menu-name { min-width: 120px; }
.perm-col-sub-name { min-width: 120px; }
.perm-col-menu { width: 140px; }
.perm-col-ops { min-width: 200px; }
.perm-row--readonly { background: var(--color-bg-subtle, #f5f5f5); }
.perm-select-all { font-weight: normal; cursor: pointer; margin-right: 6px; }
.perm-check, .perm-op { cursor: pointer; font-weight: normal; margin-right: 12px; white-space: nowrap; }
.perm-dash { color: var(--text-muted); }

.settings-form-wrap { max-width: 480px; }
.settings-form-wrap .form-row { display: flex; flex-direction: column; gap: 6px; margin-bottom: 16px; }
.settings-form-wrap .form-label { font-size: 13px; font-weight: 500; color: var(--text-secondary); }
.settings-form-wrap .form-input { width: 100%; padding: 10px 14px; font-size: 14px; border: 1px solid var(--border-primary); border-radius: var(--radius-input); background: var(--bg-input); color: var(--text-primary); }
.settings-hint { margin: 0 0 20px 0; font-size: 13px; color: var(--text-muted); }
.settings-section { margin-bottom: 24px; }
.settings-section-title { margin: 0 0 16px 0; font-size: 15px; font-weight: 600; color: var(--text-primary); }
.settings-actions { margin-top: 24px; }
.settings-actions .btn-primary { padding: 10px 20px; font-size: 14px; font-weight: 500; color: #fff; background: linear-gradient(135deg, var(--color-primary), var(--color-primary-end)); border: none; border-radius: var(--radius-button); cursor: pointer; }
.settings-actions .btn-primary:disabled { opacity: 0.65; cursor: not-allowed; }
</style>
