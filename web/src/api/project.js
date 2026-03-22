/**
 * 项目与看板接口
 * - 项目 CRUD、级别
 * - 创建项目时支持上传文件并解析，解析后构建看板
 * - 项目看板：AI 预估版本数；未选版本时展示整体预估（AI Token、人工角色与人天、成本）；选版本后展示甘特图与 AI/人工执行计划
 */

const STORAGE_KEY_PROJECTS = 'agent_matrix_projects'
const STORAGE_KEY_LEVELS = 'agent_matrix_project_levels'
const STORAGE_KEY_TYPES = 'agent_matrix_project_types'
const DEFAULT_LEVELS = [
  { id: '1', code: 'P0', name: '最高', description: '' },
  { id: '2', code: 'P1', name: '高', description: '' },
  { id: '3', code: 'P2', name: '中', description: '' },
  { id: '4', code: 'P3', name: '低', description: '' },
]
const DEFAULT_TYPES = [
  { id: '1', code: 'feature', name: '功能项目', description: '' },
  { id: '2', code: 'maintain', name: '维护项目', description: '' },
  { id: '3', code: 'research', name: '调研项目', description: '' },
]

function loadProjects() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_PROJECTS)
    if (raw) return JSON.parse(raw)
  } catch (_) {}
  return []
}

function saveProjects(list) {
  localStorage.setItem(STORAGE_KEY_PROJECTS, JSON.stringify(list))
}

function loadLevels() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_LEVELS)
    if (raw) return JSON.parse(raw)
  } catch (_) {}
  return [...DEFAULT_LEVELS]
}

function saveLevels(list) {
  localStorage.setItem(STORAGE_KEY_LEVELS, JSON.stringify(list))
}

function loadTypes() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_TYPES)
    if (raw) return JSON.parse(raw)
  } catch (_) {}
  return [...DEFAULT_TYPES]
}

function saveTypes(list) {
  localStorage.setItem(STORAGE_KEY_TYPES, JSON.stringify(list))
}

/** 为项目生成 Mock 版本列表（版本号 vXX.XX.XX） */
function buildVersionsForProject(projectId, estimatedVersions = 3) {
  const pid = String(projectId)
  return Array.from({ length: Math.max(1, estimatedVersions) }, (_, i) => ({
    id: `${pid}-v${i + 1}`,
    projectId: pid,
    name: `v1.${i + 1}.0`,
    description: `第 ${i + 1} 个版本/迭代`,
    order: i + 1,
    createdAt: new Date().toISOString().slice(0, 10),
  }))
}

/** 项目整体预估（未选版本时右侧展示）：AI 成本、Token、人工角色与人天、人工成本 */
function buildProjectEstimate(projectId) {
  const pid = String(projectId)
  const estimatedVersions = 3
  return {
    projectId: pid,
    estimatedVersions,
    ai: {
      estimatedTokens: 2_500_000,
      estimatedCost: 1250,
      unitPrice: '0.0005元/千Token',
    },
    labor: {
      roles: [
        { role: '产品经理', manDays: 5, unitCost: 800, totalCost: 4000 },
        { role: '前端开发', manDays: 12, unitCost: 900, totalCost: 10800 },
        { role: '后端开发', manDays: 10, unitCost: 900, totalCost: 9000 },
        { role: '测试', manDays: 6, unitCost: 700, totalCost: 4200 },
      ],
      totalManDays: 33,
      totalCost: 28000,
    },
    totalCost: 29250,
  }
}

/** 单个版本的甘特图与执行计划（选版本后右侧展示） */
function buildVersionPlan(projectId, versionId) {
  const base = new Date()
  const addDays = (d, n) => {
    const x = new Date(d)
    x.setDate(x.getDate() + n)
    return x.toISOString().slice(0, 10)
  }
  return {
    projectId: String(projectId),
    versionId: String(versionId),
    gantt: [
      { id: 'g1', name: '需求与设计', start: addDays(base, 0), end: addDays(base, 5), type: 'human' },
      { id: 'g2', name: 'AI 自动拆解与评审', start: addDays(base, 3), end: addDays(base, 7), type: 'ai' },
      { id: 'g3', name: '开发实现', start: addDays(base, 6), end: addDays(base, 15), type: 'human' },
      { id: 'g4', name: 'AI 辅助执行', start: addDays(base, 7), end: addDays(base, 14), type: 'ai' },
      { id: 'g5', name: '联调与测试', start: addDays(base, 14), end: addDays(base, 20), type: 'human' },
    ],
    aiPlan: {
      title: 'AI 执行计划',
      steps: [
        '解析需求文档，生成任务与子任务',
        '输出评审用任务列表与优先级',
        '按阶段执行代码生成与补全',
        '执行单元与集成校验并反馈',
      ],
    },
    humanPlan: {
      title: '人工执行计划',
      steps: [
        '产品确认需求与验收标准',
        '评审 AI 拆解结果并调整',
        '开发实现与代码审查',
        '测试与上线发布',
      ],
    },
  }
}

