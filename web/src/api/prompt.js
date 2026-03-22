/**
 * 提示词中心接口
 * 提示词用于在任务中心创建任务时作为引入条件，初步过滤需求并做修正
 * 使用 localStorage 持久化，与项目中心一致
 */

const STORAGE_KEY = 'agent_matrix_prompts'

const DEFAULT_PROMPTS = [
  {
    id: '1',
    name: '需求澄清模板',
    content: '请根据以下描述提炼可执行需求要点，并标注优先级（P0/P1/P2）。若信息不足请列出待确认问题。',
    description: '创建任务时用于初步过滤与澄清需求',
    updatedAt: '2025-02-03',
    enabled: true,
  },
  {
    id: '2',
    name: '技术方案预判',
    content: '针对该需求，请简要预判：涉及模块、可能的技术方案、风险点。输出结构化要点即可。',
    description: '帮助在任务计划阶段做技术侧预判',
    updatedAt: '2025-02-02',
    enabled: true,
  },
  {
    id: '3',
    name: '任务拆解引导',
    content: '请将上述需求拆解为可独立执行的小任务，每项包含：标题、输入输出、验收标准、预估类型（开发/事务）。',
    description: '用于待评审阶段的子任务拆解',
    updatedAt: '2025-02-01',
    enabled: true,
  },
]

function loadPrompts() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) return JSON.parse(raw)
  } catch (_) {}
  return [...DEFAULT_PROMPTS]
}

function savePrompts(list) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(list))
}

/** 获取提示词列表 */
export async function getPromptList() {
  await new Promise((r) => setTimeout(r, 200))
  return loadPrompts()
}

/** 根据 id 获取单个提示词（任务详情中展示引用） */
export async function getPromptById(id) {
  await new Promise((r) => setTimeout(r, 50))
  const list = loadPrompts()
  return list.find((p) => p.id === id) || null
}

/** 创建提示词 */
export async function createPrompt(payload) {
  await new Promise((r) => setTimeout(r, 200))
  const list = loadPrompts()
  const id = String(Date.now())
  const item = { ...payload, id, updatedAt: new Date().toISOString().slice(0, 10), enabled: payload.enabled !== false }
  list.push(item)
  savePrompts(list)
  return item
}

/** 更新提示词 */
export async function updatePrompt(id, payload) {
  await new Promise((r) => setTimeout(r, 200))
  const list = loadPrompts()
  const i = list.findIndex((p) => p.id === id)
  if (i === -1) throw new Error('提示词不存在')
  list[i] = { ...list[i], ...payload, updatedAt: new Date().toISOString().slice(0, 10) }
  savePrompts(list)
  return list[i]
}

/** 删除提示词 */
export async function deletePrompt(id) {
  await new Promise((r) => setTimeout(r, 200))
  const list = loadPrompts()
  const i = list.findIndex((p) => p.id === id)
  if (i === -1) throw new Error('提示词不存在')
  list.splice(i, 1)
  savePrompts(list)
  return { ok: true }
}