export async function getProjectList() {
  await new Promise((r) => setTimeout(r, 150))
  return loadProjects()
}

export async function getProjectLevels() {
  await new Promise((r) => setTimeout(r, 80))
  return loadLevels()
}

/** 新增项目级别（元数据配置用） */
export async function createProjectLevel(payload) {
  await new Promise((r) => setTimeout(r, 150))
  const list = loadLevels()
  const code = (payload?.code ?? '').trim()
  const name = (payload?.name ?? '').trim()
  if (!code) throw new Error('编码不能为空')
  if (!name) throw new Error('名称不能为空')
  if (list.some((x) => String(x.code).toLowerCase() === code.toLowerCase())) throw new Error('编码已存在')
  const id = String(Math.max(0, ...list.map((x) => Number(x.id) || 0)) + 1)
  const item = { id, code, name, description: payload?.description ?? '' }
  list.push(item)
  saveLevels(list)
  return item
}

/** 更新项目级别（元数据配置用） */
export async function updateProjectLevel(id, payload) {
  await new Promise((r) => setTimeout(r, 150))
  const list = loadLevels()
  const i = list.findIndex((x) => String(x.id) === String(id))
  if (i === -1) throw new Error('级别不存在')
  if (payload?.code != null) list[i].code = String(payload.code).trim() || list[i].code
  if (payload?.name != null) list[i].name = String(payload.name).trim() || list[i].name
  if (payload?.description !== undefined) list[i].description = payload.description ?? ''
  saveLevels(list)
  return list[i]
}

/** 删除项目级别（元数据配置用） */
export async function deleteProjectLevel(id) {
  await new Promise((r) => setTimeout(r, 150))
  const list = loadLevels()
  const i = list.findIndex((x) => String(x.id) === String(id))
  if (i === -1) throw new Error('级别不存在')
  list.splice(i, 1)
  saveLevels(list)
  return { ok: true }
}

/** 获取项目类型列表 */
export async function getProjectTypes() {
  await new Promise((r) => setTimeout(r, 80))
  return loadTypes()
}

/** 新增项目类型（元数据配置用） */
export async function createProjectType(payload) {
  await new Promise((r) => setTimeout(r, 150))
  const list = loadTypes()
  const code = (payload?.code ?? '').trim()
  const name = (payload?.name ?? '').trim()
  if (!code) throw new Error('编码不能为空')
  if (!name) throw new Error('名称不能为空')
  if (list.some((x) => String(x.code).toLowerCase() === code.toLowerCase())) throw new Error('编码已存在')
  const id = String(Math.max(0, ...list.map((x) => Number(x.id) || 0)) + 1)
  const item = { id, code, name, description: payload?.description ?? '' }
  list.push(item)
  saveTypes(list)
  return item
}

/** 更新项目类型（元数据配置用） */
export async function updateProjectType(id, payload) {
  await new Promise((r) => setTimeout(r, 150))
  const list = loadTypes()
  const i = list.findIndex((x) => String(x.id) === String(id))
  if (i === -1) throw new Error('类型不存在')
  if (payload?.code != null) list[i].code = String(payload.code).trim() || list[i].code
  if (payload?.name != null) list[i].name = String(payload.name).trim() || list[i].name
  if (payload?.description !== undefined) list[i].description = payload.description ?? ''
  saveTypes(list)
  return list[i]
}

/** 删除项目类型（元数据配置用） */
export async function deleteProjectType(id) {
  await new Promise((r) => setTimeout(r, 150))
  const list = loadTypes()
  const i = list.findIndex((x) => String(x.id) === String(id))
  if (i === -1) throw new Error('类型不存在')
  list.splice(i, 1)
  saveTypes(list)
  return { ok: true }
}

export async function getProject(projectId) {
  await new Promise((r) => setTimeout(r, 120))
  const list = loadProjects()
  const p = list.find((x) => String(x.id) === String(projectId))
  if (!p) return null
  return { ...p }
}

/** 创建项目（可后续扩展：创建后上传文件并解析，再“构建看板”） */
export async function createProject(payload) {
  await new Promise((r) => setTimeout(r, 300))
  const list = loadProjects()
  const id = String(Date.now())
  const project = {
    id,
    name: payload?.name ?? '未命名项目',
    levelId: payload?.levelId ?? list[0]?.levelId ?? '1',
    owner: payload?.owner ?? '',
    status: payload?.status ?? 'planning',
    createdAt: new Date().toISOString().slice(0, 19).replace('T', ' '),
    updatedAt: new Date().toISOString().slice(0, 19).replace('T', ' '),
    description: payload?.description ?? '',
    parsedContent: payload?.parsedContent ?? null,
    uploadedFileNames: payload?.uploadedFileNames ?? [],
  }
  list.push(project)
  saveProjects(list)
  return project
}

/** 更新项目 */
export async function updateProject(projectId, payload) {
  await new Promise((r) => setTimeout(r, 200))
  const list = loadProjects()
  const i = list.findIndex((x) => String(x.id) === String(projectId))
  if (i === -1) throw new Error('项目不存在')
  const p = list[i]
  list[i] = {
    ...p,
    name: payload?.name ?? p.name,
    levelId: payload?.levelId ?? p.levelId,
    owner: payload?.owner ?? p.owner,
    description: payload?.description ?? p.description,
    uploadedFileNames: payload?.uploadedFileNames ?? p.uploadedFileNames,
    updatedAt: new Date().toISOString().slice(0, 19).replace('T', ' '),
  }
  saveProjects(list)
  return list[i]
}

/** 删除项目 */
export async function deleteProject(projectId) {
  await new Promise((r) => setTimeout(r, 200))
  const list = loadProjects()
  const i = list.findIndex((x) => String(x.id) === String(projectId))
  if (i === -1) throw new Error('项目不存在')
  list.splice(i, 1)
  saveProjects(list)
  return { ok: true }
}

/** 上传项目文件并解析（Mock：仅记录文件名，返回模拟解析结果） */
export async function uploadAndParseProjectFiles(projectId, files) {
  await new Promise((r) => setTimeout(r, 800))
  const list = loadProjects()
  const p = list.find((x) => String(x.id) === String(projectId))
  if (!p) throw new Error('项目不存在')
  const names = Array.from(files || []).map((f) => f.name || f.fileName || '未知文件')
  const parsedContent = `【解析结果】已解析 ${names.length} 个文件：${names.join('、')}。关键需求点已提取，可用于生成版本与任务规划。`
  p.uploadedFileNames = names
  p.parsedContent = parsedContent
  p.updatedAt = new Date().toISOString().slice(0, 19).replace('T', ' ')
  saveProjects(list)
  return { ok: true, parsedContent, uploadedFileNames: names }
}

/** 项目整体预估（未选版本时右侧：AI Token、人工角色与人天、成本） */
export async function getProjectEstimate(projectId) {
  await new Promise((r) => setTimeout(r, 200))
  return buildProjectEstimate(projectId)
}

/** 版本列表（含 AI 预估版本数：由 getProjectEstimate 的 estimatedVersions 决定，这里按该数量生成） */
export async function getVersionList(projectId) {
  await new Promise((r) => setTimeout(r, 150))
  const estimate = buildProjectEstimate(projectId)
  return buildVersionsForProject(projectId, estimate.estimatedVersions)
}

/** 单个版本的甘特图与 AI/人工执行计划 */
export async function getVersionPlan(projectId, versionId) {
  await new Promise((r) => setTimeout(r, 180))
  return buildVersionPlan(projectId, versionId)
}

/** 员工工时按角色（人天）、AI 工时按智能体（Token），versionId 为空表示当前整体 */
const ROLES = ['产品', 'UI 设计', '前端开发', '后端开发', '产品运维', '基础架构', '项目经理']
const AI_AGENTS = ['需求解析 Agent', '任务拆解 Agent', '代码生成 Agent', '评审 Agent', '测试 Agent']

function buildWorkHours(projectId, versionId, range = 'week') {
  const rangeSeed = { day: 2, week: 11, month: 17, year: 23 }[range] || 11
  const seed = (versionId ? String(versionId).length * 7 + 3 : 11) + rangeSeed
  const roll = (i) => ((seed + i) * 13) % 40 + 5
  return {
    projectId: String(projectId),
    versionId: versionId || null,
    range,
    labor: ROLES.map((role, i) => ({ role, hours: roll(i), unit: '人天' })),
    ai: AI_AGENTS.map((name, i) => ({ agent: name, tokens: (roll(i + 10) * 50000), unit: 'Token' })),
  }
}

/** 任务执行心跳：按时间段的提交趋势，type: 'ai' | 'human' */
function buildHeartbeat(projectId, versionId, range) {
  const points = range === 'day' ? 24 : range === 'week' ? 7 : range === 'month' ? 30 : 12
  const labels = range === 'day'
    ? Array.from({ length: 24 }, (_, i) => `${i}:00`)
    : range === 'week'
      ? ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
      : range === 'month'
        ? Array.from({ length: 30 }, (_, i) => `${i + 1}日`)
        : Array.from({ length: 12 }, (_, i) => `${i + 1}月`)
  const seed = (versionId ? String(versionId).length : 0) + (range.length * 5)
  const rand = (i) => ((seed + i) * 17) % 15 + 2
  return {
    projectId: String(projectId),
    versionId: versionId || null,
    range,
    labels,
    ai: Array.from({ length: points }, (_, i) => rand(i)),
    human: Array.from({ length: points }, (_, i) => rand(i + 100)),
  }
}

export async function getWorkHours(projectId, versionId = null, range = 'week') {
  await new Promise((r) => setTimeout(r, 120))
  return buildWorkHours(projectId, versionId, range)
}

export async function getHeartbeatStats(projectId, versionId, range) {
  await new Promise((r) => setTimeout(r, 120))
  return buildHeartbeat(projectId, versionId, range)
}

/** 项目目标距离：扁平列表（兼容旧 ECharts 或导出用） */
export async function getProjectGoalGanttData() {
  const dhtmlx = await getProjectGoalGanttDhtmlx()
  return dhtmlx.data
    .filter((t) => t.parent !== undefined && t.parent !== '0')
    .map((t) => ({
      projectId: t.projectId,
      projectName: t.projectName,
      versionId: t.versionId,
      versionName: t.versionName,
      start: t.start_date ? new Date(t.start_date).toISOString().slice(0, 10) : '',
      end: t.end_date ? new Date(t.end_date).toISOString().slice(0, 10) : '',
      progress: Math.round((t.progress || 0) * 100),
      targetEnd: t.targetEnd || '',
      daysRemaining: t.days_remaining ?? 0,
    }))
}

/** 项目目标距离：dhtmlx-gantt 格式（层级：项目 > 版本），带距目标天数 */
export async function getProjectGoalGanttDhtmlx() {
  await new Promise((r) => setTimeout(r, 200))
  const projects = loadProjects()
  const now = new Date()
  const toDate = (str) => (str ? new Date(str) : now)
  const daysFromNow = (d) => Math.ceil((toDate(d) - now) / 86400000)
  const data = []
  const links = []
  let order = 0
  projects.forEach((p) => {
    const projectId = `proj-${p.id}`
    data.push({
      id: projectId,
      text: p.name,
      type: 'project',
      parent: '0',
      open: true,
      order: order++,
    })
    const estimate = buildProjectEstimate(p.id)
    const versions = buildVersionsForProject(p.id, estimate.estimatedVersions)
    versions.forEach((v, idx) => {
      const plan = buildVersionPlan(p.id, v.id)
      const ganttItems = plan.gantt || []
      const starts = ganttItems.map((g) => toDate(g.start).getTime())
      const ends = ganttItems.map((g) => toDate(g.end).getTime())
      const start = starts.length ? new Date(Math.min(...starts)) : new Date(now)
      const end = ends.length ? new Date(Math.max(...ends)) : new Date(now.getTime() + 30 * 86400000)
      const duration = Math.max(1, Math.ceil((end - start) / 86400000))
      const progress = Math.min(1, (20 + idx * 25 + (p.id.length % 3) * 15) / 100)
      const targetEnd = new Date(end)
      targetEnd.setDate(targetEnd.getDate() + 5)
      const daysRemaining = Math.max(0, daysFromNow(targetEnd.toISOString().slice(0, 10)))
      const versionId = `ver-${p.id}-${v.id}`
      data.push({
        id: versionId,
        text: v.name,
        start_date: start.toISOString().slice(0, 10),
        end_date: end.toISOString().slice(0, 10),
        duration,
        progress,
        parent: projectId,
        open: true,
        order: order++,
        days_remaining: daysRemaining,
        targetEnd: targetEnd.toISOString().slice(0, 10),
        projectId: p.id,
        projectName: p.name,
        versionId: v.id,
        versionName: v.name,
      })
    })
  })
  return { data, links }
}
